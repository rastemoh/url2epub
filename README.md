# url2epub

Local CLI that fetches a URL, extracts the main article, and writes a Kindle-friendly `.epub`.

## Install

    go install github.com/rastemoh/url2epub/cmd/url2epub@latest

## Usage

    url2epub https://example.com/some-article

See `url2epub --help` for flags.

## Build

    make build    # builds ./url2epub
    make test     # runs unit tests
    make release  # cross-compiles to dist/
