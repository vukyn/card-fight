package cards

import "testing"

// recyclingCards are the ways back from the graveyard a shipped deck may count (CRD-034, CRD-035):
// the ten recycling cards, plus Đền Hùng (water, growth) and Prince Charming (palace), which
// already did the job before CRD-034.
var recyclingCards = map[string]bool{
	"hatchery_keeper": true, "acorn_keeper": true, "goblin_shaman": true, "scavenge": true,
	"knight_chaplain": true, "oath_of_two_blades": true, "gleaning": true, "turtle_claw": true,
	"out_of_the_wolfs_belly": true, "book_of_life_and_death": true, "den_hung": true, "prince_charming": true,
}

// TestShippedDeckShape pins CRD-035 (owner, 2026-12-09): every shipped deck is about 24 cards
// (22-26), runs at most 3 faction-less (mercenary) cards and at least one recycling card.
func TestShippedDeckShape(t *testing.T) {
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	decks, err := LoadDecks("../../data/decks", pool, meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{
		"dragon": 24, "forest": 25, "goblin": 25, "knight": 24,
		"fairy_tale_forest": 25, "fairy_tale_palace": 24,
		"lac_hong_crossbow": 25, "lac_hong_growth": 24, "lac_hong_swarm": 24, "lac_hong_water": 25,
		"tay_du_demons": 24, "tay_du_heaven": 24, "tay_du_pilgrims": 24,
	}
	if len(decks) != len(want) {
		t.Fatalf("%d shipped decks, want %d", len(decks), len(want))
	}
	for key, size := range want {
		d, ok := decks[key]
		if !ok {
			t.Errorf("deck %s missing", key)
			continue
		}
		if len(d.Cards) != size || size < 22 || size > 26 {
			t.Errorf("deck %s: %d cards, want %d (22-26)", key, len(d.Cards), size)
		}
		mercs, recycling := 0, 0
		for _, c := range d.Cards {
			if c.Faction == "" {
				mercs++
			}
			if recyclingCards[c.ID] {
				recycling++
			}
		}
		if mercs > 3 {
			t.Errorf("deck %s: %d faction-less cards, want at most 3", key, mercs)
		}
		if recycling == 0 {
			t.Errorf("deck %s: no recycling card", key)
		}
	}
}
