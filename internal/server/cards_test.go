package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func cardsServer(t *testing.T, imagesDir string, meta map[string]cards.CardMeta) *httptest.Server {
	t.Helper()
	pool := map[string]engine.Card{
		"wolf":  {ID: "wolf", Name: "Wolf", ATK: 3, DEF: 2, Faction: "forest"},
		"alpha": {ID: "alpha", Name: "Alpha", ATK: 1, DEF: 1},
	}
	s := New(Config{RunsDir: t.TempDir(), ImagesDir: imagesDir, Meta: meta}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	return ts
}

func bas(no int, rarity string, printings ...cards.Printing) cards.CardMeta {
	return cards.CardMeta{Series: cards.Series{Code: "BAS", Name: "Cơ bản"}, No: no, Rarity: rarity, Printings: printings}
}

func TestAPICardsShape(t *testing.T) {
	top := 0 // focus_y 0 (top) is sent, not dropped as empty
	ts := cardsServer(t, t.TempDir(), map[string]cards.CardMeta{
		"wolf":  bas(2, "rare", cards.Printing{Style: "normal", Image: "wolf.webp", FocusY: &top}, cards.Printing{Style: "foil"}),
		"alpha": bas(1, "common", cards.Printing{Style: "normal"}),
	})
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || len(out) != 2 || out[0]["id"] != "alpha" || out[1]["id"] != "wolf" {
		t.Fatalf("status=%d out=%v", resp.StatusCode, out)
	}
	for _, c := range out {
		if _, has := c["image"]; has {
			t.Fatalf("per-card image field must be gone: %v", c)
		}
	}
	wolf := out[1]
	if wolf["atk"] != float64(3) || wolf["def"] != float64(2) || wolf["name"] != "Wolf" ||
		wolf["no"] != float64(2) || wolf["rarity"] != "rare" {
		t.Fatalf("wolf = %v", wolf)
	}
	if got, want := wolf["series"], map[string]any{"code": "BAS", "name": "Cơ bản"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("series = %v", got)
	}
	if wolf["faction"] != "forest" {
		t.Fatalf("wolf faction = %v", wolf["faction"])
	}
	if _, has := out[0]["faction"]; has {
		t.Fatalf("alpha must omit faction: %v", out[0])
	}
	want := []any{
		map[string]any{"style": "normal", "image": "/cards/img/wolf.webp", "focus_y": float64(0)},
		map[string]any{"style": "foil"},
	}
	if !reflect.DeepEqual(wolf["printings"], want) {
		t.Fatalf("printings = %v", wolf["printings"])
	}
	if p := out[0]["printings"].([]any); len(p) != 1 || !reflect.DeepEqual(p[0], map[string]any{"style": "normal"}) {
		t.Fatalf("alpha printings = %v", out[0]["printings"])
	}
}

func TestCardImageRoute(t *testing.T) {
	root := t.TempDir()
	imagesDir := filepath.Join(root, "images")
	if err := os.Mkdir(imagesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wolf := []byte("RIFFwolfbytes")
	if err := os.WriteFile(filepath.Join(imagesDir, "wolf.webp"), wolf, 0o644); err != nil {
		t.Fatal(err)
	}
	secret := []byte("TOPSECRET")
	if err := os.WriteFile(filepath.Join(root, "secret.png"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	// a symlink inside the dir pointing outside must not escape either
	if err := os.Symlink(filepath.Join(root, "secret.png"), filepath.Join(imagesDir, "link.png")); err != nil {
		t.Fatal(err)
	}
	ts := cardsServer(t, imagesDir, nil)

	cases := []struct {
		name, path string
		want       int
	}{
		{"ok", "wolf.webp", 200},
		{"missing", "missing.webp", 404},
		{"dotdot", "../secret.png", 404},
		{"slash", "a/b.png", 404},
		{"encoded dotdot", "%2e%2e%2fsecret.png", 404},
		{"encoded backslash", "..%5Csecret.png", 404},
		{"bad ext", "x.svg", 404},
		{"no stem", ".png", 404},
		{"empty", "", 404},
		{"symlink escape", "link.png", 404},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp, err := ts.Client().Get(ts.URL + "/cards/img/" + c.path)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != c.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, c.want)
			}
			if string(body) == string(secret) {
				t.Fatal("secret leaked")
			}
			if c.want == 200 {
				if string(body) != string(wolf) {
					t.Fatalf("body = %q", body)
				}
				if resp.Header.Get("Cache-Control") != "no-cache" {
					t.Fatalf("cache-control = %q", resp.Header.Get("Cache-Control"))
				}
			}
		})
	}

	req, _ := http.NewRequest("GET", ts.URL+"/cards/img/wolf.webp", nil)
	req.Host = "evil.com"
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("evil host status = %d", resp.StatusCode)
	}
}

// A file name with a space is a valid bare name: the listed URL is escaped and
// the route serves the file at that URL.
func TestCardImageNameWithSpace(t *testing.T) {
	imagesDir := t.TempDir()
	art := []byte("RIFFbigwolf")
	if err := os.WriteFile(filepath.Join(imagesDir, "big wolf.webp"), art, 0o644); err != nil {
		t.Fatal(err)
	}
	ts := cardsServer(t, imagesDir, map[string]cards.CardMeta{"wolf": bas(1, "common", cards.Printing{Style: "normal", Image: "big wolf.webp"})})
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	err = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	img, _ := out[1]["printings"].([]any)[0].(map[string]any)["image"].(string)
	if img != "/cards/img/big%20wolf.webp" {
		t.Fatalf("image = %q", img)
	}
	resp, err = ts.Client().Get(ts.URL + img)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(body) != string(art) {
		t.Fatalf("status = %d body = %q", resp.StatusCode, body)
	}
}

// The thumbnail route serves <ImagesDir>/thumbs/<name> under the same bare-name and
// os.Root rules as the full art; a missing thumbnail is a 404 (the UI then loads the full art).
func TestCardThumbRoute(t *testing.T) {
	root := t.TempDir()
	imagesDir := filepath.Join(root, "images")
	thumbsDir := filepath.Join(imagesDir, "thumbs")
	if err := os.MkdirAll(thumbsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	full := []byte("RIFFfullwolf")
	thumb := []byte("RIFFthumbwolf")
	if err := os.WriteFile(filepath.Join(imagesDir, "wolf.webp"), full, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(thumbsDir, "wolf.webp"), thumb, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(imagesDir, "bear.webp"), full, 0o644); err != nil {
		t.Fatal(err)
	}
	secret := []byte("TOPSECRET")
	if err := os.WriteFile(filepath.Join(root, "secret.webp"), secret, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "secret.webp"), filepath.Join(thumbsDir, "link.webp")); err != nil {
		t.Fatal(err)
	}
	ts := cardsServer(t, imagesDir, nil)

	cases := []struct {
		name, path string
		want       int
	}{
		{"ok", "wolf.webp", 200},
		{"no thumb", "bear.webp", 404},
		{"encoded dotdot", "%2e%2e%2fwolf.webp", 404},
		{"encoded dotdot out of images", "%2e%2e%2f%2e%2e%2fsecret.webp", 404},
		{"encoded backslash", "..%5Csecret.webp", 404},
		{"bad ext", "wolf.svg", 404},
		{"png is never a thumb", "wolf.png", 404},
		{"symlink escape", "link.webp", 404},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp, err := ts.Client().Get(ts.URL + "/cards/img/thumbs/" + c.path)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != c.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, c.want)
			}
			if string(body) == string(secret) {
				t.Fatal("secret leaked")
			}
			if c.want == 200 {
				if string(body) != string(thumb) {
					t.Fatalf("body = %q", body)
				}
				if resp.Header.Get("Cache-Control") != "no-cache" || resp.Header.Get("Content-Type") != "image/webp" ||
					resp.Header.Get("X-Content-Type-Options") != "nosniff" {
					t.Fatalf("headers = %v", resp.Header)
				}
			}
		})
	}

	// The full art route is unchanged beside it.
	resp, err := ts.Client().Get(ts.URL + "/cards/img/wolf.webp")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != string(full) {
		t.Fatalf("full art: status = %d body = %q", resp.StatusCode, body)
	}
}

// A thumbs directory that is a symlink out of ImagesDir serves nothing.
func TestCardThumbDirSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	imagesDir := filepath.Join(root, "images")
	outside := filepath.Join(root, "outside")
	for _, dir := range []string{imagesDir, outside} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outside, "wolf.webp"), []byte("TOPSECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(imagesDir, "thumbs")); err != nil {
		t.Fatal(err)
	}
	ts := cardsServer(t, imagesDir, nil)
	resp, err := ts.Client().Get(ts.URL + "/cards/img/thumbs/wolf.webp")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

// TestAPICardsText:a card's effect text is listed, and omitted when it has none.
func TestAPICardsText(t *testing.T) {
	pool := map[string]engine.Card{
		"goblin_scout": {ID: "goblin_scout", Name: "Goblin Scout", ATK: 2, DEF: 12, Effects: []engine.Effect{{Trigger: "destroyed", Text: "rút 1 lá."}}},
		"slime":        {ID: "slime", Name: "Slime", ATK: 1, DEF: 3},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"goblin_scout": bas(1, "common", cards.Printing{Style: "normal"}),
		"slime":        bas(2, "common", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"trigger": "destroyed", "text": "rút 1 lá."}}
	if len(out) != 2 || !reflect.DeepEqual(out[0]["effects"], want) {
		t.Fatalf("out = %v", out)
	}
	for _, key := range []string{"effects", "text", "trigger"} {
		if _, has := out[1][key]; has {
			t.Fatalf("slime has no effect, %s must be omitted: %v", key, out[1])
		}
	}
	if _, has := out[0]["text"]; has {
		t.Fatalf("old text key still listed: %v", out[0])
	}
}

// TestAPICardsListsTokens: a token is listed with token:true and its printings, and with
// no series, number or rarity; cards are never flagged.
func TestAPICardsListsTokens(t *testing.T) {
	pool := map[string]engine.Card{"wolf": {ID: "wolf", Name: "Wolf", ATK: 3, DEF: 2}}
	s := New(Config{
		RunsDir: t.TempDir(),
		Meta:    map[string]cards.CardMeta{"wolf": bas(1, "common", cards.Printing{Style: "normal"})},
		Tokens: map[string]cards.Token{"pup_token": {ID: "pup_token", Name: "Pup", ATK: 1, DEF: 1, Printings: []cards.Printing{
			{Style: "normal", Image: "pup.webp"}, {Style: "manga", Image: "pup m.webp"}}}},
	}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0]["id"] != "pup_token" || out[1]["id"] != "wolf" {
		t.Fatalf("out = %v", out)
	}
	pup := out[0]
	if pup["token"] != true || pup["name"] != "Pup" || pup["atk"] != float64(1) || pup["def"] != float64(1) {
		t.Fatalf("pup = %v", pup)
	}
	for _, k := range []string{"series", "no", "rarity"} {
		if _, has := pup[k]; has {
			t.Fatalf("token has %q: %v", k, pup)
		}
	}
	want := []any{
		map[string]any{"style": "normal", "image": "/cards/img/pup.webp"},
		map[string]any{"style": "manga", "image": "/cards/img/pup%20m.webp"},
	}
	if !reflect.DeepEqual(pup["printings"], want) {
		t.Fatalf("printings = %v", pup["printings"])
	}
	wolf := out[1]
	if _, has := wolf["token"]; has {
		t.Fatalf("card flagged token: %v", wolf)
	}
	if wolf["series"] == nil || wolf["no"] != float64(1) || wolf["rarity"] != "common" {
		t.Fatalf("wolf = %v", wolf)
	}
	if _, has := wolf["name_vi"]; has {
		t.Fatalf("card without name_vi carries one: %v", wolf)
	}
}

// TestAPICardsNameVI: a card's and a token's Vietnamese name reach the catalog as `name_vi`.
// TestAPICardsLimit: a card that data/limits.yaml lowers below 3 carries `limit` (0 = banned,
// still present); every other card and every token has none (RUL-015, the deck builder reads it).
func TestAPICardsLimit(t *testing.T) {
	pool := map[string]engine.Card{
		"wolf_pup":         {ID: "wolf_pup", Name: "Wolf Pup", ATK: 23, DEF: 2},
		"forest_labyrinth": {ID: "forest_labyrinth", Name: "Forest Labyrinth", Type: engine.CardTypeSpell, Spell: engine.SpellContinuous},
		"slime":            {ID: "slime", Name: "Slime", ATK: 1, DEF: 48},
	}
	s := New(Config{
		RunsDir: t.TempDir(),
		Meta: map[string]cards.CardMeta{
			"wolf_pup": bas(1, "common", cards.Printing{Style: "normal"}), "forest_labyrinth": bas(2, "epic", cards.Printing{Style: "normal"}),
			"slime": bas(3, "common", cards.Printing{Style: "normal"}),
		},
		Tokens: map[string]cards.Token{"rubble_token": {ID: "rubble_token", Name: "Rubble", DEF: 2, Printings: []cards.Printing{{Style: "normal"}}}},
		Limits: cards.Limits{"forest_labyrinth": 1, "slime": 0},
	}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, c := range out {
		if v, ok := c["limit"]; ok {
			got[c["id"].(string)] = v
		}
	}
	if len(got) != 2 || got["forest_labyrinth"] != float64(1) || got["slime"] != float64(0) {
		t.Fatalf("limits = %v, want forest_labyrinth 1 and slime 0 only", got)
	}
}

func TestAPICardsNameVI(t *testing.T) {
	pool := map[string]engine.Card{"wolf_pup": {ID: "wolf_pup", Name: "Wolf Pup", ATK: 3, DEF: 2}}
	meta := bas(1, "common", cards.Printing{Style: "normal"})
	meta.NameVI = "Sói con"
	s := New(Config{
		RunsDir: t.TempDir(),
		Meta:    map[string]cards.CardMeta{"wolf_pup": meta},
		Tokens:  map[string]cards.Token{"rubble_token": {ID: "rubble_token", Name: "Rubble", NameVI: "Đá vụn", DEF: 2, Printings: []cards.Printing{{Style: "normal"}}}},
	}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, c := range out {
		got[c["id"].(string)] = c["name_vi"]
	}
	if got["wolf_pup"] != "Sói con" || got["rubble_token"] != "Đá vụn" {
		t.Fatalf("name_vi = %v", got)
	}
}

func listCardsWithArt(t *testing.T, artDir string) map[string]map[string]any {
	t.Helper()
	pool := map[string]engine.Card{
		"goblin_scout": {ID: "goblin_scout", Name: "Goblin Scout"},
		"slime":        {ID: "slime", Name: "Slime"},
		"plain":        {ID: "plain", Name: "Plain"},
	}
	meta := map[string]cards.CardMeta{
		"goblin_scout": func() cards.CardMeta {
			m := bas(1, "common", cards.Printing{Style: "normal"})
			m.Effects = &cards.EffectsMeta{Script: "goblin_scout.lua", Triggers: []string{"graveyard"}}
			return m
		}(),
		"slime": bas(2, "common", cards.Printing{Style: "normal"}),
		"plain": bas(3, "common", cards.Printing{Style: "normal"}),
	}
	tokens := map[string]cards.Token{"pup_token": {ID: "pup_token", Name: "Pup"}}
	s := New(Config{RunsDir: t.TempDir(), ArtDir: artDir, Meta: meta, Tokens: tokens}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, c := range out {
		byID[c["id"].(string)] = c
	}
	return byID
}

func TestCardsListScriptAndArtRecord(t *testing.T) {
	artDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(artDir, "goblin_scout.md"), []byte("prompt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(artDir, "pup_token.md"), []byte("prompt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(artDir, "slime.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := listCardsWithArt(t, artDir)
	if got["goblin_scout"]["script"] != "goblin_scout.lua" || got["goblin_scout"]["art_record"] != true {
		t.Fatalf("goblin_scout = %v", got["goblin_scout"])
	}
	if _, has := got["slime"]["art_record"]; has {
		t.Fatalf("a directory is not an art record: %v", got["slime"])
	}
	if _, has := got["plain"]["script"]; has {
		t.Fatalf("no effect must mean no script key: %v", got["plain"])
	}
	if got["pup_token"]["art_record"] != true {
		t.Fatalf("token art_record = %v", got["pup_token"])
	}
}

func TestCardsArtRecordDisabled(t *testing.T) {
	for id, c := range listCardsWithArt(t, "") {
		if _, has := c["art_record"]; has {
			t.Fatalf("%s has art_record with ArtDir empty: %v", id, c)
		}
	}
}

// TestAPICardsRulesFields: taunt, cost and self_destruct are served for a card that has them
// and omitted for one that does not.
func TestAPICardsRulesFields(t *testing.T) {
	pool := map[string]engine.Card{
		"wall":  {ID: "wall", Name: "Wall", ATK: 1, DEF: 4, Taunt: true, Flying: true, Undying: 1, Recall: true, NoSpecialSummon: true, SpecialByTag: "oath", Deflect: true, SummonOpp: &engine.SummonOpp{Sacrifice: 2}, SpecialOnly: true, Tags: []string{"kaiju"}, TagLimit: "kaiju", SummonFree: &engine.SummonFree{OppTag: "kaiju"}, FollowSummon: &engine.FollowSummon{Faction: "tay_du"}, Cost: engine.Cost{Sacrifice: 1, HP: 3}, SelfDestruct: []string{engine.SDAfterAttack}},
		"slime": {ID: "slime", Name: "Slime", ATK: 1, DEF: 3},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"wall":  bas(1, "common", cards.Printing{Style: "normal"}),
		"slime": bas(2, "common", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("out = %v", out)
	}
	slime, wall := out[0], out[1]
	if wall["taunt"] != true || wall["undying"] != float64(1) || wall["recall"] != true {
		t.Fatalf("wall taunt/undying/recall = %v / %v / %v", wall["taunt"], wall["undying"], wall["recall"])
	}
	if wall["special_by_tag"] != "oath" { // EFX-093
		t.Fatalf("wall special_by_tag = %v", wall["special_by_tag"])
	}
	if wall["flying"] != true || wall["no_special_summon"] != true || wall["deflect"] != true { // deflect: EFX-067
		t.Fatalf("wall flying / no_special_summon = %v / %v", wall["flying"], wall["no_special_summon"])
	}
	if so, _ := wall["summon_opp"].(map[string]any); so["sacrifice"] != float64(2) || wall["special_only"] != true { // RUL-031
		t.Fatalf("wall summon_opp / special_only = %v / %v", wall["summon_opp"], wall["special_only"])
	}
	if sf, _ := wall["summon_free"].(map[string]any); sf["opp_tag"] != "kaiju" || wall["tag_limit"] != "kaiju" { // EFX-076
		t.Fatalf("wall summon_free / tag_limit = %v / %v", wall["summon_free"], wall["tag_limit"])
	}
	if fs, _ := wall["follow_summon"].(map[string]any); fs["faction"] != "tay_du" { // CRD-040
		t.Fatalf("wall follow_summon = %v", wall["follow_summon"])
	}
	cost, _ := wall["cost"].(map[string]any)
	if cost["sacrifice"] != float64(1) || cost["hp"] != float64(3) {
		t.Fatalf("wall cost = %v", wall["cost"])
	}
	if sd, _ := wall["self_destruct"].([]any); len(sd) != 1 || sd[0] != "after_attack" {
		t.Fatalf("wall self_destruct = %v", wall["self_destruct"])
	}
	for _, key := range []string{"taunt", "flying", "undying", "recall", "no_special_summon", "special_by_tag", "summon_opp", "special_only", "tag_limit", "summon_free", "follow_summon", "cost", "self_destruct"} {
		if _, has := slime[key]; has {
			t.Fatalf("slime has no %s, must be omitted: %v", key, slime)
		}
	}
}

// TestAPICardsEquipData: an equip carries its `equip` data (the faction limit a face must print when
// its rules are an effect, EFX-048); no other card does.
func TestAPICardsEquipData(t *testing.T) {
	pool := map[string]engine.Card{
		"seed_of_life": {ID: "seed_of_life", Name: "Seed of Life", Type: engine.CardTypeSpell, Spell: engine.SpellEquip, Equip: engine.EquipStats{Faction: "forest"}, Text: "x",
			Effects: []engine.Effect{{Trigger: engine.TriggerEquipDestroyed, Text: "hồi 4 HP."}}},
		"slime": {ID: "slime", Name: "Slime", ATK: 1, DEF: 3},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"seed_of_life": bas(51, "rare", cards.Printing{Style: "normal"}),
		"slime":        bas(2, "common", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, c := range out {
		byID[c["id"].(string)] = c
	}
	equip, ok := byID["seed_of_life"]["equip"].(map[string]any)
	if !ok || equip["faction"] != "forest" {
		t.Fatalf("seed_of_life equip = %v", byID["seed_of_life"]["equip"])
	}
	if _, has := byID["slime"]["equip"]; has {
		t.Fatalf("monster has equip: %v", byID["slime"])
	}
}

// TestAPICardsEquipDEFAndFlying (EFX-061): an equip's def and flying grants reach /api/cards.
func TestAPICardsEquipDEFAndFlying(t *testing.T) {
	pool := map[string]engine.Card{
		"wings": {ID: "wings", Name: "Wings", Type: engine.CardTypeSpell, Spell: engine.SpellEquip, Equip: engine.EquipStats{DEF: 3, Flying: true}, Text: "x"},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"wings": bas(1, "rare", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	for _, c := range out {
		if c["id"] != "wings" {
			continue
		}
		equip, ok := c["equip"].(map[string]any)
		if !ok || equip["def"] != float64(3) || equip["flying"] != true {
			t.Fatalf("wings equip = %v", c["equip"])
		}
		return
	}
	t.Fatal("wings missing")
}

// TestAPICardsEnvironmentData: an environment carries its `environment` data (the ATK bonus a face must
// print when its rules are an effect, CRD-016); no other card does.
func TestAPICardsEnvironmentData(t *testing.T) {
	pool := map[string]engine.Card{
		"heavenly_palace": {ID: "heavenly_palace", Name: "Heavenly Palace", Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Faction: "tay_du", Environment: engine.EnvStats{ATK: 1, Faction: "tay_du"}, Text: "x",
			Effects: []engine.Effect{{Trigger: engine.TriggerPerTurn, Text: "làm gì đó."}}},
		"slime": {ID: "slime", Name: "Slime", ATK: 1, DEF: 3},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"heavenly_palace": bas(51, "rare", cards.Printing{Style: "normal"}),
		"slime":           bas(2, "common", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, c := range out {
		byID[c["id"].(string)] = c
	}
	env, ok := byID["heavenly_palace"]["environment"].(map[string]any)
	if !ok || env["atk"] != float64(1) || env["faction"] != "tay_du" {
		t.Fatalf("heavenly_palace environment = %v", byID["heavenly_palace"]["environment"])
	}
	if _, has := byID["slime"]["environment"]; has {
		t.Fatalf("monster has environment: %v", byID["slime"])
	}
}

func TestAPICardsSpellFields(t *testing.T) {
	pool := map[string]engine.Card{
		"lucky_rummage": {ID: "lucky_rummage", Name: "Lucky Rummage", Type: engine.CardTypeSpell, Spell: engine.SpellInstant},
		"iron_sword":    {ID: "iron_sword", Name: "Iron Sword", Type: engine.CardTypeSpell, Spell: engine.SpellEquip, Equip: engine.EquipStats{ATK: 2}, Text: "Quái được trang bị +2 ATK."},
		"slime":         {ID: "slime", Name: "Slime", ATK: 1, DEF: 3},
	}
	s := New(Config{RunsDir: t.TempDir(), Meta: map[string]cards.CardMeta{
		"lucky_rummage": bas(22, "common", cards.Printing{Style: "normal"}),
		"iron_sword":    bas(23, "common", cards.Printing{Style: "normal"}),
		"slime":         bas(2, "common", cards.Printing{Style: "normal"}),
	}}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, c := range out {
		byID[c["id"].(string)] = c
	}
	spell := byID["lucky_rummage"]
	if spell["type"] != "spell" || spell["spell"] != "instant" {
		t.Fatalf("spell type/spell = %v / %v", spell["type"], spell["spell"])
	}
	if byID["slime"]["type"] != "monster" {
		t.Fatalf("monster type = %v, want monster", byID["slime"]["type"])
	}
	for _, key := range []string{"spell", "text"} {
		if _, has := byID["slime"][key]; has {
			t.Fatalf("monster has %s, must be omitted: %v", key, byID["slime"])
		}
	}
	// An equip or environment spell has no effects: its `text` is its only rules, so the catalog needs it.
	if got := byID["iron_sword"]["text"]; got != "Quái được trang bị +2 ATK." {
		t.Fatalf("iron_sword text = %v", got)
	}
	if _, has := byID["lucky_rummage"]["text"]; has {
		t.Fatalf("instant spell without text carries one: %v", byID["lucky_rummage"])
	}
}

func TestAPICardsLoc(t *testing.T) {
	pool := map[string]engine.Card{
		"elite": {ID: "elite", Name: "Elite", Effects: []engine.Effect{{Trigger: "destroyed", Text: "Summon Squire."}}},
		"gust":  {ID: "gust", Name: "Gust", Spell: engine.SpellEquip, Text: "Plain."},
		"plain": {ID: "plain", Name: "Plain"},
	}
	eliteMeta := bas(1, "common", cards.Printing{Style: "normal"})
	eliteMeta.Loc = cards.CardLoc{Effects: []cards.LocalText{{VI: "Triệu hồi {card:squire}.", EN: "Summon {card:squire}."}}}
	gustMeta := bas(2, "common", cards.Printing{Style: "normal"})
	gustMeta.Loc = cards.CardLoc{Text: &cards.LocalText{VI: "Thường.", EN: "Plain."}}
	s := New(Config{
		RunsDir: t.TempDir(),
		Meta:    map[string]cards.CardMeta{"elite": eliteMeta, "gust": gustMeta, "plain": bas(3, "common", cards.Printing{Style: "normal"})},
		Tokens:  map[string]cards.Token{"rubble_token": {ID: "rubble_token", Name: "Rubble", DEF: 2, Printings: []cards.Printing{{Style: "normal"}}}},
	}, pool, map[string]cards.Deck{}, &fakeLauncher{})
	ts := serve(t, s)
	t.Cleanup(s.Close)
	resp, err := ts.Client().Get(ts.URL + "/api/cards")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, c := range out {
		byID[c["id"].(string)] = c
	}
	loc := byID["elite"]["loc"].(map[string]any)
	effects := loc["effects"].([]any)
	first := effects[0].(map[string]any)
	if !strings.Contains(first["vi"].(string), "{card:") || first["en"].(string) == "" || len(effects) != len(byID["elite"]["effects"].([]any)) {
		t.Fatalf("elite loc = %v", loc)
	}
	if text := byID["gust"]["loc"].(map[string]any)["text"].(map[string]any); text["en"].(string) == "" {
		t.Fatalf("gust loc text = %v", text)
	}
	for _, id := range []string{"plain", "rubble_token"} {
		if _, has := byID[id]["loc"]; has {
			t.Fatalf("%s must omit loc, got %v", id, byID[id]["loc"])
		}
	}
}
