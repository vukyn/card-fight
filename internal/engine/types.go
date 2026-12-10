package engine

import (
	"errors"
	"slices"
	"strings"
)

type PlayerID int

type Stance string

const (
	StanceAttack  Stance = "attack"
	StanceDefense Stance = "defense"
)

type Card struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	ATK  int    `json:"atk"`
	DEF  int    `json:"def"`
	// Type is "" for a monster, CardTypeSpell for a spell (Phép) or CardTypeTrap for a trap (Bẫy).
	// A spell or trap has no ATK/DEF and is never summoned.
	Type string `json:"type,omitempty"`
	// Spell is the kind of a spell card (SpellInstant); "" on a monster.
	Spell string `json:"spell,omitempty"`
	// Printing is the card's look (display only). No rule reads it, and the agent
	// never sees it: see StripPrinting.
	Printing string `json:"printing,omitempty"`
	// Effects lists the card's effects in data order, at most one per trigger. Each text is
	// display and agent rules text (no rule reads it); each trigger says when that effect fires.
	Effects []Effect `json:"effects,omitempty"`
	// Token marks a card an effect created. A destroyed token vanishes instead of going to
	// the discard, and it never triggers an effect.
	Token bool `json:"token,omitempty"`
	// Created marks a card an effect created into a hand (EFX-065, ctx.create_card). It never
	// reaches the graveyard or a deck: wherever it would, it vanishes, like a token.
	Created bool `json:"created,omitempty"`
	// Cost is what summoning the card costs besides the summon itself (zero: free).
	Cost Cost `json:"cost,omitzero"`
	// SelfDestruct lists the conditions that destroy the card on the field, in data order.
	SelfDestruct []string `json:"self_destruct,omitempty"`
	// Taunt makes the card the only legal attack target while its owner has one on the field.
	Taunt bool `json:"taunt,omitempty"`
	// Flying (Bay) lets the unit attack the opponent directly while their field holds monsters
	// but none with taunt.
	Flying bool `json:"flying,omitempty"`
	// WaterImmune (RUL-020) keeps a rising Mực nước from recalling the unit.
	WaterImmune bool `json:"water_immune,omitempty"`
	// Undying (Bất tử) is how many times per turn the unit survives being destroyed in battle; 0 = none.
	Undying int `json:"undying,omitempty"`
	// Recall (Thu hồi) returns the unit to its owner's hand once its attack has resolved.
	Recall bool `json:"recall,omitempty"`
	// NoSpecialSummon (RUL-016) keeps the card out of every Triệu hồi ĐB (summon_card,
	// summon_self): it reaches the field only by a Triệu hồi thường, its cost paid.
	NoSpecialSummon bool `json:"no_special_summon,omitempty"`
	// SummonTo names whose field the card's normal summon lands on (RUL-021): "opponent" puts it into
	// an empty slot of the opponent's field, under the opponent's control; empty = the summoner's own.
	SummonTo string `json:"summon_to,omitempty"`
	// SummonOpp (RUL-031): the card may be Special Summoned from the hand onto the opponent's field,
	// under their control, by sacrificing SummonOpp.Sacrifice of their monsters; nil = no such rule.
	SummonOpp *SummonOpp `json:"summon_opp,omitempty"`
	// SpecialOnly (RUL-031) keeps the card out of every Normal Summon: it reaches the field only by
	// a Special Summon (its summon_opp, or an effect).
	SpecialOnly bool `json:"special_only,omitempty"`
	// TagLimit (EFX-076) names a tag the card carries: a field that holds a unit with that tag
	// refuses the card (every placement; a foreign unit counts for its controller's field).
	TagLimit string `json:"tag_limit,omitempty"`
	// SummonFree (EFX-076): while the opponent's field holds a unit with SummonFree.OppTag, the card
	// may be Special Summoned from the hand to its owner's own field at no cost; nil = no such rule.
	SummonFree *SummonFree `json:"summon_free,omitempty"`
	// FollowSummon (CRD-040, Xuống theo quân): while the card is in its owner's hand, each time
	// another monster of FollowSummon.Faction lands on its owner's field, its owner may Special Summon
	// it from the hand; nil = no such rule.
	FollowSummon *FollowSummon `json:"follow_summon,omitempty"`
	// SummonByTag (EFX-061) names a tag id: the card is never normal summoned or set and reaches
	// the field only through a summon_card run by a card carrying that tag. Every other
	// special summon (trap, summon_self) refuses it.
	SummonByTag string `json:"summon_by_tag,omitempty"`
	// SpecialByTag (EFX-093) names a tag id on a NoSpecialSummon card: a summon_card run by a card
	// carrying that tag may Triệu hồi ĐB it; every other special summon still refuses it.
	SpecialByTag string `json:"special_by_tag,omitempty"`
	// AttackNeeds (EFX-072) lets the unit attack only while another unit on its owner's field
	// matches (Presence.Matches, as Hiện diện); nil = no condition.
	AttackNeeds *Presence `json:"attack_needs,omitempty"`
	// ExposesSets (EFX-063, Mị Châu): while the unit is on a side's field, that side's face-down
	// cards are visible to the opponent (read live; see Game.setVisible).
	ExposesSets bool `json:"exposes_sets,omitempty"`
	// Hatch (EFX-057, a token such as the Hundred-Egg Sac): at its owner's turn start it gains an egg
	// counter, and at At it leaves and Count placements of Into are queued for its owner.
	Hatch *Hatch `json:"hatch,omitempty"`
	// Deflect (EFX-067, Chú Cuội): once per turn, when an attack on the unit is about to resolve, its
	// owner may move the attack to another own unit.
	Deflect bool `json:"deflect,omitempty"`
	// Faction (Phe) is the card's faction id from Factions; "" = none. Tokens never have one.
	Faction string `json:"faction,omitempty"`
	// Tags are the card's tag ids from Tags (EFX-058); a deck search can filter on one.
	Tags []string `json:"tags,omitempty"`
	// Text is the display rules text of an equip or environment spell (they have no effects).
	Text string `json:"text,omitempty"`
	// Equip is what an equip spell gives its monster (atk, undying) and the faction it is limited to
	// (faction); zero on every other card.
	Equip EquipStats `json:"equip,omitzero"`
	// Environment is the ATK bonus of an environment spell; zero on every other card.
	Environment EnvStats `json:"environment,omitzero"`
	// Continuous is the data of a continuous (Liên tục) spell (RUL-015); zero on every other card.
	Continuous ContinuousStats `json:"continuous,omitzero"`
	// OnePerField (EFX-062) keeps the card from being cast while its caster's own zones already hold
	// a card with the same id.
	OnePerField bool `json:"one_per_field,omitempty"`
	// CountersStart (EFX-062) is the counters, by kind, a continuous spell's zone gets when the spell
	// lands; nil on every other card.
	CountersStart map[string]int `json:"counters_start,omitempty"`
}

// ContinuousStats is the data of a continuous spell: how many of its owner's turns it lives
// (the cast turn included), the HP paid to cast it and at each of its owner's End phases (0 = none)
// and its lasting effects: the side attack lock (EFX-046), the opponent's heals turned into damage
// (EFX-090), the extra on the opponent's effect damage (EFX-089) and every monster negated (EFX-080).
type ContinuousStats struct {
	Turns               int  `json:"turns"`
	UpkeepHP            int  `json:"upkeep_hp,omitempty"`
	LockOpponentAttacks bool `json:"lock_opponent_attacks,omitempty"`
	// OppHealToDamage turns every heal of the other player into damage of what it would gain,
	// dealt by this spell, while it stands (EFX-090).
	OppHealToDamage bool `json:"opp_heal_to_damage,omitempty"`
	// OppEffectDamageBonus is the extra damage the other player takes after each effect damage that
	// lands on them, dealt by this spell as its own event, while it stands (EFX-089). 0 = none.
	OppEffectDamageBonus int `json:"opp_effect_damage_bonus,omitempty"`
	// NegateMonsters negates every monster on both fields while the spell stands (EFX-080).
	NegateMonsters bool `json:"negate_monsters,omitempty"`
	// CastHP is the HP its caster pays when casting it (EFX-080); the cast is legal only while the
	// caster's HP is above it. 0 = free.
	CastHP int `json:"cast_hp,omitempty"`
	// FactionLimit limits every field's monsters by faction while the spell stands, and purges each
	// side over the limit when it lands (EFX-085): FactionLimitOneEach or FactionLimitOneFaction.
	FactionLimit string `json:"faction_limit,omitempty"`
}

// The faction limits of a continuous spell (EFX-085).
const (
	// FactionLimitOneEach: at most 1 monster of each faction per field; faction-less monsters and
	// tokens are free.
	FactionLimitOneEach = "one_each"
	// FactionLimitOneFaction: one faction per field; faction-less monsters and tokens count as one
	// faction of their own.
	FactionLimitOneFaction = "one_faction"
)

// MaxUndying caps a unit's effective Bất tử: its own plus every equip's.
const MaxUndying = 9

// EquipStats is the data of an equip spell: ATK, Bất tử and Khiêu khích it gives its monster, and the
// faction (empty = any) of the monsters it may be cast on.
type EquipStats struct {
	// ATK is negative only on an Opponent equip (EFX-068); the effective ATK floors at 0.
	ATK     int  `json:"atk,omitempty"`
	Undying int  `json:"undying,omitempty"`
	Taunt   bool `json:"taunt,omitempty"`
	// DEF is the DEF it gives (EFX-061), read live in defAura.
	DEF int `json:"def,omitempty"`
	// Flying grants Bay while attached (EFX-061).
	Flying bool `json:"flying,omitempty"`
	// WaterImmune keeps the equipped unit from being recalled by a rising Mực nước (CRD-022, Nine-Tusk Elephant).
	WaterImmune bool   `json:"water_immune,omitempty"`
	Faction     string `json:"faction,omitempty"`
	// ImmuneEffectDestroy: the equipped unit is not destroyed by effects (EFX-055, Arcane Ward).
	ImmuneEffectDestroy bool `json:"immune_effect_destroy,omitempty"`
	// Bonus: extra ATK when the equipped unit's card has exactly this name (EFX-056).
	Bonus *EquipBonus `json:"bonus,omitempty"`
	// PerAlly (CRD-031, Goblin Axe): extra ATK for each other monster of a faction on the equipped unit's
	// side, capped. Read live in spellBonus.
	PerAlly *EquipPerAlly `json:"per_ally,omitempty"`
	// Opponent (EFX-068, Golden Headband): the equip is cast on one of the opponent's monsters and
	// stays in its caster's zone (SpellSlot.EquipOpp).
	Opponent bool `json:"opponent,omitempty"`
	// LockAttackWhile (EFX-068): the equipped monster cannot attack while the equip's owner has a
	// monster matching it on their own field. Read live.
	LockAttackWhile *Presence `json:"lock_attack_while,omitempty"`
}

// EquipPerAlly is an equip's ATK per other ally of Faction on the equipped unit's side (tokens have no
// faction, so they never count), at most Max in all.
type EquipPerAlly struct {
	Faction string `json:"faction"`
	ATK     int    `json:"atk"`
	Max     int    `json:"max"`
}

// EquipBonus is an equip's name-matched ATK bonus, on top of its base grant.
type EquipBonus struct {
	Name string `json:"name"`
	ATK  int    `json:"atk"`
}

// EnvStats is the data of an environment spell: +ATK and +DEF to every unit on both fields that
// matches Faction (every unit when Faction is empty).
type EnvStats struct {
	ATK int `json:"atk"`
	// DEF is added to the effective DEF of the same units the ATK reaches (EFX-066); zero = none.
	DEF     int    `json:"def,omitempty"`
	Faction string `json:"faction,omitempty"`
	// Stance limits the ATK / DEF to units in that stance (CRD-011, Enchanted Castle); empty = any.
	Stance Stance `json:"stance,omitempty"`
	// OwnOnly limits the ATK / DEF to the units on the environment owner's field (CRD-011).
	OwnOnly bool `json:"own_only,omitempty"`
	// SacrificeWeight makes the env owner's monsters of one card id count more than 1 toward a
	// Hiến tế cost (RUL-014); zero = none.
	SacrificeWeight SacrificeWeight `json:"sacrifice_weight,omitzero"`
	// HealBonus (CRD-033, Ancient Forest): each time the env owner heals by an effect, they heal this
	// much more (still capped at the starting HP); zero = none.
	HealBonus int `json:"heal_bonus,omitempty"`
	// Lock is a board-dependent attack lock (EFX-083): EnvLockLargerSide stops the units of the side
	// holding strictly more monsters from attacking, whoever owns the environment. Empty = none.
	Lock string `json:"lock,omitempty"`
}

// EnvLockLargerSide is the only EnvStats.Lock value.
const EnvLockLargerSide = "larger_side"

// SacrificeWeight: each of the env owner's field monsters whose card id is ID (never a token)
// counts Weight sacrifices toward a Hiến tế cost.
type SacrificeWeight struct {
	ID     string `json:"id"`
	Weight int    `json:"weight"`
}

// MaxSacrificeWeight caps SacrificeWeight.Weight.
const MaxSacrificeWeight = 3

// Card types and spell kinds.
const (
	CardTypeSpell    = "spell"
	CardTypeTrap     = "trap"
	SpellInstant     = "instant"
	SpellEquip       = "equip"
	SpellEnvironment = "environment"
	SpellContinuous  = "continuous" // Liên tục (RUL-015): a Phép/Bẫy zone, no unit, a lifetime in turns
)

// IsSpell reports whether the card is a spell (Phép).
func (c Card) IsSpell() bool { return c.Type == CardTypeSpell }

// IsTrap reports whether the card is a trap (Bẫy).
func (c Card) IsTrap() bool { return c.Type == CardTypeTrap }

// IsMonster reports whether the card is a monster: the default type, or "monster".
func (c Card) IsMonster() bool { return c.Type == "" || c.Type == "monster" }

// Faction is one faction with its Vietnamese label and its English twin (data/cards/GLOSSARY.md).
type Faction struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelEN string `json:"label_en"`
}

// Factions lists every faction in display order.
var Factions = []Faction{{"dragon", "Rồng", "Dragon"}, {"goblin", "Goblin", "Goblin"}, {"forest", "Rừng", "Forest"}, {"knight", "Hiệp sĩ", "Knight"}, {"lac_hong", "Lạc Hồng", "Lac Hong"}, {"tay_du", "Tây Du", "Journey West"}, {"fairy_tale", "Cổ Tích", "Fairy Tale"}}

// ValidFaction reports whether id names a faction.
func ValidFaction(id string) bool {
	_, ok := FactionLabel(id)
	return ok
}

// FactionLabel returns the label of a faction id.
func FactionLabel(id string) (string, bool) {
	for _, f := range Factions {
		if f.ID == id {
			return f.Label, true
		}
	}
	return "", false
}

// Effect is one effect of a card: Trigger is when it fires ("destroyed", "graveyard",
// "kill", "per_turn", "from_graveyard", "on_field"), Text its rules text (body only).
//
// Draws (EFX-086) is card data: the line draws or searches a card from a deck to a hand. Only
// the engine reads it (an opp_draw_effect trap answers a link whose line carries it); it is never
// serialised, so no view, MCP result or prompt carries it.
type Effect struct {
	Trigger string `json:"trigger"`
	Text    string `json:"text"`
	Draws   bool   `json:"-"`
}

// HasTrigger reports whether the card has an effect with this trigger.
func (c Card) HasTrigger(trigger string) bool {
	for _, e := range c.Effects {
		if e.Trigger == trigger {
			return true
		}
	}
	return false
}

// Cost is the price of summoning a card: field monsters to sacrifice, life points to pay.
type Cost struct {
	Sacrifice int `json:"sacrifice,omitempty"`
	HP        int `json:"hp,omitempty"`
	// Presence is a summon condition, not a price: a monster it matches must stand on the
	// summoner's own field. Nothing is paid and the matched monster stays.
	Presence *Presence `json:"presence,omitempty"`
	// SacrificeMatch limits the sacrifice to own monsters whose name it matches; only
	// meaningful with Sacrifice > 0.
	SacrificeMatch *Presence `json:"sacrifice_match,omitempty"`
	// SacrificeAll lists one requirement per sacrificed monster (RUL-016): a set is legal only
	// when each requirement takes a distinct unit it matches. Sacrifice is then len(SacrificeAll);
	// never set together with SacrificeMatch. Sacrifice weights (RUL-014) do not apply. A pointer
	// keeps Cost comparable; read it through Requirements.
	SacrificeAll *[]Presence `json:"sacrifice_all,omitempty"`
	// SacrificeWeight makes the summoner's own monsters it matches (never a token) count more
	// than 1 toward this card's Sacrifice only (RUL-019); never set with SacrificeMatch or
	// SacrificeAll. A pointer keeps Cost comparable.
	SacrificeWeight *MatchWeight `json:"sacrifice_weight,omitempty"`
}

// MatchWeight is the weight a monster matching Match counts toward one Hiến tế cost.
type MatchWeight struct {
	Match  Presence `json:"match"`
	Weight int      `json:"weight"`
}

// Requirements is SacrificeAll's list, nil when the cost has none.
func (c Cost) Requirements() []Presence {
	if c.SacrificeAll == nil {
		return nil
	}
	return *c.SacrificeAll
}

// Presence names the monster a card needs on its owner's field: exactly one of Name (the
// whole display name), Contains (a substring) or Faction (a faction id). Matching is case-sensitive.
type Presence struct {
	Name     string `json:"name,omitempty"`
	Contains string `json:"contains,omitempty"`
	// Faction matches every non-token card of that faction id (Phe).
	Faction string `json:"faction,omitempty"`
}

// Matches reports whether a card satisfies the condition. Name and Contains read the display
// name; Faction reads Card.Faction and never matches a token. A spell never matches.
func (pr Presence) Matches(c Card) bool {
	if !c.IsMonster() {
		return false // a match names monsters only
	}
	if pr.Name != "" {
		return c.Name == pr.Name
	}
	if pr.Faction != "" {
		return !c.Token && c.Faction == pr.Faction
	}
	return pr.Contains != "" && strings.Contains(c.Name, pr.Contains)
}

// matchesAny is Matches without the monster-only rule (EFX-092: grave_cards with a kind other than
// monster): name equality, faction (never a token) or contains, on a card of any type.
func (pr Presence) matchesAny(c Card) bool {
	if pr.Name != "" {
		return c.Name == pr.Name
	}
	if pr.Faction != "" {
		return !c.Token && c.Faction == pr.Faction
	}
	return pr.Contains != "" && strings.Contains(c.Name, pr.Contains)
}

// AuraTarget picks the units a Trên sân grant reaches (EFX-056). Token true matches tokens only;
// Names matches a card whose name equals any entry, tokens included; otherwise the embedded
// Presence (Name, Faction) decides, and tokens never match a faction.
type AuraTarget struct {
	Presence
	Token bool
	Names []string
}

// Matches reports whether c is a target.
func (t AuraTarget) Matches(c Card) bool {
	switch {
	case t.Token:
		return c.Token
	case len(t.Names) > 0:
		return slices.Contains(t.Names, c.Name)
	}
	return t.Presence.Matches(c)
}

// AuraGrant is a targeted gift of a Trên sân effect: ATK and Bất tử saves to every matching
// other unit on the owner's field.
type AuraGrant struct {
	To           AuraTarget
	ATK, Undying int
}

// Self-destruct conditions a card may declare.
const (
	SDAfterAttack     = "after_attack"
	SDOwnTurnEnd      = "own_turn_end"
	SDOpponentTurnEnd = "opponent_turn_end"
	SDHandEmpty       = "hand_empty"
	SDTargeted        = "targeted"
)

// Triggers of the effects a player activates.
const (
	TriggerDestroyed     = "destroyed"      // Bị phá (EFX-058 search allow-list)
	TriggerGraveyard     = "graveyard"      // Xuống mộ (EFX-058 search allow-list)
	TriggerPerTurn       = "per_turn"       // Mỗi lượt: a field monster, once per turn
	TriggerFromGraveyard = "from_graveyard" // Dưới mộ: a graveyard card, once per turn per index
	TriggerOnField       = "on_field"       // Trên sân: a continuous ATK bonus while on its owner's field
	TriggerTurnEnd       = "turn_end"       // Cuối lượt: a field monster, at the start of its owner's End phase
	TriggerTurnStart     = "turn_start"     // Đầu lượt: a field monster or an environment, at its owner's turn start, after the draw (EFX-050, EFX-071)
	TriggerOppTurnStart  = "opp_turn_start" // Đầu lượt của đối thủ: an environment, at the opponent's turn start, after the draw (EFX-071)
	// TriggerControllerTurnStart (EFX-077): a field monster, at the turn start of the player whose
	// field it stands on (its controller), whoever owns it; after that player's turn_start units.
	TriggerControllerTurnStart = "controller_turn_start"
	TriggerAttack              = "attack"          // Khi tấn công: a monster attacks a monster, before the battle
	TriggerCast                = "cast"            // Kích hoạt: an instant spell is cast from the hand
	TriggerAttacked            = "attacked"        // Khi bị tấn công: a set trap, when the opponent attacks
	TriggerSummoned            = "summoned"        // Khi được Triệu hồi thường: a monster placed by a normal summon
	TriggerHeal                = "heal"            // Khi hồi máu: a field monster, whenever its owner heals
	TriggerLeave               = "leave"           // Rời sân: a monster, whenever it leaves the field by any path (RUL-021)
	TriggerEquipDestroyed      = "equip_destroyed" // Khi quái được gắn bị phá: an equip, when its monster is destroyed (EFX-048)
	TriggerEquipAttached       = "equip_attached"  // Khi gắn: an equip, once its cast resolves onto its monster (EFX-061)
	TriggerOppSummon           = "opp_summon"      // Khi đối thủ Triệu hồi thường: a set trap, after the opponent's normal summon (EFX-033)
	TriggerOppEffect           = "opp_effect"      // Khi đối thủ kích hoạt hiệu ứng: a set trap, answering an opponent's link in a chain (RUL-018)
	// TriggerFromHand (Từ tay, RUL-030): a monster in its owner's hand, answering an opponent's link
	// in a chain; the card is spent to the graveyard, at most one per player per turn.
	TriggerFromHand = "from_hand"
	// TriggerOppDrawEffect (Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài, EFX-086): a set trap, answering
	// an opponent's link whose effect line is labelled as drawing or searching (Effect.Draws).
	TriggerOppDrawEffect = "opp_draw_effect"
	// TriggerAllyBattleDestroyed (Khi quái của bạn bị phá trong chiến đấu) is a set trap, after one of
	// its owner's monsters was destroyed in battle by a monster that survived (EFX-064).
	TriggerAllyBattleDestroyed = "ally_battle_destroyed"
	// TriggerAllyDestroyed (EFX-069): a continuous spell, when a unit on its owner's field is destroyed
	// (battle, effect, Tự huỷ; never a sacrifice, a recall or a save).
	TriggerAllyDestroyed = "ally_destroyed"
	// TriggerOppSpecialSummon (EFX-082): a continuous spell, each time its owner's opponent Special
	// Summons a monster (every summon that is not a Triệu hồi thường, tokens included).
	TriggerOppSpecialSummon = "opp_special_summon"
	// TriggerOppThirdSummon (EFX-078, Khi đối thủ Triệu hồi lá thứ 3): a set trap, answering the
	// third-summon window that opens when the turn player summons their third unit of the turn.
	TriggerOppThirdSummon = "opp_third_summon"
)

// ThirdSummonWindow is the Window of the private decision that answers the turn player's third
// summon of the turn (EFX-078); the match auto-skips it when it offers only skip, as ChainWindow.
const ThirdSummonWindow = "third_summon"

// SelfDestructConditions lists every valid condition.
var SelfDestructConditions = []string{SDAfterAttack, SDOwnTurnEnd, SDOpponentTurnEnd, SDHandEmpty, SDTargeted}

type Ruleset struct {
	StartHP   int `json:"start_hp"`
	StartHand int `json:"start_hand"`
	MaxField  int `json:"max_field"`
	// DeckMin and DeckMax bound each seat's deck (RUL-033: 20 to 30); the two seats may differ.
	DeckMin               int  `json:"deck_min"`
	DeckMax               int  `json:"deck_max"`
	FirstPlayerDrawsTurn1 bool `json:"first_player_draws_turn1"`
	SummonedCanAttack     bool `json:"summoned_can_attack"`
	MaxHand               int  `json:"max_hand"`
	// SpellSlots is the size of each player's Phép/Bẫy row; 0 means DefaultSpellSlots.
	SpellSlots int `json:"spell_slots"`
}

// DefaultSpellSlots is the Phép/Bẫy row size of a Ruleset that leaves SpellSlots at 0.
const DefaultSpellSlots = 3

func DefaultRuleset() Ruleset {
	return Ruleset{StartHP: 30, StartHand: 4, MaxField: 3, DeckMin: 20, DeckMax: 30, MaxHand: 5, SummonedCanAttack: true, SpellSlots: DefaultSpellSlots}
}

// SpellSlot is one card in a Phép/Bẫy slot. EquipTo is the monster slot an equip is attached to,
// -1 for a card that is not an equip: the owner's slot, or the opponent's when EquipOpp is set.
type SpellSlot struct {
	Card    Card `json:"card"`
	EquipTo int  `json:"equip_to"`
	// EquipOpp marks an equip attached to the opponent's monster in EquipTo (EFX-068).
	EquipOpp bool `json:"equip_opp,omitempty"`
	// FaceDown marks a set trap: the opponent's view blanks the card. SetTurn is the turn it was
	// set (engine-only).
	FaceDown bool `json:"face_down,omitempty"`
	SetTurn  int  `json:"-"`
	// Shown (EFX-063, a summon trap's reveal_sets) keeps a face-down card visible to both seats until
	// it leaves its zone; it still fires. ExposeLogged marks that its current stretch of visibility
	// was logged (an expose event). Engine-only.
	Shown        bool `json:"-"`
	ExposeLogged bool `json:"-"`
	// Exposed is set on view copies only: the card is face down but visible to the opponent.
	Exposed bool `json:"exposed,omitempty"`
	// TurnsLeft is a continuous spell's remaining lifetime in its owner's End phases (RUL-015);
	// 0 on every other slot.
	TurnsLeft int `json:"turns_left,omitempty"`
	// Pending marks a field spell whose cast is a link still in the chain (RUL-018): it holds the
	// zone but grants nothing (EquipTo -1, no lock, no upkeep) until the link resolves.
	Pending bool `json:"pending,omitempty"`
	// Counters holds a continuous spell's zone counters by kind (EFX-062), each 1..counterMax(kind).
	// They belong to the slot, so they are lost when the spell leaves. Public.
	Counters map[string]int `json:"-"`
	// CounterView lists the zone counters in CounterKinds order, set only on view copies (Game.side);
	// omitted when the zone has none.
	CounterView []UnitCounter `json:"counters,omitempty"`
	// Activated marks a zone whose Mỗi lượt (per_turn) effect was activated this turn (EFX-062); reset
	// at its owner's turn start and gone with the slot when the spell leaves.
	Activated bool `json:"activated,omitempty"`
}

type Unit struct {
	Card          Card   `json:"card"`
	Stance        Stance `json:"stance"`
	SummonedTurn  int    `json:"summoned_turn"`
	Attacked      bool   `json:"attacked"`
	StanceChanged bool   `json:"stance_changed"`
	// ATKBonus is ATK the unit gained on the field. It belongs to the unit, not the card,
	// so it is lost when the unit leaves the field.
	ATKBonus int `json:"atk_bonus,omitempty"`
	// DEFBonus is DEF the unit gained on the field (EFX-059), like ATKBonus: lost on leave.
	DEFBonus int `json:"def_bonus,omitempty"`
	// Mods are the unit's timed ATK/DEF changes (EFX-059). Never serialised; they belong to the
	// *Unit like AttackLockTurn, so any leave drops them and a Bất tử save keeps them.
	Mods []StatMod `json:"-"`
	// DEFAura and ModView are set only on view copies (Game.side): the continuous DEF (the unit's own
	// Trên sân self_def, RUL-020, and the active mods' DEF), and the
	// active mods themselves.
	DEFAura int           `json:"def_aura,omitempty"`
	ModView []StatModView `json:"mods,omitempty"`
	// ATKAura is the unit's Trên sân ATK bonus, set only on view copies (Game.side): the
	// engine computes it live from the field and never stores it on the game's own units.
	ATKAura int `json:"atk_aura,omitempty"`
	// UndyingBonus is the Bất tử equips give the unit (effective minus Card.Undying), set only
	// on view copies like ATKAura.
	UndyingBonus int `json:"undying_bonus,omitempty"`
	// TauntGranted marks a unit whose Khiêu khích comes only from an equip (not printed), set
	// only on view copies like UndyingBonus.
	TauntGranted bool `json:"taunt_granted,omitempty"`
	// FlyingGranted marks a unit whose Bay comes only from an equip (EFX-061), set only on view
	// copies like TauntGranted.
	FlyingGranted bool `json:"flying_granted,omitempty"`
	// WaterImmuneGranted: the unit is water immune only through an attached equip (CRD-022); view copies only.
	WaterImmuneGranted bool `json:"water_immune_granted,omitempty"`
	// EffectImmune marks a unit an attached equip keeps from being destroyed by effects
	// (EFX-055, Arcane Ward), set only on view copies like TauntGranted.
	EffectImmune bool `json:"effect_immune,omitempty"`
	// Activated marks a unit whose Mỗi lượt effect was activated this turn; reset at its
	// owner's turn start.
	Activated bool `json:"activated,omitempty"`
	// UndyingUsed counts the Bất tử saves made this turn (it can exceed the current effective
	// Bất tử after an equip leaves mid-turn, and then no save is left); reset for both players' units
	// at every turn start.
	UndyingUsed int `json:"undying_used,omitempty"`
	// ExtraAttacks is how many more attacks the unit may make this turn after its first one,
	// granted by an effect; each attack after the first uses one. Reset at its owner's turn
	// start.
	ExtraAttacks int `json:"extra_attacks,omitempty"`
	// AttackLockTurn is the last turn in which the unit cannot attack (EFX-046, set by
	// EffectAPI.LockAttack); the lock is active while the turn is at most this, so it needs no
	// reset. It belongs to the unit and is lost when the unit leaves the field.
	AttackLockTurn int `json:"-"`
	// DeflectTurn is the last turn the unit's Deflect was offered (EFX-067); once per turn.
	DeflectTurn int `json:"-"`
	// AttackLocked marks a unit whose attack lock is active, set only on view copies (Game.side).
	AttackLocked bool `json:"attack_locked,omitempty"`
	// AttackLockWhile names the condition of an equip lock (EFX-068) while it holds, view copies only.
	AttackLockWhile *Presence `json:"attack_lock_while,omitempty"`
	// AttackAsleep marks a unit whose AttackNeeds is unmet (EFX-072), set only on view copies.
	AttackAsleep bool `json:"attack_asleep,omitempty"`
	// Negated marks a unit whose effects and keywords are off (EFX-080), set only on view copies.
	Negated bool `json:"negated,omitempty"`
	// Counters holds the unit's counters by kind (CounterKinds), each 1..MaxCounters. Like
	// ATKBonus they belong to the unit and are lost when it leaves the field.
	Counters map[string]int `json:"-"`
	// CounterView lists the unit's counters in CounterKinds order, set only on view copies
	// (Game.side); omitted when the unit has none.
	CounterView []UnitCounter `json:"counters,omitempty"`
	// Material is the second card of a merged slot (RUL-022, Khắc nhập): it lies under Card, adds its
	// printed ATK and DEF to the unit and has no effects or keywords while it is material. It belongs
	// to the unit and leaves with it. Public, nil when the slot holds one card.
	Material *Card `json:"material,omitempty"`
	// Foreign marks a unit controlled by the player whose field it sits on but owned by the other
	// player (RUL-021): whenever it leaves the field its card goes to the owner's zones, and its
	// turn-start and leave effects belong to the owner. Public.
	Foreign bool `json:"foreign,omitempty"`
}

// CounterKind is one kind of counter a unit or a continuous spell's zone can carry; LabelEN is the
// English twin of Label (data/cards/GLOSSARY.md). Views carry LabelEN (the agent reads English,
// AGT-016); the UI maps back by kind id. Max caps how many of the kind one unit or zone carries
// (EFX-062: each kind has its own).
type CounterKind struct {
	ID      string
	Label   string
	LabelEN string
	Max     int
	// Zone marks a kind a spell's zone may carry (EFX-062: bolt, elixir).
	Zone bool
}

// CounterKinds lists every counter kind, in the order views show them.
var CounterKinds = []CounterKind{
	{"growth", "Trưởng thành", "Growth", MaxCounters, false},
	{"good", "Thiện", "Good", MaxCounters, false},
	{"evil", "Ác", "Evil", MaxCounters, false},
	{"bolt", "Lẫy", "Bolt", 5, true},
	{"elixir", "Kim Đan", "Elixir", 3, true},
	{"egg", "Trứng", "Egg", 2, false},              // EFX-057: a hatching token's counter
	{"tribulation", "Nạn", "Tribulation", 9, true}, // EFX-069: Eighty-One Tribulations' zone counter
}

// MaxCounters is the cap of the unit counter kinds (growth, good, evil); see counterMax for the
// cap of any kind.
const MaxCounters = 2

// counterMax is CounterMax for the engine's own callers.
func counterMax(kind string) int { return CounterMax(kind) }

// CounterMax is the cap of kind, 0 for an unknown kind.
func CounterMax(kind string) int {
	for _, k := range CounterKinds {
		if k.ID == kind {
			return k.Max
		}
	}
	return 0
}

// UnitCounter is one counter kind on a unit, as views show it.
type UnitCounter struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// counterViews lists counts in CounterKinds order, skipping kinds at 0; nil when none.
func counterViews(counts map[string]int) []UnitCounter {
	var out []UnitCounter
	for _, k := range CounterKinds {
		if n := counts[k.ID]; n > 0 {
			out = append(out, UnitCounter{Kind: k.ID, Label: k.LabelEN, Count: n})
		}
	}
	return out
}

// validCounterKind reports whether kind is one of CounterKinds.
func validCounterKind(kind string) bool {
	_, ok := LookupCounterKind(kind)
	return ok
}

// LookupCounterKind returns the CounterKinds entry of kind, ok false for an unknown kind.
func LookupCounterKind(kind string) (CounterKind, bool) {
	for _, k := range CounterKinds {
		if k.ID == kind {
			return k, true
		}
	}
	return CounterKind{}, false
}

// unitCounterKind reports whether kind is a known kind a unit may carry (Zone false).
func unitCounterKind(kind string) bool {
	k, ok := LookupCounterKind(kind)
	return ok && !k.Zone
}

// zoneCounterKind reports whether kind is a known kind a spell's zone may carry (Zone true).
func zoneCounterKind(kind string) bool {
	k, ok := LookupCounterKind(kind)
	return ok && k.Zone
}

// MaxATK caps a monster's effective ATK.
const MaxATK = 99

// MaxDEF caps a monster's effective DEF.
const MaxDEF = 99

// StatMod is a timed ATK/DEF change on a unit (EFX-059): active while the game turn is at most
// UntilTurn.
type StatMod struct {
	ATK, DEF, UntilTurn int
}

// StatModView is one active StatMod as views show it.
type StatModView struct {
	ATK       int `json:"atk,omitempty"`
	DEF       int `json:"def,omitempty"`
	UntilTurn int `json:"until_turn"`
}

// EffectiveDEF is the card's DEF plus the unit's stored bonus, capped at MaxDEF. Battle uses
// Game.effectiveDEF, which adds the active timed mods on top.
func (u *Unit) EffectiveDEF() int {
	return min(u.Card.DEF+u.DEFBonus, MaxDEF)
}

// EffectiveATK is the card's ATK plus the unit's stored bonus, capped at MaxATK. Battle uses
// Game.effectiveATK, which adds the Trên sân aura on top.
func (u *Unit) EffectiveATK() int {
	return min(u.Card.ATK+u.ATKBonus, MaxATK)
}

type EventType string

const (
	EvGameStart    EventType = "game_start"
	EvFirstPlayer  EventType = "first_player"
	EvDraw         EventType = "draw"
	EvTurnStart    EventType = "turn_start"
	EvSummon       EventType = "summon"
	EvCost         EventType = "cost"      // HP was paid; Amount is the HP. Detail "hp": a summon's cost, pay_hp or a continuous spell's cast cost (Card, Zone; EFX-080); "upkeep": a continuous spell's upkeep (Card, Zone)
	EvSacrifice    EventType = "sacrifice" // a monster left the field to pay a summon; Slot is its slot
	EvChangeStance EventType = "change_stance"
	EvAttack       EventType = "attack"
	EvDamage       EventType = "damage"
	EvHeal         EventType = "heal" // the owner's HP rose from an effect; Amount is the HP gained (never 0), Card the source
	EvDestroy      EventType = "destroy"
	EvSelfDestruct EventType = "self_destruct" // a monster destroys itself; Detail is the condition, a destroy follows
	EvPhaseStart   EventType = "phase_start"
	EvPhaseEnd     EventType = "phase_end"
	EvToBattle     EventType = "to_battle"
	EvEndBattle    EventType = "end_battle"
	EvEndTurn      EventType = "end_turn"
	EvDiscard      EventType = "discard"
	EvEffect       EventType = "effect"
	EvActivate     EventType = "activate" // a player activated an effect; Slot for a field monster, Detail "grave:<idx>" for a graveyard card
	EvBuff         EventType = "buff"     // a field monster gained ATK; Amount is the ATK gained, Detail "atk", Slot its slot
	EvCounter      EventType = "counter"  // a field monster's counter count changed; Detail is the kind, Amount the new count, Slot its slot
	EvDecision     EventType = "decision" // Detail "open" when a decision opens, else the chosen option id
	EvGameOver     EventType = "game_over"
	EvShuffle      EventType = "shuffle"       // a player's deck was shuffled; no card
	EvProtect      EventType = "protect"       // Bất tử kept a unit on the field instead of a battle destroy; Slot its slot
	EvWard         EventType = "ward"          // an equip kept a unit from an effect destroy (EFX-055); Slot its slot. Detail "turn" / "damage": a turn ward; "battle": battle damage a Royal Edict prevented (EFX-080), Card the spell, Amount the damage
	EvMill         EventType = "mill"          // an effect sent a monster from the player's deck to the graveyard (EFX-055); public
	EvHatch        EventType = "hatch"         // a hatching token left the field to hatch (EFX-057); Slot its slot
	EvExpose       EventType = "expose"        // a face-down card became visible to the opponent (EFX-063); public, Zone its zone
	EvRetire       EventType = "retire"        // a continuous spell left its zone for the graveyard on its own effect, not destroyed (EFX-069); public, Zone its zone
	EvCreate       EventType = "create"        // an effect created a card into the player's hand (EFX-065); the card is public, HandIdx the owner's only
	EvSteal        EventType = "steal"         // an effect moved a random card from the opponent's hand to the owner's, shown to both (RUL-021)
	EvGraveToDeck  EventType = "grave_to_deck" // an effect shuffled a monster from the player's graveyard into their deck (EFX-066); public
	EvGraveToHand  EventType = "grave_to_hand" // an effect took a card from the player's graveyard into their hand (EFX-092); card public, hand_idx the owner's only
	EvSearch       EventType = "search"        // an effect put a card from the player's deck into their hand, shown to both (EFX-055)
	EvReveal       EventType = "reveal"        // an effect revealed one of the player's top deck cards to both (EFX-055); Detail its position, 0 = top
	EvReturn       EventType = "return"        // Thu hồi returned a unit to its owner's hand, or into its owner's deck (Detail "deck", followed by a shuffle); a token vanishes (Detail "token"); Slot the slot it left
	EvCoinToss     EventType = "coin_toss"     // player = the toss winner, who chooses the order
	EvOrder        EventType = "order"         // the toss winner chose; Detail "first" or "second"
	EvCast         EventType = "cast"          // a player cast a spell from the hand; Detail is the spell kind
	EvSet          EventType = "set"           // a player set a card face down from the hand; Zone is the zone, the other seat sees a blank card
	EvDeclare      EventType = "declare"       // an attack paused for a response window; Slot the attacker's slot, Target + TargetSlot the defender, or Detail "direct"
	EvTrap         EventType = "trap"          // a set trap fired; Card is the trap (now revealed), Zone the zone it left
	EvAttackCancel EventType = "attack_cancel" // a trap cancelled an attack (EFX-034); Player the attacker's owner, Card + Slot the attacker, Detail "defense" when it was sent to defense
	EvLock         EventType = "lock"          // an effect locked a unit out of attacking; Player its owner, Slot its slot, Detail "attack"
	EvBattleSkip   EventType = "battle_skip"   // a cast spell took away its caster's Battle phase for the turn; Player the caster, Card the spell
	EvChain        EventType = "chain"         // a link entered a chain that a window opened on (RUL-018); Player its controller, Card, Detail the link kind, Trigger, Link its depth
	EvWater        EventType = "water"         // the Mực nước changed (RUL-020); Player the effect's owner, Card the source, Amount the new level, Detail "raise", "lower" or "recede" (the End-phase drop, no card)
	EvNegate       EventType = "negate"        // a link was negated and resolved as nothing (RUL-018); Player its controller, Card, Link its depth
	// EvNegateMonsters: a spell negated every monster on the other player's field until the end of
	// the turn, and that player takes no battle damage this turn (EFX-080); Player the caster, Card the spell.
	EvNegateMonsters EventType = "negate_monsters"
	// EvHandTrap: Player answered a chain from the hand (RUL-030); Card is the hand card, now in the graveyard.
	EvHandTrap EventType = "hand_trap"
	// EvDeckLock: a hand trap's deck_lock (RUL-030) locks Player's deck for the rest of the turn: no
	// effect moves a card from it to the hand.
	EvDeckLock EventType = "deck_lock"
)

// Opening step events (RUL-027).
const (
	// EvOpeningChoice: a player answered the opening redraw. No detail: the answer stays hidden
	// until both have answered.
	EvOpeningChoice EventType = "opening_choice"
	// EvRedraw: the opening step resolved a player's redraw (whole hand shuffled back into the
	// deck, the same count drawn). No cards; the draws are draw events.
	EvRedraw EventType = "redraw"
	// EvConcede: Player conceded (RUL-023); a game_over with detail "concede" for the other seat follows.
	EvConcede EventType = "concede"
)

// ChoiceOption is one answer to a pending decision.
type ChoiceOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// LabelEN is the English twin of Label, for the agent seat (AGT-016); the MCP layer serves
	// it as the label. Empty means no twin yet, and the agent then reads Label.
	LabelEN string `json:"label_en,omitempty"`
	// Card is an optional card id the option names, so the UI can show its face; empty when none.
	Card string `json:"card,omitempty"`
}

// Decision is an open choice an effect asked a player to make. It is public unless Private: then the seat that does not decide sees no options.
type Decision struct {
	Decider PlayerID `json:"decider"`
	Card    Card     `json:"card"`
	// Trigger is the effect that offered the decision, so two decisions of one card differ.
	Trigger string         `json:"trigger,omitempty"`
	Options []ChoiceOption `json:"options"`
	// Private hides Options from the seat that does not decide (it sees an empty list).
	Private bool `json:"private,omitempty"`
	// Step is where a multi-step decision is; it may name a hidden card, so it is never serialised.
	Step string `json:"-"`
	// Window names an engine-built response window ("trap"); empty for a decision an effect offered.
	Window string `json:"window,omitempty"`
	// ByOpponent (EFX-081): the decider is the opponent of the card's owner (ctx.offer{ decider =
	// "opponent" }); the card and its hooks stay the owner's.
	ByOpponent bool `json:"by_opponent,omitempty"`
}

type Event struct {
	Seq    int       `json:"seq"`
	Turn   int       `json:"turn"`
	Player PlayerID  `json:"player"`
	Type   EventType `json:"type"`
	Card   *Card     `json:"card,omitempty"`
	Target *Card     `json:"target,omitempty"`
	Slot   *int      `json:"slot,omitempty"` // field slot a summon went into; a pointer so slot 0 still serialises
	Amount int       `json:"amount,omitempty"`
	Detail string    `json:"detail,omitempty"`
	// Trigger is the keyword id of the effect that asked, on decision events only, so an
	// answer is matched to the decision it closed when one card opens several.
	Trigger string `json:"trigger,omitempty"`
	// Label is the chosen option's label, on a decision answer event only, so both seats can
	// name the choice even when the options were private.
	Label string `json:"label,omitempty"`
	// LabelEN is the chosen option's English twin (AGT-016), carried beside Label.
	LabelEN string `json:"label_en,omitempty"`
	// From is "deck" or "grave" on the summon event of a card an effect took from the deck
	// (EFX-006) or the graveyard (EFX-018), so the UI flies it from that pile; empty everywhere
	// else.
	From string `json:"from,omitempty"`
	// Normal is set only on a normal summon from the hand (`summon:*`); no effect summon sets it.
	Normal bool `json:"normal,omitempty"`
	// Foreign marks an event about a foreign unit (RUL-021; controlled by one player, owned by the
	// other). On `summon` the unit lands on the opponent's field: Player is the field's controller,
	// the summoner is the other seat. On `return` Player is the owner (whose hand or deck gets the
	// card) and Slot is on the OPPOSITE player's row. On `destroy` and `sacrifice` Player is the field
	// side and the card goes to the OPPOSITE player's graveyard.
	Foreign bool `json:"foreign,omitempty"`
	// Mod is the Khi tấn công modifier the attacked monster fights at, "<atk>/<def>" (e.g.
	// "-2/-2"), on the effect event (Detail "attack") of a battle whose attacker's on_attack changed it; empty
	// everywhere else.
	Mod string `json:"mod,omitempty"`
	// HandIdx is the hand position a card entered, on the `return` event (Thu hồi) and the `search`
	// event (a searched or taken deck card) only; a pointer so index 0 still serialises. Only the owner's seat keeps it (ViewEvents), so the
	// opponent cannot track the card in the hand.
	HandIdx *int `json:"hand_idx,omitempty"`
	// Zone is the spell zone of a field spell's cast or destroy event: a Phép/Bẫy slot "0".."2"
	// or "env"; empty everywhere else.
	Zone string `json:"zone,omitempty"`
	// TargetSlot is the defender's field slot on a declare event of an attack on a monster; a
	// pointer so slot 0 still serialises.
	TargetSlot *int `json:"target_slot,omitempty"`
	// AttackerMod is what a trap changed the attacker's ATK by for this battle, on the attack
	// event only; omitted when 0.
	AttackerMod int `json:"attacker_mod,omitempty"`
	// UntilTurn is the last turn a timed buff lasts, on a buff event from Boost (EFX-059).
	UntilTurn int `json:"until_turn,omitempty"`
	// Link is a chain link's 1-based depth on a chain or negate event (RUL-018); omitted elsewhere.
	Link int `json:"link,omitempty"`
}

var (
	ErrNotYourTurn   = errors.New("not your turn")
	ErrIllegalAction = errors.New("illegal action")
	ErrGameOver      = errors.New("game over")
	ErrBadDeck       = errors.New("bad deck")
)
