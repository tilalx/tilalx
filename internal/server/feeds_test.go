package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFeed(t *testing.T) {
	status, calls := 500, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(status)
		io.WriteString(w, `[{"content":"a","author":"b","tags":"[]","id":"dropped"}]`)
	}))
	defer srv.Close()
	f := &feed{url: srv.URL, ttl: time.Hour, slim: slim[[]quote]}
	if f.get() != nil || f.get() != nil || calls != 1 {
		t.Error("a failure must be remembered", calls)
	}
	status, f.next = 200, time.Time{}
	if got := string(f.get()); got != `[{"content":"a","author":"b","tags":"[]"}]` {
		t.Error(got)
	}
	f.mu.Lock()
	f.store(nil, errors.New("down"))
	f.mu.Unlock()
	if !json.Valid(f.get()) {
		t.Error("stale content must survive a failure")
	}
}
