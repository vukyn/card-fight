package engine

// Turn-wide wards (EFX-055 cards 3 and 4): a fired trap's result protects its owner for the rest
// of the turn. Each ward is the last turn it lasts, per side (0 = none), active while
// g.turn <= that turn, so it needs no reset (like Unit.AttackLockTurn).

// What a trap result may ward (TrapResult.Ward, ChainTrapResult.Ward); "" = no ward.
const (
	WardDestroy = "destroy" // the owner's units are not destroyed by battle or by effect this turn
	WardDamage  = "damage"  // the owner takes no damage (battle or effect) this turn
)

// Ward event details (EvWard). An equip's effect-destroy immunity has none.
const (
	wardDetailTurn   = "turn"   // a unit kept by WardDestroy
	wardDetailDamage = "damage" // damage prevented by WardDamage; Amount is what was prevented
)

// setWard sets p's ward kind for the current turn. An unknown kind sets nothing.
func (g *Game) setWard(p PlayerID, kind string) {
	if !validPlayer(p) {
		return
	}
	switch kind {
	case WardDestroy:
		g.wardDestroy[p] = g.turn
	case WardDamage:
		g.wardDamage[p] = g.turn
	}
}

// destroyWarded reports whether p's units are kept from battle and effect destroys this turn.
func (g *Game) destroyWarded(p PlayerID) bool {
	return g.wardDestroy[p] > 0 && g.turn <= g.wardDestroy[p]
}

// damageWarded reports whether p takes no damage this turn.
func (g *Game) damageWarded(p PlayerID) bool {
	return g.wardDamage[p] > 0 && g.turn <= g.wardDamage[p]
}

// keepWarded emits the ward event for p's unit in slot, kept by WardDestroy.
func (g *Game) keepWarded(p PlayerID, slot int) {
	c, s := g.fields[p][slot].Card, slot
	g.emit(Event{Player: p, Type: EvWard, Card: &c, Slot: &s, Detail: wardDetailTurn})
}

// activeWards lists p's active wards for the views, destroy first; nil when none.
func (g *Game) activeWards(p PlayerID) []string {
	var out []string
	if g.destroyWarded(p) {
		out = append(out, WardDestroy)
	}
	if g.damageWarded(p) {
		out = append(out, WardDamage)
	}
	return out
}

// trapWard is the ward an attacked trap's result sets: none when the result also cancels,
// redirects, raises the target's DEF or destroys the attacker (invalid combinations, which the
// Lua side rejects too), or names an unknown kind.
func trapWard(res TrapResult) string {
	if res.Cancel || len(res.Redirect) > 0 || res.TargetDEF != 0 || res.DestroyAttacker {
		return ""
	}
	if res.Ward != WardDestroy && res.Ward != WardDamage {
		return ""
	}
	return res.Ward
}
