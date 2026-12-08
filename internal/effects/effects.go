// Package effects runs card effects written as Lua scripts, inside a sandbox. It is the
// only package that imports gopher-lua; the engine sees it through engine.Effects.
package effects

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/parse"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// callTimeout is the wall-clock backstop of every script run, at load and per hook call.
// The real bound is instructionBudget; this only catches a stall the budget cannot count.
const callTimeout = time.Second

// maxScriptBytes caps a script file.
const maxScriptBytes = 64 << 10

// maxReadOptions stops reading a huge option list early; engine.ValidateOptions holds
// the real limit.
const maxReadOptions = 64

// Hooks a script may define. on_destroyed, on_graveyard, on_kill, on_activate and on_turn_end are the
// triggers (a script defines exactly the one its card's trigger names; per_turn and
// from_graveyard both name on_activate); choice_options and on_choice
// answer a decision the script offered, and come as a pair. Each new hook is a deliberate
// addition.
const (
	hookDestroyed = "on_destroyed"
	hookGraveyard = "on_graveyard"
	hookKill      = "on_kill"
	hookSummoned  = "on_summoned" // Khi được Triệu hồi thường
	hookActivate  = "on_activate"
	hookField     = "on_field" // continuous Trên sân: returns the unit's ATK bonus; read-only
	hookTurnEnd   = "on_turn_end"
	hookTurnStart = "on_turn_start" // Đầu lượt (EFX-050): Cuối lượt's powers
	// hookOppTurnStart: an environment's Đầu lượt của đối thủ (EFX-071); its ctx carries on_turn_start's
	// permissions (see OnOppTurnStart).
	hookOppTurnStart = "on_opp_turn_start"
	// hookControllerTurnStart: a monster's Đầu lượt của người điều khiển (EFX-077); its ctx carries
	// on_turn_start's permissions plus lose_hp (see OnControllerTurnStart).
	hookControllerTurnStart = "on_controller_turn_start"
	hookAttack              = "on_attack" // Khi tấn công: returns the attacked monster's battle modifier; read-only
	// hookGate is the optional activation gate of a per_turn effect: it returns whether the
	// unit may activate now. It is read-only: only counter works there.
	hookGate     = "can_activate"
	hookCast     = "on_cast"    // an instant spell's cast
	hookCost     = "cost"       // optional: pays an activation's or cast's cost before its link (RUL-018); false stops the link
	hookCastGate = "can_cast"   // optional, read-only gate on casting an instant spell
	hookTrap     = "on_trigger" // a set trap's answer to an attack; returns its modifier; read-only
	hookHeal     = "on_heal"    // Khi hồi máu: runs after the owner healed; may only damage
	// hookEquipDestroyed: an equip's Khi quái được gắn bị phá (EFX-048); its ctx carries on_destroyed's
	// permissions (see OnEquipDestroyed).
	hookEquipDestroyed = "on_equip_destroyed"
	// hookLeave: a monster's Rời sân (RUL-021); its ctx carries on_destroyed's permissions (see OnLeave).
	hookLeave = "on_leave"
	// hookEquipAttached: an equip's Khi gắn (EFX-061), run with on_destroyed's permissions too.
	hookEquipAttached = "on_attached"
	// hookAllyDestroyed: a continuous spell's Khi quái của bạn bị phá (EFX-069), run with on_turn_end's
	// permissions on its zone plus ctx.retire (see OnAllyDestroyed).
	hookAllyDestroyed = "on_ally_destroyed"
	// hookOppSpecialSummon: a continuous spell's Khi đối thủ Triệu hồi ĐB (EFX-082), run with
	// on_turn_start's permissions on its zone (see OnOppSpecialSummon).
	hookOppSpecialSummon = "on_opp_special_summon"
	// hookTrapGate is the optional, read-only gate on a set trap answering an attack.
	hookTrapGate = "can_trigger"
	hookOptions  = "choice_options"
	hookChoice   = "on_choice"
)

// knownHooks are the on_* names a script may define; any other on_* is a typo.
var knownHooks = []string{hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookActivate, hookField, hookTurnEnd, hookTurnStart, hookOppTurnStart, hookControllerTurnStart, hookAttack, hookCast, hookTrap, hookHeal, hookEquipDestroyed, hookEquipAttached, hookLeave, hookAllyDestroyed, hookOppSpecialSummon, hookChoice}

// triggerHookNames are the trigger hooks, in a fixed order for error messages.
var triggerHookNames = []string{hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookActivate, hookField, hookTurnEnd, hookTurnStart, hookOppTurnStart, hookControllerTurnStart, hookAttack, hookCast, hookTrap, hookHeal, hookEquipDestroyed, hookEquipAttached, hookLeave, hookAllyDestroyed, hookOppSpecialSummon}

// triggerHooks maps a card trigger to the hook that implements it.
var triggerHooks = map[string]string{
	cards.TriggerDestroyed: hookDestroyed,
	cards.TriggerGraveyard: hookGraveyard,
	cards.TriggerKill:      hookKill,
	cards.TriggerSummoned:  hookSummoned,
	// Both activated triggers run the same hook; the trigger decides what it may do.
	cards.TriggerPerTurn:             hookActivate,
	cards.TriggerFromGraveyard:       hookActivate,
	cards.TriggerOnField:             hookField,
	cards.TriggerTurnEnd:             hookTurnEnd,
	cards.TriggerTurnStart:           hookTurnStart,
	cards.TriggerOppTurnStart:        hookOppTurnStart,
	cards.TriggerControllerTurnStart: hookControllerTurnStart,
	cards.TriggerAttack:              hookAttack,
	cards.TriggerCast:                hookCast,
	cards.TriggerAttacked:            hookTrap,
	cards.TriggerOppSummon:           hookTrap,
	cards.TriggerOppEffect:           hookTrap,
	cards.TriggerOppDrawEffect:       hookTrap,
	cards.TriggerFromHand:            hookTrap,
	cards.TriggerAllyBattleDestroyed: hookTrap,
	cards.TriggerOppThirdSummon:      hookTrap,
	cards.TriggerHeal:                hookHeal,
	cards.TriggerEquipDestroyed:      hookEquipDestroyed,
	cards.TriggerLeave:               hookLeave,
	cards.TriggerEquipAttached:       hookEquipAttached,
	cards.TriggerAllyDestroyed:       hookAllyDestroyed,
	cards.TriggerOppSpecialSummon:    hookOppSpecialSummon,
}

// Runner implements engine.Effects with the compiled scripts of every card. It holds no
// Lua state: each call gets a fresh one, so nothing leaks between calls or matches,
// and one Runner serves every match.
type Runner struct {
	scripts  map[string]script // card id -> its script
	tokens   map[string]cards.Token
	cards    map[string]engine.Card // the pool create_card may copy (EFX-065); nil = none (SetCards)
	known    map[string]bool        // card and token ids an option's card may name; nil = unchecked
	monsters map[string]bool        // ids of the non-token monster cards in the pool (a trap's summon may name one)
	logf     func(format string, args ...any)

	// on_field runs on every ATK read, so its errors are rate-limited per card: now is the
	// clock (time.Now; tests replace it) and fieldLogged the last time each card logged one.
	now         func() time.Time
	fieldMu     sync.Mutex
	fieldLogged map[string]time.Time
}

// fieldLogEvery is how often one card's failing on_field hook may log: it is called on every
// view and battle, so logging each failure would flood the console.
const fieldLogEvery = time.Minute

// logLimitedErr logs an error of a hook the engine calls on every read (on_field,
// can_activate) unless the same card logged one from that hook less than fieldLogEvery ago.
func (r *Runner) logLimitedErr(card engine.Card, s script, hook string, err error) {
	key := card.ID + "|" + hook
	r.fieldMu.Lock()
	now := r.now()
	last, seen := r.fieldLogged[key]
	if seen && now.Sub(last) < fieldLogEvery {
		r.fieldMu.Unlock()
		return
	}
	if r.fieldLogged == nil {
		r.fieldLogged = map[string]time.Time{}
	}
	r.fieldLogged[key] = now
	r.fieldMu.Unlock()
	r.logErr(card, s, hook, err)
}

type script struct {
	name     string
	proto    *lua.FunctionProto
	triggers []string // the triggers the card lists, in data order
}

// Load compiles the script of every card in meta that has an effect. A script that is
// missing, does not compile, fails to run, defines no known hook, defines an unknown
// on_* function or only one of choice_options / on_choice is an error naming the file.
// tokens are the cards summon_token may place, by id; nil means none.
func Load(dir string, meta map[string]cards.CardMeta, tokens map[string]cards.Token) (*Runner, error) {
	r := &Runner{scripts: map[string]script{}, tokens: tokens, logf: log.Printf, now: time.Now}
	r.known = make(map[string]bool, len(meta)+len(tokens))
	r.monsters = map[string]bool{}
	for id, m := range meta {
		r.known[id] = true
		if m.Type == "" {
			r.monsters[id] = true
		}
	}
	for id := range tokens {
		r.known[id] = true
	}
	ids := make([]string, 0, len(meta))
	for id, m := range meta {
		if m.Effects != nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return r, nil
	}
	slices.Sort(ids)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("effects: %w", err)
	}
	defer root.Close()
	compiled := map[string]*lua.FunctionProto{}
	for _, id := range ids {
		name := meta[id].Effects.Script
		proto, ok := compiled[name]
		if !ok {
			if proto, err = compile(root, name); err != nil {
				return nil, fmt.Errorf("effects: card %q: %s: %w", id, name, err)
			}
			compiled[name] = proto
		}
		if err := matchTriggers(proto, meta[id].Effects.Triggers); err != nil {
			return nil, fmt.Errorf("effects: card %q: %s: %w", id, name, err)
		}
		// Từ tay (RUL-030) answers from the hand: monsters only (a token has no effects).
		if slices.Contains(meta[id].Effects.Triggers, cards.TriggerFromHand) && meta[id].Type != "" {
			return nil, fmt.Errorf("effects: card %q: trigger %q is for monsters only", id, cards.TriggerFromHand)
		}
		// Khi đối thủ Triệu hồi ĐB (EFX-082) belongs to continuous spells; the card loader checks the
		// spell kind, this layer what it can see.
		if slices.Contains(meta[id].Effects.Triggers, cards.TriggerOppSpecialSummon) && meta[id].Type != engine.CardTypeSpell {
			return nil, fmt.Errorf("effects: card %q: trigger %q is for continuous spells only", id, cards.TriggerOppSpecialSummon)
		}
		r.scripts[id] = script{name: name, proto: proto, triggers: meta[id].Effects.Triggers}
	}
	return r, nil
}

// compile reads name through root (which refuses any path leaving the directory),
// compiles it and checks its hooks by running it once in the sandbox.
func compile(root *os.Root, name string) (*lua.FunctionProto, error) {
	if !cards.ValidScriptName(name) {
		return nil, errors.New("not a bare .lua file name")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	src, err := io.ReadAll(io.LimitReader(f, maxScriptBytes+1))
	if err != nil {
		return nil, err
	}
	if len(src) > maxScriptBytes {
		return nil, fmt.Errorf("larger than %d bytes", maxScriptBytes)
	}
	chunk, err := parse.Parse(bytes.NewReader(src), name)
	if err != nil {
		return nil, err
	}
	proto, err := lua.Compile(chunk, name)
	if err != nil {
		return nil, err
	}
	return proto, checkHooks(proto)
}

// matchTriggers checks that the script defines the hook of every listed trigger and no
// other trigger hook.
func matchTriggers(proto *lua.FunctionProto, triggers []string) error {
	want := map[string]string{} // hook -> first trigger naming it
	for _, trigger := range triggers {
		hook, ok := triggerHooks[trigger]
		if !ok {
			return fmt.Errorf("unknown trigger %q", trigger)
		}
		if _, dup := want[hook]; !dup {
			want[hook] = trigger
		}
	}
	have, gate, castGate, trapGate, hasCost, err := triggerHooksDefined(proto)
	if err != nil {
		return err
	}
	if hasCost && !slices.Contains(triggers, cards.TriggerPerTurn) && !slices.Contains(triggers, cards.TriggerFromGraveyard) && !slices.Contains(triggers, cards.TriggerCast) {
		return fmt.Errorf("script defines %s but the card lists no %s, %s or %s effect", hookCost, cards.TriggerPerTurn, cards.TriggerFromGraveyard, cards.TriggerCast)
	}
	if gate && !slices.Contains(triggers, cards.TriggerPerTurn) {
		return fmt.Errorf("script defines %s but the card lists no %s effect", hookGate, cards.TriggerPerTurn)
	}
	if castGate && !slices.Contains(triggers, cards.TriggerCast) {
		return fmt.Errorf("script defines %s but the card lists no %s effect", hookCastGate, cards.TriggerCast)
	}
	if trapGate && !slices.Contains(triggers, cards.TriggerAttacked) && !slices.Contains(triggers, cards.TriggerOppSummon) && !slices.Contains(triggers, cards.TriggerOppEffect) && !slices.Contains(triggers, cards.TriggerOppDrawEffect) && !slices.Contains(triggers, cards.TriggerAllyBattleDestroyed) && !slices.Contains(triggers, cards.TriggerFromHand) && !slices.Contains(triggers, cards.TriggerOppThirdSummon) {
		return fmt.Errorf("script defines %s but the card lists no %s, %s, %s, %s, %s, %s or %s effect", hookTrapGate, cards.TriggerAttacked, cards.TriggerOppSummon, cards.TriggerOppEffect, cards.TriggerOppDrawEffect, cards.TriggerAllyBattleDestroyed, cards.TriggerFromHand, cards.TriggerOppThirdSummon)
	}
	defined := "no trigger hook"
	if len(have) > 0 {
		defined = strings.Join(have, ", ")
	}
	for _, trigger := range triggers {
		if hook := triggerHooks[trigger]; !slices.Contains(have, hook) {
			return fmt.Errorf("card trigger %q needs hook %s but the script defines %s", trigger, hook, defined)
		}
	}
	for _, hook := range have {
		if _, listed := want[hook]; !listed {
			return fmt.Errorf("script defines %s but the card lists no trigger for it", hook)
		}
	}
	return nil
}

// triggerHooksDefined returns the trigger hooks the script defines, and whether it defines
// the activation gate, the cast gate, the trap gate and the cost hook, from one run of its top level.
func triggerHooksDefined(proto *lua.FunctionProto) (hooks []string, gate, castGate, trapGate, cost bool, err error) {
	L, cancel := start(proto)
	defer cancel()
	if err := L.PCall(0, 0, nil); err != nil {
		return nil, false, false, false, false, err
	}
	_, gate = L.GetGlobal(hookGate).(*lua.LFunction)
	_, castGate = L.GetGlobal(hookCastGate).(*lua.LFunction)
	_, trapGate = L.GetGlobal(hookTrapGate).(*lua.LFunction)
	_, cost = L.GetGlobal(hookCost).(*lua.LFunction)
	return definedTriggerHooks(L), gate, castGate, trapGate, cost, nil
}

// definedTriggerHooks lists the trigger hooks the script defines.
func definedTriggerHooks(L *lua.LState) []string {
	var defined []string
	for _, name := range triggerHookNames {
		if _, ok := L.GetGlobal(name).(*lua.LFunction); ok {
			defined = append(defined, name)
		}
	}
	return defined
}

// checkHooks runs the script's top level and inspects the global functions it defined.
func checkHooks(proto *lua.FunctionProto) error {
	L, cancel := start(proto)
	defer cancel()
	if err := L.PCall(0, 0, nil); err != nil {
		return err
	}
	found := false
	var err error
	L.G.Global.ForEach(func(k, v lua.LValue) {
		key, ok := k.(lua.LString)
		if !ok || !strings.HasPrefix(string(key), "on_") || err != nil {
			return
		}
		if !slices.Contains(knownHooks, string(key)) {
			err = fmt.Errorf("unknown hook %q (known: %s)", key, strings.Join(knownHooks, ", "))
			return
		}
		if _, isFn := v.(*lua.LFunction); !isFn {
			err = fmt.Errorf("hook %q is not a function", key)
			return
		}
		found = true
	})
	if err == nil && !found {
		err = fmt.Errorf("defines no hook (known: %s)", strings.Join(knownHooks, ", "))
	}
	if err != nil {
		return err
	}
	for _, gate := range []string{hookGate, hookCastGate, hookTrapGate, hookCost} {
		if v := L.GetGlobal(gate); v != lua.LNil {
			if _, isFn := v.(*lua.LFunction); !isFn {
				return fmt.Errorf("%s must be a function", gate)
			}
		}
	}
	_, hasOptions := L.GetGlobal(hookOptions).(*lua.LFunction)
	_, hasChoice := L.GetGlobal(hookChoice).(*lua.LFunction)
	if hasOptions != hasChoice {
		return fmt.Errorf("%s and %s must both be functions, or neither defined", hookOptions, hookChoice)
	}
	return nil
}

// start returns a fresh sandbox under the instruction budget (and the wall-clock backstop) with proto pushed, ready for
// PCall(0, 0). cancel releases both.
func start(proto *lua.FunctionProto) (*lua.LState, func()) {
	ctx, cancelCtx := context.WithTimeout(context.Background(), callTimeout)
	L := newState()
	L.SetContext(newBudgetContext(ctx, instructionBudget))
	L.Push(L.NewFunctionFromProto(proto))
	return L, func() {
		L.Close()
		cancelCtx()
	}
}

// Handles reports whether cardID has a loaded script; the engine fires effects only then.
// A nil Runner handles nothing, so a typed nil in engine.Effects cannot panic.
func (r *Runner) Handles(cardID string) bool {
	if r == nil {
		return false
	}
	_, ok := r.scripts[cardID]
	return ok
}

// OnDestroyed runs the destroyed card's on_destroyed hook, if it has one. A script error
// or the deadline stops the effect; draws, summons and offers it made stand, the error is
// logged with the card id, and the match goes on.
func (r *Runner) OnDestroyed(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookDestroyed, r.call(s, hookDestroyed, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookDestroyed, cards.TriggerDestroyed, api, owner, card)}
	}, nil))
}

// OnGraveyard runs the card's on_graveyard hook, with the same rules as OnDestroyed.
func (r *Runner) OnGraveyard(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookGraveyard, r.call(s, hookGraveyard, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookGraveyard, cards.TriggerGraveyard, api, owner, card)}
	}, nil))
}

// OnKill runs the card's on_kill hook, with the same rules as OnDestroyed.
func (r *Runner) OnKill(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookKill, r.call(s, hookKill, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookKill, cards.TriggerKill, api, owner, card)}
	}, nil))
}

// OnSummoned runs the card's on_summoned hook, with the same rules as OnDestroyed. It may
// offer, draw, summon_token, heal and damage; the rest of the acting API raises.
func (r *Runner) OnSummoned(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookSummoned, r.call(s, hookSummoned, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookSummoned, cards.TriggerSummoned, api, owner, card)}
	}, nil))
}

// OnTurnEnd runs the card's on_turn_end hook, with the same rules as OnDestroyed.
func (r *Runner) OnTurnEnd(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookTurnEnd, r.call(s, hookTurnEnd, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookTurnEnd, cards.TriggerTurnEnd, api, owner, card)}
	}, nil))
}

// OnAllyDestroyed runs a continuous spell's on_ally_destroyed (Khi quái của bạn bị phá, EFX-069,
// Lua API v56) when a unit on its owner's field was destroyed. Its ctx is on_turn_end's on the zone
// (draw, summon_token, add_counter on the zone, heal, damage, getters; no offer), plus
// ctx.event.destroyed = {slot, id, name, faction, owner} and ctx.retire().
func (r *Runner) OnAllyDestroyed(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, _ int, destroyed engine.AttackSide) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookAllyDestroyed, r.call(s, hookAllyDestroyed, 0, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTurnEnd, cards.TriggerAllyDestroyed, api, owner, card)
		e := L.NewTable()
		side := attackSideTable(L, destroyed, false)
		side.RawSetString("owner", lua.LNumber(destroyed.Owner))
		e.RawSetString("destroyed", side)
		ctx.RawSetString("event", e)
		return []lua.LValue{ctx}
	}, nil))
}

var _ engine.AllyDestroyedEffects = (*Runner)(nil)

// OnOppSpecialSummon runs a continuous spell's on_opp_special_summon (Khi đối thủ Triệu hồi ĐB,
// EFX-082, Lua API v64) when its owner's opponent Special Summoned a monster. Its ctx is
// on_turn_start's on the zone (draw, summon_token, add_counter on the zone, heal, damage, getters;
// no offer), plus ctx.event = {count, card = {id, name, faction}, opp_turn}.
func (r *Runner) OnOppSpecialSummon(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, _ int, ev engine.SpecialSummonInfo) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookOppSpecialSummon, r.call(s, hookOppSpecialSummon, 0, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTurnStart, cards.TriggerOppSpecialSummon, api, owner, card)
		c := L.NewTable()
		c.RawSetString("id", lua.LString(ev.Card.ID))
		c.RawSetString("name", lua.LString(ev.Card.Name))
		c.RawSetString("faction", lua.LString(ev.Card.Faction))
		e := L.NewTable()
		e.RawSetString("count", lua.LNumber(ev.Count))
		e.RawSetString("card", c)
		e.RawSetString("opp_turn", lua.LBool(ev.OppTurn))
		ctx.RawSetString("event", e)
		return []lua.LValue{ctx}
	}, nil))
}

var _ engine.OppSpecialSummonEffects = (*Runner)(nil)

// OnTurnStart runs the card's on_turn_start hook (Đầu lượt, EFX-050), with on_turn_end's rules:
// it may draw, summon_token, add_counter (its own unit), heal and damage; offer and the rest raise.
func (r *Runner) OnTurnStart(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookTurnStart, r.call(s, hookTurnStart, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookTurnStart, cards.TriggerTurnStart, api, owner, card)}
	}, nil))
}

// OnOppTurnStart runs an environment's on_opp_turn_start hook (Đầu lượt của đối thủ, EFX-071) at
// the opponent's turn start. The ctx is built as for on_turn_start (hook name on_turn_start,
// trigger opp_turn_start), so it may draw, summon_token, heal and damage (the opponent: the player
// whose turn starts); the unit-bound calls and offer raise, as the environment has no unit.
func (r *Runner) OnOppTurnStart(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookOppTurnStart, r.call(s, hookOppTurnStart, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookTurnStart, cards.TriggerOppTurnStart, api, owner, card)}
	}, nil))
}

var _ engine.OppTurnStartEffects = (*Runner)(nil)

// OnControllerTurnStart runs a monster's on_controller_turn_start hook (Đầu lượt của người điều
// khiển, EFX-077) at the turn start of the player whose field holds it. The ctx is built as for
// on_turn_start (hook name on_turn_start, trigger controller_turn_start), plus ctx.lose_hp(n): its
// controller loses n HP.
func (r *Runner) OnControllerTurnStart(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookControllerTurnStart, r.call(s, hookControllerTurnStart, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookTurnStart, cards.TriggerControllerTurnStart, api, owner, card)}
	}, nil))
}

var _ engine.ControllerTurnStartEffects = (*Runner)(nil)

// OnAttack runs the card's on_attack hook and returns the modifier the attacked monster fights
// at in this battle. The hook returns { target_atk = a, target_def = d }, each an integer from
// engine.MinAttackMod to 0 (a missing key is 0); any other result, a script error or the
// deadline is logged with the card id (rate-limited like on_field) and gives no modifier. It
// is read-only: only counter and free_slots work there.
func (r *Runner) OnAttack(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) engine.AttackMod {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.AttackMod{}
	}
	var mod engine.AttackMod
	err := r.call(s, hookAttack, 1, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookAttack, cards.TriggerAttack, api, owner, card)}
	}, func(L *lua.LState) error {
		m, err := attackResult(L.Get(-1))
		mod = m
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookAttack, err)
		return engine.AttackMod{}
	}
	return mod
}

// CanTrigger runs the trap's can_trigger hook, the gate of its answer to a declared attack
// (engine.TrapEffects); a trap without one may always answer. Same rules as CanCast: a boolean,
// anything else, a script error or the deadline is logged (rate-limited) and counts as false.
// ctx.event describes the attack. Read-only.
func (r *Runner) CanTrigger(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.AttackInfo) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return true
	}
	open := false
	err := r.call(s, hookTrapGate, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrapGate, cards.TriggerAttacked, api, owner, card)
		setEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, ok := L.Get(-1).(lua.LBool)
		if !ok {
			return fmt.Errorf("must return a boolean, got %s", L.Get(-1).String())
		}
		open = bool(v)
		return nil
	})
	if errors.Is(err, errNoHook) {
		return true
	}
	if err != nil {
		r.logLimitedErr(card, s, hookTrapGate, err)
		return false
	}
	return open
}

// OnTrigger runs the trap's on_trigger hook and returns what it does to the attack. The hook
// returns { attacker_atk = n, target_def = d, redirect = {slots} }: n an integer from
// engine.MinAttackMod to 0 (missing = 0), d an integer from 1 to 9 added to the attacked monster's
// DEF in that battle (EFX-059; invalid with cancel or a redirect), redirect the owner's slots the attack may move to (EFX-035; the engine filters
// them); or { cancel = true, attacker_stance = "defense" } (EFX-034; the stance is optional), which
// cancels the attack and takes neither of the others; an empty table does nothing. Any other result, a script error or the deadline is
// logged with the card id (rate-limited) and does nothing. It is read-only.
func (r *Runner) OnTrigger(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.AttackInfo) engine.TrapResult {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.TrapResult{}
	}
	var mod engine.TrapResult
	err := r.call(s, hookTrap, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrap, cards.TriggerAttacked, api, owner, card)
		setEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		m, err := triggerResult(L.Get(-1))
		if err == nil {
			m, err = r.trapAftermath(m, card)
		}
		mod = m
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookTrap, err)
		return engine.TrapResult{}
	}
	return mod
}

// trapAftermath checks the data-bound v47 keys of a parsed attacked-trap result (EFX-070): token
// must be a declared token id, and the engine gets that token built from its data (printing
// following the trap's); summon must be a known non-token monster card id. Anything else makes
// the whole result invalid.
func (r *Runner) trapAftermath(res engine.TrapResult, card engine.Card) (engine.TrapResult, error) {
	if res.Token != "" {
		def, ok := r.tokens[res.Token]
		if !ok {
			return engine.TrapResult{}, fmt.Errorf("token %q is not a declared token id", res.Token)
		}
		res.TokenCard = tokenCard(def, card.Printing)
	}
	if res.Summon != "" && !r.monsters[res.Summon] {
		return engine.TrapResult{}, fmt.Errorf("summon id %q is not a known monster card", res.Summon)
	}
	return res, nil
}

// CanTriggerSummon runs an opp_summon trap's optional can_trigger gate for the opponent's Triệu
// hồi thường (EFX-033), with the same rules as CanTrigger: no hook is open, an error or a
// non-boolean is closed. ctx.event is { summoned = {slot, id, name, faction, atk} }.
func (r *Runner) CanTriggerSummon(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.SummonInfo) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return true
	}
	open := false
	err := r.call(s, hookTrapGate, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrapGate, cards.TriggerOppSummon, api, owner, card)
		setSummonEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, ok := L.Get(-1).(lua.LBool)
		if !ok {
			return fmt.Errorf("must return a boolean, got %s", L.Get(-1).String())
		}
		open = bool(v)
		return nil
	})
	if errors.Is(err, errNoHook) {
		return true
	}
	if err != nil {
		r.logLimitedErr(card, s, hookTrapGate, err)
		return false
	}
	return open
}

// OnTriggerSummon runs an opp_summon trap's on_trigger hook and returns what happens to the
// summoned monster: { summoned = "return" | "destroy" }, or {} for nothing. Any other result, a
// script error or the deadline is logged (rate-limited) and does nothing. It is read-only: the
// engine applies the result.
func (r *Runner) OnTriggerSummon(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.SummonInfo) engine.SummonTrapResult {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.SummonTrapResult{}
	}
	var res engine.SummonTrapResult
	err := r.call(s, hookTrap, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrap, cards.TriggerOppSummon, api, owner, card)
		setSummonEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, err := summonTrapResult(L.Get(-1))
		res = v
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookTrap, err)
		return engine.SummonTrapResult{}
	}
	return res
}

// CanTriggerBattleDestroyed runs an ally_battle_destroyed trap's optional can_trigger gate for a
// battle that destroyed one of its owner's monsters (EFX-064), with the same rules as
// CanTriggerSummon. ctx.event is { destroyed = {slot, id, name, faction}, killer = {slot, id, name,
// faction, atk} }.
func (r *Runner) CanTriggerBattleDestroyed(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.BattleDestroyInfo) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return true
	}
	open := false
	err := r.call(s, hookTrapGate, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrapGate, cards.TriggerAllyBattleDestroyed, api, owner, card)
		setBattleDestroyEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, ok := L.Get(-1).(lua.LBool)
		if !ok {
			return fmt.Errorf("must return a boolean, got %s", L.Get(-1).String())
		}
		open = bool(v)
		return nil
	})
	if errors.Is(err, errNoHook) {
		return true
	}
	if err != nil {
		r.logLimitedErr(card, s, hookTrapGate, err)
		return false
	}
	return open
}

// OnTriggerBattleDestroyed runs an ally_battle_destroyed trap's on_trigger hook and returns
// whether it destroys the killer: { destroy = "killer" }, or {} for nothing. Any other result, a
// script error or the deadline is logged (rate-limited) and counts as {}. It is read-only: the
// engine applies the result.
func (r *Runner) OnTriggerBattleDestroyed(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.BattleDestroyInfo) engine.BattleDestroyResult {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.BattleDestroyResult{}
	}
	var res engine.BattleDestroyResult
	err := r.call(s, hookTrap, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrap, cards.TriggerAllyBattleDestroyed, api, owner, card)
		setBattleDestroyEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, err := battleDestroyResult(L.Get(-1))
		res = v
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookTrap, err)
		return engine.BattleDestroyResult{}
	}
	return res
}

// CanTriggerChain runs an opp_effect trap's optional can_trigger gate for a chain link (RUL-018),
// with the same rules as CanTriggerSummon. ctx.event.link is the link being answered.
func (r *Runner) CanTriggerChain(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) bool {
	return r.canTriggerLink(cards.TriggerOppEffect, api, owner, card, ev)
}

// CanTriggerDrawChain runs an opp_draw_effect trap's optional can_trigger gate (EFX-086), as
// CanTriggerChain does with ctx.trigger "opp_draw_effect". The engine asks only for a link whose
// line draws or searches.
func (r *Runner) CanTriggerDrawChain(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) bool {
	return r.canTriggerLink(cards.TriggerOppDrawEffect, api, owner, card, ev)
}

// CanTriggerHand runs a Từ tay monster's optional can_trigger gate for a chain link (RUL-030), as
// CanTriggerChain does with ctx.trigger "from_hand".
func (r *Runner) CanTriggerHand(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) bool {
	return r.canTriggerLink(cards.TriggerFromHand, api, owner, card, ev)
}

// canTriggerLink runs the can_trigger gate of a card answering a chain link with trigger.
func (r *Runner) canTriggerLink(trigger string, api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) bool {
	return r.gateLink(trigger, true, api, owner, card, ev)
}

// gateLink runs the can_trigger gate of a card answering a window with trigger; noHook is the
// answer when the script defines no can_trigger.
func (r *Runner) gateLink(trigger string, noHook bool, api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return noHook
	}
	open := false
	err := r.call(s, hookTrapGate, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrapGate, trigger, api, owner, card)
		setLinkEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, ok := L.Get(-1).(lua.LBool)
		if !ok {
			return fmt.Errorf("must return a boolean, got %s", L.Get(-1).String())
		}
		open = bool(v)
		return nil
	})
	if errors.Is(err, errNoHook) {
		return noHook
	}
	if err != nil {
		r.logLimitedErr(card, s, hookTrapGate, err)
		return false
	}
	return open
}

// OnTriggerChain runs an opp_effect trap's on_trigger hook and returns whether it negates the
// link: { negate = true }, or {} for nothing. Any other result, a script error or the deadline is
// logged (rate-limited) and counts as {}. It is read-only: the engine applies the result.
func (r *Runner) OnTriggerChain(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) engine.ChainTrapResult {
	return r.onTriggerLink(cards.TriggerOppEffect, api, owner, card, ev)
}

// OnTriggerDrawChain runs an opp_draw_effect trap's on_trigger hook (EFX-086), as OnTriggerChain
// does with ctx.trigger "opp_draw_effect": the same result shape and the same rules.
func (r *Runner) OnTriggerDrawChain(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) engine.ChainTrapResult {
	return r.onTriggerLink(cards.TriggerOppDrawEffect, api, owner, card, ev)
}

// OnTriggerHand runs a Từ tay monster's on_trigger hook once its link resolves (RUL-030), as
// OnTriggerChain does with ctx.trigger "from_hand": the same result shape and the same rules.
func (r *Runner) OnTriggerHand(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) engine.ChainTrapResult {
	return r.onTriggerLink(cards.TriggerFromHand, api, owner, card, ev)
}

// onTriggerLink runs the on_trigger hook of a card answering a chain link with trigger.
func (r *Runner) onTriggerLink(trigger string, api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) engine.ChainTrapResult {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.ChainTrapResult{}
	}
	var res engine.ChainTrapResult
	err := r.call(s, hookTrap, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrap, trigger, api, owner, card)
		setLinkEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, err := chainTrapResult(L.Get(-1), trigger == cards.TriggerFromHand)
		res = v
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookTrap, err)
		return engine.ChainTrapResult{}
	}
	return res
}

// thirdSummonTrigger is the trigger a card answers the third-summon window with (EFX-078): a
// trap's opp_third_summon, a hand monster's from_hand. card.Type decides, because the engine offers
// the window only to traps (opp_third_summon) and monsters (from_hand).
func thirdSummonTrigger(card engine.Card) string {
	if card.Type == engine.CardTypeTrap {
		return cards.TriggerOppThirdSummon
	}
	return cards.TriggerFromHand
}

// CanTriggerThirdSummon runs the can_trigger gate of a hand monster (from_hand) or a set
// opp_third_summon trap for the third-summon window (EFX-078), with the same rules as
// CanTriggerSummon, except that a from_hand card without can_trigger is closed: a hand card answers
// this window only through an explicit gate, so the RUL-030 hand traps stay out of it. ctx.event is
// { kind = "third_summon", count = n }.
func (r *Runner) CanTriggerThirdSummon(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) bool {
	trigger := thirdSummonTrigger(card)
	return r.gateLink(trigger, trigger == cards.TriggerOppThirdSummon, api, owner, card, ev)
}

// OnTriggerThirdSummon runs the on_trigger hook of a card answering the third-summon window once its
// link resolves (EFX-078) and returns its result (thirdSummonResult): sacrifice_board on both
// kinds, summon_self and opp_token on a hand monster, destroy_summoned on a trap. opp_token must be
// a declared token id; the engine gets that token built from its data (printing following the
// card's). A key the card's kind may not return, any other result, a script error or the deadline
// is logged with the card id (rate-limited) and returned as the error: nothing applies. It is
// read-only: the engine applies the result.
func (r *Runner) OnTriggerThirdSummon(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, ev engine.LinkInfo) (engine.ThirdSummonResult, error) {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.ThirdSummonResult{}, nil
	}
	trigger := thirdSummonTrigger(card)
	var res engine.ThirdSummonResult
	err := r.call(s, hookTrap, 1, func(L *lua.LState) []lua.LValue {
		ctx := newCtx(L, r.lib(), hookTrap, trigger, api, owner, card)
		setLinkEvent(L, ctx, ev)
		return []lua.LValue{ctx}
	}, func(L *lua.LState) error {
		v, err := thirdSummonResult(L.Get(-1), trigger == cards.TriggerFromHand)
		if err == nil && v.OppToken != "" {
			def, known := r.tokens[v.OppToken]
			if !known {
				return fmt.Errorf("opp_token %q is not a declared token id", v.OppToken)
			}
			v.OppTokenCard = tokenCard(def, card.Printing)
		}
		res = v
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookTrap, err)
		return engine.ThirdSummonResult{}, err
	}
	return res, nil
}

var _ engine.ChainTrapEffects = (*Runner)(nil)
var _ engine.DrawChainTrapEffects = (*Runner)(nil)
var _ engine.HandTrapEffects = (*Runner)(nil)
var _ engine.ThirdSummonEffects = (*Runner)(nil)
var _ engine.TrapEffects = (*Runner)(nil)
var _ engine.SummonTrapEffects = (*Runner)(nil)
var _ engine.SummonEffects = (*Runner)(nil)

// OnHeal runs the card's on_heal hook after its owner gained amount HP (engine.HealEffects),
// with the same rules as OnDestroyed. amount is the hook's second argument, an integer. Only
// damage acts there; the other acting calls raise, so a heal cannot set off another heal.
func (r *Runner) OnHeal(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, amount int) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookHeal, r.call(s, hookHeal, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookHeal, cards.TriggerHeal, api, owner, card), lua.LNumber(amount)}
	}, nil))
}

var _ engine.HealEffects = (*Runner)(nil)

// OnEquipDestroyed runs an equip's on_equip_destroyed hook when its monster was destroyed
// (engine.EquipEffects, EFX-048). The ctx is built as for on_destroyed (hook name on_destroyed,
// trigger equip_destroyed), so the hook may do exactly what a Bị phá hook may: offer, draw,
// summon_token, heal, damage and the getters.
func (r *Runner) OnEquipDestroyed(api engine.EffectAPI, owner engine.PlayerID, equip engine.Card) {
	s, ok := r.script(equip.ID)
	if !ok {
		return
	}
	r.logErr(equip, s, hookEquipDestroyed, r.call(s, hookEquipDestroyed, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookDestroyed, cards.TriggerEquipDestroyed, api, owner, equip)}
	}, nil))
}

var _ engine.EquipEffects = (*Runner)(nil)

// OnLeave runs the card's on_leave hook (Rời sân, engine.LeaveEffects, RUL-021). The ctx is built as
// for on_destroyed (trigger leave), so the hook may draw, summon_token, heal, damage and read; it
// may not offer. owner is the card's owner.
func (r *Runner) OnLeave(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookLeave, r.call(s, hookLeave, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookDestroyed, cards.TriggerLeave, api, owner, card)}
	}, nil))
}

var _ engine.LeaveEffects = (*Runner)(nil)

// OnEquipAttached runs an equip's on_attached hook once its cast resolved onto its monster
// (engine.EquipAttachEffects, EFX-061). The ctx is built as for on_destroyed (trigger
// equip_attached), so the hook may offer, draw, summon_card (short form), summon_token, heal and
// damage; ctx.equipped() names the monster.
func (r *Runner) OnEquipAttached(api engine.EffectAPI, owner engine.PlayerID, equip engine.Card) {
	s, ok := r.script(equip.ID)
	if !ok {
		return
	}
	r.logErr(equip, s, hookEquipAttached, r.call(s, hookEquipAttached, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookDestroyed, cards.TriggerEquipAttached, api, owner, equip)}
	}, nil))
}

var _ engine.EquipAttachEffects = (*Runner)(nil)

// OnActivate runs the card's on_activate hook, with the same rules as OnDestroyed. trigger is
// per_turn or from_graveyard; add_atk is allowed only for per_turn (the source is on the field).
func (r *Runner) OnActivate(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, trigger string) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookActivate, r.call(s, hookActivate, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookActivate, trigger, api, owner, card)}
	}, nil))
}

// OnCast runs the spell's on_cast hook, with the same rules as OnDestroyed. It may draw, offer,
// summon tokens and heal.
func (r *Runner) OnCast(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookCast, r.call(s, hookCast, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookCast, cards.TriggerCast, api, owner, card)}
	}, nil))
}

// Cost runs the card's cost hook for the trigger that started an activation or a cast
// (engine.CostEffects, RUL-018). True when the script has no cost, or it ran and did not return
// false; false on a script error, the budget or an explicit `return false`, which stops the link
// (a plain false is no error and logs nothing). Only pay_hp, sacrifice_self, end_attacks and
// skip_battle act there, plus the read-only getters.
func (r *Runner) Cost(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, trigger string) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return true
	}
	proceed := true
	err := r.call(s, hookCost, 1, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookCost, trigger, api, owner, card)}
	}, func(L *lua.LState) error {
		if v, isBool := L.Get(-1).(lua.LBool); isBool && !bool(v) {
			proceed = false
		}
		return nil
	})
	if errors.Is(err, errNoHook) {
		return true
	}
	if err != nil {
		r.logErr(card, s, hookCost, err)
		return false
	}
	return proceed
}

var _ engine.CostEffects = (*Runner)(nil)

// OnZoneTurnStart runs a continuous spell's on_turn_start (EFX-062, Lua API v45). The engine's api
// carries the zone, so the sandbox gives the hook the zone calls (counters, ctx.zone, damage up
// to 99) in place of the unit ones.
func (r *Runner) OnZoneTurnStart(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, _ int) {
	r.OnTurnStart(api, owner, card)
}

// OnZoneTurnEnd runs a continuous spell's on_turn_end, as OnZoneTurnStart.
func (r *Runner) OnZoneTurnEnd(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, _ int) {
	r.OnTurnEnd(api, owner, card)
}

// OnZoneActivate runs a continuous spell's on_activate for its per_turn effect (activate:zone:<n>).
func (r *Runner) OnZoneActivate(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, _ int) {
	r.OnActivate(api, owner, card, cards.TriggerPerTurn)
}

// CanActivateZone runs a continuous spell's can_activate gate, with CanActivate's rules (no gate =
// open; an error or a non-boolean counts as false).
func (r *Runner) CanActivateZone(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, _ int) bool {
	return r.CanActivate(api, owner, card)
}

var _ engine.ZoneEffects = (*Runner)(nil)

// CanCast runs the spell's can_cast hook, the gate of its cast (engine.CastGate); a spell
// without one may always be cast. The hook must return a boolean; any other result, a script
// error or the deadline is logged with the card id (rate-limited, since the engine asks on
// every list of legal actions) and counts as false. It is read-only: only counts work there.
func (r *Runner) CanCast(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return true
	}
	open := false
	err := r.call(s, hookCastGate, 1, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookCastGate, cards.TriggerCast, api, owner, card)}
	}, func(L *lua.LState) error {
		v, ok := L.Get(-1).(lua.LBool)
		if !ok {
			return fmt.Errorf("must return a boolean, got %s", L.Get(-1).String())
		}
		open = bool(v)
		return nil
	})
	if errors.Is(err, errNoHook) {
		return true
	}
	if err != nil {
		r.logLimitedErr(card, s, hookCastGate, err)
		return false
	}
	return open
}

// OnField runs the card's on_field hook and returns the unit's Trên sân ATK bonuses. The hook
// returns an integer from 0 to engine.MaxATK (its own bonus) or a table { self = n, others = m }
// with both integers in that range (others go to every other unit on the owner's field), or since
// Lua API v40 (EFX-056) a table with a grants list of 1-4 targeted { to, atk, undying } gifts to
// matching other units, beside optional self / others; any other result, a script error or the
// deadline is logged with the card id and counts as 0. It
// is read-only: draw, offer, summon_token, summon_card and add_atk raise there.
func (r *Runner) OnField(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) engine.FieldBonus {
	s, ok := r.script(card.ID)
	if !ok {
		return engine.FieldBonus{}
	}
	var bonus engine.FieldBonus
	err := r.call(s, hookField, 1, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookField, cards.TriggerOnField, api, owner, card)}
	}, func(L *lua.LState) error {
		b, err := fieldResult(L.Get(-1))
		bonus = b
		return err
	})
	if err != nil {
		r.logLimitedErr(card, s, hookField, err)
		return engine.FieldBonus{}
	}
	return bonus
}

// CanActivate runs the card's can_activate hook, the gate of its per_turn activation; a card
// without one may always activate. The hook must return a boolean; any other result, a script
// error or the deadline is logged with the card id (rate-limited like on_field, since the
// engine asks on every list of legal actions) and counts as false. It is read-only: only
// counter works there.
func (r *Runner) CanActivate(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) bool {
	s, ok := r.script(card.ID)
	if !ok {
		return true
	}
	open := false
	err := r.call(s, hookGate, 1, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookGate, cards.TriggerPerTurn, api, owner, card)}
	}, func(L *lua.LState) error {
		v, ok := L.Get(-1).(lua.LBool)
		if !ok {
			return fmt.Errorf("must return a boolean, got %s", L.Get(-1).String())
		}
		open = bool(v)
		return nil
	})
	if errors.Is(err, errNoHook) {
		return true
	}
	if err != nil {
		r.logLimitedErr(card, s, hookGate, err)
		return false
	}
	return open
}

// ChoiceOptions runs choice_options when the card's offered decision opens. A script
// error, the deadline, a missing hook or an invalid option list is logged with the card
// id and returns no options, so the engine drops the offer. An empty list drops it
// silently: nothing to choose from is a normal outcome (say, no empty slot).
func (r *Runner) ChoiceOptions(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, trigger string) []engine.ChoiceOption {
	s, ok := r.script(card.ID)
	if !ok {
		return nil
	}
	var opts []engine.ChoiceOption
	err := r.call(s, hookOptions, 1, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookOptions, trigger, api, owner, card)}
	}, func(L *lua.LState) error {
		var err error
		opts, err = readOptions(L.Get(-1))
		return err
	})
	if errors.Is(err, errNoHook) {
		err = fmt.Errorf("offered a decision but defines no %s", hookOptions)
	}
	if err == nil && len(opts) > 0 {
		err = engine.ValidateOptions(opts)
		if err == nil {
			err = r.checkOptionCards(opts)
		}
	}
	if err != nil {
		r.logErr(card, s, hookOptions, err)
		return nil
	}
	return opts
}

// checkOptionCards refuses an option whose card is not a known card or token id, so the UI
// is never asked to show a face that does not exist. A Runner without a known set skips it.
func (r *Runner) checkOptionCards(opts []engine.ChoiceOption) error {
	if r.known == nil {
		return nil
	}
	for _, o := range opts {
		if o.Card != "" && !r.known[o.Card] {
			return fmt.Errorf("option %q: card %q is not a known card or token", o.ID, o.Card)
		}
	}
	return nil
}

// OnChoice runs on_choice with the chosen id. A script error or the deadline stops it;
// actions it already took stand, the error is logged with the card id, and the engine
// closes the decision either way.
func (r *Runner) OnChoice(api engine.EffectAPI, owner engine.PlayerID, card engine.Card, trigger, id string) {
	s, ok := r.script(card.ID)
	if !ok {
		return
	}
	r.logErr(card, s, hookChoice, r.call(s, hookChoice, 0, func(L *lua.LState) []lua.LValue {
		return []lua.LValue{newCtx(L, r.lib(), hookChoice, trigger, api, owner, card), lua.LString(id)}
	}, nil))
}

// script returns cardID's script. A nil Runner has none.
func (r *Runner) script(cardID string) (script, bool) {
	if r == nil {
		return script{}, false
	}
	s, ok := r.scripts[cardID]
	return s, ok
}

func (r *Runner) logErr(card engine.Card, s script, hook string, err error) {
	if err != nil && !errors.Is(err, errNoHook) {
		r.logf("effects: card %q (%s) %s: %v", card.ID, s.name, hook, err)
	}
}

// errNoHook is returned by call when the script does not define the hook.
var errNoHook = errors.New("hook not defined")

// call runs s's top level, then its hook with the arguments from mkArgs, in one fresh
// state under one deadline. read, if set, reads the hook's nret results before the state
// closes. A script without the hook returns errNoHook.
func (r *Runner) call(s script, hook string, nret int, mkArgs func(*lua.LState) []lua.LValue, read func(*lua.LState) error) (err error) {
	defer func() {
		if rec := recover(); rec != nil { // never let a script take the server down
			err = fmt.Errorf("panic: %v", rec)
		}
	}()
	L, cancel := start(s.proto)
	defer cancel()
	if err := L.PCall(0, 0, nil); err != nil {
		return err
	}
	fn, ok := L.GetGlobal(hook).(*lua.LFunction)
	if !ok {
		return errNoHook
	}
	L.Push(fn)
	args := mkArgs(L)
	for _, a := range args {
		L.Push(a)
	}
	if err := L.PCall(len(args), nret, nil); err != nil {
		return err
	}
	if read != nil {
		return read(L)
	}
	return nil
}

// readOptions converts choice_options' result, an array of {id = string, label = string},
// (plus a required label_en and an optional card = string) into options. The engine's rules on ids and labels are checked by the caller.
func readOptions(v lua.LValue) ([]engine.ChoiceOption, error) {
	t, ok := v.(*lua.LTable)
	if !ok {
		return nil, fmt.Errorf("must return an array of {id, label}, got %s", v.Type().String())
	}
	n := t.Len()
	if n > maxReadOptions {
		return nil, fmt.Errorf("%d options, at most %d", n, maxReadOptions)
	}
	opts := make([]engine.ChoiceOption, 0, n)
	for i := 1; i <= n; i++ {
		e, ok := t.RawGetInt(i).(*lua.LTable)
		if !ok {
			return nil, fmt.Errorf("option %d must be a table {id, label}, got %s", i, t.RawGetInt(i).Type().String())
		}
		id, okID := e.RawGetString("id").(lua.LString)
		label, okLabel := e.RawGetString("label").(lua.LString)
		if !okID || !okLabel {
			return nil, fmt.Errorf("option %d: id and label must be strings", i)
		}
		option := engine.ChoiceOption{ID: string(id), Label: string(label)}
		// label_en is the English twin the agent seat reads (AGT-016); a script that omits it is an error.
		labelEN, okEN := e.RawGetString("label_en").(lua.LString)
		if !okEN || labelEN == "" {
			return nil, fmt.Errorf("option %d: label_en must be a non-empty string", i)
		}
		option.LabelEN = string(labelEN)
		if cv := e.RawGetString("card"); cv != lua.LNil {
			card, okCard := cv.(lua.LString)
			if !okCard {
				return nil, fmt.Errorf("option %d: card must be a string, got %s", i, cv.Type().String())
			}
			option.Card = string(card)
		}
		opts = append(opts, option)
	}
	return opts, nil
}

// tokenPrintings maps a source card's printing to the look its token takes. A printing
// not listed (an unknown one) falls back to normal, like a token without the mapped look.
var tokenPrintings = map[string]string{
	"manga":     "manga",
	"colorless": "colorless",
	"fullart":   "fullart",
	"foil":      "normal",
	"normal":    "normal",
}

// tokenCard builds the card summon_token places: name and stats from the token data, and
// the printing that follows the source card's, or normal when the token lacks it.
func tokenCard(t cards.Token, sourcePrinting string) engine.Card {
	want, ok := tokenPrintings[sourcePrinting]
	if !ok {
		want = "normal"
	}
	if !slices.ContainsFunc(t.Printings, func(p cards.Printing) bool { return p.Style == want }) {
		want = "normal"
	}
	return engine.Card{ID: t.ID, Name: t.Name, ATK: t.ATK, DEF: t.DEF, Printing: want, Hatch: t.Hatch}
}

// SetCards gives the Runner the card pool ctx.create_card copies from (EFX-065). Without it
// create_card refuses every id.
func (r *Runner) SetCards(pool map[string]engine.Card) { r.cards = pool }

// library is what a ctx may hand to the engine by id: tokens for summon_token, pool cards for
// create_card.
type library struct {
	tokens map[string]cards.Token
	cards  map[string]engine.Card
}

func (r *Runner) lib() library { return library{tokens: r.tokens, cards: r.cards} }
