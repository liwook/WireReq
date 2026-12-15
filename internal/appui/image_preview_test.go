package appui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/liwook/WireReq/internal/workspace"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImagePreviewDecodeAndCache(t *testing.T) {
	payload := testPNG(t)
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "image",
		Status:      http.StatusOK,
		ContentType: "image/png",
		Body:        string(payload),
	})
	if !variant.canPreviewImage {
		t.Fatal("PNG response was not marked previewable")
	}
	src, err := variant.imagePreview()
	if err != nil {
		t.Fatal(err)
	}
	if src == nil {
		t.Fatal("imagePreview returned nil source")
	}
	cached, err := variant.imagePreview()
	if err != nil || cached != src {
		t.Fatalf("cached preview = %v, %v; want the same source", cached, err)
	}
}

func TestImagePreviewInvalidDataFallsBack(t *testing.T) {
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "broken-image",
		Status:      http.StatusOK,
		ContentType: "image/png",
		Body:        "not an image",
	})
	if !variant.canPreviewImage {
		t.Fatal("image content type was not marked previewable")
	}
	if _, err := variant.imagePreview(); err == nil {
		t.Fatal("imagePreview accepted invalid image data")
	}
	if !variant.imageTried {
		t.Fatal("failed decode was not cached")
	}
}

func TestSVGPreview(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="red"/></svg>`
	variant := newResponseVariant(workspace.ResponseVariant{
		ID:          "svg",
		Status:      http.StatusOK,
		ContentType: "image/svg+xml",
		Body:        svg,
	})
	if variant.binary {
		t.Fatal("SVG should remain text-editable")
	}
	if !variant.canPreviewImage {
		t.Fatal("SVG response was not marked previewable")
	}
	src, err := variant.imagePreview()
	if err != nil {
		t.Fatal(err)
	}
	if src == nil {
		t.Fatal("SVG preview returned nil source")
	}
}

func TestImagePreviewUIAndHexToggle(t *testing.T) {
	payload := testPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)

	app, tt := newEmptyTestApp(t)
	if err := tt.Click("新建请求"); err != nil {
		t.Fatal(err)
	}
	req := app.httpActive.Peek()
	req.url.Set(server.URL)
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "image response", func() bool {
		return !req.sending.Peek() && req.live.Peek() != nil
	})
	live := req.live.Peek()
	if !live.canPreviewImage {
		t.Fatal("live image response is not previewable")
	}

	if err := tt.Click("Hex"); err != nil {
		t.Fatal(err)
	}
	if !live.showHex.Get() {
		t.Fatal("Hex toggle did not switch to hexadecimal view")
	}
	if !tt.HasText("十六进制预览") {
		t.Fatal("hexadecimal preview is not shown")
	}
	if err := tt.Click("图片"); err != nil {
		t.Fatal(err)
	}
	if live.showHex.Get() {
		t.Fatal("image toggle did not switch back to image view")
	}
}
