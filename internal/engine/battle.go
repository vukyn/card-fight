package engine

// resolveAttack applies spec section 5 battle table. Indices were validated by LegalActions.
// A targeted defender destroys itself before the battle: no battle, no HP lost, and the
// attack still counts as made and resolved. An after_attack attacker still on the field
// destroys itself once the attack has resolved.
func (g *Game) resolveAttack(p PlayerID, ai, ti int, direct bool) {
	opp := other(p)
	atkUnit := g.fields[p][ai]
	atkUnit.Attacked = true
	atk := atkUnit.Card
	if direct {
		g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Detail: "direct"})
		g.damage(opp, atk.ATK)
		g.afterAttack(p, ai, atkUnit)
		return
	}
	def := *g.fields[opp][ti]
	g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Target: &def.Card})
	if g.hasSD(g.fields[opp][ti], SDTargeted) {
		g.selfDestruct(opp, ti, SDTargeted)
		g.afterAttack(p, ai, atkUnit)
		return
	}
	defVal, defDefending := def.Card.ATK, def.Stance == StanceDefense
	if defDefending {
		defVal = def.Card.DEF
	}
	diff := atk.ATK - defVal
	switch {
	case !defDefending && diff == 0:
		g.destroy(opp, ti)
		g.destroy(p, ai)
	case diff > 0:
		g.destroy(opp, ti)
		g.damage(opp, diff)
	case diff < 0:
		if !defDefending {
			g.destroy(p, ai)
		}
		g.damage(p, -diff)
	}
	g.afterAttack(p, ai, atkUnit)
}

// destroy empties a field slot (no other unit moves) and fires the card's Bị phá effect when
// its trigger is "destroyed"; the card then reaches the graveyard. A token vanishes
// instead: it never reaches the discard and never triggers an effect.
func (g *Game) destroy(owner PlayerID, idx int) {
	c := g.fields[owner][idx].Card
	g.fields[owner][idx] = nil
	g.emit(Event{Player: owner, Type: EvDestroy, Card: &c})
	if c.Token {
		return
	}
	if g.effects != nil && !g.over && c.Trigger == "destroyed" && g.effects.Handles(c.ID) {
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: "destroyed"})
		g.effects.OnDestroyed(effectAPI{g: g, hook: hookDestroyed, owner: owner, card: c}, owner, c)
	}
	g.toGraveyard(owner, c)
}

// toGraveyard puts a card into its owner's discard and fires its Xuống mộ effect when
// its trigger is "graveyard". Every route to the graveyard goes through here.
func (g *Game) toGraveyard(owner PlayerID, c Card) {
	g.discard[owner] = append(g.discard[owner], c)
	if g.effects != nil && !g.over && !c.Token && c.Trigger == "graveyard" && g.effects.Handles(c.ID) {
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: "graveyard"})
		g.effects.OnGraveyard(effectAPI{g: g, hook: hookGraveyard, owner: owner, card: c}, owner, c)
	}
}

func (g *Game) damage(victim PlayerID, amt int) {
	g.hp[victim] -= amt
	if g.hp[victim] < 0 {
		g.hp[victim] = 0
	}
	g.emit(Event{Player: victim, Type: EvDamage, Amount: amt})
	if g.hp[victim] <= 0 {
		g.gameOver(other(victim), "hp_zero")
	}
}
