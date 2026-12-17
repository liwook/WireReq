package updatecheck

import (
	"context"
	"net/http"
	"net/http/httptest"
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
