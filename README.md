# url2epub

A local CLI that fetches a URL, extracts the main article content, and writes
a Kindle-friendly `.epub` you can side-load onto your e-reader.

## Install

    go install github.com/rastemoh/url2epub/cmd/url2epub@latest

Or build from source:

    git clone https://github.com/rastemoh/url2epub
    cd url2epub
    make build

## Usage

    url2epub https://www.example.com/some-article
    url2epub -o ~/Documents/Reading "https://blog.example.com/post"
    url2epub --no-images "https://text-only.example.com/article"
    url2epub --title "My Custom Title" "https://example.com/x"

Flags:

| Flag | Default | Description |
|------|---------|-------------|
| `-o`, `--output DIR` | `.` | Output directory |
| `--no-images` | `false` | Skip image embedding |
| `--author NAME` | (from byline) | Override author metadata |
| `--title TITLE` | (extracted) | Override title (single URL only) |
| `-v`, `--verbose` | `false` | Log each pipeline stage to stderr |

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | User error (bad URL, conflicting flags) |
| 3 | Network error (timeout, DNS, non-2xx, wrong content type) |
| 4 | Extraction error (too little usable content) |
| 5 | Write error (output dir, disk) |

When multiple URLs are passed, each is processed independently; the exit code
is the highest seen.

## Sending to Kindle

The tool only produces files locally. To get them on your device:

- **USB:** plug your Kindle in, copy the `.epub` into the `documents/` folder.
- **Send-to-Kindle:** email the `.epub` to your `@kindle.com` address. Modern
  Kindles accept EPUB natively.
- **Calibre:** drop into the Calibre library and send wirelessly.

## Limitations

- Does not execute JavaScript — sites that render content client-side will
  produce empty or poor extractions.
- No login/cookie handling — paywalled or auth-gated content will fail.
- One article at a time. No multi-page stitching, no library index.
- Article publication date is extracted but not written to EPUB metadata.
- `data:` URI and SVG images are dropped, not embedded.

## Development

    make test     # unit tests
    make e2e      # end-to-end (requires network)
    make release  # cross-compile to dist/

The implementation is a five-stage pipeline:
`fetch → extract → rewriteImages → buildEpub → writeFile`.
See `docs/superpowers/specs/2026-05-28-url2epub-design.md` for the design.
