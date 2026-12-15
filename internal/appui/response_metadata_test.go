package appui

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/liwook/WireReq/internal/httpengine"
	"github.com/liwook/WireReq/internal/workspace"
)

func TestNewLiveResponseRedirectMetadata(t *testing.T) {
	resp := &httpengine.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Headers:    http.Header{},
		Body:       []byte("ok"),
		Duration:   time.Millisecond,
		FinalURL:   "http://example.test/final",
		Redirects:  []string{"http://example.test/one", "http://example.test/final"},
	}
	live := newLiveResponse(resp, 7)
	if live.finalURL != resp.FinalURL {
		t.Errorf("final URL = %q, want %q", live.finalURL, resp.FinalURL)
	}
	if !reflect.DeepEqual(live.redirects, resp.Redirects) {
		t.Errorf("redirects = %v, want %v", live.redirects, resp.Redirects)
	}
}

func TestResponseVariantRedirectMetadataRoundTrip(t *testing.T) {
	model := workspace.ResponseVariant{
		ID:        "v1",
		Name:      "成功",
		Status:    http.StatusOK,
		FinalURL:  "http://example.test/final",
		Redirects: []string{"http://example.test/one", "http://example.test/final"},
	}
	variant := newResponseVariant(model)
	if variant.finalURL != model.FinalURL {
		t.Errorf("runtime final URL = %q, want %q", variant.finalURL, model.FinalURL)
	}
	if !reflect.DeepEqual(variant.redirects, model.Redirects) {
		t.Errorf("runtime redirects = %v, want %v", variant.redirects, model.Redirects)
	}
	back := variant.toWorkspace()
	if back.FinalURL != model.FinalURL {
		t.Errorf("persisted final URL = %q, want %q", back.FinalURL, model.FinalURL)
	}
	if !reflect.DeepEqual(back.Redirects, model.Redirects) {
		t.Errorf("persisted redirects = %v, want %v", back.Redirects, model.Redirects)
	}
}

func TestRedirectInfoLines(t *testing.T) {
	cases := []struct {
		name    string
		variant *responseVariant
		want    []string
	}{
		{name: "nil variant", variant: nil, want: nil},
		{name: "no metadata", variant: &responseVariant{}, want: nil},
		{
			name: "final URL only",
			variant: &responseVariant{
				finalURL: "http://example.test/final",
			},
			want: []string{"最终 URL: http://example.test/final"},
		},
		{
			name: "final URL and redirects",
			variant: &responseVariant{
				finalURL:  "http://example.test/final",
				redirects: []string{"http://example.test/one", "http://example.test/final"},
			},
			want: []string{
				"最终 URL: http://example.test/final",
				"重定向 1: http://example.test/one",
				"重定向 2: http://example.test/final",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := redirectInfoLines(tc.variant)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("redirectInfoLines = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRedirectMetadataShownInHeadersPanel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("done"))
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
	req.url.Set(server.URL + "/old")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "redirect response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})

	req.responseTab.Set(1)
	tt.Frame()
	for _, want := range []string{
		"最终 URL: " + server.URL + "/new",
		"重定向 1: " + server.URL + "/new",
	} {
		if !tt.HasText(want) {
			t.Errorf("Headers panel does not show %q", want)
		}
	}
}
