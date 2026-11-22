package effects

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const goblinText = "Khi bị phá: rút 1 lá."

// recAPI records every Draw call and draws nothing.
type recAPI struct{ calls [][2]int }

func (a *recAPI) Draw(p engine.PlayerID, n int) int {
	a.calls = append(a.calls, [2]int{int(p), n})
	return n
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
	return map[string]cards.CardMeta{"probe": {Effect: &cards.Effect{Script: script, Text: "t"}}}
}

// load loads one script for the card "probe" and captures the runner's logs.
func load(t *testing.T, dir, script string) (*Runner, *logs) {
	t.Helper()
	r, err := Load(dir, probeMeta(script))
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

var probe = engine.Card{ID: "probe", Name: "Probe", ATK: 2, DEF: 1}

func deckOf(c engine.Card) []engine.Card {
	d := make([]engine.Card, engine.DefaultRuleset().DeckSize)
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
	return evts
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
		"goblin_scout": {Effect: &cards.Effect{Script: "goblin_scout.lua", Text: goblinText}},
	})
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnDestroyed(api, 1, engine.Card{ID: "goblin_scout", Name: "Goblin Scout", ATK: 2, DEF: 1})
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
	_, err := Load(dir, probeMeta(script))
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
		if _, err := Load("testdata", probeMeta(name)); err == nil {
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
			_, err := Load(dir, probeMeta("s.lua"))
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
	src.WriteString("  ctx.draw(ctx.owner, 1)\nend\n")
	r, l := load(t, writeScript(t, "s.lua", src.String()), "s.lua")
	api := &recAPI{}
	r.OnDestroyed(api, 0, probe)
	if len(api.calls) != 1 || l.text() != "" {
		t.Fatalf("draws %v, log %q", api.calls, l.text())
	}
}

func TestInfiniteLoopCutByDeadline(t *testing.T) {
	for _, script := range []string{"loop.lua", "pcall_loop.lua"} {
		t.Run(script, func(t *testing.T) {
			r, l := load(t, "testdata", script)
			g := newGame(t, r, deckOf(probe), deckOf(engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}))
			start := time.Now()
			duel(t, g)
			if d := time.Since(start); d > time.Second {
				t.Fatalf("attack took %v", d)
			}
			if !strings.Contains(l.text(), "probe") {
				t.Fatalf("log %q lacks the card id", l.text())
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
		if e.Card != nil && e.Card.ID != "ogre" && *e.Card != probe {
			t.Fatalf("event %s card %+v changed", e.Type, *e.Card)
		}
	}
	v := g.View(0)
	if len(v.Me.Discard) != 1 || v.Me.Discard[0] != probe {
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
	pool, meta, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Load("../../data/cards/effects", meta)
	if err != nil {
		t.Fatal(err)
	}
	return pool, r
}

// TestGoblinScoutTextMatchesBehaviour is the anti-drift guard: the shipped text says
// "its owner draws 1 when destroyed", and the shipped script must do exactly that.
func TestGoblinScoutTextMatchesBehaviour(t *testing.T) {
	pool, r := loadReal(t)
	goblin := pool["goblin_scout"]
	if goblin.Text != goblinText {
		t.Fatalf("goblin text = %q, want %q", goblin.Text, goblinText)
	}
	l := &logs{}
	r.logf = l.logf
	var killer engine.Card
	for _, c := range pool {
		if c.ATK > goblin.ATK && c.Text == "" && (killer.ID == "" || c.ID < killer.ID) {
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

// TestCardWithoutEffectEmitsNothing: with the real runner, a destroyed Slime (no effect)
// leaves the same log as a game without a runner; a destroyed Goblin Scout still fires.
func TestCardWithoutEffectEmitsNothing(t *testing.T) {
	pool, r := loadReal(t)
	slime, killer := pool["slime"], engine.Card{ID: "ogre", Name: "Ogre", ATK: 9, DEF: 9}
	if slime.ID == "" || slime.Text != "" {
		t.Fatalf("slime = %+v, want a card without an effect", slime)
	}
	withRunner := newGame(t, r, deckOf(slime), deckOf(killer))
	duel(t, withRunner)
	plain := newGame(t, nil, deckOf(slime), deckOf(killer))
	duel(t, plain)
	if !reflect.DeepEqual(withRunner.Log(), plain.Log()) {
		t.Fatalf("a card without an effect changed the log:\n%+v\n%+v", withRunner.Log(), plain.Log())
	}
	g := newGame(t, r, deckOf(pool["goblin_scout"]), deckOf(killer))
	if n := drawsAfterEffect(t, duel(t, g)); n != [2]int{1, 0} {
		t.Fatalf("goblin draws after effect %v", n)
	}
}

// TestStringRepCapped: string.rep cannot allocate past the cap in one call (the deadline
// cannot interrupt a single Go call); a small rep still works and the match continues.
func TestStringRepCapped(t *testing.T) {
	t.Run("huge", func(t *testing.T) {
		dir := writeScript(t, "s.lua", "function on_destroyed(ctx)\n  local s = string.rep(\"x\", 1e10)\n  ctx.draw(ctx.owner, 1)\nend\n")
		r, l := load(t, dir, "s.lua")
		g := newGame(t, r, deckOf(probe), deckOf(engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}))
		evts := duel(t, g)
		if n := drawsAfterEffect(t, evts); n != [2]int{0, 0} {
			t.Fatalf("draws after effect %v; the huge rep must stop the hook", n)
		}
		if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "string.rep") {
			t.Fatalf("log %q, want a string.rep error with the card id", got)
		}
		mustApply(t, g, 1, "end_battle")
	})
	t.Run("over cap", func(t *testing.T) {
		dir := writeScript(t, "s.lua", "function on_destroyed(ctx)\n  local s = (\"ab\"):rep(32769)\n  ctx.draw(ctx.owner, 1)\nend\n")
		r, l := load(t, dir, "s.lua")
		api := &recAPI{}
		r.OnDestroyed(api, 0, probe)
		if len(api.calls) != 0 || !strings.Contains(l.text(), "string.rep") {
			t.Fatalf("draws %v, log %q", api.calls, l.text())
		}
	})
	t.Run("small", func(t *testing.T) {
		src := "function on_destroyed(ctx)\n" +
			"  assert(string.rep(\"ab\", 3) == \"ababab\" and (\"x\"):rep(0) == \"\" and string.rep(\"x\", -1) == \"\")\n" +
			"  assert(#string.rep(\"x\", 65536) == 65536)\n" +
			"  ctx.draw(ctx.owner, 1)\nend\n"
		r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
		api := &recAPI{}
		r.OnDestroyed(api, 0, probe)
		if len(api.calls) != 1 || l.text() != "" {
			t.Fatalf("draws %v, log %q", api.calls, l.text())
		}
	})
}

// within runs fn and fails the test if it has not returned after d. A hung fn is left
// running (it cannot be stopped), but the test fails fast instead of hanging.
func within(t *testing.T, d time.Duration, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("still running after %v", d)
	}
}

// runProbe loads a hook body for the card "probe", runs it once (failing if it takes
// over 2 s) and returns the draws and the log.
func runProbe(t *testing.T, body string) ([][2]int, string) {
	t.Helper()
	r, l := load(t, writeScript(t, "s.lua", "function on_destroyed(ctx)\n"+body+"\n  ctx.draw(ctx.owner, 1)\nend\n"), "s.lua")
	api := &recAPI{}
	within(t, 2*time.Second, func() { r.OnDestroyed(api, 0, probe) })
	return api.calls, l.text()
}

// TestPatternFunctionsAbsent: gopher-lua's pattern matcher backtracks in Go without
// checking the deadline, so find, match, gmatch, gsub (and gfind, dump) are not in the
// sandbox, neither as string.x nor as ("s"):x.
func TestPatternFunctionsAbsent(t *testing.T) {
	for _, name := range []string{"find", "match", "gmatch", "gsub", "gfind", "dump"} {
		for _, form := range []string{"string." + name, `("x").` + name} {
			calls, log := runProbe(t, "  if "+form+" ~= nil then return end")
			if len(calls) != 1 || log != "" {
				t.Errorf("%s is present (draws %v, log %q)", form, calls, log)
			}
		}
	}
	// The whitelist still works, in both forms.
	calls, log := runProbe(t, `  assert(string.len("abc") == 3 and ("abc"):upper() == "ABC" and ("abc"):sub(2) == "bc"
    and string.lower("A") == "a" and string.byte("A") == 65 and string.char(65) == "A"
    and ("ab"):reverse() == "ba" and ("x"):rep(2) == "xx" and string.format("%d-%s", 1, "a") == "1-a")`)
	if len(calls) != 1 || log != "" {
		t.Fatalf("whitelisted functions broken: draws %v, log %q", calls, log)
	}
}

// TestPatternBacktrackingCannotHang: the reviewer's script, which ran 20 s+ past the
// deadline with string.find, now fails at once.
func TestPatternBacktrackingCannotHang(t *testing.T) {
	calls, log := runProbe(t, `  local s = string.rep("a", 3000)
  string.find(s, ".-.-.-b")`)
	if len(calls) != 0 || !strings.Contains(log, "probe") {
		t.Fatalf("draws %v, log %q", calls, log)
	}
}

// capCases: each body must fail with a cap error (no draw); each ok body must still work.
func checkCapped(t *testing.T, fn string, over map[string]string, ok string) {
	t.Helper()
	for name, body := range over {
		calls, log := runProbe(t, body)
		if len(calls) != 0 || !strings.Contains(log, fn) {
			t.Errorf("%s: draws %v, log %q; want a %s error", name, calls, log, fn)
		}
	}
	if calls, log := runProbe(t, ok); len(calls) != 1 || log != "" {
		t.Errorf("within the cap: draws %v, log %q", calls, log)
	}
}

func TestStringFormatCapped(t *testing.T) {
	checkCapped(t, "string.format", map[string]string{
		"two 40 KiB args": `  local s = string.rep("x", 40000)
  string.format("%s%s", s, s)`,
		"long subject (built with ..)": `  local s = string.rep("x", 65536)
  string.format("%s!", s .. s)`,
		"wide width":     `  string.format("%100d", 1)`,
		"huge width":     `  string.format("%99999999d", 1)`,
		"star width":     `  string.format("%*d", 5, 1)`,
		"wide precision": `  string.format("%.100f", 1)`,
	}, `  assert(string.format("%5d|%-3s|%.2f|%x|%%", 42, "a", 1.5, 255) == "   42|a  |1.50|ff|%")
  -- The bound is conservative (padding and wrapper room per specifier), so a near-cap
  -- string still formats, just not one at the exact cap.
  assert(#string.format("%s", string.rep("x", 65000)) == 65000)`)
}

func TestTableConcatCapped(t *testing.T) {
	checkCapped(t, "table.concat", map[string]string{
		"three 32 KiB parts": `  local s = string.rep("x", 32768)
  table.concat({s, s, s})`,
		"separator": `  local t = {}
  for i = 1, 2000 do t[i] = "x" end
  table.concat(t, string.rep("-", 40))`,
		"range": `  local s = string.rep("x", 32768)
  table.concat({s, s, s, s}, "", 2, 4)`,
	}, `  assert(table.concat({1, "a", 2.5}, ",") == "1,a,2.5")
  assert(table.concat({"a", "b", "c"}, "", 2, 3) == "bc" and table.concat({}) == "")
  local s = string.rep("x", 32768)
  assert(#table.concat({s, s}) == 65536)`)
}

// concatHeapCeiling bounds what the `..` doubling loop below may allocate in total.
// `..` is a VM instruction, not a library call, so it cannot be capped: only the
// deadline bounds it. The loop doubles a 64 KiB string until the 50 ms deadline cuts
// it, and the copy in flight at the deadline still completes. Measured (Apple M-series,
// 8 runs): 61-236 ms, 512-2048 MiB allocated in total (the last string 256 MiB-1 GiB);
// under -race 128-256 MiB. Totals are powers of two, so the next step up is 4 GiB; the
// ceiling sits between at 3 GiB. Reaching 4 GiB would mean copying 2 GiB within the
// deadline, which this machine cannot; an unbounded loop (no deadline) fails at once.
const concatHeapCeiling = 3 << 30

// TestConcatOperatorBoundedByDeadline documents the one builder not capped: the `..`
// operator. Its transient memory is bounded only by the deadline.
func TestConcatOperatorBoundedByDeadline(t *testing.T) {
	r, l := load(t, writeScript(t, "s.lua", `function on_destroyed(ctx)
  local s = string.rep("x", 65536)
  while true do s = s .. s end
end
`), "s.lua")
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	within(t, 2*time.Second, func() { r.OnDestroyed(&recAPI{}, 0, probe) })
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	alloc := after.TotalAlloc - before.TotalAlloc
	t.Logf("elapsed %v, allocated %d MiB", elapsed, alloc>>20)
	if elapsed > 500*time.Millisecond {
		t.Errorf("took %v, want the deadline to end it within 500ms", elapsed)
	}
	if !strings.Contains(l.text(), "deadline") {
		t.Errorf("log %q, want a deadline error", l.text())
	}
	if alloc > concatHeapCeiling {
		t.Errorf("allocated %d MiB, ceiling %d MiB", alloc>>20, concatHeapCeiling>>20)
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
