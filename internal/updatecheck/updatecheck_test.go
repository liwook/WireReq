package updatecheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		current, candidate string
		want               bool
	}{
		{"0.3.0", "0.3.1", true},
		{"0.3.0", "0.4.0", true},
		{"0.3.0", "1.0.0", true},
		{"0.3.0", "0.3.0", false},
		{"0.3.1", "0.3.0", false},
		{"v0.3.0", "0.3.1", true},
		{"0.3.0", "v0.3.1", true},
		{"0.2.9", "0.3.0", true},
		{"0.3.10", "0.3.9", false},
		{"0.10.0", "0.9.9", false},
	}
	for _, tc := range cases {
		if got := Newer(tc.current, tc.candidate); got != tc.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", tc.current, tc.candidate, got, tc.want)
		}
	}
}

func TestFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.3.1","name":"WireReq v0.3.1","body":"更新说明","html_url":"https://example.com/release"}`))
	}))
	defer server.Close()

	old := releasesLatestURL
	releasesLatestURL = server.URL
	defer func() { releasesLatestURL = old }()

	release, err := Fetch(context.Background(), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "0.3.1" || release.URL != "https://example.com/release" || release.Notes != "更新说明" {
		t.Fatalf("release = %+v", release)
	}
}

func testReleaseWithAssets() *Release {
	return &Release{
		Version: "0.3.2",
		Assets: []Asset{
			{Name: "install.sh", URL: "https://example.com/install.sh"},
			{Name: "wirereq-setup-0.3.2-amd64.exe", URL: "https://example.com/win.exe"},
			{Name: "wirereq-0.3.2.dmg", URL: "https://example.com/mac.dmg"},
			{Name: "wirereq_0.3.2_amd64.deb", URL: "https://example.com/wirereq.deb"},
			{Name: "wirereq-0.3.2-1.x86_64.rpm", URL: "https://example.com/wirereq.rpm"},
			{Name: "wirereq-0.3.2-linux-amd64.tar.gz", URL: "https://example.com/wirereq.tar.gz"},
			{Name: "wirereq-setup-0.3.1-amd64.exe", URL: "https://example.com/old.exe"},
		},
	}
}

func TestPickAsset(t *testing.T) {
	dir := t.TempDir()
	oldDebian, oldRedhat := debianVersionFile, redhatReleaseFile
	debianVersionFile, redhatReleaseFile = filepath.Join(dir, "no-debian"), filepath.Join(dir, "no-redhat")
	defer func() { debianVersionFile, redhatReleaseFile = oldDebian, oldRedhat }()

	cases := []struct {
		goos, goarch, want string
	}{
		{"windows", "amd64", "wirereq-setup-0.3.2-amd64.exe"},
		{"darwin", "arm64", "wirereq-0.3.2.dmg"},
		{"linux", "amd64", "wirereq-0.3.2-linux-amd64.tar.gz"},
	}
	for _, tc := range cases {
		asset, err := PickAsset(testReleaseWithAssets(), tc.goos, tc.goarch)
		if err != nil {
			t.Errorf("PickAsset(%s/%s): %v", tc.goos, tc.goarch, err)
			continue
		}
		if asset.Name != tc.want {
			t.Errorf("PickAsset(%s/%s) = %s, want %s", tc.goos, tc.goarch, asset.Name, tc.want)
		}
	}

	if err := os.WriteFile(debianVersionFile, []byte("12"), 0o600); err != nil {
		t.Fatal(err)
	}
	asset, err := PickAsset(testReleaseWithAssets(), "linux", "amd64")
	if err != nil || asset.Name != "wirereq_0.3.2_amd64.deb" {
		t.Fatalf("debian asset = %+v, err = %v", asset, err)
	}
	if err := os.Remove(debianVersionFile); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(redhatReleaseFile, []byte("Fedora"), 0o600); err != nil {
		t.Fatal(err)
	}
	asset, err = PickAsset(testReleaseWithAssets(), "linux", "amd64")
	if err != nil || asset.Name != "wirereq-0.3.2-1.x86_64.rpm" {
		t.Fatalf("rpm asset = %+v, err = %v", asset, err)
	}

	if _, err := PickAsset(testReleaseWithAssets(), "plan9", "amd64"); err == nil {
		t.Error("unsupported platform should return an error")
	}
}

func TestDownloadWritesCompleteFileAndReportsProgress(t *testing.T) {
	payload := strings.Repeat("installer-bytes", 4096)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()

	asset := &Asset{Name: "wirereq-setup-0.3.2-amd64.exe", URL: server.URL}
	dir := t.TempDir()
	var lastDone, lastTotal int64
	path, err := Download(context.Background(), server.Client(), asset, dir, func(done, total int64) {
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, asset.Name) {
		t.Fatalf("path = %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != payload {
		t.Fatalf("downloaded %d bytes, want %d", len(data), len(payload))
	}
	if lastDone != int64(len(payload)) || lastTotal != int64(len(payload)) {
		t.Errorf("progress = %d/%d", lastDone, lastTotal)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("temp file left behind: %v", entries)
	}
}

func TestDownloadFailureLeavesNoFinalFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	asset := &Asset{Name: "installer.exe", URL: server.URL}
	dir := t.TempDir()
	if _, err := Download(context.Background(), server.Client(), asset, dir, nil); err == nil {
		t.Fatal("expected error for HTTP 500")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("partial file left behind: %v", entries)
	}
}

func TestFetchRejectsIncomplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.3.1"}`))
	}))
	defer server.Close()
	old := releasesLatestURL
	releasesLatestURL = server.URL
	defer func() { releasesLatestURL = old }()
	if _, err := Fetch(context.Background(), server.Client()); err == nil {
		t.Fatal("expected error for missing html_url")
	}
}
