package engine

import (
	"slices"
	"testing"
)

// knightFake mirrors the Dark Knight's Khi tấn công with id "knight": the attacked monster
// fights at mod. A card with id "aura" has a Trên sân bonus of +1 to itself.
type knightFake struct {
	kingFake
	mod   AttackMod
	calls int
	kills int
}

func (f *knightFake) Handles(cardID string) bool { return cardID == "knight" || cardID == "aura" }

func (f *knightFake) OnCast(EffectAPI, PlayerID, Card) {}
func (f *knightFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod {
	f.calls++
	return f.mod
}

func (f *knightFake) OnField(EffectAPI, PlayerID, Card) FieldBonus { return FieldBonus{Self: 1} }

func (f *knightFake) OnKill(EffectAPI, PlayerID, Card) { f.kills++ }

func knight() *Unit {
	return &Unit{Card: Card{ID: "knight", Name: "Dark Knight", ATK: 8, DEF: 7, Effects: []Effect{{Trigger: TriggerAttack}}}, Stance: StanceAttack, SummonedTurn: 1}
}

// knightDuel: the agent's 8 ATK knight in slot 0 may attack the human's units; the target
// fights at mod.
func knightDuel(t *testing.T, mod AttackMod, human ...*Unit) (*Game, *knightFake) {
	t.Helper()
	f := &knightFake{mod: mod}
	return slimeDuel(t, f, []*Unit{knight()}, human), f
}

func TestAttackModDefenseTarget(t *testing.T) {
	g, _ := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(6, 4, StanceDefense, 1))
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:0")
	// DEF 4-2 = 2: 8 beats it, and a won Defense battle deals no HP damage (RUL-026).
	if g.fields[human][0] != nil || g.hp[human] != hp || g.fields[agent][0] == nil {
		t.Fatalf("target %+v, hp %d -> %d, knight %+v", g.fields[human][0], hp, g.hp[human], g.fields[agent][0])
	}
}

func TestAttackModAttackTarget(t *testing.T) {
	g, _ := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(6, 4, StanceAttack, 1))
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:0")
	// ATK 6-2 = 4: 8 beats it by 4.
	if g.fields[human][0] != nil || g.hp[human] != hp-4 || g.fields[agent][0] == nil {
		t.Fatalf("target %+v, hp %d -> %d, knight %+v", g.fields[human][0], hp, g.hp[human], g.fields[agent][0])
	}
}

func TestAttackModFloorsAtZero(t *testing.T) {
	g, _ := knightDuel(t, AttackMod{TargetATK: -9, TargetDEF: -9}, unit(1, 2, StanceDefense, 1))
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:0")
	if g.fields[human][0] != nil || g.hp[human] != hp {
		t.Fatalf("target %+v, hp %d -> %d, want no damage (DEF floored at 0, Defense win)", g.fields[human][0], hp, g.hp[human])
	}
}

// TestAttackModIncludesBonusAndAura: the modifier subtracts from the target's effective ATK,
// its ATK bonus and Trên sân aura included: 6 + 1 + 1 = 8, -2 -> 6.
func TestAttackModIncludesBonusAndAura(t *testing.T) {
	target := &Unit{Card: Card{ID: "aura", Name: "Aura", ATK: 6, DEF: 9, Effects: []Effect{{Trigger: TriggerOnField}}}, Stance: StanceAttack, SummonedTurn: 1, ATKBonus: 1}
	g, _ := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, target)
	if got := g.effectiveATK(human, 0); got != 8 {
		t.Fatalf("target effective ATK %d, want 8", got)
	}
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:0")
	if g.fields[human][0] != nil || g.hp[human] != hp-2 || g.fields[agent][0] == nil {
		t.Fatalf("target %+v, hp %d -> %d, knight %+v", g.fields[human][0], hp, g.hp[human], g.fields[agent][0])
	}
}

func TestAttackModNoneOnDirect(t *testing.T) {
	g, f := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2})
	before := len(g.log)
	mustApply(t, g, agent, "attack:0:direct")
	if f.calls != 0 || slices.ContainsFunc(g.log[before:], isAttackEffect) {
		t.Fatalf("on_attack ran %d times on a direct attack: %+v", f.calls, g.log[before:])
	}
}

func TestAttackModNoneWhenTargetedSelfDestructs(t *testing.T) {
	target := unit(6, 4, StanceAttack, 1)
	target.Card.SelfDestruct = []string{SDTargeted}
	g, f := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, target)
	before := len(g.log)
	mustApply(t, g, agent, "attack:0:0")
	if f.calls != 0 || slices.ContainsFunc(g.log[before:], isAttackEffect) {
		t.Fatalf("on_attack ran %d times on a targeted self-destruct: %+v", f.calls, g.log[before:])
	}
	for _, e := range g.log[before:] {
		if e.Mod != "" {
			t.Fatalf("event %+v carries a mod without a battle", e)
		}
	}
}

// TestAttackModNotStored: the modifier lives only for the battle; the surviving target keeps
// its stats.
func TestAttackModNotStored(t *testing.T) {
	g, _ := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(6, 12, StanceDefense, 1))
	hp := g.hp[agent]
	mustApply(t, g, agent, "attack:0:0")
	// DEF 12-2 = 10 beats 8 by 2: the attacker's owner takes 2, both stay.
	if g.fields[human][0] == nil || g.fields[agent][0] == nil || g.hp[agent] != hp-2 {
		t.Fatalf("target %+v, knight %+v, agent hp %d -> %d", g.fields[human][0], g.fields[agent][0], hp, g.hp[agent])
	}
	u := g.View(human).Me.Field[0]
	if u.Card.ATK != 6 || u.Card.DEF != 12 || u.ATKBonus != 0 || u.ATKAura != 0 {
		t.Fatalf("target view %+v after the battle, want 6/12 unchanged", u)
	}
	if got := g.effectiveATK(human, 0); got != 6 {
		t.Fatalf("target effective ATK %d after the battle, want 6", got)
	}
}

// TestAttackModEvents: the Khi tấn công effect event follows the attack event and carries the
// modifier (RUL-018 OC4, Ruling 5: the attack event no longer does), and both come before the
// battle's damage and destroy.
func TestAttackModEvents(t *testing.T) {
	g, _ := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(6, 4, StanceAttack, 1))
	before := len(g.log)
	mustApply(t, g, agent, "attack:0:0")
	evts := g.log[before:]
	var got []EventType
	for _, e := range evts {
		got = append(got, e.Type)
	}
	if len(evts) < 4 || evts[0].Type != EvAttack || evts[0].Mod != "" || !isAttackEffect(evts[1]) || evts[1].Mod != "-2/-2" || evts[2].Type != EvDamage || evts[3].Type != EvDestroy {
		t.Fatalf("events %v (%+v), want attack, effect attack (mod -2/-2), damage, destroy ...", got, evts)
	}
	// A zero modifier fires the effect but leaves no mod.
	g, _ = knightDuel(t, AttackMod{}, unit(6, 4, StanceAttack, 1))
	before = len(g.log)
	mustApply(t, g, agent, "attack:0:0")
	if e := g.log[before]; e.Type != EvAttack || e.Mod != "" || !isAttackEffect(g.log[before+1]) || g.log[before+1].Mod != "" {
		t.Fatalf("zero modifier: %+v", g.log[before:])
	}
}

// TestAttackModOnlyWithTrigger: a monster without an attack effect never runs on_attack.
func TestAttackModOnlyWithTrigger(t *testing.T) {
	g, f := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(6, 4, StanceAttack, 1))
	g.fields[agent][0].Card.Effects = []Effect{{Trigger: "kill"}}
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:0")
	if f.calls != 0 || g.hp[human] != hp-2 {
		t.Fatalf("calls %d, hp %d -> %d (want 2: no modifier)", f.calls, hp, g.hp[human])
	}
}

func isAttackEffect(e Event) bool { return e.Type == EvEffect && e.Detail == TriggerAttack }

// TestAttackHookReadOnly: on_attack may change nothing: no draw, token, card, counter, ATK
// gain, offer or sacrifice.
func TestAttackHookReadOnly(t *testing.T) {
	g, _ := knightDuel(t, AttackMod{}, unit(6, 4, StanceAttack, 1))
	g.decks[agent] = []Card{{ID: "a", Name: "A"}}
	g.hands[agent] = []Card{{ID: "a", Name: "A"}}
	u := g.fields[agent][0]
	api := effectAPI{g: g, hook: hookAttack, owner: agent, card: u.Card, slot: 0, unit: u, trigger: TriggerAttack}
	before := len(g.log)
	if n := api.Draw(agent, 1); n != 0 {
		t.Errorf("draw %d", n)
	}
	if err := api.SummonToken(agent, 1, StanceAttack, Card{ID: "x_token", Name: "X", ATK: 1, DEF: 1}); err == nil {
		t.Error("summon_token allowed")
	}
	if err := api.SummonCard(ZoneHand, "a", 1, StanceAttack); err == nil {
		t.Error("summon_card allowed")
	}
	if err := api.AddATK(1); err == nil {
		t.Error("add_atk allowed")
	}
	if err := api.AddCounter("good"); err == nil {
		t.Error("add_counter allowed")
	}
	if err := api.SacrificeSelf(); err == nil {
		t.Error("sacrifice_self allowed")
	}
	api.Offer("", false)
	if api.HasCard(ZoneHand, "a") {
		t.Error("has_card answered")
	}
	if len(g.log) != before || len(g.offers) != 0 || occupied(g, agent) != 1 {
		t.Fatalf("on_attack changed the game: %d events, offers %v", len(g.log)-before, g.offers)
	}
}

// TestAttackModTie: the modifier brings an attack-stance target's ATK level with the
// attacker's: both are destroyed and Tiêu diệt does not fire.
func TestAttackModTie(t *testing.T) {
	g, f := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(10, 4, StanceAttack, 1))
	g.fields[agent][0].Card.Effects = []Effect{{Trigger: TriggerAttack}, {Trigger: "kill"}}
	hp := g.hp[human]
	mustApply(t, g, agent, "attack:0:0")
	if g.fields[human][0] != nil || g.fields[agent][0] != nil || g.hp[human] != hp || f.kills != 0 {
		t.Fatalf("target %+v, knight %+v, hp %d -> %d, kills %d", g.fields[human][0], g.fields[agent][0], hp, g.hp[human], f.kills)
	}
}

// TestAttackModTurnsLossIntoKill: 8 against 9 loses, but at -2 the target fights at 7: the
// knight destroys it, survives and its Tiêu diệt fires.
func TestAttackModTurnsLossIntoKill(t *testing.T) {
	g, f := knightDuel(t, AttackMod{TargetATK: -2, TargetDEF: -2}, unit(9, 4, StanceAttack, 1))
	g.fields[agent][0].Card.Effects = []Effect{{Trigger: TriggerAttack}, {Trigger: "kill"}}
	before := len(g.log)
	mustApply(t, g, agent, "attack:0:0")
	if g.fields[human][0] != nil || g.fields[agent][0] == nil || f.kills != 1 {
		t.Fatalf("target %+v, knight %+v, kills %d", g.fields[human][0], g.fields[agent][0], f.kills)
	}
	var details []string
	for _, e := range g.log[before:] {
		if e.Type == EvEffect {
			details = append(details, e.Detail)
		}
	}
	if !slices.Equal(details, []string{TriggerAttack, "kill"}) {
		t.Fatalf("effect events %v, want [attack kill]", details)
	}
}
