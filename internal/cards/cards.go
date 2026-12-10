// Package cards loads the card pool and decks from YAML files.
package cards

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/engine"

	"gopkg.in/yaml.v3"
)

const maxStat = 99

// Deck is a named, fully expanded list of cards.
type Deck struct {
	Name string
	// NameEN is the optional English display name (UI only, never read by the agent side).
	NameEN string
	Cards  []engine.Card
}

// Series is the set a card belongs to; Code is unique across the pool.
type Series struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Printing is one look of a card. Image is a bare file name inside <dir>/images
// and may be empty. FocusY (`focus_y`, 0-100) is where the art's subject sits
// vertically, in percent from the top: the UI crops a window of the art around it
// (CSS object-position). nil = the UI's default for that face.
type Printing struct {
	Style  string `json:"style"`
	Image  string `json:"image,omitempty"`
	FocusY *int   `json:"focus_y,omitempty"`
}

// Token is a card an effect summons. It is declared in the card data but is never in
// a deck, a pack or the collection. Printings[0] is always "normal".
type Token struct {
	ID, Name  string
	NameVI    string // Vietnamese name (`name_vi`), catalog display only; required (checkNameVI)
	ATK, DEF  int
	Printings []Printing
	// Hatch (EFX-057): the token's hatching rule, its into token resolved at load; nil = none.
	Hatch *engine.Hatch
}

// TokenIDSuffix ends every token id.
const TokenIDSuffix = "_token"

// CardMeta is what the collection needs to know about a card; the rules never
// read it. Printings[0] is the card's default printing.
type CardMeta struct {
	NameVI    string // Vietnamese name (`name_vi`), catalog display only; required (checkNameVI)
	Series    Series
	No        int
	Rarity    string
	Printings []Printing
	Effects   *EffectsMeta // nil when the card has none
	Type      string       // "" = monster, "spell" or "trap" (the card's engine type)
	// Loc holds the raw bilingual texts, {card:<id>} placeholders kept; engine.Card carries the
	// English text with placeholders resolved to English names (AGT-016).
	Loc CardLoc
	// ViResolved is the Vietnamese twin with placeholders resolved to English names (what the
	// engine copy held before AGT-016), for the generated faction docs. Never serialised.
	ViResolved ResolvedVI
}

// ResolvedVI parallels a card's effects (Effects[i]) and carries its display text.
type ResolvedVI struct {
	Effects []string
	Text    string
}

var (
	rarities = map[string]bool{"common": true, "rare": true, "epic": true, "legendary": true}
	styles   = map[string]bool{"normal": true, "fullart": true, "foil": true, "colorless": true, "manga": true}
)

func validRarity(r string) bool { return rarities[r] }

// EffectsMeta is what the effect runner needs of a card's effects: the one script that
// implements all of them and the triggers listed, in data order.
type EffectsMeta struct {
	Script   string
	Triggers []string
}

// effectsYAML is a card's `effects:` block: Script is a bare .lua file name, List the
// effects (each a trigger and the rules text shown to players).
type effectsYAML struct {
	Script string       `yaml:"script"`
	List   []effectYAML `yaml:"list"`
}

type effectYAML struct {
	Trigger string  `yaml:"trigger"`
	Text    string  `yaml:"text"`
	TextEN  *string `yaml:"text_en"` // English twin of Text; pointer tells absent from blank
	// Draws labels a line that draws or searches a card from a deck to a hand (EFX-086), so an
	// opp_draw_effect trap may answer it. Engine-only (engine.Effect.Draws), never serialised.
	Draws bool `yaml:"draws"`
}

// Effect triggers a card may declare.
const (
	TriggerDestroyed = engine.TriggerDestroyed
	TriggerGraveyard = engine.TriggerGraveyard
	TriggerKill      = "kill"
	// TriggerPerTurn: the owner may activate the effect once per turn while the monster is on
	// the field. TriggerFromGraveyard: once per turn while the card lies in the graveyard.
	TriggerPerTurn       = engine.TriggerPerTurn
	TriggerFromGraveyard = engine.TriggerFromGraveyard
	// TriggerOnField: a continuous effect, live while the monster is on its owner's field.
	TriggerOnField = engine.TriggerOnField
	// TriggerTurnEnd: runs at the start of the owner's End phase while the monster is on the field.
	TriggerTurnEnd = engine.TriggerTurnEnd
	// TriggerTurnStart: runs at the owner's turn start, after the draw, while the monster is on the field (EFX-050).
	TriggerTurnStart = engine.TriggerTurnStart
	// TriggerOppTurnStart: runs at the opponent's turn start, after the draw, while the environment is in its zone (EFX-071). Environments only.
	TriggerOppTurnStart = engine.TriggerOppTurnStart
	// TriggerControllerTurnStart: runs at the turn start of the player whose field holds the monster
	// (its controller), whoever owns it (EFX-077). Monsters only.
	TriggerControllerTurnStart = engine.TriggerControllerTurnStart
	// TriggerAttack: runs when the monster attacks a monster, before the battle.
	TriggerAttack = engine.TriggerAttack
	// TriggerCast: the effect of an instant spell, run when it is cast. Spells only.
	TriggerCast = "cast"
	// TriggerAttacked: the effect of a trap set face down, run when the opponent attacks. Traps only.
	TriggerAttacked = engine.TriggerAttacked
	// TriggerSummoned: the effect of a monster, run when a Triệu hồi thường places it. Monsters only.
	TriggerSummoned = engine.TriggerSummoned
	// TriggerOppSummon: the effect of a trap set face down, run after the opponent's Triệu hồi thường (EFX-033). Traps only.
	TriggerOppSummon = engine.TriggerOppSummon
	// TriggerOppEffect: the effect of a trap set face down, run when the opponent puts an effect on the chain (RUL-018). Traps only.
	TriggerOppEffect = engine.TriggerOppEffect
	// TriggerOppDrawEffect: the effect of a trap set face down, run when the opponent puts an effect
	// on the chain whose line is labelled draws (EFX-086). Traps only.
	TriggerOppDrawEffect = engine.TriggerOppDrawEffect
	// TriggerFromHand: Từ tay, the effect of a monster in the hand, run when it answers an opponent's link in a chain (RUL-030). Monsters only.
	TriggerFromHand = engine.TriggerFromHand
	// TriggerAllyBattleDestroyed: the effect of a trap set face down, run when one of its owner's monsters is destroyed in battle (EFX-064). Traps only.
	TriggerAllyBattleDestroyed = engine.TriggerAllyBattleDestroyed
	// TriggerAllyDestroyed: Khi quái của bạn bị phá, continuous spells only (EFX-069).
	TriggerAllyDestroyed = engine.TriggerAllyDestroyed
	// TriggerOppSpecialSummon: Khi đối thủ Triệu hồi ĐB, continuous spells only (EFX-082).
	TriggerOppSpecialSummon = engine.TriggerOppSpecialSummon
	// TriggerOppThirdSummon: Khi đối thủ Triệu hồi lá thứ 3, the effect of a trap set face down, run when it answers the third-summon window (EFX-078). Traps only.
	TriggerOppThirdSummon = engine.TriggerOppThirdSummon
	// TriggerLeave: runs when the monster leaves the field by any path (RUL-021). Monsters only.
	TriggerLeave = engine.TriggerLeave
	// TriggerHeal: runs whenever the owner heals while the monster is on the field. Monsters only.
	TriggerHeal = engine.TriggerHeal
	// TriggerEquipDestroyed: runs when the monster an equip is attached to is destroyed (EFX-048). Equips only.
	TriggerEquipDestroyed = engine.TriggerEquipDestroyed
	// TriggerEquipAttached: runs once an equip's cast resolves onto its monster (EFX-061). Equips only.
	TriggerEquipAttached = engine.TriggerEquipAttached
)

// Triggers lists every valid effect trigger.
var Triggers = []string{TriggerDestroyed, TriggerGraveyard, TriggerKill, TriggerPerTurn, TriggerFromGraveyard, TriggerOnField, TriggerTurnEnd, TriggerTurnStart, TriggerOppTurnStart, TriggerAttack, TriggerCast, TriggerAttacked, TriggerSummoned, TriggerHeal, TriggerOppSummon, TriggerOppEffect, TriggerEquipDestroyed, TriggerEquipAttached, TriggerAllyBattleDestroyed, TriggerAllyDestroyed, TriggerLeave, TriggerControllerTurnStart, TriggerFromHand, TriggerOppSpecialSummon, TriggerOppThirdSummon, TriggerOppDrawEffect}

// bodyRepeatsKeyword reports whether text starts with a keyword label followed
// by ":" (case-insensitive), or with "Khi bị phá".
func bodyRepeatsKeyword(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if strings.HasPrefix(lower, "khi bị phá") {
		return true
	}
	for _, keyword := range keywords {
		rest, ok := strings.CutPrefix(lower, strings.ToLower(keyword.Label))
		if ok && strings.HasPrefix(strings.TrimSpace(rest), ":") {
			return true
		}
	}
	return false
}

// bodyRepeatsKeywordEN reports whether an English text starts with a keyword's English label
// followed by ":" (case-insensitive), the twin of bodyRepeatsKeyword.
func bodyRepeatsKeywordEN(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	for _, keyword := range keywords {
		rest, ok := strings.CutPrefix(lower, strings.ToLower(keyword.LabelEN))
		if ok && strings.HasPrefix(strings.TrimSpace(rest), ":") {
			return true
		}
	}
	return false
}

type printingYAML struct {
	Style  string `yaml:"style"`
	Image  string `yaml:"image"`
	FocusY *int   `yaml:"focus_y"` // pointer: an absent key (UI default) is told from 0 (top)
}

type cardYAML struct {
	ID           string         `yaml:"id"`
	No           int            `yaml:"no"`
	Name         string         `yaml:"name"`
	NameVI       string         `yaml:"name_vi"` // Vietnamese name: required, catalog display only, never in engine.Card (checkNameVI)
	Type         string         `yaml:"type"`    // "" = monster, "spell", "trap"
	Spell        string         `yaml:"spell"`   // spell kind; spells only
	ATK          *int           `yaml:"atk"`     // pointers: a spell must not carry the keys, even as 0
	DEF          *int           `yaml:"def"`
	Rarity       string         `yaml:"rarity"`
	Printings    []printingYAML `yaml:"printings"`
	Effects      *effectsYAML   `yaml:"effects"`
	Cost         *costYAML      `yaml:"cost"`
	SelfDestruct []string       `yaml:"self_destruct"`
	Taunt        bool           `yaml:"taunt"`
	Undying      int            `yaml:"undying"` // Bất tử: battle saves per turn, 1-MaxUndying; 0 = none
	Recall       bool           `yaml:"recall"`  // Thu hồi
	Flying       bool           `yaml:"flying"`  // Bay
	// WaterImmune (RUL-020): a rising Mực nước never recalls the unit; monsters only.
	WaterImmune bool `yaml:"water_immune"`
	// NoSpecialSummon: "Chỉ Triệu hồi thường", never Triệu hồi ĐB (RUL-016).
	NoSpecialSummon bool `yaml:"no_special_summon"`
	// SummonTo: `opponent` puts the monster onto an empty slot of the opponent's field on its normal
	// summon, under their control (RUL-021). Monsters only.
	SummonTo string `yaml:"summon_to"`
	// SummonByTag (EFX-061): a tag id; the monster enters only through a summon_card of a card with it.
	SummonByTag string `yaml:"summon_by_tag"`
	// SpecialByTag (EFX-093): a tag id beside no_special_summon; a summon_card of a card with it may
	// still Triệu hồi ĐB the monster.
	SpecialByTag string `yaml:"special_by_tag"`
	// SummonOpp (RUL-031): `{sacrifice: 1-3}`, Special Summon from the hand onto the opponent's field
	// by sacrificing that many of their monsters. Monsters only.
	SummonOpp *summonOppYAML `yaml:"summon_opp"`
	// SpecialOnly (RUL-031): never Normal Summoned. Monsters only.
	SpecialOnly bool `yaml:"special_only"`
	// TagLimit (EFX-076): a tag the card carries; a field holding a unit with it refuses the card. Monsters only.
	TagLimit string `yaml:"tag_limit"`
	// SummonFree (EFX-076): `{opp_tag}`, a free Special Summon to your own field while the opponent's
	// field holds a unit with that tag. Monsters only.
	SummonFree *summonFreeYAML `yaml:"summon_free"`
	// FollowSummon (CRD-040): `{faction}`, Xuống theo quân: a Special Summon from the hand when another
	// own monster of that faction lands on the owner's field. Monsters only.
	FollowSummon *followSummonYAML `yaml:"follow_summon"`
	// AttackNeeds (EFX-072): the unit attacks only while another own unit matches (Hiện diện's matcher).
	AttackNeeds *presenceYAML `yaml:"attack_needs"`
	// ExposesSets (EFX-063, Mị Châu): while the unit is on a side's field, that side's face-down cards are visible.
	ExposesSets bool `yaml:"exposes_sets"`
	// Deflect (EFX-067, Chú Cuội): once per turn, its owner may move an attack on it to another own unit.
	Deflect     bool            `yaml:"deflect"`
	Faction     string          `yaml:"faction"` // Phe: an engine.Factions id; omitted = none
	Tags        []string        `yaml:"tags"`    // EFX-058: engine.Tags ids; cards only
	Text        string          `yaml:"text"`    // display text of an equip / environment / continuous spell
	TextEN      *string         `yaml:"text_en"` // English twin of Text; same rules
	Equip       *equipYAML      `yaml:"equip"`
	Environment *envYAML        `yaml:"environment"`
	Continuous  *continuousYAML `yaml:"continuous"`
	// OnePerField and CountersStart belong to a continuous spell with effects (EFX-062).
	OnePerField   bool           `yaml:"one_per_field"`
	CountersStart map[string]int `yaml:"counters_start"`
}

// continuousYAML is a continuous spell's `continuous:` (RUL-015); pointers tell an absent key from 0.
type continuousYAML struct {
	Turns               *int  `yaml:"turns"`
	UpkeepHP            *int  `yaml:"upkeep_hp"`
	LockOpponentAttacks *bool `yaml:"lock_opponent_attacks"`
	OppHealToDamage     *bool `yaml:"opp_heal_to_damage"`
	// OppEffectDamageBonus is the extra on each effect damage the opponent takes, 1-maxEffect (EFX-089).
	OppEffectDamageBonus *int  `yaml:"opp_effect_damage_bonus"`
	NegateMonsters       *bool `yaml:"negate_monsters"` // EFX-080
	CastHP               *int  `yaml:"cast_hp"`         // EFX-080
	// FactionLimit is one_each or one_faction (EFX-085).
	FactionLimit *string `yaml:"faction_limit"`
}

// maxContinuousTurns caps a continuous spell's lifetime; maxUpkeepHP its upkeep; maxCastHP its cast cost.
const (
	maxContinuousTurns = 9
	maxUpkeepHP        = 99
	maxCastHP          = 99
)

// equipYAML and envYAML keep the keys as pointers so an absent key is told from 0.
type equipYAML struct {
	ATK     *int  `yaml:"atk"`
	Undying *int  `yaml:"undying"`
	Taunt   *bool `yaml:"taunt"`
	DEF     *int  `yaml:"def"`    // DEF the equip gives, 1-maxEffect (EFX-061)
	Flying  *bool `yaml:"flying"` // grants Bay while attached (EFX-061)
	// WaterImmune: a rising Mực nước never recalls the equipped unit (CRD-022, Nine-Tusk Elephant).
	WaterImmune *bool   `yaml:"water_immune"`
	Faction     *string `yaml:"faction"`
	// ImmuneEffectDestroy: the equipped unit is not destroyed by effects (EFX-055).
	ImmuneEffectDestroy *bool `yaml:"immune_effect_destroy"`
	// Bonus: name-matched extra ATK on top of the base grant (EFX-056).
	Bonus *equipBonusYAML `yaml:"bonus"`
	// PerAlly (CRD-031): {atk, max, faction?} ATK per other own monster of the faction (default: equip.faction).
	PerAlly *equipPerAllyYAML `yaml:"per_ally"`
	// Target "opponent" (EFX-068): cast on an opponent's monster; then atk is -maxEffect..-1 and
	// lock_attack_while may be set, every other grant is refused.
	Target          *string       `yaml:"target"`
	LockAttackWhile *presenceYAML `yaml:"lock_attack_while"`
}

type equipPerAllyYAML struct {
	ATK     *int    `yaml:"atk"`
	Max     *int    `yaml:"max"`
	Faction *string `yaml:"faction"`
}

type equipBonusYAML struct {
	Name *string `yaml:"name"`
	ATK  *int    `yaml:"atk"`
}

type envYAML struct {
	ATK             *int                 `yaml:"atk"`
	DEF             *int                 `yaml:"def"`
	Faction         *string              `yaml:"faction"`
	SacrificeWeight *sacrificeWeightYAML `yaml:"sacrifice_weight"`
	// Stance and OwnOnly filter which units the aura reaches (CRD-011, Enchanted Castle).
	Stance  *string `yaml:"stance"`
	OwnOnly bool    `yaml:"own_only"`
	// HealBonus (CRD-033): the env owner heals this much more on every effect heal, 1-maxEffect.
	HealBonus *int `yaml:"heal_bonus"`
	// Lock is a board-dependent attack lock; only larger_side exists (EFX-083).
	Lock *string `yaml:"lock"`
}

// followSummonYAML is a monster's `follow_summon: {faction}` (CRD-040).
type followSummonYAML struct {
	Faction string `yaml:"faction"`
}

// summonFreeYAML is a monster's `summon_free: {opp_tag}` (EFX-076).
type summonFreeYAML struct {
	OppTag string `yaml:"opp_tag"`
}

// summonOppYAML is a monster's `summon_opp: {sacrifice}` (RUL-031).
type summonOppYAML struct {
	Sacrifice int `yaml:"sacrifice"`
}

// sacrificeWeightYAML is an environment's `sacrifice_weight: {id, weight}` (RUL-014).
type sacrificeWeightYAML struct {
	ID     string `yaml:"id"`
	Weight int    `yaml:"weight"`
}

// maxFieldText caps the display text of an equip / environment spell, in runes.
const maxFieldText = 200

// maxEffect is the largest ATK bonus an equip or environment gives.
const maxEffect = 9

// costYAML keeps the keys as pointers so an explicit 0 is told from an absent key.
type costYAML struct {
	Sacrifice *int          `yaml:"sacrifice"`
	HP        *int          `yaml:"hp"`
	Presence  *presenceYAML `yaml:"presence"`
	// SacrificeMatch limits which own monsters may be sacrificed; same shape as presence.
	SacrificeMatch *presenceYAML `yaml:"sacrifice_match"`
	// SacrificeAll names each sacrificed monster (RUL-016); replaces sacrifice / sacrifice_match.
	SacrificeAll []presenceYAML `yaml:"sacrifice_all"`
	// SacrificeWeight makes matching own monsters count more toward this card's sacrifice (RUL-019).
	SacrificeWeight *costWeightYAML `yaml:"sacrifice_weight"`
}

// costWeightYAML is a cost's `sacrifice_weight: {name | contains | faction, weight}`.
type costWeightYAML struct {
	presenceYAML `yaml:",inline"`
	Weight       *int `yaml:"weight"`
}

// presenceYAML: exactly one of name / contains, 1-maxPresenceText characters after trimming.
type presenceYAML struct {
	Name     *string `yaml:"name"`
	Contains *string `yaml:"contains"`
	Faction  *string `yaml:"faction"`
}

const maxPresenceText = 40

// parsePresence validates a presence-shaped cost key (nil in, nil out): exactly one of
// name / contains / faction, 1-maxPresenceText characters after trimming.
func parsePresence(file, id, field string, pr *presenceYAML) (*engine.Presence, error) {
	if pr == nil {
		return nil, nil
	}
	set := 0
	for _, p := range []*string{pr.Name, pr.Contains, pr.Faction} {
		if p != nil {
			set++
		}
	}
	if set != 1 {
		return nil, fmt.Errorf("%s: card %q %s needs exactly one of name, contains or faction", file, id, field)
	}
	text, key := "", "name"
	switch {
	case pr.Name != nil:
		text = *pr.Name
	case pr.Contains != nil:
		text, key = *pr.Contains, "contains"
	default:
		text, key = *pr.Faction, "faction"
	}
	text = strings.TrimSpace(text)
	if key == "faction" {
		if !engine.ValidFaction(text) {
			return nil, fmt.Errorf("%s: card %q %s.faction %q is not a known faction", file, id, field, text)
		}
		return &engine.Presence{Faction: text}, nil
	}
	if n := utf8.RuneCountInString(text); n < 1 || n > maxPresenceText {
		return nil, fmt.Errorf("%s: card %q %s.%s must be 1-%d characters", file, id, field, key, maxPresenceText)
	}
	if key == "name" {
		return &engine.Presence{Name: text}, nil
	}
	return &engine.Presence{Contains: text}, nil
}

// parseCostWeight validates a cost's sacrifice_weight (RUL-019): it needs a sacrifice of at
// least 2, never goes with sacrifice_match or sacrifice_all, takes one presence-shaped match and
// a weight of 2-engine.MaxSacrificeWeight.
func parseCostWeight(file, id string, cost *costYAML, sw *costWeightYAML) (*engine.MatchWeight, error) {
	if cost.SacrificeMatch != nil || cost.SacrificeAll != nil {
		return nil, fmt.Errorf("%s: card %q cost.sacrifice_weight cannot go with cost.sacrifice_match or cost.sacrifice_all", file, id)
	}
	if cost.Sacrifice == nil || *cost.Sacrifice < 2 {
		return nil, fmt.Errorf("%s: card %q cost.sacrifice_weight needs cost.sacrifice of at least 2", file, id)
	}
	if sw.Weight == nil || *sw.Weight < 2 || *sw.Weight > engine.MaxSacrificeWeight {
		return nil, fmt.Errorf("%s: card %q cost.sacrifice_weight.weight must be 2-%d", file, id, engine.MaxSacrificeWeight)
	}
	match, err := parsePresence(file, id, "cost.sacrifice_weight", &sw.presenceYAML)
	if err != nil {
		return nil, err
	}
	return &engine.MatchWeight{Match: *match, Weight: *sw.Weight}, nil
}

// Cost ranges: sacrifice 1-maxCostSacrifice, hp 1-maxStat.
const maxCostSacrifice = 3

type tokenYAML struct {
	ID        string         `yaml:"id"`
	Name      string         `yaml:"name"`
	NameVI    string         `yaml:"name_vi"` // as cardYAML.NameVI
	ATK       int            `yaml:"atk"`
	DEF       int            `yaml:"def"`
	Printings []printingYAML `yaml:"printings"`
	Hatch     *hatchYAML     `yaml:"hatch"`
}

// hatchYAML is a token's `hatch: { at, into, count }` (EFX-057): at 1-9 egg counters (the egg
// kind caps at 2, so at most 2 is reachable), into a declared token, count 1-3.
type hatchYAML struct {
	At    int    `yaml:"at"`
	Into  string `yaml:"into"`
	Count int    `yaml:"count"`
}

// checkNameVI validates the required Vietnamese name (`name_vi`): 1-30 characters once trimmed.
// It never reaches engine.Card, so no match view, MCP result or prompt carries it; only CardMeta /
// Token keep it, for the catalog's `name_vi` in GET /api/cards.
func checkNameVI(file, kind, id, nameVI string) error {
	if strings.TrimSpace(nameVI) == "" {
		return fmt.Errorf("%s: %s %q name_vi is required", file, kind, id)
	}
	if n := len([]rune(strings.TrimSpace(nameVI))); n > 30 {
		return fmt.Errorf("%s: %s %q name_vi must be at most 30 characters", file, kind, id)
	}
	return nil
}

type cardFileYAML struct {
	Series Series      `yaml:"series"`
	Cards  []cardYAML  `yaml:"cards"`
	Tokens []tokenYAML `yaml:"tokens"`
}

type deckYAML struct {
	Name   string `yaml:"name"`
	NameEN string `yaml:"name_en"`
	Cards  []struct {
		ID       string `yaml:"id"`
		Count    int    `yaml:"count"`
		Printing string `yaml:"printing"`
	} `yaml:"cards"`
}

func yamlFiles(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// decodeStrict decodes YAML and rejects keys the target struct does not know,
// so a misplaced or misspelled key is a load error instead of silently ignored.
func decodeStrict(b []byte, out any) error {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil && !errors.Is(err, io.EOF) { // io.EOF: empty file
		return err
	}
	return nil
}

// LoadSeries returns the series every card file in dir declares, in file-name order, with the
// same series checks as LoadPool (code and name present, each code once). A series whose file
// has no card yet is listed too, so a coming-soon pack can name it (CRD-006).
func LoadSeries(dir string) ([]Series, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, err
	}
	var out []Series
	seen := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var head struct {
			Series Series `yaml:"series"`
		}
		if err := yaml.Unmarshal(b, &head); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		s := head.Series
		if s.Code == "" || s.Name == "" {
			return nil, fmt.Errorf("%s: missing series (need series.code and series.name)", f)
		}
		if prev, dup := seen[s.Code]; dup {
			return nil, fmt.Errorf("%s: series code %q already declared in %s", f, s.Code, prev)
		}
		seen[s.Code] = f
		out = append(out, s)
	}
	return out, nil
}

// LoadPool reads every *.yaml in dir and returns cards and their metadata keyed
// by id, plus the tokens the files declare (never part of the pool). A card in the
// pool carries its default printing. The pre-series list format is refused.
func LoadPool(dir string) (map[string]engine.Card, map[string]CardMeta, map[string]Token, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, nil, nil, err
	}
	pool := map[string]engine.Card{}
	meta := map[string]CardMeta{}
	tokens := map[string]Token{}
	hatches := map[string]fileHatch{}        // EFX-057, resolved once every token is loaded
	seriesFile := map[string]string{}        // series code -> file that declared it
	seriesNos := map[string]map[int]string{} // series code -> no -> card id
	var refSources []refSource               // every card's raw texts, resolved once all names are known
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, nil, err
		}
		var node yaml.Node
		if err := yaml.Unmarshal(b, &node); err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", f, err)
		}
		if len(node.Content) > 0 && node.Content[0].Kind == yaml.SequenceNode {
			return nil, nil, nil, fmt.Errorf("%s: old list format; move to `series:` + `cards:` (see data/cards/basic.yaml)", f)
		}
		var file cardFileYAML
		if err := decodeStrict(b, &file); err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", f, err)
		}
		series := file.Series
		if series.Code == "" || series.Name == "" {
			return nil, nil, nil, fmt.Errorf("%s: missing series (need series.code and series.name)", f)
		}
		if prev, dup := seriesFile[series.Code]; dup {
			return nil, nil, nil, fmt.Errorf("%s: series code %q already declared in %s", f, series.Code, prev)
		}
		seriesFile[series.Code] = f
		seriesNos[series.Code] = map[int]string{}
		for _, c := range file.Cards {
			if c.ID == "" {
				return nil, nil, nil, fmt.Errorf("%s: card %q has empty id", f, c.Name)
			}
			if _, dup := pool[c.ID]; dup {
				return nil, nil, nil, fmt.Errorf("%s: duplicate card id %q", f, c.ID)
			}
			c.Name = strings.TrimSpace(c.Name)
			if n := len([]rune(c.Name)); n < 1 || n > 30 {
				return nil, nil, nil, fmt.Errorf("%s: card %q name must be 1-30 characters", f, c.ID)
			}
			if err := checkNameVI(f, "card", c.ID, c.NameVI); err != nil {
				return nil, nil, nil, err
			}
			spell, err := checkCardKind(f, c)
			if err != nil {
				return nil, nil, nil, err
			}
			atk, def := 0, 0 // a monster may omit either (0)
			if c.ATK != nil {
				atk = *c.ATK
			}
			if c.DEF != nil {
				def = *c.DEF
			}
			if atk < 0 || atk > maxStat || def < 0 || def > maxStat {
				return nil, nil, nil, fmt.Errorf("%s: card %q stats out of range 0-%d (atk=%d def=%d)", f, c.ID, maxStat, atk, def)
			}
			if c.No < 1 {
				return nil, nil, nil, fmt.Errorf("%s: card %q has invalid no %d (want a positive integer)", f, c.ID, c.No)
			}
			if other, dup := seriesNos[series.Code][c.No]; dup {
				return nil, nil, nil, fmt.Errorf("%s: duplicate no %d in series %s (cards %q and %q)", f, c.No, series.Code, other, c.ID)
			}
			seriesNos[series.Code][c.No] = c.ID
			if !validRarity(c.Rarity) {
				return nil, nil, nil, fmt.Errorf("%s: card %q has unknown rarity %q (want common|rare|epic|legendary)", f, c.ID, c.Rarity)
			}
			if len(c.Printings) == 0 {
				return nil, nil, nil, fmt.Errorf("%s: card %q needs at least one printing", f, c.ID)
			}
			printings, err := parsePrintings(dir, f, "card", c.ID, c.Printings)
			if err != nil {
				return nil, nil, nil, err
			}
			var loc CardLoc
			card := engine.Card{ID: c.ID, Name: c.Name, ATK: atk, DEF: def, Printing: printings[0].Style}
			trap := c.Type == engine.CardTypeTrap
			if spell {
				card.Type, card.Spell = engine.CardTypeSpell, c.Spell
			}
			if trap {
				card.Type = engine.CardTypeTrap
				if c.Effects == nil || !(len(c.Effects.List) == 1 || isWardPair(c.Effects.List)) {
					return nil, nil, nil, fmt.Errorf("%s: card %q is a trap and needs effects with exactly one %s, %s, %s, %s, %s or %s effect (or the pair %s + %s)", f, c.ID, TriggerAttacked, TriggerOppSummon, TriggerOppEffect, TriggerOppDrawEffect, TriggerAllyBattleDestroyed, TriggerOppThirdSummon, TriggerAttacked, TriggerOppEffect)
				}
			}
			var effectsMeta *EffectsMeta
			if c.Effects != nil {
				if c.Effects.Script == "" {
					return nil, nil, nil, fmt.Errorf("%s: card %q effects needs a script", f, c.ID)
				}
				if !ValidScriptName(c.Effects.Script) {
					return nil, nil, nil, fmt.Errorf("%s: card %q effects script %q must be a bare .lua file name", f, c.ID, c.Effects.Script)
				}
				if len(c.Effects.List) == 0 {
					return nil, nil, nil, fmt.Errorf("%s: card %q effects needs a non-empty list", f, c.ID)
				}
				effectsMeta = &EffectsMeta{Script: c.Effects.Script}
				for _, e := range c.Effects.List {
					if e.Trigger == "" {
						return nil, nil, nil, fmt.Errorf("%s: card %q effect needs a trigger", f, c.ID)
					}
					if !slices.Contains(Triggers, e.Trigger) {
						return nil, nil, nil, fmt.Errorf("%s: card %q effect trigger %q must be one of %s", f, c.ID, e.Trigger, strings.Join(Triggers, ", "))
					}
					// Từ tay answers from the hand (RUL-030): monsters only.
					if e.Trigger == TriggerFromHand && (spell || trap) {
						return nil, nil, nil, fmt.Errorf("%s: card %q trigger %q is for monsters only", f, c.ID, e.Trigger)
					}
					equip := spell && c.Spell == engine.SpellEquip
					// Two messages (EFX-053): the equip trigger elsewhere, and another trigger on an equip.
					if (e.Trigger == TriggerEquipDestroyed || e.Trigger == TriggerEquipAttached) && !equip {
						return nil, nil, nil, fmt.Errorf("%s: card %q trigger %q is for equips only", f, c.ID, e.Trigger)
					}
					// CRD-022: an equip may also list kill (Tiêu diệt: its monster destroyed one in battle).
					if equip && e.Trigger != TriggerEquipDestroyed && e.Trigger != TriggerEquipAttached && e.Trigger != TriggerKill {
						return nil, nil, nil, fmt.Errorf("%s: card %q is an equip spell and its effects may only use triggers %q, %q and %q, not %q", f, c.ID, TriggerEquipAttached, TriggerEquipDestroyed, TriggerKill, e.Trigger)
					}
					// An equip lists equip_attached, equip_destroyed and kill, each at most once (EFX-061, CRD-022).
					if equip && len(c.Effects.List) > 3 {
						return nil, nil, nil, fmt.Errorf("%s: card %q is an equip spell and may list at most one %s, one %s and one %s effect", f, c.ID, TriggerEquipAttached, TriggerEquipDestroyed, TriggerKill)
					}
					env := spell && c.Spell == engine.SpellEnvironment
					// An environment may list per_turn (EFX-044), turn_start and opp_turn_start (EFX-071);
					// opp_turn_start belongs to environments and (EFX-084) continuous spells only.
					if e.Trigger == TriggerOppTurnStart && !env && !(spell && c.Spell == engine.SpellContinuous) {
						return nil, nil, nil, fmt.Errorf("%s: card %q trigger %q is for environments and continuous spells only", f, c.ID, e.Trigger)
					}
					// ally_destroyed (EFX-069) and opp_special_summon (EFX-082) belong to continuous spells only.
					if (e.Trigger == TriggerAllyDestroyed || e.Trigger == TriggerOppSpecialSummon) && !(spell && c.Spell == engine.SpellContinuous) {
						return nil, nil, nil, fmt.Errorf("%s: card %q trigger %q is for continuous spells only", f, c.ID, e.Trigger)
					}
					if spell && c.Spell == engine.SpellContinuous {
						if !slices.Contains(continuousTriggers, e.Trigger) {
							return nil, nil, nil, fmt.Errorf("%s: card %q is a continuous spell and its effects may only use %s, not %q", f, c.ID, strings.Join(continuousTriggers, ", "), e.Trigger)
						}
					} else if env {
						if e.Trigger != TriggerPerTurn && e.Trigger != TriggerTurnStart && e.Trigger != TriggerOppTurnStart {
							return nil, nil, nil, fmt.Errorf("%s: card %q is an environment spell and its effects may only use trigger %q, %q or %q, not %q", f, c.ID, TriggerPerTurn, TriggerTurnStart, TriggerOppTurnStart, e.Trigger)
						}
					} else if !equip && (e.Trigger == TriggerCast) != spell {
						return nil, nil, nil, fmt.Errorf("%s: card %q trigger %q is for spells only, and a spell lists only it", f, c.ID, e.Trigger)
					}
					if (e.Trigger == TriggerAttacked || e.Trigger == TriggerOppSummon || e.Trigger == TriggerOppEffect || e.Trigger == TriggerOppDrawEffect || e.Trigger == TriggerAllyBattleDestroyed || e.Trigger == TriggerOppThirdSummon) != trap {
						return nil, nil, nil, fmt.Errorf("%s: card %q trigger %q is for traps only, and a trap lists only %s, %s, %s, %s, %s or %s", f, c.ID, e.Trigger, TriggerAttacked, TriggerOppSummon, TriggerOppEffect, TriggerOppDrawEffect, TriggerAllyBattleDestroyed, TriggerOppThirdSummon)
					}
					// A Trên sân line never becomes a chain link, so a draw label on it could never be answered.
					if e.Draws && e.Trigger == TriggerOnField {
						return nil, nil, nil, fmt.Errorf("%s: card %q effect %q cannot carry draws (it is never a chain link)", f, c.ID, e.Trigger)
					}
					if slices.Contains(effectsMeta.Triggers, e.Trigger) {
						return nil, nil, nil, fmt.Errorf("%s: card %q lists effect trigger %q twice", f, c.ID, e.Trigger)
					}
					if strings.TrimSpace(e.Text) == "" {
						return nil, nil, nil, fmt.Errorf("%s: card %q effect %q needs text", f, c.ID, e.Trigger)
					}
					if bodyRepeatsKeyword(e.Text) {
						return nil, nil, nil, fmt.Errorf("%s: card %q effect text must not start with a keyword label; set trigger instead", f, c.ID)
					}
					localText, err := parseLocalText(f, c.ID, fmt.Sprintf("effect %q", e.Trigger), e.Text, e.TextEN)
					if err != nil {
						return nil, nil, nil, err
					}
					loc.Effects = append(loc.Effects, localText)
					effectsMeta.Triggers = append(effectsMeta.Triggers, e.Trigger)
					card.Effects = append(card.Effects, engine.Effect{Trigger: e.Trigger, Text: e.Text, Draws: e.Draws})
				}
			}
			if c.Cost != nil {
				if c.Cost.SacrificeAll != nil {
					if c.Cost.Sacrifice != nil || c.Cost.SacrificeMatch != nil {
						return nil, nil, nil, fmt.Errorf("%s: card %q cost.sacrifice_all replaces cost.sacrifice and cost.sacrifice_match", f, c.ID)
					}
					if n := len(c.Cost.SacrificeAll); n < 1 || n > maxCostSacrifice {
						return nil, nil, nil, fmt.Errorf("%s: card %q cost.sacrifice_all needs 1-%d entries", f, c.ID, maxCostSacrifice)
					}
					reqs := make([]engine.Presence, 0, len(c.Cost.SacrificeAll))
					for i := range c.Cost.SacrificeAll {
						pr, err := parsePresence(f, c.ID, fmt.Sprintf("cost.sacrifice_all[%d]", i), &c.Cost.SacrificeAll[i])
						if err != nil {
							return nil, nil, nil, err
						}
						reqs = append(reqs, *pr)
					}
					card.Cost.SacrificeAll = &reqs
					card.Cost.Sacrifice = len(reqs)
				}
				if c.Cost.Sacrifice == nil && c.Cost.HP == nil && c.Cost.Presence == nil && c.Cost.SacrificeMatch == nil && c.Cost.SacrificeAll == nil {
					return nil, nil, nil, fmt.Errorf("%s: card %q cost needs sacrifice, hp or presence", f, c.ID)
				}
				pr, err := parsePresence(f, c.ID, "cost.presence", c.Cost.Presence)
				if err != nil {
					return nil, nil, nil, err
				}
				card.Cost.Presence = pr
				if c.Cost.SacrificeMatch != nil && c.Cost.Sacrifice == nil {
					return nil, nil, nil, fmt.Errorf("%s: card %q cost.sacrifice_match needs cost.sacrifice", f, c.ID)
				}
				sm, err := parsePresence(f, c.ID, "cost.sacrifice_match", c.Cost.SacrificeMatch)
				if err != nil {
					return nil, nil, nil, err
				}
				card.Cost.SacrificeMatch = sm
				if v := c.Cost.Sacrifice; v != nil {
					if *v < 1 || *v > maxCostSacrifice {
						return nil, nil, nil, fmt.Errorf("%s: card %q cost.sacrifice %d out of range 1-%d", f, c.ID, *v, maxCostSacrifice)
					}
					card.Cost.Sacrifice = *v
				}
				if sw := c.Cost.SacrificeWeight; sw != nil {
					mw, err := parseCostWeight(f, c.ID, c.Cost, sw)
					if err != nil {
						return nil, nil, nil, err
					}
					card.Cost.SacrificeWeight = mw
				}
				if v := c.Cost.HP; v != nil {
					if *v < 1 || *v > maxStat {
						return nil, nil, nil, fmt.Errorf("%s: card %q cost.hp %d out of range 1-%d", f, c.ID, *v, maxStat)
					}
					card.Cost.HP = *v
				}
			}
			if c.SelfDestruct != nil {
				if len(c.SelfDestruct) == 0 {
					return nil, nil, nil, fmt.Errorf("%s: card %q self_destruct must not be empty", f, c.ID)
				}
				seen := map[string]bool{}
				for _, condition := range c.SelfDestruct {
					if !slices.Contains(engine.SelfDestructConditions, condition) {
						return nil, nil, nil, fmt.Errorf("%s: card %q self_destruct %q must be one of %s", f, c.ID, condition, strings.Join(engine.SelfDestructConditions, "|"))
					}
					if seen[condition] {
						return nil, nil, nil, fmt.Errorf("%s: card %q self_destruct %q listed twice", f, c.ID, condition)
					}
					seen[condition] = true
				}
				card.SelfDestruct = slices.Clone(c.SelfDestruct)
			}
			if spell && c.Spell == engine.SpellInstant && c.Effects == nil {
				return nil, nil, nil, fmt.Errorf("%s: card %q is a spell and needs effects", f, c.ID)
			}
			if err := parseFieldSpell(f, c, &card); err != nil {
				return nil, nil, nil, err
			}
			if c.TextEN != nil && card.Text == "" {
				return nil, nil, nil, fmt.Errorf("%s: card %q has text_en but no text", f, c.ID)
			}
			if card.Text != "" {
				localText, err := parseLocalText(f, c.ID, "text", card.Text, c.TextEN)
				if err != nil {
					return nil, nil, nil, err
				}
				if n := utf8.RuneCountInString(localText.EN); n > maxFieldText {
					return nil, nil, nil, fmt.Errorf("%s: card %q text_en needs 1-%d characters", f, c.ID, maxFieldText)
				}
				loc.Text = &localText
			}
			card.Taunt = c.Taunt
			if c.Undying < 0 || c.Undying > engine.MaxUndying {
				return nil, nil, nil, fmt.Errorf("%s: card %q undying %d out of range 0-%d (0 = none)", f, c.ID, c.Undying, engine.MaxUndying)
			}
			card.Undying = c.Undying
			card.Recall = c.Recall
			card.Flying = c.Flying
			card.WaterImmune = c.WaterImmune
			card.NoSpecialSummon = c.NoSpecialSummon
			switch c.SummonTo {
			case "":
			case engine.SummonToOpponent:
				// It is only ever Triệu hồi thường, so every Triệu hồi ĐB refuses it; nothing is
				// sacrificed or required for it, and a Khi được Triệu hồi thường would run for the wrong seat.
				if c.Cost != nil && ((c.Cost.Sacrifice != nil && *c.Cost.Sacrifice > 0) || c.Cost.Presence != nil || c.Cost.SacrificeMatch != nil || len(c.Cost.SacrificeAll) > 0) {
					return nil, nil, nil, fmt.Errorf("%s: card %q summons to the opponent and cannot have a Hiến tế or Hiện diện cost", f, c.ID)
				}
				if c.Effects != nil {
					for _, e := range c.Effects.List {
						if e.Trigger == TriggerSummoned {
							return nil, nil, nil, fmt.Errorf("%s: card %q summons to the opponent and cannot have a %s effect", f, c.ID, TriggerSummoned)
						}
					}
				}
				card.SummonTo = c.SummonTo
				card.NoSpecialSummon = true
			default:
				return nil, nil, nil, fmt.Errorf("%s: card %q summon_to %q must be %q", f, c.ID, c.SummonTo, engine.SummonToOpponent)
			}
			if c.Type == "" {
				card.OnePerField = c.OnePerField
			}
			if so := c.SummonOpp; so != nil {
				if so.Sacrifice < 1 || so.Sacrifice > engine.MaxSummonOppSacrifice {
					return nil, nil, nil, fmt.Errorf("%s: card %q summon_opp.sacrifice %d out of range 1-%d", f, c.ID, so.Sacrifice, engine.MaxSummonOppSacrifice)
				}
				if c.SummonTo != "" || strings.TrimSpace(c.SummonByTag) != "" || c.NoSpecialSummon {
					return nil, nil, nil, fmt.Errorf("%s: card %q summon_opp cannot go with summon_to, summon_by_tag or no_special_summon", f, c.ID)
				}
				card.SummonOpp = &engine.SummonOpp{Sacrifice: so.Sacrifice}
			}
			card.SpecialOnly = c.SpecialOnly
			if sf := c.SummonFree; sf != nil {
				tag := strings.TrimSpace(sf.OppTag)
				if !engine.ValidTag(tag) {
					return nil, nil, nil, fmt.Errorf("%s: card %q summon_free.opp_tag %q is not a known tag", f, c.ID, sf.OppTag)
				}
				if c.SummonTo != "" || strings.TrimSpace(c.SummonByTag) != "" || c.NoSpecialSummon {
					return nil, nil, nil, fmt.Errorf("%s: card %q summon_free cannot go with summon_to, summon_by_tag or no_special_summon", f, c.ID)
				}
				card.SummonFree = &engine.SummonFree{OppTag: tag}
			}
			if fs := c.FollowSummon; fs != nil {
				faction, err := parseFaction(f, c.ID, "follow_summon.faction", fs.Faction)
				if err != nil {
					return nil, nil, nil, err
				}
				if strings.TrimSpace(c.SummonByTag) != "" || c.NoSpecialSummon {
					return nil, nil, nil, fmt.Errorf("%s: card %q follow_summon cannot go with summon_by_tag or no_special_summon", f, c.ID)
				}
				card.FollowSummon = &engine.FollowSummon{Faction: faction}
			}
			if tag := strings.TrimSpace(c.SummonByTag); tag != "" {
				if !engine.ValidTag(tag) {
					return nil, nil, nil, fmt.Errorf("%s: card %q summon_by_tag %q is not a known tag", f, c.ID, tag)
				}
				card.SummonByTag = tag
			}
			if tag := strings.TrimSpace(c.SpecialByTag); tag != "" {
				switch {
				case !c.NoSpecialSummon:
					return nil, nil, nil, fmt.Errorf("%s: card %q special_by_tag needs no_special_summon", f, c.ID)
				case c.SummonTo != "" || strings.TrimSpace(c.SummonByTag) != "":
					return nil, nil, nil, fmt.Errorf("%s: card %q special_by_tag cannot go with summon_to or summon_by_tag", f, c.ID)
				case !engine.ValidTag(tag):
					return nil, nil, nil, fmt.Errorf("%s: card %q special_by_tag %q is not a known tag", f, c.ID, tag)
				}
				card.SpecialByTag = tag
			}
			needs, err := parsePresence(f, c.ID, "attack_needs", c.AttackNeeds)
			if err != nil {
				return nil, nil, nil, err
			}
			card.AttackNeeds = needs
			card.ExposesSets = c.ExposesSets
			card.Deflect = c.Deflect
			if faction := strings.TrimSpace(c.Faction); faction != "" {
				if !engine.ValidFaction(faction) {
					return nil, nil, nil, fmt.Errorf("%s: card %q faction %q is not a faction", f, c.ID, faction)
				}
				card.Faction = faction
			}
			tags, err := parseTags(f, c.ID, c.Tags)
			if err != nil {
				return nil, nil, nil, err
			}
			card.Tags = tags
			if lim := strings.TrimSpace(c.TagLimit); lim != "" {
				if !slices.Contains(tags, lim) {
					return nil, nil, nil, fmt.Errorf("%s: card %q tag_limit %q must be one of its tags", f, c.ID, c.TagLimit)
				}
				card.TagLimit = lim
			}
			pool[c.ID] = card
			meta[c.ID] = CardMeta{NameVI: strings.TrimSpace(c.NameVI), Series: series, No: c.No, Rarity: c.Rarity, Printings: printings, Effects: effectsMeta, Type: card.Type, Loc: loc}
			refSources = append(refSources, refSource{file: f, kind: "card", id: c.ID, loc: loc})
		}
		for _, t := range file.Tokens {
			if !strings.HasSuffix(t.ID, TokenIDSuffix) || len(t.ID) == len(TokenIDSuffix) {
				return nil, nil, nil, fmt.Errorf("%s: token id %q must end in %q", f, t.ID, TokenIDSuffix)
			}
			if _, dup := tokens[t.ID]; dup {
				return nil, nil, nil, fmt.Errorf("%s: duplicate token id %q", f, t.ID)
			}
			if n := len([]rune(strings.TrimSpace(t.Name))); n < 1 || n > 30 {
				return nil, nil, nil, fmt.Errorf("%s: token %q name must be 1-30 characters", f, t.ID)
			}
			if err := checkNameVI(f, "token", t.ID, t.NameVI); err != nil {
				return nil, nil, nil, err
			}
			if t.ATK < 0 || t.ATK > maxStat || t.DEF < 0 || t.DEF > maxStat {
				return nil, nil, nil, fmt.Errorf("%s: token %q stats out of range 0-%d (atk=%d def=%d)", f, t.ID, maxStat, t.ATK, t.DEF)
			}
			printings, err := parsePrintings(dir, f, "token", t.ID, t.Printings)
			if err != nil {
				return nil, nil, nil, err
			}
			if printings[0].Style != "normal" {
				return nil, nil, nil, fmt.Errorf("%s: token %q first printing must be normal, got %q", f, t.ID, printings[0].Style)
			}
			tokens[t.ID] = Token{ID: t.ID, Name: strings.TrimSpace(t.Name), NameVI: strings.TrimSpace(t.NameVI), ATK: t.ATK, DEF: t.DEF, Printings: printings}
			if t.Hatch != nil {
				hatches[t.ID] = fileHatch{file: f, h: *t.Hatch}
			}
		}
	}
	for id, fh := range hatches {
		h := fh.h
		into, ok := tokens[h.Into]
		switch {
		case h.At < 1 || h.At > engine.CounterMax("egg"):
			return nil, nil, nil, fmt.Errorf("%s: token %q hatch.at %d out of range 1-%d", fh.file, id, h.At, engine.CounterMax("egg"))
		case h.Count < 1 || h.Count > 3:
			return nil, nil, nil, fmt.Errorf("%s: token %q hatch.count %d out of range 1-3", fh.file, id, h.Count)
		case !ok || h.Into == id:
			return nil, nil, nil, fmt.Errorf("%s: token %q hatch.into %q is not another token", fh.file, id, h.Into)
		}
		t := tokens[id]
		t.Hatch = &engine.Hatch{At: h.At, Count: h.Count, Into: engine.Card{ID: into.ID, Name: into.Name, ATK: into.ATK, DEF: into.DEF, Printing: "normal", Token: true}}
		tokens[id] = t
	}
	for id := range tokens {
		if _, dup := pool[id]; dup {
			return nil, nil, nil, fmt.Errorf("token id %q collides with a card id", id)
		}
	}
	// An environment's sacrifice_weight must name a monster card of the pool (never a token).
	for id, c := range pool {
		if sw := c.Environment.SacrificeWeight; sw.ID != "" {
			if target, ok := pool[sw.ID]; !ok || !target.IsMonster() {
				return nil, nil, nil, fmt.Errorf("card %q environment.sacrifice_weight.id %q is not a monster card", id, sw.ID)
			}
		}
	}
	if err := resolveLoadedRefs(pool, meta, tokens, refSources); err != nil {
		return nil, nil, nil, err
	}
	return pool, meta, tokens, nil
}

// checkCardKind validates a card's type and spell kind and, for a spell or trap, refuses every
// monster-only key. It reports whether the card is a spell.
func checkCardKind(f string, c cardYAML) (bool, error) {
	switch c.Type {
	case "":
		if c.Spell != "" {
			return false, fmt.Errorf("%s: card %q has spell %q but is not a spell", f, c.ID, c.Spell)
		}
		return false, nil
	case engine.CardTypeSpell, engine.CardTypeTrap:
	default:
		return false, fmt.Errorf("%s: card %q type %q must be spell or trap (or omitted for a monster)", f, c.ID, c.Type)
	}
	trap := c.Type == engine.CardTypeTrap
	switch {
	case trap && c.Spell != "":
		return false, fmt.Errorf("%s: card %q is a trap and cannot have spell %q", f, c.ID, c.Spell)
	case trap:
	default:
		if err := checkSpellKind(f, c); err != nil {
			return false, err
		}
	}
	kind := "spell"
	if trap {
		kind = "trap"
	}
	var bad string
	switch {
	case c.ATK != nil:
		bad = "atk"
	case c.DEF != nil:
		bad = "def"
	case c.Cost != nil:
		bad = "cost"
	case c.SelfDestruct != nil:
		bad = "self_destruct"
	case c.Taunt:
		bad = "taunt"
	case c.Undying != 0:
		bad = "undying"
	case c.Recall:
		bad = "recall"
	case c.Flying:
		bad = "flying"
	case c.WaterImmune:
		bad = "water_immune"
	case c.NoSpecialSummon:
		bad = "no_special_summon"
	case c.SummonTo != "":
		bad = "summon_to"
	case c.SummonByTag != "":
		bad = "summon_by_tag"
	case c.SpecialByTag != "":
		bad = "special_by_tag"
	case c.SummonOpp != nil:
		bad = "summon_opp"
	case c.SpecialOnly:
		bad = "special_only"
	case c.TagLimit != "":
		bad = "tag_limit"
	case c.SummonFree != nil:
		bad = "summon_free"
	case c.FollowSummon != nil:
		bad = "follow_summon"
	case c.AttackNeeds != nil:
		bad = "attack_needs"
	case c.ExposesSets:
		bad = "exposes_sets"
	case c.Deflect:
		bad = "deflect"
	}
	if bad != "" {
		return false, fmt.Errorf("%s: card %q is a %s and cannot have %s", f, c.ID, kind, bad)
	}
	return !trap, nil
}

// checkSpellKind validates the spell kind of a spell card.
func checkSpellKind(f string, c cardYAML) error {
	switch c.Spell {
	case engine.SpellInstant, engine.SpellEquip, engine.SpellEnvironment, engine.SpellContinuous:
		return nil
	case "":
		return fmt.Errorf("%s: card %q is a spell and needs spell: instant", f, c.ID)
	default:
		return fmt.Errorf("%s: card %q spell %q must be instant, equip, environment or continuous", f, c.ID, c.Spell)
	}
}

// parseFieldSpell validates the equip / environment / text keys and fills the card. Those
// keys belong to field spells only, which carry data and text; only an environment may carry
// effects (per_turn).
func parseFieldSpell(f string, c cardYAML, card *engine.Card) error {
	if c.Spell != engine.SpellContinuous || c.Effects == nil {
		// one_per_field also belongs to a monster (EFX-061).
		if c.OnePerField && c.Type != "" {
			return fmt.Errorf("%s: card %q has one_per_field but is not a monster or a continuous spell with effects", f, c.ID)
		}
		if c.CountersStart != nil {
			return fmt.Errorf("%s: card %q has counters_start but is not a continuous spell with effects", f, c.ID)
		}
	}
	field := c.Spell == engine.SpellEquip || c.Spell == engine.SpellEnvironment || c.Spell == engine.SpellContinuous
	switch {
	case c.Equip != nil && c.Spell != engine.SpellEquip:
		return fmt.Errorf("%s: card %q has equip but is not an equip spell", f, c.ID)
	case c.Environment != nil && c.Spell != engine.SpellEnvironment:
		return fmt.Errorf("%s: card %q has environment but is not an environment spell", f, c.ID)
	case c.Continuous != nil && c.Spell != engine.SpellContinuous:
		return fmt.Errorf("%s: card %q has continuous but is not a continuous spell", f, c.ID)
	case c.Text != "" && !field:
		return fmt.Errorf("%s: card %q has text but is not an equip, environment or continuous spell", f, c.ID)
	}
	if !field {
		return nil
	}
	// An environment may carry a per_turn effect, an equip one equip_destroyed effect (EFX-048).
	if c.Effects != nil && c.Spell != engine.SpellEnvironment && c.Spell != engine.SpellEquip && c.Spell != engine.SpellContinuous {
		return fmt.Errorf("%s: card %q is a %s spell and cannot have effects", f, c.ID, c.Spell)
	}
	text := strings.TrimSpace(c.Text)
	if n := utf8.RuneCountInString(text); n < 1 || n > maxFieldText {
		return fmt.Errorf("%s: card %q needs text of 1-%d characters", f, c.ID, maxFieldText)
	}
	card.Text = text
	if c.Spell == engine.SpellContinuous {
		return parseContinuous(f, c, card)
	}
	if c.Spell == engine.SpellEquip {
		// An equip with an effect (equip_destroyed, EFX-048) may grant nothing, as an environment
		// with an effect may leave out its ATK; without one it needs a grant.
		isTrue := func(b *bool) bool { return b != nil && *b }
		if c.Equip != nil && c.Equip.Target != nil {
			return parseOppEquip(f, c, card)
		}
		if c.Effects == nil && (c.Equip == nil || (c.Equip.ATK == nil && c.Equip.PerAlly == nil && c.Equip.Undying == nil && c.Equip.DEF == nil && !isTrue(c.Equip.Taunt) && !isTrue(c.Equip.Flying) && !isTrue(c.Equip.ImmuneEffectDestroy) && !isTrue(c.Equip.WaterImmune))) {
			return fmt.Errorf("%s: card %q is an equip spell and needs equip: {atk}, {undying}, {def}, {taunt: true}, {flying: true} or {immune_effect_destroy: true}", f, c.ID)
		}
		if c.Equip == nil {
			return nil
		}
		if c.Equip.LockAttackWhile != nil {
			return fmt.Errorf("%s: card %q equip.lock_attack_while needs target: opponent", f, c.ID)
		}
		if c.Equip.ATK != nil {
			if v := *c.Equip.ATK; v < 1 || v > maxEffect {
				return fmt.Errorf("%s: card %q equip.atk %d out of range 1-%d", f, c.ID, v, maxEffect)
			}
			card.Equip.ATK = *c.Equip.ATK
		}
		if c.Equip.Undying != nil {
			if v := *c.Equip.Undying; v < 1 || v > engine.MaxUndying {
				return fmt.Errorf("%s: card %q equip.undying %d out of range 1-%d", f, c.ID, v, engine.MaxUndying)
			}
			card.Equip.Undying = *c.Equip.Undying
		}
		if isTrue(c.Equip.Taunt) {
			card.Equip.Taunt = true
		}
		if c.Equip.DEF != nil {
			if v := *c.Equip.DEF; v < 1 || v > maxEffect {
				return fmt.Errorf("%s: card %q equip.def %d out of range 1-%d", f, c.ID, v, maxEffect)
			}
			card.Equip.DEF = *c.Equip.DEF
		}
		card.Equip.Flying = isTrue(c.Equip.Flying)
		card.Equip.ImmuneEffectDestroy = isTrue(c.Equip.ImmuneEffectDestroy)
		card.Equip.WaterImmune = isTrue(c.Equip.WaterImmune)
		if b := c.Equip.Bonus; b != nil {
			if b.Name == nil || b.ATK == nil {
				return fmt.Errorf("%s: card %q equip.bonus needs name and atk", f, c.ID)
			}
			name := strings.TrimSpace(*b.Name)
			if n := utf8.RuneCountInString(name); n < 1 || n > 40 {
				return fmt.Errorf("%s: card %q equip.bonus.name needs 1-40 characters", f, c.ID)
			}
			if v := *b.ATK; v < 1 || v > maxEffect {
				return fmt.Errorf("%s: card %q equip.bonus.atk %d out of range 1-%d", f, c.ID, v, maxEffect)
			}
			card.Equip.Bonus = &engine.EquipBonus{Name: name, ATK: *b.ATK}
		}
		if c.Equip.Faction != nil {
			faction, err := parseFaction(f, c.ID, "equip.faction", *c.Equip.Faction)
			if err != nil {
				return err
			}
			card.Equip.Faction = faction
		}
		if pa := c.Equip.PerAlly; pa != nil {
			if pa.ATK == nil || pa.Max == nil {
				return fmt.Errorf("%s: card %q equip.per_ally needs atk and max", f, c.ID)
			}
			if v := *pa.ATK; v < 1 || v > maxEffect {
				return fmt.Errorf("%s: card %q equip.per_ally.atk %d out of range 1-%d", f, c.ID, v, maxEffect)
			}
			if v := *pa.Max; v < *pa.ATK || v > maxEffect {
				return fmt.Errorf("%s: card %q equip.per_ally.max %d out of range %d-%d", f, c.ID, v, *pa.ATK, maxEffect)
			}
			faction := card.Equip.Faction
			if pa.Faction != nil {
				var err error
				if faction, err = parseFaction(f, c.ID, "equip.per_ally.faction", *pa.Faction); err != nil {
					return err
				}
			}
			if faction == "" {
				return fmt.Errorf("%s: card %q equip.per_ally needs a faction (its own or equip.faction)", f, c.ID)
			}
			card.Equip.PerAlly = &engine.EquipPerAlly{Faction: faction, ATK: *pa.ATK, Max: *pa.Max}
		}
		return nil
	}
	// An environment with effects may leave out its environment block; without effects it needs
	// one, and a block always gives ATK or DEF (EFX-066).
	if c.Effects == nil && c.Environment == nil {
		return fmt.Errorf("%s: card %q is an environment spell and needs environment: {atk and/or def}", f, c.ID)
	}
	if c.Environment == nil {
		return nil
	}
	if lk := c.Environment.Lock; lk != nil {
		if *lk != engine.EnvLockLargerSide {
			return fmt.Errorf("%s: card %q environment.lock %q must be %s", f, c.ID, *lk, engine.EnvLockLargerSide)
		}
		card.Environment.Lock = *lk
	}
	if c.Environment.ATK == nil && c.Environment.DEF == nil {
		// A lock counts as what the block grants, like atk / def (EFX-083).
		// Its other keys still need an atk / def to apply to, so they are a mistake here.
		if c.Environment.Lock != nil {
			if c.Environment.Faction == nil && c.Environment.SacrificeWeight == nil && c.Environment.Stance == nil &&
				!c.Environment.OwnOnly && c.Environment.HealBonus == nil {
				return nil
			}
			return fmt.Errorf("%s: card %q environment with lock and no atk / def cannot set faction, stance, own_only, heal_bonus or sacrifice_weight", f, c.ID)
		}
		// An empty block (`environment: {}` or a bare key) on an environment with effects is the same
		// as leaving it out: no aura (CRD-011). A block that sets only a faction or a sacrifice weight
		// is still a mistake.
		if c.Effects != nil && c.Environment.Faction == nil && c.Environment.SacrificeWeight == nil &&
			c.Environment.Stance == nil && !c.Environment.OwnOnly && c.Environment.HealBonus == nil {
			return nil
		}
		return fmt.Errorf("%s: card %q environment needs atk and/or def", f, c.ID)
	}
	if c.Environment.DEF != nil {
		if v := *c.Environment.DEF; v < 1 || v > maxEffect {
			return fmt.Errorf("%s: card %q environment.def %d out of range 1-%d", f, c.ID, v, maxEffect)
		}
		card.Environment.DEF = *c.Environment.DEF
	}
	if c.Environment.ATK != nil {
		if v := *c.Environment.ATK; v < 1 || v > maxEffect {
			return fmt.Errorf("%s: card %q environment.atk %d out of range 1-%d", f, c.ID, v, maxEffect)
		}
		card.Environment.ATK = *c.Environment.ATK
	}
	if c.Environment.Faction != nil {
		faction, err := parseFaction(f, c.ID, "environment.faction", *c.Environment.Faction)
		if err != nil {
			return err
		}
		card.Environment.Faction = faction
	}
	if st := c.Environment.Stance; st != nil {
		switch engine.Stance(*st) {
		case engine.StanceAttack, engine.StanceDefense:
			card.Environment.Stance = engine.Stance(*st)
		default:
			return fmt.Errorf("%s: card %q environment.stance %q must be attack or defense", f, c.ID, *st)
		}
	}
	card.Environment.OwnOnly = c.Environment.OwnOnly
	if hb := c.Environment.HealBonus; hb != nil {
		if *hb < 1 || *hb > maxEffect {
			return fmt.Errorf("%s: card %q environment.heal_bonus %d out of range 1-%d", f, c.ID, *hb, maxEffect)
		}
		card.Environment.HealBonus = *hb
	}
	if sw := c.Environment.SacrificeWeight; sw != nil {
		id := strings.TrimSpace(sw.ID)
		if id == "" {
			return fmt.Errorf("%s: card %q environment.sacrifice_weight needs an id", f, c.ID)
		}
		if sw.Weight < 2 || sw.Weight > engine.MaxSacrificeWeight {
			return fmt.Errorf("%s: card %q environment.sacrifice_weight.weight %d out of range 2-%d", f, c.ID, sw.Weight, engine.MaxSacrificeWeight)
		}
		card.Environment.SacrificeWeight = engine.SacrificeWeight{ID: id, Weight: sw.Weight}
	}
	return nil
}

// parseOppEquip validates an equip with target: opponent (EFX-068, Golden Headband): it is cast on
// an opponent's monster, takes atk -maxEffect..-1 and/or lock_attack_while (a Hiện diện-shaped
// match read on its caster's field), an optional faction limiting its targets, and no effects or
// other grant.
func parseOppEquip(f string, c cardYAML, card *engine.Card) error {
	e := c.Equip
	if *e.Target != "opponent" {
		return fmt.Errorf("%s: card %q equip.target %q must be opponent", f, c.ID, *e.Target)
	}
	if e.Undying != nil || e.DEF != nil || e.Taunt != nil || e.Flying != nil || e.ImmuneEffectDestroy != nil || e.WaterImmune != nil || e.Bonus != nil {
		return fmt.Errorf("%s: card %q equip with target: opponent takes only atk, lock_attack_while and faction", f, c.ID)
	}
	if c.Effects != nil {
		return fmt.Errorf("%s: card %q equip with target: opponent takes no effects", f, c.ID)
	}
	if e.ATK == nil && e.LockAttackWhile == nil {
		return fmt.Errorf("%s: card %q equip with target: opponent needs atk or lock_attack_while", f, c.ID)
	}
	card.Equip.Opponent = true
	if e.ATK != nil {
		if v := *e.ATK; v < -maxEffect || v > -1 {
			return fmt.Errorf("%s: card %q equip.atk %d out of range -%d to -1 (target: opponent)", f, c.ID, v, maxEffect)
		}
		card.Equip.ATK = *e.ATK
	}
	lock, err := parsePresence(f, c.ID, "equip.lock_attack_while", e.LockAttackWhile)
	if err != nil {
		return err
	}
	card.Equip.LockAttackWhile = lock
	if e.Faction != nil {
		faction, err := parseFaction(f, c.ID, "equip.faction", *e.Faction)
		if err != nil {
			return err
		}
		card.Equip.Faction = faction
	}
	return nil
}

// parseContinuous validates a continuous spell's `continuous:` and fills card.Continuous. A spell
// with effects goes to parseContinuousEffects instead (optional block, no lasting data). Without
// effects: turns
// 1-maxContinuousTurns, an optional upkeep_hp 1-maxUpkeepHP, an optional cast_hp 1-maxCastHP (EFX-080)
// and at least one lasting effect: lock_opponent_attacks: true (RUL-015), opp_heal_to_damage: true
// (EFX-090), opp_effect_damage_bonus: 1-maxEffect (EFX-089), negate_monsters: true (EFX-080),
// faction_limit: one_each | one_faction (EFX-085).
// turns: 1 loads but
// locks nothing: cast in turn T, the spell expires at the End of T, before the opponent's turn (RUL-017).
func parseContinuous(f string, c cardYAML, card *engine.Card) error {
	k := c.Continuous
	if c.Effects != nil {
		return parseContinuousEffects(f, c, card)
	}
	if k == nil || k.Turns == nil || (!isTrue(k.LockOpponentAttacks) && !isTrue(k.OppHealToDamage) && !isTrue(k.NegateMonsters) && k.FactionLimit == nil && k.OppEffectDamageBonus == nil) {
		return fmt.Errorf("%s: card %q is a continuous spell and needs continuous: {turns, and lock_opponent_attacks, opp_heal_to_damage and/or negate_monsters: true, or faction_limit, or opp_effect_damage_bonus}", f, c.ID)
	}
	if v := *k.Turns; v < 1 || v > maxContinuousTurns {
		return fmt.Errorf("%s: card %q continuous.turns %d out of range 1-%d", f, c.ID, v, maxContinuousTurns)
	}
	card.Continuous = engine.ContinuousStats{Turns: *k.Turns, LockOpponentAttacks: isTrue(k.LockOpponentAttacks), OppHealToDamage: isTrue(k.OppHealToDamage), NegateMonsters: isTrue(k.NegateMonsters)}
	if k.UpkeepHP != nil {
		if v := *k.UpkeepHP; v < 1 || v > maxUpkeepHP {
			return fmt.Errorf("%s: card %q continuous.upkeep_hp %d out of range 1-%d", f, c.ID, v, maxUpkeepHP)
		}
		card.Continuous.UpkeepHP = *k.UpkeepHP
	}
	if err := parseFactionLimit(f, c.ID, k, card); err != nil {
		return err
	}
	if err := parseEffectDamageBonus(f, c.ID, k, card); err != nil {
		return err
	}
	return parseCastHP(f, c.ID, k, card)
}

// parseEffectDamageBonus reads a continuous spell's optional opp_effect_damage_bonus (EFX-089),
// 1-maxEffect.
func parseEffectDamageBonus(f, id string, k *continuousYAML, card *engine.Card) error {
	if k.OppEffectDamageBonus == nil {
		return nil
	}
	if v := *k.OppEffectDamageBonus; v < 1 || v > maxEffect {
		return fmt.Errorf("%s: card %q continuous.opp_effect_damage_bonus %d out of range 1-%d", f, id, v, maxEffect)
	}
	card.Continuous.OppEffectDamageBonus = *k.OppEffectDamageBonus
	return nil
}

// parseFactionLimit reads a continuous spell's optional faction_limit (EFX-085): one_each or
// one_faction.
func parseFactionLimit(f, id string, k *continuousYAML, card *engine.Card) error {
	if k.FactionLimit == nil {
		return nil
	}
	if v := *k.FactionLimit; v != engine.FactionLimitOneEach && v != engine.FactionLimitOneFaction {
		return fmt.Errorf("%s: card %q continuous.faction_limit %q must be %s or %s", f, id, v, engine.FactionLimitOneEach, engine.FactionLimitOneFaction)
	}
	card.Continuous.FactionLimit = *k.FactionLimit
	return nil
}

// parseCastHP reads a continuous spell's optional cast_hp (EFX-080), 1-maxCastHP.
func parseCastHP(f, id string, k *continuousYAML, card *engine.Card) error {
	if k.CastHP == nil {
		return nil
	}
	if v := *k.CastHP; v < 1 || v > maxCastHP {
		return fmt.Errorf("%s: card %q continuous.cast_hp %d out of range 1-%d", f, id, v, maxCastHP)
	}
	card.Continuous.CastHP = *k.CastHP
	return nil
}

// isTrue reports whether an optional YAML bool is set and true.
func isTrue(b *bool) bool { return b != nil && *b }

// continuousTriggers are the only triggers a continuous spell's effects may use (EFX-062).
var continuousTriggers = []string{TriggerTurnStart, TriggerTurnEnd, TriggerPerTurn, TriggerAllyDestroyed, TriggerOppSpecialSummon, TriggerOppTurnStart}

// zoneCounterKinds lists the counter kinds a spell's zone may carry, from the engine table.
func zoneCounterKinds() []string {
	var kinds []string
	for _, k := range engine.CounterKinds {
		if k.Zone {
			kinds = append(kinds, k.ID)
		}
	}
	return kinds
}

// parseContinuousEffects fills a continuous spell that carries effects: `continuous:` is optional
// and needs no lasting data; an absent turns means the spell never expires. It also reads
// one_per_field and counters_start (kinds in zoneCounterKinds, each 1..the kind's max).
func parseContinuousEffects(f string, c cardYAML, card *engine.Card) error {
	if k := c.Continuous; k != nil {
		if k.Turns != nil {
			if v := *k.Turns; v < 1 || v > maxContinuousTurns {
				return fmt.Errorf("%s: card %q continuous.turns %d out of range 1-%d", f, c.ID, v, maxContinuousTurns)
			}
			card.Continuous.Turns = *k.Turns
		}
		if k.UpkeepHP != nil {
			if v := *k.UpkeepHP; v < 1 || v > maxUpkeepHP {
				return fmt.Errorf("%s: card %q continuous.upkeep_hp %d out of range 1-%d", f, c.ID, v, maxUpkeepHP)
			}
			card.Continuous.UpkeepHP = *k.UpkeepHP
		}
		card.Continuous.LockOpponentAttacks = isTrue(k.LockOpponentAttacks)
		card.Continuous.OppHealToDamage = isTrue(k.OppHealToDamage)
		card.Continuous.NegateMonsters = isTrue(k.NegateMonsters)
		if err := parseFactionLimit(f, c.ID, k, card); err != nil {
			return err
		}
		if err := parseEffectDamageBonus(f, c.ID, k, card); err != nil {
			return err
		}
		if err := parseCastHP(f, c.ID, k, card); err != nil {
			return err
		}
	}
	card.OnePerField = c.OnePerField
	zoneKinds := zoneCounterKinds()
	for kind, n := range c.CountersStart {
		if !slices.Contains(zoneKinds, kind) {
			return fmt.Errorf("%s: card %q counters_start kind %q must be one of %s", f, c.ID, kind, strings.Join(zoneKinds, ", "))
		}
		if maxCount := engine.CounterMax(kind); n < 1 || n > maxCount {
			return fmt.Errorf("%s: card %q counters_start %s %d out of range 1-%d", f, c.ID, kind, n, maxCount)
		}
		if card.CountersStart == nil {
			card.CountersStart = map[string]int{}
		}
		card.CountersStart[kind] = n
	}
	return nil
}

// parseTags checks a card's `tags` against engine.Tags: each id known, none twice.
func parseTags(f, id string, raw []string) ([]string, error) {
	var tags []string
	for _, tag := range raw {
		tag = strings.TrimSpace(tag)
		if !engine.ValidTag(tag) {
			return nil, fmt.Errorf("%s: card %q tag %q is not a known tag", f, id, tag)
		}
		if slices.Contains(tags, tag) {
			return nil, fmt.Errorf("%s: card %q lists tag %q twice", f, id, tag)
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

// parseFaction trims a faction id and checks it against engine.Factions; key only words the error.
func parseFaction(f, id, key, raw string) (string, error) {
	faction := strings.TrimSpace(raw)
	if !engine.ValidFaction(faction) {
		return "", fmt.Errorf("%s: card %q %s %q is not a known faction", f, id, key, faction)
	}
	return faction, nil
}

// parsePrintings validates one card's or token's printing list. kind ("card" or
// "token") only words the errors.
func parsePrintings(dir, f, kind, id string, in []printingYAML) ([]Printing, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("%s: %s %q needs at least one printing", f, kind, id)
	}
	printings := make([]Printing, 0, len(in))
	seenStyle := map[string]bool{}
	for _, p := range in {
		if !styles[p.Style] {
			return nil, fmt.Errorf("%s: %s %q has unknown printing style %q (want normal|fullart|foil|colorless|manga)", f, kind, id, p.Style)
		}
		if seenStyle[p.Style] {
			return nil, fmt.Errorf("%s: %s %q has duplicate printing style %q", f, kind, id, p.Style)
		}
		seenStyle[p.Style] = true
		image := p.Image
		if image != "" {
			if !ValidImageName(image) {
				log.Printf("cards: %s %q printing %q declares invalid image name %q (want a bare .png/.jpg/.jpeg/.webp file name); ignored", kind, id, p.Style, image)
				image = ""
			} else if _, err := os.Stat(filepath.Join(dir, "images", image)); err != nil {
				log.Printf("cards: %s %q printing %q declares image %q but %v", kind, id, p.Style, image, err)
			}
		}
		if p.FocusY != nil && (*p.FocusY < 0 || *p.FocusY > 100) {
			return nil, fmt.Errorf("%s: %s %q printing %q focus_y must be 0-100", f, kind, id, p.Style)
		}
		printings = append(printings, Printing{Style: p.Style, Image: image, FocusY: p.FocusY})
	}
	return printings, nil
}

// MaxCopies is how many copies of one card a deck may hold, all printings counted together,
// unless the limit list lowers it.
const MaxCopies = 3

// Limits sets the copy limit for some card ids; 0 bans the card. The limit list file only
// lowers it (1, 2 or ban); tests may raise it to build one-card decks. A nil Limits leaves
// every card at MaxCopies.
type Limits map[string]int

// Max is the number of copies of id a deck may hold.
func (l Limits) Max(id string) int {
	if n, ok := l[id]; ok {
		return n
	}
	return MaxCopies
}

type limitsYAML struct {
	Limits map[string]string `yaml:"limits"`
}

// LoadLimits reads the limit list: `limits: {<card id>: 1 | 2 | ban}`. A missing file
// means no limits. An id that is not in the pool (a token, a typo) or any other value
// is a load error.
func LoadLimits(path string, pool map[string]engine.Card) (Limits, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Limits{}, nil
	}
	if err != nil {
		return nil, err
	}
	var ly limitsYAML
	if err := decodeStrict(b, &ly); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := Limits{}
	for id, v := range ly.Limits {
		if _, ok := pool[id]; !ok {
			return nil, fmt.Errorf("%s: unknown card id %q", path, id)
		}
		switch v {
		case "1":
			out[id] = 1
		case "2":
			out[id] = 2
		case "ban":
			out[id] = 0
		default:
			return nil, fmt.Errorf("%s: card %q limit %q, want 1, 2 or ban", path, id, v)
		}
	}
	return out, nil
}

// CheckNameEN validates an optional name_en: absent stays empty, a present one is trimmed
// and must be 1-40 characters.
func CheckNameEN(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	name := strings.TrimSpace(raw)
	if n := utf8.RuneCountInString(name); n < 1 || n > 40 {
		return "", fmt.Errorf("name_en must be 1-40 characters after trimming, got %d", n)
	}
	return name, nil
}

// LoadDecks reads every *.yaml in dir; the map key is the file name without extension.
// A line is {id, count, printing?}: it expands in line order, then count, and a
// missing printing means the card's default one. A deck may hold at most
// limits.Max(id) copies of a card, its lines added together.
func LoadDecks(dir string, pool map[string]engine.Card, meta map[string]CardMeta, limits Limits) (map[string]Deck, error) {
	files, err := yamlFiles(dir)
	if err != nil {
		return nil, err
	}
	decks := map[string]Deck{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var dy deckYAML
		if err := decodeStrict(b, &dy); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		lines := make([]DeckLine, 0, len(dy.Cards))
		for _, e := range dy.Cards {
			lines = append(lines, DeckLine{ID: e.ID, Count: e.Count, Printing: e.Printing})
		}
		d, err := BuildDeck(dy.Name, lines, pool, meta, limits)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if d.NameEN, err = CheckNameEN(dy.NameEN); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		key := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		decks[key] = d
	}
	return decks, nil
}

// ValidImageName accepts a bare file name (no path separator, no "..", no NUL)
// with an allowed image extension and a non-empty stem. The image route and
// LoadPool share it, so a name the loader keeps is one the route serves.
func ValidImageName(name string) bool {
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || strings.ContainsRune(name, 0) {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".webp":
		return len(name) > len(filepath.Ext(name))
	}
	return false
}

// ThumbsDir is the subdirectory of the images directory holding one small WebP
// thumbnail per art file, built by `make thumbs`.
const ThumbsDir = "thumbs"

// ThumbName is the thumbnail file name of an art file: the same stem, always .webp.
func ThumbName(image string) string {
	return strings.TrimSuffix(image, filepath.Ext(image)) + ".webp"
}

// ValidScriptName accepts a bare file name (no path separator, no "..", no NUL)
// ending in .lua with a non-empty stem.
func ValidScriptName(name string) bool {
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || strings.ContainsRune(name, 0) {
		return false
	}
	return strings.HasSuffix(name, ".lua") && len(name) > len(".lua")
}

// isWardPair reports whether a trap's effect list is exactly the two triggers attacked and
// opp_effect, each once, in either order (the only two-effect trap, EFX-055).
func isWardPair(list []effectYAML) bool {
	if len(list) != 2 {
		return false
	}
	return (list[0].Trigger == TriggerAttacked && list[1].Trigger == TriggerOppEffect) ||
		(list[0].Trigger == TriggerOppEffect && list[1].Trigger == TriggerAttacked)
}

// fileHatch is a token's raw hatch rule and the file it came from, resolved after every token is loaded.
type fileHatch struct {
	file string
	h    hatchYAML
}
