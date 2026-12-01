package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-057: Âu Cơ places the hatching egg sac and, from the graveyard, searches a Lạc Hồng spell or trap.

func TestAuCoPlacesHatchingEggSac(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnSummoned(api, 0, pool["au_co"])
	if !slices.Contains(api.placed, "token:egg_sac_token:") {
		t.Fatalf("placed %v", api.placed)
	}
	_, _, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	h := tokens["egg_sac_token"].Hatch
	if h == nil || h.At != 2 || h.Count != 2 || h.Into.ID != "lac_viet_child_token" {
		t.Fatalf("egg sac hatch %+v", h)
	}
}

func TestAuCoGraveyardSearchesLacHongSpellOrTrap(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{private: true, deck: []engine.Card{pool["promise"]}}
	r.OnGraveyard(api, 0, pool["au_co"])
	if api.offers != 1 {
		t.Fatalf("offers %d", api.offers)
	}
	opts := r.ChoiceOptions(api, 0, pool["au_co"], cards.TriggerGraveyard)
	ids := make([]string, 0, len(opts))
	for _, o := range opts {
		ids = append(ids, o.ID)
	}
	if !slices.Contains(ids, "card:promise") || ids[len(ids)-1] != "skip" {
		t.Fatalf("options %v", ids)
	}
	r.OnChoice(api, 0, pool["au_co"], cards.TriggerGraveyard, "card:promise")
	if !slices.Equal(api.searched, []string{"promise"}) {
		t.Fatalf("searched %v", api.searched)
	}
}

// EFX-067: Chú Cuội's shipped data deflects and recalls.
func TestCuoiData(t *testing.T) {
	pool, _ := loadReal(t)
	c := pool["cuoi"]
	if !c.Deflect || !c.Recall || c.ATK != 4 || c.DEF != 2 || c.Faction != "lac_hong" {
		t.Fatalf("cuoi %+v", c)
	}
}
