package server

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

func fakeUI() fstest.MapFS {
	return fstest.MapFS{
		"index.html":  {Data: []byte("<html>SPA-INDEX</html>")},
		"assets/x.js": {Data: []byte("console.log('x')")},
		"favicon.svg": {Data: []byte("<svg/>")},
	}
}

func get(t *testing.T, c *http.Client, url string) (int, string, http.Header) {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func TestSPAFallback(t *testing.T) {
	_, ts, _ := newTestServer(t)

	for _, p := range []string{"/", "/some/path"} {
		code, body, _ := get(t, ts.Client(), ts.URL+p)
		if code != 200 || !strings.Contains(body, "SPA-INDEX") {
			t.Errorf("%s: code=%d body=%q, want index.html", p, code, body)
		}
	}

	code, body, _ := get(t, ts.Client(), ts.URL+"/assets/x.js")
	if code != 200 || !strings.Contains(body, "console.log") {
		t.Errorf("/assets/x.js: code=%d body=%q", code, body)
	}

	// Unknown API-ish paths must never fall back to index.html.
	for _, p := range []string{"/api/nope", "/ws/nope", "/mcp/nope", "/cards/nope"} {
		code, body, hdr := get(t, ts.Client(), ts.URL+p)
		if code != 404 || strings.Contains(body, "SPA-INDEX") {
			t.Errorf("%s: code=%d body=%q, want 404 without index", p, code, body)
		}
		if p == "/api/nope" && !strings.HasPrefix(hdr.Get("Content-Type"), "application/json") {
			t.Errorf("%s: content-type %q, want JSON", p, hdr.Get("Content-Type"))
		}
	}
}

func TestSPAFallbackHostAllowList(t *testing.T) {
	_, ts, _ := newTestServer(t)
	for _, p := range []string{"/", "/some/path", "/assets/x.js"} {
		req, _ := http.NewRequest("GET", ts.URL+p, nil)
		req.Host = "evil.com"
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Errorf("%s with evil Host: code=%d, want 403", p, resp.StatusCode)
		}
	}
}
