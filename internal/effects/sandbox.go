package effects

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	lua "github.com/yuin/gopher-lua"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// The sandbox guards against accidents, not a malicious script author: see "Card effects
// run in a Lua sandbox" in CLAUDE.md. Widening it (a library, a global, the host API)
// needs an owner decision.
//
// Lua API v8: v7 plus ctx.heal(n) (acting hooks only, capped at the Ruleset's StartHP) and the
// read-only ctx.max_hp().
//
// Lua API v9: v8 plus ctx.summon_self(slot, stance): a from_graveyard effect moves exactly the
// activated graveyard card to the field (Triệu hồi ĐB rules), only in on_activate or in on_choice
// of a decision that activation offered.
//
// Lua API v10: v9 plus ctx.sacrifice(slot): sacrifices another own unit and returns its printed
// DEF, only in on_choice of a per_turn decision; and the read-only ctx.own_field(), only in
// choice_options, on_choice and can_activate.
//
// Lua API v11: v10 plus ctx.damage(n) (the opponent loses n HP, 1-9, acting hooks only),
// ctx.end_attacks() (per_turn on_activate only: the unit cannot attack this turn) and
// ctx.attacked also readable in can_activate.
//
// Lua API v12: v11 plus spells (RUL-011): the on_cast / can_cast hooks, ctx.hand_cards{} with no
// filter, ctx.discard(id) (on_choice of a cast decision only) and ctx.hand_count().
//
// Lua API v13: v12 plus ctx.spell_cards() (read-only, every hook: an array of
// {player, zone, id, name} for the Phép/Bẫy and environment cards on both fields) and
// ctx.destroy_spell(player, zone) (on_choice of a cast decision only; zone "0"-"2" or "env").
//
// Lua API v14: v13 plus a faction field on every ctx.own_field() entry (the unit's card faction
// id, "" for a card without one and always for a token).
//
// Lua API v15: v14 plus the read-only ctx.max_field() (every hook, can_activate included): the
// number of field slots per side, Ruleset.MaxField.
//
// Lua API v16: v15 plus ctx.pay_hp(n) in on_cast, ctx.add_counter(kind, slot) (on_choice of a cast
// decision only: an own unit, tokens included) and ctx.own_field() in can_cast.
//
// Lua API v17: v16 plus traps (RUL-012): the read-only can_trigger / on_trigger hooks, ctx.event (only
// there: the declared attack), a face_down flag on every ctx.spell_cards() entry (a set trap has a
// blank id and name for both sides) and on_trigger's result { attacker_atk = -9..0 }.
//
// Lua API v18: v17 plus ctx.destroy_spell(player, zone) in on_choice of a per_turn decision too
// (an environment's activation runs per_turn with no source unit, so unit-bound calls refuse),
// and ctx.sacrifice(slot) in such a decision: with no source unit there is no own slot to exclude.
//
// Lua API v19: v18 plus the on_summoned hook (EFX-039, trigger summoned = Khi được Triệu hồi thường):
// it may offer, draw, summon_token, heal and damage and use the read-only getters; add_atk,
// add_counter, pay_hp, sacrifice, sacrifice_self, summon_card and summon_self raise there.
// Lua API v20: v19 plus the on_heal(ctx, amount) hook (trigger heal, monsters only): it runs after
// the owner gained amount HP; only ctx.damage acts there, the getters answer (free_slots too,
// read-only and public), and every other acting call raises (heal included, so a heal never
// sets off another).
// Lua API v21: v20 plus ctx.opp_field() (EFX-038; the opponent's field units, public, in the same
// hooks as own_field), an attack_locked flag on every own_field / opp_field entry, and
// ctx.lock_attack(slot) (EFX-046; on_choice of a cast decision only): the opponent's unit in slot
// cannot attack until the end of its owner's next turn.
// Lua API v22: v21 plus the read-only ctx.grave_cards{ name | contains | faction } (EFX-049; every
// hook, can_cast included, since the graveyard is public): the monsters in the owner's own
// graveyard that match, one {id, name} per distinct id, oldest first.
// Lua API v23: v22 plus the opp_summon trap trigger (EFX-033): can_trigger / on_trigger with
// ctx.event = { summoned = {slot, id, name, faction, atk} }, on_trigger returning
// { summoned = "return" | "destroy" } or {}; and ctx.own_field() / ctx.opp_field() in both trap hooks.
// Lua API v24: v23 plus redirect = {slots} in an attacked trap's on_trigger result (EFX-035): the
// owner's slots the attack may move to; the engine filters them and asks when several remain.
// Lua API v25: v24 plus ctx.grant_extra_attack(slot) in on_choice of a cast decision (EFX-035): one
// own unit (tokens included) may attack once more this turn.
// Lua API v26: v25 plus the equip trigger equip_destroyed (EFX-048, Khi quái được gắn bị phá):
// on_equip_destroyed(ctx) runs when an equip's monster is destroyed, with on_destroyed's permissions
// (offer, draw, summon_token, heal, damage, the getters) and no source unit.

// Lua API v27: v26 plus two keys of an attacked trap's on_trigger result (EFX-034): cancel = true
// cancels the attack (it counts as made, nothing of it runs) and attacker_stance = "defense",
// only with cancel, sends the attacker to Phòng thủ. A cancel takes no attacker_atk and no redirect.
// Lua API v28: the on_turn_start hook (EFX-050).
// Lua API v29: v28 plus ctx.sacrifice_self() in on_activate as per_turn (EFX-055, Wandering
// Scholar): the activating field unit sacrifices itself directly, once, with no decision.
// Lua API v30: v29 plus ctx.destroy_all_monsters() in on_cast (EFX-055, Cataclysm: every unit on
// both fields, the caster's side first, by effect, so an Arcane Ward unit stays) and an
// effect_immune flag on every own_field / opp_field entry.
// Lua API v31: v30 plus ctx.deck_cards{kind = "monster" | "environment"} (can_cast and private
// choice hooks; the owner's deck, distinct ids sorted by name), ctx.mill(id) and ctx.search(id)
// (on_choice of a cast decision; EFX-055 Grave Calling and Wayfinding).
// Lua API v32: v31 plus the read-only ctx.phase() (every hook, can_cast included: the current phase
// id such as "main1"), ctx.skip_battle() (on_cast only: no Battle phase for the rest of the turn),
// ctx.pay_hp(n) also in on_choice of a cast decision, and ctx.grave_cards{} with an empty table
// listing every monster in the graveyard; each grave_cards entry also carries no_special_summon
// (EFX-055 card 6, Blood Resurrection).
// Lua API v33: v32 plus ctx.deck_count() (read-only, every hook, can_cast included: the owner's deck
// size), ctx.reveal_top(n) (on_cast only, n 1-5 and at most the deck: the owner's top n cards shown
// to both players, in place), ctx.revealed() (the choice hooks of a decision of the revealing card: a
// fresh array of {pos, id, name}, nil elsewhere) and ctx.take_revealed(pos) (on_choice of a cast
// decision, once per reveal: that card to a random position of the hand; nothing after game over).
// The reveal ends, with a shuffle of the whole deck, once no decision of the revealing card is left (EFX-055 card 11, Fortune Reading).
// Lua API v34: v33 plus ctx.own_field() / ctx.opp_field() in on_cast (CRD-015, Hung King's Offering reads its
// own field; both fields are public).
// Lua API v35: v34 plus the short forms summon_card(zone, id [, {stance}]), summon_self([{stance}]) and
// summon_token(player, {id} [, {stance}]) (WEB-023): the engine asks the owner for the slot, then the
// stance unless given, in public steps with no skip; they work where an offer may open.

// Lua API v36: v35 plus the opp_effect trap trigger (RUL-018): can_trigger / on_trigger with
// ctx.event.link = {kind, trigger, controller, card = {id, name, type, faction}}, on_trigger returning
// { negate = true } or {}; and the optional cost(ctx) hook (chain costs).

// Lua API v37 (EFX-059): v36 plus ctx.add_def(n) (kill, per_turn and turn_start, as add_atk, which is
// now also allowed in turn_start), the read-only ctx.bonus() = {atk, def} (the source unit's stored
// gains), ctx.boost(slot, {atk, def, lasts = "turn" | "opp_turn"}) and ctx.set_stance(slot, "defense")
// (on_choice of a cast decision only), an equipped flag on every own_field / opp_field entry, and
// target_def = 1..9 in an attacked trap's on_trigger result.

// Lua API v38 (EFX-064): v37 plus the trap trigger ally_battle_destroyed (can_trigger / on_trigger,
// read-only like the other trap hooks) with ctx.event = { destroyed = {slot, id, name, faction},
// killer = {slot, id, name, faction, atk} } and an on_trigger result of { destroy = "killer" } or {};
// destroy = "attacker" in an attacked trap's result (alone or with cancel; invalid with a
// non-empty redirect, a non-zero attacker_atk or a target_def); and the boolean
// ctx.event.attacker.flying in attacked hooks.

// Lua API v41 (option card face): v39 plus a choice_options entry may carry card = <card or token
// id>, the card the option names, so the UI can show it; the id must be a loaded card or token.

// Lua API v42 (EFX-060, EFX-073, Thu hồi to hand or deck): v41 plus ctx.recall(player, slot, to) in
// on_choice of a per_turn or cast decision only (the unit in that slot returns to its owner's "hand"
// or "deck", by the engine's Thu hồi rules: no destroy, equips detach), and two keys of an attacked
// trap's on_trigger result: attacker = "hand" | "deck" (Thu hồi of the attacking unit; invalid with
// cancel, a non-empty redirect, a non-zero attacker_atk, target_def, destroy or ward) and
// draw = 1..2 (the trap's owner draws; valid alone or with any valid result).

// Lua API v43 (English option labels, AGT-016): v42 plus every choice_options entry must carry label_en,
// the English twin of label for the agent seat; same rules as label (1-60 characters). A missing or empty
// label_en is a script error, like a missing label.

// Lua API v44 (EFX-071): v43 plus an environment may define on_turn_start (trigger turn_start, its
// owner's turn start) and on_opp_turn_start (trigger opp_turn_start, the opponent's turn start, a
// ctx built as on_turn_start's). Both have Đầu lượt's powers; with no unit, add_atk, add_def and
// the one-argument add_counter raise.

// Lua API v45 (EFX-062, spell zone hooks): v44 plus a continuous spell's on_turn_start /
// on_turn_end / on_activate (per_turn) / can_activate / cost / choice hooks, run with no source unit
// and ctx.zone (its 0-based zone; nil in every other hook). There ctx.counter(kind) reads (every zone hook, gates
// included) and ctx.add_counter(kind) adds 1 (up to the kind's max) on the zone itself (not in the
// gates or cost); ctx.use_counter(kind) removes 1 and returns false at 0 (on_activate, on_choice and cost of
// per_turn only); ctx.set_counter(kind, n) sets it to 0..max (on_activate and on_choice of per_turn
// only); ctx.damage(n) takes n up to 99; ctx.heal(n) as elsewhere. Zone kinds (bolt, elixir) only on
// a zone, unit kinds (growth, good, evil) only on a unit: the other is a script error.
// ctx.add_spell_counter(name, kind) adds 1 to the owner's continuous spell of that exact English
// name and returns whether it did (on_activate of a monster's per_turn only);
// ctx.spell_counter(name, kind) reads it (0 when absent) in every hook, gates included.
// ctx.own_field() / ctx.opp_field() (public, read-only) also answer in every on_activate (owner
// decision 2026-12-01: a monster's per_turn / from_graveyard, an environment's and a spell zone's).
// ctx.boost also works in on_choice of a per_turn decision.

// Lua API v46 (EFX-065): v45 plus ctx.create_card(id), in every hook where draw is allowed: a
// Created copy of the pool card id (never a token) lands at a random position of the owner's hand
// (a public create event, hand_idx owner-only); a created card vanishes wherever it would reach
// the graveyard or a deck. Returns the hand index.

// Lua API v47 (EFX-070): v46 plus three keys of an attacked trap's on_trigger result: token = "<token
// id>" (a declared token; the owner places it after the result, through the engine placement steps),
// lock_attacker = true (the attacker is locked through the end of its owner's next turn; invalid with
// attacker or destroy) and summon = { id = "<card id>" } (a known non-token monster the owner Triệu hồi
// ĐB from hand or deck, then the attack moves onto it; invalid with cancel, a non-empty redirect,
// attacker, destroy or ward); an opp_summon trap's summoned also takes "sleep". ctx.has_card answers
// in a trap's can_trigger (the owner's own zones); elsewhere its restriction is unchanged. Any invalid
// result counts as {} and is logged.

// Lua API v72 (EFX-092): v71 plus ctx.grave_to_hand(id): an own graveyard card (any non-token, non-Created
// kind; the oldest copy, the newest in on_ally_destroyed) to a random hand position, public like a search
// (the opponent sees the card, only the owner keeps the hand index). Allowed in on_choice of a cast,
// destroyed, graveyard, summoned or per_turn decision, in an instant's on_cast, and in a continuous
// spell's on_ally_destroyed. ctx.grave_cards{kind = "monster"|"spell"|"trap"|"card"} filters the
// graveyard by kind beside at most one of name, contains or faction (the filter applies to cards of
// that kind, spells and traps included); no kind still lists monsters only, and an unknown or
// non-string kind is a script error. Each grave_cards entry carries count, the copies of that id. ctx.grave_to_deck is also allowed in
// on_choice of a cast decision. In on_ally_destroyed ctx.event.destroyed.owner (0 or 1) is the player
// whose unit was destroyed.

// Lua API v71 (EFX-093): v70 plus ctx.sacrifice(slot) in on_choice of a cast (every own unit, as an
// environment's decision: a cast has no source unit) and ctx.has_card(zone, id) in can_cast (the
// owner's own hand or deck; only the owner sees its legal list, as deck_cards). Card data
// special_by_tag (beside no_special_summon) lets a summon_card run by a card with that tag Triệu hồi
// ĐB the monster; every other special summon still refuses it. Oath of Two Blades.

// Lua API v70 (EFX-086): v69 plus the trap trigger opp_draw_effect (Khi đối thủ kích hoạt hiệu ứng
// rút bài hoặc tìm bài): a set trap answers an opponent's chain link only when that link's effect line carries
// the card-data label draws: true. can_trigger (optional) and on_trigger (required) are an opp_effect
// trap's, read-only, with ctx.trigger "opp_draw_effect" and the same ctx.event = { link = ... }; the
// result takes the opp_effect keys. Plus opp_mill = 1..5 in every chain result (opp_effect,
// opp_draw_effect, from_hand): the top cards of the trap owner's opponent's deck go to their
// graveyard before the answered link resolves (a short deck mills what it holds). Bottomless Well.

// Lua API v69 (EFX-078, EFX-079): v68 plus the trap trigger opp_third_summon (Khi đối thủ Triệu hồi
// lá thứ 3): a set trap answering the third-summon window, which opens for the non-turn player once
// per turn when the turn player lands their third unit of the turn. A from_hand monster answers the
// same window with its own hooks. In that window can_trigger (optional, read-only) and on_trigger
// (required, read-only) run with ctx.trigger "opp_third_summon" (trap) or "from_hand" (hand) and
// ctx.event = { kind = "third_summon", count = n } (n the turn player's summon count, no link); the
// RUL-030 chain-window event gains kind = "chain", nothing else in it changes. on_trigger returns
// engine-applied keys: sacrifice_board = true (both kinds: every unit on both fields is sacrificed,
// owner's first), summon_self = true and opp_token = "<token id>" (hand only: the card from its
// owner's graveyard to its owner's field; one declared token on the opponent's field), or
// destroy_summoned = true (trap only: every unit the turn player controls summoned this turn is
// destroyed). A key of the other kind, an unknown token id, an unknown key or a wrong type is a
// script error for that effect, logged with the card id: nothing applies. The four keys are errors
// in a chain-window result.

// Lua API v68 (EFX-089): v67 with ctx.damage and ctx.lose_hp returning the total HP the victim lost,
// every Nightmare Room extra that followed the base included (0 when a ward stopped the base).

// Lua API v67 (EFX-081): v66 plus ctx.offer{ decider = "opponent" }: a public step the opponent of
// the card's owner answers; choice_options and on_choice still run for the owner (Scales of Fate).

// Lua API v66 (EFX-091): v65 plus damage = 1..9 in an ally_battle_destroyed trap's result (alone or with
// destroy = "killer"): effect damage to the trap owner's opponent. Backfire.

// Lua API v65 (EFX-084): v64 plus ctx.mill_opp(n), n 1-5, in the acting hooks: the top n cards of the
// opponent's deck to their graveyard (public mill events, Xuống mộ fires, a short deck mills what it holds); and
// a continuous spell may list opp_turn_start (Đầu lượt của đối thủ). Bookworm, Hungry Ghost, Whirlpool.

// Lua API v64 (RUL-030): v63 plus the monster trigger from_hand (Từ tay): a monster in its owner's
// hand answers an opponent's chain link. can_trigger (optional, read-only) and on_trigger (required)
// run with ctx.trigger "from_hand" and ctx.event = { link = ... }, as an opp_effect trap's; on_trigger
// returns an opp_effect trap's result ({ negate = true }, ward, opp_draw). The card goes to the
// graveyard as the cost, at most one per player per turn. Monsters only: elsewhere a load error.
// A from_hand result may also return deck_lock = true (the opponent adds no card from the deck to
// the hand by an effect for the rest of the turn; a public deck_lock event) and summon_draw = 1 or 2
// (for the rest of the turn the owner draws 1 each time the opponent Special Summons, at most that
// many); both are errors on an opp_effect trap's result. Plus the continuous-spell trigger
// opp_special_summon (EFX-082, Khi đối thủ Triệu hồi ĐB) and its hook on_opp_special_summon(ctx),
// raised after each Special Summon by the owner's opponent, with on_turn_start's powers on the zone
// and ctx.event = { count, card = {id, name, faction}, opp_turn }. Also the read-only
// ctx.is_opp_turn() (true on the opponent of the owner's turn; every hook), for Night Owl's gate.

// Lua API v63 (EFX-080): v62 plus ctx.negate_opponent_monsters() in an instant spell's on_cast: every
// monster on the opponent's field is negated until the end of the turn, arrivals included, and the
// opponent takes no battle damage this turn (Royal Edict).

// Lua API v62 (EFX-087): v61 plus ctx.discard_hand(player) in an instant spell's on_cast: the whole hand of
// either seat to its graveyard, one public discard event per card, returns the count (Clean Slate).

// Lua API v61 (EFX-075): v60 plus ctx.heal_opponent(n), allowed where ctx.heal is: heals the owner's
// opponent through the same path (cap, that seat's heal_bonus, its Khi hồi máu triggers). Borrowed Luck.

// Lua API v60 (EFX-088): v59 plus ctx.damage(n) in an instant spell's on_cast (Fireball, Volcanic
// Burst); can_cast and cost still refuse it.

// Lua API v59 (EFX-077): v58 plus the monster trigger controller_turn_start (Đầu lượt của người điều
// khiển): on_controller_turn_start(ctx) runs at the turn start of the player whose field holds the
// monster, whoever owns it, with on_turn_start's powers, plus ctx.lose_hp(n) (1-9, only there): that
// controller loses n HP (not a cost; it can end the game).

// Lua API v58 (CRD-029): v57 plus ctx.destroy_spell(player, zone) in on_cast (owner, 2026-12-06), so
// Typhoon destroys every opponent Phép/Bẫy card when it resolves, with no confirm step.

// Lua API v57 (CRD-022): v56 plus, on an equip, the trigger kill (Tiêu diệt: on_kill runs for the
// equip's owner when the monster it is attached to destroys a monster in battle and survives; no
// source unit, ctx.equipped() names the killer; on_kill's powers, add_atk and add_counter fail with
// no unit), ctx.grant_extra_attack() in on_attached (the equipped unit gets one more attack), and
// equip data water_immune (a rising Mực nước never recalls the equipped unit).

// Lua API v56 (EFX-069): v55 plus a continuous spell's trigger ally_destroyed (Khi quái của bạn bị
// phá) and its hook on_ally_destroyed(ctx), run when a unit on the spell owner's field is destroyed
// (battle, effect, Tự huỷ; never a sacrifice, a recall or a save), after that unit's Bị phá / Xuống
// mộ. Its ctx is on_turn_end's on the zone (draw, summon_token, add_counter on the zone, heal,
// damage, getters; no offer) with ctx.event.destroyed = {slot, id, name, faction} (faction "" for a
// token). ctx.retire() (no argument, only there and, v73 EFX-094, in a zone's on_turn_start) sends the spell to its owner's graveyard with a
// public retire event and no destroy event; a second call is a script error. Zone counter kind
// tribulation (max 9).

// Lua API v55 (EFX-063): v54 plus an opp_summon trap's on_trigger may return { reveal_sets = true }
// (alone): every face-down card of the summoner stays visible to both seats until it leaves its zone,
// and still fires. ctx.spell_cards() names a face-down card that is visible (exposed or shown).

// Lua API v39 (turn wards): v38 plus a trap may list the two triggers attacked and opp_effect
// together; its one on_trigger (and optional can_trigger) serves both and ctx.trigger tells which.
// on_trigger may return ward = "destroy" (the owner's monsters are not destroyed for the rest of
// the turn) or "damage" (the owner takes no damage for the rest of the turn): for attacked alone or
// with attacker_atk (invalid with cancel, a non-empty redirect, target_def or destroy), and for
// opp_effect alone or with negate. Any other value or combination is logged and counts as {}.

// Lua API v40 (EFX-056): v39 plus targeted Trên sân grants. on_field may return
// { self = n, others = m, grants = { { to = T, atk = a, undying = u }, ... } }: 1-4 grants, T exactly
// one of name / faction / token = true / names (1-6 names, 1-40 characters each), atk 1..99 and
// undying 1..9 (at least one of them), no other key; self / others default to 0 beside grants, and
// { self } or { others } alone stays invalid. A grant reaches matching other units on the owner's
// field. ctx.count_own_field also takes { token = true } (tokens on the owner's field, either stance).
// Invalid anything counts as 0 and is logged.

// Lua API v48 (RUL-020): v47 plus the shared Mực nước (0..5, public, starts at 0). ctx.water_level()
// reads it in every hook, gates included. ctx.raise_water(n) / ctx.lower_water(n), n an integer
// 1..5, return the new level (clamped to 0..5) in every hook where draw is allowed (on_choice
// included) and raise a script error in the read-only hooks (gates, choice_options, on_field,
// on_attack, trap hooks, on_heal, cost). A real rise recalls every monster whose effective DEF is
// below the new level (the engine rule; a WaterImmune card stays). on_field may return
// { self_def = n } (0..99): DEF for the source unit only, alone or beside self / others (both
// or neither) or grants; it is read live and battle uses it.

// Lua API v54 (EFX-061): v53 plus the equip trigger equip_attached (Khi gắn): on_attached(ctx) runs once an
// equip's cast resolves onto its monster, with on_destroyed's permissions (offer, draw, summon_card
// short form, summon_token, heal, damage, the getters) and no source unit; a negated cast never runs it.
// ctx.equipped() answers { id, name, faction, slot } of the unit the equip is attached to, in on_attached and
// in the choice hooks of a decision it offered, and nil once that unit left and in every other hook.
// Monster cards gain summon_by_tag (a card table field beside no_special_summon) and one_per_field
// (summon_card refuses a monster whose owner's field already holds its id).

// Lua API v51 (EFX-058): v50 (RUL-022 ctx.merge, EFX-055 opp_draw) plus filtered deck reads and monster searches. ctx.deck_cards{...} takes
// kind (monster | environment | spell | trap | card; card = any non-token card, the default when only
// a filter is given) and at most one of name, contains (1-40 characters), faction (an engine.Factions
// id) or tag (an engine.Tags id); an empty table, an unknown key, two filters or a bad value is
// a script error. It answers in can_cast, can_activate and the choice hooks of a private decision;
// nil elsewhere. ctx.search(id) takes any non-token card from the owner's deck and is allowed in
// on_choice when ctx.trigger is cast, destroyed, graveyard, summoned or per_turn (a script error
// elsewhere); ctx.mill keeps its rules (monster, cast only).

// openLibs are the only libraries a script gets. os, io, package, debug, channel and
// coroutine are never opened.
var openLibs = []struct {
	name string
	fn   lua.LGFunction
}{
	{lua.BaseLibName, lua.OpenBase},
	{lua.TabLibName, lua.OpenTable},
	{lua.StringLibName, lua.OpenString},
	{lua.MathLibName, lua.OpenMath},
}

// removedGlobals are base functions that reach files, load code, expose the runtime or
// print to the server's stdout. _printregs is gopher-lua's register dump.
var removedGlobals = []string{
	"dofile", "loadfile", "load", "loadstring", "require", "module", "collectgarbage",
	"getfenv", "setfenv", "newproxy", "print", "_printregs",
}

// removedMath keeps randomness out, so a seed still replays a match exactly.
var removedMath = []string{"random", "randomseed"}

// maxDraw caps ctx.draw's n; the engine caps it too.
const maxDraw = 5

// maxATKGain caps one add_atk call.
const maxATKGain = 9

// maxDEFGain caps one add_def call and a trap's target_def.
const maxDEFGain = 9

// maxBoost caps each of a boost's atk and def.
const maxBoost = 9

// maxHPPayment caps one pay_hp call; the engine refuses anything not below the owner's HP.
const maxHPPayment = 99

// maxHeal caps the n argument of one heal call.
const maxHeal = 99

// offerTriggers are the effects that may offer a decision.
var offerTriggers = map[string]bool{
	cards.TriggerDestroyed: true, cards.TriggerGraveyard: true,
	cards.TriggerPerTurn: true, cards.TriggerFromGraveyard: true, cards.TriggerCast: true,
	cards.TriggerSummoned: true, cards.TriggerEquipDestroyed: true, cards.TriggerEquipAttached: true,
}

// maxZoneDamage caps ctx.damage(n) from a continuous spell's zone hook (EFX-062; 9 elsewhere).
const maxZoneDamage = 99

// maxSlot bounds the slot an integer check accepts; the engine checks the real range.
const maxSlot = 99

// newState returns a fresh state with only the sandbox libraries.
func newState() *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	for _, lib := range openLibs {
		L.Push(L.NewFunction(lib.fn))
		L.Push(lua.LString(lib.name))
		L.Call(1, 0)
	}
	for _, name := range removedGlobals {
		L.SetGlobal(name, lua.LNil)
	}
	mathLib := L.GetGlobal(lua.MathLibName).(*lua.LTable)
	for _, name := range removedMath {
		mathLib.RawSetString(name, lua.LNil)
	}
	return L
}

// newCtx builds the ctx handed to hook: the owner seat, a fresh copy of the card (writing
// to it changes nothing, since nothing reads it back) and the actions. Every action goes
// through api; the ones a hook may not use raise a script error. trigger is the effect the
// call runs for (for a choice hook, the effect that offered): it sets ctx.trigger and keys the
// permissions that depend on the effect rather than the hook.
func newCtx(L *lua.LState, lib library, hook, trigger string, api engine.EffectAPI, owner engine.PlayerID, card engine.Card) *lua.LTable {
	c := L.NewTable()
	c.RawSetString("id", lua.LString(card.ID))
	c.RawSetString("name", lua.LString(card.Name))
	c.RawSetString("atk", lua.LNumber(card.ATK))
	c.RawSetString("def", lua.LNumber(card.DEF))

	// shown is the hook named in refusals: an equip's on_equip_destroyed runs with on_destroyed's
	// permissions (hook) but is the function the script defines (EFX-053).
	shown := hook
	if hook == hookDestroyed && trigger == cards.TriggerEquipDestroyed {
		shown = hookEquipDestroyed
	}
	if hook == hookDestroyed && trigger == cards.TriggerLeave {
		shown = hookLeave
	}
	if hook == hookDestroyed && trigger == cards.TriggerEquipAttached {
		shown = hookEquipAttached
	}
	if hook == hookTurnEnd && trigger == cards.TriggerAllyDestroyed {
		shown = hookAllyDestroyed
	}
	if hook == hookTurnStart && trigger == cards.TriggerOppSpecialSummon {
		shown = hookOppSpecialSummon
	}
	ctx := L.NewTable()
	ctx.RawSetString("owner", lua.LNumber(owner))
	ctx.RawSetString("card", c)
	ctx.RawSetString("trigger", lua.LString(trigger))
	// A continuous spell's zone hooks (EFX-062) run with the zone and no source unit: the counter
	// calls act on the zone there.
	zone := api.Zone()
	inZone := zone >= 0
	if inZone {
		ctx.RawSetString("zone", lua.LNumber(zone))
	}
	// ctx.retire (EFX-069): the spell leaves its zone for the graveyard, no destroy event; only in its
	// on_ally_destroyed and (v73, EFX-094) its zone on_turn_start.
	ctx.RawSetString("retire", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "retire()", 0)
		if !inZone || (trigger != cards.TriggerAllyDestroyed && trigger != cards.TriggerTurnStart) {
			L.RaiseError("retire is only allowed in a continuous spell's %s or on_turn_start, not in %s", hookAllyDestroyed, shown)
		}
		if err := api.Retire(); err != nil {
			L.RaiseError("retire: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("draw", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "draw(player, n)", 2)
		if hook == hookOptions || hook == hookField || hook == hookGate || hook == hookAttack || hook == hookCastGate || hook == hookTrap || hook == hookTrapGate || hook == hookHeal || hook == hookCost {
			L.RaiseError("draw is not allowed in %s", shown)
		}
		p := intArg(L, "draw", 1, "player", 0, 1)
		n := intArg(L, "draw", 2, "n", 1, maxDraw)
		L.Push(lua.LNumber(api.Draw(engine.PlayerID(p), n)))
		return 1
	}))
	if hook == hookOptions || hook == hookChoice {
		ctx.RawSetString("step", lua.LString(api.Step()))
		if s := api.SelfSlot(); s >= 0 {
			ctx.RawSetString("self_slot", lua.LNumber(s))
		}
	}
	if hook == hookTurnEnd || hook == hookGate {
		ctx.RawSetString("attacked", lua.LBool(api.Attacked()))
	}
	ctx.RawSetString("offer", L.NewFunction(func(L *lua.LState) int {
		if (hook != hookDestroyed && hook != hookGraveyard && hook != hookActivate && hook != hookChoice && hook != hookCast && hook != hookSummoned) || !offerTriggers[trigger] {
			L.RaiseError("offer is only allowed in %s, %s, %s, %s, %s, %s or %s of a destroyed, graveyard, per_turn, from_graveyard, cast, summoned, equip_attached or equip_destroyed effect, not in %s (trigger %s)", hookDestroyed, hookGraveyard, hookActivate, hookChoice, hookCast, hookSummoned, hookEquipDestroyed, shown, trigger)
		}
		step, private, opponent := offerArgs(L)
		if opponent {
			api.OfferOpponent(step)
		} else {
			api.Offer(step, private)
		}
		return 0
	}))
	// ctx.equipped() (v54, EFX-061): the unit an attaching equip sits on; nil when none or gone.
	ctx.RawSetString("equipped", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "equipped()", 0)
		u := api.Equipped()
		if u == nil {
			L.Push(lua.LNil)
			return 1
		}
		t := L.NewTable()
		t.RawSetString("id", lua.LString(u.ID))
		t.RawSetString("name", lua.LString(u.Name))
		t.RawSetString("faction", lua.LString(u.Faction))
		t.RawSetString("slot", lua.LNumber(u.Slot))
		L.Push(t)
		return 1
	}))
	ctx.RawSetString("hand_cards", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "hand_cards({name|contains|faction, except})", 1)
		if (hook != hookOptions && hook != hookChoice) || !api.Private() {
			L.RaiseError("hand_cards is only allowed in %s or %s of a private decision, not in %s", hookOptions, hookChoice, shown)
		}
		t, ok := L.Get(1).(*lua.LTable)
		if !ok {
			L.RaiseError("hand_cards: filter must be a table, got %s", L.Get(1).Type().String())
		}
		t.ForEach(func(k, _ lua.LValue) {
			key, isString := k.(lua.LString)
			if !isString || (key != "name" && key != "contains" && key != "faction" && key != "except") {
				L.RaiseError("hand_cards: unknown key %s (allowed: name, contains, faction, except)", k.String())
			}
		})
		// A table with none of name / contains / faction (empty, or only except) is no filter:
		// every card, spells included.
		noFilter := t.RawGetString("name") == lua.LNil && t.RawGetString("contains") == lua.LNil && t.RawGetString("faction") == lua.LNil
		var match engine.Presence
		if !noFilter {
			match = filterArg(L, "hand_cards", t)
		}
		var except []string
		switch v := t.RawGetString("except").(type) {
		case *lua.LNilType:
		case *lua.LTable:
			v.ForEach(func(_, e lua.LValue) {
				s, ok := e.(lua.LString)
				if !ok {
					L.RaiseError("hand_cards: except must hold strings, got %s", e.String())
				}
				if n := utf8.RuneCountInString(string(s)); n < 1 || n > maxFilterText {
					L.RaiseError("hand_cards: except names must be 1-%d characters, got %d", maxFilterText, n)
				}
				except = append(except, string(s))
			})
			if len(except) > maxExcept {
				L.RaiseError("hand_cards: except holds at most %d names, got %d", maxExcept, len(except))
			}
		default:
			L.RaiseError("hand_cards: except must be a table, got %s", v.String())
		}
		out := L.NewTable()
		var found []engine.Card
		if noFilter {
			for _, c := range api.AllHandCards() {
				if !slices.Contains(except, c.Name) {
					found = append(found, c)
				}
			}
		} else {
			found = api.HandCards(match, except)
		}
		for _, c := range found {
			card := L.NewTable()
			card.RawSetString("id", lua.LString(c.ID))
			card.RawSetString("name", lua.LString(c.Name))
			out.Append(card)
		}
		L.Push(out)
		return 1
	}))
	ctx.RawSetString("hand_count", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "hand_count()", 0)
		L.Push(lua.LNumber(api.HandCount()))
		return 1
	}))
	ctx.RawSetString("discard", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "discard(id)", 1)
		if hook != hookChoice || trigger != cards.TriggerCast {
			L.RaiseError("discard is only allowed in %s of a %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, shown, trigger)
		}
		id := stringArg(L, "discard", 1, "id")
		if err := api.Discard(id); err != nil {
			L.RaiseError("discard: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("mill_opp", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "mill_opp(n)", 1)
		switch hook {
		case hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookTurnEnd, hookTurnStart, hookActivate, hookChoice, hookCast:
		default:
			L.RaiseError("mill_opp is not allowed in %s", shown)
		}
		n := intArg(L, "mill_opp", 1, "n", 1, 5)
		milled, err := api.MillOpponent(n)
		if err != nil {
			L.RaiseError("mill_opp: %v", err)
		}
		L.Push(lua.LNumber(milled))
		return 1
	}))
	ctx.RawSetString("discard_hand", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "discard_hand(player)", 1)
		if hook != hookCast {
			L.RaiseError("discard_hand is only allowed in %s, not in %s", hookCast, shown)
		}
		player := intArg(L, "discard_hand", 1, "player", 0, 1)
		n, err := api.DiscardHand(engine.PlayerID(player))
		if err != nil {
			L.RaiseError("discard_hand: %v", err)
		}
		L.Push(lua.LNumber(n))
		return 1
	}))
	ctx.RawSetString("negate_opponent_monsters", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "negate_opponent_monsters()", 0)
		if hook != hookCast {
			L.RaiseError("negate_opponent_monsters is only allowed in %s, not in %s", hookCast, shown)
		}
		if err := api.NegateOpponentMonsters(); err != nil {
			L.RaiseError("negate_opponent_monsters: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("spell_cards", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "spell_cards()", 0)
		out := L.NewTable()
		for _, r := range api.SpellCards() {
			e := L.NewTable()
			e.RawSetString("player", lua.LNumber(r.Player))
			e.RawSetString("zone", lua.LString(r.Zone))
			e.RawSetString("id", lua.LString(r.ID))
			e.RawSetString("name", lua.LString(r.Name))
			e.RawSetString("face_down", lua.LBool(r.FaceDown))
			out.Append(e)
		}
		L.Push(out)
		return 1
	}))
	ctx.RawSetString("grave_cards", L.NewFunction(func(L *lua.LState) int {
		// EFX-049: the graveyard is public, so this read is allowed in every hook (can_cast too).
		argCount(L, "grave_cards({kind, name|contains|faction})", 1)
		t, ok := L.Get(1).(*lua.LTable)
		if !ok {
			L.RaiseError("grave_cards: filter must be a table, got %s", L.Get(1).Type().String())
		}
		t.ForEach(func(k, _ lua.LValue) {
			key, isString := k.(lua.LString)
			if !isString || (key != "kind" && key != "name" && key != "contains" && key != "faction") {
				L.RaiseError("grave_cards: unknown key %s (allowed: kind, name, contains, faction)", k.String())
			}
		})
		// v72: an optional kind (monster, spell, trap or card); no kind lists monsters, as before.
		kind := ""
		switch kv := t.RawGetString("kind").(type) {
		case *lua.LNilType:
		case lua.LString:
			kind = string(kv)
			if !slices.Contains(graveKinds, kind) {
				L.RaiseError("grave_cards: kind must be one of %s, got %q", strings.Join(graveKinds, ", "), kind)
			}
		default:
			L.RaiseError("grave_cards: kind must be a string, got %s", kv.String())
		}
		// v32: no filter key is every card of the kind; otherwise exactly one filter key.
		var match engine.Presence
		filters := 0
		t.ForEach(func(k, _ lua.LValue) {
			if k != lua.LString("kind") {
				filters++
			}
		})
		if filters > 0 {
			match = filterArg(L, "grave_cards", t)
		}
		// One entry per distinct id, oldest first; count (v72) is the copies of that id listed.
		out := L.NewTable()
		byID := map[string]*lua.LTable{}
		for _, c := range api.GraveCards(kind, match) {
			if card, seen := byID[c.ID]; seen {
				card.RawSetString("count", card.RawGetString("count").(lua.LNumber)+1)
				continue
			}
			card := L.NewTable()
			card.RawSetString("id", lua.LString(c.ID))
			card.RawSetString("name", lua.LString(c.Name))
			card.RawSetString("no_special_summon", lua.LBool(c.NoSpecialSummon))
			card.RawSetString("summon_by_tag", lua.LString(c.SummonByTag))
			card.RawSetString("count", lua.LNumber(1))
			byID[c.ID] = card
			out.Append(card)
		}
		L.Push(out)
		return 1
	}))
	ctx.RawSetString("destroy_spell", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "destroy_spell(player, zone)", 2)
		// v58 (CRD-029, Typhoon): on_cast too, so a spell can destroy without a step.
		if hook != hookCast && (hook != hookChoice || (trigger != cards.TriggerCast && trigger != cards.TriggerPerTurn)) {
			L.RaiseError("destroy_spell is only allowed in %s, or in %s of a %s or %s effect, not in %s (trigger %s)", hookCast, hookChoice, cards.TriggerCast, cards.TriggerPerTurn, shown, trigger)
		}
		player := intArg(L, "destroy_spell", 1, "player", 0, 1)
		zone := stringArg(L, "destroy_spell", 2, "zone")
		if zone != engine.ZoneEnv && (len(zone) != 1 || zone[0] < '0' || zone[0] > '2') {
			L.RaiseError("destroy_spell: zone must be \"0\"-\"2\" or %q, got %q", engine.ZoneEnv, zone)
		}
		if err := api.DestroySpell(engine.PlayerID(player), zone); err != nil {
			L.RaiseError("destroy_spell: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("recall", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "recall(player, slot, to)", 3)
		if hook != hookChoice || (trigger != cards.TriggerCast && trigger != cards.TriggerPerTurn) {
			L.RaiseError("recall is only allowed in %s of a %s or %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, cards.TriggerPerTurn, shown, trigger)
		}
		player := intArg(L, "recall", 1, "player", 0, 1)
		slot := intArg(L, "recall", 2, "slot", 0, math.MaxInt32)
		var to engine.RecallTo
		switch dest := stringArg(L, "recall", 3, "to"); dest {
		case "hand":
			to = engine.RecallHand
		case "deck":
			to = engine.RecallDeck
		default:
			L.RaiseError("recall: to must be \"hand\" or \"deck\", got %q", dest)
		}
		if err := api.Recall(engine.PlayerID(player), slot, to); err != nil {
			L.RaiseError("recall: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("free_slots", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "free_slots(player)", 1)
		if hook == hookGate || hook == hookCastGate {
			L.RaiseError("free_slots is not allowed in %s", shown)
		}
		p := intArg(L, "free_slots", 1, "player", 0, 1)
		slots := L.NewTable()
		for _, s := range api.FreeSlots(engine.PlayerID(p)) {
			slots.Append(lua.LNumber(s))
		}
		L.Push(slots)
		return 1
	}))
	ctx.RawSetString("summon_token", L.NewFunction(func(L *lua.LState) int {
		if n := L.GetTop(); n == 2 || n == 3 {
			// Short form (v35, WEB-023): the engine asks for the slot, then the stance unless given.
			p := intArg(L, "summon_token", 1, "player", 0, 1)
			t, ok := L.Get(2).(*lua.LTable)
			if !ok {
				L.RaiseError("summon_token: card must be a table {id}, got %s", L.Get(2).Type().String())
			}
			id := stringField(L, "summon_token", t, "id")
			def, known := lib.tokens[id]
			if !known {
				L.RaiseError("summon_token: unknown token id %q", id)
			}
			if err := api.PlaceToken(engine.PlayerID(p), tokenCard(def, card.Printing), placeStance(L, "summon_token", 3)); err != nil {
				L.RaiseError("summon_token: %v", err)
			}
			return 0
		}
		argCount(L, "summon_token(player, slot, stance, {id})", 4)
		if hook == hookGate || hook == hookAttack || hook == hookCastGate || hook == hookTrap || hook == hookTrapGate || hook == hookHeal || hook == hookCost {
			L.RaiseError("summon_token is not allowed in %s", shown)
		}
		p := intArg(L, "summon_token", 1, "player", 0, 1)
		slot := intArg(L, "summon_token", 2, "slot", 0, maxSlot)
		stance, ok := L.Get(3).(lua.LString)
		if !ok {
			L.RaiseError("summon_token: stance must be \"attack\" or \"defense\", got %s", L.Get(3).String())
		}
		t, ok := L.Get(4).(*lua.LTable)
		if !ok {
			L.RaiseError("summon_token: card must be a table {id}, got %s", L.Get(4).Type().String())
		}
		// Only id is read: the name, stats and look come from the token data.
		id := stringField(L, "summon_token", t, "id")
		def, known := lib.tokens[id]
		if !known {
			L.RaiseError("summon_token: unknown token id %q", id)
		}
		tok := tokenCard(def, card.Printing)
		if err := api.SummonToken(engine.PlayerID(p), slot, engine.Stance(stance), tok); err != nil {
			L.RaiseError("summon_token: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("count_own_field", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "count_own_field({name|contains|faction|token, exclude_self})", 1)
		if hook != hookField {
			L.RaiseError("count_own_field is only allowed in %s, not in %s", hookField, shown)
		}
		t, ok := L.Get(1).(*lua.LTable)
		if !ok {
			L.RaiseError("count_own_field: filter must be a table, got %s", L.Get(1).Type().String())
		}
		if tok := t.RawGetString("token"); tok != lua.LNil {
			// token is the fourth exclusive key; hand_cards never gets it.
			if tok != lua.LTrue {
				L.RaiseError("count_own_field: token must be true, got %s", tok.String())
			}
			for _, key := range []string{"name", "contains", "faction"} {
				if t.RawGetString(key) != lua.LNil {
					L.RaiseError("count_own_field: give exactly one of name, contains, faction or token")
				}
			}
			L.Push(lua.LNumber(api.CountOwnTokens()))
			return 1
		}
		match := filterArg(L, "count_own_field", t)
		exclude := false
		switch v := t.RawGetString("exclude_self").(type) {
		case *lua.LNilType:
		case lua.LBool:
			exclude = bool(v)
		default:
			L.RaiseError("count_own_field: exclude_self must be a boolean, got %s", v.String())
		}
		L.Push(lua.LNumber(api.CountOwnField(match, exclude)))
		return 1
	}))
	ctx.RawSetString("has_card", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "has_card(zone, id)", 2)
		if hook != hookTrapGate && hook != hookCastGate && ((hook != hookOptions && hook != hookChoice) || !api.Private()) {
			// It reads hidden cards: only a private decision keeps its options from the opponent;
			// a trap's can_trigger (v47) and a cast gate (v71) are the exceptions, their owner alone
			// sees the gate's answer.
			L.RaiseError("has_card is only allowed in %s, %s, or in %s or %s of a private decision, not in %s", hookTrapGate, hookCastGate, hookOptions, hookChoice, shown)
		}
		zone := zoneArg(L, "has_card", 1)
		id := stringArg(L, "has_card", 2, "id")
		L.Push(lua.LBool(api.HasCard(zone, id)))
		return 1
	}))
	ctx.RawSetString("summon_card", L.NewFunction(func(L *lua.LState) int {
		if n := L.GetTop(); n == 2 || n == 3 {
			// Short form (v35, WEB-023): summon_card(zone, id [, {stance = s}]).
			zone := zoneArg(L, "summon_card", 1)
			id := stringArg(L, "summon_card", 2, "id")
			if err := api.PlaceCard(zone, id, placeStance(L, "summon_card", 3)); err != nil {
				L.RaiseError("summon_card: %v", err)
			}
			return 0
		}
		argCount(L, "summon_card(zone, id, slot, stance)", 4)
		if hook != hookChoice {
			L.RaiseError("summon_card is only allowed in %s, not in %s", hookChoice, shown)
		}
		zone := zoneArg(L, "summon_card", 1)
		id := stringArg(L, "summon_card", 2, "id")
		slot := intArg(L, "summon_card", 3, "slot", 0, maxSlot)
		stance := stringArg(L, "summon_card", 4, "stance")
		if stance != string(engine.StanceAttack) && stance != string(engine.StanceDefense) {
			L.RaiseError("summon_card: stance must be \"attack\" or \"defense\", got %q", stance)
		}
		if err := api.SummonCard(zone, id, slot, engine.Stance(stance)); err != nil {
			L.RaiseError("summon_card: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("summon_self", L.NewFunction(func(L *lua.LState) int {
		if n := L.GetTop(); n == 0 || n == 1 {
			// Short form (v35, WEB-023): summon_self([{stance = s}]).
			if err := api.PlaceSelf(placeStance(L, "summon_self", 1)); err != nil {
				L.RaiseError("summon_self: %v", err)
			}
			return 0
		}
		argCount(L, "summon_self(slot, stance)", 2)
		if (hook != hookActivate && hook != hookChoice) || trigger != cards.TriggerFromGraveyard {
			L.RaiseError("summon_self is only allowed in %s or %s of a %s effect, not in %s (trigger %s)", hookActivate, hookChoice, cards.TriggerFromGraveyard, shown, trigger)
		}
		slot := intArg(L, "summon_self", 1, "slot", 0, maxSlot)
		stance := stringArg(L, "summon_self", 2, "stance")
		if stance != string(engine.StanceAttack) && stance != string(engine.StanceDefense) {
			L.RaiseError("summon_self: stance must be \"attack\" or \"defense\", got %q", stance)
		}
		if err := api.SummonSelf(slot, engine.Stance(stance)); err != nil {
			L.RaiseError("summon_self: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("add_atk", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "add_atk(n)", 1)
		if (hook != hookKill && hook != hookActivate && hook != hookTurnStart) || (trigger != cards.TriggerKill && trigger != cards.TriggerPerTurn && trigger != cards.TriggerTurnStart) {
			L.RaiseError("add_atk is only allowed for a %s, %s or %s effect, not in %s (trigger %s)", cards.TriggerKill, cards.TriggerPerTurn, cards.TriggerTurnStart, shown, trigger)
		}
		n := intArg(L, "add_atk", 1, "n", 1, maxATKGain)
		if err := api.AddATK(n); err != nil {
			L.RaiseError("add_atk: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("add_def", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "add_def(n)", 1)
		if (hook != hookKill && hook != hookActivate && hook != hookTurnStart) || (trigger != cards.TriggerKill && trigger != cards.TriggerPerTurn && trigger != cards.TriggerTurnStart) {
			L.RaiseError("add_def is only allowed for a %s, %s or %s effect, not in %s (trigger %s)", cards.TriggerKill, cards.TriggerPerTurn, cards.TriggerTurnStart, shown, trigger)
		}
		n := intArg(L, "add_def", 1, "n", 1, maxDEFGain)
		if err := api.AddDEF(n); err != nil {
			L.RaiseError("add_def: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("bonus", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "bonus()", 0)
		atk, def, err := api.Bonus()
		if err != nil {
			L.RaiseError("bonus: %v", err)
		}
		t := L.NewTable()
		t.RawSetString("atk", lua.LNumber(atk))
		t.RawSetString("def", lua.LNumber(def))
		L.Push(t)
		return 1
	}))
	ctx.RawSetString("boost", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "boost(slot, {atk, def, lasts})", 2)
		if hook != hookChoice || (trigger != cards.TriggerCast && trigger != cards.TriggerPerTurn) {
			L.RaiseError("boost is only allowed in %s of a %s or %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, cards.TriggerPerTurn, shown, trigger)
		}
		slot := intArg(L, "boost", 1, "slot", 0, maxSlot)
		t, ok := L.Get(2).(*lua.LTable)
		if !ok {
			L.RaiseError("boost: options must be a table {atk, def, lasts}, got %s", L.Get(2).Type().String())
		}
		// Unknown keys first, in sorted order, so the error never depends on table iteration order.
		var unknown []string
		t.ForEach(func(k, _ lua.LValue) {
			if k != lua.LString("atk") && k != lua.LString("def") && k != lua.LString("lasts") {
				unknown = append(unknown, k.String())
			}
		})
		if len(unknown) > 0 {
			slices.Sort(unknown)
			L.RaiseError("boost: unknown key %s (allowed: atk, def, lasts)", unknown[0])
		}
		var atk, def int
		if v := t.RawGetString("atk"); v != lua.LNil {
			atk = intValue(L, "boost", v, "atk", 0, maxBoost)
		}
		if v := t.RawGetString("def"); v != lua.LNil {
			def = intValue(L, "boost", v, "def", 0, maxBoost)
		}
		var until int
		switch v := t.RawGetString("lasts"); v {
		case lua.LNil:
			L.RaiseError("boost: lasts is required (\"turn\" or \"opp_turn\")")
		case lua.LString("turn"):
			until = api.Turn()
		case lua.LString("opp_turn"):
			until = api.Turn() + 1
		default:
			L.RaiseError("boost: lasts must be \"turn\" or \"opp_turn\", got %s", v.String())
		}
		if atk == 0 && def == 0 {
			L.RaiseError("boost: atk or def must be above 0")
		}
		if err := api.Boost(slot, atk, def, until); err != nil {
			L.RaiseError("boost: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("set_stance", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "set_stance(slot, \"defense\")", 2)
		if hook != hookChoice || trigger != cards.TriggerCast {
			L.RaiseError("set_stance is only allowed in %s of a %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, shown, trigger)
		}
		slot := intArg(L, "set_stance", 1, "slot", 0, maxSlot)
		if L.Get(2) != lua.LString(engine.StanceDefense) {
			L.RaiseError("set_stance: stance must be %q, got %s", engine.StanceDefense, L.Get(2).String())
		}
		if err := api.SetStanceDefense(slot); err != nil {
			L.RaiseError("set_stance: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("counter", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "counter(kind)", 1)
		if inZone {
			L.Push(lua.LNumber(api.ZoneCounter(counterKindArg(L, "counter", 1, true))))
			return 1
		}
		L.Push(lua.LNumber(api.Counter(counterKindArg(L, "counter", 1, false))))
		return 1
	}))
	ctx.RawSetString("add_counter", L.NewFunction(func(L *lua.LState) int {
		switch {
		case inZone:
			argCount(L, "add_counter(kind)", 1)
			if hook != hookTurnStart && hook != hookTurnEnd && hook != hookActivate && hook != hookChoice {
				L.RaiseError("add_counter on a spell zone is only allowed in %s, %s, %s or %s, not in %s", hookTurnStart, hookTurnEnd, hookActivate, hookChoice, shown)
			}
			if err := api.AddZoneCounter(counterKindArg(L, "add_counter", 1, true)); err != nil {
				L.RaiseError("add_counter: %v", err)
			}
			return 0
		}
		switch L.GetTop() {
		case 1:
			if (hook != hookKill && hook != hookTurnEnd && hook != hookTurnStart) || (trigger != cards.TriggerKill && trigger != cards.TriggerTurnEnd && trigger != cards.TriggerTurnStart) {
				L.RaiseError("add_counter is only allowed for a %s, %s or %s effect, not in %s (trigger %s)", cards.TriggerKill, cards.TriggerTurnEnd, cards.TriggerTurnStart, shown, trigger)
			}
			if err := api.AddCounter(counterKindArg(L, "add_counter", 1, false)); err != nil {
				L.RaiseError("add_counter: %v", err)
			}
		case 2:
			if hook != hookChoice || trigger != cards.TriggerCast {
				L.RaiseError("add_counter(kind, slot) is only allowed in %s of a %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, shown, trigger)
			}
			kind := counterKindArg(L, "add_counter", 1, false)
			slot := intArg(L, "add_counter", 2, "slot", 0, maxSlot)
			if err := api.AddCounterAt(kind, slot); err != nil {
				L.RaiseError("add_counter: %v", err)
			}
		default:
			L.RaiseError("add_counter(kind) or add_counter(kind, slot) takes 1 or 2 arguments, got %d", L.GetTop())
		}
		return 0
	}))
	ctx.RawSetString("use_counter", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "use_counter(kind)", 1)
		if !inZone || (hook != hookActivate && hook != hookChoice && hook != hookCost) || trigger != cards.TriggerPerTurn {
			L.RaiseError("use_counter is only allowed in a continuous spell's %s, %s or %s of its %s effect, not in %s (trigger %s)", hookCost, hookActivate, hookChoice, cards.TriggerPerTurn, shown, trigger)
		}
		L.Push(lua.LBool(api.UseZoneCounter(counterKindArg(L, "use_counter", 1, true))))
		return 1
	}))
	ctx.RawSetString("set_counter", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "set_counter(kind, n)", 2)
		if !inZone || (hook != hookActivate && hook != hookChoice) || trigger != cards.TriggerPerTurn {
			L.RaiseError("set_counter is only allowed in a continuous spell's %s or %s of its %s effect, not in %s (trigger %s)", hookActivate, hookChoice, cards.TriggerPerTurn, shown, trigger)
		}
		kind := counterKindArg(L, "set_counter", 1, true)
		n := intArg(L, "set_counter", 2, "n", 0, engine.CounterMax(kind))
		if err := api.SetZoneCounter(kind, n); err != nil {
			L.RaiseError("set_counter: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("add_spell_counter", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "add_spell_counter(name, kind)", 2)
		if inZone || hook != hookActivate || trigger != cards.TriggerPerTurn {
			L.RaiseError("add_spell_counter is only allowed in %s of a monster's %s effect, not in %s (trigger %s)", hookActivate, cards.TriggerPerTurn, shown, trigger)
		}
		name := spellNameArg(L, "add_spell_counter")
		L.Push(lua.LBool(api.AddSpellCounter(name, counterKindArg(L, "add_spell_counter", 2, true))))
		return 1
	}))
	ctx.RawSetString("spell_counter", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "spell_counter(name, kind)", 2)
		name := spellNameArg(L, "spell_counter")
		L.Push(lua.LNumber(api.SpellCounter(name, counterKindArg(L, "spell_counter", 2, true))))
		return 1
	}))
	ctx.RawSetString("pay_hp", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "pay_hp(n)", 1)
		if hook != hookActivate && hook != hookCast && hook != hookCost && !(hook == hookChoice && trigger == cards.TriggerCast) {
			L.RaiseError("pay_hp is only allowed in %s, %s, %s or %s of a cast, not in %s (trigger %s)", hookActivate, hookCast, hookCost, hookChoice, shown, trigger)
		}
		n := intArg(L, "pay_hp", 1, "n", 1, maxHPPayment)
		if err := api.PayHP(n); err != nil {
			L.RaiseError("pay_hp: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("grant_extra_attack", L.NewFunction(func(L *lua.LState) int {
		switch L.GetTop() {
		case 0:
			// CRD-022: an equip's Khi gắn (on_attached) gives the unit it was attached to one more attack.
			if (hook != hookActivate || trigger != cards.TriggerPerTurn) && trigger != cards.TriggerEquipAttached {
				L.RaiseError("grant_extra_attack is only allowed for a %s effect or in %s, not in %s (trigger %s)", cards.TriggerPerTurn, hookEquipAttached, shown, trigger)
			}
			if err := api.GrantExtraAttack(); err != nil {
				L.RaiseError("grant_extra_attack: %v", err)
			}
		case 1:
			// EFX-035: a cast spell's choice gives one own unit one more attack this turn.
			if hook != hookChoice || trigger != cards.TriggerCast {
				L.RaiseError("grant_extra_attack(slot) is only allowed in %s of a %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, shown, trigger)
			}
			slot := intArg(L, "grant_extra_attack", 1, "slot", 0, maxSlot)
			if err := api.GrantExtraAttackAt(slot); err != nil {
				L.RaiseError("grant_extra_attack: %v", err)
			}
		default:
			L.RaiseError("grant_extra_attack() or grant_extra_attack(slot) takes 0 or 1 arguments, got %d", L.GetTop())
		}
		return 0
	}))
	ctx.RawSetString("owner_hp", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "owner_hp()", 0)
		L.Push(lua.LNumber(api.OwnerHP()))
		return 1
	}))
	ctx.RawSetString("heal", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "heal(n)", 1)
		switch hook {
		case hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookTurnEnd, hookTurnStart, hookActivate, hookChoice, hookCast:
		default:
			L.RaiseError("heal is not allowed in %s", shown)
		}
		n := intArg(L, "heal", 1, "n", 1, maxHeal)
		L.Push(lua.LNumber(api.Heal(n)))
		return 1
	}))
	ctx.RawSetString("heal_opponent", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "heal_opponent(n)", 1)
		switch hook {
		case hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookTurnEnd, hookTurnStart, hookActivate, hookChoice, hookCast:
		default:
			L.RaiseError("heal_opponent is not allowed in %s", shown)
		}
		n := intArg(L, "heal_opponent", 1, "n", 1, maxHeal)
		L.Push(lua.LNumber(api.HealOpponent(n)))
		return 1
	}))
	ctx.RawSetString("damage", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "damage(n)", 1)
		switch hook {
		case hookDestroyed, hookGraveyard, hookKill, hookSummoned, hookTurnEnd, hookTurnStart, hookActivate, hookChoice, hookHeal, hookCast:
		default:
			L.RaiseError("damage is not allowed in %s", shown)
		}
		limit := engine.MaxEffectDamage
		if inZone {
			limit = maxZoneDamage
		}
		n := intArg(L, "damage", 1, "n", 1, limit)
		L.Push(lua.LNumber(api.Damage(n)))
		return 1
	}))
	ctx.RawSetString("lose_hp", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "lose_hp(n)", 1)
		if trigger != cards.TriggerControllerTurnStart {
			L.RaiseError("lose_hp is only allowed for a %s effect, not in %s (trigger %s)", cards.TriggerControllerTurnStart, shown, trigger)
		}
		n := intArg(L, "lose_hp", 1, "n", 1, engine.MaxEffectDamage)
		L.Push(lua.LNumber(api.LoseHP(n)))
		return 1
	}))
	ctx.RawSetString("end_attacks", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "end_attacks()", 0)
		if (hook != hookActivate && hook != hookCost) || trigger != cards.TriggerPerTurn {
			L.RaiseError("end_attacks is only allowed for a %s effect, not in %s (trigger %s)", cards.TriggerPerTurn, shown, trigger)
		}
		if err := api.EndAttacks(); err != nil {
			L.RaiseError("end_attacks: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("max_hp", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "max_hp()", 0)
		L.Push(lua.LNumber(api.MaxHP()))
		return 1
	}))
	// phase() (v32): the current phase id, read-only, every hook.
	ctx.RawSetString("phase", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "phase()", 0)
		L.Push(lua.LString(string(api.Phase())))
		return 1
	}))
	// is_opp_turn() (v64): true when it is the turn of the opponent of the card's owner; read-only,
	// every hook. A Từ tay card's can_trigger reads it (Night Owl).
	ctx.RawSetString("is_opp_turn", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "is_opp_turn()", 0)
		L.Push(lua.LBool(api.Current() != owner))
		return 1
	}))
	// skip_battle() (v32): only in on_cast; the caster has no Battle phase this turn.
	ctx.RawSetString("skip_battle", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "skip_battle()", 0)
		if hook != hookCast && !(hook == hookCost && trigger == cards.TriggerCast) {
			L.RaiseError("skip_battle is only allowed in %s or the %s of a cast, not in %s (trigger %s)", hookCast, hookCost, shown, trigger)
		}
		if err := api.SkipBattle(); err != nil {
			L.RaiseError("skip_battle: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("max_field", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "max_field()", 0)
		L.Push(lua.LNumber(api.MaxField()))
		return 1
	}))
	// deck_cards{kind} (v31, EFX-055 Grave Calling / Wayfinding): the owner's own deck, one {id, name}
	// per distinct id, sorted by name. Only in can_cast and the choice hooks of a private decision.
	ctx.RawSetString("deck_cards", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "deck_cards({kind, name|contains|faction|tag})", 1)
		if hook != hookCastGate && hook != hookGate && ((hook != hookOptions && hook != hookChoice) || !api.Private()) {
			L.RaiseError("deck_cards is only allowed in %s, %s, or in %s or %s of a private decision, not in %s", hookCastGate, hookGate, hookOptions, hookChoice, shown)
		}
		t, ok := L.Get(1).(*lua.LTable)
		if !ok {
			L.RaiseError("deck_cards: filter must be a table, got %s", L.Get(1).Type().String())
		}
		var filter engine.DeckFilter
		filters := 0
		t.ForEach(func(k, v lua.LValue) {
			key, isString := k.(lua.LString)
			if !isString {
				L.RaiseError("deck_cards: unknown key %s (allowed: kind, name, contains, faction, tag)", k.String())
			}
			if key == "kind" {
				return
			}
			text, isText := v.(lua.LString)
			if !isText {
				L.RaiseError("deck_cards: %s must be a string, got %s", key, v.String())
			}
			switch key {
			case "name":
				if n := utf8.RuneCountInString(string(text)); n < 1 || n > maxFilterText {
					L.RaiseError("deck_cards: name must be 1-%d characters, got %d", maxFilterText, n)
				}
				filter.Name = string(text)
			case "contains":
				if n := utf8.RuneCountInString(string(text)); n < 1 || n > maxFilterText {
					L.RaiseError("deck_cards: contains must be 1-%d characters, got %d", maxFilterText, n)
				}
				filter.Contains = string(text)
			case "faction":
				if !engine.ValidFaction(string(text)) {
					L.RaiseError("deck_cards: unknown faction %q", string(text))
				}
				filter.Faction = string(text)
			case "tag":
				if !engine.ValidTag(string(text)) {
					L.RaiseError("deck_cards: unknown tag %q", string(text))
				}
				filter.Tag = string(text)
			default:
				L.RaiseError("deck_cards: unknown key %s (allowed: kind, name, contains, faction, tag)", k.String())
			}
			filters++
		})
		if filters > 1 {
			L.RaiseError("deck_cards: at most one of name, contains, faction, tag")
		}
		kind := "card"
		switch kv := t.RawGetString("kind").(type) {
		case lua.LString:
			kind = string(kv)
			if !slices.Contains(engine.DeckKinds, kind) {
				L.RaiseError("deck_cards: kind must be one of %s, got %q", strings.Join(engine.DeckKinds, ", "), kind)
			}
		case *lua.LNilType:
			if filters == 0 {
				L.RaiseError("deck_cards: the table needs a kind or one filter")
			}
		default:
			L.RaiseError("deck_cards: kind must be a string, got %s", kv.String())
		}
		out := L.NewTable()
		for _, c := range api.DeckCards(kind, filter) {
			e := L.NewTable()
			e.RawSetString("id", lua.LString(c.ID))
			e.RawSetString("name", lua.LString(c.Name))
			out.Append(e)
		}
		L.Push(out)
		return 1
	}))
	// mill(id) (monster, cast only) / search(id) (any non-token card; on_choice of cast, destroyed,
	// graveyard, summoned or per_turn since v51): deck to graveyard / deck to hand.
	// graveToHand (v72, grave_to_hand only) also allows on_ally_destroyed, which is not a choice hook,
	// and an instant's on_cast.
	deckMove := func(name string, allowed bool, graveToHand bool, where string, move func(string) error) *lua.LFunction {
		return L.NewFunction(func(L *lua.LState) int {
			argCount(L, name+"(id)", 1)
			if (hook != hookChoice || !allowed) && !(graveToHand && (trigger == cards.TriggerAllyDestroyed || hook == hookCast)) {
				L.RaiseError("%s is only allowed in %s of %s, not in %s", name, hookChoice, where, shown)
			}
			id, ok := L.Get(1).(lua.LString)
			if !ok || id == "" {
				L.RaiseError("%s: id must be a non-empty string, got %s", name, L.Get(1).String())
			}
			if err := move(string(id)); err != nil {
				L.RaiseError("%s: %v", name, err)
			}
			return 0
		})
	}
	searchAllowed := engine.SearchTrigger(trigger)
	ctx.RawSetString("mill", deckMove("mill", trigger == cards.TriggerCast, false, "a cast decision", api.Mill))
	ctx.RawSetString("search", deckMove("search", searchAllowed, false, "a cast, destroyed, graveyard, summoned or per_turn decision", api.Search))
	// grave_to_deck(id) (v53, EFX-066): an own graveyard monster shuffled into the deck; per_turn, and cast since v72.
	ctx.RawSetString("grave_to_deck", deckMove("grave_to_deck", trigger == cards.TriggerPerTurn || trigger == cards.TriggerCast, false, "a per_turn or cast decision", api.GraveToDeck))
	// grave_to_hand(id) (v72, EFX-092): an own graveyard card to the hand; on_choice of the search triggers, on_cast or on_ally_destroyed.
	ctx.RawSetString("grave_to_hand", deckMove("grave_to_hand", searchAllowed, true, "a cast, destroyed, graveyard, summoned or per_turn decision, or in on_cast or on_ally_destroyed", api.GraveToHand))
	// create_card(id) (v46, EFX-065): a Created copy of a pool card into the owner's hand, where draw is allowed.
	ctx.RawSetString("create_card", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "create_card(id)", 1)
		if hook == hookOptions || hook == hookField || hook == hookGate || hook == hookAttack || hook == hookCastGate || hook == hookTrap || hook == hookTrapGate || hook == hookHeal || hook == hookCost {
			L.RaiseError("create_card is not allowed in %s", shown)
		}
		id, ok := L.Get(1).(lua.LString)
		if !ok {
			L.RaiseError("create_card: id must be a string")
		}
		c, known := lib.cards[string(id)]
		if !known || c.Token {
			L.RaiseError("create_card: %q is not a card of the pool", string(id))
		}
		idx, err := api.CreateInHand(c)
		if err != nil {
			L.RaiseError("create_card: %v", err)
		}
		L.Push(lua.LNumber(idx))
		return 1
	}))
	// water_level() (v48, RUL-020): the Mực nước, public and read-only, every hook.
	ctx.RawSetString("water_level", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "water_level()", 0)
		L.Push(lua.LNumber(api.Water()))
		return 1
	}))
	// raise_water(n) / lower_water(n) (v48): n 1..5, where draw is allowed; return the new level.
	waterMove := func(name string, move func(int) (int, error)) *lua.LFunction {
		return L.NewFunction(func(L *lua.LState) int {
			argCount(L, name+"(n)", 1)
			if hook == hookOptions || hook == hookField || hook == hookGate || hook == hookAttack || hook == hookCastGate || hook == hookTrap || hook == hookTrapGate || hook == hookHeal || hook == hookCost {
				L.RaiseError("%s is not allowed in %s", name, shown)
			}
			n := intArg(L, name, 1, "n", 1, engine.MaxWater)
			level, err := move(n)
			if err != nil {
				L.RaiseError("%s: %v", name, err)
			}
			L.Push(lua.LNumber(level))
			return 1
		})
	}
	ctx.RawSetString("raise_water", waterMove("raise_water", api.RaiseWater))
	ctx.RawSetString("lower_water", waterMove("lower_water", api.LowerWater))
	// take_random_opp_hand() (v52, RUL-021): only in on_turn_start; moves one random card of the opponent's
	// hand to the owner's and returns {id, name}, or nil when that hand is empty.
	ctx.RawSetString("take_random_opp_hand", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "take_random_opp_hand()", 0)
		if hook != hookTurnStart || trigger != cards.TriggerTurnStart {
			L.RaiseError("take_random_opp_hand is only allowed in %s, not in %s", hookTurnStart, shown)
		}
		c, ok := api.TakeRandomOppHand()
		if !ok {
			L.Push(lua.LNil)
			return 1
		}
		t := L.NewTable()
		t.RawSetString("id", lua.LString(c.ID))
		t.RawSetString("name", lua.LString(c.Name))
		L.Push(t)
		return 1
	}))
	// deck_count() (v33): the owner's deck size, read-only, every hook.
	ctx.RawSetString("deck_count", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "deck_count()", 0)
		L.Push(lua.LNumber(api.DeckCount()))
		return 1
	}))
	// reveal_top(n) (v33, EFX-055 Fortune Reading): only in on_cast; the owner's top n cards shown to both.
	ctx.RawSetString("reveal_top", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "reveal_top(n)", 1)
		if hook != hookCast {
			L.RaiseError("reveal_top is only allowed in %s, not in %s", hookCast, shown)
		}
		n := intArg(L, "reveal_top", 1, "n", 1, engine.MaxReveal)
		if err := api.RevealTop(n); err != nil {
			L.RaiseError("reveal_top: %v", err)
		}
		return 0
	}))
	// revealed() (v33): the revealed cards still in place, {pos, id, name}, in the choice hooks of a
	// decision of the revealing card; nil elsewhere.
	ctx.RawSetString("revealed", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "revealed()", 0)
		if hook != hookOptions && hook != hookChoice {
			L.Push(lua.LNil)
			return 1
		}
		rs := api.Revealed()
		if rs == nil {
			L.Push(lua.LNil)
			return 1
		}
		out := L.NewTable()
		for _, r := range rs {
			e := L.NewTable()
			e.RawSetString("pos", lua.LNumber(r.Pos))
			e.RawSetString("id", lua.LString(r.Card.ID))
			e.RawSetString("name", lua.LString(r.Card.Name))
			out.Append(e)
		}
		L.Push(out)
		return 1
	}))
	// take_revealed(pos) (v33): only in on_choice of a cast decision; that revealed card to the hand.
	ctx.RawSetString("take_revealed", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "take_revealed(pos)", 1)
		if hook != hookChoice || trigger != cards.TriggerCast {
			L.RaiseError("take_revealed is only allowed in %s of a cast decision, not in %s", hookChoice, shown)
		}
		pos := intArg(L, "take_revealed", 1, "pos", 0, engine.MaxReveal-1)
		if err := api.TakeRevealed(pos); err != nil {
			L.RaiseError("take_revealed: %v", err)
		}
		return 0
	}))
	// destroy_all_monsters (v30, EFX-055 Cataclysm): only in on_cast; returns the number destroyed.
	ctx.RawSetString("destroy_all_monsters", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "destroy_all_monsters()", 0)
		if hook != hookCast {
			L.RaiseError("destroy_all_monsters is only allowed in %s, not in %s", hookCast, shown)
		}
		n, err := api.DestroyAllMonsters()
		if err != nil {
			L.RaiseError("destroy_all_monsters: %v", err)
		}
		L.Push(lua.LNumber(n))
		return 1
	}))
	ctx.RawSetString("sacrifice_self", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "sacrifice_self()", 0)
		// on_activate as per_turn too (EFX-055, Wandering Scholar): the source is on the field.
		if hook != hookChoice && ((hook != hookActivate && hook != hookCost) || trigger != cards.TriggerPerTurn) {
			L.RaiseError("sacrifice_self is only allowed in %s or a per_turn %s or %s, not in %s", hookChoice, hookActivate, hookCost, shown)
		}
		if err := api.SacrificeSelf(); err != nil {
			L.RaiseError("sacrifice_self: %v", err)
		}
		return 0
	}))
	// fieldRead builds own_field / opp_field: a fresh array of {slot, id, name, def, faction,
	// attack_locked}, only in the choice hooks, the gates and (v34, CRD-015) on_cast.
	fieldRead := func(name string, read func() []engine.FieldUnit) *lua.LFunction {
		return L.NewFunction(func(L *lua.LState) int {
			argCount(L, name+"()", 0)
			if hook != hookOptions && hook != hookChoice && hook != hookGate && hook != hookCastGate && hook != hookTrapGate && hook != hookTrap && hook != hookCast && hook != hookActivate {
				L.RaiseError("%s is only allowed in %s, %s, %s, %s, %s, %s, %s or %s, not in %s", name, hookOptions, hookChoice, hookGate, hookCastGate, hookTrapGate, hookTrap, hookCast, hookActivate, shown)
			}
			out := L.NewTable()
			for _, u := range read() {
				e := L.NewTable()
				e.RawSetString("slot", lua.LNumber(u.Slot))
				e.RawSetString("id", lua.LString(u.ID))
				e.RawSetString("name", lua.LString(u.Name))
				e.RawSetString("def", lua.LNumber(u.DEF))
				e.RawSetString("faction", lua.LString(u.Faction))
				e.RawSetString("attack_locked", lua.LBool(u.AttackLocked))
				e.RawSetString("effect_immune", lua.LBool(u.EffectImmune))
				e.RawSetString("equipped", lua.LBool(u.Equipped))
				e.RawSetString("merged", lua.LBool(u.Merged))
				out.Append(e)
			}
			L.Push(out)
			return 1
		})
	}
	ctx.RawSetString("own_field", fieldRead("own_field", api.OwnField))
	ctx.RawSetString("opp_field", fieldRead("opp_field", api.OppField))
	ctx.RawSetString("lock_attack", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "lock_attack(slot)", 1)
		if hook != hookChoice || trigger != cards.TriggerCast {
			L.RaiseError("lock_attack is only allowed in %s of a %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, shown, trigger)
		}
		slot := intArg(L, "lock_attack", 1, "slot", 0, maxSlot)
		if err := api.LockAttack(slot); err != nil {
			L.RaiseError("lock_attack: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("merge", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "merge(top_slot, material_slot)", 2)
		if hook != hookChoice || trigger != cards.TriggerCast {
			L.RaiseError("merge is only allowed in %s of a %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerCast, shown, trigger)
		}
		topSlot := intArg(L, "merge", 1, "top_slot", 0, maxSlot)
		materialSlot := intArg(L, "merge", 2, "material_slot", 0, maxSlot)
		if err := api.Merge(topSlot, materialSlot); err != nil {
			L.RaiseError("merge: %v", err)
		}
		return 0
	}))
	ctx.RawSetString("sacrifice", L.NewFunction(func(L *lua.LState) int {
		argCount(L, "sacrifice(slot)", 1)
		if hook != hookChoice || (trigger != cards.TriggerPerTurn && trigger != cards.TriggerCast) {
			L.RaiseError("sacrifice is only allowed in %s of a %s or %s effect, not in %s (trigger %s)", hookChoice, cards.TriggerPerTurn, cards.TriggerCast, shown, trigger)
		}
		slot := intArg(L, "sacrifice", 1, "slot", 0, maxSlot)
		def, err := api.Sacrifice(slot)
		if err != nil {
			L.RaiseError("sacrifice: %v", err)
		}
		L.Push(lua.LNumber(def))
		return 1
	}))
	return ctx
}

// counterKindArg returns argument i of fn as a counter kind id (engine.CounterKinds) a unit may
// carry (zone false) or a spell's zone may carry (zone true, EFX-062), or raises a script error.
func counterKindArg(L *lua.LState, fn string, i int, zone bool) string {
	s, ok := L.Get(i).(lua.LString)
	if k, known := engine.LookupCounterKind(string(s)); !ok || !known || k.Zone != zone {
		var ids []string
		for _, k := range engine.CounterKinds {
			if k.Zone == zone {
				ids = append(ids, k.ID)
			}
		}
		where := "a unit"
		if zone {
			where = "a spell zone"
		}
		L.RaiseError("%s: kind on %s must be one of %s, got %s", fn, where, strings.Join(ids, ", "), L.Get(i).String())
	}
	return string(s)
}

// spellNameArg returns argument 1 of fn as a card name (1-maxFilterText characters), or raises a
// script error.
func spellNameArg(L *lua.LState, fn string) string {
	s, ok := L.Get(1).(lua.LString)
	if !ok || s == "" || utf8.RuneCountInString(string(s)) > maxFilterText {
		L.RaiseError("%s: name must be a string of 1-%d characters, got %s", fn, maxFilterText, L.Get(1).String())
	}
	return string(s)
}

// argCount raises a script error unless the call got exactly n arguments.
// placeStance reads the optional options table {stance = "attack" | "defense"} of a short-form
// summon at argument i (absent: the owner picks the stance). Any other key or value raises.
func placeStance(L *lua.LState, fn string, i int) engine.Stance {
	if L.GetTop() < i {
		return ""
	}
	t, ok := L.Get(i).(*lua.LTable)
	if !ok {
		L.RaiseError("%s: options must be a table {stance}, got %s", fn, L.Get(i).Type().String())
	}
	var stance engine.Stance
	t.ForEach(func(k, v lua.LValue) {
		key, _ := k.(lua.LString)
		if key != "stance" {
			L.RaiseError("%s: unknown option %s", fn, k.String())
		}
		sv, ok := v.(lua.LString)
		if !ok || (sv != lua.LString(engine.StanceAttack) && sv != lua.LString(engine.StanceDefense)) {
			L.RaiseError("%s: stance must be \"attack\" or \"defense\", got %s", fn, v.String())
		}
		stance = engine.Stance(sv)
	})
	return stance
}

func argCount(L *lua.LState, sig string, n int) {
	if L.GetTop() != n {
		L.RaiseError("%s takes exactly %d arguments, got %d", sig, n, L.GetTop())
	}
}

// intArg returns argument i of fn as an integer in [lo, hi], or raises a script error.
func intArg(L *lua.LState, fn string, i int, name string, lo, hi int) int {
	return intValue(L, fn, L.Get(i), name, lo, hi)
}

// intValue returns v as an integer in [lo, hi], or raises a script error.
func intValue(L *lua.LState, fn string, v lua.LValue, name string, lo, hi int) int {
	n, ok := v.(lua.LNumber)
	f := float64(n)
	// Compare as floats: converting a huge or NaN float to int is not defined.
	if !ok || f != math.Trunc(f) || f < float64(lo) || f > float64(hi) {
		L.RaiseError("%s: %s must be an integer from %d to %d, got %s", fn, name, lo, hi, v.String())
	}
	return int(f)
}

// maxExcept caps hand_cards' except list.
const maxExcept = 8

// maxStep caps an offer's step name.
const maxStep = 32

// offerArgs reads ctx.offer's optional table {step, private, decider}; any other shape is a script
// error. decider (v67, EFX-081) is "owner" (default) or "opponent"; a private opponent step is an
// error, since a private step reads the owner's hand or deck.
func offerArgs(L *lua.LState) (string, bool, bool) {
	switch L.GetTop() {
	case 0:
		return "", false, false
	case 1:
	default:
		L.RaiseError("offer takes no argument or one table {step, private}, got %d arguments", L.GetTop())
	}
	t, ok := L.Get(1).(*lua.LTable)
	if !ok {
		L.RaiseError("offer: argument must be a table {step, private}, got %s", L.Get(1).Type().String())
	}
	t.ForEach(func(k, _ lua.LValue) {
		if ks, ok := k.(lua.LString); !ok || (ks != "step" && ks != "private" && ks != "decider") {
			L.RaiseError("offer: unknown key %s (allowed: step, private, decider)", k.String())
		}
	})
	step, private := "", false
	switch v := t.RawGetString("step").(type) {
	case *lua.LNilType:
	case lua.LString:
		step = string(v)
		if len(step) > maxStep {
			L.RaiseError("offer: step must be at most %d characters, got %d", maxStep, len(step))
		}
		for _, c := range step {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == ':' || c == '-') {
				L.RaiseError("offer: step %q may only use a-z, 0-9, _, : and -", step)
			}
		}
	default:
		L.RaiseError("offer: step must be a string, got %s", v.String())
	}
	switch v := t.RawGetString("private").(type) {
	case *lua.LNilType:
	case lua.LBool:
		private = bool(v)
	default:
		L.RaiseError("offer: private must be a boolean, got %s", v.String())
	}
	opponent := false
	switch v := t.RawGetString("decider").(type) {
	case *lua.LNilType:
	case lua.LString:
		switch v {
		case "owner":
		case "opponent":
			opponent = true
		default:
			L.RaiseError("offer: decider must be \"owner\" or \"opponent\", got %q", string(v))
		}
	default:
		L.RaiseError("offer: decider must be a string, got %s", v.String())
	}
	if opponent && private {
		L.RaiseError("offer: a step the opponent decides cannot be private")
	}
	return step, private, opponent
}

// maxFilterText caps count_own_field's name/contains, like Hiện diện's text.
const maxFilterText = 40

// graveKinds are the kinds grave_cards accepts (v72).
var graveKinds = []string{"monster", "spell", "trap", "card"}

// filterArg reads the shared name / contains / faction filter of count_own_field and
// hand_cards: exactly one key, an unknown faction id is a script error.
func filterArg(L *lua.LState, fn string, t *lua.LTable) engine.Presence {
	name := optionalText(L, fn, t, "name")
	contains := optionalText(L, fn, t, "contains")
	faction := optionalText(L, fn, t, "faction")
	n := 0
	for _, v := range []string{name, contains, faction} {
		if v != "" {
			n++
		}
	}
	if n != 1 {
		L.RaiseError("%s: give exactly one of name, contains or faction", fn)
	}
	if faction != "" && !engine.ValidFaction(faction) {
		L.RaiseError("%s: unknown faction %q", fn, faction)
	}
	return engine.Presence{Name: name, Contains: contains, Faction: faction}
}

// optionalText returns t[key] as text of 1-maxFilterText characters, "" when it is absent, or
// raises a script error for any other value.
func optionalText(L *lua.LState, fn string, t *lua.LTable, key string) string {
	switch v := t.RawGetString(key).(type) {
	case *lua.LNilType:
		return ""
	case lua.LString:
		if n := utf8.RuneCountInString(string(v)); n < 1 || n > maxFilterText {
			L.RaiseError("%s: %s must be 1-%d characters, got %d", fn, key, maxFilterText, n)
		}
		return string(v)
	default:
		L.RaiseError("%s: %s must be a string, got %s", fn, key, v.String())
	}
	return ""
}

// stringArg returns argument i as a string, or raises a script error.
func stringArg(L *lua.LState, fn string, i int, name string) string {
	v, ok := L.Get(i).(lua.LString)
	if !ok {
		L.RaiseError("%s: %s must be a string, got %s", fn, name, L.Get(i).String())
	}
	return string(v)
}

// zoneArg returns argument i as a zone ("hand", "deck" or "grave"), or raises a script error.
func zoneArg(L *lua.LState, fn string, i int) engine.Zone {
	z := engine.Zone(stringArg(L, fn, i, "zone"))
	if z != engine.ZoneHand && z != engine.ZoneDeck && z != engine.ZoneGrave {
		L.RaiseError("%s: zone must be \"hand\", \"deck\" or \"grave\", got %q", fn, string(z))
	}
	return z
}

// stringField returns t[key] as a string, or raises a script error.
func stringField(L *lua.LState, fn string, t *lua.LTable, key string) string {
	v, ok := t.RawGetString(key).(lua.LString)
	if !ok {
		L.RaiseError("%s: card.%s must be a string, got %s", fn, key, t.RawGetString(key).String())
	}
	return string(v)
}

// Limits of a Trên sân grants list (EFX-056).
const (
	maxGrants     = 4
	maxGrantNames = 6
)

// fieldResult reads what on_field returned: an integer from 0 to engine.MaxATK (the unit's own
// bonus), a table holding exactly the keys self and others, each such an integer, or a table with a
// grants list (EFX-056) and optionally self and others.
func fieldResult(v lua.LValue) (engine.FieldBonus, error) {
	if n, ok := fieldInt(v); ok {
		return engine.FieldBonus{Self: n}, nil
	}
	bad := fmt.Errorf("must return an integer from 0 to %d or { self = n, others = m } or { grants = {...} } or { self_def = n }, got %s", engine.MaxATK, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.FieldBonus{}, bad
	}
	selfDEF := 0
	if raw := t.RawGetString("self_def"); raw != lua.LNil {
		n, ok := fieldInt(raw)
		if !ok {
			return engine.FieldBonus{}, fmt.Errorf("self_def must be an integer from 0 to %d, got %s", engine.MaxDEF, raw.String())
		}
		selfDEF = n
	}
	var out engine.FieldBonus
	var err error
	if t.RawGetString("grants") != lua.LNil {
		out, err = grantsResult(t)
	} else {
		keys := 0
		t.ForEach(func(k, _ lua.LValue) {
			if k != lua.LString("self_def") {
				keys++
			}
		})
		self, okSelf := fieldInt(t.RawGetString("self"))
		others, okOthers := fieldInt(t.RawGetString("others"))
		switch {
		case keys == 0 && t.RawGetString("self_def") != lua.LNil:
		case keys == 2 && okSelf && okOthers:
			out = engine.FieldBonus{Self: self, Others: others}
		default:
			return engine.FieldBonus{}, bad
		}
	}
	if err != nil {
		return engine.FieldBonus{}, err
	}
	out.SelfDEF = selfDEF
	return out, nil
}

// grantsResult reads the table form with grants: keys grants, self and others only.
func grantsResult(t *lua.LTable) (engine.FieldBonus, error) {
	var out engine.FieldBonus
	var err error
	t.ForEach(func(k, val lua.LValue) {
		if err != nil {
			return
		}
		switch k {
		case lua.LString("self_def"): // read by fieldResult
		case lua.LString("self"), lua.LString("others"):
			n, ok := fieldInt(val)
			if !ok {
				err = fmt.Errorf("%s must be an integer from 0 to %d, got %s", k.String(), engine.MaxATK, val.String())
			} else if k == lua.LString("self") {
				out.Self = n
			} else {
				out.Others = n
			}
		case lua.LString("grants"):
			out.Grants, err = grantList(val)
		default:
			err = fmt.Errorf("unknown key %s beside grants", k.String())
		}
	})
	if err != nil {
		return engine.FieldBonus{}, err
	}
	return out, nil
}

// grantList reads the array of grant entries: 1-maxGrants of them.
func grantList(v lua.LValue) ([]engine.AuraGrant, error) {
	items, err := luaArray(v, "grants", maxGrants)
	if err != nil {
		return nil, err
	}
	grants := make([]engine.AuraGrant, 0, len(items))
	for _, item := range items {
		g, err := grantEntry(item)
		if err != nil {
			return nil, err
		}
		grants = append(grants, g)
	}
	return grants, nil
}

// grantEntry reads one { to = T, atk = a, undying = u } entry.
func grantEntry(v lua.LValue) (engine.AuraGrant, error) {
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.AuraGrant{}, fmt.Errorf("a grant must be a table, got %s", v.String())
	}
	var g engine.AuraGrant
	var err error
	hasTo := false
	t.ForEach(func(k, val lua.LValue) {
		if err != nil {
			return
		}
		switch k {
		case lua.LString("to"):
			hasTo = true
			g.To, err = grantTarget(val)
		case lua.LString("atk"):
			g.ATK, err = grantAmount("atk", val, engine.MaxATK)
		case lua.LString("undying"):
			g.Undying, err = grantAmount("undying", val, engine.MaxUndying)
		default:
			err = fmt.Errorf("unknown grant key %s", k.String())
		}
	})
	switch {
	case err != nil:
		return engine.AuraGrant{}, err
	case !hasTo:
		return engine.AuraGrant{}, fmt.Errorf("a grant needs to")
	case g.ATK == 0 && g.Undying == 0:
		return engine.AuraGrant{}, fmt.Errorf("a grant needs atk or undying")
	}
	return g, nil
}

// grantAmount reads an integer from 1 to max.
func grantAmount(key string, v lua.LValue, max int) (int, error) {
	n, ok := v.(lua.LNumber)
	f := float64(n)
	if !ok || f != math.Trunc(f) || f < 1 || f > float64(max) {
		return 0, fmt.Errorf("grant %s must be an integer from 1 to %d, got %s", key, max, v.String())
	}
	return int(f), nil
}

// grantTarget reads the to table: exactly one of name, faction, token = true or names.
func grantTarget(v lua.LValue) (engine.AuraTarget, error) {
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.AuraTarget{}, fmt.Errorf("grant to must be a table, got %s", v.String())
	}
	keys := 0
	t.ForEach(func(lua.LValue, lua.LValue) { keys++ })
	if keys != 1 {
		return engine.AuraTarget{}, fmt.Errorf("grant to needs exactly one of name, faction, token or names")
	}
	if name := t.RawGetString("name"); name != lua.LNil {
		s, err := grantName(name)
		return engine.AuraTarget{Presence: engine.Presence{Name: s}}, err
	}
	if f := t.RawGetString("faction"); f != lua.LNil {
		s, ok := f.(lua.LString)
		if !ok || !engine.ValidFaction(string(s)) {
			return engine.AuraTarget{}, fmt.Errorf("grant to faction %s is not a faction id", f.String())
		}
		return engine.AuraTarget{Presence: engine.Presence{Faction: string(s)}}, nil
	}
	if tok := t.RawGetString("token"); tok != lua.LNil {
		if tok != lua.LTrue {
			return engine.AuraTarget{}, fmt.Errorf("grant to token must be true, got %s", tok.String())
		}
		return engine.AuraTarget{Token: true}, nil
	}
	if names := t.RawGetString("names"); names != lua.LNil {
		items, err := luaArray(names, "names", maxGrantNames)
		if err != nil {
			return engine.AuraTarget{}, err
		}
		out := make([]string, 0, len(items))
		for _, item := range items {
			s, err := grantName(item)
			if err != nil {
				return engine.AuraTarget{}, err
			}
			out = append(out, s)
		}
		return engine.AuraTarget{Names: out}, nil
	}
	return engine.AuraTarget{}, fmt.Errorf("grant to needs exactly one of name, faction, token or names")
}

// grantName reads a card name of 1-maxFilterText characters.
func grantName(v lua.LValue) (string, error) {
	s, ok := v.(lua.LString)
	if n := utf8.RuneCountInString(string(s)); !ok || n < 1 || n > maxFilterText {
		return "", fmt.Errorf("a grant name must be 1-%d characters of text, got %s", maxFilterText, v.String())
	}
	return string(s), nil
}

// luaArray returns the elements of a plain Lua array of 1..max entries (keys exactly 1..n).
func luaArray(v lua.LValue, what string, max int) ([]lua.LValue, error) {
	t, ok := v.(*lua.LTable)
	if !ok {
		return nil, fmt.Errorf("%s must be a list, got %s", what, v.String())
	}
	n := t.Len()
	keys := 0
	t.ForEach(func(lua.LValue, lua.LValue) { keys++ })
	if n < 1 || n > max || keys != n {
		return nil, fmt.Errorf("%s must be a list of 1-%d entries", what, max)
	}
	items := make([]lua.LValue, n)
	for i := range items {
		items[i] = t.RawGetInt(i + 1)
	}
	return items, nil
}

// fieldInt reports whether v is an integer from 0 to engine.MaxATK, and returns it.
func fieldInt(v lua.LValue) (int, bool) {
	n, ok := v.(lua.LNumber)
	f := float64(n)
	if !ok || f != math.Trunc(f) || f < 0 || f > engine.MaxATK {
		return 0, false
	}
	return int(f), true
}

// attackResult reads what on_attack returned: a table whose only keys are target_atk and
// target_def, each an integer from engine.MinAttackMod to 0; a missing key is 0.
func attackResult(v lua.LValue) (engine.AttackMod, error) {
	bad := fmt.Errorf("must return { target_atk = a, target_def = d } with integers from %d to 0, got %s", engine.MinAttackMod, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.AttackMod{}, bad
	}
	var mod engine.AttackMod
	valid := true
	t.ForEach(func(k, val lua.LValue) {
		n, isNum := val.(lua.LNumber)
		f := float64(n)
		if !isNum || f != math.Trunc(f) || f < engine.MinAttackMod || f > 0 {
			valid = false
			return
		}
		switch k {
		case lua.LString("target_atk"):
			mod.TargetATK = int(f)
		case lua.LString("target_def"):
			mod.TargetDEF = int(f)
		default:
			valid = false
		}
	})
	if !valid {
		return engine.AttackMod{}, bad
	}
	return mod, nil
}

// attackSideTable is one side of a declared attack as a fresh Lua table; withATK adds the
// effective ATK (the attacker has it, the target does not).
func attackSideTable(L *lua.LState, s engine.AttackSide, withATK bool) *lua.LTable {
	return sideTable(L, s, withATK, false)
}

// sideTable is attackSideTable with an optional flying flag (only the attacker of an attacked trap).
func sideTable(L *lua.LState, s engine.AttackSide, withATK, withFlying bool) *lua.LTable {
	t := L.NewTable()
	t.RawSetString("slot", lua.LNumber(s.Slot))
	t.RawSetString("id", lua.LString(s.ID))
	t.RawSetString("name", lua.LString(s.Name))
	t.RawSetString("faction", lua.LString(s.Faction))
	if withATK {
		t.RawSetString("atk", lua.LNumber(s.ATK))
	}
	if withFlying {
		t.RawSetString("flying", lua.LBool(s.Flying))
	}
	return t
}

// setEvent puts the declared attack on ctx.event: { attacker = {...}, target = {...} }, target
// nil on a direct attack. The table is fresh per call.
func setEvent(L *lua.LState, ctx *lua.LTable, ev engine.AttackInfo) {
	e := L.NewTable()
	e.RawSetString("attacker", sideTable(L, ev.Attacker, true, true))
	if ev.Target != nil {
		e.RawSetString("target", attackSideTable(L, *ev.Target, false))
	}
	ctx.RawSetString("event", e)
}

// setSummonEvent puts the opponent's Triệu hồi thường on ctx.event: { summoned = {slot, id, name,
// faction, atk} }. The table is fresh per call (EFX-033).
func setSummonEvent(L *lua.LState, ctx *lua.LTable, ev engine.SummonInfo) {
	e := L.NewTable()
	e.RawSetString("summoned", attackSideTable(L, ev.Summoned, true))
	ctx.RawSetString("event", e)
}

// setBattleDestroyEvent puts the battle that destroyed an own monster on ctx.event: { destroyed =
// {slot, id, name, faction}, killer = {slot, id, name, faction, atk} }. Fresh per call (EFX-064).
func setBattleDestroyEvent(L *lua.LState, ctx *lua.LTable, ev engine.BattleDestroyInfo) {
	e := L.NewTable()
	e.RawSetString("destroyed", attackSideTable(L, ev.Destroyed, false))
	e.RawSetString("killer", attackSideTable(L, ev.Killer, true))
	ctx.RawSetString("event", e)
}

// battleDestroyResult reads what an ally_battle_destroyed trap's on_trigger returned: a table with
// destroy = "killer" and/or (v66, EFX-091) damage = 1..9; an empty table does nothing.
func battleDestroyResult(v lua.LValue) (engine.BattleDestroyResult, error) {
	bad := fmt.Errorf(`must return { destroy = "killer" }, { damage = 1..%d }, both or {}, got %s`, engine.MaxEffectDamage, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.BattleDestroyResult{}, bad
	}
	var res engine.BattleDestroyResult
	valid := true
	t.ForEach(func(k, val lua.LValue) {
		switch {
		case k == lua.LString("destroy") && val == lua.LString("killer"):
			res.DestroyKiller = true
		case k == lua.LString("damage"):
			n, ok := val.(lua.LNumber)
			if !ok || float64(n) != float64(int(n)) || int(n) < 1 || int(n) > engine.MaxEffectDamage {
				valid = false
				return
			}
			res.Damage = int(n)
		default:
			valid = false
		}
	})
	if !valid {
		return engine.BattleDestroyResult{}, bad
	}
	return res, nil
}

// summonTrapResult reads what an opp_summon trap's on_trigger returned: a table whose only key
// is summoned, "return", "destroy" or "sleep", or (v55, EFX-063) reveal_sets = true; an empty
// table does nothing.
func summonTrapResult(v lua.LValue) (engine.SummonTrapResult, error) {
	bad := fmt.Errorf(`must return { summoned = "return" | "destroy" | "sleep" }, { reveal_sets = true } or {}, got %s`, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.SummonTrapResult{}, bad
	}
	var res engine.SummonTrapResult
	valid := true
	keys := 0
	t.ForEach(func(k, val lua.LValue) {
		keys++
		if k == lua.LString("reveal_sets") {
			if val != lua.LTrue {
				valid = false
				return
			}
			res.Action = engine.SummonTrapRevealSets
			return
		}
		s, isString := val.(lua.LString)
		if k != lua.LString("summoned") || !isString || (s != engine.SummonTrapReturn && s != engine.SummonTrapDestroy && s != engine.SummonTrapSleep) {
			valid = false
			return
		}
		res.Action = string(s)
	})
	if !valid || keys > 1 {
		return engine.SummonTrapResult{}, bad
	}
	return res, nil
}

// triggerResult reads what on_trigger returned: a table with at most the keys attacker_atk (an
// integer from engine.MinAttackMod to 0; missing = 0), redirect (EFX-035: an array of
// integer slots, passed through in order for the engine to filter; empty = no redirect), cancel
// (EFX-034: only true) and attacker_stance (only "defense", and only with cancel). A cancel takes
// no ATK change and no redirect. v37 adds target_def (integer 1..9, alone or with attacker_atk;
// invalid with cancel or a non-empty redirect). v39 adds ward = "destroy" | "damage" (alone or
// with attacker_atk; invalid with cancel, a non-empty redirect, target_def or destroy). v42 adds
// attacker = "hand" | "deck" (invalid with cancel, a non-empty redirect, a non-zero attacker_atk,
// target_def, destroy or ward) and draw, an integer 1..2 (valid alone or with any valid result).
func triggerResult(v lua.LValue) (engine.TrapResult, error) {
	bad := fmt.Errorf(`must return { attacker_atk = n, target_def = d, redirect = {slots} } with n an integer from %d to 0, d an integer from 1 to %d and integer slots, or { cancel = true, attacker_stance = "defense" }, plus attacker = "hand" | "deck", draw = 1..2, token = "<id>", lock_attacker = true and summon = {id = "<id>"} (target_def takes neither cancel nor redirect); destroy = "attacker" may join cancel but takes no attacker_atk, target_def or redirect, got %s`, engine.MinAttackMod, maxDEFGain, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.TrapResult{}, bad
	}
	var res engine.TrapResult
	valid := true
	t.ForEach(func(k, val lua.LValue) {
		switch k {
		case lua.LString("attacker_atk"):
			n, isNum := val.(lua.LNumber)
			f := float64(n)
			if !isNum || f != math.Trunc(f) || f < engine.MinAttackMod || f > 0 {
				valid = false
				return
			}
			res.AttackerATK = int(f)
		case lua.LString("target_def"):
			n, isNum := val.(lua.LNumber)
			f := float64(n)
			if !isNum || f != math.Trunc(f) || f < 1 || f > maxDEFGain {
				valid = false
				return
			}
			res.TargetDEF = int(f)
		case lua.LString("redirect"):
			slots, ok := intArray(val)
			if !ok {
				valid = false
				return
			}
			res.Redirect = slots
		case lua.LString("cancel"):
			if val != lua.LTrue {
				valid = false
				return
			}
			res.Cancel = true
		case lua.LString("destroy"):
			if val != lua.LString("attacker") {
				valid = false
				return
			}
			res.DestroyAttacker = true
		case lua.LString("ward"):
			w, isStr := val.(lua.LString)
			if !isStr || (string(w) != engine.WardDestroy && string(w) != engine.WardDamage) {
				valid = false
				return
			}
			res.Ward = string(w)
		case lua.LString("attacker"):
			switch val {
			case lua.LString("hand"):
				res.AttackerTo = engine.RecallHand
			case lua.LString("deck"):
				res.AttackerTo = engine.RecallDeck
			default:
				valid = false
			}
		case lua.LString("draw"):
			n, isNum := val.(lua.LNumber)
			f := float64(n)
			if !isNum || f != math.Trunc(f) || f < 1 || f > 2 {
				valid = false
				return
			}
			res.Draw = int(f)
		case lua.LString("token"):
			id, isStr := val.(lua.LString)
			if !isStr || id == "" {
				valid = false
				return
			}
			res.Token = string(id)
		case lua.LString("lock_attacker"):
			if val != lua.LTrue {
				valid = false
				return
			}
			res.LockAttacker = true
		case lua.LString("summon"):
			st, isTable := val.(*lua.LTable)
			idv, isStr := lua.LValue(lua.LNil), false
			if isTable {
				idv = st.RawGetString("id")
				_, isStr = idv.(lua.LString)
				n := 0
				st.ForEach(func(_, _ lua.LValue) { n++ })
				if n != 1 {
					isStr = false
				}
			}
			if !isStr || idv.String() == "" {
				valid = false
				return
			}
			res.Summon = idv.String()
		case lua.LString("attacker_stance"):
			if val != lua.LString(engine.StanceDefense) {
				valid = false
				return
			}
			res.AttackerStance = engine.StanceDefense
		default:
			valid = false
		}
	})
	if res.AttackerStance != "" && !res.Cancel {
		valid = false
	}
	// An empty redirect is no redirect (EFX-054), as attacker_atk = 0 is no change: neither voids
	// a cancel. The cancel then carries no redirect at all.
	if res.Cancel && (res.AttackerATK != 0 || len(res.Redirect) > 0) {
		valid = false
	}
	// v37 (EFX-059): target_def is a bonus to the attacked monster, so a cancel or a redirect voids it.
	if res.TargetDEF != 0 && (res.Cancel || len(res.Redirect) > 0) {
		valid = false
	}
	// v38 (EFX-064): destroy = "attacker" stands alone or with cancel; the ATK change, a redirect and
	// the DEF bonus are all about a battle that no longer happens.
	if res.DestroyAttacker && (res.AttackerATK != 0 || res.TargetDEF != 0 || len(res.Redirect) > 0) {
		valid = false
	}
	// v42 (EFX-060): attacker = "hand" | "deck" recalls the attacker, so a result that cancels,
	// redirects, changes the battle or destroys the attacker is about an attack that no longer goes on.
	if res.AttackerTo != "" && (res.Cancel || len(res.Redirect) > 0 || res.AttackerATK != 0 || res.TargetDEF != 0 || res.DestroyAttacker || res.Ward != "") {
		valid = false
	}
	// v39 (EFX-055): a ward stands alone or with attacker_atk; the other results change or end the attack.
	if res.Ward != "" && (res.Cancel || res.DestroyAttacker || res.TargetDEF != 0 || len(res.Redirect) > 0) {
		valid = false
	}
	// v47 (EFX-070): a lock needs a unit left to lock; a summon moves the attack onto the new unit.
	if res.LockAttacker && (res.AttackerTo != "" || res.DestroyAttacker) {
		valid = false
	}
	if res.Summon != "" && (res.Cancel || len(res.Redirect) > 0 || res.AttackerTo != "" || res.DestroyAttacker || res.Ward != "") {
		valid = false
	}
	if res.Cancel || (res.DestroyAttacker && len(res.Redirect) == 0) {
		res.Redirect = nil
	}
	if !valid {
		return engine.TrapResult{}, bad
	}
	return res, nil
}

// intArray reads a Lua array (keys 1..n, no others) of integers that fit an int32.
func intArray(v lua.LValue) ([]int, bool) {
	t, ok := v.(*lua.LTable)
	if !ok {
		return nil, false
	}
	n := t.Len()
	count, valid := 0, true
	t.ForEach(func(_, _ lua.LValue) { count++ })
	if count != n {
		return nil, false
	}
	out := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		num, isNum := t.RawGetInt(i).(lua.LNumber)
		f := float64(num)
		if !isNum || f != math.Trunc(f) || math.Abs(f) > math.MaxInt32 {
			valid = false
			break
		}
		out = append(out, int(f))
	}
	return out, valid
}

// setLinkEvent puts the chain link being answered on ctx.event: { kind = "chain", link = {kind,
// trigger, controller, card = {id, name, type, faction}} }. In the third-summon window (EFX-078)
// there is no link: { kind = "third_summon", count = n }. Public data only; the table is fresh per
// call (RUL-018).
func setLinkEvent(L *lua.LState, ctx *lua.LTable, ev engine.LinkInfo) {
	if ev.Window == engine.ThirdSummonWindow {
		e := L.NewTable()
		e.RawSetString("kind", lua.LString(engine.ThirdSummonWindow))
		e.RawSetString("count", lua.LNumber(ev.Count))
		ctx.RawSetString("event", e)
		return
	}
	card := L.NewTable()
	card.RawSetString("id", lua.LString(ev.Card.ID))
	card.RawSetString("name", lua.LString(ev.Card.Name))
	card.RawSetString("type", lua.LString(ev.Card.Type))
	card.RawSetString("faction", lua.LString(ev.Card.Faction))
	link := L.NewTable()
	link.RawSetString("kind", lua.LString(ev.Kind))
	link.RawSetString("trigger", lua.LString(ev.Trigger))
	link.RawSetString("controller", lua.LNumber(ev.Controller))
	link.RawSetString("card", card)
	e := L.NewTable()
	e.RawSetString("kind", lua.LString(engine.ChainWindow))
	e.RawSetString("link", link)
	ctx.RawSetString("event", e)
}

// thirdSummonResult reads what a card answering the third-summon window returned (EFX-078): a
// table of sacrifice_board = true, then for a hand monster (hand) summon_self = true and
// opp_token = "<id>" (a string; the caller checks the id), for a trap destroy_summoned = true; any
// mix of the card's own keys, or an empty table. Anything else (a key of the other kind, an unknown
// key, a wrong type, false) is an error.
func thirdSummonResult(v lua.LValue, hand bool) (engine.ThirdSummonResult, error) {
	shape := `{ sacrifice_board = true }, { destroy_summoned = true }, a mix or {}`
	if hand {
		shape = `{ sacrifice_board = true }, { summon_self = true }, { opp_token = "<token id>" }, a mix or {}`
	}
	bad := fmt.Errorf("must return %s, got %s", shape, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.ThirdSummonResult{}, bad
	}
	var res engine.ThirdSummonResult
	valid := true
	t.ForEach(func(k, val lua.LValue) {
		switch k {
		case lua.LString("sacrifice_board"):
			res.SacrificeBoard = val == lua.LTrue
			valid = valid && res.SacrificeBoard
		case lua.LString("summon_self"):
			res.SummonSelf = val == lua.LTrue
			valid = valid && hand && res.SummonSelf
		case lua.LString("opp_token"):
			id, isStr := val.(lua.LString)
			res.OppToken = string(id)
			valid = valid && hand && isStr && id != ""
		case lua.LString("destroy_summoned"):
			res.DestroySummoned = val == lua.LTrue
			valid = valid && !hand && res.DestroySummoned
		default:
			valid = false
		}
	})
	if !valid {
		return engine.ThirdSummonResult{}, bad
	}
	return res, nil
}

// chainTrapResult reads what an opp_effect trap's on_trigger returned: a table whose only key is
// negate = true, a ward ("destroy" or "damage", v39), opp_draw = 1 or 2 (v50), opp_mill = 1..5
// (v70), any mix, or an empty table; anything else is an error. A Từ tay monster's result (hand, v64) may also hold
// deck_lock = true and summon_draw = 1 or 2; on a trap they are errors.
func chainTrapResult(v lua.LValue, hand bool) (engine.ChainTrapResult, error) {
	shape := `{ negate = true }, { ward = "destroy" | "damage" }, { opp_draw = 1 | 2 }, { opp_mill = 1..5 }, a mix or {}`
	if hand {
		shape = `{ negate = true }, { ward = "destroy" | "damage" }, { opp_draw = 1 | 2 }, { opp_mill = 1..5 }, { deck_lock = true }, { summon_draw = 1 | 2 }, a mix or {}`
	}
	bad := fmt.Errorf("must return %s, got %s", shape, v.String())
	t, ok := v.(*lua.LTable)
	if !ok {
		return engine.ChainTrapResult{}, bad
	}
	var res engine.ChainTrapResult
	valid := true
	oneOrTwo := func(val lua.LValue) (int, bool) {
		n, isNum := val.(lua.LNumber)
		if !isNum || float64(n) != math.Trunc(float64(n)) || n < 1 || n > 2 {
			return 0, false
		}
		return int(n), true
	}
	t.ForEach(func(k, val lua.LValue) {
		switch k {
		case lua.LString("negate"):
			if val != lua.LTrue {
				valid = false
				return
			}
			res.Negate = true
		case lua.LString("ward"):
			w, isStr := val.(lua.LString)
			if !isStr || (string(w) != engine.WardDestroy && string(w) != engine.WardDamage) {
				valid = false
				return
			}
			res.Ward = string(w)
		case lua.LString("opp_draw"):
			n, ok := oneOrTwo(val)
			if !ok {
				valid = false
				return
			}
			res.OppDraw = n
		case lua.LString("opp_mill"):
			n, isNum := val.(lua.LNumber)
			if !isNum || float64(n) != math.Trunc(float64(n)) || n < 1 || n > 5 {
				valid = false
				return
			}
			res.OppMill = int(n)
		case lua.LString("deck_lock"):
			if !hand || val != lua.LTrue {
				valid = false
				return
			}
			res.DeckLock = true
		case lua.LString("summon_draw"):
			n, ok := oneOrTwo(val)
			if !hand || !ok {
				valid = false
				return
			}
			res.SummonDraw = n
		default:
			valid = false
		}
	})
	if !valid {
		return engine.ChainTrapResult{}, bad
	}
	return res, nil
}
