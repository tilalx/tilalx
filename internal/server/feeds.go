package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const maxUpstream = 8 << 20

// An upstream response, reduced to the fields of a Go type. Stale content is served while it refreshes.
type feed struct {
	url  string
	ttl  time.Duration
	slim func([]byte) (json.RawMessage, error)

	mu   sync.Mutex
	body json.RawMessage
	next time.Time
}

func slim[T any](b []byte) (json.RawMessage, error) {
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

func (f *feed) load() (json.RawMessage, error) {
	client := http.Client{Timeout: 4 * time.Second}
	res, err := client.Get(f.url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", f.url, res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxUpstream))
	if err != nil {
		return nil, err
	}
	return f.slim(b)
}

func (f *feed) store(body json.RawMessage, err error) {
	if err != nil {
		log.Print("feed: ", err)
		f.next = time.Now().Add(min(f.ttl, time.Minute))
		return
	}
	f.body, f.next = body, time.Now().Add(f.ttl)
}

// Nil if the upstream has never answered.
func (f *feed) get() json.RawMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	if time.Now().Before(f.next) {
		return f.body
	}
	if f.body == nil {
		f.store(f.load())
		return f.body
	}
	f.next = time.Now().Add(f.ttl) // Only this request refreshes.
	go func() {
		body, err := f.load()
		f.mu.Lock()
		defer f.mu.Unlock()
		f.store(body, err)
	}()
	return f.body
}

type quote struct {
	Content string `json:"content"`
	Author  string `json:"author"`
	Tags    string `json:"tags"`
}

type memes struct {
	Memes []struct {
		URL       string   `json:"url"`
		Preview   []string `json:"preview"`
		Title     string   `json:"title"`
		PostLink  string   `json:"postLink"`
		Subreddit string   `json:"subreddit"`
		Author    string   `json:"author"`
		Ups       int      `json:"ups"`
	} `json:"memes"`
}

type repo struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Language    *string `json:"language"`
	Stars       int     `json:"stargazers_count"`
	PushedAt    string  `json:"pushed_at"`
	Fork        bool    `json:"fork"`
	HTMLURL     string  `json:"html_url"`
}

type commit struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Commit  struct {
		Message string `json:"message"`
		Author  struct {
			Name string `json:"name"`
			Date string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

func newMemeFeed(sub string) *feed {
	return &feed{url: "https://meme-api.aelx.de/gimme/" + sub + "50?nsfw=false&spoiler=false", ttl: time.Minute, slim: slim[memes]}
}

var (
	quoteFeed = &feed{url: "https://quotes.aelx.de/random?count=50", ttl: time.Minute, slim: slim[[]quote]}
	memeFeed  = newMemeFeed("")
	// Unauthenticated GitHub API allows 60 requests/hour per IP.
	repoFeed   = &feed{url: "https://api.github.com/users/tilalx/repos?sort=pushed&per_page=100", ttl: time.Hour, slim: slim[[]repo]}
	commitFeed = &feed{url: "https://api.github.com/repos/tilalx/tilalx/commits?per_page=15", ttl: time.Hour, slim: slim[[]commit]}

	// Same list as MEME_SUBREDDITS in app/workbench/paths.ts.
	subFeeds = map[string]*feed{}

	yearsMu   sync.Mutex
	yearFeeds = map[int]*feed{}
)

func init() {
	for _, sub := range []string{"ProgrammerHumor", "linuxmemes", "memes", "wholesomememes", "me_irl", "dankmemes"} {
		subFeeds[sub] = newMemeFeed(sub + "/")
	}
}

func handleData(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Quotes  json.RawMessage `json:"quotes"`
		Memes   json.RawMessage `json:"memes"`
		Repos   json.RawMessage `json:"repos"`
		Commits json.RawMessage `json:"commits"`
	}
	var wg sync.WaitGroup
	wg.Go(func() { data.Quotes = quoteFeed.get() })
	wg.Go(func() { data.Memes = memeFeed.get() })
	wg.Go(func() { data.Repos = repoFeed.get() })
	wg.Go(func() { data.Commits = commitFeed.get() })
	wg.Wait()
	sendJSON(w, r, http.StatusOK, data)
}

func handleFeed(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("name") {
	case "quotes":
		sendJSON(w, r, http.StatusOK, quoteFeed.get())
	case "memes":
		f := subFeeds[r.URL.Query().Get("sub")]
		if f == nil {
			f = memeFeed
		}
		sendJSON(w, r, http.StatusOK, f.get())
	default:
		sendJSON(w, r, http.StatusNotFound, nil)
	}
}

func handleContributions(w http.ResponseWriter, r *http.Request) {
	current := time.Now().Year()
	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil || year < 2010 || year > current {
		sendJSON(w, r, http.StatusBadRequest, nil)
		return
	}
	yearsMu.Lock()
	f := yearFeeds[year]
	if f == nil {
		f = &feed{
			url:  fmt.Sprintf("https://github-contributions-api.jogruber.de/v4/tilalx?y=%d", year),
			ttl:  time.Hour,
			slim: slim[json.RawMessage],
		}
		yearFeeds[year] = f
	}
	yearsMu.Unlock()
	body := f.get()
	if body == nil {
		sendJSON(w, r, http.StatusBadGateway, nil)
		return
	}
	if year < current {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600, s-maxage=3600")
	}
	sendJSON(w, r, http.StatusOK, body)
}
