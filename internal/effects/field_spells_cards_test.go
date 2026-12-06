package effects

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

var (
	sprout  = engine.Card{ID: "sprout", Name: "Sprout", ATK: 2, DEF: 2, Faction: "forest"}
	bulwark = engine.Card{ID: "bulwark", Name: "Bulwark", ATK: 1, DEF: 3}
	pad     = engine.Card{ID: "pad", Name: "Pad", ATK: 1, DEF: 1}
)

// spellDuel builds a real engine on the shipped data, seat 0 first and in Main 1, with both
// seats holding every card of their list in the opening hand. Each deck is padded with
// vanilla cards so the turn draws never run dry.
func spellDuel(t *testing.T, d0, d1 []engine.Card) *engine.Game {
	t.Helper()
	return spellDuelDeck(t, d0, d1, 14)
}

// spellDuelDeck is spellDuel with a chosen deck size, so a test can run a deck dry.
func spellDuelDeck(t *testing.T, d0, d1 []engine.Card, deckSize int) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	padTo := func(d []engine.Card) []engine.Card {
		return append(slices.Clone(d), slices.Repeat([]engine.Card{pad}, deckSize-len(d))...)
	}
	holds := func(g *engine.Game, p engine.PlayerID, d []engine.Card) bool {
		for _, c := range d {
			if countID(g.View(p).Me.Hand, c.ID) < countID(d, c.ID) {
				return false
			}
		}
		return true
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{padTo(d0), padTo(d1)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && holds(g, 0, d0) && holds(g, 1, d1) {
			return g
		}
	}
	t.Fatal("no seed deals both hands")
	return nil
}

func handOf(g *engine.Game, p engine.PlayerID, id string) int {
	return slices.IndexFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

// play applies the action built from format, with each %H{id} replaced by that card's hand index.
func playHand(t *testing.T, g *engine.Game, p engine.PlayerID, id string, format string) []engine.Event {
	t.Helper()
	i := handOf(g, p, id)
	if i < 0 {
		t.Fatalf("%s is not in seat %d's hand", id, p)
	}
	return mustApply(t, g, p, fmt.Sprintf(format, i))
}

func shipped(t *testing.T, ids ...string) []engine.Card {
	t.Helper()
	pool, _ := loadReal(t)
	out := make([]engine.Card, len(ids))
	for i, id := range ids {
		c, ok := pool[id]
		if !ok {
			c = map[string]engine.Card{"sprout": sprout, "bulwark": bulwark}[id]
		}
		if c.ID == "" {
			t.Fatalf("unknown card %s", id)
		}
		out[i] = c
	}
	return out
}

func unitATK(u *engine.Unit) int { return u.Card.ATK + u.ATKBonus + u.ATKAura }

func TestFieldSpellCardsTextMatchesData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	type want struct {
		name, rarity, text, kind string
		no                       int
	}
	table := map[string]want{
		"iron_sword":     {"Iron Sword", "common", "The equipped monster gets +2 ATK.", engine.SpellEquip, 54},
		"ancient_forest": {"Ancient Forest", "rare", "Your Forest monsters get +1 ATK / +2 DEF. Whenever you heal HP, heal 1 more.", engine.SpellEnvironment, 29},
		"gust":           {"Gust", "rare", "Destroy 1 Spell/Trap on the field.", engine.SpellInstant, 55},
	}
	for id, w := range table {
		c, ok := pool[id]
		if !ok {
			t.Fatalf("%s is not in the pool", id)
		}
		if c.Name != w.name || !c.IsSpell() || c.Spell != w.kind || meta[id].No != w.no || meta[id].Rarity != w.rarity {
			t.Fatalf("%s: %+v meta %+v", id, c, meta[id])
		}
		if id == "gust" {
			if !slices.Equal(c.Effects, []engine.Effect{{Trigger: "cast", Text: w.text}}) || !r.Handles(id) {
				t.Fatalf("gust effects %+v handled %v", c.Effects, r.Handles(id))
			}
			continue
		}
		if c.Text != w.text || len(c.Effects) != 0 || r.Handles(id) {
			t.Fatalf("%s: text %q effects %+v", id, c.Text, c.Effects)
		}
	}
	if pool["iron_sword"].Equip.ATK != 2 {
		t.Fatalf("iron_sword equip %+v", pool["iron_sword"].Equip)
	}
	if e := pool["ancient_forest"].Environment; e.ATK != 1 || e.Faction != "forest" || pool["ancient_forest"].Faction != "forest" {
		t.Fatalf("ancient_forest %+v", pool["ancient_forest"])
	}
}

func TestIronSwordEquips(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "sprout", "iron_sword", "ancient_forest", "gust", "gust"),
		shipped(t, "bulwark", "sprout", "ancient_forest", "gust", "gust"))
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	playHand(t, g, 0, "iron_sword", "cast:%d:0")
	v := g.View(0)
	if v.Me.Spells[0] == nil || v.Me.Spells[0].Card.ID != "iron_sword" || v.Me.Spells[0].EquipTo != 0 {
		t.Fatalf("spells %+v", v.Me.Spells)
	}
	if got := unitATK(v.Me.Field[0]); got != 4 {
		t.Fatalf("view ATK %d, want 4", got)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "bulwark", "summon:%d:0:defense")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	if g.View(0).Opponent.Field[0] != nil {
		t.Fatal("sprout at 2+2 ATK must break a DEF 3 wall")
	}
}

// TestAncientForestOwnSideOnly: since CRD-033 the aura reaches only its owner's Forest monsters.
func TestAncientForestOwnSideOnly(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "sprout", "bulwark", "ancient_forest", "gust", "gust"),
		shipped(t, "sprout", "bulwark", "ancient_forest", "gust", "gust"))
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	playHand(t, g, 0, "ancient_forest", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "sprout", "summon:%d:0:attack")
	if got := unitATK(g.View(0).Opponent.Field[0]); got != 2 {
		t.Fatalf("seat 0's environment reached seat 1's sprout: ATK %d, want 2", got)
	}
	playHand(t, g, 1, "ancient_forest", "cast:%d")
	v := g.View(0)
	if unitATK(v.Me.Field[0]) != 3 || unitATK(v.Opponent.Field[0]) != 3 {
		t.Fatalf("each environment must reach only its own sprout: %d / %d", unitATK(v.Me.Field[0]), unitATK(v.Opponent.Field[0]))
	}
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "bulwark", "summon:%d:1:attack")
	if got := unitATK(g.View(0).Me.Field[1]); got != 1 {
		t.Fatalf("a non-Rừng monster gets no bonus, got %d", got)
	}
}

func TestGustNeedsATarget(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "sprout", "iron_sword", "gust", "bulwark", "bulwark"),
		shipped(t, "bulwark", "bulwark", "bulwark", "bulwark", "bulwark"))
	if legalHasPrefix(g, "cast:") && slices.ContainsFunc(actionIDs(g.LegalActions(0)), func(id string) bool {
		return id == fmt.Sprintf("cast:%d", handOf(g, 0, "gust"))
	}) {
		t.Fatalf("gust listed with no spell on the field: %v", actionIDs(g.LegalActions(0)))
	}
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	playHand(t, g, 0, "iron_sword", "cast:%d:0")
	if !legalHas(g, fmt.Sprintf("cast:%d", handOf(g, 0, "gust"))) {
		t.Fatalf("gust missing with a spell on the field: %v", actionIDs(g.LegalActions(0)))
	}
}

func TestGustDestroysEquipAndEnv(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "sprout", "iron_sword", "ancient_forest", "gust", "gust"),
		shipped(t, "bulwark", "ancient_forest", "bulwark", "bulwark", "bulwark"))
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	playHand(t, g, 0, "iron_sword", "cast:%d:0")
	playHand(t, g, 0, "ancient_forest", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ancient_forest", "cast:%d")
	mustApply(t, g, 1, "end_turn")
	if got := unitATK(g.View(0).Me.Field[0]); got != 5 {
		t.Fatalf("sword 2 + own environment 1 + base 2 = 5 (the opponent's reaches only its side, CRD-033), got %d", got)
	}

	playHand(t, g, 0, "gust", "cast:%d")
	d := g.View(0).Decision
	if d == nil || d.Private || d.Decider != 0 {
		t.Fatalf("decision %+v, want a public decision for the caster", d)
	}
	got := map[string]string{}
	for _, o := range d.Options {
		got[o.ID] = o.Label
	}
	want := map[string]string{
		"p0:0":   "Iron Sword (của bạn)",
		"p0:env": "Ancient Forest (của bạn)",
		"p1:env": "Ancient Forest (đối thủ)",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || len(d.Options) != 3 {
		t.Fatalf("options %+v, want %v with no skip", d.Options, want)
	}
	if d.Options[0].ID != "p0:0" || d.Options[1].ID != "p0:env" || d.Options[2].ID != "p1:env" {
		t.Fatalf("option order %+v", d.Options)
	}
	// The opponent's own view labels the same entries from the caster's side (the decision is public).
	if o := g.View(1).Decision; o == nil || len(o.Options) != 3 {
		t.Fatalf("opponent decision %+v", o)
	}

	evs := mustApply(t, g, 0, "choose:p0:0")
	if !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == "destroy" && e.Zone == "0" }) {
		t.Fatalf("no destroy event with zone 0: %+v", evs)
	}
	v := g.View(0)
	if v.Me.Spells[0] != nil || unitATK(v.Me.Field[0]) != 3 {
		t.Fatalf("equip must be gone at once: spells %+v ATK %d", v.Me.Spells, unitATK(v.Me.Field[0]))
	}
	if n := countID(v.Me.Discard, "iron_sword"); n != 1 {
		t.Fatalf("sword not in the graveyard: %+v", v.Me.Discard)
	}

	playHand(t, g, 0, "gust", "cast:%d")
	d = g.View(0).Decision
	if d == nil || len(d.Options) != 2 || d.Options[0].ID != "p0:env" || d.Options[1].ID != "p1:env" {
		t.Fatalf("second decision %+v", d)
	}
	mustApply(t, g, 0, "choose:p1:env")
	v = g.View(0)
	// The opponent's Ancient Forest never reached seat 0's sprout (CRD-033): its ATK stays 3.
	if v.Opponent.Env != nil || v.Me.Env == nil || unitATK(v.Me.Field[0]) != 3 {
		t.Fatalf("opponent environment must drop, mine stay: opp %+v me %+v ATK %d", v.Opponent.Env, v.Me.Env, unitATK(v.Me.Field[0]))
	}
	if countID(v.Opponent.Discard, "ancient_forest") != 1 {
		t.Fatalf("opponent graveyard %+v", v.Opponent.Discard)
	}

	// Own environment too: its aura goes at once.
	g2 := spellDuel(t,
		shipped(t, "sprout", "ancient_forest", "gust", "bulwark", "bulwark"),
		shipped(t, "bulwark", "bulwark", "bulwark", "bulwark", "bulwark"))
	playHand(t, g2, 0, "sprout", "summon:%d:0:attack")
	playHand(t, g2, 0, "ancient_forest", "cast:%d")
	playHand(t, g2, 0, "gust", "cast:%d")
	mustApply(t, g2, 0, "choose:p0:env")
	if v := g2.View(0); v.Me.Env != nil || unitATK(v.Me.Field[0]) != 2 {
		t.Fatalf("own environment must drop: %+v ATK %d", v.Me.Env, unitATK(v.Me.Field[0]))
	}
}

// TestKnightsShieldShipped pins the card (EFX-047) and the rule it rides on: castable only on
// an own Hiệp sĩ, and the wearer becomes the opponent's only attack target.
func TestKnightsShieldShipped(t *testing.T) {
	pool, r := loadReal(t)
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, ok := pool["knights_shield"]
	if !ok {
		t.Fatal("knights_shield is not in the pool")
	}
	const text = "Equip only to a Knight monster. The equipped monster has Taunt."
	m := meta["knights_shield"]
	if c.Name != "Knight's Shield" || m.NameVI != "Khiên Hiệp Sĩ" || m.No != 43 || m.Rarity != "rare" || c.Faction != "knight" {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellEquip || c.Equip != (engine.EquipStats{Taunt: true, Faction: "knight"}) || c.Text != text {
		t.Fatalf("spell %q equip %+v text %q", c.Spell, c.Equip, c.Text)
	}
	if len(c.Effects) != 0 || r.Handles("knights_shield") {
		t.Fatalf("effects %+v handled %v", c.Effects, r.Handles("knights_shield"))
	}
	if len(m.Printings) != 3 || m.Printings[0] != (cards.Printing{Style: "normal", Image: "knights_shield.webp"}) || m.Printings[1] != (cards.Printing{Style: "foil", Image: "knights_shield.webp"}) || m.Printings[2] != (cards.Printing{Style: "fullart", Image: "knights_shield.webp"}) {
		t.Fatalf("printings %+v", m.Printings)
	}

	g := spellDuel(t,
		shipped(t, "sprout", "squire", "knights_shield", "gust", "gust"),
		shipped(t, "bulwark", "bulwark", "bulwark", "bulwark", "bulwark"))
	shield := fmt.Sprintf("cast:%d:", handOf(g, 0, "knights_shield"))
	if legalHasPrefix(g, shield) {
		t.Fatalf("shield listed with no unit: %v", actionIDs(g.LegalActions(0)))
	}
	playHand(t, g, 0, "sprout", "summon:%d:0:attack")
	if legalHasPrefix(g, shield) {
		t.Fatalf("shield listed for a non-knight: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "bulwark", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "squire", "summon:%d:1:attack")
	acts := actionIDs(g.LegalActions(0))
	if !slices.Contains(acts, shield+"1") || slices.Contains(acts, shield+"0") {
		t.Fatalf("shield targets %v, want only slot 1", acts)
	}
	mustApply(t, g, 0, shield+"1")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "bulwark", "summon:%d:1:attack")
	mustApply(t, g, 1, "to_battle")
	var attacks []string
	for _, id := range actionIDs(g.LegalActions(1)) {
		if strings.HasPrefix(id, "attack:") {
			attacks = append(attacks, id)
		}
	}
	if !slices.Equal(attacks, []string{"attack:0:1", "attack:1:1"}) {
		t.Fatalf("opponent attacks %v, want each attacker on slot 1 only", attacks)
	}
}

func TestGustLabelsFaceDown(t *testing.T) {
	_, r := loadReal(t)
	gust := engine.Card{ID: "gust", Name: "Gust"}
	api := &recAPI{spellCards: []engine.SpellRef{
		{Player: 1, Zone: "2", FaceDown: true},
		{Player: 0, Zone: "0", FaceDown: true},
		{Player: 0, Zone: "1", ID: "iron_sword", Name: "Iron Sword"},
	}}
	got := map[string]string{}
	for _, o := range r.ChoiceOptions(api, 0, gust, "cast") {
		got[o.ID] = o.Label
	}
	want := map[string]string{
		"p1:2": "Lá úp (ô 3) (đối thủ)",
		"p0:0": "Lá úp (ô 1) (của bạn)",
		"p0:1": "Iron Sword (của bạn)",
	}
	if !maps.Equal(got, want) {
		t.Fatalf("labels %v, want %v", got, want)
	}
}
