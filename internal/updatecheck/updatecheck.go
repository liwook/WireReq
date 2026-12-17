// Package updatecheck asks GitHub for the latest WireReq release. It is a
// plain HTTP check: it only reports that a newer version exists and where to
// download it. It never downloads or installs anything.
package updatecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var releasesLatestURL = "https://api.github.com/repos/liwook/WireReq/releases/latest"

// Release is the subset of a GitHub release used for the update notice.
type Release struct {
	Version string `json:"tag_name"`
	Name    string `json:"name"`
	Notes   string `json:"body"`
	URL     string `json:"html_url"`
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
