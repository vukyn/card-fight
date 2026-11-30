package cards

import (
	"slices"
	"testing"
)

// Every legendary ships a fullart printing (owner request 2026-11-30).
func TestLegendaryHasFullart(t *testing.T) {
	_, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for id, m := range meta {
		if m.Rarity != "legendary" {
			continue
		}
		hasFullart := false
		for _, p := range m.Printings {
			if p.Style == "fullart" {
				hasFullart = true
			}
		}
		if !hasFullart {
			missing = append(missing, id)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Errorf("legendaries without a fullart printing: %v", missing)
	}
}
