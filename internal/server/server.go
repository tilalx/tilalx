// Package server answers the site's requests: the static export and the few endpoints that need a server.
package server

import (
	"compress/gzip"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
)

const noCache = "private, no-cache"

// New serves the static export in out and the contents of sources, the files the site shows about itself.
func New(out, sources fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/data", handleData)
	mux.HandleFunc("GET /api/feeds/{name}", handleFeed)
	mux.HandleFunc("GET /api/contributions/{year}", handleContributions)
	mux.HandleFunc("GET /api/file", func(w http.ResponseWriter, r *http.Request) { handleFile(w, r, sources) })
	mux.HandleFunc("GET /api/search", func(w http.ResponseWriter, r *http.Request) { handleSearch(w, r, sources) })
	mux.HandleFunc("POST /api/fetch", handleFetch)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { serveStatic(w, r, out) })
	return mux
}

func acceptsGzip(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
}

func send(w http.ResponseWriter, r *http.Request, status int, contentType string, body []byte) {
	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Vary", "Accept-Encoding")
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", noCache)
	}
	if len(body) > 1024 && acceptsGzip(r) {
		h.Set("Content-Encoding", "gzip")
		w.WriteHeader(status)
		zw := gzip.NewWriter(w)
		zw.Write(body)
		zw.Close()
		return
	}
	w.WriteHeader(status)
	w.Write(body)
}

func sendJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	send(w, r, status, "application/json", body)
}

func sendError(w http.ResponseWriter, r *http.Request, status int, message string) {
	sendJSON(w, r, status, map[string]string{"error": message})
}
