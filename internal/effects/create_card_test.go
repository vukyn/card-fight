package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-065: ctx.create_card(id) hands the engine the pool card with that id; where draw is allowed only.

func (a *recAPI) CreateInHand(c engine.Card) (int, error) {
	a.created = append(a.created, c.ID)
	return 0, nil
}

func TestCreateCardHandsPoolCard(t *testing.T) {
	r, l := loadTriggers(t, `function on_summoned(ctx) ctx.create_card("cake") end`+"\n", cards.TriggerSummoned)
	r.SetCards(map[string]engine.Card{"cake": {ID: "cake", Name: "Cake", Type: engine.CardTypeSpell}})
	api := &recAPI{}
	r.OnSummoned(api, 0, probeAs(cards.TriggerSummoned))
	if len(api.created) != 1 || api.created[0] != "cake" || l.text() != "" {
		t.Fatalf("created %v log %q", api.created, l.text())
	}
}

func TestCreateCardRefused(t *testing.T) {
	run := func(hook, trigger, body string) string {
		r, l := loadTriggers(t, "function "+hook+"(ctx) "+body+" end\n", trigger)
		r.SetCards(map[string]engine.Card{"cake": {ID: "cake", Name: "Cake", Type: engine.CardTypeSpell}})
		api := &recAPI{}
		switch hook {
		case "on_summoned":
			r.OnSummoned(api, 0, probeAs(trigger))
		case "on_field":
			r.OnField(api, 0, probeAs(trigger))
		}
		if len(api.created) != 0 {
			t.Errorf("%s: created %v", body, api.created)
		}
		return l.text()
	}
	for name, body := range map[string]string{
		"unknown id": `ctx.create_card("nope")`,
		"no arg":     `ctx.create_card()`,
		"number":     `ctx.create_card(3)`,
		"two args":   `ctx.create_card("cake", 1)`,
	} {
		if run("on_summoned", cards.TriggerSummoned, body) == "" {
			t.Errorf("%s did not raise", name)
		}
	}
	if run("on_field", cards.TriggerOnField, `ctx.create_card("cake") return 0`) == "" {
		t.Error("create_card in on_field did not raise")
	}
}
