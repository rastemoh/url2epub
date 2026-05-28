// Package extract wraps go-readability to produce an Article from raw HTML.
package extract

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	readability "github.com/go-shiori/go-readability"
)

// ErrNoContent is returned when extraction yields too little content to be useful.
var ErrNoContent = errors.New("extraction produced no usable content")

const minWords = 200

// FromHTML parses rawHTML (already charset-decoded) and returns an Article.
// finalURL is the post-redirect URL of the source; used to resolve relative refs.
func FromHTML(rawHTML, finalURL string) (Article, error) {
	parsedURL, err := url.Parse(finalURL)
	if err != nil {
		return Article{}, fmt.Errorf("parse url: %w", err)
	}
	r, err := readability.FromReader(strings.NewReader(rawHTML), parsedURL)
	if err != nil {
		return Article{}, fmt.Errorf("readability: %w", err)
	}
	if wc := approxWords(r.Content); wc < minWords {
		return Article{}, fmt.Errorf("%w (%d words)", ErrNoContent, wc)
	}
	var published time.Time
	if r.PublishedTime != nil {
		published = r.PublishedTime.UTC()
	}
	return Article{
		Title:       strings.TrimSpace(r.Title),
		Byline:      strings.TrimSpace(r.Byline),
		Content:     r.Content,
		Lang:        strings.TrimSpace(r.Language),
		PublishedAt: published,
		SourceURL:   finalURL,
	}, nil
}

func approxWords(html string) int {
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
