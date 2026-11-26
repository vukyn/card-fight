package cards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// TestShippedNamesEnglishWithVietnamese: every shipped card and token is named in English (ASCII
// only) and declares its Vietnamese name in name_vi, every word capitalised ("Hiệp Sĩ Bóng Tối",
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
			if first, _ := utf8.DecodeRuneInString(word); !unicode.IsUpper(first) {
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

// TestNameVIValidated: name_vi is optional, 1-30 characters when present, trimmed into CardMeta /
// Token (the catalog's only source), while the engine card keeps the English name.
func TestNameVIValidated(t *testing.T) {
	ok := strings.Replace(slimeYAML, "name: Slime\n", "name: Slime\n    name_vi: \" Quái nhầy \"\n", 1)
	if ok == slimeYAML {
		t.Fatal("fixture has no `name: Slime` line")
	}
	pool, meta, tokens, err := LoadPool(tokenDir(t, ok+strings.Replace(slimeTokenYAML, "name: Baby Slime\n", "name: Baby Slime\n    name_vi: Slime con\n", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if pool["slime"].Name != "Slime" || meta["slime"].NameVI != "Quái nhầy" || tokens["slime_token"].NameVI != "Slime con" {
		t.Fatalf("name %q, meta name_vi %q, token name_vi %q", pool["slime"].Name, meta["slime"].NameVI, tokens["slime_token"].NameVI)
	}
	long := strings.Replace(slimeYAML, "name: Slime\n", "name: Slime\n    name_vi: "+strings.Repeat("a", 31)+"\n", 1)
	if _, _, _, err := LoadPool(tokenDir(t, long)); err == nil || !strings.Contains(err.Error(), "name_vi must be 1-30 characters") {
		t.Fatalf("31-char name_vi: err = %v", err)
	}
	blank := strings.Replace(slimeTokenYAML, "name: Baby Slime\n", "name: Baby Slime\n    name_vi: \"   \"\n", 1)
	if _, _, _, err := LoadPool(tokenDir(t, slimeYAML+blank)); err == nil || !strings.Contains(err.Error(), `token "slime_token" name_vi`) {
		t.Fatalf("blank token name_vi: err = %v", err)
	}
}
