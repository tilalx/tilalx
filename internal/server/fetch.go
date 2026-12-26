package server

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	maxFetch     = 20_000
	maxRedirects = 3
)

var (
	errPrivate   = errors.New("Private/loopback URLs are not allowed")
	errRedirects = errors.New("Too many redirects")
	errScheme    = errors.New("Only http/https URLs are allowed")

	privateNets = prefixes("0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
		"192.0.0.0/24", "192.168.0.0/16", "198.18.0.0/15", "224.0.0.0/3", "2001::/32", "2002::/16")
	globalV6 = netip.MustParsePrefix("2000::/3")

	styles  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	scripts = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	tags    = regexp.MustCompile(`<[^>]+>`)
	openTag = regexp.MustCompile(`<[^>]*$`)
	spaces  = regexp.MustCompile(`\s{2,}`)
)

func prefixes(list ...string) (out []netip.Prefix) {
	for _, p := range list {
		out = append(out, netip.MustParsePrefix(p))
	}
	return out
}

func isPrivate(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	return ip.Is6() && !globalV6.Contains(ip) || slices.ContainsFunc(privateNets, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// Runs after DNS resolution, on the address that is really dialled, so redirects and DNS rebinding are covered.
func refusePrivate(_, address string, _ syscall.RawConn) error {
	addr, err := netip.ParseAddrPort(address)
	if err != nil || isPrivate(addr.Addr()) {
		return errPrivate
	}
	return nil
}

var visitorClient = &http.Client{
	Timeout: 8 * time.Second,
	Transport: &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 8 * time.Second, Control: refusePrivate}).DialContext,
		TLSHandshakeTimeout: 8 * time.Second,
		DisableKeepAlives:   true,
		DisableCompression:  true,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > maxRedirects {
			return errRedirects
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return errScheme
		}
		return nil
	},
}

func pageText(html string) string {
	html = styles.ReplaceAllString(html, "")
	html = scripts.ReplaceAllString(html, "")
	html = tags.ReplaceAllString(html, " ")
	html = openTag.ReplaceAllString(html, "")
	return strings.TrimSpace(spaces.ReplaceAllString(html, " "))
}

func handleFetch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err != nil {
		sendError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}
	if in.URL == "" {
		sendError(w, r, http.StatusBadRequest, "Missing url")
		return
	}
	u, err := url.Parse(in.URL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		sendError(w, r, http.StatusBadRequest, errScheme.Error())
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		sendError(w, r, http.StatusBadRequest, "Invalid url")
		return
	}
	req.Header.Set("User-Agent", "TiloPortfolioBot/1.0")
	res, err := visitorClient.Do(req)
	if err != nil {
		sendFetchError(w, r, err)
		return
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxFetch))
	if err != nil {
		sendFetchError(w, r, err)
		return
	}
	contentType := cmp.Or(res.Header.Get("Content-Type"), "text/plain")
	text := string(bytes.ToValidUTF8(body, []byte("\uFFFD")))
	if strings.Contains(contentType, "text/html") {
		text = pageText(text)
	}
	sendJSON(w, r, http.StatusOK, map[string]any{"text": text, "status": res.StatusCode, "contentType": contentType})
}

func sendFetchError(w http.ResponseWriter, r *http.Request, err error) {
	var timeout net.Error
	switch {
	case errors.Is(err, errPrivate):
		sendError(w, r, http.StatusForbidden, errPrivate.Error())
	case errors.Is(err, errRedirects):
		sendError(w, r, http.StatusBadGateway, errRedirects.Error())
	case errors.As(err, &timeout) && timeout.Timeout():
		sendError(w, r, http.StatusBadGateway, "Request timed out")
	default:
		// Drop the "Get <url>:" prefix.
		var wrapped *url.Error
		if errors.As(err, &wrapped) {
			err = wrapped.Err
		}
		sendError(w, r, http.StatusBadGateway, err.Error())
	}
}
