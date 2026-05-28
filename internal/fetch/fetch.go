// Package fetch performs an HTTP GET, follows redirects, enforces text/html,
// and decodes the body to UTF-8 using the response charset.
package fetch

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

// UserAgent is sent on every request. Many sites reject the default Go UA.
const UserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 url2epub/1.0"

// maxBodyBytes is the limit for response body size (25 MB) to prevent OOM attacks.
const maxBodyBytes = 25 * 1024 * 1024

// Result is the outcome of a successful fetch.
type Result struct {
	HTML     string
	FinalURL string
}

// Get fetches url and returns the decoded HTML and the final post-redirect URL.
// Errors on non-2xx, non-text/html, or transport failures.
func Get(url string) (Result, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects (%d)", len(via))
			}
			return nil
		},
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Result{}, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, fmt.Errorf("http status %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.Contains(strings.ToLower(ct), "text/html") &&
		!strings.Contains(strings.ToLower(ct), "application/xhtml") {
		return Result{}, fmt.Errorf("unsupported content-type %q (want text/html)", ct)
	}

	reader, err := charset.NewReader(resp.Body, ct)
	if err != nil {
		return Result{}, fmt.Errorf("charset reader: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxBodyBytes+1))
	if err != nil {
		return Result{}, fmt.Errorf("read body: %w", err)
	}
	if len(body) > maxBodyBytes {
		return Result{}, fmt.Errorf("response body too large (>%d bytes)", maxBodyBytes)
	}
	return Result{HTML: string(body), FinalURL: resp.Request.URL.String()}, nil
}
