package server

import (
	"net/http/httptest"
	"strings"
	"testing/fstest"
)

var testSite = fstest.MapFS{
	"index.html":             {Data: []byte("home")},
	"404.html":               {Data: []byte("missing")},
	"_next/static/app.js":    {Data: []byte("plain")},
	"_next/static/app.js.gz": {Data: []byte("zipped")},
}

var testSources = fstest.MapFS{
	"package.json": {Data: []byte(`{"name":"tilalx"}`)},
	"app/long.txt": {Data: []byte(strings.Repeat("hello\n", 500))},
}

func do(method, target, body string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if len(header) == 2 {
		req.Header.Set(header[0], header[1])
	}
	w := httptest.NewRecorder()
	New(testSite, testSources).ServeHTTP(w, req)
	return w
}
