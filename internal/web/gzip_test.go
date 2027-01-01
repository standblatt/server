package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestCompress checks which responses are compressed and that the body survives.
func TestCompress(t *testing.T) {
	body := strings.Repeat("standblatt ", 500)
	for name, c := range map[string]struct {
		method, accept, contentType string
		status                      int
		want                        bool
	}{
		"json":           {"GET", "gzip, br", "application/json", 200, true},
		"problem":        {"GET", "gzip", "application/problem+json", 422, false},
		"script":         {"GET", "gzip", "text/javascript; charset=utf-8", 200, true},
		"pdf":            {"GET", "gzip", "application/pdf", 200, false},
		"not accepted":   {"GET", "", "application/json", 200, false},
		"head":           {"HEAD", "gzip", "application/json", 200, false},
		"partial":        {"GET", "gzip", "text/css", 206, false},
		"without a type": {"GET", "gzip", "", 200, false},
	} {
		h := compress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.contentType != "" {
				w.Header().Set("Content-Type", c.contentType)
			}
			w.WriteHeader(c.status)
			io.WriteString(w, body)
		}))
		req := httptest.NewRequest(c.method, "/", nil)
		req.Header.Set("Accept-Encoding", c.accept)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get("Content-Encoding") == "gzip"; got != c.want || rec.Code != c.status {
			t.Errorf("%s: compressed %v, status %d", name, got, rec.Code)
			continue
		}
		var r io.Reader = rec.Body
		if c.want {
			var err error
			if r, err = gzip.NewReader(rec.Body); err != nil {
				t.Fatal(err)
			}
		}
		if b, err := io.ReadAll(r); err != nil || string(b) != body {
			t.Errorf("%s: body changed (%d bytes, %v)", name, len(b), err)
		}
	}
}
