package extract

import (
	"os"
	"strings"
	"testing"
)

func TestFromHTML_RealArticle(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/pages/article.html")
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	a, err := FromHTML(string(raw), "https://example.com/article")
	if err != nil {
		t.Fatal(err)
	}
	if a.Title == "" {
		t.Error("Title is empty")
	}
	if wc := wordCount(a.Content); wc < 200 {
		t.Errorf("Content word count = %d, want >= 200", wc)
	}
	if !strings.Contains(a.Content, "<p") {
		t.Error("Content has no <p> tags")
	}
	if strings.Contains(strings.ToLower(a.Content), "<nav") {
		t.Error("Content leaked a <nav> element")
	}
}

func TestFromHTML_TooShort(t *testing.T) {
	html := `<html><body><p>Three words only.</p></body></html>`
	_, err := FromHTML(html, "https://example.com/x")
	if err == nil {
		t.Fatal("expected error for too-short content")
	}
	if !strings.Contains(err.Error(), "no usable content") {
		t.Errorf("error = %q, want 'no usable content'", err)
	}
}

func wordCount(html string) int {
	var b strings.Builder
	inTag := false
	for _, r := range html {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
			b.WriteByte(' ')
		default:
			if !inTag {
				b.WriteRune(r)
			}
		}
	}
	return len(strings.Fields(b.String()))
}
