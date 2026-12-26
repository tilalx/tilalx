package server

import (
	"context"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	maxQuery     = 200
	maxMatches   = 2000
	searchBudget = time.Second
)

var (
	searchSlots = make(chan struct{}, 4)
	binaryFile  = regexp.MustCompile(`(?i)\.(woff2?|ttf|png|jpe?g|ico)$`)
)

type match struct {
	Line  int    `json:"line"`
	Text  string `json:"text"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type result struct {
	Path    string  `json:"path"`
	Matches []match `json:"matches"`
}

func handleSearch(w http.ResponseWriter, r *http.Request, sources fs.FS) {
	q := r.URL.Query()
	source := q.Get("q")
	if source == "" || len(utf16.Encode([]rune(source))) > maxQuery {
		sendJSON(w, r, http.StatusOK, []result{})
		return
	}
	if q.Get("regex") != "1" {
		source = regexp.QuoteMeta(source)
	}
	if q.Get("word") == "1" {
		source = `\b(?:` + source + `)\b`
	}
	if q.Get("case") != "1" {
		source = "(?i)" + source
	}
	re, err := regexp.Compile(source)
	if err != nil {
		sendError(w, r, http.StatusOK, err.Error())
		return
	}
	select {
	case searchSlots <- struct{}{}:
		defer func() { <-searchSlots }()
	default:
		sendError(w, r, http.StatusOK, "Search is busy. Try again in a moment.")
		return
	}
	results, err := search(r.Context(), sources, re)
	if err != nil {
		sendError(w, r, http.StatusOK, "Search took too long. Try a simpler pattern.")
		return
	}
	sendJSON(w, r, http.StatusOK, results)
}

func search(ctx context.Context, fsys fs.FS, re *regexp.Regexp) ([]result, error) {
	ctx, cancel := context.WithTimeout(ctx, searchBudget)
	defer cancel()
	results, total := []result{}, 0
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || binaryFile.MatchString(name) {
			return err
		}
		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		var matches []match
		n := 0
		for line := range strings.SplitSeq(string(body), "\n") {
			n++
			// Go's regexp is linear in the line length, so checking between lines is enough.
			if ctx.Err() != nil {
				return ctx.Err()
			}
			for _, m := range re.FindAllStringIndex(line, maxMatches-total) {
				if m[0] == m[1] {
					continue
				}
				matches = append(matches, clip(line, n, m[0], m[1]))
				total++
			}
			if total >= maxMatches {
				break
			}
		}
		if matches != nil {
			results = append(results, result{name, matches})
		}
		if total >= maxMatches {
			return fs.SkipAll
		}
		return nil
	})
	return results, err
}

// Cuts long lines around the match. The browser counts in UTF-16 units.
func clip(line string, n, start, end int) match {
	from, to := max(0, start-100), min(len(line), end+300)
	for from > 0 && !utf8.RuneStart(line[from]) {
		from--
	}
	for to < len(line) && !utf8.RuneStart(line[to]) {
		to++
	}
	units := func(s string) int { return len(utf16.Encode([]rune(s))) }
	lead := units(line[from:start])
	return match{Line: n, Text: line[from:to], Start: lead, End: lead + units(line[start:end])}
}
