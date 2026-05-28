package fetch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGet_HappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body>hello</body></html>"))
	}))
	defer srv.Close()

	res, err := Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "hello") {
		t.Errorf("HTML = %q, want to contain 'hello'", res.HTML)
	}
	if res.FinalURL != srv.URL {
		t.Errorf("FinalURL = %q, want %q", res.FinalURL, srv.URL)
	}
}

func TestGet_RejectsNonHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4"))
	}))
	defer srv.Close()

	_, err := Get(srv.URL)
	if err == nil || !strings.Contains(err.Error(), "text/html") {
		t.Errorf("err = %v, want text/html rejection", err)
	}
}

func TestGet_Latin1Decode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=iso-8859-1")
		// "café" in latin-1 is c, a, f, 0xE9
		_, _ = w.Write([]byte{'c', 'a', 'f', 0xE9})
	}))
	defer srv.Close()

	res, err := Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, "café") {
		t.Errorf("HTML = %q, want decoded 'café'", res.HTML)
	}
}

func TestGet_FollowsRedirect(t *testing.T) {
	var finalHits int
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalHits++
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>ok</html>"))
	}))
	defer final.Close()
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, final.URL, http.StatusFound)
	}))
	defer redir.Close()

	res, err := Get(redir.URL)
	if err != nil {
		t.Fatal(err)
	}
	if finalHits != 1 {
		t.Errorf("final server hits = %d, want 1", finalHits)
	}
	if res.FinalURL != final.URL+"/" && res.FinalURL != final.URL {
		t.Errorf("FinalURL = %q, want %q", res.FinalURL, final.URL)
	}
}

func TestGet_RejectsOversizedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		// Write 30 MB, well above the 25 MB cap.
		chunk := make([]byte, 1024*1024)
		for i := 0; i < 30; i++ {
			_, _ = w.Write(chunk)
		}
	}))
	defer srv.Close()

	_, err := Get(srv.URL)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("err = %v, want 'too large' error", err)
	}
}
