package images

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// makePNG returns an in-memory red 100x60 PNG.
func makePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, 60))
	for y := 0; y < 60; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRewrite_DownloadsAndRewrites(t *testing.T) {
	png1 := makePNG(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png1)
	}))
	defer srv.Close()

	html := `<p>Look: <img src="` + srv.URL + `/pic.png"></p>`
	rewritten, imgs, err := Rewrite(html, srv.URL+"/article", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(imgs) != 1 {
		t.Fatalf("got %d images, want 1", len(imgs))
	}
	if !strings.Contains(rewritten, imgs[0].LocalPath) {
		t.Errorf("rewritten HTML does not contain local path %q: %s", imgs[0].LocalPath, rewritten)
	}
	if imgs[0].MediaType != "image/jpeg" {
		t.Errorf("media type = %q, want image/jpeg", imgs[0].MediaType)
	}
	if len(imgs[0].Bytes) == 0 {
		t.Error("image bytes are empty")
	}
}

func TestRewrite_NoImagesFlag(t *testing.T) {
	html := `<p>Look: <img src="https://example.com/x.png"></p>`
	rewritten, imgs, err := Rewrite(html, "https://example.com/", Options{Skip: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(imgs) != 0 {
		t.Errorf("got %d images, want 0", len(imgs))
	}
	if strings.Contains(rewritten, "<img") {
		t.Errorf("expected <img> tags stripped, got: %s", rewritten)
	}
}

func TestRewrite_DropsFailedImages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	html := `<p>Bad: <img src="` + srv.URL + `/x.png"> and text.</p>`
	rewritten, imgs, err := Rewrite(html, srv.URL+"/article", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(imgs) != 0 {
		t.Errorf("got %d images, want 0 (download failed)", len(imgs))
	}
	if strings.Contains(rewritten, "<img") {
		t.Errorf("failed <img> not dropped: %s", rewritten)
	}
	if !strings.Contains(rewritten, "and text") {
		t.Errorf("surrounding text lost: %s", rewritten)
	}
}
