package cards

import (
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestCatalogNumbering pins the CRD-032 order after the EFX-092, EFX-093 and CRD-037 insertions: each series is numbered
// 1..N in file order, faction by faction (engine.Factions order, faction-less last), so a new card
// joins the end of its faction's block and every later card moves up.
func TestCatalogNumbering(t *testing.T) {
	_, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pins := map[string]struct {
		series string
		no     int
	}{
		"hatchery_keeper":        {"BAS", 12},
		"scavenge":               {"BAS", 24},
		"acorn_keeper":           {"BAS", 41},
		"gleaning":               {"BAS", 77},
		"knight_commander":       {"BAS", 49},
		"oath_of_two_blades":     {"BAS", 52},
		"single_banner":          {"BAS", 76},
		"turtle_claw":            {"MYT", 37},
		"book_of_life_and_death": {"MYT", 70},
		"sun_wukong":             {"MYT", 38},
		"bottomless_well":        {"MYT", 117},
		"barren_waste":           {"MYT", 118},
		"goblin_shaman":          {"BAS", 25},
		"knight_chaplain":        {"BAS", 53},
		"out_of_the_wolfs_belly": {"MYT", 92},
	}
	for id, w := range pins {
		if m, ok := meta[id]; !ok || m.Series.Code != w.series || m.No != w.no {
			t.Errorf("%s: %s %d, want %s %d", id, m.Series.Code, m.No, w.series, w.no)
		}
	}
	rank := func(faction string) int {
		if i := slices.IndexFunc(engine.Factions, func(f engine.Faction) bool { return f.ID == faction }); i >= 0 {
			return i
		}
		return len(engine.Factions) // faction-less last
	}
	for _, file := range []string{"basic.yaml", "myt.yaml"} {
		raw, err := os.ReadFile("../../data/cards/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var f cardFileYAML
		if err := yaml.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		prev := -1
		for i, c := range f.Cards {
			if c.No != i+1 {
				t.Errorf("%s card %d (%s): no %d, want %d", file, i, c.ID, c.No, i+1)
			}
			if r := rank(c.Faction); r < prev {
				t.Errorf("%s: %s (%q) after a later faction", file, c.ID, c.Faction)
			} else {
				prev = r
			}
		}
	}
}
