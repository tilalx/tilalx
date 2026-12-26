package server

import (
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSearch(t *testing.T) {
	files := fstest.MapFS{"a.txt": {Data: []byte("x\n😀 Ünï foo food " + strings.Repeat("é", 400))}, "b.png": {Data: []byte("foo")}}
	got, err := search(t.Context(), files, regexp.MustCompile(`(?i)\b(?:FOO)\b`))
	if err != nil || len(got) != 1 || len(got[0].Matches) != 1 {
		t.Fatal(got, err)
	}
	// 😀 is two UTF-16 units.
	if m := got[0].Matches[0]; m.Line != 2 || m.Start != 7 || m.End != 10 || strings.ContainsRune(m.Text, '\uFFFD') {
		t.Error(m)
	}
	if got, _ := search(t.Context(), files, regexp.MustCompile(`z*`)); len(got) != 0 {
		t.Error("empty matches", got)
	}
	if w := do("GET", "/api/search?regex=1&q=(", ""); !strings.Contains(w.Body.String(), `"error"`) {
		t.Error(w.Body)
	}
	if w := do("GET", "/api/search?q=", ""); w.Body.String() != "[]" {
		t.Error(w.Body)
	}
}
