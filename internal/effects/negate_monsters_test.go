package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-080: ctx.negate_opponent_monsters(), Lua API v63, only in on_cast; Royal Edict (MYT 100) and
// Silencing Seal (MYT 101).

func TestNegateOpponentMonstersSandbox(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.negate_opponent_monsters() end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if api.negations != 1 || l.text() != "" {
		t.Fatalf("negations %d, log %q", api.negations, l.text())
	}
	r, l = loadTriggers(t, "function on_destroyed(ctx) ctx.negate_opponent_monsters() end\n", cards.TriggerDestroyed)
	api = &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if api.negations != 0 || !strings.Contains(l.text(), "negate_opponent_monsters is only allowed in on_cast") {
		t.Fatalf("on_destroyed: negations %d, log %q", api.negations, l.text())
	}
	r, l = loadTriggers(t, "function on_cast(ctx) ctx.negate_opponent_monsters(1) end\n", cards.TriggerCast)
	api = &recAPI{}
	r.OnCast(api, 0, spellCard())
	if api.negations != 0 || !strings.Contains(l.text(), "negate_opponent_monsters()") {
		t.Fatalf("extra argument: negations %d, log %q", api.negations, l.text())
	}
}

func TestRoyalEdictAndSilencingSealData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	edict, em := pool["royal_edict"], meta["royal_edict"]
	if edict.Name != "Royal Edict" || em.NameVI != "Chiếu Chỉ" || em.Series.Code != "MYT" || em.No != 100 || em.Rarity != "epic" || edict.Faction != "" || !r.Handles("royal_edict") {
		t.Fatalf("royal edict identity %+v meta %+v", edict, em)
	}
	want := []engine.Effect{{Trigger: "cast", Text: "Until the end of the turn, negate the effects of every face-up monster on your opponent's field. Your opponent takes no battle damage this turn."}}
	if !edict.IsSpell() || edict.Spell != engine.SpellInstant || !slices.Equal(edict.Effects, want) {
		t.Fatalf("royal edict kind %q effects %+v", edict.Spell, edict.Effects)
	}
	seal, sm := pool["silencing_seal"], meta["silencing_seal"]
	if seal.Name != "Silencing Seal" || sm.NameVI != "Ấn Phong Ấn" || sm.Series.Code != "MYT" || sm.No != 101 || sm.Rarity != "epic" || seal.Faction != "" || r.Handles("silencing_seal") {
		t.Fatalf("seal identity %+v meta %+v", seal, sm)
	}
	if !seal.IsSpell() || seal.Spell != engine.SpellContinuous || len(seal.Effects) != 0 || seal.Continuous != (engine.ContinuousStats{Turns: 3, CastHP: 4, NegateMonsters: true}) {
		t.Fatalf("seal %+v", seal)
	}
	if seal.Text != "Pay 4 HP to cast. Lasts 3 turns. While this card is on the field: negate the effects of every face-up monster on both fields." ||
		sm.ViResolved.Text != "Trả 4 HP khi kích hoạt. Tồn tại 3 lượt. Khi lá này trên sân: vô hiệu hiệu ứng mọi quái mặt ngửa trên sân cả hai bên." {
		t.Fatalf("seal text %q, vi %q", seal.Text, sm.ViResolved.Text)
	}
}

// Royal Edict is cast only while the opponent has a monster; then the opponent's units are
// negated and seat 0's attack deals them no damage.
func TestRoyalEdictInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "royal_edict"), nil)
	if legalHasPrefix(g, "cast:") {
		t.Fatalf("cast listed with an empty opponent field: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "end_turn")
	if g.Current() != 0 {
		t.Fatalf("current %d, want seat 0", g.Current())
	}
	evs := playHand(t, g, 0, "royal_edict", "cast:%d")
	if !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvNegateMonsters && e.Player == 0 }) {
		t.Fatalf("events %+v, want negate_monsters by seat 0", evs)
	}
	v := g.View(0)
	if !v.Opponent.Field[0].Negated || !v.Opponent.NoBattleDamage || v.Me.NoBattleDamage {
		t.Fatalf("views: opponent %+v", v.Opponent)
	}
}

// Silencing Seal costs 4 HP to cast and negates the caster's own monsters too.
func TestSilencingSealInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "silencing_seal"), nil)
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	playHand(t, g, 0, "silencing_seal", "cast:%d")
	v := g.View(0)
	if v.Me.HP != 26 || v.Me.Spells[0] == nil || v.Me.Spells[0].Card.ID != "silencing_seal" || !v.Me.Field[0].Negated {
		t.Fatalf("hp %d, zone %+v, unit %+v", v.Me.HP, v.Me.Spells[0], v.Me.Field[0])
	}
}
