package cards

import (
	"strings"
	"testing"
)

const hatchTokens = `tokens:
  - id: egg_token
    name: Egg
    name_vi: Trứng
    atk: 0
    def: 3
    hatch: { at: 2, into: chick_token, count: 2 }
    printings: [{style: normal}]
  - id: chick_token
    name: Chick
    name_vi: Gà Con
    atk: 1
    def: 1
    printings: [{style: normal}]
`

// EFX-057: a token's hatch resolves its into token at load.
func TestTokenHatchParsed(t *testing.T) {
	_, _, tokens, err := LoadPool(tokenDir(t, spellHeader+monsterBody+hatchTokens))
	if err != nil {
		t.Fatal(err)
	}
	h := tokens["egg_token"].Hatch
	if h == nil || h.At != 2 || h.Count != 2 || h.Into.ID != "chick_token" || h.Into.Name != "Chick" || h.Into.ATK != 1 || !h.Into.Token {
		t.Fatalf("hatch %+v", h)
	}
}

func TestTokenHatchInvalid(t *testing.T) {
	for name, repl := range map[string]string{
		"unknown into": "into: nope_token",
		"at 0":         "at: 0",
		"count 4":      "count: 4",
	} {
		old := map[string]string{"unknown into": "into: chick_token", "at 0": "at: 2", "count 4": "count: 2"}[name]
		yml := spellHeader + monsterBody + strings.Replace(hatchTokens, old, repl, 1)
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// EFX-067: deflect is monster card data.
func TestDeflectParsed(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, spellHeader+monsterBody+"    deflect: true\n"))
	if err != nil || !pool["x"].Deflect {
		t.Fatalf("err %v card %+v", err, pool["x"])
	}
	if _, _, _, err := LoadPool(tokenDir(t, spellCard("    deflect: true\n"))); err == nil {
		t.Fatal("deflect on a spell loaded")
	}
}
