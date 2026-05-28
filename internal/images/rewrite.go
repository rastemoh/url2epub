// Package images downloads <img> assets referenced in article HTML,
// transforms them for Kindle (resize, grayscale, JPEG), and rewrites the
// HTML to reference embedded local paths.
package images

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/disintegration/imaging"
	"golang.org/x/net/html"
)

// Options controls image processing.
type Options struct {
	Skip bool // if true, strip all <img> tags and download nothing
}

const (
	maxImageBytes = 10 * 1024 * 1024 // 10 MB
	maxConcurrent = 5
	maxWidth      = 1200
	jpegQuality   = 75
	perImgTimeout = 10 * time.Second
)

// Rewrite parses contentHTML, downloads each <img src> resolved against baseURL,
// transforms it to a Kindle-friendly JPEG, and rewrites the src to a local path.
// Failed images are dropped (their <img> tag removed) but processing continues.
func Rewrite(contentHTML, baseURL string, opts Options) (string, []Image, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", nil, fmt.Errorf("parse base url: %w", err)
	}

	doc, err := html.Parse(strings.NewReader(contentHTML))
	if err != nil {
		return "", nil, fmt.Errorf("parse html: %w", err)
	}

	// Collect <img> nodes in document order.
	var imgNodes []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			imgNodes = append(imgNodes, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	if opts.Skip {
		for _, n := range imgNodes {
			n.Parent.RemoveChild(n)
		}
		return render(doc), nil, nil
	}

	type result struct {
		node *html.Node
		img  *Image
	}
	results := make([]result, len(imgNodes))

	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for i, n := range imgNodes {
		src := attr(n, "src")
		if src == "" {
			continue
		}
		resolved, err := base.Parse(src)
		if err != nil {
			continue
		}
		i, n, u := i, n, resolved.String()
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			img, err := fetchAndTransform(u, i+1)
			if err != nil {
				return // leave results[i].img nil → drop
			}
			results[i] = result{node: n, img: img}
		}()
	}
	wg.Wait()

	var imgs []Image
	for i, r := range results {
		if r.img == nil {
			// Drop the original node.
			if imgNodes[i].Parent != nil {
				imgNodes[i].Parent.RemoveChild(imgNodes[i])
			}
			continue
		}
		setAttr(r.node, "src", r.img.LocalPath)
		imgs = append(imgs, *r.img)
	}

	return render(doc), imgs, nil
}

func fetchAndTransform(srcURL string, ordinal int) (*Image, error) {
	client := &http.Client{Timeout: perImgTimeout}
	req, err := http.NewRequest(http.MethodGet, srcURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 url2epub-images/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxImageBytes {
		return nil, fmt.Errorf("image too large (>%d bytes)", maxImageBytes)
	}

	decoded, err := imaging.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	resized := decoded
	if decoded.Bounds().Dx() > maxWidth {
		resized = imaging.Resize(decoded, maxWidth, 0, imaging.Lanczos)
	}
	gray := imaging.Grayscale(resized)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, gray, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return &Image{
		LocalPath: fmt.Sprintf("images/img-%d.jpg", ordinal),
		Bytes:     buf.Bytes(),
		MediaType: "image/jpeg",
	}, nil
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func setAttr(n *html.Node, key, val string) {
	for i, a := range n.Attr {
		if a.Key == key {
			n.Attr[i].Val = val
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: val})
}

func render(doc *html.Node) string {
	// Find the <body> and render its children, since html.Parse wraps in <html><head><body>.
	var body *html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if body != nil {
			return
		}
		if n.Type == html.ElementNode && n.Data == "body" {
			body = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if body == nil {
		return ""
	}
	var buf bytes.Buffer
	for c := body.FirstChild; c != nil; c = c.NextSibling {
		_ = html.Render(&buf, c)
	}
	return buf.String()
}
