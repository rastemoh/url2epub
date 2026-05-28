package main

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/rastemoh/url2epub/internal/epub"
	"github.com/rastemoh/url2epub/internal/extract"
	"github.com/rastemoh/url2epub/internal/fetch"
	"github.com/rastemoh/url2epub/internal/images"
	"github.com/rastemoh/url2epub/internal/slug"
)

const (
	codeOK         = 0
	codeUserErr    = 2
	codeNetwork    = 3
	codeExtraction = 4
	codeWrite      = 5
)

type opts struct {
	outDir     string
	noImages   bool
	authorOver string
	titleOver  string
	verbose    bool
}

func main() {
	var o opts

	flag.StringVar(&o.outDir, "o", ".", "output directory")
	flag.StringVar(&o.outDir, "output", ".", "output directory")
	flag.BoolVar(&o.noImages, "no-images", false, "skip image embedding")
	flag.StringVar(&o.authorOver, "author", "", "override author metadata")
	flag.StringVar(&o.titleOver, "title", "", "override title (single URL only)")
	flag.BoolVar(&o.verbose, "v", false, "verbose logging")
	flag.BoolVar(&o.verbose, "verbose", false, "verbose logging")

	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: url2epub [flags] <url> [<url>...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	urls := flag.Args()
	if len(urls) == 0 {
		flag.Usage()
		os.Exit(codeUserErr)
	}
	if o.titleOver != "" && len(urls) > 1 {
		fmt.Fprintln(os.Stderr, "--title can only be used with a single URL")
		os.Exit(codeUserErr)
	}
	for _, u := range urls {
		if _, err := url.ParseRequestURI(u); err != nil {
			fmt.Fprintf(os.Stderr, "invalid URL %q: %v\n", u, err)
			os.Exit(codeUserErr)
		}
	}
	if err := os.MkdirAll(o.outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create output dir: %v\n", err)
		os.Exit(codeWrite)
	}

	worst := codeOK
	for _, u := range urls {
		code := convertOne(u, o)
		if code > worst {
			worst = code
		}
	}
	os.Exit(worst)
}

func convertOne(rawURL string, o opts) int {
	logf(o.verbose, "fetch %s", rawURL)
	fres, err := fetch.Get(rawURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: fetch: %v\n", rawURL, err)
		return codeNetwork
	}

	logf(o.verbose, "extract")
	article, err := extract.FromHTML(fres.HTML, fres.FinalURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: extract: %v\n", rawURL, err)
		if errors.Is(err, extract.ErrNoContent) {
			return codeExtraction
		}
		return codeExtraction
	}

	if o.titleOver != "" {
		article.Title = o.titleOver
	}
	if o.authorOver != "" {
		article.Byline = o.authorOver
	}

	logf(o.verbose, "process images")
	rewritten, imgs, err := images.Rewrite(article.Content, fres.FinalURL, images.Options{Skip: o.noImages})
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: images: %v\n", rawURL, err)
		return codeExtraction
	}
	article.Content = rewritten

	logf(o.verbose, "build epub")
	out, err := epub.Build(article, imgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: epub: %v\n", rawURL, err)
		return codeExtraction
	}

	base := slug.Make(article.Title)
	path, err := slug.UniquePath(o.outDir, base, ".epub")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: unique path: %v\n", rawURL, err)
		return codeWrite
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "%s: write: %v\n", rawURL, err)
		return codeWrite
	}
	fmt.Println(filepath.Clean(path))
	return codeOK
}

func logf(verbose bool, format string, args ...any) {
	if !verbose {
		return
	}
	fmt.Fprintf(os.Stderr, "[url2epub] "+format+"\n", args...)
}
