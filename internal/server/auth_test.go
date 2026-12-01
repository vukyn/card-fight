package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/auth"
	"github.com/vukyn/card-fight/internal/store"
)

// The server tests share one account database and one session: an argon2id hash
// per test would make the package slow, and the sessions table does not care
// which httptest server presents the cookie.
var (
	sharedAuthOnce  sync.Once
	sharedAuth      *auth.Service
	sharedAuthToken string
	sharedAuthDir   string
	sharedAuthDB    *bun.DB
	sharedAuthErr   error
)

// Test values, not credentials (named so secret scanners and readers see that).
const (
	fixturePassword      = "fixture-value-not-a-credential"
	fixtureOtherPassword = "fixture-value-not-a-credential-other"
	fixtureWrongPassword = "fixture-value-not-a-credential-wrong"
)

func testAuth(t *testing.T) (*auth.Service, string) {
	t.Helper()
	sharedAuthOnce.Do(func() {
		sharedAuthDir, sharedAuthErr = os.MkdirTemp("", "cardfight-auth")
		if sharedAuthErr != nil {
			return
		}
		db, err := store.Open(sharedAuthDir)
		if err != nil {
			sharedAuthErr = err
			return
		}
		sharedAuthDB = db
		sharedAuth = auth.New(db)
		_, sharedAuthToken, sharedAuthErr = sharedAuth.Register(context.Background(), "tester", fixturePassword)
	})
	if sharedAuthErr != nil {
		t.Fatal(sharedAuthErr)
	}
	return sharedAuth, sharedAuthToken
}

// serve starts s behind the session gate and logs ts.Client() in: its cookie jar
// carries a valid cf_session, so tests use ts.Client() for every request.
func serve(t *testing.T, s *Server) *httptest.Server {
	t.Helper()
	svc, token := testAuth(t)
	if s.cfg.Auth == nil {
		s.cfg.Auth = svc
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(ts.URL)
	jar.SetCookies(u, []*http.Cookie{{Name: sessionCookie, Value: token, Path: "/"}})
	ts.Client().Jar = jar
	return ts
}

// authServer is a server with its own fresh account database and a client with
// no cookie (the jar fills as the routes set cookies).
func authServer(t *testing.T) (*Server, *httptest.Server, *http.Client) {
	t.Helper()
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	pool, decks := testDecks()
	imagesDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(imagesDir, "wolf.webp"), []byte("RIFFwolf"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(Config{RunsDir: t.TempDir(), UI: fakeUI(), ImagesDir: imagesDir, Auth: auth.New(db)}, pool, decks, &fakeLauncher{})
	s.SetMCPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(s.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return s, ts, &http.Client{Jar: jar}
}

func authPost(t *testing.T, c *http.Client, url, contentType, body string) (*http.Response, map[string]string) {
	t.Helper()
	resp, err := c.Post(url, contentType, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]string{}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func authGet(t *testing.T, c *http.Client, url string) (*http.Response, map[string]string) {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]string{}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func sessionSetCookie(t *testing.T, resp *http.Response) string {
	t.Helper()
	for _, line := range resp.Header.Values("Set-Cookie") {
		if strings.HasPrefix(line, sessionCookie+"=") {
			return line
		}
	}
	t.Fatalf("no %s Set-Cookie in %v", sessionCookie, resp.Header.Values("Set-Cookie"))
	return ""
}

func TestAuthRegisterSetsCookieAndMe(t *testing.T) {
	_, ts, c := authServer(t)
	resp, out := authPost(t, c, ts.URL+"/api/auth/register", "application/json", `{"username":" Bob ","password":"`+fixturePassword+`"}`)
	if resp.StatusCode != http.StatusCreated || out["username"] != "bob" {
		t.Fatalf("register: %d %v", resp.StatusCode, out)
	}
	line := sessionSetCookie(t, resp)
	for _, want := range []string{"HttpOnly", "SameSite=Strict", "Path=/", "Max-Age=2592000"} {
		if !strings.Contains(line, want) {
			t.Errorf("Set-Cookie %q lacks %q", line, want)
		}
	}
	if strings.Contains(strings.ToLower(line), "secure") {
		t.Errorf("Set-Cookie %q is Secure (plain-HTTP loopback)", line)
	}
	resp, out = authGet(t, c, ts.URL+"/api/auth/me")
	if resp.StatusCode != http.StatusOK || out["username"] != "bob" {
		t.Fatalf("me: %d %v", resp.StatusCode, out)
	}
}

func TestAuthLoginErrors(t *testing.T) {
	_, ts, c := authServer(t)
	if resp, out := authPost(t, c, ts.URL+"/api/auth/register", "application/json", `{"username":"bob","password":"`+fixturePassword+`"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d %v", resp.StatusCode, out)
	}
	anon := &http.Client{}
	resp, out := authPost(t, anon, ts.URL+"/api/auth/login", "application/json", `{"username":"bob","password":"`+fixtureWrongPassword+`"}`)
	if resp.StatusCode != http.StatusUnauthorized || out["error"] != "Sai tên đăng nhập hoặc mật khẩu" {
		t.Fatalf("wrong password: %d %v", resp.StatusCode, out)
	}
	if lines := resp.Header.Values("Set-Cookie"); len(lines) != 0 {
		t.Fatalf("failed login set a cookie: %v", lines)
	}
	resp, out = authPost(t, anon, ts.URL+"/api/auth/login", "application/json", `{"username":"nobody","password":"`+fixturePassword+`"}`)
	if resp.StatusCode != http.StatusUnauthorized || out["error"] != "Sai tên đăng nhập hoặc mật khẩu" {
		t.Fatalf("unknown user: %d %v", resp.StatusCode, out)
	}
	resp, out = authPost(t, anon, ts.URL+"/api/auth/register", "application/json", `{"username":"BOB","password":"`+fixtureOtherPassword+`"}`)
	if resp.StatusCode != http.StatusConflict || out["error"] != "Tên đăng nhập đã có người dùng" {
		t.Fatalf("duplicate: %d %v", resp.StatusCode, out)
	}
	resp, out = authPost(t, anon, ts.URL+"/api/auth/login", "application/json", `{"username":"Bob ","password":"`+fixturePassword+`"}`)
	if resp.StatusCode != http.StatusOK || out["username"] != "bob" {
		t.Fatalf("login: %d %v", resp.StatusCode, out)
	}
	sessionSetCookie(t, resp)
}

func TestAuthRegisterValidation(t *testing.T) {
	_, ts, c := authServer(t)
	for _, tc := range []struct{ body, want string }{
		{`{"username":"ab","password":"` + fixturePassword + `"}`, "Tên đăng nhập 3–20 ký tự: chữ thường, số, _"},
		{`{"username":"bob!","password":"` + fixturePassword + `"}`, "Tên đăng nhập 3–20 ký tự: chữ thường, số, _"},
		{`{"username":"bob","password":"short"}`, "Mật khẩu 8–72 ký tự"},
	} {
		resp, out := authPost(t, c, ts.URL+"/api/auth/register", "application/json", tc.body)
		if resp.StatusCode != http.StatusBadRequest || out["error"] != tc.want {
			t.Errorf("%s: %d %v", tc.body, resp.StatusCode, out)
		}
	}
}

func TestAuthRoutesGuardContentTypeAndSize(t *testing.T) {
	_, ts, c := authServer(t)
	for _, route := range []string{"register", "login", "logout"} {
		resp, _ := authPost(t, c, ts.URL+"/api/auth/"+route, "text/plain", `{"username":"bob","password":"`+fixturePassword+`"}`)
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Errorf("%s text/plain: %d", route, resp.StatusCode)
		}
	}
	big := `{"username":"bob","password":"` + fixturePassword + `","pad":"` + strings.Repeat("x", maxCreateBody) + `"}`
	for _, route := range []string{"register", "login"} {
		resp, _ := authPost(t, c, ts.URL+"/api/auth/"+route, "application/json", big)
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Errorf("%s oversized: %d", route, resp.StatusCode)
		}
	}
}

func TestAuthGateWithoutCookie(t *testing.T) {
	_, ts, c := authServer(t)
	for _, req := range []struct{ method, path string }{
		{"GET", "/api/decks"},
		{"GET", "/api/cards"},
		{"GET", "/api/keywords"},
		{"GET", "/api/factions"},
		{"GET", "/api/tags"},
		{"POST", "/api/matches"},
		{"GET", "/api/packs"},
		{"POST", "/api/packs/x/open"},
		{"GET", "/api/nope"},
		{"GET", "/api/auth/../decks"},
		{"GET", "/api/auth/me"},
	} {
		var resp *http.Response
		var out map[string]string
		if req.method == "POST" {
			resp, out = authPost(t, c, ts.URL+req.path, "application/json", `{"human_deck":"balanced","agent_deck":"aggro"}`)
		} else {
			resp, out = authGet(t, c, ts.URL+req.path)
		}
		if resp.StatusCode != http.StatusUnauthorized || out["error"] != "Chưa đăng nhập" {
			t.Errorf("%s %s: %d %v", req.method, req.path, resp.StatusCode, out)
		}
	}
	// A forged cookie is no session either.
	forged := &http.Request{Method: "GET", Header: http.Header{}}
	forged.URL, _ = url.Parse(ts.URL + "/api/decks")
	forged.AddCookie(&http.Cookie{Name: sessionCookie, Value: "not-a-session"})
	fresp, err := http.DefaultClient.Do(forged)
	if err != nil {
		t.Fatal(err)
	}
	fresp.Body.Close()
	if fresp.StatusCode != http.StatusUnauthorized {
		t.Errorf("forged cookie: %d", fresp.StatusCode)
	}
}

func TestAuthGateRefusesWSBeforeUpgrade(t *testing.T) {
	_, ts, _ := authServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, resp, err := websocket.Dial(ctx, "ws"+ts.URL[4:]+"/ws/matches/x", nil)
	if err == nil {
		conn.CloseNow()
		t.Fatal("WS accepted without a session")
	}
	if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		code := 0
		if resp != nil {
			code = resp.StatusCode
		}
		t.Fatalf("WS without cookie: %d (%v)", code, err)
	}
}

func TestAuthCookieOpensGateAndLogoutCloses(t *testing.T) {
	_, ts, c := authServer(t)
	resp, _ := authPost(t, c, ts.URL+"/api/auth/register", "application/json", `{"username":"bob","password":"`+fixturePassword+`"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d", resp.StatusCode)
	}
	u, _ := url.Parse(ts.URL)
	var old *http.Cookie
	for _, ck := range c.Jar.Cookies(u) {
		if ck.Name == sessionCookie {
			old = ck
		}
	}
	if old == nil {
		t.Fatal("jar holds no session cookie")
	}
	if r, _ := authGet(t, c, ts.URL+"/api/decks"); r.StatusCode != http.StatusOK {
		t.Fatalf("decks with cookie: %d", r.StatusCode)
	}

	resp, _ = authPost(t, c, ts.URL+"/api/auth/logout", "application/json", ``)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: %d", resp.StatusCode)
	}
	line := sessionSetCookie(t, resp)
	if !strings.Contains(line, "Max-Age=0") {
		t.Fatalf("logout cookie not cleared: %q", line)
	}

	// The old cookie, replayed by hand, no longer opens the gate.
	req, _ := http.NewRequest("GET", ts.URL+"/api/decks", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: old.Value})
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old cookie after logout: %d", r.StatusCode)
	}
	if r, _ := authGet(t, &http.Client{}, ts.URL+"/api/auth/me"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me without cookie: %d", r.StatusCode)
	}
}

func TestAuthLogoutWithoutCookie(t *testing.T) {
	_, ts, c := authServer(t)
	resp, _ := authPost(t, c, ts.URL+"/api/auth/logout", "application/json", ``)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: %d", resp.StatusCode)
	}
	if !strings.Contains(sessionSetCookie(t, resp), "Max-Age=0") {
		t.Fatal("logout did not clear the cookie")
	}
}

func TestAuthPublicPathsWithoutCookie(t *testing.T) {
	_, ts, c := authServer(t)
	for _, p := range []string{"/", "/collection", "/assets/x.js", "/cards/img/wolf.webp", "/mcp/x"} {
		resp, err := c.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode >= 400 {
			t.Errorf("%s without cookie: %d", p, resp.StatusCode)
		}
	}
}

// The gate puts the user in the request context for later features.
func TestAuthUserInContext(t *testing.T) {
	svc, token := testAuth(t)
	var got auth.User
	var ok bool
	s := &Server{cfg: Config{Auth: svc}}
	h := s.requireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = userFrom(r.Context())
	}))
	req := httptest.NewRequest("GET", "/api/decks", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !ok || got.Username != "tester" {
		t.Fatalf("userFrom = %+v %v", got, ok)
	}
	if _, ok := userFrom(context.Background()); ok {
		t.Fatal("userFrom on a bare context")
	}
}

// gated decides on the cleaned path. The mux would redirect a dot-segment path
// anyway; the clean keeps the gate right without relying on that.
func TestAuthGatedPaths(t *testing.T) {
	for p, want := range map[string]bool{
		"/api/decks":          true,
		"/api/packs/x/open":   true,
		"/api/auth/../decks":  true,
		"/api/auth/./../ws":   true,
		"/api//decks":         true,
		"/ws/matches/x":       true,
		"/api/auth/me":        false,
		"/api/auth/login":     false,
		"/":                   false,
		"/collection":         false,
		"/cards/img/wolf.png": false,
		"/mcp/x":              false,
		"/assets/x.js":        false,
	} {
		if got := gated(p); got != want {
			t.Errorf("gated(%q) = %v, want %v", p, got, want)
		}
	}
}

// A session past auth.SessionTTL no longer opens the gate.
func TestAuthExpiredSessionIsRefused(t *testing.T) {
	s, ts, c := authServer(t)
	if resp, out := authPost(t, c, ts.URL+"/api/auth/register", "application/json", `{"username":"bob","password":"`+fixturePassword+`"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d %v", resp.StatusCode, out)
	}
	if r, _ := authGet(t, c, ts.URL+"/api/decks"); r.StatusCode != http.StatusOK {
		t.Fatalf("decks before expiry: %d", r.StatusCode)
	}
	later := time.Now().Add(auth.SessionTTL + time.Minute)
	s.cfg.Auth.Now = func() time.Time { return later }
	r, out := authGet(t, c, ts.URL+"/api/decks")
	if r.StatusCode != http.StatusUnauthorized || out["error"] != "Chưa đăng nhập" {
		t.Fatalf("decks after expiry: %d %v", r.StatusCode, out)
	}
}
