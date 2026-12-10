package engine

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxEffectDraw caps one Draw call so a script cannot loop the deck.
const maxEffectDraw = 5

// tokenIDSuffix is how every token id ends, so a token can never share an id with a real card.
const tokenIDSuffix = "_token"

// maxTokenName caps a token's name, counted in characters.
const maxTokenName = 30

// ErrBadToken is returned by SummonToken for a summon the rules do not allow.
var ErrBadToken = errors.New("bad token summon")

// maxATKGain caps one AddATK call.
const maxATKGain = 9

// maxHPPayment is the most HP one PayHP call may pay.
const maxHPPayment = 99

// maxHeal is the most HP one Heal call may restore.
const maxHeal = 99

// ErrBadBuff is returned by AddATK for a gain the rules do not allow.
var ErrBadBuff = errors.New("bad atk gain")

// ErrBadBoost is returned by Boost and SetStanceDefense for a call the rules do not allow.
var ErrBadBoost = errors.New("bad boost")

// ErrBadCounter is returned by AddCounter for a gain the rules do not allow.
var ErrBadCounter = errors.New("bad counter")

// ErrBadSacrifice is returned by SacrificeSelf and Sacrifice when the rules do not allow it.
var ErrBadSacrifice = errors.New("bad sacrifice")

// ErrBadSummon is returned by SummonCard for a summon the rules do not allow.
var ErrBadSummon = errors.New("bad card summon")

// ErrBadPayment is returned when an effect's HP payment is refused; nothing is paid.
var ErrBadPayment = errors.New("bad hp payment")

// ErrBadDiscard is returned by Discard when the rules do not allow it; nothing moves.
var ErrBadDiscard = errors.New("bad discard")

// ErrBadEndAttacks is returned when an effect may not end its unit's attacks.
var ErrBadEndAttacks = errors.New("bad end attacks")

// MaxEffectDamage caps one Damage call; the Lua sandbox rejects a larger n with the same bound.
const MaxEffectDamage = 9

// ErrBadExtraAttack is returned when an effect may not grant an extra attack.
var ErrBadExtraAttack = errors.New("bad extra attack")

// Zone names one of the owner's own card piles an effect may look into or take from.
type Zone string

const (
	ZoneHand Zone = "hand"
	ZoneDeck Zone = "deck"
	// ZoneGrave is the owner's own graveyard (discard), oldest first.
	ZoneGrave Zone = "grave"
)

// EffectAPI is what an effect may do to the game. Every call goes through the
// engine, so an effect cannot bypass the rules or touch hidden state.
type EffectAPI interface {
	// Draw draws up to n cards for p, stops on an empty deck, never loses the
	// game, and returns how many were drawn.
	Draw(p PlayerID, n int) int
	// Offer queues a decision for the card's owner at this step ("" is a first step); a
	// private decision shows its options to the owner only. It works only inside OnDestroyed,
	// OnGraveyard, OnActivate and OnChoice; anywhere else it does nothing. An offer made inside
	// OnChoice is the next step: it opens before every offer already queued.
	Offer(step string, private bool)
	// OfferOpponent (EFX-081) queues a public step like Offer, but the opponent of the card's owner
	// decides it. ChoiceOptions and OnChoice still run for the owner. Same hooks as Offer.
	OfferOpponent(step string)
	// Step is the step of the decision being asked (ChoiceOptions) or answered (OnChoice);
	// "" anywhere else.
	Step() string
	// Private reports whether the decision being asked or answered is private; false anywhere
	// else.
	Private() bool
	// HandCards lists the monsters in the owner's own hand (never a spell, see Presence.Matches)
	// whose name matches and is not in except (exact names): the first card of each distinct id, in first-appearance order. It
	// answers only while Private() is true, since only then are the options it feeds hidden
	// from the opponent; elsewhere it returns nil.
	HandCards(match Presence, except []string) []Card
	// AllHandCards lists every card in the owner's own hand, spells included: the first card of
	// each distinct id, in first-appearance order. Like HandCards it answers only while
	// Private() is true; elsewhere it returns nil.
	AllHandCards() []Card
	// Discard moves the first card with this id from the owner's own hand to the graveyard, with
	// a discard event. It works only inside OnChoice of a decision a cast offered; anywhere else,
	// or for a card not in the hand, it is an error and moves nothing.
	Discard(id string) error
	// DiscardHand moves every card of player p's hand (either seat) to its owner's graveyard, in hand
	// order, one public discard event each (a created card vanishes, EFX-065), and returns how many
	// left the hand (EFX-087, Clean Slate). Their Xuống mộ effects fire as for any discard. Only in an
	// instant spell's on_cast; anywhere else, or after game over, it is an error and moves nothing.
	DiscardHand(p PlayerID) (int, error)
	// NegateOpponentMonsters negates every monster on the opponent's field until the end of this
	// turn, arrivals included, and that opponent takes no battle damage this turn (EFX-080, Royal
	// Edict). Only in an instant spell's on_cast; anywhere else, or after game over, it is an error
	// and changes nothing.
	NegateOpponentMonsters() error
	// SpellCards lists the Phép/Bẫy and environment cards on both fields, public and read-only,
	// in every hook: player 0 then 1, zones "0", "1", "2", then "env". The slice is a fresh copy.
	SpellCards() []SpellRef
	// GraveCards lists the cards of kind in the owner's own graveyard that match, every copy, oldest
	// first (the sandbox folds copies into one entry with a count). kind "" or "monster" lists
	// monsters (Presence.Matches); "spell" and "trap" list that card type; "card" lists everything but
	// tokens and created cards. The zero Presence matches every card of the kind; a non-zero one
	// applies its name, contains or faction test to cards of that kind. An unknown kind lists
	// nothing. The graveyard is public, so it answers in every hook (EFX-049, EFX-092). The slice is a
	// fresh copy.
	GraveCards(kind string, match Presence) []Card
	// Phase is the game's current phase. Read-only, answers in every hook (v32).
	Phase() Phase
	// Current is the player whose turn it is. Read-only, answers in every hook (v64).
	Current() PlayerID
	// SkipBattle takes the Battle phase away for the rest of the current turn (v32): to_battle is no
	// longer legal until the next turn starts, and a battle_skip event is emitted. Only in on_cast;
	// any other hook is an error wrapping ErrBadSkipBattle and changes nothing. After game over it
	// does nothing and returns nil.
	SkipBattle() error
	// DestroySpell sends the spell card in player p's zone ("0"-"2" or "env") to its owner's
	// graveyard with a destroy event carrying the zone. It works only inside OnChoice of a
	// decision a cast offered; anywhere else, a bad player or zone, or an empty zone is an error
	// and moves nothing.
	DestroySpell(p PlayerID, zone string) error
	// DestroyAllMonsters destroys, by effect, every unit on both fields (EFX-055, Cataclysm): a
	// snapshot taken first, the owner's side then the opponent's, each in slot order, each unit
	// only while it is still in its slot, stopping at game over. An effect-immune unit stays (a
	// ward event). Only in on_cast; anywhere else it is an error and destroys nothing. It returns
	// the number destroyed.
	DestroyAllMonsters() (int, error)
	// DeckCards lists the owner's own deck cards of kind (DeckKinds) that pass filter (at most one
	// field set; Tag must be a known tag), one per distinct id, sorted by name (never deck order).
	// Only in a cast gate, an activation gate and the choice hooks of a private decision; nil
	// elsewhere (EFX-055, EFX-058).
	DeckCards(kind string, filter DeckFilter) []Card
	// Mill sends the first monster with id from the owner's deck to their graveyard (Xuống mộ fires);
	// Search puts the first non-token card with id at a random position of their hand, shown to both
	// (the hand index only to the owner). Each shuffles the deck. Mill only in on_choice of a cast
	// decision; Search in on_choice of a cast, destroyed, graveyard, summoned or per_turn decision
	// (EFX-058); anything else moves nothing and is an error.
	Mill(id string) error
	// MillOpponent sends the top n (1-5) cards of the owner's opponent's deck to that player's graveyard,
	// one public mill event each, Xuống mộ firing (EFX-084: Bookworm, Hungry Ghost, Whirlpool). A short
	// deck mills what it holds and never loses. Allowed in the acting hooks (on_destroyed, on_graveyard,
	// on_kill, on_summoned, on_turn_start / opp_turn_start, on_turn_end, on_activate, on_cast, on_choice);
	// anywhere else it is an error and moves nothing. Returns the number milled.
	MillOpponent(n int) (int, error)
	// GraveToDeck shuffles the oldest monster with id from the owner's graveyard into their deck
	// (EFX-066): a public grave_to_deck event, then shuffle. Only in on_choice of a per_turn
	// or cast decision; a missing card, a non-monster or any other hook moves nothing and is an error
	// (ErrBadDeckMove). After game over it does nothing.
	GraveToDeck(id string) error
	// GraveToHand moves the oldest card with id from the owner's graveyard into their hand at a
	// random position (EFX-092; the newest copy under ally_destroyed): a public grave_to_hand event
	// whose hand_idx only the owner keeps. A monster, spell or trap qualifies, never a token or a
	// created card. Only in an instant's on_cast, in on_choice of a cast, destroyed, graveyard, summoned
	// or per_turn decision, or in ally_destroyed; a missing card or any other hook moves nothing and is an error
	// (ErrBadDeckMove). A deck_lock does not stop it. After game over it does nothing.
	GraveToHand(id string) error
	// Recall sends the unit of player in slot back to its owner's hand or deck (Thu hồi, EFX-060):
	// not a destroy. Only in OnChoice of a per_turn or cast decision (ErrBadRecall elsewhere, for
	// a bad player or destination, or an empty slot); after game over it does nothing.
	Recall(player PlayerID, slot int, to RecallTo) error
	Search(id string) error
	// CreateInHand puts a copy of c, marked Created, at a random position of the owner's hand
	// (EFX-065): a public create event whose hand_idx only the owner keeps. c must be a real card
	// (ErrBadCreate for a token); after game over it does nothing and returns -1.
	CreateInHand(c Card) (int, error)
	// DeckCount is the owner's own deck size; public, every hook (v33).
	DeckCount() int
	// RevealTop reveals the owner's top n cards (1..MaxReveal, at most the deck size) to both
	// players, in place: one public reveal event per card, top first. Only in on_cast, and only
	// while no reveal is active; anything else is an error wrapping ErrBadReveal and reveals
	// nothing. After game over it does nothing. The reveal ends (a shuffle of the whole deck, then
	// cleared) once no decision of the revealing card is left (v33).
	RevealTop(n int) error
	// Revealed lists the revealed cards still in place, by position at reveal time, in the choice
	// hooks of a decision whose source card made the reveal; nil anywhere else (v33).
	Revealed() []RevealedCard
	// TakeRevealed moves the card revealed at pos to a random position of the owner's hand with a
	// search event both seats see (its hand index only the owner). Only in on_choice of a cast
	// decision of the revealing card, once per reveal; after game over it does nothing and answers
	// nil; anything else is an error wrapping ErrBadReveal and moves nothing (v33).
	TakeRevealed(pos int) error
	// HandCount is the size of the owner's own hand. It is public, so every hook may read it.
	HandCount() int
	// FreeSlots lists p's empty field slots in ascending order.
	FreeSlots(p PlayerID) []int
	// SummonToken places a token for p in an empty slot. It does not use up the turn's
	// summon, and the token may attack but cannot change stance in the turn it appears.
	SummonToken(p PlayerID, slot int, stance Stance, c Card) error
	// AddATK raises the ATK bonus of the unit that runs the effect by n (1-9), keeping its
	// effective ATK at most MaxATK. It works only inside OnKill and inside OnActivate for a
	// field monster (per_turn); a graveyard activation gets an error. A unit that left the
	// field gains nothing, without an error.
	AddATK(n int) error
	// AddDEF raises the DEF bonus of the unit that runs the effect by n (1-9), keeping its
	// effective DEF at most MaxDEF; event buff, detail "def". Works inside OnKill, a field
	// activation (per_turn) and OnTurnStart, like AddATK; a unit that left gains nothing.
	AddDEF(n int) error
	// Bonus is the stored ATK and DEF gains (ATKBonus, DEFBonus) of the unit running the effect (in a
	// choice hook, the decision's source unit); timed changes are excluded. An error when there is no such unit.
	Bonus() (atk, def int, err error)
	// Turn is the current game turn number, so a script can name an absolute last turn for Boost.
	Turn() int
	// Boost gives the owner's own unit in slot a timed +atk/+def (each 0-9, at least one above 0),
	// active while Turn() <= untilTurn (untilTurn >= Turn()). Only in OnChoice of a cast spell; one
	// buff event per non-zero stat carries until_turn. A finished game changes nothing.
	Boost(slot, atk, def, untilTurn int) error
	// SetStanceDefense puts the owner's own unit in slot in defence (no StanceChanged flag); same hook
	// rule as Boost. A unit already in defence: nothing, no event.
	SetStanceDefense(slot int) error
	// HasCard reports whether the owner's own hand, deck or graveyard holds a monster with this id
	// (a spell is never found). It
	// never looks at the opponent's cards and tells nothing about order or count; an unknown
	// zone is false. Like HandCards it answers only while Private() is true; elsewhere false.
	HasCard(zone Zone, id string) bool
	// SummonCard takes the first monster with this id (never a spell) from the owner's own hand (lowest index),
	// deck (nearest the top) or graveyard (oldest) and places it in the owner's empty slot. It
	// works only inside OnChoice. A deck take reshuffles the deck with the match RNG; a
	// graveyard take shuffles nothing. It ignores the card's
	// cost, does not use up the turn's summon, and the unit may attack but cannot change
	// stance in the turn it appears. A refused summon moves nothing.
	SummonCard(zone Zone, id string, slot int, stance Stance) error
	// SummonSelf takes exactly the graveyard card whose Dưới mộ (from_graveyard) activation runs
	// and places it in the owner's empty slot, by the same rules as SummonCard from the graveyard
	// (no cost, no turn summon, may attack, no stance change that turn, no shuffle). It works
	// only inside that activation's OnActivate and the OnChoice of a decision it offered. A card
	// that is no longer in the graveyard, a full or out-of-range slot or a bad stance is an
	// error and moves nothing; another copy is never taken instead.
	SummonSelf(slot int, stance Stance) error
	// PlaceCard, PlaceSelf and PlaceToken are the short forms of SummonCard, SummonSelf and
	// SummonToken (WEB-023): they queue a placement whose slot (then stance, unless given) the
	// engine asks the owner for in public steps with no skip; the card leaves its zone only when
	// it lands. They work where an offer may open (PlaceSelf: a from_graveyard activation or its
	// on_choice); PlaceToken only on the owner's own field.
	PlaceCard(zone Zone, id string, stance Stance) error
	PlaceSelf(stance Stance) error
	PlaceToken(p PlayerID, c Card, stance Stance) error
	// CountOwnField counts the monsters and tokens on the owner's own field, either stance,
	// that match; excludeSelf leaves out the unit running the hook. It works only inside OnField; elsewhere it returns 0.
	CountOwnField(match Presence, excludeSelf bool) int
	// CountOwnTokens counts the tokens on the owner's own field, either stance (EFX-056); only
	// in on_field, like CountOwnField.
	CountOwnTokens() int
	// Counter is how many counters of kind the unit running the effect carries; in
	// ChoiceOptions / OnChoice, the unit whose activation offered the decision (see SelfSlot),
	// while it is still in its slot. 0 for an unknown kind or when there is no such unit.
	Counter(kind string) int
	// AddCounter gives the unit running the effect one counter of kind (one of CounterKinds),
	// up to counterMax(kind); a gain at the cap changes nothing. It works only inside OnKill and
	// OnTurnEnd; an unknown kind or any other hook gets an error. A unit that left the field gains nothing,
	// without an error.
	AddCounter(kind string) error
	// AddCounterAt gives the owner's own unit in slot one counter of kind, with the same cap
	// and event as AddCounter. It works only in a cast spell's OnChoice; an unknown kind, a slot
	// out of range or empty, or any other hook gets an error. A finished game changes nothing.
	AddCounterAt(kind string, slot int) error
	// Attacked reports whether the field unit running the effect attacked this turn; false
	// when no field unit runs it.
	Attacked() bool
	// SelfSlot is the field slot of the unit whose activation offered the decision being asked
	// (ChoiceOptions) or answered (OnChoice); follow-up steps keep it. It is -1 anywhere else,
	// for a decision a field unit's activation did not offer, and once that unit has left its
	// slot by any other route than SacrificeSelf. After SacrificeSelf it keeps naming the slot,
	// in the rest of that answer and in every later step of the same decision, so a follow-up
	// step can still summon into it (it may hold another unit by then).
	SelfSlot() int
	// SacrificeSelf sends the unit SelfSlot names to its owner's graveyard as a sacrifice: a
	// sacrifice event, no destroy and no Bị phá; Xuống mộ fires. It works only inside OnChoice,
	// once, while that same unit is still in its slot; anything else is an error and moves nothing.
	SacrificeSelf() error
	// Sacrifice sends the owner's unit in slot to its owner's graveyard as a sacrifice, like
	// SacrificeSelf (a sacrifice event, no destroy, no Bị phá, Bất tử does not stop it; Xuống mộ
	// fires, a token vanishes), and returns that card's printed DEF. It works only inside the
	// OnChoice of a per_turn decision; the slot must hold a unit and must not be the slot of the
	// unit whose activation offered the decision. Anything else is an error and moves nothing.
	Sacrifice(slot int) (def int, err error)
	// OwnField lists the owner's own field units (tokens included, either stance) in slot
	// order. It is read-only and answers only inside ChoiceOptions, OnChoice, CanActivate and
	// the cast gate (CanCast); elsewhere it returns nil.
	OwnField() []FieldUnit
	// OppField lists the opponent's field units like OwnField (public: every field unit is face
	// up), with the same hook rule; elsewhere it returns nil (EFX-038).
	OppField() []FieldUnit
	// Equipped is the unit an attaching equip sits on (EFX-061): answers in an equip_attached
	// hook and the choice hooks of a decision it offered, nil elsewhere or once the unit left.
	Equipped() *FieldUnit
	// LockAttack locks the opponent's unit in slot out of attacking until the end of its owner's
	// next turn, with a lock event (EFX-046). Only inside OnChoice of a cast decision; an empty or
	// out-of-range slot is an error and changes nothing; after game over it does nothing.
	LockAttack(slot int) error
	// Merge makes the owner's unit in materialSlot the material of the unit in topSlot (RUL-022,
	// Khắc nhập): the top keeps everything, the material adds its printed ATK and DEF and its
	// effects are off. Only inside OnChoice of a cast decision; both slots must hold a unit, differ
	// and neither may be merged already, else an error and nothing moves.
	Merge(topSlot, materialSlot int) error
	// TakeRandomOppHand moves one uniformly random card of the opponent's hand to the owner's hand
	// and emits the public `steal` event (RUL-021). Only inside the Đầu lượt of a unit; an empty
	// hand (or any other hook) takes nothing and returns false.
	TakeRandomOppHand() (Card, bool)
	// PayHP pays n HP (1-99) of the owner's as an effect's cost, with a cost event like Trả
	// máu. It works only inside OnActivate or OnCast and only while the owner's HP is above n,
	// so it never ends the game; anything else is an error and pays nothing.
	PayHP(n int) error
	// GrantExtraAttack gives the field unit running a per_turn activation one more attack this
	// turn (Unit.ExtraAttacks). Anywhere else, or once the unit has left the field, it is an
	// error.
	GrantExtraAttack() error
	// GrantExtraAttackAt gives the owner's unit in slot (tokens included) one more attack this
	// turn (EFX-035, Declaration of War). Only in the on_choice of a cast decision; anywhere
	// else, or for an empty or out-of-range slot, it is an error and changes nothing.
	GrantExtraAttackAt(slot int) error
	// OwnerHP is the owner's HP. It is public, so every hook may read it, can_activate included.
	OwnerHP() int
	// Heal raises the owner's HP by n (1-99), never above Ruleset.StartHP, and returns the HP
	// actually gained. A gain of 0 emits no event. It works only in OnDestroyed, OnGraveyard,
	// OnKill, OnTurnEnd, OnActivate and OnChoice; in a read-only hook, once the game is over
	// or at 0 HP it gains nothing and returns 0 (the Lua layer raises in the read-only hooks).
	// Under the opponent's heal curse (EFX-090) the would-be gain is dealt as damage instead and
	// it returns 0.
	Heal(n int) int
	// HealOpponent raises the owner's opponent's HP by n (1-99) through the same path as Heal
	// (EFX-075, Borrowed Luck): never above Ruleset.StartHP, the healed seat's own environment
	// heal_bonus applies, its Khi hồi máu monsters trigger, and the heal event names that seat.
	// The same hooks as Heal; anywhere else it gains nothing and returns 0.
	HealOpponent(n int) int
	// MaxHP is the HP cap, Ruleset.StartHP. It is public, so every hook may read it.
	MaxHP() int
	// MaxField is the number of field slots per side, Ruleset.MaxField. It is public, so every
	// hook may read it, can_activate included (where FreeSlots is not available).
	MaxField() int
	// Damage hurts the owner's opponent by n (1-9) through the same path as battle damage
	// (damage event with the source card, hp_zero and game over), and returns the HP the opponent
	// lost in total, any effect-damage bonus that followed included (EFX-089). It works only in
	// OnDestroyed, OnGraveyard, OnKill, OnTurnEnd, OnActivate, OnChoice and an instant spell's
	// OnCast (EFX-088); in a read-only hook or once the game is over it deals nothing and returns 0.
	Damage(n int) int
	// LoseHP (EFX-077) makes the controller of the unit running a controller_turn_start effect lose
	// n HP (1 .. MaxEffectDamage) through the damage path (damage event with the source card,
	// hp_zero and game over), and returns the HP lost in total, any effect-damage bonus included
	// (EFX-089). Not a cost. Anywhere else it returns 0.
	LoseHP(n int) int
	// EndAttacks makes the field unit running a per_turn activation unable to attack for the
	// rest of the turn (Unit.Attacked set, Unit.ExtraAttacks cleared). Anywhere else it is an
	// error; after game over or once the unit left the field it does nothing.
	EndAttacks() error
	// Zone is the Phép/Bẫy zone of the continuous spell whose zone hook runs this call or offered the
	// decision (EFX-062); -1 anywhere else.
	Zone() int
	// ZoneCounter is how many counters of kind that zone carries while the same spell is still in it;
	// 0 otherwise or for an unknown kind.
	ZoneCounter(kind string) int
	// AddZoneCounter adds one counter of kind to that zone, up to counterMax(kind) (a gain at the cap
	// changes nothing), with a counter event carrying the zone. Only in a zone's turn_start, turn_end,
	// activation or choice hook; an unknown kind or any other hook is an error. After game over, or
	// once the spell left, it does nothing.
	AddZoneCounter(kind string) error
	// UseZoneCounter removes one counter of kind from that zone (counter event with the new count)
	// and reports true; false when it has none. Only in a zone's cost, activation or choice hook, and
	// only for a zone kind (false anywhere else, after game over or once the spell left).
	UseZoneCounter(kind string) bool
	// SetZoneCounter sets that zone's count of kind to n (0..counterMax(kind)), with a counter event
	// when it changes. Only in a zone's per_turn activation or its choice; anything else is an error.
	SetZoneCounter(kind string, n int) error
	// Retire sends the zone's own continuous spell to its owner's graveyard, with a public retire
	// event and no destroy event (EFX-069). Only in its ally_destroyed or (EFX-094) turn_start hook
	// while the spell is still in its zone; an error anywhere else, a second time or after game over.
	Retire() error
	// AddSpellCounter adds one counter of kind to the owner's own continuous spell named name (exact
	// English name; the lowest zone when several), up to its max. Only in a field monster's per_turn
	// activation; false there when no such spell or at the max, and anywhere else.
	AddSpellCounter(name, kind string) bool
	// SpellCounter is the count of kind on the owner's own continuous spell named name (the lowest
	// zone), 0 when absent. Read-only, every hook.
	SpellCounter(name, kind string) int
	// Water is the Mực nước level 0..MaxWater (RUL-020); public, read-only, every hook.
	Water() int
	// RaiseWater lifts the Mực nước by n (1..MaxWater, clamped) and returns the new level; after a
	// real rise every unit whose effective DEF is below the level goes back to its owner's hand
	// (except WaterImmune cards). LowerWater drops it and moves nothing. Both change nothing in a
	// read-only hook or after game over; a bad n is an error wrapping ErrBadWater.
	RaiseWater(n int) (int, error)
	LowerWater(n int) (int, error)
}

// ActivationGate is implemented by an Effects that can keep a Mỗi lượt (per_turn) activation
// off the legal actions. The engine type-asserts it; without it every such unit may activate.
type ActivationGate interface {
	// CanActivate reports whether the owner may activate the field unit's per_turn effect now.
	// It must not change the game: its api answers only Counter and Attacked.
	CanActivate(api EffectAPI, owner PlayerID, card Card) bool
}

// FieldBonus is what a Trên sân (on_field) effect gives: Self to its own unit, Others to every
// other unit on its owner's field, tokens included.
type FieldBonus struct {
	Self, Others int
	// SelfDEF is DEF the source unit gives itself (RUL-020), read live like Self; battle uses it.
	SelfDEF int
	// Grants are targeted ATK / Bất tử gifts to other units on the owner's field (EFX-056).
	Grants []AuraGrant
}

// FieldEffects is implemented by an Effects that runs continuous Trên sân (on_field)
// effects. The engine type-asserts it; an Effects without it gives every unit an aura of 0.
type FieldEffects interface {
	// OnField returns the ATK bonuses of a field unit with trigger on_field, read whenever the
	// engine needs the ATK of a unit on that field. It must not change the game.
	OnField(api EffectAPI, owner PlayerID, card Card) FieldBonus
}

// CostEffects is implemented by an Effects that runs a cost hook (RUL-018). The engine
// type-asserts it; without it every activation and cast links at once.
type CostEffects interface {
	// Cost pays the cost of an activation or cast after its activate / cast event and before its
	// link is built, for the trigger that started it. False stops the link: nothing resolves and the
	// mark of an activation stays used, as after a script error. A card without a cost hook returns true.
	Cost(api EffectAPI, owner PlayerID, card Card, trigger string) bool
}

// HealEffects is implemented by an Effects that runs Khi hồi máu (heal) effects. The engine
// type-asserts it; without it no heal effect event is logged and no hook runs.
type HealEffects interface {
	// OnHeal runs for each of the owner's field monsters with trigger heal after the owner
	// gained amount (at least 1) HP, in slot order, tokens skipped. Its api may only Damage.
	OnHeal(api EffectAPI, owner PlayerID, card Card, amount int)
}

// EquipEffects is implemented by an Effects that runs Khi quái được gắn bị phá (equip_destroyed)
// effects (EFX-048). The engine type-asserts it; without it no equip effect event is logged and no
// hook runs.
type EquipEffects interface {
	// OnEquipDestroyed runs for an equip whose monster was destroyed (destroy: battle, Tự huỷ, an
	// effect's destroy), before the equip goes to the graveyard. Its api has the permissions of a
	// Bị phá hook and no source unit.
	OnEquipDestroyed(api EffectAPI, owner PlayerID, equip Card)
}

// EquipAttachEffects is implemented by an Effects that runs Khi gắn (equip_attached) effects
// (EFX-061). The engine type-asserts it; without it nothing fires.
type EquipAttachEffects interface {
	// OnEquipAttached runs for an equip whose cast resolved onto its monster. Its api has no source
	// unit; Equipped answers the monster, in the hook and in the decisions it offers.
	OnEquipAttached(api EffectAPI, owner PlayerID, equip Card)
}

// Effects runs card effects. The engine logs an effect event and calls a hook only for
// a card the runner handles, so a card without an effect leaves no trace in the log.
type Effects interface {
	// Handles reports whether the card with this id has an effect.
	Handles(cardID string) bool
	OnDestroyed(api EffectAPI, owner PlayerID, card Card)
	// OnGraveyard runs when a card with trigger graveyard reaches its owner's graveyard.
	OnGraveyard(api EffectAPI, owner PlayerID, card Card)
	// OnKill runs when a card with trigger kill attacks, destroys the defender in battle
	// and survives.
	OnKill(api EffectAPI, owner PlayerID, card Card)
	// OnActivate runs when the owner activates a card with trigger per_turn (a field monster)
	// or from_graveyard (a graveyard card).
	// trigger is the effect being run, per_turn or from_graveyard.
	OnActivate(api EffectAPI, owner PlayerID, card Card, trigger string)
	// ChoiceOptions returns the answers to a decision the card offered, when it opens.
	// No options drops the offer.
	// trigger is the effect that offered the decision.
	ChoiceOptions(api EffectAPI, owner PlayerID, card Card, trigger string) []ChoiceOption
	// OnChoice applies the answer; id is always one of the options just returned.
	OnChoice(api EffectAPI, owner PlayerID, card Card, trigger, id string)
	// OnTurnEnd runs at the start of the owner's End phase for each of the owner's field
	// monsters with trigger turn_end, after the own_turn_end self-destructs, in slot order.
	OnTurnEnd(api EffectAPI, owner PlayerID, card Card)
	// OnAttack runs when a monster with trigger attack attacks a monster and a battle follows
	// (not on a direct attack, not when the target destroyed itself on targeted). It returns
	// what the attacked monster fights at in that battle only. It must not change the game.
	OnAttack(api EffectAPI, owner PlayerID, card Card) AttackMod
	// OnCast runs when the owner casts an instant spell, after it left the hand and before it
	// reaches the graveyard.
	OnCast(api EffectAPI, owner PlayerID, card Card)
}

// AttackMod is a battle modifier: TargetATK and TargetDEF (Khi tấn công) are added to the
// attacked monster's effective ATK and DEF, AttackerATK (a trap) to the attacker's effective ATK,
// for one battle, each result floored at 0. Each value is MinAttackMod..0.
type AttackMod struct {
	TargetATK, TargetDEF int
	AttackerATK          int
}

// AttackSide is one monster of a declared attack as a trap sees it: its slot, card id, name,
// faction ("" for a token) and, for the attacker, its effective ATK.
type AttackSide struct {
	Slot int
	// Owner is the player whose card it is (a foreign unit stands on the other seat's field, RUL-021).
	Owner             int
	ID, Name, Faction string
	ATK               int
	// Flying is the unit's effective Bay, an equip's grant included (EFX-064, EFX-061); a trap reads it on the attacker.
	Flying bool
}

// AttackInfo is a declared attack: the attacker and the targeted monster, nil on a direct attack.
type AttackInfo struct {
	Attacker AttackSide
	Target   *AttackSide
}

// SummonEffects is implemented by an Effects that runs the summoned trigger. The engine
// type-asserts it, as for CastGate; without it that trigger never fires.
type SummonEffects interface {
	// OnSummoned runs after a monster was placed by a normal summon.
	OnSummoned(api EffectAPI, owner PlayerID, card Card)
}

// TurnStartEffects is implemented by an Effects that runs the turn_start trigger (Đầu lượt,
// EFX-050). The engine type-asserts it, as for CastGate; without it that trigger never fires.
type TurnStartEffects interface {
	// OnTurnStart runs at its owner's turn start, after the draw and before Main 1, for each of the
	// owner's field monsters that lists turn_start, then for the owner's environment if it lists it
	// (EFX-071; no unit there). It has OnTurnEnd's powers: no offer.
	OnTurnStart(api EffectAPI, owner PlayerID, card Card)
}

// ControllerTurnStartEffects is implemented by an Effects that runs the controller_turn_start
// trigger (Đầu lượt của người điều khiển, EFX-077), asserted like TurnStartEffects.
type ControllerTurnStartEffects interface {
	// OnControllerTurnStart runs at the turn start of the player whose field holds the unit (its
	// controller), after that player's turn_start units, for each non-token unit there that lists
	// controller_turn_start, in slot order; owner is the card's owner. Đầu lượt's powers, plus LoseHP.
	OnControllerTurnStart(api EffectAPI, owner PlayerID, card Card)
}

// OppTurnStartEffects is implemented by an Effects that runs the opp_turn_start trigger (Đầu lượt
// của đối thủ, EFX-071), asserted like TurnStartEffects; without it that trigger never fires.
type OppTurnStartEffects interface {
	// OnOppTurnStart runs for an environment at its owner's opponent's turn start, after that
	// player's own Đầu lượt effects. owner is the environment's owner. Đầu lượt's powers, no unit.
	OnOppTurnStart(api EffectAPI, owner PlayerID, card Card)
}

// ZoneEffects is implemented by an Effects that runs the effects of a continuous spell in a
// Phép/Bẫy zone (EFX-062). The engine type-asserts it, as for TurnStartEffects; without it no zone
// hook runs and no zone activates. Its hooks have no source unit; api.Zone() names the zone.
type ZoneEffects interface {
	// OnZoneTurnStart runs at the owner's turn start, after the monsters' and the environments' Đầu lượt
	// hooks (EFX-071), for each own
	// continuous spell that lists turn_start, in zone order. No offer.
	OnZoneTurnStart(api EffectAPI, owner PlayerID, card Card, zone int)
	// OnZoneTurnEnd runs in the owner's End phase, after the monsters' Cuối lượt hooks and before the
	// upkeep tick, for each own continuous spell that lists turn_end, in zone order. No offer.
	OnZoneTurnEnd(api EffectAPI, owner PlayerID, card Card, zone int)
	// OnZoneActivate runs when the owner activates the zone's per_turn effect (activate:zone:<n>).
	OnZoneActivate(api EffectAPI, owner PlayerID, card Card, zone int)
	// CanActivateZone is the optional read-only gate of that activation (no gate = true).
	CanActivateZone(api EffectAPI, owner PlayerID, card Card, zone int) bool
}

// AllyDestroyedEffects is implemented by an Effects that runs a continuous spell's Khi quái của bạn
// bị phá (EFX-069). The engine type-asserts it; without it the trigger never fires. owner is the
// spell's owner, zone its zone, destroyed the unit that left its field (slot, id, name, faction).
// The hook runs with Cuối lượt's powers on the zone (no offer) plus Retire.
type AllyDestroyedEffects interface {
	OnAllyDestroyed(api EffectAPI, owner PlayerID, card Card, zone int, destroyed AttackSide)
}

// SpecialSummonInfo is an opponent's Special Summon as a continuous spell's opp_special_summon
// hook reads it (EFX-082): Count is the summoner's Special Summons this turn, this one included;
// Card the summoned card (Faction "" for a token); OppTurn whether it is the summoner's turn.
type SpecialSummonInfo struct {
	Count   int
	Card    LinkCard
	OppTurn bool
}

// OppSpecialSummonEffects is implemented by an Effects that runs a continuous spell's Khi đối thủ
// Triệu hồi ĐB (EFX-082). The engine type-asserts it; without it the trigger never fires. owner is
// the spell's owner, zone its zone. The hook runs with Đầu lượt's powers on the zone (no offer).
type OppSpecialSummonEffects interface {
	OnOppSpecialSummon(api EffectAPI, owner PlayerID, card Card, zone int, ev SpecialSummonInfo)
}

// TrapEffects is implemented by an Effects that runs set traps. The engine type-asserts it;
// without it no trap ever fires.
type TrapEffects interface {
	// CanTrigger reports whether the owner's face-down trap may answer this attack. It must
	// not change the game.
	CanTrigger(api EffectAPI, owner PlayerID, card Card, ev AttackInfo) bool
	// OnTrigger runs when the owner fires the trap and returns what it does to the attack. It
	// must not change the game: the engine applies the result.
	OnTrigger(api EffectAPI, owner PlayerID, card Card, ev AttackInfo) TrapResult
}

// TrapResult is what a fired attack trap does: AttackerATK lowers the attacker's effective ATK
// for that battle (MinAttackMod..0), Redirect lists the trap owner's slots the attack may be
// moved to (EFX-035): the engine keeps only slots holding a unit other than the original
// target, picks the only one at once, or asks the owner with a public decision.
// Cancel (EFX-034) cancels the attack instead: it counts as the attacker's attack and nothing of
// it happens; AttackerATK and Redirect are then ignored. AttackerStance, read only with Cancel,
// sends the attacker to that stance (StanceDefense; empty = no change).
type TrapResult struct {
	AttackerATK int
	// TargetDEF (1..9) is added to the attacked monster's DEF in that battle only; ignored on a
	// direct attack, invalid with Cancel or Redirect (EFX-059).
	TargetDEF      int
	Redirect       []int
	Cancel         bool
	AttackerStance Stance
	// DestroyAttacker (EFX-064) destroys the attacker by effect, alone or with Cancel (first the
	// cancel, then the destroy). Invalid with a non-zero AttackerATK or TargetDEF or a non-empty
	// Redirect: the engine then ignores the whole result.
	DestroyAttacker bool
	// Ward (EFX-055) sets the trap owner's turn-wide ward when the trap's link resolves:
	// WardDestroy or WardDamage, "" = none. Alone or with AttackerATK; ignored with Cancel,
	// Redirect, TargetDEF or DestroyAttacker.
	Ward string
	// AttackerTo (EFX-060) is Thu hồi of the attacker, to RecallHand or RecallDeck, "" = none; the
	// attack is then not resumed. Invalid with Cancel, Redirect, AttackerATK, TargetDEF,
	// DestroyAttacker or Ward (the Lua side rejects those).
	AttackerTo RecallTo
	// Draw (EFX-073, 1..2) is how many cards the trap's owner draws once the result is applied.
	Draw int
	// Token (EFX-070) is a declared token id the trap's owner places once the result is applied,
	// through the engine placement steps (queued like any placement, so it opens after the
	// attack's own steps); "" = none. TokenCard is that token as the effects layer built it from
	// the token data (name, ATK/DEF, printing); its ID must equal Token.
	Token     string
	TokenCard Card
	// LockAttacker (EFX-070) locks the attacker out of attacking through the end of its owner's
	// next turn (AttackLockTurn = turn + 2), after the cancel, if it is still the same unit in its
	// slot. Invalid with AttackerTo or DestroyAttacker: the engine then ignores the whole result.
	LockAttacker bool
	// Summon (EFX-070) is the id of a monster the trap's owner Triệu hồi ĐB from hand or deck; the
	// paused attack then moves onto it. "" = none. Invalid with Cancel, Redirect, AttackerTo,
	// DestroyAttacker or Ward: the engine then ignores the whole result.
	Summon string
}

// ThirdSummonResult is what a third-summon link (EFX-078) returns, applied by the engine when the
// link resolves, in this order: SacrificeBoard (EFX-079) sacrifices every unit on both fields;
// SummonSelf (a hand card only) Special Summons the card from its owner's graveyard; OppToken (a
// hand card only) puts one token of that id on the opponent's field, OppTokenCard being that token
// as the effects layer built it (its ID must equal OppToken). DestroySummoned (a trap only)
// destroys every unit the turn player controls that was summoned this turn. A key on the wrong
// kind of card refuses the whole result: nothing applies (the effects layer reports it as a script
// error).
type ThirdSummonResult struct {
	SacrificeBoard, SummonSelf, DestroySummoned bool
	OppToken                                    string
	OppTokenCard                                Card
}

// ThirdSummonEffects is implemented by an Effects that runs the cards answering the third-summon
// window (EFX-078): a hand card with from_hand and a set trap with opp_third_summon. The engine
// type-asserts it; without it the window never opens.
type ThirdSummonEffects interface {
	// CanTriggerThirdSummon reports whether the owner's hand card or face-down trap may answer the
	// window. It must not change the game.
	CanTriggerThirdSummon(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) bool
	// OnTriggerThirdSummon runs when the card's link resolves and returns what it does. It must
	// not change the game: the engine applies the result. An error applies nothing.
	OnTriggerThirdSummon(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) (ThirdSummonResult, error)
}

// SummonInfo is a Triệu hồi thường a summon trap may answer: the monster just placed (its
// effective ATK included; a token never has a faction).
type SummonInfo struct {
	Summoned AttackSide
}

// What a summon trap does to the monster just summoned (SummonTrapResult.Action).
const (
	SummonTrapReturn  = "return"  // back to its owner's hand, at a random position (as Thu hồi)
	SummonTrapDestroy = "destroy" // destroyed: Bị phá, then the graveyard and Xuống mộ
	// SummonTrapSleep (EFX-070): to Phòng thủ and locked out of attacking through the end of its
	// owner's next turn (AttackLockTurn = turn + 2).
	SummonTrapSleep = "sleep"
	// SummonTrapRevealSets (EFX-063, Hoả Nhãn Kim Tinh): every face-down card of the summoner is
	// shown to both seats until it leaves its zone (it still fires).
	SummonTrapRevealSets = "reveal_sets"
)

// SummonTrapResult is what a fired summon trap does; an empty Action does nothing.
type SummonTrapResult struct {
	Action string
}

// SummonTrapEffects is implemented by an Effects that runs Khi đối thủ Triệu hồi thường traps
// (EFX-033). The engine type-asserts it; without it no summon window ever opens.
type SummonTrapEffects interface {
	// CanTriggerSummon reports whether the owner's face-down trap may answer this summon. It
	// must not change the game.
	CanTriggerSummon(api EffectAPI, owner PlayerID, card Card, ev SummonInfo) bool
	// OnTriggerSummon runs when the owner fires the trap and returns what happens to the
	// summoned monster. It must not change the game: the engine applies the result.
	OnTriggerSummon(api EffectAPI, owner PlayerID, card Card, ev SummonInfo) SummonTrapResult
}

// BattleDestroyInfo is a battle destroy an ally_battle_destroyed trap may answer (EFX-064): the
// owner's monster the battle destroyed (already in the graveyard; no ATK) and the monster that
// destroyed it, still on the field, with its effective ATK. Only public data; a token never has a
// faction.
type BattleDestroyInfo struct {
	Destroyed AttackSide
	Killer    AttackSide
}

// BattleDestroyResult is what a fired ally_battle_destroyed trap does: DestroyKiller destroys the
// killer by effect (Arcane Ward keeps it; Bất tử never saves). The zero value does nothing.
type BattleDestroyResult struct {
	DestroyKiller bool
	// Damage (EFX-091, Backfire): effect damage to the trap owner's opponent, 1..MaxEffectDamage, through
	// the normal effect-damage path; zero = none. It may stand with DestroyKiller (the destroy goes first).
	Damage int
}

// BattleDestroyTrapEffects is implemented by an Effects that runs ally_battle_destroyed traps
// (EFX-064). The engine type-asserts it; without it no battle-destroy window ever opens.
type BattleDestroyTrapEffects interface {
	// CanTriggerBattleDestroyed reports whether the owner's face-down trap may answer this battle
	// destroy. It must not change the game.
	CanTriggerBattleDestroyed(api EffectAPI, owner PlayerID, card Card, ev BattleDestroyInfo) bool
	// OnTriggerBattleDestroyed runs when the trap's link resolves and returns what it does. It
	// must not change the game: the engine applies the result.
	OnTriggerBattleDestroyed(api EffectAPI, owner PlayerID, card Card, ev BattleDestroyInfo) BattleDestroyResult
}

// MinAttackMod is the lowest value of an AttackMod field.
const MinAttackMod = -9

// Option configures a Game at New.
type Option func(*Game)

// WithEffects turns on card effects; without it no card has any.
func WithEffects(e Effects) Option { return func(g *Game) { g.effects = e } }

// hookKind is the hook an effectAPI was handed to; it limits what the hook may do.
type hookKind int

const (
	hookDestroyed hookKind = iota // may draw, summon tokens and offer
	hookGraveyard                 // may draw, summon tokens and offer
	hookOptions                   // read-only: may only look at free slots and, when private, the owner's own hand/deck
	hookChoice                    // may draw, summon tokens, summon a card from the owner's hand/deck (SummonCard), summon a Dưới mộ source (SummonSelf), offer the next step and, in a cast choice, add a counter to a chosen unit (AddCounterAt)
	hookKill                      // may draw, summon tokens, raise its own unit's ATK and add counters to it
	hookActivate                  // may draw, summon tokens and offer; a field source may also raise its ATK, a graveyard source summon itself (SummonSelf)
	hookField                     // read-only: may only count the owner's own field (CountOwnField)
	hookTurnEnd                   // may draw, summon tokens and add counters to its own unit; no offer
	hookGate                      // read-only: may only read its own unit's counters (Counter) and Attacked
	hookAttack                    // read-only: returns the Khi tấn công modifier; may draw or summon nothing
	hookCast                      // an instant spell's cast: may draw, summon tokens, heal, pay HP (PayHP) and offer
	hookCastGate                  // read-only: may only read public counts (HandCount, OwnerHP, MaxHP) and the owner's own field (OwnField), plus its own deck (DeckCards) and hand or deck (HasCard, EFX-093)
	hookTrap                      // read-only: a trap's answer to an attack; returns its modifier
	hookTrapGate                  // read-only: whether a set trap may answer an attack
	hookSummoned                  // a normal summon's trigger: may draw, summon tokens, heal, damage and offer
	hookHeal                      // a monster's reaction to its owner's healing: may only Damage; Heal is refused (loop guard)
	hookTurnStart                 // Đầu lượt (EFX-050): the powers of hookTurnEnd (draw, summon tokens, add counters to its own unit, heal, damage); no offer
	hookCost                      // an effect's cost, paid before its link (RUL-018): may pay HP (PayHP), sacrifice itself (SacrificeSelf), end its attacks (EndAttacks), skip the battle (SkipBattle, a cast) and read; nothing else acts
)

// effectAPI is the EffectAPI handed to one hook call, with the card that runs it. For a
// kill hook or a field activation, slot and unit name the field unit that runs it; a
// graveyard activation has slot -1 and no unit.
type effectAPI struct {
	g     *Game
	hook  hookKind
	owner PlayerID
	card  Card
	slot  int
	unit  *Unit
	// trigger is the effect this call runs for; a queued offer keeps it.
	trigger string
	// step and private describe the decision a choice hook asks or answers; zero elsewhere.
	step    string
	private bool
	// src is the field unit whose activation offered the decision (nil when none): an offer made
	// in a field activation records it, and follow-up offers made in OnChoice inherit it.
	src *selfSource
	// grave is the graveyard card whose Dưới mộ activation runs this call or offered the
	// decision (nil when none): set by a from_graveyard activation, inherited by its offers.
	grave *graveSource
	// zone is the continuous spell whose zone hook runs this call or offered the decision (nil when
	// none, EFX-062); its offers inherit it.
	zone *zoneSource
	// equip is the unit an equip_attached hook (or a decision it offered) is about (EFX-061).
	equip *equipSource
	// controller is the player whose field holds the unit of a controller_turn_start call (EFX-077);
	// nil elsewhere. LoseHP hits them.
	controller *PlayerID
}

// equipSource names the monster an attaching equip is on: identity, so a unit that left (or a
// new one in its slot) answers nil.
type equipSource struct {
	owner PlayerID
	slot  int
	unit  *Unit
}

// Equipped answers the unit the equip being attached sits on (EFX-061), nil once it left.
func (a effectAPI) Equipped() *FieldUnit {
	e := a.equip
	if e == nil || !validPlayer(e.owner) || e.slot < 0 || e.slot >= len(a.g.fields[e.owner]) || a.g.fields[e.owner][e.slot] != e.unit || e.unit == nil {
		return nil
	}
	// hookKill: an equip's Tiêu diệt (CRD-022) names the killer it is attached to.
	if a.hook != hookDestroyed && a.hook != hookOptions && a.hook != hookChoice && a.hook != hookKill {
		return nil
	}
	faction := e.unit.Card.Faction
	if e.unit.Card.Token {
		faction = ""
	}
	return &FieldUnit{Slot: e.slot, ID: e.unit.Card.ID, Name: e.unit.Card.Name, DEF: e.unit.Card.DEF, Faction: faction}
}

// graveSource is the graveyard card a Dưới mộ activation runs for: its index in its owner's
// discard and the card. It is shared by pointer between the activation's api, the offers it
// makes and the decisions they open. dropGraveMark keeps idx on the card when an earlier card
// leaves the graveyard and sets it to -1 when the card itself leaves; appends never shift it.
type graveSource struct {
	owner PlayerID
	idx   int
	card  Card
}

// selfSource is the field unit a decision came from. It is shared by pointer between an
// answer's api and the offers it makes, so SacrificeSelf is seen by every later call.
type selfSource struct {
	unit *Unit
	slot int
	// sacrificed is set once SacrificeSelf took the unit out; the slot stays SelfSlot.
	sacrificed bool
}

func validPlayer(p PlayerID) bool { return p == 0 || p == 1 }

func (a effectAPI) Draw(p PlayerID, n int) int {
	if !validPlayer(p) || a.hook == hookOptions || a.hook == hookField || a.hook == hookGate || a.hook == hookAttack || a.hook == hookCastGate || a.hook == hookTrap || a.hook == hookTrapGate || a.hook == hookHeal || a.hook == hookCost {
		return 0
	}
	n = min(max(n, 0), maxEffectDraw)
	drawn := 0
	for ; drawn < n; drawn++ {
		if !a.g.effectDraw(p) {
			break
		}
	}
	return drawn
}

func (a effectAPI) Offer(step string, private bool) {
	if a.hook != hookDestroyed && a.hook != hookGraveyard && a.hook != hookActivate && a.hook != hookChoice && a.hook != hookCast && a.hook != hookSummoned {
		return
	}
	src := a.src
	if a.hook == hookActivate && a.unit != nil && a.slot >= 0 {
		src = &selfSource{unit: a.unit, slot: a.slot}
	}
	a.g.offers = append(a.g.offers, offer{owner: a.owner, card: a.card, trigger: a.trigger, step: step, private: private, src: src, grave: a.grave, zone: a.zone, equip: a.equip})
}

func (a effectAPI) OfferOpponent(step string) {
	n := len(a.g.offers)
	a.Offer(step, false)
	if len(a.g.offers) > n {
		a.g.offers[n].byOpponent = true
	}
}

func (a effectAPI) Step() string {
	if a.hook != hookOptions && a.hook != hookChoice {
		return ""
	}
	return a.step
}

func (a effectAPI) Private() bool {
	return (a.hook == hookOptions || a.hook == hookChoice) && a.private
}

func (a effectAPI) HandCards(match Presence, except []string) []Card {
	if !a.Private() || !validPlayer(a.owner) {
		return nil
	}
	var out []Card
	for _, c := range a.g.hands[a.owner] {
		if !match.Matches(c) || slices.Contains(except, c.Name) || slices.ContainsFunc(out, func(o Card) bool { return o.ID == c.ID }) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (a effectAPI) GraveCards(kind string, match Presence) []Card {
	if !validPlayer(a.owner) {
		return nil
	}
	var kindOK func(Card) bool
	switch kind {
	case "", "monster":
		kindOK = Card.IsMonster
	case "spell":
		kindOK = Card.IsSpell
	case "trap":
		kindOK = Card.IsTrap
	case "card":
		kindOK = func(c Card) bool { return !c.Token && !c.Created }
	default:
		return nil
	}
	// The zero Presence means every card of the kind (v32). For monsters a filter is Presence.Matches
	// itself; for the other kinds the same name / contains / faction test runs on that kind's cards.
	all := match == Presence{}
	monsters := kind == "" || kind == "monster"
	var out []Card
	for _, c := range a.g.discard[a.owner] {
		switch {
		case all && !kindOK(c):
			continue
		case !all && monsters && !match.Matches(c):
			continue
		case !all && !monsters && (!kindOK(c) || !match.matchesAny(c)):
			continue
		}
		out = append(out, c)
	}
	return out
}

func (a effectAPI) AllHandCards() []Card {
	if !a.Private() || !validPlayer(a.owner) {
		return nil
	}
	var out []Card
	for _, c := range a.g.hands[a.owner] {
		if slices.ContainsFunc(out, func(o Card) bool { return o.ID == c.ID }) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (a effectAPI) Discard(id string) error {
	g := a.g
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return fmt.Errorf("%w: only allowed in on_choice of a cast", ErrBadDiscard)
	case g.over || !validPlayer(a.owner):
		return fmt.Errorf("%w: game over", ErrBadDiscard)
	}
	i := slices.IndexFunc(g.hands[a.owner], func(c Card) bool { return c.ID == id })
	if i < 0 {
		return fmt.Errorf("%w: no %q in the hand", ErrBadDiscard, id)
	}
	c := g.hands[a.owner][i]
	g.hands[a.owner] = append(g.hands[a.owner][:i:i], g.hands[a.owner][i+1:]...)
	g.emit(Event{Player: a.owner, Type: EvDiscard, Card: &c})
	g.toGraveyard(a.owner, c)
	return nil
}

// ErrBadDiscardHand is returned by DiscardHand when the rules do not allow it; nothing moves.
var ErrBadDiscardHand = errors.New("bad discard_hand")

func (a effectAPI) DiscardHand(p PlayerID) (int, error) {
	g := a.g
	switch {
	case a.hook != hookCast:
		return 0, fmt.Errorf("%w: only allowed in on_cast", ErrBadDiscardHand)
	case g.over:
		return 0, fmt.Errorf("%w: game over", ErrBadDiscardHand)
	case !validPlayer(p):
		return 0, fmt.Errorf("%w: bad player %d", ErrBadDiscardHand, p)
	}
	hand := g.hands[p]
	g.hands[p] = nil
	for _, c := range hand {
		g.emit(Event{Player: p, Type: EvDiscard, Card: &c})
		g.toGraveyard(p, c)
	}
	return len(hand), nil
}

// SpellRef is one entry of EffectAPI.SpellCards: a spell card on a field and its zone.
type SpellRef struct {
	Player PlayerID
	Zone   string // "0"-"2" (Phép/Bẫy slot) or ZoneEnv
	ID     string
	Name   string
	// FaceDown is true for a set trap; its ID and Name are blank for both sides.
	FaceDown bool
}

func (a effectAPI) SpellCards() []SpellRef {
	var out []SpellRef
	for p := PlayerID(0); p < 2; p++ {
		for z, s := range a.g.spells[p] {
			if s == nil {
				continue
			}
			var ref SpellRef
			if s.FaceDown && !a.g.setVisible(p, z) {
				ref = SpellRef{Player: p, Zone: strconv.Itoa(z), FaceDown: true}
			} else if s.FaceDown {
				ref = SpellRef{Player: p, Zone: strconv.Itoa(z), ID: s.Card.ID, Name: s.Card.Name, FaceDown: true}
			} else {
				ref = SpellRef{Player: p, Zone: strconv.Itoa(z), ID: s.Card.ID, Name: s.Card.Name}
			}
			out = append(out, ref)
		}
		if env := a.g.envs[p]; env != nil {
			out = append(out, SpellRef{Player: p, Zone: ZoneEnv, ID: env.ID, Name: env.Name})
		}
	}
	return out
}

func (a effectAPI) Phase() Phase { return a.g.phase }

// ErrBadSkipBattle is returned by SkipBattle outside on_cast; nothing changes.
var ErrBadSkipBattle = errors.New("bad skip_battle")

func (a effectAPI) SkipBattle() error {
	g := a.g
	switch {
	case a.hook != hookCast && !(a.hook == hookCost && a.trigger == TriggerCast):
		return fmt.Errorf("%w: only allowed in on_cast or the cost of a cast", ErrBadSkipBattle)
	case g.over || !validPlayer(a.owner):
		return nil
	}
	g.noBattle = true
	card := a.card
	g.emit(Event{Player: a.owner, Type: EvBattleSkip, Card: &card})
	return nil
}

// ErrBadDestroyMonsters is returned by DestroyAllMonsters outside on_cast; nothing moves.
var ErrBadDestroyMonsters = errors.New("bad destroy_all_monsters")

func (a effectAPI) DestroyAllMonsters() (int, error) {
	g := a.g
	if a.hook != hookCast || !validPlayer(a.owner) {
		return 0, fmt.Errorf("%w: only allowed in on_cast", ErrBadDestroyMonsters)
	}
	type target struct {
		p    PlayerID
		slot int
		u    *Unit
	}
	var snap []target
	for _, p := range []PlayerID{a.owner, other(a.owner)} {
		for slot, u := range g.fields[p] {
			if u != nil {
				snap = append(snap, target{p, slot, u})
			}
		}
	}
	n := 0
	for _, t := range snap {
		if g.over {
			break
		}
		if g.fields[t.p][t.slot] == t.u && g.destroyByEffect(t.p, t.slot) {
			n++
		}
	}
	return n, nil
}

// ErrBadDestroySpell is returned by DestroySpell when the rules do not allow it; nothing moves.
var ErrBadDestroySpell = errors.New("bad destroy_spell")

func (a effectAPI) DestroySpell(p PlayerID, zone string) error {
	g := a.g
	switch {
	// Lua API v58 (CRD-029, Typhoon): a cast's on_cast too.
	case !(a.hook == hookCast && a.trigger == TriggerCast) && (a.hook != hookChoice || (a.trigger != TriggerCast && a.trigger != TriggerPerTurn)):
		return fmt.Errorf("%w: only allowed in on_cast, or in on_choice of a cast or a per_turn effect", ErrBadDestroySpell)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadDestroySpell)
	case !validPlayer(p):
		return fmt.Errorf("%w: bad player %d", ErrBadDestroySpell, p)
	}
	z := -1
	if zone != ZoneEnv {
		if len(zone) != 1 || zone[0] < '0' || int(zone[0]-'0') >= len(g.spells[p]) {
			return fmt.Errorf("%w: bad zone %q", ErrBadDestroySpell, zone)
		}
		z = int(zone[0] - '0')
	}
	if (z < 0 && g.envs[p] == nil) || (z >= 0 && g.spells[p][z] == nil) {
		return fmt.Errorf("%w: zone %q is empty", ErrBadDestroySpell, zone)
	}
	g.destroySpellZone(p, z)
	return nil
}

func (a effectAPI) HandCount() int {
	if !validPlayer(a.owner) {
		return 0
	}
	return len(a.g.hands[a.owner])
}

func (a effectAPI) FreeSlots(p PlayerID) []int {
	if !validPlayer(p) || a.hook == hookGate || a.hook == hookCastGate {
		return nil
	}
	return a.g.freeSlots(p)
}

func (a effectAPI) SummonToken(p PlayerID, slot int, stance Stance, c Card) error {
	switch {
	case a.hook == hookOptions:
		return fmt.Errorf("%w: not allowed while listing options", ErrBadToken)
	case a.hook == hookField:
		return fmt.Errorf("%w: not allowed in on_field", ErrBadToken)
	case a.hook == hookGate:
		return fmt.Errorf("%w: not allowed in can_activate", ErrBadToken)
	case a.hook == hookAttack:
		return fmt.Errorf("%w: not allowed in on_attack", ErrBadToken)
	case a.hook == hookCastGate:
		return fmt.Errorf("%w: not allowed in can_cast", ErrBadToken)
	case a.hook == hookTrap || a.hook == hookTrapGate:
		return fmt.Errorf("%w: not allowed in a trap hook", ErrBadToken)
	case a.hook == hookHeal:
		return fmt.Errorf("%w: not allowed in a heal effect", ErrBadToken)
	case a.hook == hookCost:
		return fmt.Errorf("%w: not allowed in a cost", ErrBadToken)
	case a.g.over:
		return fmt.Errorf("%w: game over", ErrBadToken)
	case !validPlayer(p):
		return fmt.Errorf("%w: player %d", ErrBadToken, p)
	case slot < 0 || slot >= len(a.g.fields[p]) || a.g.fields[p][slot] != nil:
		return fmt.Errorf("%w: slot %d is not empty or out of range", ErrBadToken, slot)
	case stance != StanceAttack && stance != StanceDefense:
		return fmt.Errorf("%w: stance %q", ErrBadToken, stance)
	case c.ATK < 0 || c.ATK > 99 || c.DEF < 0 || c.DEF > 99:
		return fmt.Errorf("%w: stats out of range 0-99", ErrBadToken)
	case len(c.ID) <= len(tokenIDSuffix) || !strings.HasSuffix(c.ID, tokenIDSuffix):
		return fmt.Errorf("%w: id %q must end in %q", ErrBadToken, c.ID, tokenIDSuffix)
	case c.Name == "" || utf8.RuneCountInString(c.Name) > maxTokenName:
		return fmt.Errorf("%w: name must be 1-%d characters", ErrBadToken, maxTokenName)
	}
	tok := Card{ID: c.ID, Name: c.Name, ATK: c.ATK, DEF: c.DEF, Printing: c.Printing, Token: true, Hatch: c.Hatch} // Printing is display-only; Hatch (EFX-057) rides along
	a.g.placeEffectUnit(p, slot, stance, tok, "", a.owner)
	return nil
}

// placeEffectUnit puts a unit an effect summoned in p's empty slot and logs the summon.
// It does not use the turn's summon. The unit may attack in the turn it appears but
// cannot change stance in it. from is the summon event's From. by is the summoner, the owner of the
// effect (EFX-082): a token an effect puts on the opponent's field is still by's Special Summon.
func (g *Game) placeEffectUnit(p PlayerID, slot int, stance Stance, c Card, from string, by PlayerID) {
	g.fields[p][slot] = &Unit{Card: c, Stance: stance, SummonedTurn: g.turn, StanceChanged: true}
	s := slot
	g.emit(Event{Player: p, Type: EvSummon, Card: &c, Slot: &s, Detail: string(stance), From: from})
	g.noteSpecialSummon(by, c)
	g.noteFollow(p, by, c, false)
}

func (a effectAPI) AddATK(n int) error {
	switch {
	case a.hook != hookKill && a.hook != hookActivate && a.hook != hookTurnStart:
		return fmt.Errorf("%w: only allowed in a kill, turn_start or field activation effect", ErrBadBuff)
	case a.hook == hookActivate && (a.unit == nil || a.slot < 0):
		return fmt.Errorf("%w: a graveyard activation has no unit to raise", ErrBadBuff)
	case a.hook == hookTurnStart && a.unit == nil:
		return fmt.Errorf("%w: an environment has no unit to raise", ErrBadBuff)
	case n < 1 || n > maxATKGain:
		return fmt.Errorf("%w: n must be 1-%d, got %d", ErrBadBuff, maxATKGain, n)
	}
	g := a.g
	if g.over || a.unit == nil || a.slot < 0 || a.slot >= len(g.fields[a.owner]) || g.fields[a.owner][a.slot] != a.unit {
		return nil // the unit left the field
	}
	u := a.unit
	before := u.EffectiveATK()
	u.ATKBonus = max(min(u.ATKBonus+n, MaxATK-u.Card.ATK), u.ATKBonus)
	gained := u.EffectiveATK() - before
	if gained <= 0 {
		return nil
	}
	c, s := u.Card, a.slot
	g.emit(Event{Player: a.owner, Type: EvBuff, Card: &c, Slot: &s, Amount: gained, Detail: "atk"})
	return nil
}

func (a effectAPI) AddDEF(n int) error {
	switch {
	case a.hook != hookKill && a.hook != hookActivate && a.hook != hookTurnStart:
		return fmt.Errorf("%w: only allowed in a kill, turn_start or field activation effect", ErrBadBuff)
	case a.hook == hookActivate && (a.unit == nil || a.slot < 0):
		return fmt.Errorf("%w: a graveyard activation has no unit to raise", ErrBadBuff)
	case a.hook == hookTurnStart && a.unit == nil:
		return fmt.Errorf("%w: an environment has no unit to raise", ErrBadBuff)
	case n < 1 || n > maxATKGain:
		return fmt.Errorf("%w: n must be 1-%d, got %d", ErrBadBuff, maxATKGain, n)
	}
	g := a.g
	if g.over || a.unit == nil || a.slot < 0 || a.slot >= len(g.fields[a.owner]) || g.fields[a.owner][a.slot] != a.unit {
		return nil // the unit left the field
	}
	u := a.unit
	before := u.EffectiveDEF()
	u.DEFBonus = max(min(u.DEFBonus+n, MaxDEF-u.Card.DEF), u.DEFBonus)
	gained := u.EffectiveDEF() - before
	if gained <= 0 {
		return nil
	}
	c, s := u.Card, a.slot
	g.emit(Event{Player: a.owner, Type: EvBuff, Card: &c, Slot: &s, Amount: gained, Detail: "def"})
	return nil
}

func (a effectAPI) Bonus() (atk, def int, err error) {
	u := a.unit
	if u == nil && a.src != nil {
		u = a.src.unit
	}
	if u == nil {
		return 0, 0, fmt.Errorf("%w: no source unit", ErrBadBuff)
	}
	return u.ATKBonus, u.DEFBonus, nil
}

func (a effectAPI) Turn() int { return a.g.turn }

func (a effectAPI) Current() PlayerID { return a.g.current }

// ownUnitAt returns the owner's unit in slot (no hook rule); nil unit with nil error means the game
// is over.
func (a effectAPI) ownUnitAt(slot int) (*Unit, error) {
	switch {
	case a.g.over:
		return nil, nil
	case !validPlayer(a.owner) || slot < 0 || slot >= len(a.g.fields[a.owner]) || a.g.fields[a.owner][slot] == nil:
		return nil, fmt.Errorf("%w: no own unit in slot %d", ErrBadBoost, slot)
	}
	return a.g.fields[a.owner][slot], nil
}

// ownUnitAtForCast is ownUnitAt behind SetStanceDefense's hook rule (a cast spell's choice only).
func (a effectAPI) ownUnitAtForCast(slot int) (*Unit, error) {
	if a.hook != hookChoice || a.trigger != TriggerCast {
		return nil, fmt.Errorf("%w: only allowed in a cast spell's choice", ErrBadBoost)
	}
	return a.ownUnitAt(slot)
}

func (a effectAPI) Boost(slot, atk, def, untilTurn int) error {
	switch {
	case a.hook != hookChoice || (a.trigger != TriggerCast && a.trigger != TriggerPerTurn):
		return fmt.Errorf("%w: only allowed in a cast spell's or a per_turn effect's choice", ErrBadBoost)
	case atk < 0 || atk > maxATKGain || def < 0 || def > maxATKGain || atk+def == 0:
		return fmt.Errorf("%w: atk and def must be 0-%d, at least one above 0", ErrBadBoost, maxATKGain)
	case untilTurn < a.g.turn:
		return fmt.Errorf("%w: until_turn %d is before turn %d", ErrBadBoost, untilTurn, a.g.turn)
	}
	u, err := a.ownUnitAt(slot)
	if err != nil || u == nil {
		return err
	}
	beforeATK, beforeDEF := a.g.effectiveATK(a.owner, slot), a.g.effectiveDEF(a.owner, slot)
	u.Mods = append(u.Mods, StatMod{ATK: atk, DEF: def, UntilTurn: untilTurn})
	c, s := u.Card, slot
	// Like AddATK / AddDEF: report only what the 99 cap let through, and nothing for a stat that gained 0.
	if gained := a.g.effectiveATK(a.owner, slot) - beforeATK; gained > 0 {
		a.g.emit(Event{Player: a.owner, Type: EvBuff, Card: &c, Slot: &s, Amount: gained, Detail: "atk", UntilTurn: untilTurn})
	}
	if gained := a.g.effectiveDEF(a.owner, slot) - beforeDEF; gained > 0 {
		a.g.emit(Event{Player: a.owner, Type: EvBuff, Card: &c, Slot: &s, Amount: gained, Detail: "def", UntilTurn: untilTurn})
	}
	return nil
}

func (a effectAPI) SetStanceDefense(slot int) error {
	u, err := a.ownUnitAtForCast(slot)
	if err != nil || u == nil {
		return err
	}
	if u.Stance == StanceDefense {
		return nil
	}
	u.Stance = StanceDefense
	c, s := u.Card, slot
	a.g.emit(Event{Player: a.owner, Type: EvChangeStance, Card: &c, Slot: &s, Detail: "effect"})
	return nil
}

// onField reports whether the unit running the effect is still in its slot.
func (a effectAPI) onField() bool {
	g := a.g
	return a.unit != nil && validPlayer(a.owner) && a.slot >= 0 && a.slot < len(g.fields[a.owner]) && g.fields[a.owner][a.slot] == a.unit
}

func (a effectAPI) Counter(kind string) int {
	if a.onField() {
		return a.unit.Counters[kind]
	}
	if (a.hook == hookOptions || a.hook == hookChoice) && a.srcOnField() {
		return a.src.unit.Counters[kind]
	}
	return 0
}

func (a effectAPI) Attacked() bool {
	return a.onField() && a.unit.Attacked
}

// srcOnField reports whether the decision's source unit is still in its slot.
func (a effectAPI) srcOnField() bool {
	s := a.src
	return s != nil && validPlayer(a.owner) && s.slot >= 0 && s.slot < len(a.g.fields[a.owner]) && a.g.fields[a.owner][s.slot] == s.unit
}

func (a effectAPI) SelfSlot() int {
	if (a.hook != hookOptions && a.hook != hookChoice) || a.src == nil {
		return -1
	}
	if a.src.sacrificed || a.srcOnField() {
		return a.src.slot
	}
	return -1
}

func (a effectAPI) SacrificeSelf() error {
	g := a.g
	if a.hook == hookActivate || a.hook == hookCost {
		return a.sacrificeActivatingUnit()
	}
	switch {
	case a.hook != hookChoice:
		return fmt.Errorf("%w: only allowed in on_choice", ErrBadSacrifice)
	case a.src == nil:
		return fmt.Errorf("%w: the decision did not come from a field unit", ErrBadSacrifice)
	case a.src.sacrificed:
		return fmt.Errorf("%w: already sacrificed", ErrBadSacrifice)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSacrifice)
	case !a.srcOnField():
		return fmt.Errorf("%w: the unit left slot %d", ErrBadSacrifice, a.src.slot)
	}
	a.src.sacrificed = true
	g.sacrificeToGraveyard(a.owner, a.src.slot)
	return nil
}

// sacrificeActivatingUnit is SacrificeSelf in on_activate (EFX-055, Wandering Scholar): only a
// field unit's per_turn activation, and only while that very unit is still in its slot, so a
// second call is refused.
func (a effectAPI) sacrificeActivatingUnit() error {
	g := a.g
	switch {
	case a.trigger != TriggerPerTurn || a.unit == nil || a.slot < 0:
		return fmt.Errorf("%w: only a field unit's per_turn activation sacrifices itself", ErrBadSacrifice)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSacrifice)
	case !validPlayer(a.owner) || a.slot >= len(g.fields[a.owner]) || g.fields[a.owner][a.slot] != a.unit:
		return fmt.Errorf("%w: the unit left slot %d", ErrBadSacrifice, a.slot)
	}
	g.sacrificeToGraveyard(a.owner, a.slot)
	return nil
}

func (a effectAPI) Sacrifice(slot int) (int, error) {
	g := a.g
	switch {
	case a.hook != hookChoice || (a.trigger != TriggerPerTurn && a.trigger != TriggerCast):
		return 0, fmt.Errorf("%w: only allowed in on_choice of a per_turn or cast effect", ErrBadSacrifice)
	case g.over:
		return 0, fmt.Errorf("%w: game over", ErrBadSacrifice)
	case !validPlayer(a.owner) || slot < 0 || slot >= len(g.fields[a.owner]):
		return 0, fmt.Errorf("%w: slot %d is out of range", ErrBadSacrifice, slot)
	// A field unit's decision may not sacrifice its own source; an environment's has no source unit.
	case a.src != nil && slot == a.src.slot:
		return 0, fmt.Errorf("%w: slot %d is the source unit's own", ErrBadSacrifice, slot)
	case g.fields[a.owner][slot] == nil:
		return 0, fmt.Errorf("%w: slot %d is empty", ErrBadSacrifice, slot)
	}
	c := g.sacrificeToGraveyard(a.owner, slot)
	return c.DEF, nil
}

// FieldUnit is one entry of EffectAPI.OwnField / OppField: the unit's slot and its card's
// identity, printed DEF, faction id ("" for a card without one and always for a token) and
// whether its attack lock is active.
type FieldUnit struct {
	Slot         int
	ID           string
	Name         string
	DEF          int
	Faction      string
	AttackLocked bool
	EffectImmune bool // an equip keeps it from effect destroys (EFX-055)
	Equipped     bool // an equip is attached to it (EFX-059)
	Merged       bool // the unit holds a material card (RUL-022)
}

func (a effectAPI) OwnField() []FieldUnit { return a.fieldUnits(a.owner) }

func (a effectAPI) OppField() []FieldUnit { return a.fieldUnits(other(a.owner)) }

// fieldUnits lists p's field units for OwnField / OppField, only in the hooks those allow.
func (a effectAPI) fieldUnits(p PlayerID) []FieldUnit {
	if (a.hook != hookOptions && a.hook != hookChoice && a.hook != hookGate && a.hook != hookCastGate && a.hook != hookTrapGate && a.hook != hookTrap && a.hook != hookCast && a.hook != hookActivate) || !validPlayer(a.owner) {
		return nil
	}
	var out []FieldUnit
	for slot, u := range a.g.fields[p] {
		if u != nil {
			faction := u.Card.Faction
			if u.Card.Token {
				faction = ""
			}
			out = append(out, FieldUnit{Slot: slot, ID: u.Card.ID, Name: u.Card.Name, DEF: u.Card.DEF, Faction: faction, AttackLocked: a.g.attackLocked(u) || a.g.equipLock(p, slot) != nil, EffectImmune: a.g.effectImmune(p, slot), Equipped: a.g.equipped(p, slot), Merged: u.Material != nil})
		}
	}
	return out
}

// ErrBadLock is returned by LockAttack when the rules do not allow it; nothing changes.
var ErrBadLock = errors.New("bad lock_attack")

func (a effectAPI) LockAttack(slot int) error {
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return fmt.Errorf("%w: only allowed in a cast spell's choice", ErrBadLock)
	case a.g.over:
		return nil
	case !validPlayer(a.owner):
		return fmt.Errorf("%w: bad owner %d", ErrBadLock, a.owner)
	}
	opp := other(a.owner)
	if slot < 0 || slot >= len(a.g.fields[opp]) || a.g.fields[opp][slot] == nil {
		return fmt.Errorf("%w: no opponent unit in slot %d", ErrBadLock, slot)
	}
	// A cast happens only in the caster's own turn, so turn+1 is the unit owner's next turn.
	a.g.lockUnit(opp, slot, a.g.turn+1)
	return nil
}

// lockUnit locks p's unit in slot out of attacking through turn until (a longer lock it already
// has stays) and emits the public lock event. The caller checks the slot holds a unit.
func (g *Game) lockUnit(p PlayerID, slot, until int) {
	u := g.fields[p][slot]
	u.AttackLockTurn = max(u.AttackLockTurn, until)
	c, s := u.Card, slot
	g.emit(Event{Player: p, Type: EvLock, Card: &c, Slot: &s, Detail: "attack"})
}

// attackLocked reports whether u's attack lock (EffectAPI.LockAttack) is active this turn. A lock
// always ends in turn 1 or later, so 0 means never locked (EFX-052: not "locked in turn 0").
func (g *Game) attackLocked(u *Unit) bool { return u.AttackLockTurn > 0 && g.turn <= u.AttackLockTurn }

func (a effectAPI) AddCounter(kind string) error {
	switch {
	case a.hook != hookKill && a.hook != hookTurnEnd && a.hook != hookTurnStart:
		return fmt.Errorf("%w: only allowed in a kill, turn_end or turn_start effect", ErrBadCounter)
	case !unitCounterKind(kind):
		return fmt.Errorf("%w: unknown unit counter kind %q", ErrBadCounter, kind)
	case a.hook == hookTurnStart && a.unit == nil:
		return fmt.Errorf("%w: an environment has no unit to count on", ErrBadCounter)
	}
	if a.g.over || !a.onField() {
		return nil // the unit left the field
	}
	a.bumpCounter(a.unit, a.slot, kind)
	return nil
}

func (a effectAPI) AddCounterAt(kind string, slot int) error {
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return fmt.Errorf("%w: only allowed in a cast spell's choice", ErrBadCounter)
	case !unitCounterKind(kind):
		return fmt.Errorf("%w: unknown unit counter kind %q", ErrBadCounter, kind)
	case a.g.over:
		return nil
	case !validPlayer(a.owner) || slot < 0 || slot >= len(a.g.fields[a.owner]) || a.g.fields[a.owner][slot] == nil:
		return fmt.Errorf("%w: no own unit in slot %d", ErrBadCounter, slot)
	}
	a.bumpCounter(a.g.fields[a.owner][slot], slot, kind)
	return nil
}

// bumpCounter adds one counter of kind to u (in slot) up to counterMax(kind) and logs it; a gain at
// the cap changes nothing.
func (a effectAPI) bumpCounter(u *Unit, slot int, kind string) {
	if u.Counters[kind] >= counterMax(kind) {
		return
	}
	if u.Counters == nil {
		u.Counters = map[string]int{}
	}
	u.Counters[kind]++
	c, s := u.Card, slot
	a.g.emit(Event{Player: a.owner, Type: EvCounter, Card: &c, Slot: &s, Amount: u.Counters[kind], Detail: kind})
}

// pile returns the owner's own hand, deck or graveyard for zone, or nil for an unknown zone.
func (a effectAPI) pile(zone Zone) *[]Card {
	switch zone {
	case ZoneHand:
		return &a.g.hands[a.owner]
	case ZoneDeck:
		return &a.g.decks[a.owner]
	case ZoneGrave:
		return &a.g.discard[a.owner]
	}
	return nil
}

func (a effectAPI) CountOwnField(match Presence, excludeSelf bool) int {
	if a.hook != hookField || !validPlayer(a.owner) {
		return 0
	}
	n := 0
	for s, u := range a.g.fields[a.owner] {
		if u == nil || (excludeSelf && s == a.slot) || !match.Matches(u.Card) {
			continue
		}
		n++
	}
	return n
}

func (a effectAPI) CountOwnTokens() int {
	if a.hook != hookField || !validPlayer(a.owner) {
		return 0
	}
	n := 0
	for _, u := range a.g.fields[a.owner] {
		if u != nil && u.Card.Token {
			n++
		}
	}
	return n
}

// atkAura is the continuous ATK bonus of p's unit in slot: its own on_field Self plus the
// Others of every other unit on p's field with an on_field effect (Trên sân), plus its field
// spell bonus (spellBonus: equips and environments), clamped to 0..MaxATK. A token receives
// others' aura but never gives one; an empty slot gets 0.
func (g *Game) atkAura(p PlayerID, slot int) int {
	if g.fields[p][slot] == nil {
		return 0
	}
	total := 0
	for s := range g.fields[p] {
		b, ok := g.fieldBonus(p, s)
		if !ok {
			continue
		}
		if s == slot {
			total += max(b.Self, 0)
		} else {
			total += max(b.Others, 0)
			total += grantATK(b, g.fields[p][slot].Card)
		}
		total = min(total, MaxATK)
	}
	return min(total+g.spellBonus(p, slot)+g.materialATK(p, slot), MaxATK)
}

// grantsFor sums the targeted grants (EFX-056) every other aura source on p's field gives the
// unit in slot: ATK and Bất tử saves. A source never grants to itself; 0, 0 for an empty slot.
func (g *Game) grantsFor(p PlayerID, slot int) (atk, undying int) {
	u := g.fields[p][slot]
	if u == nil {
		return 0, 0
	}
	for s := range g.fields[p] {
		if s == slot {
			continue
		}
		b, ok := g.fieldBonus(p, s)
		if !ok {
			continue
		}
		for _, gr := range b.Grants {
			if gr.To.Matches(u.Card) {
				atk += gr.ATK
				undying += gr.Undying
			}
		}
	}
	return atk, undying
}

// grantATK is the ATK the grants of one source b give a card.
func grantATK(b FieldBonus, c Card) int {
	n := 0
	for _, gr := range b.Grants {
		if gr.To.Matches(c) {
			n += gr.ATK
		}
	}
	return n
}

// fieldBonus runs the on_field effect of p's unit in slot; false for an empty slot, a token, a
// card without an on_field effect, a negated unit (EFX-080) or an Effects that runs no continuous effects.
func (g *Game) fieldBonus(p PlayerID, slot int) (FieldBonus, bool) {
	u := g.fields[p][slot]
	if u == nil || u.Card.Token || !u.Card.HasTrigger(TriggerOnField) || g.effects == nil || !g.effects.Handles(u.Card.ID) || g.negated(p, slot) {
		return FieldBonus{}, false
	}
	fe, ok := g.effects.(FieldEffects)
	if !ok {
		return FieldBonus{}, false
	}
	api := effectAPI{g: g, hook: hookField, owner: p, card: u.Card, slot: slot, unit: u}
	return fe.OnField(api, p, u.Card), true
}

// effectiveATK is the ATK p's unit in slot fights with: the card's ATK, its ATKBonus and its
// continuous bonus (Trên sân aura and field spells, atkAura), clamped to 0..MaxATK: an opponent's
// equip may lower it (EFX-068) but no ATK reads below 0 (owner decision 2026-11-30). It is read
// live, so the aura always follows the field.
func (g *Game) effectiveATK(p PlayerID, slot int) int {
	u := g.fields[p][slot]
	return max(min(u.EffectiveATK()+g.atkAura(p, slot)+g.modsATK(u), MaxATK), 0)
}

// modsATK / modsDEF sum the active timed mods of u (EFX-059): a mod is active while g.turn <= UntilTurn.
func (g *Game) modsATK(u *Unit) int {
	n := 0
	for _, m := range u.Mods {
		if g.turn <= m.UntilTurn {
			n += m.ATK
		}
	}
	return n
}

func (g *Game) modsDEF(u *Unit) int {
	n := 0
	for _, m := range u.Mods {
		if g.turn <= m.UntilTurn {
			n += m.DEF
		}
	}
	return n
}

// effectiveDEF is the DEF p's unit in slot defends with: the card's DEF, its DEFBonus and its
// active timed mods, capped at MaxDEF.
func (g *Game) effectiveDEF(p PlayerID, slot int) int {
	u := g.fields[p][slot]
	return min(u.EffectiveDEF()+g.modsDEF(u)+g.defAura(p, slot), MaxDEF)
}

// defAura is the continuous DEF the unit in slot gives itself through its on_field SelfDEF (RUL-020).
// The material's printed DEF (RUL-022), the environments' DEF (EFX-066) and the DEF of attached equips (EFX-061) are part of it, so
// battle, views and Mực nước agree.
func (g *Game) defAura(p PlayerID, slot int) int {
	b, ok := g.fieldBonus(p, slot)
	if !ok {
		return g.materialDEF(p, slot) + g.envDEF(p, slot) + g.equipDEF(p, slot)
	}
	return max(b.SelfDEF, 0) + g.materialDEF(p, slot) + g.envDEF(p, slot) + g.equipDEF(p, slot)
}

// equipped reports whether an equip is attached to p's unit in slot, the opponent's included (EFX-068).
func (g *Game) equipped(p PlayerID, slot int) bool {
	return len(g.attachedEquips(p, slot)) > 0
}

func (a effectAPI) HasCard(zone Zone, id string) bool {
	// Only a private decision's options are hidden from the opponent; a trap's gate (EFX-070) may
	// also ask, since it only decides whether its owner's private window opens.
	// A cast gate (EFX-093) may ask too, like deck_cards: only its owner sees the legal list.
	if !a.Private() && a.hook != hookTrapGate && a.hook != hookCastGate {
		return false
	}
	pile := a.pile(zone)
	return pile != nil && slices.ContainsFunc(*pile, func(c Card) bool { return c.ID == id && c.IsMonster() })
}

func (a effectAPI) SummonCard(zone Zone, id string, slot int, stance Stance) error {
	g := a.g
	pile := a.pile(zone)
	switch {
	case a.hook != hookChoice:
		return fmt.Errorf("%w: only allowed in on_choice", ErrBadSummon)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSummon)
	case pile == nil:
		return fmt.Errorf("%w: zone %q", ErrBadSummon, zone)
	case slot < 0 || slot >= len(g.fields[a.owner]) || g.fields[a.owner][slot] != nil:
		return fmt.Errorf("%w: slot %d is not empty or out of range", ErrBadSummon, slot)
	case stance != StanceAttack && stance != StanceDefense:
		return fmt.Errorf("%w: stance %q", ErrBadSummon, stance)
	case strings.HasSuffix(id, tokenIDSuffix):
		return fmt.Errorf("%w: %q is a token", ErrBadSummon, id)
	}
	i := slices.IndexFunc(*pile, func(c Card) bool { return c.ID == id && !c.Token && c.IsMonster() })
	if i < 0 {
		return fmt.Errorf("%w: no %q in the %s", ErrBadSummon, id, zone)
	}
	c := (*pile)[i]
	if why := g.specialSummonRefusal(a.owner, c, &a.card); why != "" {
		return fmt.Errorf("%w: %q %s", ErrBadSummon, id, why)
	}
	*pile = slices.Delete(*pile, i, i+1)
	from := ""
	switch zone {
	case ZoneDeck:
		d := *pile
		g.rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
		from = string(ZoneDeck)
	case ZoneGrave:
		from = string(ZoneGrave) // the graveyard keeps its order: no shuffle
		g.dropGraveMark(a.owner, i)
	}
	g.placeEffectUnit(a.owner, slot, stance, c, from, a.owner)
	if zone == ZoneDeck {
		// Logged after the summon, so the UI shows the card leave the deck, then the shuffle.
		g.emit(Event{Player: a.owner, Type: EvShuffle})
	}
	return nil
}

func (a effectAPI) SummonSelf(slot int, stance Stance) error {
	g := a.g
	gs := a.grave
	var why string // the refusal, if any; read by its case and its message
	if gs != nil {
		why = g.specialSummonRefusal(a.owner, gs.card, nil)
	}
	switch {
	case (a.hook != hookActivate && a.hook != hookChoice) || a.trigger != TriggerFromGraveyard || gs == nil:
		return fmt.Errorf("%w: only allowed in on_activate or on_choice of a from_graveyard effect", ErrBadSummon)
	case g.over:
		return fmt.Errorf("%w: game over", ErrBadSummon)
	case slot < 0 || slot >= len(g.fields[a.owner]) || g.fields[a.owner][slot] != nil:
		return fmt.Errorf("%w: slot %d is not empty or out of range", ErrBadSummon, slot)
	case stance != StanceAttack && stance != StanceDefense:
		return fmt.Errorf("%w: stance %q", ErrBadSummon, stance)
	case !gs.card.IsMonster():
		return fmt.Errorf("%w: only a monster is summoned", ErrBadSummon)
	case why != "":
		return fmt.Errorf("%w: %q %s", ErrBadSummon, gs.card.ID, why)
	case gs.owner != a.owner || gs.idx < 0 || gs.idx >= len(g.discard[a.owner]) || g.discard[a.owner][gs.idx].ID != gs.card.ID:
		return fmt.Errorf("%w: the activated card is no longer in the graveyard", ErrBadSummon)
	}
	i := gs.idx
	c := g.discard[a.owner][i]
	g.discard[a.owner] = slices.Delete(g.discard[a.owner], i, i+1)
	g.dropGraveMark(a.owner, i) // also sets gs.idx to -1: the card has left
	g.placeEffectUnit(a.owner, slot, stance, c, string(ZoneGrave), a.owner)
	return nil
}

// dropGraveMark keeps p's Dưới mộ marks on their cards after the graveyard card at index i left:
// i's mark goes and every later mark moves down by one. The live Dưới mộ sources (graveSrcs)
// follow their cards the same way; one whose own card left gets index -1.
func (g *Game) dropGraveMark(p PlayerID, i int) {
	for _, gs := range g.graveSrcs {
		switch {
		case gs.owner != p || gs.idx < i:
		case gs.idx == i:
			gs.idx = -1
		default:
			gs.idx--
		}
	}
	if g.graveUsed[p] == nil {
		return
	}
	marks := map[int]bool{}
	for idx, used := range g.graveUsed[p] {
		switch {
		case !used || idx == i:
		case idx > i:
			marks[idx-1] = true
		default:
			marks[idx] = true
		}
	}
	g.graveUsed[p] = marks
}

func (a effectAPI) PayHP(n int) error {
	g := a.g
	switch {
	case a.hook != hookActivate && a.hook != hookCast && a.hook != hookCost && !(a.hook == hookChoice && a.trigger == TriggerCast):
		return fmt.Errorf("%w: only allowed in on_activate, on_cast, cost or on_choice of a cast", ErrBadPayment)
	case n < 1 || n > maxHPPayment:
		return fmt.Errorf("%w: n must be 1-%d, got %d", ErrBadPayment, maxHPPayment, n)
	case g.over || !validPlayer(a.owner):
		return fmt.Errorf("%w: game over", ErrBadPayment)
	case g.hp[a.owner] <= n:
		return fmt.Errorf("%w: HP %d is not above %d", ErrBadPayment, g.hp[a.owner], n)
	}
	g.hp[a.owner] -= n
	g.emit(Event{Player: a.owner, Type: EvCost, Amount: n, Detail: "hp"})
	return nil
}

func (a effectAPI) GrantExtraAttack() error {
	// CRD-022 (Nine-Mane Horse): an equip's Khi gắn gives the unit it was attached to one more attack.
	if a.trigger == TriggerEquipAttached {
		e := a.equip
		switch {
		case a.g.over:
			return fmt.Errorf("%w: game over", ErrBadExtraAttack)
		case e == nil || !validPlayer(e.owner) || e.slot < 0 || e.slot >= len(a.g.fields[e.owner]) || a.g.fields[e.owner][e.slot] != e.unit || e.unit == nil:
			return fmt.Errorf("%w: the equipped unit left the field", ErrBadExtraAttack)
		}
		e.unit.ExtraAttacks++
		return nil
	}
	switch {
	case a.hook != hookActivate || a.trigger != TriggerPerTurn:
		return fmt.Errorf("%w: only allowed in a per_turn activation", ErrBadExtraAttack)
	case a.g.over:
		return fmt.Errorf("%w: game over", ErrBadExtraAttack)
	case !a.onField():
		return fmt.Errorf("%w: the unit left the field", ErrBadExtraAttack)
	}
	a.unit.ExtraAttacks++
	return nil
}

func (a effectAPI) GrantExtraAttackAt(slot int) error {
	switch {
	case a.hook != hookChoice || a.trigger != TriggerCast:
		return fmt.Errorf("%w: only allowed in a cast spell's choice", ErrBadExtraAttack)
	case a.g.over:
		return fmt.Errorf("%w: game over", ErrBadExtraAttack)
	case !validPlayer(a.owner) || slot < 0 || slot >= len(a.g.fields[a.owner]) || a.g.fields[a.owner][slot] == nil:
		return fmt.Errorf("%w: no own unit in slot %d", ErrBadExtraAttack, slot)
	}
	a.g.fields[a.owner][slot].ExtraAttacks++
	return nil
}

func (a effectAPI) OwnerHP() int {
	if !validPlayer(a.owner) {
		return 0
	}
	return a.g.hp[a.owner]
}

func (a effectAPI) Heal(n int) int {
	if !validPlayer(a.owner) {
		return 0
	}
	return a.healSeat(a.owner, n)
}

func (a effectAPI) HealOpponent(n int) int {
	if !validPlayer(a.owner) {
		return 0
	}
	return a.healSeat(other(a.owner), n)
}

// healSeat is the one effect-heal path (Heal, HealOpponent): it heals p by n from a.card, or
// turns the heal into damage under the opponent's heal curse (EFX-090).
func (a effectAPI) healSeat(p PlayerID, n int) int {
	g := a.g
	switch a.hook {
	case hookDestroyed, hookGraveyard, hookKill, hookTurnEnd, hookTurnStart, hookActivate, hookChoice, hookCast, hookSummoned:
	default:
		return 0
	}
	if n < 1 || n > maxHeal || g.over || g.hp[p] <= 0 {
		return 0
	}
	// CRD-033: the healed seat's environment may add to every heal (Ancient Forest +1).
	if env := g.envs[p]; env != nil {
		n += env.Environment.HealBonus
	}
	gained := min(n, g.rules.StartHP-g.hp[p])
	if gained <= 0 {
		return 0
	}
	// EFX-090: under the opponent's heal curse the would-be gain is damage dealt by that spell
	// instead; no HP is gained, no heal event, no Khi hồi máu trigger.
	if curse := g.healCurse(p); curse != nil {
		g.damageFrom(p, gained, curse)
		return 0
	}
	g.hp[p] += gained
	c := a.card
	g.emit(Event{Player: p, Type: EvHeal, Card: &c, Amount: gained})
	g.onHealTriggers(p, gained)
	return gained
}

// onHealTriggers raises the heal effect of each of owner's field monsters with trigger heal, in
// slot order, tokens skipped; they resolve at the next checkpoint, after the effect that healed
// (OC1). A unit that left its slot by then is skipped, and game over stops it. Nothing runs, and no effect event is logged, unless Effects implements HealEffects.
func (g *Game) onHealTriggers(owner PlayerID, amount int) {
	h, ok := g.effects.(HealEffects)
	if !ok || g.over {
		return
	}
	for slot, u := range g.fields[owner] {
		if u == nil || u.Card.Token || !u.Card.HasTrigger(TriggerHeal) || !g.effects.Handles(u.Card.ID) || g.negated(owner, slot) {
			continue
		}
		c, s, u := u.Card, slot, u
		g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: TriggerHeal, slot: s, unit: u, zone: -1, resolve: func(g *Game) {
			if g.over || g.fields[owner][s] != u {
				return
			}
			g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Slot: &s, Detail: TriggerHeal})
			h.OnHeal(effectAPI{g: g, hook: hookHeal, owner: owner, card: c, slot: s, unit: u, trigger: TriggerHeal}, owner, c, amount)
		}})
	}
}

func (a effectAPI) MaxHP() int { return a.g.rules.StartHP }

func (a effectAPI) MaxField() int { return a.g.rules.MaxField }

func (a effectAPI) Damage(n int) int {
	g := a.g
	switch a.hook {
	// hookCast since EFX-088 (Lua API v60): an instant spell's on_cast deals damage (Fireball).
	case hookDestroyed, hookGraveyard, hookKill, hookTurnEnd, hookTurnStart, hookActivate, hookChoice, hookHeal, hookSummoned, hookCast:
	default:
		return 0
	}
	limit := MaxEffectDamage
	if a.zone != nil {
		limit = maxZoneDamage
	}
	if n < 1 || n > limit || g.over || !validPlayer(a.owner) {
		return 0
	}
	c := a.card
	return g.damageFrom(other(a.owner), n, &c)
}

func (a effectAPI) LoseHP(n int) int {
	g := a.g
	if a.controller == nil || a.trigger != TriggerControllerTurnStart || n < 1 || n > MaxEffectDamage || g.over {
		return 0
	}
	c := a.card
	return g.damageFrom(*a.controller, n, &c)
}

func (a effectAPI) EndAttacks() error {
	switch {
	case (a.hook != hookActivate && a.hook != hookCost) || a.trigger != TriggerPerTurn:
		return fmt.Errorf("%w: only allowed in a per_turn activation", ErrBadEndAttacks)
	case a.g.over || !a.onField():
		return nil
	}
	a.unit.Attacked = true
	a.unit.ExtraAttacks = 0
	return nil
}
