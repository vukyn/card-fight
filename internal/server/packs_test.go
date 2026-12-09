package server

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/shop"
)

const packYAML = `id: fix
name: Fixture
series: FIX
size: 5
slots:
  - count: 4
    rarity: { common: 60, rare: 28, epic: 10, legendary: 2 }
  - count: 1
    rarity: { rare: 75, epic: 20, legendary: 5 }
printing: { normal: 55, foil: 33, fullart: 11, manga: 1 }
image: fix.webp
`

func packMeta() map[string]cards.CardMeta {
	s := cards.Series{Code: "FIX", Name: "Fixture"}
	p := func(styles ...string) []cards.Printing {
		var out []cards.Printing
		for _, st := range styles {
			out = append(out, cards.Printing{Style: st})
		}
		return out
	}
	return map[string]cards.CardMeta{
		"c1": {Series: s, No: 1, Rarity: "common", Printings: p("normal", "foil")},
		"r1": {Series: s, No: 2, Rarity: "rare", Printings: p("normal")},
		"e1": {Series: s, No: 3, Rarity: "epic", Printings: p("normal")},
		"l1": {Series: s, No: 4, Rarity: "legendary", Printings: p("normal", "manga")},
	}
}

func packServer(t *testing.T, seed func() int64) (*Server, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fix.yaml"), []byte(packYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog, err := shop.LoadPacks(dir, packMeta())
	if err != nil {
		t.Fatal(err)
	}
	pool, decks := testDecks()
	cfg := Config{RunsDir: t.TempDir(), UI: fakeUI(), Packs: catalog, PackSource: rand.NewPCG(5, 6), Seed: seed}
	s := New(cfg, pool, decks, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	return s, ts
}

func postOpen(t *testing.T, ts *httptest.Server, id, contentType, body string) (*http.Response, []byte) {
	t.Helper()
	resp, err := ts.Client().Post(ts.URL+"/api/packs/"+id+"/open", contentType, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return resp, buf.Bytes()
}

func TestAPIPacksShape(t *testing.T) {
	_, ts := packServer(t, nil)
	resp, err := ts.Client().Get(ts.URL + "/api/packs")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Series struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"series"`
		Size  int    `json:"size"`
		Image string `json:"image"`
		Slots []struct {
			Count  int            `json:"count"`
			Rarity map[string]int `json:"rarity"`
		} `json:"slots"`
		Printing map[string]int `json:"printing"`
		Cards    map[string][]struct {
			ID        string   `json:"id"`
			Printings []string `json:"printings"`
		} `json:"cards"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d packs", len(got))
	}
	p := got[0]
	if p.ID != "fix" || p.Name != "Fixture" || p.Series.Code != "FIX" || p.Series.Name != "Fixture" ||
		p.Size != 5 || p.Image != "/cards/img/fix.webp" ||
		!reflect.DeepEqual(p.Printing, map[string]int{"normal": 55, "foil": 33, "fullart": 11, "manga": 1}) {
		t.Fatalf("pack = %+v", p)
	}
	if len(p.Slots) != 2 || p.Slots[0].Count != 4 || p.Slots[0].Rarity["common"] != 60 || p.Slots[1].Rarity["legendary"] != 5 {
		t.Fatalf("slots = %+v", p.Slots)
	}
	if c := p.Cards["common"]; len(c) != 1 || c[0].ID != "c1" || len(c[0].Printings) != 2 || c[0].Printings[1] != "foil" {
		t.Fatalf("cards = %+v", p.Cards)
	}
}

func TestAPIPacksNilCatalogIsEmpty(t *testing.T) {
	_, ts, _ := newTestServer(t)
	resp, err := ts.Client().Get(ts.URL + "/api/packs")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got []any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v err %v", got, err)
	}
	if r, _ := postOpen(t, ts, "fix", "application/json", `{}`); r.StatusCode != http.StatusNotFound {
		t.Fatalf("open code = %d", r.StatusCode)
	}
}

func TestOpenPackRevealOrder(t *testing.T) {
	_, ts := packServer(t, nil)
	rank := map[string]int{"common": 0, "rare": 1, "epic": 2, "legendary": 3}
	listed := map[string]string{"c1": "common", "r1": "rare", "e1": "epic", "l1": "legendary"}
	for i := 0; i < 50; i++ {
		resp, body := postOpen(t, ts, "fix", "application/json", `{}`)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("code = %d", resp.StatusCode)
		}
		var out struct {
			Cards []shop.Pull `json:"cards"`
		}
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Cards) != 5 {
			t.Fatalf("got %d cards", len(out.Cards))
		}
		prev := 0
		for _, c := range out.Cards {
			if listed[c.ID] != c.Rarity || c.Printing == "" {
				t.Fatalf("bad pull %+v", c)
			}
			if rank[c.Rarity] < prev {
				t.Fatalf("not in reveal order: %+v", out.Cards)
			}
			prev = rank[c.Rarity]
		}
	}
}

func TestOpenPackUnknown404(t *testing.T) {
	_, ts := packServer(t, nil)
	resp, body := postOpen(t, ts, "nope", "application/json", `{}`)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(body), "error") {
		t.Fatalf("code = %d body = %s", resp.StatusCode, body)
	}
}

func TestOpenPackRequiresJSON(t *testing.T) {
	_, ts := packServer(t, nil)
	resp, _ := postOpen(t, ts, "fix", "text/plain", `{}`)
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("code = %d", resp.StatusCode)
	}
}

func TestOpenPackBodyCap(t *testing.T) {
	_, ts := packServer(t, nil)
	resp, _ := postOpen(t, ts, "fix", "application/json", `{"pad":"`+strings.Repeat("x", maxCreateBody)+`"}`)
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("code = %d", resp.StatusCode)
	}
}

func TestOpenPackLeavesMatchSeedAlone(t *testing.T) {
	var calls atomic.Int32
	_, ts := packServer(t, func() int64 { calls.Add(1); return 1 })
	for i := 0; i < 5; i++ {
		if resp, _ := postOpen(t, ts, "fix", "application/json", `{}`); resp.StatusCode != http.StatusOK {
			t.Fatalf("code = %d", resp.StatusCode)
		}
	}
	if n := calls.Load(); n != 0 {
		t.Fatalf("Seed called %d times by opens", n)
	}
}

func TestPacksBehindHostAllowList(t *testing.T) {
	s, _ := packServer(t, nil)
	h := s.Handler()
	for _, tc := range []struct{ method, path string }{{"GET", "/api/packs"}, {"POST", "/api/packs/fix/open"}} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Host = "evil.example.com"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s: code = %d", tc.method, tc.path, rec.Code)
		}
	}
}

func TestPacksServeNameEN(t *testing.T) {
	dir := t.TempDir()
	body := strings.Replace(packYAML, "name: Fixture\n", "name: Fixture\nname_en: Fixture Pack\n", 1)
	if err := os.WriteFile(filepath.Join(dir, "fix.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog, err := shop.LoadPacks(dir, packMeta())
	if err != nil {
		t.Fatal(err)
	}
	pool, decks := testDecks()
	s := New(Config{RunsDir: t.TempDir(), UI: fakeUI(), Packs: catalog}, pool, decks, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/packs")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []struct {
		Name   string `json:"name"`
		NameEN string `json:"name_en"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out) != 1 {
		t.Fatalf("decode: %v %+v", err, out)
	}
	if out[0].Name != "Fixture" || out[0].NameEN != "Fixture Pack" {
		t.Fatalf("pack = %+v", out[0])
	}
}
