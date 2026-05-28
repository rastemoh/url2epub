# url2epub — Design

**Status:** Approved
**Date:** 2026-05-28
**Owner:** mohammad@recyclecoach.com

## Purpose

A local command-line tool that takes a URL, extracts the main article content,
and produces a clean `.epub` file suitable for reading on a Kindle e-reader.
Single static binary, no runtime dependencies.

## Non-goals

- Auto-sending to Kindle (Send-to-Kindle email). User handles transfer.
- Paywall bypass, login, or cookie-jar handling.
- JavaScript rendering. Sites that require client-side rendering are out of
  scope for v1; a `--render` flag may be added later.
- Multi-page article stitching (following "next" links to assemble a series).
- A library or index of past conversions.

## Primary use cases

- Long-form blog posts (personal blogs, Substack, Medium).
- Technical posts containing fenced code blocks.

## Architecture

Single Go binary, `url2epub`, organized as a thin CLI wrapping a sequential
in-process pipeline.

### CLI

```
url2epub [flags] <url> [<url>...]

Flags:
  -o, --output DIR     Output directory (default: current dir)
      --no-images      Skip image embedding
      --author NAME    Override author metadata
      --title TITLE    Override title (only valid with a single URL)
  -v, --verbose        Log each pipeline stage to stderr
```

Each URL produces one `.epub` named `<slugified-title>.epub` in the output
directory. Multiple URLs produce multiple files; the tool does not bundle.

### Pipeline

The pipeline is five sequential stages. The `Article` struct is the only type
that crosses stage boundaries, keeping each stage independently testable and
swappable.

```
fetch(url)               → rawHTML, finalURL, contentType
extract(html, finalURL)  → Article{title, byline, content, lang, publishedAt}
rewriteImages(article)   → Article (content rewritten), []Image (bytes + path)
buildEpub(article, imgs) → []byte
writeFile(bytes, dir)
```

`Image` is a small struct `{LocalPath string; Bytes []byte; MediaType string}`.
The image transformation happens inside `rewriteImages`; the resulting
`[]Image` is passed alongside the `Article` to `buildEpub`, which embeds each
image and references it from the rewritten HTML.

### Package layout

```
url2epub/
  cmd/url2epub/main.go     # flag parsing, orchestration, exit codes
  internal/fetch/          # HTTP + charset decoding
  internal/extract/        # go-readability wrapper, Article type
  internal/images/         # download, transform, embed
  internal/epub/           # buildEpub(Article) → bytes
  internal/slug/           # filename slugification
  testdata/
    pages/                 # saved real-world HTML fixtures
    golden/                # expected extracted text / epub manifest snapshots
  go.mod
  README.md
  Makefile                 # build, test, install, cross-compile
```

## Component details

### fetch

- Uses `net/http` with a 15-second per-request timeout.
- Follows up to 10 redirects; returns the final URL so relative image URLs can
  be resolved correctly.
- Sends a browser-like `User-Agent` header (many sites 403 the default Go UA).
- Accepts `text/html` only. Other content types (PDF, image, JSON) return a
  clear error and a non-zero exit code.
- Decodes the response body using the charset from the `Content-Type` header,
  falling back to detection from `<meta charset>` via
  `golang.org/x/net/html/charset`.

### extract

- Wraps `github.com/go-shiori/go-readability` (`FromReader`).
- Returns a domain `Article` struct rather than the upstream type, so the
  extractor can be swapped later without touching downstream code.
- If extraction returns empty content or fewer than 200 words, fails with
  `extraction produced no usable content` and exit code 4. Does **not** write
  a garbage EPUB.
- Preserves `<pre>` and `<code>` blocks (Readability already does; a fixture
  test asserts this).

### images

- Resolves relative `src` URLs against the final fetched URL.
- Downloads concurrently with a cap of 5 in flight.
- Per-image limits: 10-second timeout, 10 MB max body size.
- Transform pipeline per image: decode → resize to max 1200 px wide
  (preserving aspect) → convert to grayscale → re-encode JPEG at quality 75.
- Single-image failures are non-fatal: log a warning, drop the `<img>` tag,
  continue building the EPUB.
- `data:` URIs are decoded and embedded as-is (subject to the same transform).
- SVG: rasterized via `oksvg` if straightforward; otherwise skipped with a
  warning. (Kindle e-ink renders SVG poorly.)
- When `--no-images` is set, all `<img>` tags are stripped and no downloads
  occur.

### epub

- Uses `github.com/go-shiori/go-epub`.
- Embeds a small CSS block to render `<pre>`/`<code>` in a monospace font and
  to wrap long lines (Kindle screens are narrow).
- No cover image (per-article cost outweighs the benefit; the Kindle library
  view shows the title).

### Metadata

| Field    | Source                                                 |
|----------|--------------------------------------------------------|
| Title    | Extracted article title; overridable via `--title`     |
| Author   | Extracted byline if present, else site hostname; `--author` overrides |
| Language | `<html lang>` attribute, fallback `en`                 |
| Date     | Extracted `publishedAt` if present, else current date  |

### slug

Filename slugification: lowercase, replace non-`[a-z0-9]` runs with `-`, trim,
truncate to 80 characters. Appends `-1`, `-2`, … on collision in the output
directory.

## Error handling and exit codes

| Code | Meaning                                                  |
|------|----------------------------------------------------------|
| 0    | Success (all URLs converted)                             |
| 2    | User error (bad URL syntax, conflicting flags)           |
| 3    | Network error (timeout, DNS, non-2xx HTTP, wrong type)   |
| 4    | Extraction error (too short, no content)                 |
| 5    | Write error (output dir unwritable, disk full)           |

When multiple URLs are supplied, each is processed independently; the
exit code is the highest code encountered. Errors are written to stderr with
the offending URL prefixed.

## Testing

### Unit tests

- Per-package, table-driven, using `testdata/pages/*.html` as fixtures.
- HTTP is mocked with `net/http/httptest`. No real network in unit tests.

### Fixtures

Captured real-world HTML for:
- 2–3 Substack posts.
- One Medium post.
- One technical blog with code blocks (e.g. a Julia Evans post).
- One image-heavy post.

### Assertions

- **Extraction:** title matches expected; word count above threshold; `<pre>`
  blocks preserved; no nav/footer/related-articles cruft leaked into content.
- **EPUB:** unzip output and assert `content.opf` metadata, presence of
  `nav.xhtml`, and that image manifest entries match the rewritten `<img>`
  references.
- **Images:** in-memory `httptest.Server` serves fixed bytes; verify resize,
  grayscale, and JPEG re-encoding.

### End-to-end test

A single E2E test guarded by `-tags=e2e` hits one stable URL (e.g. a known
archive.org snapshot) so CI does not break when live sites change.

## Distribution

- `go install github.com/<owner>/url2epub/cmd/url2epub@latest` produces a
  working install.
- Makefile target `make release` cross-compiles for darwin/amd64,
  darwin/arm64, linux/amd64, linux/arm64, windows/amd64.

## Future work (not in v1)

- `--render` flag that drives headless Chrome via `chromedp` for JS-rendered
  pages.
- `--send-to-kindle EMAIL` flag that mails the EPUB via configured SMTP.
- Multi-page stitching (follow `rel="next"`).
- A small local index of past conversions for de-duplication.
