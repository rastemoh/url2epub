package extract

import "time"

// Article is the domain object passed between pipeline stages.
type Article struct {
	Title       string
	Byline      string
	Content     string // sanitized HTML
	Lang        string
	PublishedAt time.Time
	SourceURL   string
}
