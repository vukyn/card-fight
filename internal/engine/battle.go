package engine

// resolveAttack applies spec section 5 battle table. Indices were validated by LegalActions.
func (g *Game) resolveAttack(p PlayerID, ai, ti int, direct bool) {
	opp := other(p)
	atkUnit := g.fields[p][ai]
	atkUnit.Attacked = true
	atk := atkUnit.Card
	if direct {
		g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Detail: "direct"})
		g.damage(opp, atk.ATK)
		return
	}
	def := *g.fields[opp][ti]
	g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Target: &def.Card})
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
}

// destroy moves a field card into its owner's discard; its slot becomes empty and no other unit moves.
// A token vanishes instead: it never reaches the discard and never triggers an effect.
func (g *Game) destroy(owner PlayerID, idx int) {
	c := g.fields[owner][idx].Card
	g.fields[owner][idx] = nil
	if !c.Token {
		g.discard[owner] = append(g.discard[owner], c)
	}
	g.emit(Event{Player: owner, Type: EvDestroy, Card: &c})
	if g.effects != nil && !g.over && !c.Token && g.effects.Handles(c.ID) {
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: "destroyed"})
		g.effects.OnDestroyed(effectAPI{g: g, hook: hookDestroyed, owner: owner, card: c}, owner, c)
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
