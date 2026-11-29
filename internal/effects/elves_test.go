package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const (
	archerAttackText = "quái bị tấn công −3 DEF trong trận này."
	darkElfGraveText = "trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ."
)

// elfGame searches seeds for a game, seat 0 first with startHP life points, whose moves all
// apply and where ok then holds. Seat 0 holds d0, seat 1 holds d1.
func elfGame(t *testing.T, r *Runner, d0, d1 []engine.Card, startHP int, moves func(p *play), ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand = 5
	rules.StartHP = startHP
	rules.DeckSize = len(d0)
	rules.MaxHand = 10
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, d1}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		moves(p)
		if p.err == nil && ok(g) {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

// elfDies: seat 0 summons a Dark Elf in slot 0 (turn 1); seat 1 summons a Brute and kills it
// (turn 2, 7 HP of damage to seat 0); the game stops in seat 0's turn 3, Main 1.
func elfDies(p *play) {
	p.summon(0, "dark_elf", 0)
	p.do(0, "end_turn")
	p.summon(1, "brute", 0)
	p.do(1, "to_battle")
	p.do(1, "attack:0:0")
	p.do(1, "end_turn")
}

func elfInGrave(g *engine.Game) bool { return legalHas(g, "activate:grave:0") }

func elfDeck(pool map[string]engine.Card, extra ...engine.Card) []engine.Card {
	d := append([]engine.Card{pool["dark_elf"]}, extra...)
	for len(d) < 10 {
		d = append(d, ogre)
	}
	return d
}

func summonEvent(evts []engine.Event) (engine.Event, bool) {
	i := slices.IndexFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvSummon })
	if i < 0 {
		return engine.Event{}, false
	}
	return evts[i], true
}

func TestElfArcherTextMatchesData(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["elf_archer"]
	want := []engine.Effect{{Trigger: "attack", Text: archerAttackText}}
	if !slices.Equal(c.Effects, want) || !r.Handles("elf_archer") {
		t.Fatalf("elf_archer effects %+v handled %v", c.Effects, r.Handles("elf_archer"))
	}
	d := pool["dark_elf"]
	want = []engine.Effect{{Trigger: "from_graveyard", Text: darkElfGraveText}}
	if !slices.Equal(d.Effects, want) || !r.Handles("dark_elf") {
		t.Fatalf("dark_elf effects %+v handled %v", d.Effects, r.Handles("dark_elf"))
	}
}

// archerGame: seat 0 summons the Archer in slot 0 (turn 1), seat 1 summons a Dark Elf in
// slot 0 in stance (turn 2); the game stops in seat 0's Main 1 of turn 3.
func archerGame(t *testing.T, r *Runner, pool map[string]engine.Card, stance string) *engine.Game {
	t.Helper()
	d0 := cardsOf(pool["elf_archer"], 10)
	d1 := cardsOf(pool["dark_elf"], 10)
	return elfGame(t, r, d0, d1, 30, func(p *play) {
		p.summon(0, "elf_archer", 0)
		p.do(0, "end_turn")
		p.do(1, "summon:0:0:"+stance)
		p.do(1, "end_turn")
	}, always)
}

func TestElfArcherBreaksDefenseWall(t *testing.T) {
	pool, r := loadReal(t)
	g := archerGame(t, r, pool, "defense")
	hp0, hp1 := g.View(0).Me.HP, g.View(0).Opponent.HP
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	var mod string
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == engine.TriggerAttack { // RUL-018 OC4: the mod rides on effect(attack)
			mod = e.Mod
		}
	}
	v := g.View(0)
	if mod != "0/-3" || v.Opponent.Field[0] != nil || v.Me.Field[0] == nil {
		t.Fatalf("mod %q, dark elf left %v, archer left %v", mod, v.Opponent.Field[0] != nil, v.Me.Field[0] != nil)
	}
	// 3 ATK against 5-3 = 2 DEF: the engine deals the 1 point of difference to the defender's
	// owner (a win over defense pierces); without the effect the Archer would have lost and
	// taken 2 itself.
	if v.Me.HP != hp0 || v.Opponent.HP != hp1-1 {
		t.Fatalf("hp %d/%d -> %d/%d, want only the defender's owner to lose 1", hp0, hp1, v.Me.HP, v.Opponent.HP)
	}
}

func TestElfArcherNoEffectOnAttackStance(t *testing.T) {
	pool, r := loadReal(t)
	g := archerGame(t, r, pool, "attack")
	hp1 := g.View(0).Opponent.HP
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	v := g.View(0)
	// Only ATK counts against an attack stance: 3 vs 2, one point of damage, as without the effect.
	if v.Opponent.Field[0] != nil || v.Opponent.HP != hp1-1 {
		t.Fatalf("dark elf left %v, hp %d -> %d, want destroyed and -1", v.Opponent.Field[0] != nil, hp1, v.Opponent.HP)
	}
}

func TestDarkElfRevivesOneSlotDirect(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := elfGame(t, r, elfDeck(pool), cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "ogre", 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "end_turn")
		p.summon(0, "dark_elf", 1)
		p.do(0, "end_turn")
		p.do(1, "to_battle")
		p.do(1, "attack:0:1")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 2)
	}, elfInGrave)
	hp := g.View(0).Me.HP
	evs := mustApply(t, g, 0, "activate:grave:0")
	v := g.View(0)
	u := v.Me.Field[1]
	if u == nil || u.Card.ID != "dark_elf" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 1 = %+v, want a Dark Elf in defense", u)
	}
	if v.Me.HP != hp-3 || v.Decision != nil || len(v.Me.Discard) != 0 {
		t.Fatalf("hp %d -> %d, decision %+v, grave %d", hp, v.Me.HP, v.Decision, len(v.Me.Discard))
	}
	if e, ok := summonEvent(evs); !ok || e.From != "grave" {
		t.Fatalf("events %+v, want a summon from grave", evs)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestDarkElfRevivesChoosesSlot(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := elfGame(t, r, elfDeck(pool), cardsOf(brute, 10), 30, elfDies, elfInGrave)
	hp := g.View(0).Me.HP
	mustApply(t, g, 0, "activate:grave:0")
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1"}, {ID: "slot:1", Label: "Ô 2"}, {ID: "slot:2", Label: "Ô 3"}}
	d := g.View(0).Decision
	if d == nil || d.Private || d.Decider != 0 || d.Card.ID != "dark_elf" || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	if d1 := g.View(1).Decision; d1 == nil || !reflect.DeepEqual(d1.Options, want) {
		t.Fatalf("opponent sees %+v, want the same public options", d1)
	}
	evs := mustApply(t, g, 0, "choose:slot:1")
	v := g.View(0)
	u := v.Me.Field[1]
	if u == nil || u.Card.ID != "dark_elf" || u.Stance != engine.StanceDefense || v.Me.HP != hp-3 || v.Decision != nil {
		t.Fatalf("slot 1 = %+v, hp %d -> %d, decision %+v", u, hp, v.Me.HP, v.Decision)
	}
	if e, ok := summonEvent(evs); !ok || e.From != "grave" {
		t.Fatalf("events %+v, want a summon from grave", evs)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestDarkElfNoSlotNoPay(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{hp: 20}
	r.OnActivate(api, 0, pool["dark_elf"], "from_graveyard")
	if len(api.paid) != 0 || len(api.selfSummons) != 0 || api.offers != 0 || l.text() != "" {
		t.Fatalf("paid %v, summons %v, offers %d, log %q with a full field", api.paid, api.selfSummons, api.offers, l.text())
	}
	// One slot: pays and summons at once; several: pays and offers.
	api = &recAPI{hp: 20, free: []int{2}}
	r.OnActivate(api, 0, pool["dark_elf"], "from_graveyard")
	if !reflect.DeepEqual(api.paid, []int{3}) || !reflect.DeepEqual(api.selfSummons, []string{"2:defense"}) || api.offers != 0 {
		t.Fatalf("one slot: paid %v, summons %v, offers %d", api.paid, api.selfSummons, api.offers)
	}
	// choice_options drops the offer when the field filled meanwhile, and has no skip.
	api = &recAPI{free: []int{0, 2}}
	opts := r.ChoiceOptions(api, 0, pool["dark_elf"], "from_graveyard")
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1"}, {ID: "slot:2", Label: "Ô 3"}}
	if !reflect.DeepEqual(opts, want) {
		t.Fatalf("options %+v, want %+v", opts, want)
	}
	if opts := r.ChoiceOptions(&recAPI{}, 0, pool["dark_elf"], "from_graveyard"); len(opts) != 0 {
		t.Fatalf("options %+v with no free slot", opts)
	}
}

func TestDarkElfHP3Refused(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	// 10 HP minus the Brute's 7 damage is 3: pay_hp would refuse, so the script pays nothing.
	g := elfGame(t, r, elfDeck(pool), cardsOf(brute, 10), 10, elfDies, elfInGrave)
	if hp := g.View(0).Me.HP; hp != 3 {
		t.Fatalf("hp %d, want 3", hp)
	}
	mustApply(t, g, 0, "activate:grave:0")
	v := g.View(0)
	if v.Me.HP != 3 || v.Decision != nil || len(v.Me.Discard) != 1 || v.Me.Field[0] != nil {
		t.Fatalf("hp %d, decision %+v, grave %d, slot 0 %+v", v.Me.HP, v.Decision, len(v.Me.Discard), v.Me.Field[0])
	}
	if legalHas(g, "activate:grave:0") {
		t.Fatalf("legal %v: the refused activation must still spend the once-per-turn mark", actionIDs(g.LegalActions(0)))
	}
	if l.text() != "" {
		t.Fatalf("log %q: refusing must not be a script error", l.text())
	}
}

func TestDarkElfTwoCopiesEachOnce(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	elf := pool["dark_elf"]
	d0 := append([]engine.Card{elf, elf}, cardsOf(ogre, 8)...)
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		elfDies(p)
		p.do(0, "summon:"+itoa(slices.IndexFunc(p.g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "dark_elf" }))+":0:attack")
		p.do(0, "end_turn")
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
		p.do(1, "end_turn")
	}, func(g *engine.Game) bool { return len(g.View(0).Me.Discard) == 2 && legalHas(g, "activate:grave:1") })
	hp := g.View(0).Me.HP
	// The later copy (index 1) first: it moves, the earlier one stays in place and still activates.
	mustApply(t, g, 0, "activate:grave:1")
	mustApply(t, g, 0, "choose:slot:0")
	v := g.View(0)
	if len(v.Me.Discard) != 1 || v.Me.Field[0] == nil || v.Me.HP != hp-3 {
		t.Fatalf("after the first: grave %d, slot 0 %+v, hp %d -> %d", len(v.Me.Discard), v.Me.Field[0], hp, v.Me.HP)
	}
	if !legalHas(g, "activate:grave:0") || legalHas(g, "activate:grave:1") {
		t.Fatalf("legal %v: the remaining copy must be index 0 and activatable", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "activate:grave:0")
	mustApply(t, g, 0, "choose:slot:1")
	v = g.View(0)
	if len(v.Me.Discard) != 0 || v.Me.HP != hp-6 {
		t.Fatalf("after the second: grave %d, hp %d -> %d", len(v.Me.Discard), hp, v.Me.HP)
	}
	for slot := range 2 {
		if u := v.Me.Field[slot]; u == nil || u.Card.ID != "dark_elf" || u.Stance != engine.StanceDefense {
			t.Fatalf("slot %d = %+v, want a Dark Elf in defense", slot, u)
		}
	}
	if legalHas(g, "activate:grave:0") || l.text() != "" {
		t.Fatalf("log %q, legal %v", l.text(), actionIDs(g.LegalActions(0)))
	}
}

// TestDarkElfSacrificeLoop is Review Focus 3: a revived Dark Elf sacrificed back into the
// graveyard lands at a new index and can be revived again the same turn.
func TestDarkElfSacrificeLoop(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	knightIdx := func(g *engine.Game) int {
		return slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "dark_knight" })
	}
	g := elfGame(t, r, elfDeck(pool, pool["dark_knight"]), cardsOf(brute, 10), 30, elfDies,
		func(g *engine.Game) bool { return elfInGrave(g) && knightIdx(g) >= 0 })
	hp := g.View(0).Me.HP
	// Main 1: revive into slot 0, then Hiến tế it for a Dark Knight.
	mustApply(t, g, 0, "activate:grave:0")
	mustApply(t, g, 0, "choose:slot:0")
	if u := g.View(0).Me.Field[0]; u == nil || u.Card.ID != "dark_elf" {
		t.Fatalf("slot 0 = %+v", u)
	}
	mustApply(t, g, 0, "summon:"+itoa(knightIdx(g))+":0:attack:0")
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "dark_knight" || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "dark_elf" {
		t.Fatalf("slot 0 = %+v, grave %+v", u, v.Me.Discard)
	}
	// Main 2: the sacrificed copy, back in the graveyard, activates again.
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	if !legalHas(g, "activate:grave:0") {
		t.Fatalf("legal %v: the sacrificed Dark Elf cannot activate again", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "activate:grave:0")
	mustApply(t, g, 0, "choose:slot:1")
	v = g.View(0)
	u := v.Me.Field[1]
	if u == nil || u.Card.ID != "dark_elf" || u.Stance != engine.StanceDefense || len(v.Me.Discard) != 0 || v.Me.HP != hp-6 {
		t.Fatalf("slot 1 = %+v, grave %d, hp %d -> %d", u, len(v.Me.Discard), hp, v.Me.HP)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}
