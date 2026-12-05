package engine

import "fmt"

// ActSummonOpp Special Summons a hand monster onto the opponent's field, under their control, by
// sacrificing their monsters (RUL-031): "summon_opp:<hand>:<slot>:<stance>:<sacrificed slots>".
const ActSummonOpp ActionType = "summon_opp"

// MaxSummonOppSacrifice caps SummonOpp.Sacrifice.
const MaxSummonOppSacrifice = 3

// SummonOpp is a monster's summon_opp rule (RUL-031): from the hand, Special Summon it onto the
// opponent's field (a foreign unit, owned by the summoner) by sacrificing Sacrifice of the
// opponent's monsters.
type SummonOpp struct {
	Sacrifice int `json:"sacrifice"`
}

// summonOppActions lists p's summon_opp actions: for each hand card with SummonOpp, every set of
// exactly N opponent slots holding a unit (each counts 1; tokens and p's own foreign units
// included), every target slot (the opponent's free slots plus the set), both stances. It does not
// read g.summoned: it is a Special Summon (owner decision 2026-12-06). Main phases only (caller).
func (g *Game) summonOppActions(p PlayerID) []Action {
	opp := other(p)
	var occupied []int
	for s, u := range g.fields[opp] {
		if u != nil {
			occupied = append(occupied, s)
		}
	}
	free := g.freeSlots(opp)
	var acts []Action
	for h, c := range g.hands[p] {
		if !c.IsMonster() || c.SummonOpp == nil || c.SummonOpp.Sacrifice < 1 {
			continue
		}
		for _, set := range combinations(occupied, c.SummonOpp.Sacrifice) {
			for _, s := range mergeSlots(free, set) {
				for _, st := range []Stance{StanceAttack, StanceDefense} {
					a := newAction(fmt.Sprintf("summon_opp:%d:%d:%s:%s", h, s, st, joinSlots(set)), ActSummonOpp)
					a.HandIdx, a.FieldIdx, a.Stance = h, s, st
					a.Sacrifice = append([]int(nil), set...)
					acts = append(acts, a)
				}
			}
		}
	}
	return acts
}

// summonOpp applies a summon_opp action, in summon's order: the card leaves p's hand, the
// sacrificed units leave the opponent's field (sacrifice events, no destroy, Bất tử does not
// save), the card takes the slot as a foreign unit in the summoner's stance, then the sacrificed
// cards reach their owners' graveyards (a token vanishes; Xuống mộ fires at the checkpoint). No
// summon mark, no opp_summon window, no Khi được Triệu hồi thường.
func (g *Game) summonOpp(p PlayerID, act *Action) {
	opp := other(p)
	c := g.hands[p][act.HandIdx]
	g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
	sacrificed := make([]Card, 0, len(act.Sacrifice))
	var materials []*Card
	var homes []PlayerID
	for _, s := range act.Sacrifice {
		homes = append(homes, g.homeOf(opp, g.fields[opp][s]))
		sc, mat := g.sacrificeUnitWithMaterial(opp, s)
		sacrificed = append(sacrificed, sc)
		materials = append(materials, mat)
	}
	placed := &Unit{Card: c, Stance: act.Stance, SummonedTurn: g.turn, Foreign: true}
	g.fields[opp][act.FieldIdx] = placed
	slot := act.FieldIdx
	g.emit(Event{Player: opp, Type: EvSummon, Card: &c, Slot: &slot, Detail: string(act.Stance), Foreign: true})
	for i, sc := range sacrificed {
		if !sc.Token {
			g.toGraveyard(homes[i], sc)
		}
		g.materialToGraveyard(opp, materials[i])
	}
	g.then(stepCheckpoint)
}
