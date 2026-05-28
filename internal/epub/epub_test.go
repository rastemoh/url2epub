package epub

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/rastemoh/url2epub/internal/extract"
	"github.com/rastemoh/url2epub/internal/images"
)

func TestBuild_MinimalArticle(t *testing.T) {
	a := extract.Article{
		Title:       "Test Article",
		Byline:      "Jane Doe",
		Content:     "<p>Hello, world.</p>",
		Lang:        "en",
		PublishedAt: time.Date(2026, 5, 28, 0, 0, 0, 0, time.UTC),
		SourceURL:   "https://example.com/x",
	}
	out, err := Build(a, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 100 {
		t.Fatalf("output too small (%d bytes)", len(out))
	}
	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	var sawOPF, sawNav, sawMime bool
	for _, f := range zr.File {
		switch {
		case f.Name == "mimetype":
			sawMime = true
		case strings.HasSuffix(f.Name, ".opf"):
			sawOPF = true
		case strings.Contains(f.Name, "nav"):
			sawNav = true
		}
	}
	if !sawMime {
		t.Error("missing mimetype entry")
	}
	if !sawOPF {
		t.Error("missing .opf manifest")
	}
	if !sawNav {
		t.Error("missing nav file")
	}
}

func TestBuild_WithImages(t *testing.T) {
	a := extract.Article{
		Title:   "Imaged",
		Content: `<p>Pic: <img src="images/img-1.jpg"></p>`,
		Lang:    "en",
	}
	imgs := []images.Image{{
		LocalPath: "images/img-1.jpg",
		Bytes:     []byte("\xff\xd8\xff\xe0fake-jpeg"),
		MediaType: "image/jpeg",
	}}
	out, err := Build(a, imgs)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	var sawImg bool
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "img-1.jpg") {
			sawImg = true
		}
	}
	if !sawImg {
		t.Error("img-1.jpg not embedded in EPUB")
	}
}
