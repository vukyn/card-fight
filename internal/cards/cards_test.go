package cards

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestLoadPoolOK(t *testing.T) {
	p, _, _, err := LoadPool("testdata/ok")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 2 || p["a"].ATK != 2 || p["a"].DEF != 1 || p["b"].ATK != 3 || p["b"].DEF != 4 {
		t.Fatalf("bad pool %+v", p)
	}
}

func TestLoadPoolDuplicateID(t *testing.T) {
	_, _, _, err := LoadPool("testdata/dup")
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err=%v", err)
	}
}

func TestLoadPoolStatOutOfRange(t *testing.T) {
	_, _, _, err := LoadPool("testdata/range")
	if err == nil || !strings.Contains(err.Error(), "big") {
		t.Fatalf("err=%v", err)
	}
}

func decksFrom(t *testing.T, file string) error {
	t.Helper()
	pool, meta, _, err := LoadPool("testdata/ok")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join("testdata/decks", file))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), b, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = LoadDecks(dir, pool, meta, nil)
	return err
}

func TestLoadDeckUnknownCard(t *testing.T) {
	err := decksFrom(t, "unknown.yaml")
	if err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("err=%v", err)
	}
}

func TestLoadDeckWrongSize(t *testing.T) {
	err := decksFrom(t, "size.yaml")
	if err == nil || !strings.Contains(err.Error(), "Deck cần ít nhất 20 lá") {
		t.Fatalf("err=%v", err)
	}
}

func TestShippedDataLoads(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	if len(pool) != 195 { // EFX-083: Barren Waste (MYT 118); CRD-037: Goblin Shaman, Knight Chaplain (BAS 25, 53), Out of the Wolf's Belly (MYT 92); EFX-092: Hatchery Keeper, Scavenge, Acorn Keeper, Gleaning (BAS 12, 24, 40, 75), Turtle Claw, Book of Life and Death (MYT 37, 70); EFX-093: Oath of Two Blades (BAS 51); every later card renumbered. Before: BAS 70 (EFX-085 Law of One 69, Single Banner 70, EFX-088 Fireball 68, EFX-077 Molten Giant 67; EFX-055 cards 3, 4 and 9) + MYT 114 (EFX-086 Bottomless Well 114, EFX-078 / EFX-079 Falling Stars 113, Omen Comet 112, EFX-089 Nightmare Room 111, EFX-081 Scales of Fate 110, EFX-091 Backfire 109, EFX-084 Bookworm, Hungry Ghost, Whirlpool 106-108, RUL-030 / EFX-082 Moth Spirit, Hush Crow, Night Owl 102-104, Lookout Tower 105, EFX-080 Royal Edict 100, Silencing Seal 101, EFX-090 Bitter Fruit 99, EFX-087 Clean Slate 98, EFX-075 Borrowed Luck 97, EFX-088 Volcanic Burst 96, EFX-076 River Serpent 95, CRD-029 faction-less 90-94, CRD-017, CRD-011, EFX-069, EFX-068, EFX-057, EFX-067, EFX-063, EFX-061, EFX-066, RUL-021, EFX-058, CRD-015, EFX-059, EFX-064, CRD-016, EFX-056, EFX-060, EFX-073, EFX-071, EFX-062, EFX-065, EFX-070, RUL-019, RUL-020, RUL-022)
		t.Fatalf("pool=%d", len(pool))
	}
	decks, err := LoadDecks("../../data/decks", pool, meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"dragon", "forest", "goblin", "knight", "lac_hong_swarm", "lac_hong_water", "lac_hong_crossbow", "lac_hong_growth", "tay_du_pilgrims", "tay_du_heaven", "tay_du_demons", "fairy_tale_forest", "fairy_tale_palace"} { // CRD-020, CRD-026, CRD-027: the four Lạc Hồng, three Tây Du and two Cổ Tích decks
		d, ok := decks[k]
		if !ok || len(d.Cards) < 22 || len(d.Cards) > 26 { // CRD-035: about 24 each, exact sizes in TestShippedDeckShape
			t.Fatalf("deck %s: %v", k, d)
		}
	}
}

func TestValidImageName(t *testing.T) {
	for name, want := range map[string]bool{
		"wolf.webp": true, "Wolf.PNG": true, "big wolf.jpg": true, "a.jpeg": true,
		"": false, ".": false, "..": false, ".png": false, "a/b.png": false, `a\b.png`: false,
		"..png": false, "x.svg": false, "x": false, "a\x00.png": false,
	} {
		if got := ValidImageName(name); got != want {
			t.Errorf("ValidImageName(%q) = %v, want %v", name, got, want)
		}
	}
}

// poolFrom writes yml as the only card file and loads it.
func poolFrom(t *testing.T, yml string) (map[string]engine.Card, map[string]CardMeta, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	pool, meta, _, err := LoadPool(dir)
	return pool, meta, err
}

func wantErr(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Fatalf("err %q lacks %q", err, p)
		}
	}
}

const slimeYAML = `series: { code: BAS, name: Cơ bản }
cards:
  - id: slime
    no: 1
    name: Slime
    name_vi: Slime
    atk: 1
    def: 2
    rarity: common
    printings:
      - style: normal
`

func TestLoadSeriesFormat(t *testing.T) {
	pool, meta, err := poolFrom(t, slimeYAML)
	if err != nil {
		t.Fatal(err)
	}
	m := meta["slime"]
	if m.Series != (Series{Code: "BAS", Name: "Cơ bản"}) || m.No != 1 || m.Rarity != "common" ||
		len(m.Printings) != 1 || m.Printings[0] != (Printing{Style: "normal"}) {
		t.Fatalf("meta %+v", m)
	}
	if c := pool["slime"]; c.Name != "Slime" || c.ATK != 1 || c.DEF != 2 || c.Printing != "normal" {
		t.Fatalf("pool card %+v", c)
	}
}

func TestOldListFormatRejected(t *testing.T) {
	_, _, err := poolFrom(t, "- {id: a, name: A, atk: 1, def: 1}\n")
	wantErr(t, err, "a.yaml", "old list format")
}

func TestMissingSeriesRejected(t *testing.T) {
	body := slimeYAML[strings.Index(slimeYAML, "cards:"):]
	for name, head := range map[string]string{
		"absent":     "",
		"empty code": "series: { code: '', name: X }\n",
		"empty name": "series: { code: BAS, name: '' }\n",
	} {
		_, _, err := poolFrom(t, head+body)
		if err == nil || !strings.Contains(err.Error(), "series") {
			t.Fatalf("%s: err=%v", name, err)
		}
	}
}

func TestCardNameRequired(t *testing.T) {
	for name, repl := range map[string]string{
		"empty":    "name: ''",
		"blank":    "name: '   '",
		"too long": "name: " + strings.Repeat("x", 31),
	} {
		_, _, err := poolFrom(t, strings.Replace(slimeYAML, "name: Slime", repl, 1))
		if err == nil || !strings.Contains(err.Error(), "slime") || !strings.Contains(err.Error(), "name must be 1-30 characters") {
			t.Fatalf("%s: err=%v", name, err)
		}
	}
}

func TestCardNameTrimmedAndThirtyAccepted(t *testing.T) {
	pool, _, err := poolFrom(t, strings.Replace(slimeYAML, "name: Slime", "name: '  "+strings.Repeat("x", 30)+" '", 1))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["slime"].Name; got != strings.Repeat("x", 30) {
		t.Fatalf("name = %q, want trimmed 30 x", got)
	}
}

func TestUnknownCardFieldRejected(t *testing.T) {
	_, _, err := poolFrom(t, strings.Replace(slimeYAML, "name: Slime", "name: Slime\n    atck: 5", 1))
	wantErr(t, err, "atck")
}

func TestDuplicateNoInSeriesRejected(t *testing.T) {
	yml := slimeYAML + "  - { id: other, no: 1, name: O, name_vi: O, atk: 1, def: 1, rarity: rare, printings: [{style: normal}] }\n"
	_, _, err := poolFrom(t, yml)
	wantErr(t, err, "duplicate", "no")
}

func TestDuplicateStyleRejected(t *testing.T) {
	yml := strings.Replace(slimeYAML, "      - style: normal\n", "      - style: normal\n      - style: normal\n", 1)
	_, _, err := poolFrom(t, yml)
	wantErr(t, err, "slime", "duplicate", "normal")
}

func TestUnknownStyleRejected(t *testing.T) {
	_, _, err := poolFrom(t, strings.Replace(slimeYAML, "style: normal", "style: shiny", 1))
	wantErr(t, err, "slime", "shiny")
}

func TestUnknownRarityRejected(t *testing.T) {
	_, _, err := poolFrom(t, strings.Replace(slimeYAML, "rarity: common", "rarity: mythic", 1))
	wantErr(t, err, "slime", "mythic")
}

func TestEmptyPrintingsRejected(t *testing.T) {
	yml := strings.Replace(slimeYAML, "    printings:\n      - style: normal\n", "    printings: []\n", 1)
	_, _, err := poolFrom(t, yml)
	wantErr(t, err, "slime", "printing")
}

func TestPrintingImageKept(t *testing.T) {
	yml := strings.Replace(slimeYAML, "- style: normal", "- { style: normal, image: slime.webp }", 1)
	_, meta, err := poolFrom(t, yml)
	if err != nil {
		t.Fatal(err)
	}
	if got := meta["slime"].Printings[0].Image; got != "slime.webp" {
		t.Fatalf("image %q", got)
	}
	bad := strings.Replace(slimeYAML, "- style: normal", "- { style: normal, image: ../x.png }", 1)
	_, meta, err = poolFrom(t, bad)
	if err != nil {
		t.Fatal(err)
	}
	if got := meta["slime"].Printings[0].Image; got != "" {
		t.Fatalf("invalid image name kept: %q", got)
	}
}

// deckFixture is a pool with slime (normal, foil) plus the 30-card deck text.
func deckFixture(t *testing.T, deckYAML string) (map[string]Deck, error) {
	t.Helper()
	yml := strings.Replace(slimeYAML, "      - style: normal\n", "      - style: normal\n      - style: foil\n", 1)
	pool, meta, err := poolFrom(t, yml)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "d.yaml"), []byte(deckYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	return LoadDecks(dir, pool, meta, Limits{"slime": 30})
}

func TestDeckPrintingUnknownRejected(t *testing.T) {
	_, err := deckFixture(t, "name: D\ncards:\n  - { id: slime, count: 30, printing: manga }\n")
	wantErr(t, err, "d.yaml", "Slime không có bản in Manga")
}

func TestDeckSameCardTwoPrintings(t *testing.T) {
	decks, err := deckFixture(t, "name: D\ncards:\n  - { id: slime, count: 20, printing: normal }\n  - { id: slime, count: 10, printing: foil }\n")
	if err != nil {
		t.Fatal(err)
	}
	d := decks["d"]
	if len(d.Cards) != 30 {
		t.Fatalf("len %d", len(d.Cards))
	}
	for i, c := range d.Cards {
		want := "normal"
		if i >= 20 {
			want = "foil"
		}
		if c.Printing != want {
			t.Fatalf("card %d printing %q, want %q", i, c.Printing, want)
		}
	}
}

func TestDeckDefaultPrinting(t *testing.T) {
	decks, err := deckFixture(t, "name: D\ncards:\n  - { id: slime, count: 30 }\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := decks["d"].Cards[0].Printing; got != "normal" {
		t.Fatalf("default printing %q", got)
	}
}

// Expanded id order of the shipped decks (CRD-009): a deck expands in file order, each line its
// count times, and a seed replays a match only while that order holds. Re-pinned 2026-12-01 when the
// shared EFX-055 cards joined the four decks (owner-approved), and 2026-12-09 for the thinner decks (CRD-035).
const (
	dragonOrder = "dragon_egg,dragon_egg,dragon_egg,dragon_matriarch,dragon_matriarch,fire_dragonkin,fire_dragonkin,fire_dragonkin,celestial_dragonkin,celestial_dragonkin,celestial_dragonkin,dragon_whelp,dragon_whelp,legendary_dragon,hatchery_keeper,hatchery_keeper,dragon_scale_armor,dragon_heart,dragon_sanctuary,dragon_tomb,ancient_oath,ancient_oath,gust,lucky_rummage"
	forestOrder = "wolf_pup,wolf_pup,wolf_pup,elf_archer,elf_archer,dark_elf,dark_elf,stone_golem,stone_golem,forest_guardian,forest_guardian,treant,forest_cleric,sylvan_sovereign,acorn_keeper,acorn_keeper,ancient_forest,forest_rain,binding_roots,forest_labyrinth,seed_of_life,vine_trap,vine_trap,cataclysm,gust"
	goblinOrder = "goblin_scout,goblin_scout,goblin_scout,goblin_warrior,goblin_warrior,goblin_warrior,baby_goblin,baby_goblin,baby_goblin,goblin_drummer,goblin_drummer,goblin_elder,goblin_elder,goblin_queen,goblin_queen,goblin_king,goblin_shaman,goblin_shaman,goblin_axe,goblin_rally,goblin_village,goblin_trap,goblin_trap,scavenge,cataclysm"
	knightOrder = "squire,squire,squire,knights_page,knights_page,knights_page,cavalier,cavalier,cavalier,elite_swordsman,elite_swordsman,dark_knight,dark_knight,knight_commander,knight_chaplain,knight_chaplain,oath_of_two_blades,knights_shield,knighting_ceremony,knights_challenge,knights_challenge,declaration_of_war,gust,guardian_veil"
)

func TestDeckExpansionOrderUnchanged(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	decks, err := LoadDecks("../../data/decks", pool, meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"dragon": dragonOrder, "forest": forestOrder, "goblin": goblinOrder, "knight": knightOrder} {
		ids := make([]string, len(decks[key].Cards))
		for i, c := range decks[key].Cards {
			ids[i] = c.ID
		}
		if got := strings.Join(ids, ","); got != want {
			t.Errorf("%s order changed:\n got %s\nwant %s", key, got, want)
		}
	}
}

func TestBasicPoolHasSixtySixCardsNormalFirst(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	bas := 0
	for id := range pool {
		if meta[id].Series.Code == "BAS" {
			bas++
		}
	}
	if bas != 77 || len(pool) != len(meta) { // CRD-037: Goblin Shaman BAS 25, Knight Chaplain BAS 53 (Gleaning now 77)
		t.Fatalf("BAS=%d pool=%d meta=%d", bas, len(pool), len(meta))
	}
	raw, err := os.ReadFile("../../data/cards/basic.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var file cardFileYAML
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	for i, c := range file.Cards {
		if c.No != i+1 || meta[c.ID].No != i+1 {
			t.Errorf("file card %d (%s): no=%d meta no=%d, want %d", i, c.ID, c.No, meta[c.ID].No, i+1)
		}
	}
	for id, c := range pool {
		if c.Printing != "normal" {
			t.Errorf("%s pool printing %q, want normal", id, c.Printing)
		}
	}
	for id, m := range meta {
		// Every card has a normal printing, listed first so it is the default; special
		// cards may add more styles after it.
		if len(m.Printings) == 0 || m.Printings[0].Style != "normal" {
			t.Errorf("%s printings %+v, want normal first", id, m.Printings)
		}
		if !validRarity(m.Rarity) {
			t.Errorf("%s rarity %q", id, m.Rarity)
		}
		if m.Series.Code != "BAS" && m.Series.Code != "MYT" {
			t.Errorf("%s series %+v", id, m.Series)
		}
	}
}

// TestMythPoolHas117CardsNormalFirst pins the MYT pool the MYT pack rolls from (CRD-014): the
// card count (tokens excluded), numbering 1..N with no gap, a normal printing first, and at
// least one card of every rarity the pack's slot tables weigh.
func TestMythPoolHas117CardsNormalFirst(t *testing.T) {
	pool, meta, tokens, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	myt, byRarity := 0, map[string]int{}
	for id, m := range meta {
		if m.Series.Code != "MYT" {
			continue
		}
		if _, isToken := tokens[id]; isToken {
			t.Errorf("%s is a token in the MYT card list", id)
		}
		if _, inPool := pool[id]; !inPool {
			t.Errorf("%s missing from the pool", id)
		}
		myt++
		byRarity[m.Rarity]++
		if len(m.Printings) == 0 || m.Printings[0].Style != "normal" {
			t.Errorf("%s printings %+v, want normal first", id, m.Printings)
		}
	}
	if myt != 117 {
		t.Fatalf("MYT=%d, want 117", myt)
	}
	for _, r := range []string{"common", "rare", "epic", "legendary"} {
		if byRarity[r] == 0 {
			t.Errorf("MYT has no %s card; the MYT pack weighs it", r)
		}
	}
	raw, err := os.ReadFile("../../data/cards/myt.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var file cardFileYAML
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Cards) != myt {
		t.Fatalf("myt.yaml lists %d cards, meta has %d MYT", len(file.Cards), myt)
	}
	for i, c := range file.Cards {
		if c.No != i+1 || meta[c.ID].No != i+1 {
			t.Errorf("file card %d (%s): no=%d meta no=%d, want %d", i, c.ID, c.No, meta[c.ID].No, i+1)
		}
	}
}

func TestCardLevelImageRejected(t *testing.T) {
	dir := t.TempDir()
	body := "series: { code: TST, name: Test }\ncards:\n  - { id: a, no: 1, name: A, name_vi: A, atk: 1, def: 1, rarity: common, image: a.png, printings: [{ style: normal }] }\n"
	if err := os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, _, err := LoadPool(dir)
	if err == nil || !strings.Contains(err.Error(), "bad.yaml") {
		t.Fatalf("err=%v, want load error naming bad.yaml", err)
	}
}

func TestDeckUnknownKeyRejected(t *testing.T) {
	pool, meta, _, err := LoadPool("testdata/ok")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	body := "name: X\ncards:\n  - { id: a, count: 30, printng: foil }\n"
	if err := os.WriteFile(filepath.Join(dir, "typo.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = LoadDecks(dir, pool, meta, nil)
	if err == nil || !strings.Contains(err.Error(), "typo.yaml") {
		t.Fatalf("err=%v, want load error naming typo.yaml", err)
	}
}

func poolWithCard(t *testing.T, extra string) (map[string]engine.Card, map[string]CardMeta, error) {
	t.Helper()
	dir := t.TempDir()
	body := "series: { code: TST, name: Test }\ncards:\n  - id: x\n    no: 1\n    name: X\n    name_vi: X\n    atk: 1\n    def: 1\n    rarity: common\n    printings: [{ style: normal }]\n" + extra
	if err := os.WriteFile(filepath.Join(dir, "x.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	pool, meta, _, err := LoadPool(dir)
	return pool, meta, err
}

func TestEffectLoaded(t *testing.T) {
	pool, meta, err := poolWithCard(t, "    effects: { script: draw.lua, list: [{ trigger: destroyed, text: Draw a card., text_en: en }] }\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["x"].Effects; len(got) != 1 || got[0] != (engine.Effect{Trigger: TriggerDestroyed, Text: "en"}) {
		t.Fatalf("effects %+v", got)
	}
	if e := meta["x"].Effects; e == nil || e.Script != "draw.lua" || !slices.Equal(e.Triggers, []string{TriggerDestroyed}) {
		t.Fatalf("meta effects %+v", e)
	}
}

func TestEffectsListParsed(t *testing.T) {
	pool, meta, err := poolWithCard(t, "    effects:\n      script: multi.lua\n      list:\n        - { trigger: destroyed, text: A., text_en: en }\n        - { trigger: graveyard, text: B., text_en: en }\n        - { trigger: kill, text: C., text_en: en }\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []engine.Effect{{Trigger: "destroyed", Text: "en"}, {Trigger: "graveyard", Text: "en"}, {Trigger: "kill", Text: "en"}}
	if !slices.Equal(pool["x"].Effects, want) {
		t.Fatalf("effects %+v, want %+v", pool["x"].Effects, want)
	}
	if e := meta["x"].Effects; e == nil || e.Script != "multi.lua" || !slices.Equal(e.Triggers, []string{"destroyed", "graveyard", "kill"}) {
		t.Fatalf("meta effects %+v", e)
	}
}

func TestEffectAbsentIsNil(t *testing.T) {
	pool, meta, err := poolWithCard(t, "")
	if err != nil || meta["x"].Effects != nil || len(pool["x"].Effects) != 0 {
		t.Fatalf("err=%v effects=%+v", err, meta["x"].Effects)
	}
}

func TestEffectsInvalid(t *testing.T) {
	for _, c := range []struct {
		name, yml string
		want      []string
	}{
		{"duplicate trigger", "    effects: { script: a.lua, list: [{ trigger: kill, text: A., text_en: en }, { trigger: kill, text: B., text_en: en }] }\n", []string{`"x"`, "kill"}},
		{"unknown trigger", "    effects: { script: a.lua, list: [{ trigger: exploded, text: A., text_en: en }] }\n", []string{`"x"`, "exploded"}},
		{"missing trigger", "    effects: { script: a.lua, list: [{ text: A., text_en: en }] }\n", []string{`"x"`, "trigger"}},
		{"empty list", "    effects: { script: a.lua, list: [] }\n", []string{`"x"`, "list"}},
		{"no list", "    effects: { script: a.lua }\n", []string{`"x"`, "list"}},
		{"missing script", "    effects: { list: [{ trigger: kill, text: A., text_en: en }] }\n", []string{`"x"`, "script"}},
		{"bad script name", "    effects: { script: ../a.lua, list: [{ trigger: kill, text: A., text_en: en }] }\n", []string{`"x"`, "script"}},
		{"empty text", "    effects: { script: a.lua, list: [{ trigger: kill, text: \"  \", text_en: en }] }\n", []string{`"x"`, "text"}},
		{"old effect key", "    effect: { trigger: kill, script: a.lua, text: A., text_en: en }\n", []string{"x.yaml", "effect"}},
		{"unknown key in entry", "    effects: { script: a.lua, list: [{ trigger: kill, text: A., text_en: en, extra: 1 }] }\n", []string{"x.yaml", "field extra not found"}},
	} {
		_, _, err := poolWithCard(t, c.yml)
		if err == nil {
			t.Errorf("%s: accepted", c.name)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: error %q lacks %q", c.name, err, w)
			}
		}
	}
}

func TestEffectBodyStartsWithKeyword(t *testing.T) {
	for _, text := range []string{"Xuống mộ: rút 1 lá.", "bị phá: rút 1 lá.", "Khi bị phá rút 1 lá.", "Hiến tế : x"} {
		if _, _, err := poolWithCard(t, "    effects: { script: draw.lua, list: [{ trigger: graveyard, text: \""+text+"\", text_en: en }] }\n"); err == nil {
			t.Errorf("%q accepted", text)
		}
	}
}

func TestShippedEffectTriggers(t *testing.T) {
	pool, _, _, err := LoadPool(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["goblin_scout"]; !slices.Equal(c.Effects, []engine.Effect{{Trigger: "graveyard", Text: "draw 1 card.", Draws: true}}) {
		t.Fatalf("goblin %+v", c.Effects)
	}
	if c := pool["slime"]; !slices.Equal(c.Effects, []engine.Effect{{Trigger: "destroyed", Text: "you may Special Summon 1 Baby Slime (ATK 1 / DEF 1)."}}) {
		t.Fatalf("slime %+v", c.Effects)
	}
}

func slimeWith(extra string) string { return slimeYAML + extra }

func TestCostParsed(t *testing.T) {
	pool, _, err := poolFrom(t, slimeWith("    cost: { sacrifice: 2, hp: 3 }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["slime"].Cost; got != (engine.Cost{Sacrifice: 2, HP: 3}) {
		t.Fatalf("cost=%+v", got)
	}
}

func TestCostRanges(t *testing.T) {
	for _, c := range []struct{ name, yml, key string }{
		{"sacrifice0", "    cost: { sacrifice: 0 }\n", "cost.sacrifice"},
		{"sacrifice4", "    cost: { sacrifice: 4 }\n", "cost.sacrifice"},
		{"hp0", "    cost: { hp: 0 }\n", "cost.hp"},
		{"hp100", "    cost: { hp: 100 }\n", "cost.hp"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := poolFrom(t, slimeWith(c.yml))
			wantErr(t, err, "a.yaml", "slime", c.key)
		})
	}
}

func TestSelfDestructParsed(t *testing.T) {
	pool, _, err := poolFrom(t, slimeWith("    self_destruct: [after_attack, targeted]\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := pool["slime"].SelfDestruct
	if len(got) != 2 || got[0] != engine.SDAfterAttack || got[1] != engine.SDTargeted {
		t.Fatalf("self_destruct=%v", got)
	}
}

func TestSelfDestructInvalid(t *testing.T) {
	for _, c := range []struct{ name, yml string }{
		{"empty", "    self_destruct: []\n"},
		{"unknown", "    self_destruct: [explode]\n"},
		{"duplicate", "    self_destruct: [hand_empty, hand_empty]\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := poolFrom(t, slimeWith(c.yml))
			wantErr(t, err, "a.yaml", "slime", "self_destruct")
		})
	}
}

func TestTokenRejectsCostAndSelfDestruct(t *testing.T) {
	tok := "tokens:\n  - id: x_token\n    name: X\n    name_vi: X\n    atk: 1\n    def: 1\n    printings: [{style: normal}]\n"
	_, _, err := poolFrom(t, slimeYAML+tok+"    cost: { hp: 1 }\n")
	wantErr(t, err, "cost")
	_, _, err = poolFrom(t, slimeYAML+tok+"    self_destruct: [hand_empty]\n")
	wantErr(t, err, "self_destruct")
}

// TestShippedCardPrices pins every shipped card's summon price and self-destruct: prices are the
// owner's, so a card not listed here must have none.
func TestShippedCardPrices(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	priced := map[string]bool{
		"legendary_dragon":    true, // EFX-004: TestLegendaryDragonData pins it
		"goblin_king":         true, // RUL-007: TestShippedGoblinKingPresence pins it
		"celestial_dragonkin": true, // RUL-013: TestCelestialDragonkinData (internal/effects) pins it
		"goblin_queen":        true, // EFX-008: TestGoblinQueenTextAndCost (internal/effects) pins it
		"knight_commander":    true, // RUL-016: TestKnightCommanderData (internal/effects) pins it
		"lac_viet_warrior":    true, // CRD-015: TestLacHongWaveData (internal/cards) pins it
		"heavenly_soldier":    true, // CRD-016: TestTayDuWaveData pins it (Hiện diện Phe Tây Du)
		"white_dragon_horse":  true, // EFX-056: TestTayDuWaveData pins it (Hiện diện "Tang Sanzang")
		"lac_long_quan":       true, // RUL-019: TestLacLongQuanData (internal/effects) pins it
	}
	sacrificeOne := map[string]bool{"fairy_godmother": true, "sleeping_beauty": true, "elite_swordsman": true, "dark_knight": true, "dragon_whelp": true, "ancient_guardian": true, "dragon_matriarch": true, "zhu_bajie": true, "erlang_shen": true, "guanyin": true, "thuy_tinh": true, "golden_silver_horn_kings": true, "hung_king_xviii": true, "au_co": true} // EFX-015; Thuy Tinh RUL-020; Zhu Bajie, Erlang Shen, Guanyin CRD-016; Dragon Whelp by owner decision 2026-11-26; Ancient Guardian EFX-027; Dragon Matriarch EFX-032
	sacrificeTwo := map[string]bool{"evil_queen": true, "sylvan_sovereign": true, "sun_wukong": true, "jade_emperor": true, "bull_demon_king": true, "an_duong_vuong": true, "big_bad_wolf": true}                                                                                                                                                                  // EFX-045; Sun Wukong, Jade Emperor CRD-016; Bull Demon King EFX-056; An Duong Vuong EFX-062; Big Bad Wolf CRD-011
	for id, card := range pool {
		if id == "phoenix_warrior" { // EFX-012: TestShippedUndyingRecall pins it
			continue
		}
		if priced[id] {
			if id == "goblin_king" && (card.Cost.Sacrifice != 0 || card.Cost.HP != 0 || len(card.SelfDestruct) != 0) {
				t.Errorf("goblin_king has a price: cost %+v self_destruct %v", card.Cost, card.SelfDestruct)
			}
			continue
		}
		want := engine.Cost{}
		if sacrificeOne[id] {
			want = engine.Cost{Sacrifice: 1}
		}
		if sacrificeTwo[id] {
			want = engine.Cost{Sacrifice: 2}
		}
		if card.Cost != want || len(card.SelfDestruct) != 0 {
			t.Errorf("card %q has cost %+v self_destruct %v, want cost %+v and no self_destruct", id, card.Cost, card.SelfDestruct, want)
		}
	}
}

// TestShippedTaunt pins which shipped cards carry Khiêu khích (EFX-013).
func TestShippedTaunt(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for id, card := range pool {
		if want := id == "goblin_warrior" || id == "ancient_guardian" || id == "tang_sanzang" || id == "golden_turtle" || id == "brick_house_pig" || id == "son_tinh"; card.Taunt != want { // EFX-013, EFX-027, EFX-056, EFX-062, EFX-070, RUL-020
			t.Errorf("card %q taunt %v, want %v", id, card.Taunt, want)
		}
	}
}

func TestTauntParsed(t *testing.T) {
	pool, _, err := poolWithCard(t, "    taunt: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].Taunt {
		t.Fatal("Taunt not set")
	}
	pool, _, err = poolWithCard(t, "")
	if err != nil || pool["x"].Taunt {
		t.Fatalf("err=%v taunt=%v", err, pool["x"].Taunt)
	}
	tok := "tokens:\n  - id: y_token\n    name: Y\n    name_vi: Y\n    atk: 1\n    def: 1\n    taunt: true\n    printings: [{style: normal}]\n"
	if _, _, err := poolWithCard(t, tok); err == nil {
		t.Fatal("token with taunt must be a load error")
	}
}

func TestUndyingParsed(t *testing.T) {
	pool, _, err := poolWithCard(t, "    undying: 2\n")
	if err != nil {
		t.Fatal(err)
	}
	if pool["x"].Undying != 2 {
		t.Fatalf("Undying = %d", pool["x"].Undying)
	}
	for _, bad := range []string{"    undying: 10\n", "    undying: -1\n"} {
		if _, _, err := poolWithCard(t, bad); err == nil || !strings.Contains(err.Error(), `card "x" undying`) || !strings.Contains(err.Error(), "out of range 0-9 (0 = none)") {
			t.Fatalf("%q: err = %v", bad, err)
		}
	}
	tok := "tokens:\n  - id: y_token\n    name: Y\n    name_vi: Y\n    atk: 1\n    def: 1\n    undying: 1\n    printings: [{style: normal}]\n"
	if _, _, err := poolWithCard(t, tok); err == nil {
		t.Fatal("token with undying must be a load error")
	}
}

func TestRecallParsed(t *testing.T) {
	pool, _, err := poolWithCard(t, "    recall: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].Recall {
		t.Fatal("Recall not set")
	}
	tok := "tokens:\n  - id: y_token\n    name: Y\n    name_vi: Y\n    atk: 1\n    def: 1\n    recall: true\n    printings: [{style: normal}]\n"
	if _, _, err := poolWithCard(t, tok); err == nil {
		t.Fatal("token with recall must be a load error")
	}
}

func TestFlyingParsed(t *testing.T) {
	pool, _, err := poolWithCard(t, "    flying: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].Flying {
		t.Fatal("Flying not set")
	}
	tok := "tokens:\n  - id: y_token\n    name: Y\n    name_vi: Y\n    atk: 1\n    def: 1\n    flying: true\n    printings: [{style: normal}]\n"
	if _, _, err := poolWithCard(t, tok); err == nil {
		t.Fatal("token with flying must be a load error")
	}
}

// TestWaterImmuneParsed (RUL-020): `water_immune` is a monster key; a token, a spell or a trap carrying it is a load error.
func TestWaterImmuneParsed(t *testing.T) {
	pool, _, err := poolWithCard(t, "    water_immune: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].WaterImmune {
		t.Fatal("WaterImmune not set")
	}
	if pool, _, err = poolWithCard(t, ""); err != nil || pool["x"].WaterImmune {
		t.Fatalf("err=%v immune=%v", err, pool["x"].WaterImmune)
	}
	tok := "tokens:\n  - id: y_token\n    name: Y\n    name_vi: Y\n    atk: 1\n    def: 1\n    water_immune: true\n    printings: [{style: normal}]\n"
	if _, _, err := poolWithCard(t, tok); err == nil {
		t.Fatal("token with water_immune must be a load error")
	}
}

// TestShippedWaterImmune pins which shipped cards ignore the Mực nước's Thu hồi: only Thủy Tinh (RUL-020).
func TestShippedWaterImmune(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for id, card := range pool {
		if card.WaterImmune != (id == "thuy_tinh") {
			t.Errorf("card %q water_immune %v", id, card.WaterImmune)
		}
	}
}

// TestShippedUndyingRecall pins Bất tử and Thu hồi on the shipped cards (EFX-012, EFX-014).
func TestShippedUndyingRecall(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	for id, card := range pool {
		wantUndying := 0
		switch id {
		case "phoenix_warrior":
			wantUndying = 2 // EFX-029
		case "ancient_guardian":
			wantUndying = 1 // EFX-027
		case "sun_wukong":
			wantUndying = 2 // CRD-016
		}
		if card.Undying != wantUndying || card.Recall != (id == "shadow_assassin" || id == "cuoi") { // Chú Cuội: Thu hồi (EFX-067)
			t.Errorf("card %q undying %d recall %v", id, card.Undying, card.Recall)
		}
	}
	if c := pool["phoenix_warrior"].Cost; c != (engine.Cost{Sacrifice: 2}) {
		t.Errorf("phoenix_warrior cost %+v, want Hiến tế 2", c)
	}
}

func TestLegendaryDragonData(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	d := pool["legendary_dragon"]
	if d.Cost != (engine.Cost{Sacrifice: 2}) || len(d.SelfDestruct) != 0 || !slices.Equal(d.Effects, []engine.Effect{{Trigger: TriggerKill, Text: "+1 ATK."}}) {
		t.Fatalf("legendary_dragon %+v", d)
	}
	if e := meta["legendary_dragon"].Effects; e == nil || e.Script != "legendary_dragon.lua" || !slices.Equal(e.Triggers, []string{TriggerKill}) {
		t.Fatalf("effect %+v", e)
	}
}

func TestKillTriggerParsed(t *testing.T) {
	pool, _, err := poolWithCard(t, "    effects: { script: k.lua, list: [{ trigger: kill, text: +1 ATK., text_en: en }] }\n")
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].HasTrigger(TriggerKill) {
		t.Fatalf("effects %+v", pool["x"].Effects)
	}
}

func TestActivatedTriggersParsed(t *testing.T) {
	for _, trigger := range []string{TriggerPerTurn, TriggerFromGraveyard} {
		pool, _, err := poolWithCard(t, "    effects: { script: a.lua, list: [{ trigger: "+trigger+", text: rút 1 lá., text_en: en }] }\n")
		if err != nil {
			t.Fatalf("%s: %v", trigger, err)
		}
		if !pool["x"].HasTrigger(trigger) {
			t.Fatalf("effects %+v, want trigger %q", pool["x"].Effects, trigger)
		}
	}
}

func TestPresenceParsed(t *testing.T) {
	for _, c := range []struct {
		name, yml string
		want      engine.Presence
	}{
		{"name", "    cost: { presence: { name: \"Goblin Queen\" } }\n", engine.Presence{Name: "Goblin Queen"}},
		{"contains trimmed", "    cost: { presence: { contains: \" Goblin \" } }\n", engine.Presence{Contains: "Goblin"}},
		{"faction trimmed", "    cost: { presence: { faction: \" goblin \" } }\n", engine.Presence{Faction: "goblin"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			pool, _, err := poolFrom(t, slimeWith(c.yml))
			if err != nil {
				t.Fatal(err)
			}
			got := pool["slime"].Cost.Presence
			if got == nil || *got != c.want {
				t.Fatalf("presence=%+v, want %+v", got, c.want)
			}
		})
	}
	pool, _, err := poolFrom(t, slimeWith("    cost: { sacrifice: 1, hp: 2, presence: { name: Queen } }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c := pool["slime"].Cost; c.Sacrifice != 1 || c.HP != 2 || c.Presence == nil {
		t.Fatalf("cost=%+v", c)
	}
}

func TestPresenceInvalid(t *testing.T) {
	for _, c := range []struct{ name, yml string }{
		{"both", "    cost: { presence: { name: A, contains: B } }\n"},
		{"neither", "    cost: { presence: {} }\n"},
		{"faction and name", "    cost: { presence: { faction: goblin, name: A } }\n"},
		{"faction and contains", "    cost: { presence: { faction: goblin, contains: A } }\n"},
		{"unknown faction", "    cost: { presence: { faction: nope } }\n"},
		{"empty", "    cost: { presence: { name: \"\" } }\n"},
		{"blank", "    cost: { presence: { contains: \"   \" } }\n"},
		{"too long", "    cost: { presence: { name: \"" + strings.Repeat("x", 41) + "\" } }\n"},
		{"unknown key", "    cost: { presence: { nam: x } }\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := poolFrom(t, slimeWith(c.yml))
			if c.name == "unknown key" {
				// strict YAML decoding rejects it for the whole file, before any card id is known
				wantErr(t, err, "a.yaml", "nam")
				return
			}
			if c.name == "unknown faction" {
				wantErr(t, err, "slime", "faction", "nope")
				return
			}
			wantErr(t, err, "slime")
		})
	}
}

func TestShippedGoblinKingPresence(t *testing.T) {
	pool, _, _, err := LoadPool(filepath.Join("..", "..", "data", "cards"))
	if err != nil {
		t.Fatal(err)
	}
	p := pool["goblin_king"].Cost.Presence
	if p == nil || p.Name != "Goblin Queen" {
		t.Fatalf("goblin_king presence=%+v", p)
	}
}

func TestSacrificeMatchParsed(t *testing.T) {
	pool, _, err := poolFrom(t, slimeWith("    cost: { sacrifice: 1, sacrifice_match: { contains: \" Goblin \" } }\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := pool["slime"].Cost.SacrificeMatch
	if got == nil || *got != (engine.Presence{Contains: "Goblin"}) {
		t.Fatalf("sacrifice_match=%+v", got)
	}
	pool, _, err = poolFrom(t, slimeWith("    cost: { sacrifice: 1, sacrifice_match: { name: Slime } }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool["slime"].Cost.SacrificeMatch; got == nil || got.Name != "Slime" {
		t.Fatalf("sacrifice_match=%+v", got)
	}
}

func TestSacrificeMatchInvalid(t *testing.T) {
	for _, c := range []struct{ name, yml string }{
		{"without sacrifice", "    cost: { hp: 2, sacrifice_match: { name: A } }\n"},
		{"match only", "    cost: { sacrifice_match: { name: A } }\n"},
		{"both", "    cost: { sacrifice: 1, sacrifice_match: { name: A, contains: B } }\n"},
		{"neither", "    cost: { sacrifice: 1, sacrifice_match: {} }\n"},
		{"too long", "    cost: { sacrifice: 1, sacrifice_match: { name: \"" + strings.Repeat("x", 41) + "\" } }\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := poolFrom(t, slimeWith(c.yml))
			wantErr(t, err, "slime")
		})
	}
}
