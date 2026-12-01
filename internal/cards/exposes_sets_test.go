package cards

import "testing"

// EFX-063: exposes_sets is monster card data.
func TestExposesSetsParsed(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, spellHeader+monsterBody+"    exposes_sets: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !pool["x"].ExposesSets {
		t.Fatalf("card %+v", pool["x"])
	}
	for name, yml := range map[string]string{
		"spell": spellCard("    exposes_sets: true\n"),
		"trap":  trapCard("    exposes_sets: true\n"),
	} {
		if _, _, _, err := LoadPool(tokenDir(t, yml)); err == nil {
			t.Errorf("%s: exposes_sets loaded", name)
		}
	}
}
