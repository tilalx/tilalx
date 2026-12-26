package server

import (
	"compress/gzip"
	"io"
	"net/url"
	"strings"
	"testing"
)

func TestStatic(t *testing.T) {
	if w := do("GET", "/", ""); w.Code != 200 || w.Body.String() != "home" || w.Header().Get("Cache-Control") != noCache {
		t.Error("index", w.Code, w.Body, w.Header())
	}
	if w := do("GET", "/nope", ""); w.Code != 404 || w.Body.String() != "missing" {
		t.Error("404", w.Code, w.Body)
	}
	w := do("GET", "/_next/static/app.js", "", "Accept-Encoding", "gzip")
	if w.Body.String() != "zipped" || w.Header().Get("Content-Encoding") != "gzip" || !strings.Contains(w.Header().Get("Content-Type"), "javascript") || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Error("gzip", w.Body, w.Header())
	}
	if w := do("GET", "/_next/static/app.js", ""); w.Body.String() != "plain" {
		t.Error("plain", w.Body)
	}
}

func TestFile(t *testing.T) {
	if w := do("GET", "/api/file?path=package.json", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"tilalx"`) {
		t.Error(w.Code)
	}
	w := do("GET", "/api/file?path=app/long.txt", "", "Accept-Encoding", "gzip")
	zr, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(zr); !strings.HasPrefix(string(b), "hello") {
		t.Error("gzip body")
	}
	for _, p := range []string{"", "app", "../etc/passwd", "/etc/passwd", "app/../package.json", "yarn.lock"} {
		if w := do("GET", "/api/file?path="+url.QueryEscape(p), ""); w.Code != 404 {
			t.Error(p, w.Code)
		}
	}
}
