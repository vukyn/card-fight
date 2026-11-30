package cards

import "testing"

// TestEngineCopyIsEnglish pins AGT-016: the engine copy of a card (what the agent reads) is the
// English twin with {card:<id>} placeholders resolved to English names; loc keeps both languages.
func TestEngineCopyIsEnglish(t *testing.T) {
	pool, meta, tokens, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for id, card := range pool {
		names[id] = card.Name
	}
	for id, token := range tokens {
		names[id] = token.Name
	}
	checked := 0
	for id, card := range pool {
		loc := meta[id].Loc
		if len(loc.Effects) != len(card.Effects) {
			t.Fatalf("%s: loc has %d effects, card %d", id, len(loc.Effects), len(card.Effects))
		}
		for i, effect := range card.Effects {
			if want := resolveCardRefs(loc.Effects[i].EN, names); effect.Text != want {
				t.Errorf("%s effect %d text = %q, want %q", id, i, effect.Text, want)
			}
			checked++
		}
		if loc.Text != nil {
			if want := resolveCardRefs(loc.Text.EN, names); card.Text != want {
				t.Errorf("%s text = %q, want %q", id, card.Text, want)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("nothing checked")
	}
}
