# First card effect in Lua (`EFX-001`, first slice of `EFX-002`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Goblin Scout gets "Khi bị phá: rút 1 lá.", written as a sandboxed Lua script. The engine runs it through a narrow hook interface, and both seats (human and agent) see the effect text.

**Architecture:**
- **Task 1:** the engine and the card data gain the hook interface, `Card.Text` and the `effect` event. No Lua yet; the tests use a Go fake.
- **Task 2:** a new `internal/effects` package implements the interface with gopher-lua in a sandbox; it ships `goblin_scout.lua`, wires the runner into matches, and updates the agent prompt.
- **Task 3:** the UI shows the text and the log line; docs and TODO are updated.

**Tech Stack:** Go 1.27 + yaml.v3 + `github.com/yuin/gopher-lua` (new); React 19 + Chakra v3; Storybook 10; Vitest.

**Spec:** `docs/superpowers/specs/2026-11-22-first-card-effect-design.md`. Read it whole, including "My calls after the builder check".

## Global Constraints

- **Branch and commits:**
  - work on branch `feat/first-card-effect`;
  - never commit to `main`, and never push during a task;
  - commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  - stage explicit paths; never commit `agent/lessons.md`;
  - never run the real `claude` CLI in tests.
- **`card-fight/CLAUDE.md` invariants stay unchanged:** loopback, the Host allowlist, the agent sandbox (`BuildArgs` unchanged), hidden information (`TestNoLeakAcrossTools` stays green), the deterministic shuffle, file permissions `0o750`/`0o600`.
- **The effect:** Goblin Scout's `text` is exactly `Khi bị phá: rút 1 lá.`; its owner draws 1 when it is destroyed.
- **Empty deck:** the effect draws nothing, and **nobody loses**. The Draw phase rule ("an empty deck loses") is unchanged.
- **`internal/engine` gains no new import** (no gopher-lua). Only `internal/effects` imports `github.com/yuin/gopher-lua`.
- **Lua sandbox:**
  - a fresh `*lua.LState` per hook call, created with `SkipOpenLibs: true`;
  - open only `base`, `table`, `string`, `math`;
  - remove `dofile`, `loadfile`, `load`, `loadstring`, `require`, `module`, `collectgarbage`, `getfenv`, `setfenv`, `newproxy`, `print`, `math.random`, `math.randomseed`;
  - never open `os`, `io`, `package`, `debug`, `channel`, `coroutine`;
  - each call runs under a context deadline of **50 ms**;
  - scripts are compiled once at load to `*lua.FunctionProto`.
- **Host API v1:**
  - hook `on_destroyed(ctx)`;
  - `ctx.owner` (0/1);
  - `ctx.card`, a fresh copy `{id, name, atk, def}`;
  - `ctx.draw(player, n)` with `1 ≤ n ≤ 5` and player ∈ {0,1}; anything else is a script error; it returns the number drawn.
- **Runtime script error or deadline:** that effect stops, its earlier actions stand, the match continues, and the error is logged server-side with the card id.
- **Load errors stop startup**, each naming the file:
  - a script that does not compile;
  - no known hook;
  - a global `on_*` function that is not a known hook;
  - `text` without `script`, or `script` without `text`;
  - a script name with `/`, `\`, `..`, or not ending in `.lua`;
  - a missing script file.
- **The `effect` event:** `type: "effect"`, `Card` = the card, `Detail` = `"destroyed"`. It is emitted before the hook's actions, and only while the game is not over.
- **Copy is Vietnamese; identifiers English.** The log line prefix is `Hiệu ứng` (format `Hiệu ứng <tên lá>: <text>`).
- **Gates for every task:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## Review Focus

1. **The opponent learns which card the effect drew.** The effect's draw must be hidden exactly like a Draw-phase draw, in both the MCP view and the WS stream. Task 2 tests: `TestEffectDrawHiddenFromOpponentMCP`, `TestEffectDrawHiddenFromOpponentWS`.
2. **A destroyed Goblin with an empty deck ends the game.** It must not. Task 1 test: `TestEffectEmptyDeckDrawsNothingNoLoss` asserts the game is not over and the hand is unchanged.
3. **The same seed replays differently once an effect fires**, for example if Lua state leaked between calls or randomness crept in. Task 2 test: `TestEffectReplayDeterministic` plays the same seed and actions twice with the real runner and compares the full logs.
4. **A hostile or broken script hangs or crashes the server.** Task 2 tests:
   - `TestSandboxNoOS`, covering `os`, `io`, `require`, `load`, `dofile` and `math.random`;
   - `TestInfiniteLoopCutByDeadline`, in which the match still accepts the next action;
   - `TestRuntimeErrorMatchContinues`.
5. **The text says something the script does not do.** Task 2 test: `TestGoblinScoutTextMatchesBehaviour` loads the real `data/cards`, destroys Goblin Scout, asserts exactly one owner draw, and asserts the text `Khi bị phá: rút 1 lá.`.

---

### Task 1: Engine hook, card text, effect event (no Lua)

**Files:**
- Modify:
  - `internal/engine/types.go` (`Card.Text`, `EvEffect`);
  - `internal/engine/game.go` (`New` options, effects field);
  - `internal/engine/battle.go` (fire in `destroy`);
  - `internal/engine/view.go`: `StripPrinting` keeps `Text`; nothing else changes.
  - `internal/cards/cards.go` (+ test): the `effect` field, `CardMeta.Effect`, the pool card's `Text`.
- Create: `internal/engine/effects.go` (+ `effects_test.go`).

**Interfaces:**
- Produces:
  ```go
  // internal/engine
  type EffectAPI interface{ Draw(p PlayerID, n int) int } // draws up to n, stops on empty deck, never loses; returns drawn
  type Effects interface{ OnDestroyed(api EffectAPI, owner PlayerID, card Card) }
  type Option func(*Game)
  func WithEffects(e Effects) Option
  func New(r Ruleset, decks [2][]Card, seed int64, opts ...Option) (*Game, error) // existing callers unchanged
  const EvEffect EventType = "effect"
  // Card gains: Text string `json:"text,omitempty"`

  // internal/cards
  type Effect struct{ Script, Text string }  // yaml: effect: {script, text}
  // CardMeta gains: Effect *Effect   (nil when the card has none)
  // pool cards carry engine.Card.Text = Effect.Text
  ```
  - `destroy` fires when `g.effects != nil` and `!g.over`. It emits `EvEffect{Player: owner, Card: &c, Detail: "destroyed"}`, then calls `OnDestroyed`.
  - `Draw` caps `n` to `[0, 5]` and calls the existing `draw` repeatedly, stopping at the first `false`.
  - Loader validation lives here for the YAML side: both fields required together; `script` is a bare name ending `.lua`. The file's existence is checked in Task 2.

- [ ] **Step 1: Write the failing tests.**
  - `engine`, using a fake `Effects` that draws 1 for the owner of any card with ID `goblin_scout`:
    - `TestEffectDrawsOnDestroyDefense`;
    - `TestEffectDrawsOnDestroyAttack`;
    - `TestEffectDrawsWhenAttackerDies`;
    - `TestEffectTieBothDraw`: two Goblins in a tie, each owner +1 card, in the order defender then attacker;
    - `TestEffectEmptyDeckDrawsNothingNoLoss`;
    - `TestEffectEventBeforeDraw`: the log has `effect` immediately before that `draw`;
    - `TestNoEffectsWithoutOption`: the same scenario with no option gives today's log exactly;
    - `TestStripPrintingKeepsText`;
    - `TestViewEventsHidesEffectDraw`: the opponent's view of the effect's draw has no card.
  - `cards`:
    - `TestEffectLoaded`;
    - `TestEffectTextWithoutScriptRejected`;
    - `TestEffectScriptWithoutTextRejected`;
    - `TestEffectScriptBadNameRejected` (`a/b.lua`, `../x.lua`, `x.txt`);
    - `TestEffectUnknownKeyRejected`.
- [ ] **Step 2:** Run `make test` and confirm it fails; write the failures down. Implement. Run `make test` and confirm it passes; `-race` passes.
- [ ] **Step 3: Commit** `feat(engine): effect hook on destroy, card text and effect event (EFX-001)`.

### Task 2: Lua runner, Goblin Scout script, wiring, agent

**Files:**
- Create:
  - `internal/effects/effects.go`, `internal/effects/sandbox.go`, `internal/effects/effects_test.go`;
  - `internal/effects/testdata/*.lua` (hostile and broken scripts);
  - `data/cards/effects/goblin_scout.lua`.
- Modify:
  - `go.mod` / `go.sum` (gopher-lua);
  - `data/cards/basic.yaml` (Goblin Scout `effect`);
  - `internal/server/server.go`: `Config.Effects engine.Effects`, passed as `engine.WithEffects` in `handleCreate`; nil means none;
  - `internal/server/cards.go`: `/api/cards` `text`;
  - `cmd/arena/main.go`;
  - `internal/agent/claude.md.tmpl` (+ `workdir_test.go` assertion);
  - `CLAUDE.md`: a new "Card effects run in a Lua sandbox" invariant listing the Global Constraints sandbox values.

**Interfaces:**
- Consumes: Task 1 `engine.Effects`, `engine.EffectAPI`, `engine.WithEffects`, `cards.CardMeta.Effect`.
- Produces:
  ```go
  package effects
  func Load(dir string, meta map[string]cards.CardMeta) (*Runner, error) // compiles every referenced script via os.Root; load errors per Global Constraints
  type Runner struct{ /* card id -> *lua.FunctionProto, logger */ }
  func (r *Runner) OnDestroyed(api engine.EffectAPI, owner engine.PlayerID, card engine.Card) // implements engine.Effects
  ```
  - `/api/cards` items gain `text` (omitted when empty).
  - `claude.md.tmpl` gains, under "Luật chơi", a bullet saying:
    - a card may have `text`, which is its effect;
    - the engine applies effects automatically;
    - the example: "Khi bị phá: rút 1 lá." means its owner draws 1 card when it is destroyed, and draws nothing (without losing) when the deck is empty.
- `goblin_scout.lua` is exactly:
  ```lua
  function on_destroyed(ctx)
    ctx.draw(ctx.owner, 1)
  end
  ```

- [ ] **Step 1: Write the failing tests.**
  - `effects`:
    - `TestLoadGoblinScout`;
    - `TestUnknownHookRejected` (`on_destroy`);
    - `TestNoHookRejected`;
    - `TestCompileErrorRejected`;
    - `TestMissingScriptRejected`;
    - `TestSandboxNoOS`: each of `os.exit(1)`, `io.open("x")`, `require("os")`, `load("x=1")`, `dofile("x")` and `math.random()` errors at runtime or at load, and no side effect happens;
    - `TestInfiniteLoopCutByDeadline`: `while true do end` returns within about 1 s, and the game then accepts the next legal action;
    - `TestRuntimeErrorMatchContinues`;
    - `TestDrawArgsValidated`: `ctx.draw(2,1)`, `ctx.draw(0,0)` and `ctx.draw(0,6)` error;
    - `TestCardCopyIsolated`: a script writing `ctx.card.atk = 99` changes nothing in the engine;
    - `TestGoblinScoutTextMatchesBehaviour` (Review Focus 5);
    - `TestEffectReplayDeterministic` (Review Focus 3).
  - `server`:
    - `TestEffectDrawHiddenFromOpponentWS`;
    - `TestAPICardsText`.
  - `mcpserver`: `TestEffectDrawHiddenFromOpponentMCP`, using the real runner and a deck where the human's Goblin is destroyed by the agent seat's attack.
  - `agent`: `TestPromptExplainsCardText`.
- [ ] **Step 2:** Run `make test` and confirm it fails; write the failures down. Implement. Run `make test` and confirm it passes; `-race` passes; `TestNoLeakAcrossTools` stays green.
- [ ] **Step 3: Commit** `feat(effects): Lua card effects in a sandbox; Goblin Scout draws when destroyed (EFX-001)`.

### Task 3: UI text and log line, docs, TODO

**Files:**
- Modify:
  - `ui/src/types/game.ts`: `Card.text?: string`; `GameEvent` accepts the `effect` type;
  - `ui/src/utils/describeEvent.ts` (+ test);
  - `ui/src/components/panel/CardDetail.tsx` (+ stories);
  - every place that renders `CardFace` at `detail` size: pass `effectText={card.text}`;
  - `ui/src/fixtures/*`: a fixture card with `text`;
  - `docs/HowToPlay.md`: a "Hiệu ứng" section;
  - `docs/TECHNICAL_OVERVIEW.md`: `internal/effects`;
  - `README.md`: `data/cards/effects/`;
  - `TODO.md`: close `EFX-001` and update `EFX-002`.

**Interfaces:**
- Consumes: `text` on cards from Task 1/2 (view JSON and `/api/cards`); `effect` events with `card` and `detail: "destroyed"`.
- Produces: `describeEvent` for `effect` returns `Hiệu ứng <card.name>: <card.text>`. Empty `text` returns `Hiệu ứng <card.name>`.

- [ ] **Step 1: Write the failing tests:**
  - `describeEvent`: `effect line names the card and its text`, and `effect without text`;
  - `CardDetail` story `WithEffectText` shows `Khi bị phá: rút 1 lá.` at detail size.
- [ ] **Step 2:** Run `npm test` and confirm it fails; implement; confirm it passes.
- [ ] **Step 3:** Docs and TODO per the repo's TODO rules:
  - `EFX-001` moves to `## Done` as a short paragraph (Lua chosen) and its index row becomes `done`;
  - `EFX-002` stays open, with a line saying the first effect shipped and listing what remains (Spell/Trap, more triggers, choices);
  - `awk '/^## Not done/{f=1;next} /^## /{f=0} f && /^- \[x\]/' TODO.md` prints nothing.

  All gates green.
- [ ] **Step 4: Commit** `feat(ui): card effect text and effect log line (EFX-001)`.
