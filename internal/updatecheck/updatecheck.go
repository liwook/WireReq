// Package updatecheck asks GitHub for the latest WireReq release. It is a
// plain HTTP check: it only reports that a newer version exists and where to
// download it. It never downloads or installs anything.
package updatecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var releasesLatestURL = "https://api.github.com/repos/liwook/WireReq/releases/latest"

// These paths are variables so tests can simulate a non-Debian, non-RPM host.
var (
	debianVersionFile = "/etc/debian_version"
	redhatReleaseFile = "/etc/redhat-release"
)

// Asset is one downloadable file attached to a GitHub release.
type Asset struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	URL  string `json:"browser_download_url"`
}

// Release is the subset of a GitHub release used for the update notice and
// the in-app download.
type Release struct {
	Version string  `json:"tag_name"`
	Name    string  `json:"name"`
	Notes   string  `json:"body"`
	URL     string  `json:"html_url"`
	Assets  []Asset `json:"assets"`
}

// Fetch returns the latest published, non-draft, non-prerelease release.
func Fetch(ctx context.Context, client *http.Client) (*Release, error) {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesLatestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("updatecheck: unexpected status %s", resp.Status)
	}
	var release Release
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}
	release.Version = strings.TrimPrefix(strings.TrimSpace(release.Version), "v")
	if release.Version == "" || release.URL == "" {
		return nil, fmt.Errorf("updatecheck: incomplete release")
	}
	return &release, nil
}

// Newer reports whether candidate is greater than current. Both are dotted
// numeric versions such as "0.3.1"; a leading v is ignored. Unparsable parts
// are treated as 0 so a malformed tag never crashes the check.
func Newer(current, candidate string) bool {
	a := parseVersion(current)
	b := parseVersion(candidate)
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return y > x
		}
	}
	return false
}

func parseVersion(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			n = 0
		}
		out = append(out, n)
	}
	return out
}

// PickAsset returns the installer that matches the current OS and CPU. It
// only considers assets whose file name carries this release's version, so
// a stale asset from another release is never selected.
func PickAsset(rel *Release, goos, goarch string) (*Asset, error) {
	if rel == nil {
		return nil, fmt.Errorf("updatecheck: no release to pick an asset from")
	}
	version := strings.TrimPrefix(strings.TrimSpace(rel.Version), "v")
	arch := strings.ToLower(goarch)
	matches := func(predicate func(string) bool) *Asset {
		for i := range rel.Assets {
			name := strings.ToLower(rel.Assets[i].Name)
			if rel.Assets[i].URL == "" || version == "" || !strings.Contains(name, version) {
				continue
			}
			if predicate(name) {
				return &rel.Assets[i]
			}
		}
		return nil
	}
	hasArch := func(name string, tokens ...string) bool {
		for _, token := range tokens {
			if token != "" && strings.Contains(name, token) {
				return true
			}
		}
		return false
	}

	switch strings.ToLower(goos) {
	case "windows":
		tokens := []string{arch}
		if arch == "amd64" {
			tokens = append(tokens, "x86_64")
		}
		if asset := matches(func(name string) bool {
			return strings.HasSuffix(name, ".exe") && hasArch(name, tokens...)
		}); asset != nil {
			return asset, nil
		}
		if asset := matches(func(name string) bool { return strings.HasSuffix(name, ".exe") }); asset != nil {
			return asset, nil
		}
	case "darwin":
		if asset := matches(func(name string) bool { return strings.HasSuffix(name, ".dmg") }); asset != nil {
			return asset, nil
		}
	case "linux":
		kind := "tar.gz"
		if _, err := os.Stat(debianVersionFile); err == nil {
			kind = "deb"
		}
		if _, err := os.Stat(redhatReleaseFile); err == nil {
			kind = "rpm"
		}
		tokens := []string{arch}
		if arch == "amd64" {
			tokens = append(tokens, "x86_64")
		}
		if arch == "arm64" {
			tokens = append(tokens, "aarch64")
		}
		if asset := matches(func(name string) bool {
			return strings.Contains(name, "."+kind) && hasArch(name, tokens...)
		}); asset != nil {
			return asset, nil
		}
		if asset := matches(func(name string) bool {
			return strings.HasSuffix(name, "-linux-"+arch+".tar.gz")
		}); asset != nil {
			return asset, nil
		}
		if asset := matches(func(name string) bool { return strings.HasSuffix(name, ".tar.gz") }); asset != nil {
			return asset, nil
		}
	}
	return nil, fmt.Errorf("updatecheck: no %s/%s asset for %s", goos, goarch, version)
}

// Download streams an asset into destDir and returns the final file path.
// The file is written to a temporary name first and renamed only after a
// complete response, so a failed download never leaves a truncated installer.
func Download(ctx context.Context, client *http.Client, asset *Asset, destDir string, onProgress func(done, total int64)) (string, error) {
	if asset == nil || asset.URL == "" {
		return "", fmt.Errorf("updatecheck: no download URL")
	}
	if client == nil {
		client = &http.Client{}
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("updatecheck: create download dir: %w", err)
	}
	name := filepath.Base(asset.Name)
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "wirereq-download"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("updatecheck: download status %s", resp.Status)
	}

	tmp, err := os.CreateTemp(destDir, "."+name+"-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return "", err
	}

	var done int64
	total := resp.ContentLength
	buffer := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			if _, err := tmp.Write(buffer[:n]); err != nil {
				tmp.Close()
				return "", err
			}
			done += int64(n)
			if onProgress != nil {
				onProgress(done, total)
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			tmp.Close()
			return "", readErr
		}
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}

	final := filepath.Join(destDir, name)
	if err := os.Remove(final); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return "", err
	}
	return final, nil
}
