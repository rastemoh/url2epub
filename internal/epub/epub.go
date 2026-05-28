// Package epub converts an extracted Article and its images into EPUB bytes.
package epub

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"strings"

	goepub "github.com/go-shiori/go-epub"
	"github.com/rastemoh/url2epub/internal/extract"
	"github.com/rastemoh/url2epub/internal/images"
)

// readerCSS is a small stylesheet for Kindle: monospace code blocks, wrap long lines.
const readerCSS = `
body { font-family: serif; line-height: 1.5; }
pre, code { font-family: monospace; }
pre { white-space: pre-wrap; word-wrap: break-word; background: #f4f4f4; padding: 0.5em; }
img { max-width: 100%; }
`

// Build serializes a complete EPUB to bytes.
func Build(a extract.Article, imgs []images.Image) ([]byte, error) {
	title := a.Title
	if title == "" {
		title = "Untitled"
	}
	book, err := goepub.NewEpub(title)
	if err != nil {
		return nil, fmt.Errorf("new epub: %w", err)
	}

	if a.Byline != "" {
		book.SetAuthor(a.Byline)
	} else if a.SourceURL != "" {
		if u, err := url.Parse(a.SourceURL); err == nil && u.Host != "" {
			book.SetAuthor(u.Host)
		}
	}
	if a.Lang != "" {
		book.SetLang(a.Lang)
	}

	// tempFiles accumulates paths that must survive until WriteTo completes,
	// then are removed.
	var tempFiles []string
	defer func() {
		for _, p := range tempFiles {
			os.Remove(p)
		}
	}()

	cssPath, err := addCSS(book, &tempFiles)
	if err != nil {
		return nil, err
	}

	// Add each image and remember the EPUB-internal path so we can rewrite content HTML.
	// AddImage returns the path that content xhtml should use in its src.
	pathMap := make(map[string]string, len(imgs))
	for _, img := range imgs {
		tmp, err := os.CreateTemp("", "url2epub-img-*")
		if err != nil {
			return nil, fmt.Errorf("temp img: %w", err)
		}
		if _, err := tmp.Write(img.Bytes); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return nil, fmt.Errorf("write img: %w", err)
		}
		tmp.Close()
		// Keep temp file alive until after WriteTo; add to cleanup list.
		tempFiles = append(tempFiles, tmp.Name())

		internalName := stripDir(img.LocalPath) // e.g. "img-1.jpg"
		manifestPath, err := book.AddImage(tmp.Name(), internalName)
		if err != nil {
			return nil, fmt.Errorf("add image: %w", err)
		}
		pathMap[img.LocalPath] = manifestPath
	}

	// Rewrite each src in the content HTML from our pipeline path ("images/img-1.jpg")
	// to the EPUB-internal path that AddImage returned (e.g. "../images/img-1.jpg").
	body := a.Content
	for from, to := range pathMap {
		body = strings.ReplaceAll(body, `src="`+from+`"`, `src="`+to+`"`)
	}

	// Pass body directly as XHTML body content; CSS is linked via internalCSSPath param.
	if _, err := book.AddSection(body, title, "", cssPath); err != nil {
		return nil, fmt.Errorf("add section: %w", err)
	}

	var buf bytes.Buffer
	if _, err := book.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("write epub: %w", err)
	}
	return buf.Bytes(), nil
}

func addCSS(book *goepub.Epub, tempFiles *[]string) (string, error) {
	tmp, err := os.CreateTemp("", "url2epub-css-*.css")
	if err != nil {
		return "", fmt.Errorf("temp css: %w", err)
	}
	if _, err := tmp.WriteString(readerCSS); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	tmp.Close()
	// Keep alive until WriteTo completes.
	*tempFiles = append(*tempFiles, tmp.Name())

	path, err := book.AddCSS(tmp.Name(), "reader.css")
	if err != nil {
		return "", fmt.Errorf("add css: %w", err)
	}
	return path, nil
}

func stripDir(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}
