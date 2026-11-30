package cards

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCardRefs(t *testing.T) {
	if got := cardRefs("Triệu hồi ĐB 1 {card:wolf_pup} khác"); !reflect.DeepEqual(got, []string{"wolf_pup"}) {
		t.Fatalf("cardRefs = %v", got)
	}
	if got := cardRefs("không có placeholder"); len(got) != 0 {
		t.Fatalf("cardRefs = %v, want none", got)
	}
}

func TestResolveCardRefs(t *testing.T) {
	names := map[string]string{"elite_swordsman": "Elite Swordsman", "dark_knight": "Dark Knight"}
	got := resolveCardRefs("{card:elite_swordsman} (Thiện) hoặc {card:dark_knight} (Ác)", names)
	if want := "Elite Swordsman (Thiện) hoặc Dark Knight (Ác)"; got != want {
		t.Fatalf("resolveCardRefs = %q, want %q", got, want)
	}
}

// effectCardYAML is a slime whose one effect text and optional extra keys come from the caller.
func effectCardYAML(effectLines string) string {
	return slimeYAML + "    effects:\n      script: slime.lua\n      list:\n        - trigger: destroyed\n" + effectLines
}

func TestUnknownCardRefRejected(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, effectCardYAML("          text: rút 1 lá rồi {card:nope}\n          text_en: draw 1 card\n")))
	wantErr(t, err, `unknown card "nope"`, "a.yaml")
}

func TestPlaceholderResolvedForEngine(t *testing.T) {
	yml := effectCardYAML("          text: rút 1 lá rồi {card:slime_token}\n          text_en: draw 1 card, then {card:slime_token}\n") + slimeTokenYAML
	pool, meta, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pool["slime"].Effects[0].Text, "draw 1 card, then Baby Slime"; got != want {
		t.Fatalf("engine text = %q, want %q", got, want)
	}
	if got, want := meta["slime"].Loc.Effects[0].VI, "rút 1 lá rồi {card:slime_token}"; got != want {
		t.Fatalf("Loc VI = %q, want %q", got, want)
	}
}

func TestPlaceholderInTextENUnknownRejected(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, effectCardYAML("          text: rút 1 lá\n          text_en: draw {card:nope}\n")))
	wantErr(t, err, `unknown card "nope"`)
}

func TestTextENParsedWhenPresent(t *testing.T) {
	_, meta, _, err := LoadPool(tokenDir(t, effectCardYAML("          text: rút 1 lá\n          text_en: draw 1 card\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got := meta["slime"].Loc.Effects[0]; got != (LocalText{VI: "rút 1 lá", EN: "draw 1 card"}) {
		t.Fatalf("Loc effect = %+v", got)
	}
	for name, enLine := range map[string]string{
		"blank":         "          text_en: '   '\n",
		"keyword label": "          text_en: 'Destroyed: draw 1 card'\n",
		"lower case":    "          text_en: 'on attack : draw 1 card'\n",
	} {
		_, _, _, err := LoadPool(tokenDir(t, effectCardYAML("          text: rút 1 lá\n"+enLine)))
		if err == nil || !strings.Contains(err.Error(), "text_en") {
			t.Fatalf("%s: err = %v, want a text_en error", name, err)
		}
	}
}

// TestTextENRequired: every effect text and every field-spell text needs its English twin.
func TestTextENRequired(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, effectCardYAML("          text: rút 1 lá\n")))
	wantErr(t, err, `card "slime"`, `effect "destroyed" text_en is required`)
	_, _, _, err = LoadPool(tokenDir(t, bladeYAML))
	wantErr(t, err, `card "blade"`, "text text_en is required")
}

// bladeYAML is an equip spell whose text has no English twin yet: callers append `text_en`.
const bladeYAML = spellHeader + `  - id: blade
    no: 1
    name: Blade
    name_vi: Lưỡi Kiếm
    type: spell
    spell: equip
    rarity: common
    printings: [{style: normal}]
    equip: {atk: 2}
    text: "+2 ATK."
`

func TestFieldSpellTextEN(t *testing.T) {
	_, meta, _, err := LoadPool(tokenDir(t, bladeYAML+"    text_en: \"+2 ATK for the unit.\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := meta["blade"].Loc.Text; got == nil || *got != (LocalText{VI: "+2 ATK.", EN: "+2 ATK for the unit."}) {
		t.Fatalf("Loc text = %+v", got)
	}
	_, _, _, err = LoadPool(tokenDir(t, bladeYAML+"    text_en: \""+strings.Repeat("x", maxFieldText+1)+"\"\n"))
	wantErr(t, err, "text_en", "blade")
	_, _, _, err = LoadPool(tokenDir(t, bladeYAML+"    text_en: ' '\n"))
	wantErr(t, err, "text_en")
}

// TestPlaceholderInFieldSpellText: a field spell's text resolves for the engine (Card.Text) and
// stays raw in Loc.Text, in both languages.
func TestPlaceholderInFieldSpellText(t *testing.T) {
	yml := strings.Replace(bladeYAML, `text: "+2 ATK."`, `text: "+2 ATK cho {card:slime}."`, 1) +
		"    text_en: \"+2 ATK for {card:slime}.\"\n" +
		strings.Replace(slimeYAML[strings.Index(slimeYAML, "  - id: slime"):], "no: 1", "no: 2", 1)
	pool, meta, _, err := LoadPool(tokenDir(t, yml))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pool["blade"].Text, "+2 ATK for Slime."; got != want {
		t.Fatalf("engine text = %q, want %q", got, want)
	}
	want := LocalText{VI: "+2 ATK cho {card:slime}.", EN: "+2 ATK for {card:slime}."}
	if got := meta["blade"].Loc.Text; got == nil || *got != want {
		t.Fatalf("Loc text = %+v, want %+v", got, want)
	}
}

// TestPlaceholderNamesCardOfAnotherFile: a placeholder may name a card or a token declared in
// another file of the directory.
func TestPlaceholderNamesCardOfAnotherFile(t *testing.T) {
	dir := tokenDir(t, effectCardYAML("          text: \"{card:rock} và {card:pebble_token}\"\n          text_en: \"{card:rock} and {card:pebble_token}\"\n"))
	other := spellHeader + `  - id: rock
    no: 2
    name: Rock
    name_vi: Hòn Đá
    atk: 0
    def: 3
    rarity: common
    printings: [{style: normal}]
tokens:
  - id: pebble_token
    name: Pebble
    name_vi: Sỏi
    atk: 0
    def: 1
    printings: [{style: normal}]
`
	if err := os.WriteFile(filepath.Join(dir, "b.yaml"), []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	pool, meta, _, err := LoadPool(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pool["slime"].Effects[0].Text, "Rock and Pebble"; got != want {
		t.Fatalf("engine text = %q, want %q", got, want)
	}
	if got, want := meta["slime"].Loc.Effects[0].EN, "{card:rock} and {card:pebble_token}"; got != want {
		t.Fatalf("Loc EN = %q, want %q", got, want)
	}
}
