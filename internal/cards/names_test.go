package cards

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// TestShippedNamesEnglishWithVietnamese: every shipped card and token is named in English (ASCII
// only) and declares its Vietnamese name in name_vi, every word capitalised or a number ("Hiệp Sĩ Bóng Tối", "50 Lên Non",
// owner rule 2026-11-27); name_vi never reaches a match view.
func TestShippedNamesEnglishWithVietnamese(t *testing.T) {
	files, err := filepath.Glob("../../data/cards/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("card files: %v %v", files, err)
	}
	check := func(f, id, name, nameVI string) {
		for _, r := range name {
			if r > 0x7f {
				t.Errorf("%s: %q name %q is not English (non-ASCII %q)", f, id, name, r)
				break
			}
		}
		if strings.TrimSpace(nameVI) == "" {
			t.Errorf("%s: %q has no name_vi", f, id)
		}
		for _, word := range strings.Fields(nameVI) {
			if first, _ := utf8.DecodeRuneInString(word); !unicode.IsUpper(first) && !unicode.IsDigit(first) {
				t.Errorf("%s: %q name_vi %q: word %q must start with a capital letter", f, id, nameVI, word)
			}
		}
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var file cardFileYAML
		if err := yaml.Unmarshal(b, &file); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, c := range file.Cards {
			check(f, c.ID, c.Name, c.NameVI)
		}
		for _, tok := range file.Tokens {
			check(f, tok.ID, tok.Name, tok.NameVI)
		}
	}
}

// TestNameVIValidated: name_vi is 1-30 characters, trimmed into CardMeta / Token (the catalog's
// only source), while the engine card keeps the English name.
func TestNameVIValidated(t *testing.T) {
	ok := replaceOnce(t, slimeYAML, "    name_vi: Slime\n", "    name_vi: \" Quái nhầy \"\n")
	pool, meta, tokens, err := LoadPool(tokenDir(t, ok+replaceOnce(t, slimeTokenYAML, "    name_vi: Slime Con\n", "    name_vi: Slime con\n")))
	if err != nil {
		t.Fatal(err)
	}
	if pool["slime"].Name != "Slime" || meta["slime"].NameVI != "Quái nhầy" || tokens["slime_token"].NameVI != "Slime con" {
		t.Fatalf("name %q, meta name_vi %q, token name_vi %q", pool["slime"].Name, meta["slime"].NameVI, tokens["slime_token"].NameVI)
	}
	long := replaceOnce(t, slimeYAML, "    name_vi: Slime\n", "    name_vi: "+strings.Repeat("a", 31)+"\n")
	if _, _, _, err := LoadPool(tokenDir(t, long)); err == nil || !strings.Contains(err.Error(), "name_vi must be at most 30 characters") {
		t.Fatalf("31-char name_vi: err = %v", err)
	}
	blank := replaceOnce(t, slimeTokenYAML, "    name_vi: Slime Con\n", "    name_vi: \"   \"\n")
	if _, _, _, err := LoadPool(tokenDir(t, slimeYAML+blank)); err == nil || !strings.Contains(err.Error(), `token "slime_token" name_vi is required`) {
		t.Fatalf("blank token name_vi: err = %v", err)
	}
}

// TestNameVIRequired: a card or a token without name_vi does not load.
func TestNameVIRequired(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, replaceOnce(t, slimeYAML, "    name_vi: Slime\n", "")))
	wantErr(t, err, `card "slime" name_vi is required`)
	_, _, _, err = LoadPool(tokenDir(t, slimeYAML+replaceOnce(t, slimeTokenYAML, "    name_vi: Slime Con\n", "")))
	wantErr(t, err, `token "slime_token" name_vi is required`)
}

// TestShippedTextsBilingual: every effect text and every spell text of the shipped pool has an
// English twin, written in English, naming the same cards through the same placeholders.
func TestShippedTextsBilingual(t *testing.T) {
	_, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	check := func(id, what string, text LocalText) {
		if strings.TrimSpace(text.EN) == "" {
			t.Errorf("%s %s: no text_en", id, what)
			return
		}
		for _, r := range text.EN {
			if r > 0x7f && r != '−' {
				t.Errorf("%s %s: text_en %q is not English (non-ASCII %q)", id, what, text.EN, r)
				break
			}
		}
		vi, en := cardRefs(text.VI), cardRefs(text.EN)
		slices.Sort(vi)
		slices.Sort(en)
		if !slices.Equal(vi, en) {
			t.Errorf("%s %s: text names %v, text_en names %v", id, what, vi, en)
		}
	}
	for id, m := range meta {
		for i, effect := range m.Loc.Effects {
			check(id, fmt.Sprintf("effect %d", i), effect)
		}
		if m.Loc.Text != nil {
			check(id, "text", *m.Loc.Text)
		}
	}
}

// replaceOnce replaces old with new in s and fails when s has no old.
func replaceOnce(t *testing.T, s, old, replacement string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("fixture has no %q", old)
	}
	return strings.Replace(s, old, replacement, 1)
}
