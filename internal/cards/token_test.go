package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const slimeTokenYAML = `tokens:
  - id: slime_token
    name: Baby Slime
    name_vi: Slime Con
    atk: 1
    def: 1
    printings:
      - style: normal
        image: slime_token.webp
      - style: manga
        image: slime_token_manga.webp
`

// tokenDir writes yml as the only card file and returns its directory.
func tokenDir(t *testing.T, yml string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(yml), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestTokensLoaded(t *testing.T) {
	pool, _, tokens, err := LoadPool(tokenDir(t, slimeYAML+slimeTokenYAML))
	if err != nil {
		t.Fatal(err)
	}
	tok, ok := tokens["slime_token"]
	if !ok || len(tokens) != 1 {
		t.Fatalf("tokens = %+v", tokens)
	}
	if tok.Name != "Baby Slime" || tok.ATK != 1 || tok.DEF != 1 || len(tok.Printings) != 2 ||
		tok.Printings[1] != (Printing{Style: "manga", Image: "slime_token_manga.webp"}) {
		t.Fatalf("token = %+v", tok)
	}
	if _, in := pool["slime_token"]; in {
		t.Fatal("a token is in the card pool")
	}
}

func TestTokenIDMustEndToken(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, slimeYAML+strings.Replace(slimeTokenYAML, "slime_token", "slime_tok", 1)))
	wantErr(t, err, "slime_tok", "_token")
}

func TestTokenIDCollidesWithCardRejected(t *testing.T) {
	yml := slimeYAML + "  - { id: slime_token, no: 2, name: S, name_vi: S, atk: 1, def: 1, rarity: common, printings: [{style: normal}] }\n" + slimeTokenYAML
	_, _, _, err := LoadPool(tokenDir(t, yml))
	wantErr(t, err, "slime_token", "collides")
	// Two tokens with one id too.
	_, _, _, err = LoadPool(tokenDir(t, slimeYAML+slimeTokenYAML+strings.TrimPrefix(slimeTokenYAML, "tokens:\n")))
	wantErr(t, err, "slime_token", "duplicate")
}

func TestTokenFirstPrintingNormal(t *testing.T) {
	yml := strings.Replace(slimeTokenYAML, "style: normal", "style: fullart", 1)
	_, _, _, err := LoadPool(tokenDir(t, slimeYAML+yml))
	wantErr(t, err, "slime_token", "first printing", "normal")
}

func TestTokenUnknownKeyRejected(t *testing.T) {
	for _, key := range []string{"rarity: common", "no: 3", "effects: { script: x.lua, list: [{ trigger: kill, text: t, text_en: en }] }"} {
		yml := strings.Replace(slimeTokenYAML, "    def: 1\n", "    def: 1\n    "+key+"\n", 1)
		_, _, _, err := LoadPool(tokenDir(t, slimeYAML+yml))
		wantErr(t, err, "a.yaml")
	}
}

func TestDeckNamingTokenRejected(t *testing.T) {
	pool, meta, _, err := LoadPool(tokenDir(t, slimeYAML+slimeTokenYAML))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	body := "name: X\ncards:\n  - { id: slime_token, count: 30 }\n"
	if err := os.WriteFile(filepath.Join(dir, "d.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = LoadDecks(dir, pool, meta, nil)
	wantErr(t, err, "d.yaml", "Lá không tồn tại: slime_token")
}

func TestShippedTokens(t *testing.T) {
	_, _, tokens, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	tok, ok := tokens["slime_token"]
	if !ok || tok.Name != "Baby Slime" || tok.ATK != 1 || tok.DEF != 1 {
		t.Fatalf("slime_token = %+v", tok)
	}
	for _, p := range tok.Printings {
		if p.Image == "" {
			t.Fatalf("printing %q has no image", p.Style)
		}
		if _, err := os.Stat(filepath.Join("../../data/cards/images", p.Image)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTokenNameIsTrimmed(t *testing.T) {
	_, _, tokens, err := LoadPool(tokenDir(t, slimeYAML+strings.Replace(slimeTokenYAML, "name: Baby Slime", `name: "  Baby Slime  "`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if got := tokens["slime_token"].Name; got != "Baby Slime" {
		t.Fatalf("name = %q", got)
	}
}
