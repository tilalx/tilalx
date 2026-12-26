package server

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPrivate(t *testing.T) {
	for ip, want := range map[string]bool{
		"127.0.0.1": true, "10.1.2.3": true, "172.31.0.1": true, "172.32.0.1": false, "192.168.1.1": true, "169.254.169.254": true,
		"100.64.0.1": true, "0.0.0.0": true, "192.0.0.1": true, "198.19.0.1": true, "224.0.0.1": true, "255.255.255.255": true,
		"8.8.8.8": false, "::1": true, "::": true, "::ffff:127.0.0.1": true, "::ffff:8.8.8.8": false, "fd00::1": true, "fe80::1%eth0": true,
		"64:ff9b::a00:1": true, "2002:7f00:1::": true, "2001:0:1::": true, "2606:4700::1111": false,
	} {
		if isPrivate(netip.MustParseAddr(ip)) != want {
			t.Error(ip, !want)
		}
	}
	// A real listener on loopback, by address, by name and in odd notation.
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	for _, u := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1), "http://[::1]/", "http://[::ffff:127.0.0.1]/"} {
		if w := do("POST", "/api/fetch", `{"url":"`+u+`"}`); w.Code != 403 {
			t.Error(u, w.Code, w.Body)
		}
	}
	for _, body := range []string{"", "{}", `{"url":"file:///etc/passwd"}`, `{"url":"http://"}`} {
		if w := do("POST", "/api/fetch", body); w.Code != 400 {
			t.Error(body, w.Code)
		}
	}
}

func TestPageText(t *testing.T) {
	if got := pageText("<STYLE>a{}</STYLE><p>Hi\n\n<b>you</b></p><script>\nx</script><a hre"); got != "Hi you" {
		t.Errorf("%q", got)
	}
}
