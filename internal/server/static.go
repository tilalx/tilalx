package server

import (
	"cmp"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func init() {
	for ext, typ := range map[string]string{".ttf": "font/ttf", ".woff": "font/woff", ".woff2": "font/woff2", ".txt": "text/plain; charset=utf-8", ".map": "application/json"} {
		mime.AddExtensionType(ext, typ)
	}
}

func openFile(fsys fs.FS, name string) (fs.File, fs.FileInfo) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, nil
	}
	if info, err := f.Stat(); err == nil && info.Mode().IsRegular() {
		return f, info
	}
	f.Close()
	return nil, nil
}

func serveStatic(w http.ResponseWriter, r *http.Request, out fs.FS) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	f, info := openFile(out, name)
	if f == nil {
		page, err := fs.ReadFile(out, "404.html")
		if err != nil {
			page = []byte("Not found")
		}
		send(w, r, http.StatusNotFound, "text/html; charset=utf-8", page)
		return
	}
	defer func() { f.Close() }()

	h := w.Header()
	h.Set("Content-Type", cmp.Or(mime.TypeByExtension(path.Ext(name)), "application/octet-stream"))
	h.Set("Vary", "Accept-Encoding")
	h.Set("Cache-Control", noCache)
	if strings.HasPrefix(name, "_next/static/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	// The image build puts a .gz next to every file worth compressing.
	if acceptsGzip(r) {
		if zf, zinfo := openFile(out, name+".gz"); zf != nil {
			f.Close()
			f, info = zf, zinfo
			h.Set("Content-Encoding", "gzip")
		}
	}
	http.ServeContent(w, r, name, info.ModTime(), f.(io.ReadSeeker))
}

func handleFile(w http.ResponseWriter, r *http.Request, sources fs.FS) {
	body, err := fs.ReadFile(sources, r.URL.Query().Get("path"))
	if err != nil {
		send(w, r, http.StatusNotFound, "text/plain; charset=utf-8", []byte("Not found"))
		return
	}
	send(w, r, http.StatusOK, "text/plain; charset=utf-8", body)
}
