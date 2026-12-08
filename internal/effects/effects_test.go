package effects

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const goblinText = "draw 1 card."

// recAPI records every Draw call and draws nothing, counts offers and reports free as
// every player's empty slots.
type recAPI struct {
	current    engine.PlayerID
	stealCard  *engine.Card // TakeRandomOppHand's answer (RUL-021); nil = an empty hand
	stolen     int          // TakeRandomOppHand calls that took a card
	tokenCalls []string     // every long-form SummonToken: "<player>:<slot>:<stance>:<id>"
	placed     []string     // every short-form placement (WEB-023): "card:<zone>:<id>:<stance>", "self:<stance>", "token:<id>:<stance>"
	placeErr   error        // answer of the Place* calls
	calls      [][2]int
	offers     int
	offered    []offerRec // every Offer call
	step       string
	private    bool
	hand       []engine.Card
	free       []int
	atk        []int

	def                []int    // AddDEF calls
	defErr             error    // AddDEF's error
	bonusATK, bonusDEF int      // Bonus's answer
	bonusErr           error    // Bonus's error
	turn               int      // Turn's answer
	boosts             [][4]int // Boost calls: slot, atk, def, untilTurn
	boostErr           error
	stances            []int // SetStanceDefense slots
	stanceErr          error

	counters   map[string]int // Counter's answers; AddCounter adds one
	attacked   bool           // Attacked's answer
	selfSlot   int            // SelfSlot's answer
	sacrificed int            // SacrificeSelf calls

	addCounterErr error // AddCounter's error, when set

	counterAt       []string // "<kind>:<slot>" per AddCounterAt call that succeeded
	addCounterAtErr error    // AddCounterAt's error, when set
	sacrificeErr    error    // SacrificeSelf's error, when set

	slotSacrificed   []int // slot per Sacrifice call that succeeded
	sacrificeDEF     int   // Sacrifice's answer
	sacrificeSlotErr error // Sacrifice's error, when set

	ownField      []engine.FieldUnit // OwnField's answer
	ownFieldCalls int
	oppField      []engine.FieldUnit    // OppField's answer
	equipped      *engine.FieldUnit     // Equipped's answer
	locked        []int                 // LockAttack slots, in call order
	lockErr       error                 // LockAttack's error, when set
	destroyAll    int                   // DestroyAllMonsters calls (EFX-055)
	deck          []engine.Card         // what DeckCards answers (EFX-055)
	deckKinds     []string              // DeckCards calls' kinds
	deckFilters   []engine.DeckFilter   // DeckCards calls' filters (EFX-058)
	milled        []string              // Mill calls
	searched      []string              // Search calls
	toHand        []string              // GraveToHand calls (EFX-092)
	toDeck        []string              // GraveToDeck calls (EFX-066)
	created       []string              // CreateInHand calls (EFX-065)
	deckErr       error                 // Mill's and Search's error, when set
	deckCount     int                   // DeckCount's answer (v33)
	revealN       []int                 // n per RevealTop call that succeeded
	revealErr     error                 // RevealTop's error, when set
	revealed      []engine.RevealedCard // Revealed's answer
	revealedCalls int                   // Revealed calls
	taken         []int                 // pos per TakeRevealed call that succeeded
	takeErr       error                 // TakeRevealed's error, when set

	has       map[string]bool // "<zone>:<id>" -> HasCard
	summons   []string        // "<zone>:<id>:<slot>:<stance>" per SummonCard call
	summonErr error

	selfSummons   []string // "<slot>:<stance>" per SummonSelf call that succeeded
	selfSummonErr error    // SummonSelf's error, when set

	handMatches []engine.Presence // filter per HandCards call
	count       int               // CountOwnField's answer
	tokens      int               // CountOwnTokens' answer
	countArgs   []string          // "<name>|<contains>|<excludeSelf>" ("faction=<id>|<excludeSelf>" for a faction filter) per CountOwnField call

	paid       []int // n per PayHP call
	payErr     error // PayHP's error, when set
	extra      int   // GrantExtraAttack calls
	extraErr   error // GrantExtraAttack's error, when set
	extraAt    []int // slot per GrantExtraAttackAt call that succeeded
	extraAtErr error // GrantExtraAttackAt's error, when set
	hp         int   // OwnerHP's answer
	healed     []int // n per Heal call
	oppHealed  []int // n per HealOpponent call (EFX-075)
	maxHP      int   // MaxHP's answer
	maxField   int   // MaxField's answer

	phase   engine.Phase // Phase's answer
	skipped int          // SkipBattle calls

	discarded    []string          // id per Discard call that succeeded
	handDiscards []engine.PlayerID // player per DiscardHand call (EFX-087)
	oppMills     []int             // n per MillOpponent call (EFX-084)
	negations    int               // NegateOpponentMonsters calls (EFX-080)
	discardErr   error             // Discard's error, when set
	damaged      []int             // n per Damage call
	lost         []int             // n per LoseHP call (EFX-077)
	ended        int               // EndAttacks calls

	spellCards []engine.SpellRef // SpellCards' answer
	graveCards []engine.Card     // GraveCards' answer
	graveMatch []engine.Presence // the filter per GraveCards call
	graveKind  []string          // the kind per GraveCards call
	destroyed  []string          // "<player>:<zone>" per DestroySpell call that succeeded
	merged     []string          // "<top>:<material>" per Merge call
	recalled   []string          // "<player>:<slot>:<to>" per Recall call
	destroyErr error             // DestroySpell's error, when set

	waterLevel int      // Water's answer (RUL-020)
	waterCalls []string // "raise:<n>" / "lower:<n>" per RaiseWater / LowerWater call
}

func (a *recAPI) Phase() engine.Phase { return a.phase }

func (a *recAPI) SkipBattle() error {
	a.skipped++
	return nil
}

func (a *recAPI) PayHP(n int) error {
	if a.payErr != nil {
		return a.payErr
	}
	a.paid = append(a.paid, n)
	return nil
}

func (a *recAPI) GrantExtraAttack() error {
	if a.extraErr != nil {
		return a.extraErr
	}
	a.extra++
	return nil
}

func (a *recAPI) GrantExtraAttackAt(slot int) error {
	if a.extraAtErr != nil {
		return a.extraAtErr
	}
	a.extraAt = append(a.extraAt, slot)
	return nil
}

func (a *recAPI) OwnerHP() int { return a.hp }

func (a *recAPI) Heal(n int) int {
	a.healed = append(a.healed, n)
	return n
}

func (a *recAPI) HealOpponent(n int) int {
	a.oppHealed = append(a.oppHealed, n)
	return n
}

func (a *recAPI) MaxHP() int { return a.maxHP }

func (a *recAPI) MaxField() int { return a.maxField }

func (a *recAPI) Damage(n int) int {
	a.damaged = append(a.damaged, n)
	return n
}

func (a *recAPI) LoseHP(n int) int {
	a.lost = append(a.lost, n)
	return n
}

func (a *recAPI) EndAttacks() error {
	a.ended++
	return nil
}

func (a *recAPI) CountOwnField(match engine.Presence, excludeSelf bool) int {
	if match.Faction != "" {
		a.countArgs = append(a.countArgs, fmt.Sprintf("faction=%s|%v", match.Faction, excludeSelf))
		return a.count
	}
	a.countArgs = append(a.countArgs, fmt.Sprintf("%s|%s|%v", match.Name, match.Contains, excludeSelf))
	return a.count
}

func (a *recAPI) CountOwnTokens() int { return a.tokens }

func (a *recAPI) Draw(p engine.PlayerID, n int) int {
	a.calls = append(a.calls, [2]int{int(p), n})
	return n
}

type offerRec struct {
	step     string
	private  bool
	opponent bool // OfferOpponent (EFX-081)
}

func (a *recAPI) Offer(step string, private bool) {
	a.offers++
	a.offered = append(a.offered, offerRec{step: step, private: private})
}

func (a *recAPI) OfferOpponent(step string) {
	a.offers++
	a.offered = append(a.offered, offerRec{step: step, opponent: true})
}

func (a *recAPI) Step() string { return a.step }

func (a *recAPI) Private() bool { return a.private }

func (a *recAPI) HandCards(match engine.Presence, _ []string) []engine.Card {
	a.handMatches = append(a.handMatches, match)
	return a.hand
}

func (a *recAPI) AllHandCards() []engine.Card { return a.hand }

func (a *recAPI) MillOpponent(n int) (int, error) {
	a.oppMills = append(a.oppMills, n)
	return n, nil
}

func (a *recAPI) DiscardHand(p engine.PlayerID) (int, error) {
	a.handDiscards = append(a.handDiscards, p)
	return 2, nil
}

func (a *recAPI) NegateOpponentMonsters() error {
	a.negations++
	return nil
}

func (a *recAPI) Discard(id string) error {
	if a.discardErr != nil {
		return a.discardErr
	}
	a.discarded = append(a.discarded, id)
	return nil
}

func (a *recAPI) SpellCards() []engine.SpellRef { return a.spellCards }
func (a *recAPI) GraveCards(kind string, match engine.Presence) []engine.Card {
	a.graveKind = append(a.graveKind, kind)
	a.graveMatch = append(a.graveMatch, match)
	return a.graveCards
}

func (a *recAPI) DestroySpell(p engine.PlayerID, zone string) error {
	if a.destroyErr != nil {
		return a.destroyErr
	}
	a.destroyed = append(a.destroyed, fmt.Sprintf("%d:%s", p, zone))
	return nil
}

func (a *recAPI) HandCount() int { return len(a.hand) }

func (a *recAPI) FreeSlots(engine.PlayerID) []int { return a.free }

func (a *recAPI) SummonToken(p engine.PlayerID, slot int, stance engine.Stance, c engine.Card) error {
	a.tokenCalls = append(a.tokenCalls, fmt.Sprintf("%d:%d:%s:%s", p, slot, stance, c.ID))
	return nil
}

func (a *recAPI) HasCard(zone engine.Zone, id string) bool { return a.has[string(zone)+":"+id] }

func (a *recAPI) SummonCard(zone engine.Zone, id string, slot int, stance engine.Stance) error {
	a.summons = append(a.summons, fmt.Sprintf("%s:%s:%d:%s", zone, id, slot, stance))
	return a.summonErr
}

func (a *recAPI) SummonSelf(slot int, stance engine.Stance) error {
	if a.selfSummonErr != nil {
		return a.selfSummonErr
	}
	a.selfSummons = append(a.selfSummons, fmt.Sprintf("%d:%s", slot, stance))
	return nil
}

func (a *recAPI) PlaceCard(zone engine.Zone, id string, stance engine.Stance) error {
	if a.placeErr != nil {
		return a.placeErr
	}
	a.placed = append(a.placed, fmt.Sprintf("card:%s:%s:%s", zone, id, stance))
	return nil
}

func (a *recAPI) PlaceSelf(stance engine.Stance) error {
	if a.placeErr != nil {
		return a.placeErr
	}
	a.placed = append(a.placed, fmt.Sprintf("self:%s", stance))
	return nil
}

func (a *recAPI) PlaceToken(p engine.PlayerID, c engine.Card, stance engine.Stance) error {
	if a.placeErr != nil {
		return a.placeErr
	}
	a.placed = append(a.placed, fmt.Sprintf("token:%s:%s", c.ID, stance))
	return nil
}

func (a *recAPI) Counter(kind string) int { return a.counters[kind] }

func (a *recAPI) Attacked() bool { return a.attacked }

func (a *recAPI) SelfSlot() int { return a.selfSlot }

func (a *recAPI) SacrificeSelf() error {
	if a.sacrificeErr != nil {
		return a.sacrificeErr
	}
	a.sacrificed++
	return nil
}

func (a *recAPI) Sacrifice(slot int) (int, error) {
	if a.sacrificeSlotErr != nil {
		return 0, a.sacrificeSlotErr
	}
	a.slotSacrificed = append(a.slotSacrificed, slot)
	return a.sacrificeDEF, nil
}

func (a *recAPI) OwnField() []engine.FieldUnit {
	a.ownFieldCalls++
	return a.ownField
}

func (a *recAPI) OppField() []engine.FieldUnit { return a.oppField }

func (a *recAPI) Equipped() *engine.FieldUnit { return a.equipped }

// DeckCards answers deck for any kind (EFX-055); Mill and Search record the ids they get.
func (a *recAPI) DeckCards(kind string, filter engine.DeckFilter) []engine.Card {
	a.deckKinds = append(a.deckKinds, kind)
	a.deckFilters = append(a.deckFilters, filter)
	return a.deck
}

func (a *recAPI) Mill(id string) error {
	a.milled = append(a.milled, id)
	return a.deckErr
}

func (a *recAPI) GraveToDeck(id string) error {
	a.toDeck = append(a.toDeck, id)
	return a.deckErr
}

func (a *recAPI) GraveToHand(id string) error {
	a.toHand = append(a.toHand, id)
	return a.deckErr
}

func (a *recAPI) Search(id string) error {
	a.searched = append(a.searched, id)
	return a.deckErr
}

func (a *recAPI) DeckCount() int { return a.deckCount }

func (a *recAPI) RevealTop(n int) error {
	if a.revealErr != nil {
		return a.revealErr
	}
	a.revealN = append(a.revealN, n)
	return nil
}

func (a *recAPI) Revealed() []engine.RevealedCard {
	a.revealedCalls++
	return a.revealed
}

func (a *recAPI) TakeRevealed(pos int) error {
	if a.takeErr != nil {
		return a.takeErr
	}
	a.taken = append(a.taken, pos)
	return nil
}

// DestroyAllMonsters records the call and answers 3 (EFX-055).
func (a *recAPI) DestroyAllMonsters() (int, error) {
	a.destroyAll++
	return 3, nil
}

func (a *recAPI) LockAttack(slot int) error {
	if a.lockErr != nil {
		return a.lockErr
	}
	a.locked = append(a.locked, slot)
	return nil
}

func (a *recAPI) AddCounterAt(kind string, slot int) error {
	if a.addCounterAtErr != nil {
		return a.addCounterAtErr
	}
	a.counterAt = append(a.counterAt, fmt.Sprintf("%s:%d", kind, slot))
	return nil
}

func (a *recAPI) AddCounter(kind string) error {
	if a.addCounterErr != nil {
		return a.addCounterErr
	}
	if a.counters == nil {
		a.counters = map[string]int{}
	}
	a.counters[kind]++
	return nil
}

func (a *recAPI) AddATK(n int) error {
	a.atk = append(a.atk, n)
	return nil
}

// EFX-059 methods: the sandbox side (Task 2) records them; for now they are inert.
func (a *recAPI) AddDEF(n int) error {
	a.def = append(a.def, n)
	return a.defErr
}
func (a *recAPI) Bonus() (int, int, error) { return a.bonusATK, a.bonusDEF, a.bonusErr }
func (a *recAPI) Turn() int                { return a.turn }
func (a *recAPI) Current() engine.PlayerID { return a.current }
func (a *recAPI) Boost(slot, atk, def, until int) error {
	if a.boostErr != nil {
		return a.boostErr
	}
	a.boosts = append(a.boosts, [4]int{slot, atk, def, until})
	return nil
}
func (a *recAPI) SetStanceDefense(slot int) error {
	if a.stanceErr != nil {
		return a.stanceErr
	}
	a.stances = append(a.stances, slot)
	return nil
}

// logs collects the runner's log lines.
type logs struct {
	mu    sync.Mutex
	lines []string
}

func (l *logs) logf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logs) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

// probeMeta gives the card "probe" an effect running script.
func probeMeta(script string) map[string]cards.CardMeta {
	return map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: script, Triggers: []string{cards.TriggerDestroyed}}}}
}

// probeTokens is the token data the probe scripts summon from: a token with every
// printing, and one with only the normal one.
var probeTokens = map[string]cards.Token{
	"probe_token": {ID: "probe_token", Name: "Tok", ATK: 1, DEF: 1, Printings: []cards.Printing{
		{Style: "normal"}, {Style: "fullart"}, {Style: "colorless"}, {Style: "manga"}}},
	"plain_token": {ID: "plain_token", Name: "Plain", ATK: 2, DEF: 3, Printings: []cards.Printing{{Style: "normal"}}},
}

// load loads one script for the card "probe" and captures the runner's logs.
func load(t *testing.T, dir, script string) (*Runner, *logs) {
	t.Helper()
	r, err := Load(dir, probeMeta(script), probeTokens)
	if err != nil {
		t.Fatalf("load %s: %v", script, err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

// writeScript writes src as name in a fresh directory and returns the directory.
func writeScript(t *testing.T, name, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

var probe = engine.Card{ID: "probe", Name: "Probe", ATK: 2, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerDestroyed}}}

func deckOf(c engine.Card) []engine.Card {
	d := make([]engine.Card, engine.DefaultRuleset().DeckMax)
	for i := range d {
		d[i] = c
	}
	return d
}

// newGame starts a default game, seat 0 first, with the given decks and effects (nil: none).
func newGame(t *testing.T, e engine.Effects, d0, d1 []engine.Card) *engine.Game {
	t.Helper()
	var opts []engine.Option
	if e != nil {
		opts = append(opts, engine.WithEffects(e))
	}
	for seed := int64(1); seed < 200; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{d0, d1}, seed, opts...)
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 {
			return g
		}
	}
	t.Fatal("no seed with seat 0 first")
	return nil
}

func mustApply(t *testing.T, g *engine.Game, p engine.PlayerID, id string) []engine.Event {
	t.Helper()
	evts, err := g.Apply(p, id)
	if err != nil {
		t.Fatalf("apply %d %s: %v", p, id, err)
	}
	return append(evts, enginetest.SkipEmptyChainWindows(t, g)...)
}

// duel: seat 0 summons a in Attack and ends its turn; seat 1 summons b in Attack and
// attacks a with it. It returns the events of that attack.
func duel(t *testing.T, g *engine.Game) []engine.Event {
	t.Helper()
	mustApply(t, g, 0, "summon:0:0:attack")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	return mustApply(t, g, 1, "attack:0:0")
}

// drawsAfterEffect counts, per seat, the draws that follow the first effect event.
func drawsAfterEffect(t *testing.T, evts []engine.Event) [2]int {
	t.Helper()
	var n [2]int
	seen := false
	for _, e := range evts {
		if e.Type == engine.EvEffect {
			seen = true
		}
		if seen && e.Type == engine.EvDraw {
			n[e.Player]++
		}
	}
	if !seen {
		t.Fatalf("no effect event in %+v", evts)
	}
	return n
}

func TestLoadGoblinScout(t *testing.T) {
	r, err := Load("../../data/cards/effects", map[string]cards.CardMeta{
		"goblin_scout": {Effects: &cards.EffectsMeta{Script: "goblin_scout.lua", Triggers: []string{cards.TriggerGraveyard}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnGraveyard(api, 1, engine.Card{ID: "goblin_scout", Name: "Goblin Scout", ATK: 2, DEF: 1})
	if !reflect.DeepEqual(api.calls, [][2]int{{1, 1}}) {
		t.Fatalf("draw calls = %v, want [[1 1]]", api.calls)
	}
	if l.text() != "" {
		t.Fatalf("unexpected log: %s", l.text())
	}
	// A card without an effect does nothing.
	r.OnDestroyed(api, 0, engine.Card{ID: "slime"})
	if len(api.calls) != 1 {
		t.Fatalf("a card without an effect drew: %v", api.calls)
	}
}

// loadErr asserts that loading script fails with an error naming it.
func loadErr(t *testing.T, dir, script string, want ...string) {
	t.Helper()
	_, err := Load(dir, probeMeta(script), nil)
	if err == nil {
		t.Fatalf("load %s: want an error", script)
	}
	for _, w := range append([]string{script}, want...) {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not mention %q", err, w)
		}
	}
}

func TestUnknownHookRejected(t *testing.T) {
	loadErr(t, "testdata", "unknown_hook.lua", `"on_destroy"`)
}

func TestNoHookRejected(t *testing.T) {
	loadErr(t, "testdata", "no_hook.lua")
}

func TestCompileErrorRejected(t *testing.T) {
	loadErr(t, "testdata", "compile_error.lua")
}

func TestMissingScriptRejected(t *testing.T) {
	loadErr(t, "testdata", "missing.lua")
}

// TestScriptNameRevalidated: Load does not trust that the card loader checked the name.
func TestScriptNameRevalidated(t *testing.T) {
	for _, name := range []string{"../testdata/loop.lua", "sub/loop.lua", `sub\loop.lua`, "loop.txt", ".lua"} {
		if _, err := Load("testdata", probeMeta(name), nil); err == nil {
			t.Errorf("script name %q: want an error", name)
		}
	}
}

// missingMarkers are the errors gopher-lua raises when a name is nil: calling it, or
// indexing it. A forbidden function that exists but fails (say, a missing file)
// raises something else, so the test tells "absent" from "present but failing".
var missingMarkers = []string{"attempt to call a non-function object", "attempt to index a non-table object(nil)"}

func mentionsMissing(s string) bool {
	for _, m := range missingMarkers {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

func TestSandboxNoOS(t *testing.T) {
	calls := map[string]string{
		"os":      "os.exit(1)",
		"io":      `io.open("x")`,
		"require": `require("os")`,
		"load":    `load("x=1")`,
		"dofile":  `dofile("x")`,
		"random":  "math.random()",
	}
	for name, call := range calls {
		t.Run(name+"/runtime", func(t *testing.T) {
			// The draw after the call proves the call did not go through.
			dir := writeScript(t, "s.lua", "function on_destroyed(ctx)\n  "+call+"\n  ctx.draw(ctx.owner, 1)\nend\n")
			r, l := load(t, dir, "s.lua")
			api := &recAPI{}
			r.OnDestroyed(api, 0, probe)
			if len(api.calls) != 0 {
				t.Fatalf("%s did not stop the hook: draws %v", call, api.calls)
			}
			if got := l.text(); !strings.Contains(got, "probe") || !mentionsMissing(got) {
				t.Fatalf("%s: log %q, want the card id and a missing-name error", call, got)
			}
		})
		t.Run(name+"/load", func(t *testing.T) {
			dir := writeScript(t, "s.lua", call+"\nfunction on_destroyed(ctx) end\n")
			_, err := Load(dir, probeMeta("s.lua"), nil)
			if err == nil || !strings.Contains(err.Error(), "s.lua") || !mentionsMissing(err.Error()) {
				t.Fatalf("%s at load: err %v, want a missing-name error naming s.lua", call, err)
			}
		})
	}
}

// TestSandboxGlobalsRemoved: every removed or never-opened name is nil.
func TestSandboxGlobalsRemoved(t *testing.T) {
	names := []string{
		"dofile", "loadfile", "load", "loadstring", "require", "module", "collectgarbage",
		"getfenv", "setfenv", "newproxy", "print", "_printregs",
		"math.random", "math.randomseed",
		"os", "io", "package", "debug", "channel", "coroutine",
	}
	var src strings.Builder
	src.WriteString("function on_destroyed(ctx)\n")
	for _, n := range names {
		fmt.Fprintf(&src, "  if %s ~= nil then error(%q) end\n", n, "present: "+n)
	}
	// What the sandbox keeps must still work.
	src.WriteString("  assert(string.format('%d', table.getn({1, 2})) == '2' and math.floor(2.5) == 2 and pairs ~= nil)\n")
	// The full string and table libraries and `..` are available (owner decision: the
	// sandbox guards against accidents, not a malicious author).
	src.WriteString("  local t = {'b', 'a'}\n  table.sort(t)\n")
	src.WriteString("  assert(('a' .. 'b') == 'ab' and string.find('abc', 'b') == 2 and ('x'):rep(3) == 'xxx' and t[1] == 'a')\n")
	src.WriteString("  ctx.draw(ctx.owner, 1)\nend\n")
	r, l := load(t, writeScript(t, "s.lua", src.String()), "s.lua")
	api := &recAPI{}
	r.OnDestroyed(api, 0, probe)
	if len(api.calls) != 1 || l.text() != "" {
		t.Fatalf("draws %v, log %q", api.calls, l.text())
	}
}

// TestInfiniteLoopCutByDeadline: a runaway loop is cut by the instruction budget, long
// before the wall-clock backstop, and the log names the card and the budget.
func TestInfiniteLoopCutByDeadline(t *testing.T) {
	for _, script := range []string{"loop.lua", "pcall_loop.lua"} {
		t.Run(script, func(t *testing.T) {
			r, l := load(t, "testdata", script)
			g := newGame(t, r, deckOf(probe), deckOf(engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}))
			start := time.Now()
			duel(t, g)
			if d := time.Since(start); d > callTimeout/2 {
				t.Fatalf("attack took %v, want the budget to cut it well under the %v backstop", d, callTimeout)
			}
			if !strings.Contains(l.text(), "probe") {
				t.Fatalf("log %q lacks the card id", l.text())
			}
			if !strings.Contains(l.text(), errBudgetExceeded.Error()) {
				t.Fatalf("log %q lacks the budget error", l.text())
			}
			mustApply(t, g, 1, "end_battle")
		})
	}
}

func TestRuntimeErrorMatchContinues(t *testing.T) {
	r, l := load(t, "testdata", "runtime_error.lua")
	g := newGame(t, r, deckOf(probe), deckOf(engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}))
	evts := duel(t, g)
	if n := drawsAfterEffect(t, evts); n != [2]int{1, 0} {
		t.Fatalf("draws after effect %v; the draw before the error must stand", n)
	}
	if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "boom") {
		t.Fatalf("log %q, want card id and error", got)
	}
	if _, over := g.Winner(); over {
		t.Fatal("game over")
	}
	mustApply(t, g, 1, "end_battle")
}

func TestDrawArgsValidated(t *testing.T) {
	scripts := map[string]string{
		"draw_bad_player.lua": "",
		"draw_zero.lua":       "",
		"draw_six.lua":        "",
	}
	dir := t.TempDir()
	extra := map[string]string{
		"neg_player.lua":  "ctx.draw(-1, 1)",
		"frac_n.lua":      "ctx.draw(0, 1.5)",
		"frac_player.lua": "ctx.draw(0.5, 1)",
		"string_n.lua":    `ctx.draw(0, "1")`,
		"missing_n.lua":   "ctx.draw(0)",
		"extra_arg.lua":   "ctx.draw(0, 1, 1)",
	}
	for name, call := range extra {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("function on_destroyed(ctx)\n  "+call+"\nend\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		scripts[name] = dir
	}
	for name, d := range scripts {
		if d == "" {
			d = "testdata"
		}
		t.Run(name, func(t *testing.T) {
			r, l := load(t, d, name)
			api := &recAPI{}
			r.OnDestroyed(api, 0, probe)
			if len(api.calls) != 0 {
				t.Fatalf("draws %v, want none", api.calls)
			}
			if !strings.Contains(l.text(), "probe") {
				t.Fatalf("log %q, want an error with the card id", l.text())
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		r, l := load(t, writeScript(t, "s.lua", "function on_destroyed(ctx)\n  assert(ctx.draw(1, 5) == 5)\nend\n"), "s.lua")
		api := &recAPI{}
		r.OnDestroyed(api, 0, probe)
		if !reflect.DeepEqual(api.calls, [][2]int{{1, 5}}) || l.text() != "" {
			t.Fatalf("draws %v, log %q", api.calls, l.text())
		}
	})
}

func TestCardCopyIsolated(t *testing.T) {
	r, l := load(t, "testdata", "card_write.lua")
	g := newGame(t, r, deckOf(probe), deckOf(engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}))
	// The script checks the copy's values, writes over them, then draws: the draw
	// proves it ran to the end.
	if n := drawsAfterEffect(t, duel(t, g)); n != [2]int{1, 0} || l.text() != "" {
		t.Fatalf("draws after effect %v, log %q", n, l.text())
	}
	for _, e := range g.Log() {
		if e.Card != nil && e.Card.ID != "ogre" && !reflect.DeepEqual(*e.Card, probe) {
			t.Fatalf("event %s card %+v changed", e.Type, *e.Card)
		}
	}
	v := g.View(0)
	if len(v.Me.Discard) != 1 || !reflect.DeepEqual(v.Me.Discard[0], probe) {
		t.Fatalf("discard %+v", v.Me.Discard)
	}
}

// TestFreshStatePerCall: globals set by one call are gone in the next.
func TestFreshStatePerCall(t *testing.T) {
	r, l := load(t, "testdata", "fresh_state.lua")
	api := &recAPI{}
	r.OnDestroyed(api, 0, probe)
	r.OnDestroyed(api, 1, probe)
	if len(api.calls) != 2 || l.text() != "" {
		t.Fatalf("draws %v, log %q", api.calls, l.text())
	}
}

// loadReal loads the real card data and its effect scripts.
func loadReal(t *testing.T) (map[string]engine.Card, *Runner) {
	t.Helper()
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	// Many tests play the shipped scripts over synthetic fixture cards ("solo1", "ogre", ...) that are
	// not in the pool. The known-card check on an option's `card` (WEB-024) would drop those offers, so it
	// is off here; TestOptionCard* (v41_api_test.go) pins the check itself and option_card_test.go asserts
	// the shipped ids against the pool.
	r.known = nil
	r.SetCards(pool)
	return pool, r
}

// TestGoblinScoutTextMatchesBehaviour is the anti-drift guard: the shipped text says
// "its owner draws 1 when destroyed", and the shipped script must do exactly that.
func TestGoblinScoutTextMatchesBehaviour(t *testing.T) {
	pool, r := loadReal(t)
	goblin := pool["goblin_scout"]
	if len(goblin.Effects) != 1 || goblin.Effects[0].Text != goblinText {
		t.Fatalf("goblin effects = %+v, want text %q", goblin.Effects, goblinText)
	}
	l := &logs{}
	r.logf = l.logf
	var killer engine.Card
	for _, c := range pool {
		if c.ATK > goblin.ATK && len(c.Effects) == 0 && c.Cost == (engine.Cost{}) && c.Undying == 0 && (killer.ID == "" || c.ID < killer.ID) { // a free summon the duel helper can play
			killer = c
		}
	}
	if killer.ID == "" {
		t.Fatal("no card in the pool can destroy goblin_scout")
	}
	g := newGame(t, r, deckOf(goblin), deckOf(killer))
	hand := len(g.View(0).Me.Hand)
	evts := duel(t, g)
	if n := drawsAfterEffect(t, evts); n != [2]int{1, 0} {
		t.Fatalf("draws after effect %v, want exactly one for the owner", n)
	}
	if got := len(g.View(0).Me.Hand); got != hand {
		// hand went down by the summon and up by the effect draw
		t.Fatalf("owner hand %d, want %d", got, hand)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// TestEffectReplayDeterministic: two Goblins trade in a tie (both effects fire); the
// same seed and actions give the same log, through one runner shared by both games.
func TestEffectReplayDeterministic(t *testing.T) {
	pool, r := loadReal(t)
	goblin := pool["goblin_scout"]
	mixed := deckOf(goblin)
	for i := 1; i < len(mixed); i += 2 {
		mixed[i] = pool["slime"]
	}
	play := func() []engine.Event {
		g := newGame(t, r, mixed, mixed)
		mustApply(t, g, 0, "end_turn")
		// Each seat summons its first Goblin in hand; seat 1 then attacks into seat 0's.
		summonGoblin := func(p engine.PlayerID) {
			v := g.View(p)
			for i, c := range v.Me.Hand {
				if c.ID == "goblin_scout" {
					mustApply(t, g, p, fmt.Sprintf("summon:%d:0:attack", i))
					return
				}
			}
			t.Fatalf("seat %d has no goblin in hand %+v", p, v.Me.Hand)
		}
		summonGoblin(1)
		mustApply(t, g, 1, "end_turn")
		summonGoblin(0)
		mustApply(t, g, 0, "to_battle")
		evts := mustApply(t, g, 0, "attack:0:0")
		if n := drawsAfterEffect(t, evts); n != [2]int{1, 1} {
			t.Fatalf("tie draws %v, want one each", n)
		}
		return g.Log()
	}
	first, second := play(), play()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("logs differ:\n%+v\n%+v", first, second)
	}
}

func TestRunnerHandles(t *testing.T) {
	r, _ := load(t, "testdata", "loop.lua")
	if !r.Handles("probe") || r.Handles("slime") || r.Handles("") {
		t.Fatal("Handles must be true only for card ids with a loaded script")
	}
}

// TestCardWithoutEffectEmitsNothing: with the real runner, a destroyed Goblin Warrior (no effect)
// leaves the same log as a game without a runner; a destroyed Goblin Scout still fires.
func TestCardWithoutEffectEmitsNothing(t *testing.T) {
	pool, r := loadReal(t)
	plainCard, killer := pool["goblin_warrior"], engine.Card{ID: "ogre", Name: "Ogre", ATK: 9, DEF: 9}
	if plainCard.ID == "" || len(plainCard.Effects) != 0 || r.Handles(plainCard.ID) {
		t.Fatalf("goblin_warrior = %+v, want a card without an effect", plainCard)
	}
	withRunner := newGame(t, r, deckOf(plainCard), deckOf(killer))
	duel(t, withRunner)
	plain := newGame(t, nil, deckOf(plainCard), deckOf(killer))
	duel(t, plain)
	if !reflect.DeepEqual(withRunner.Log(), plain.Log()) {
		t.Fatalf("a card without an effect changed the log:\n%+v\n%+v", withRunner.Log(), plain.Log())
	}
	g := newGame(t, r, deckOf(pool["goblin_scout"]), deckOf(killer))
	if n := drawsAfterEffect(t, duel(t, g)); n != [2]int{1, 0} {
		t.Fatalf("goblin draws after effect %v", n)
	}
}

// TestNilRunnerSafe: a nil *Runner (a typed nil inside engine.Effects) handles nothing
// and does nothing, instead of panicking.
func TestNilRunnerSafe(t *testing.T) {
	var r *Runner
	if r.Handles("goblin_scout") {
		t.Fatal("nil runner handles a card")
	}
	r.OnDestroyed(&recAPI{}, 0, probe)
}

// triggerMeta gives the card "probe" an effect with the given trigger.
func triggerMeta(script, trigger string) map[string]cards.CardMeta {
	return map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: script, Triggers: []string{trigger}}}}
}

func TestGraveyardHookRuns(t *testing.T) {
	dir := writeScript(t, "g.lua", "function on_graveyard(ctx)\n  ctx.draw(ctx.owner, 2)\nend\n")
	r, err := Load(dir, triggerMeta("g.lua", cards.TriggerGraveyard), nil)
	if err != nil {
		t.Fatal(err)
	}
	api := &recAPI{}
	r.OnGraveyard(api, 1, probe)
	if !reflect.DeepEqual(api.calls, [][2]int{{1, 2}}) {
		t.Fatalf("draw calls %v", api.calls)
	}
	r.OnDestroyed(api, 1, probe) // the script has no on_destroyed: nothing more
	if len(api.calls) != 1 {
		t.Fatalf("draw calls %v", api.calls)
	}
}

func TestTriggerHookMismatchRejected(t *testing.T) {
	for _, tc := range []struct{ hook, trigger string }{
		{"on_destroyed", cards.TriggerGraveyard},
		{"on_graveyard", cards.TriggerDestroyed},
	} {
		dir := writeScript(t, "m.lua", "function "+tc.hook+"(ctx)\nend\n")
		_, err := Load(dir, triggerMeta("m.lua", tc.trigger), nil)
		if err == nil {
			t.Fatalf("%s with trigger %s: want a load error", tc.hook, tc.trigger)
		}
		for _, w := range []string{`"probe"`, "m.lua", "on_destroyed", "on_graveyard"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("error %q does not mention %q", err, w)
			}
		}
	}
}

func TestTriggerWithNoTriggerHookNamesIt(t *testing.T) {
	dir := writeScript(t, "n.lua", "function choice_options(ctx)\n  return {}\nend\nfunction on_choice(ctx, id)\nend\n")
	_, err := Load(dir, triggerMeta("n.lua", cards.TriggerDestroyed), nil)
	if err == nil || !strings.HasSuffix(err.Error(), "the script defines no trigger hook") {
		t.Fatalf("err %v", err)
	}
}

func TestBothTriggerHooksRejected(t *testing.T) {
	dir := writeScript(t, "b.lua", "function on_destroyed(ctx)\nend\nfunction on_graveyard(ctx)\nend\n")
	for _, trigger := range []string{cards.TriggerDestroyed, cards.TriggerGraveyard} {
		_, err := Load(dir, triggerMeta("b.lua", trigger), nil)
		if err == nil || !strings.Contains(err.Error(), "b.lua") {
			t.Fatalf("trigger %s: err %v", trigger, err)
		}
	}
}

func TestOfferAllowedInGraveyard(t *testing.T) {
	dir := writeScript(t, "o.lua", "function on_graveyard(ctx)\n  ctx.offer()\nend\n"+
		"function choice_options(ctx)\n  return {}\nend\nfunction on_choice(ctx, id)\nend\n")
	r, err := Load(dir, triggerMeta("o.lua", cards.TriggerGraveyard), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnGraveyard(api, 0, probe)
	if api.offers != 1 || l.text() != "" {
		t.Fatalf("offers %d log %q", api.offers, l.text())
	}
}

func TestKillHookAddsATK(t *testing.T) {
	dir := writeScript(t, "k.lua", "function on_kill(ctx)\n  ctx.add_atk(1)\nend\n")
	r, err := Load(dir, triggerMeta("k.lua", cards.TriggerKill), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnKill(api, 0, probe)
	if !reflect.DeepEqual(api.atk, []int{1}) || l.text() != "" {
		t.Fatalf("add_atk calls %v log %q", api.atk, l.text())
	}
	r.OnGraveyard(api, 0, probe) // the script has no on_graveyard: nothing more
	if len(api.atk) != 1 {
		t.Fatalf("add_atk calls %v", api.atk)
	}
}

func TestAddATKOutsideOnKillErrors(t *testing.T) {
	for _, tc := range []struct{ hook, trigger string }{
		{"on_destroyed", cards.TriggerDestroyed},
		{"on_graveyard", cards.TriggerGraveyard},
	} {
		t.Run(tc.hook, func(t *testing.T) {
			dir := writeScript(t, "a.lua", "function "+tc.hook+"(ctx)\n  ctx.add_atk(1)\nend\n")
			r, err := Load(dir, triggerMeta("a.lua", tc.trigger), nil)
			if err != nil {
				t.Fatal(err)
			}
			l := &logs{}
			r.logf = l.logf
			api := &recAPI{}
			r.OnDestroyed(api, 0, probe)
			r.OnGraveyard(api, 0, probe)
			if len(api.atk) != 0 {
				t.Fatalf("add_atk went through: %v", api.atk)
			}
			if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "add_atk") || !strings.Contains(got, tc.hook) {
				t.Fatalf("log %q", got)
			}
		})
	}
	t.Run("on_choice", func(t *testing.T) {
		src := "function on_kill(ctx)\nend\nfunction choice_options(ctx)\n  return {{id = \"go\", label = \"Go\", label_en = \"Go\"}}\nend\n" +
			"function on_choice(ctx, id)\n  ctx.add_atk(1)\nend\n"
		r, err := Load(writeScript(t, "c.lua", src), triggerMeta("c.lua", cards.TriggerKill), nil)
		if err != nil {
			t.Fatal(err)
		}
		l := &logs{}
		r.logf = l.logf
		api := &recAPI{}
		r.OnChoice(api, 0, probe, "destroyed", "go")
		if len(api.atk) != 0 || !strings.Contains(l.text(), "add_atk") {
			t.Fatalf("add_atk %v log %q", api.atk, l.text())
		}
	})
}

func TestAddATKArgsValidated(t *testing.T) {
	for _, arg := range []string{"0", "10", "1.5", "-1", "'1'", "nil", "1, 2", ""} {
		t.Run(arg, func(t *testing.T) {
			dir := writeScript(t, "k.lua", "function on_kill(ctx)\n  ctx.add_atk("+arg+")\nend\n")
			r, err := Load(dir, triggerMeta("k.lua", cards.TriggerKill), nil)
			if err != nil {
				t.Fatal(err)
			}
			l := &logs{}
			r.logf = l.logf
			api := &recAPI{}
			r.OnKill(api, 0, probe)
			if len(api.atk) != 0 || !strings.Contains(l.text(), "add_atk") {
				t.Fatalf("add_atk(%s): calls %v log %q", arg, api.atk, l.text())
			}
		})
	}
}

func TestKillTriggerNeedsOnKill(t *testing.T) {
	dir := writeScript(t, "m.lua", "function on_destroyed(ctx)\nend\n")
	_, err := Load(dir, triggerMeta("m.lua", cards.TriggerKill), nil)
	if err == nil || !strings.Contains(err.Error(), "m.lua") || !strings.Contains(err.Error(), "on_kill") {
		t.Fatalf("err %v, want a load error naming m.lua and on_kill", err)
	}
	dir = writeScript(t, "k.lua", "function on_kill(ctx)\nend\n")
	if _, err := Load(dir, triggerMeta("k.lua", cards.TriggerDestroyed), nil); err == nil || !strings.Contains(err.Error(), "on_kill") {
		t.Fatalf("on_kill under trigger destroyed: err %v", err)
	}
	dir = writeScript(t, "b.lua", "function on_kill(ctx)\nend\nfunction on_graveyard(ctx)\nend\n")
	if _, err := Load(dir, triggerMeta("b.lua", cards.TriggerKill), nil); err == nil || !strings.Contains(err.Error(), "b.lua") {
		t.Fatalf("two trigger hooks: err %v", err)
	}
}

// TestShippedLegendaryDragonScript: the shipped script loads under trigger kill and adds 1 ATK.
func TestShippedLegendaryDragonScript(t *testing.T) {
	r, err := Load("../../data/cards/effects", triggerMeta("legendary_dragon.lua", cards.TriggerKill), nil)
	if err != nil {
		t.Fatal(err)
	}
	api := &recAPI{}
	r.OnKill(api, 0, probe)
	if !reflect.DeepEqual(api.atk, []int{1}) {
		t.Fatalf("add_atk calls %v", api.atk)
	}
}

func TestActivateHookPerTurn(t *testing.T) {
	src := "function on_activate(ctx)\n  ctx.add_atk(2)\n  ctx.draw(ctx.owner, 1)\n  ctx.offer()\nend\n" +
		"function choice_options(ctx)\n  return {}\nend\nfunction on_choice(ctx, id)\nend\n"
	r, err := Load(writeScript(t, "a.lua", src), triggerMeta("a.lua", cards.TriggerPerTurn), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnActivate(api, 1, probe, cards.TriggerPerTurn)
	if !reflect.DeepEqual(api.atk, []int{2}) || !reflect.DeepEqual(api.calls, [][2]int{{1, 1}}) || api.offers != 1 || l.text() != "" {
		t.Fatalf("atk %v draws %v offers %d log %q", api.atk, api.calls, api.offers, l.text())
	}
}

func TestActivateHookFromGraveyardNoAddATK(t *testing.T) {
	src := "function on_activate(ctx)\n  ctx.draw(ctx.owner, 1)\n  ctx.add_atk(1)\n  ctx.draw(ctx.owner, 2)\nend\n"
	r, err := Load(writeScript(t, "g.lua", src), triggerMeta("g.lua", cards.TriggerFromGraveyard), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnActivate(api, 0, probe, cards.TriggerFromGraveyard)
	if len(api.atk) != 0 || !reflect.DeepEqual(api.calls, [][2]int{{0, 1}}) {
		t.Fatalf("atk %v draws %v", api.atk, api.calls)
	}
	if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "add_atk") || !strings.Contains(got, "on_activate") {
		t.Fatalf("log %q", got)
	}
}

func TestActivateTriggersNeedOnActivate(t *testing.T) {
	for _, trigger := range []string{cards.TriggerPerTurn, cards.TriggerFromGraveyard} {
		t.Run(trigger, func(t *testing.T) {
			dir := writeScript(t, "m.lua", "function on_destroyed(ctx)\nend\n")
			_, err := Load(dir, triggerMeta("m.lua", trigger), nil)
			if err == nil || !strings.Contains(err.Error(), "m.lua") || !strings.Contains(err.Error(), "on_activate") {
				t.Fatalf("err %v, want a load error naming m.lua and on_activate", err)
			}
		})
	}
	dir := writeScript(t, "a.lua", "function on_activate(ctx)\nend\n")
	if _, err := Load(dir, triggerMeta("a.lua", cards.TriggerKill), nil); err == nil || !strings.Contains(err.Error(), "on_activate") {
		t.Fatalf("on_activate under trigger kill: err %v", err)
	}
	dir = writeScript(t, "b.lua", "function on_activate(ctx)\nend\nfunction on_kill(ctx)\nend\n")
	if _, err := Load(dir, triggerMeta("b.lua", cards.TriggerPerTurn), nil); err == nil || !strings.Contains(err.Error(), "b.lua") {
		t.Fatalf("two trigger hooks: err %v", err)
	}
}

func TestOfferStillForbiddenInOnKill(t *testing.T) {
	// Opening offer to on_activate leaves on_kill as it was.
	dir := writeScript(t, "k.lua", "function on_kill(ctx)\n  ctx.offer()\nend\n")
	r, err := Load(dir, triggerMeta("k.lua", cards.TriggerKill), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnKill(api, 0, probe)
	if api.offers != 0 || !strings.Contains(l.text(), "offer") {
		t.Fatalf("offers %d log %q", api.offers, l.text())
	}
}

func (a *recAPI) TakeRandomOppHand() (engine.Card, bool) {
	if a.stealCard == nil {
		return engine.Card{}, false
	}
	a.stolen++
	return *a.stealCard, true
}

func (a *recAPI) Merge(topSlot, materialSlot int) error {
	a.merged = append(a.merged, fmt.Sprintf("%d:%d", topSlot, materialSlot))
	return nil
}

func (a *recAPI) Recall(player engine.PlayerID, slot int, to engine.RecallTo) error {
	a.recalled = append(a.recalled, fmt.Sprintf("%d:%d:%s", player, slot, to))
	return nil
}

// applySkip is g.Apply followed by enginetest.SkipEmptyChainWindowsErr (RUL-030), events joined.
func applySkip(g *engine.Game, p engine.PlayerID, id string) ([]engine.Event, error) {
	evts, err := g.Apply(p, id)
	if err != nil {
		return evts, err
	}
	more, err := enginetest.SkipEmptyChainWindowsErr(g)
	return append(evts, more...), err
}
