package effects

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const slimeText = "you may Special Summon 1 Baby Slime (ATK 1 / DEF 1)."

var ogre = engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5}

// slimeToken is the token the shipped script summons.
var slimeToken = engine.Card{ID: "slime_token", Name: "Baby Slime", ATK: 1, DEF: 1, Token: true, Printing: "normal"}

// choiceScript is a probe script: on_destroyed offers, choice_options returns opts (a Lua
// expression) and on_choice runs body.
func choiceScript(opts, body string) string {
	return "function on_destroyed(ctx)\n  ctx.offer()\nend\n" +
		"function choice_options(ctx)\n  return " + opts + "\nend\n" +
		"function on_choice(ctx, id)\n  " + body + "\nend\n"
}

const goOption = `{ { id = "go", label = "Go", label_en = "Go" } }`

func actionIDs(acts []engine.Action) []string {
	ids := make([]string, len(acts))
	for i, a := range acts {
		ids[i] = a.ID
	}
	return ids
}

// realSlimeGame: seat 0 summons the real Slime, seat 1 destroys it with an Ogre. It
// returns the game, the runner's logs and the attack's events.
func realSlimeGame(t *testing.T) (*engine.Game, *logs, []engine.Event) {
	t.Helper()
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := newGame(t, r, deckOf(pool["slime"]), deckOf(ogre))
	return g, l, duel(t, g)
}

// slimeOptionIDs are the shipped script's options while a slot is free: summon or skip; the engine
// then asks for the slot and the stance (WEB-023).
var slimeOptionIDs = []string{"choose:summon", "choose:skip"}

func TestSlimeOffersAndSummons(t *testing.T) {
	for _, tc := range []struct {
		choice string
		slot   int
		stance engine.Stance
	}{
		{"", 1, engine.StanceAttack},
		{"", 2, engine.StanceDefense},
	} {
		t.Run(string(tc.stance), func(t *testing.T) {
			g, l, evts := realSlimeGame(t)
			// The attack resolved fully (damage dealt) before the decision opened.
			if v := g.View(0); v.Me.HP != engine.DefaultRuleset().StartHP-(ogre.ATK-1) {
				t.Fatalf("owner HP %d: the attack did not resolve first", v.Me.HP)
			}
			last := evts[len(evts)-1]
			if last.Type != engine.EvDecision || last.Detail != "open" || last.Player != 0 {
				t.Fatalf("last event %+v, want the open decision for seat 0", last)
			}
			if acts := g.LegalActions(1); len(acts) != 0 {
				t.Fatalf("turn player legal %v during the decision", actionIDs(acts))
			}
			if got := actionIDs(g.LegalActions(0)); !reflect.DeepEqual(got, slimeOptionIDs) {
				t.Fatalf("owner legal %v, want %v", got, slimeOptionIDs)
			}
			d := g.View(1).Decision
			if d == nil || d.Decider != 0 || d.Card.ID != "slime" || len(d.Options) != 2 || d.Options[1].Label != "Bỏ qua" {
				t.Fatalf("decision %+v", d)
			}
			mustApply(t, g, 0, "choose:summon")
			// WEB-023: the engine asks for the slot, then the stance, in public steps.
			if d := g.View(1).Decision; d == nil || d.Window != "place" || d.Card.ID != slimeToken.ID {
				t.Fatalf("placement %+v", d)
			}
			answerPlace(t, g, 0, tc.slot, tc.stance)
			u := g.View(0).Me.Field[tc.slot]
			if u == nil || !reflect.DeepEqual(u.Card, slimeToken) || u.Stance != tc.stance || u.Attacked || !u.StanceChanged {
				t.Fatalf("slot %d = %+v, want the token in %s that may attack but keeps its stance", tc.slot, u, tc.stance)
			}
			if g.View(0).Decision != nil {
				t.Fatal("decision still open")
			}
			if acts := g.LegalActions(1); len(acts) == 0 {
				t.Fatal("turn player has no legal actions after the answer")
			}
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestSlimeSkip(t *testing.T) {
	g, l, _ := realSlimeGame(t)
	mustApply(t, g, 0, "choose:skip")
	for i, u := range g.View(0).Me.Field {
		if u != nil {
			t.Fatalf("slot %d = %+v after skip", i, u)
		}
	}
	if g.View(0).Decision != nil || len(g.LegalActions(1)) == 0 {
		t.Fatal("play did not resume after skip")
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// TestSlimeNoSlotNoDecision: with no empty slot the shipped script lists no option, so
// the engine opens no decision.
func TestSlimeNoSlotNoDecision(t *testing.T) {
	_, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	slime := engine.Card{ID: "slime", Name: "Slime", ATK: 1, DEF: 2, Effects: []engine.Effect{{Trigger: "destroyed"}}}
	if opts := r.ChoiceOptions(&recAPI{}, 0, slime, "destroyed"); len(opts) != 0 {
		t.Fatalf("options %+v with no empty slot", opts)
	}
	if opts := r.ChoiceOptions(&recAPI{free: []int{2}}, 0, slime, "destroyed"); len(opts) != 2 {
		t.Fatalf("options %+v with slot 2 empty; the check above would be vacuous", opts)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestOfferOutsideOnDestroyedErrors(t *testing.T) {
	scripts := map[string]string{
		"choice_options": choiceScript("(function() ctx.offer() return "+goOption+" end)()", ""),
	}
	for hook, src := range scripts {
		t.Run(hook, func(t *testing.T) {
			r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
			api := &recAPI{}
			opts := r.ChoiceOptions(api, 0, probe, "destroyed")
			r.OnChoice(api, 0, probe, "destroyed", "go")
			if api.offers != 0 {
				t.Fatalf("offer went through %d times outside on_destroyed", api.offers)
			}
			if hook == "choice_options" && opts != nil {
				t.Fatalf("options %+v after a script error", opts)
			}
			if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "offer") || !strings.Contains(got, hook) {
				t.Fatalf("log %q, want the card id, offer and %s", got, hook)
			}
		})
	}
	t.Run("on_kill", func(t *testing.T) {
		src := "function on_kill(ctx) ctx.offer() end\n"
		dir := writeScript(t, "k.lua", src)
		r, err := Load(dir, triggerMeta("k.lua", cards.TriggerKill), nil)
		if err != nil {
			t.Fatal(err)
		}
		l := &logs{}
		r.logf = l.logf
		api := &recAPI{}
		r.OnKill(api, 0, probe)
		if api.offers != 0 {
			t.Fatalf("offer went through %d times in on_kill", api.offers)
		}
		if got := l.text(); !strings.Contains(got, "offer") || !strings.Contains(got, "on_kill") {
			t.Fatalf("log %q, want offer and on_kill", got)
		}
	})
	t.Run("on_destroyed", func(t *testing.T) {
		r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, "")), "s.lua")
		api := &recAPI{}
		r.OnDestroyed(api, 0, probe)
		if api.offers != 1 || l.text() != "" {
			t.Fatalf("offers %d, log %q", api.offers, l.text())
		}
	})
}

func TestChoiceHooksMustPair(t *testing.T) {
	for name, src := range map[string]string{
		"options_only.lua": "function on_destroyed(ctx) ctx.offer() end\nfunction choice_options(ctx) return {} end\n",
		"choice_only.lua":  "function on_destroyed(ctx) ctx.offer() end\nfunction on_choice(ctx, id) end\n",
		"not_fn.lua":       "function on_destroyed(ctx) ctx.offer() end\nchoice_options = 1\nfunction on_choice(ctx, id) end\n",
	} {
		t.Run(name, func(t *testing.T) {
			loadErr(t, writeScript(t, name, src), name, "choice_options")
		})
	}
	// The pair together loads.
	if _, err := Load(writeScript(t, "s.lua", choiceScript(goOption, "")), probeMeta("s.lua"), nil); err != nil {
		t.Fatal(err)
	}
}

// probeChoiceGame: seat 0's probe is destroyed by seat 1's Ogre with the given script loaded.
func probeChoiceGame(t *testing.T, src string) (*engine.Game, *logs) {
	t.Helper()
	r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
	g := newGame(t, r, deckOf(probe), deckOf(ogre))
	duel(t, g)
	return g, l
}

func TestChoiceOptionsErrorDropsOffer(t *testing.T) {
	for name, opts := range map[string]string{
		"runtime error": `error("boom")`,
		"deadline":      "(function() while true do end end)()",
		"not a table":   `"go"`,
		"bad element":   `{ "go" }`,
		"bad id":        `{ { id = "Go Now", label = "Go", label_en = "Go" } }`,
		"duplicate id":  `{ { id = "go", label = "A", label_en = "A" }, { id = "go", label = "B", label_en = "B" } }`,
		"empty label":   `{ { id = "go", label = "", label_en = "" } }`,
		"label number":  `{ { id = "go", label = 1 } }`,
		"draws":         "(function() ctx.draw(ctx.owner, 1) return " + goOption + " end)()",
		"summons":       "(function() ctx.summon_token(ctx.owner, 1, 'attack', { id = 'probe_token', name = 'T', atk = 1, def = 1 }) return " + goOption + " end)()",
		"too many":      "(function() local t = {} for i = 1, 17 do t[i] = { id = 'o' .. i, label = 'L' } end return t end)()",
	} {
		t.Run(name, func(t *testing.T) {
			g, l := probeChoiceGame(t, choiceScript(opts, ""))
			if d := g.View(0).Decision; d != nil {
				t.Fatalf("decision opened: %+v", d)
			}
			if len(g.LegalActions(1)) == 0 {
				t.Fatal("turn player has no legal actions: the match is stuck")
			}
			if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "choice_options") {
				t.Fatalf("log %q, want the card id and the hook", got)
			}
		})
	}
	t.Run("empty list is silent", func(t *testing.T) {
		g, l := probeChoiceGame(t, choiceScript("{}", ""))
		if g.View(0).Decision != nil || l.text() != "" {
			t.Fatalf("decision %+v, log %q", g.View(0).Decision, l.text())
		}
	})
}

func TestOnChoiceErrorClosesDecision(t *testing.T) {
	for name, body := range map[string]string{
		"runtime error": `error("boom")`,
		"deadline":      "while true do end",
	} {
		t.Run(name, func(t *testing.T) {
			g, l := probeChoiceGame(t, choiceScript(goOption, body))
			if g.View(0).Decision == nil {
				t.Fatal("no decision opened; test vacuous")
			}
			mustApply(t, g, 0, "choose:go")
			if g.View(0).Decision != nil {
				t.Fatal("decision still open")
			}
			if len(g.LegalActions(1)) == 0 {
				t.Fatal("turn player has no legal actions after the answer")
			}
			if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "on_choice") {
				t.Fatalf("log %q, want the card id and the hook", got)
			}
		})
	}
}

func TestSummonTokenArgsValidated(t *testing.T) {
	const tok = `{ id = "probe_token" }`
	bad := map[string]string{
		"bad player":     `ctx.summon_token(2, 1, "attack", ` + tok + `)`,
		"frac slot":      `ctx.summon_token(0, 1.5, "attack", ` + tok + `)`,
		"slot range":     `ctx.summon_token(0, 3, "attack", ` + tok + `)`,
		"bad stance":     `ctx.summon_token(0, 1, "sideways", ` + tok + `)`,
		"stance number":  `ctx.summon_token(0, 1, 1, ` + tok + `)`,
		"card not table": `ctx.summon_token(0, 1, "attack", "probe_token")`,
		"missing card":   `ctx.summon_token(0, 1, "attack")`,
		"extra arg":      `ctx.summon_token(0, 1, "attack", ` + tok + `, 1)`,
		"id not string":  `ctx.summon_token(0, 1, "attack", { id = 1 })`,
		"id missing":     `ctx.summon_token(0, 1, "attack", {})`,
		"occupied slot":  `ctx.summon_token(1, 0, "attack", ` + tok + `)`,
	}
	for name, call := range bad {
		t.Run(name, func(t *testing.T) {
			// The draw after the call proves the call stopped the hook.
			g, l := probeChoiceGame(t, choiceScript(goOption, call+"\n  ctx.draw(ctx.owner, 1)"))
			hand := len(g.View(0).Me.Hand)
			mustApply(t, g, 0, "choose:go")
			for p := range 2 {
				for i, u := range g.View(engine.PlayerID(p)).Me.Field {
					if u != nil && u.Card.Token {
						t.Fatalf("seat %d slot %d holds a token: %+v", p, i, u)
					}
				}
			}
			if got := len(g.View(0).Me.Hand); got != hand {
				t.Fatalf("hand %d -> %d: the hook went on after the bad call", hand, got)
			}
			if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "summon_token") {
				t.Fatalf("log %q, want the card id and summon_token", got)
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		g, l := probeChoiceGame(t, choiceScript(goOption, `ctx.summon_token(0, 1, "defense", `+tok+`)`))
		mustApply(t, g, 0, "choose:go")
		u := g.View(0).Me.Field[1]
		want := engine.Card{ID: "probe_token", Name: "Tok", ATK: 1, DEF: 1, Token: true, Printing: "normal"}
		if u == nil || !reflect.DeepEqual(u.Card, want) || u.Stance != engine.StanceDefense || l.text() != "" {
			t.Fatalf("slot 1 = %+v, log %q", u, l.text())
		}
	})
	t.Run("free_slots", func(t *testing.T) {
		src := choiceScript(goOption, `local s = ctx.free_slots(1)
  assert(#s == 2 and s[1] == 1 and s[2] == 2, "free_slots(1)")
  local mine = ctx.free_slots(ctx.owner)
  assert(#mine == 3 and mine[1] == 0, "free_slots(owner)")
  ctx.draw(ctx.owner, 1)`)
		g, l := probeChoiceGame(t, src)
		hand := len(g.View(0).Me.Hand)
		mustApply(t, g, 0, "choose:go")
		if got := len(g.View(0).Me.Hand); got != hand+1 || l.text() != "" {
			t.Fatalf("hand %d -> %d, log %q", hand, got, l.text())
		}
	})
	t.Run("free_slots bad player", func(t *testing.T) {
		g, l := probeChoiceGame(t, choiceScript(goOption, "ctx.free_slots(2)"))
		mustApply(t, g, 0, "choose:go")
		if !strings.Contains(l.text(), "free_slots") {
			t.Fatalf("log %q", l.text())
		}
	})
}

// TestSlimeTextMatchesBehaviour is the anti-drift guard: the shipped text says "when
// destroyed, its owner may summon 1 Baby Slime (ATK 1 / DEF 1)"; by the rules' convention a
// summoning effect needs an empty slot and, with no stance named, the owner picks it. The
// shipped script must do exactly that.
func TestSlimeTextMatchesBehaviour(t *testing.T) {
	pool, r := loadReal(t)
	slime := pool["slime"]
	if len(slime.Effects) != 1 || slime.Effects[0].Text != slimeText {
		t.Fatalf("slime effects = %+v, want text %q", slime.Effects, slimeText)
	}
	if r.Handles(slimeToken.ID) {
		t.Fatal("the token has an effect: it could trigger itself")
	}
	g, l, _ := realSlimeGame(t)
	// "có thể": a skip option; the convention (WEB-023): the engine offers exactly the empty slots, then both stances.
	if got := actionIDs(g.LegalActions(0)); !reflect.DeepEqual(got, slimeOptionIDs) {
		t.Fatalf("options %v, want %v", got, slimeOptionIDs)
	}
	mustApply(t, g, 0, "choose:summon")
	if got := legalChoose(g, 0); !reflect.DeepEqual(got, []string{"choose:slot:0", "choose:slot:1", "choose:slot:2"}) {
		t.Fatalf("slot step %v, want every empty slot", got)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if got := legalChoose(g, 0); !reflect.DeepEqual(got, []string{"choose:attack", "choose:defense"}) {
		t.Fatalf("stance step %v, want both stances", got)
	}
	// "1 Baby Slime (ATK 1 / DEF 1)": exactly one token with those stats.
	mustApply(t, g, 0, "choose:attack")
	tokens := 0
	for _, u := range g.View(0).Me.Field {
		if u != nil {
			tokens++
			if !reflect.DeepEqual(u.Card, slimeToken) {
				t.Fatalf("token %+v, want %+v", u.Card, slimeToken)
			}
		}
	}
	if tokens != 1 || l.text() != "" {
		t.Fatalf("%d tokens, log %q", tokens, l.text())
	}
}

// TestSlimeReplayDeterministic: the same seed and actions, choices included, give the
// same log through one runner shared by both games.
func TestSlimeReplayDeterministic(t *testing.T) {
	pool, r := loadReal(t)
	play := func() []engine.Event {
		g := newGame(t, r, deckOf(pool["slime"]), deckOf(ogre))
		duel(t, g)
		mustApply(t, g, 0, "choose:summon")
		answerPlace(t, g, 0, 1, engine.StanceDefense)
		mustApply(t, g, 1, "end_turn")
		v := g.View(0)
		if v.Me.Field[1] == nil || !v.Me.Field[1].Card.Token {
			t.Fatalf("no token in slot 1: %+v", v.Me.Field)
		}
		mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:attack", 0))
		mustApply(t, g, 0, "end_turn")
		return g.Log()
	}
	first, second := play(), play()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("logs differ:\n%+v\n%+v", first, second)
	}
	decisions, windows := 0, 0
	for _, e := range first {
		switch {
		case e.Type == engine.EvDecision && e.Trigger == cards.TriggerOppEffect:
			windows++
		case e.Type == engine.EvDecision:
			decisions++
		}
	}
	if decisions != 6 { // the Slime's step, then the engine's slot and stance steps (WEB-023), each open + answer
		t.Fatalf("%d decision events, want 3 x (open + answer)", decisions)
	}
	// The Slime's Bị phá link opens seat 1's chain window (RUL-030: it holds a hand), skipped.
	if windows != 2 {
		t.Fatalf("%d chain window events, want 1 x (open + skip)", windows)
	}
}

// TestSummonTokenUnknownIDErrors: an id that is not in the token data is a script error,
// logged with the card id, and stops the hook.
func TestSummonTokenUnknownIDErrors(t *testing.T) {
	g, l := probeChoiceGame(t, choiceScript(goOption, `ctx.summon_token(0, 1, "attack", { id = "ghost_token" })
  ctx.draw(ctx.owner, 1)`))
	hand := len(g.View(0).Me.Hand)
	mustApply(t, g, 0, "choose:go")
	if u := g.View(0).Me.Field[1]; u != nil {
		t.Fatalf("slot 1 = %+v, want empty", u)
	}
	if got := len(g.View(0).Me.Hand); got != hand {
		t.Fatalf("hand %d -> %d: the hook went on", hand, got)
	}
	if got := l.text(); !strings.Contains(got, "probe") || !strings.Contains(got, "ghost_token") {
		t.Fatalf("log %q, want the card id and the unknown id", got)
	}
}

// TestTokenStatsFromData: name, ATK and DEF come from the token data; the fields a script
// passes are ignored.
func TestTokenStatsFromData(t *testing.T) {
	g, l := probeChoiceGame(t, choiceScript(goOption,
		`ctx.summon_token(0, 1, "attack", { id = "plain_token", name = "Fake", atk = 99, def = 99 })`))
	mustApply(t, g, 0, "choose:go")
	u := g.View(0).Me.Field[1]
	want := engine.Card{ID: "plain_token", Name: "Plain", ATK: 2, DEF: 3, Token: true, Printing: "normal"}
	if u == nil || !reflect.DeepEqual(u.Card, want) || l.text() != "" {
		t.Fatalf("slot 1 = %+v, log %q", u, l.text())
	}
}

// TestTokenPrintingFollowsSource: the token's printing follows the source card's printing
// by the map (foil -> normal, others the same), and falls back to normal when the token
// lacks that printing.
func TestTokenPrintingFollowsSource(t *testing.T) {
	for _, tc := range []struct{ source, token, want string }{
		{"manga", "probe_token", "manga"},
		{"colorless", "probe_token", "colorless"},
		{"fullart", "probe_token", "fullart"},
		{"foil", "probe_token", "normal"},
		{"normal", "probe_token", "normal"},
		{"", "probe_token", "normal"},
		{"manga", "plain_token", "normal"}, // token lacks manga
		{"fullart", "plain_token", "normal"},
	} {
		t.Run(tc.source+"/"+tc.token, func(t *testing.T) {
			src := choiceScript(goOption, `ctx.summon_token(0, 1, "attack", { id = "`+tc.token+`" })`)
			r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
			g := newGame(t, r, deckOf(engine.Card{ID: "probe", Name: "Probe", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: "destroyed"}}, Printing: tc.source}), deckOf(ogre))
			duel(t, g)
			mustApply(t, g, 0, "choose:go")
			u := g.View(0).Me.Field[1]
			if u == nil || u.Card.Printing != tc.want || l.text() != "" {
				t.Fatalf("slot 1 = %+v, want printing %q, log %q", u, tc.want, l.text())
			}
		})
	}
}

// TestTokenPrintingStrippedForAgent: the token carries a printing, and StripPrinting still
// clears it from the agent's view.
func TestTokenPrintingStrippedForAgent(t *testing.T) {
	src := choiceScript(goOption, `ctx.summon_token(0, 1, "attack", { id = "probe_token" })`)
	r, _ := load(t, writeScript(t, "s.lua", src), "s.lua")
	g := newGame(t, r, deckOf(engine.Card{ID: "probe", Name: "Probe", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: "destroyed"}}, Printing: "manga"}), deckOf(ogre))
	duel(t, g)
	mustApply(t, g, 0, "choose:go")
	v := g.View(1)
	if u := v.Opponent.Field[1]; u == nil || u.Card.Printing != "manga" {
		t.Fatalf("opponent slot 1 = %+v, want a manga token before stripping", u)
	}
	s := engine.StripPrinting(v)
	if u := s.Opponent.Field[1]; u == nil || !u.Card.Token || u.Card.Printing != "" {
		t.Fatalf("stripped slot 1 = %+v, want a token with no printing", u)
	}
	for _, e := range engine.StripPrintingEvents(g.Log()) {
		if (e.Card != nil && e.Card.Printing != "") || (e.Target != nil && e.Target.Printing != "") {
			t.Fatalf("event keeps a printing: %+v", e)
		}
	}
}
