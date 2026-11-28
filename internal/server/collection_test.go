package server

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/uptrace/bun"

	"github.com/vukyn/card-fight/internal/auth"
	"github.com/vukyn/card-fight/internal/collection"
	"github.com/vukyn/card-fight/internal/shop"
	"github.com/vukyn/card-fight/internal/store"
)

type collectionBody struct {
	Balance int `json:"balance"`
	Cards   []struct {
		CardID   string `json:"card_id"`
		Printing string `json:"printing"`
		Count    int    `json:"count"`
	} `json:"cards"`
}

// collectionServer wires a fresh database with collections. price sets the
// fixture pack's price; the returned clients are logged in as two accounts.
func collectionServer(t *testing.T, price int) (db *bun.DB, ts *httptest.Server, alice, bob *http.Client, aliceID int64) {
	t.Helper()
	yaml := packYAML
	if price > 0 {
		yaml += "price: " + string(rune('0'+price)) + "\n"
	}
	return collectionServerWith(t, yaml)
}

// collectionServerWith is collectionServer with the pack file's text given whole.
func collectionServerWith(t *testing.T, yaml string) (db *bun.DB, ts *httptest.Server, alice, bob *http.Client, aliceID int64) {
	t.Helper()
	var err error
	db, err = store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fix.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog, err := shop.LoadPacks(dir, packMeta())
	if err != nil {
		t.Fatal(err)
	}
	authSvc := auth.New(db)
	pool, decks := testDecks()
	cfg := Config{RunsDir: t.TempDir(), UI: fakeUI(), Packs: catalog, PackSource: rand.NewPCG(5, 6),
		Auth: authSvc, Collection: collection.New(db)}
	s := New(cfg, pool, decks, &fakeLauncher{})
	ts = httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(s.Close)
	login := func(name string) (*http.Client, int64) {
		user, token, err := authSvc.Register(context.Background(), name, fixturePassword)
		if err != nil {
			t.Fatal(err)
		}
		jar, _ := cookiejar.New(nil)
		u, _ := url.Parse(ts.URL)
		jar.SetCookies(u, []*http.Cookie{{Name: sessionCookie, Value: token, Path: "/"}})
		return &http.Client{Jar: jar}, user.ID
	}
	alice, aliceID = login("alice")
	bob, _ = login("bobby")
	return
}

func openAs(t *testing.T, c *http.Client, ts *httptest.Server) (*http.Response, []byte) {
	t.Helper()
	resp, err := c.Post(ts.URL+"/api/packs/fix/open", "application/json", bytes.NewBufferString("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return resp, buf.Bytes()
}

func getCollection(t *testing.T, c *http.Client, ts *httptest.Server) (*http.Response, collectionBody) {
	t.Helper()
	resp, err := c.Get(ts.URL + "/api/collection")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out collectionBody
	json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func TestOpenSavesToCollection(t *testing.T) {
	_, ts, alice, bob, _ := collectionServer(t, 0)
	resp, body := openAs(t, alice, ts)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("open = %d %s", resp.StatusCode, body)
	}
	var opened struct {
		Balance *int `json:"balance"`
		Cards   []struct {
			ID       string `json:"id"`
			Printing string `json:"printing"`
		} `json:"cards"`
	}
	if err := json.Unmarshal(body, &opened); err != nil {
		t.Fatal(err)
	}
	if opened.Balance == nil || *opened.Balance != 0 || len(opened.Cards) != 5 {
		t.Fatalf("answer = %s", body)
	}
	want := map[string]int{}
	for _, c := range opened.Cards {
		want[c.ID+"/"+c.Printing]++
	}
	resp, got := getCollection(t, alice, ts)
	if resp.StatusCode != http.StatusOK || got.Balance != 0 {
		t.Fatalf("collection = %d %+v", resp.StatusCode, got)
	}
	have := map[string]int{}
	for i, c := range got.Cards {
		have[c.CardID+"/"+c.Printing] = c.Count
		if i > 0 {
			prev := got.Cards[i-1]
			if prev.CardID > c.CardID || (prev.CardID == c.CardID && prev.Printing >= c.Printing) {
				t.Fatalf("not sorted: %+v", got.Cards)
			}
		}
	}
	if len(have) != len(want) {
		t.Fatalf("have %v want %v", have, want)
	}
	for k, n := range want {
		if have[k] != n {
			t.Fatalf("have %v want %v", have, want)
		}
	}
	// the other account owns nothing, and its list is [] not null
	r, other := getCollection(t, bob, ts)
	if r.StatusCode != http.StatusOK || len(other.Cards) != 0 {
		t.Fatalf("bob = %d %+v", r.StatusCode, other)
	}
	r2, err := bob.Get(ts.URL + "/api/collection")
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Body.Close()
	var raw bytes.Buffer
	raw.ReadFrom(r2.Body)
	if !strings.Contains(raw.String(), `"cards":[]`) {
		t.Fatalf("empty list body = %s", raw.String())
	}
}

func TestOpenTooPoor(t *testing.T) {
	_, ts, alice, _, _ := collectionServer(t, 1)
	resp, body := openAs(t, alice, ts)
	if resp.StatusCode != http.StatusPaymentRequired || !strings.Contains(string(body), "Không đủ tiền để mở gói") {
		t.Fatalf("open = %d %s", resp.StatusCode, body)
	}
	_, got := getCollection(t, alice, ts)
	if len(got.Cards) != 0 || got.Balance != 0 {
		t.Fatalf("collection = %+v", got)
	}
}

func TestOpenChargesBalance(t *testing.T) {
	db, ts, alice, _, id := collectionServer(t, 2)
	if _, err := db.Exec(`INSERT INTO wallets (user_id, balance) VALUES (?, 5)`, id); err != nil {
		t.Fatal(err)
	}
	resp, body := openAs(t, alice, ts)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"balance":3`) {
		t.Fatalf("open = %d %s", resp.StatusCode, body)
	}
	_, got := getCollection(t, alice, ts)
	if got.Balance != 3 {
		t.Fatalf("balance = %d", got.Balance)
	}
}

func TestCollectionNeedsSession(t *testing.T) {
	_, ts, _, _, _ := collectionServer(t, 0)
	resp, err := http.Get(ts.URL + "/api/collection")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestPacksCarryPrice(t *testing.T) {
	_, ts, alice, _, _ := collectionServer(t, 2)
	resp, err := alice.Get(ts.URL + "/api/packs")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got []struct {
		Price *int `json:"price"`
	}
	json.NewDecoder(resp.Body).Decode(&got)
	if len(got) != 1 || got[0].Price == nil || *got[0].Price != 2 {
		t.Fatalf("packs = %+v", got)
	}
}

// A coming-soon pack is listed with `coming_soon` and refuses to open with 409, charging
// nothing and saving nothing, even when called directly (CRD-006).
func TestComingSoonPackListedNotForSale(t *testing.T) {
	db, ts, alice, _, id := collectionServerWith(t, packYAML+"price: 2\ncoming_soon: true\n")
	if _, err := db.Exec(`INSERT INTO wallets (user_id, balance) VALUES (?, 5)`, id); err != nil {
		t.Fatal(err)
	}
	resp, err := alice.Get(ts.URL + "/api/packs")
	if err != nil {
		t.Fatal(err)
	}
	var listed []struct {
		ComingSoon bool `json:"coming_soon"`
	}
	json.NewDecoder(resp.Body).Decode(&listed)
	resp.Body.Close()
	if len(listed) != 1 || !listed[0].ComingSoon {
		t.Fatalf("packs = %+v", listed)
	}
	r, body := openAs(t, alice, ts)
	if r.StatusCode != http.StatusConflict || !strings.Contains(string(body), "Gói sắp ra mắt") {
		t.Fatalf("open = %d %s", r.StatusCode, body)
	}
	_, got := getCollection(t, alice, ts)
	if got.Balance != 5 || len(got.Cards) != 0 {
		t.Fatalf("collection = %+v", got)
	}
}

// A pack on sale omits the field.
func TestOnSalePackOmitsComingSoon(t *testing.T) {
	_, ts, alice, _, _ := collectionServer(t, 0)
	resp, err := alice.Get(ts.URL + "/api/packs")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var raw bytes.Buffer
	raw.ReadFrom(resp.Body)
	if strings.Contains(raw.String(), "coming_soon") {
		t.Fatalf("body = %s", raw.String())
	}
}
