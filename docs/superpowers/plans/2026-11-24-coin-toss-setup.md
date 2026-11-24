# Coin Toss Setup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A match opens in a `setup` phase: decks shuffle, a coin picks a winner, the winner
plays `order:first` or `order:second`, then the opening hands are dealt card by card; every deck
shuffle (setup and Dragon Egg's mid-match reshuffle) is an event the UI animates.

**Architecture:** The engine owns the toss and the choice (`PhaseSetup`, `ActOrder`, events
`shuffle` / `coin_toss` / `order`); match and MCP need no logic change because `Actor()` is the
toss winner during setup. Other Go packages' tests start games through a new
`internal/engine/enginetest.Start`. The UI reads the events: a `CoinToss` overlay for the toss
and choice, a `shuffle` board effect on the deck pile, staggered `draw` flights.

**Tech Stack:** Go (stdlib, `math/rand/v2`), React 19 + Chakra v3 + Vite + Storybook, vitest.

**Spec:** `docs/superpowers/specs/2026-11-24-coin-toss-setup-design.md`

## Global Constraints

- Work only in the worktree `.claude/worktrees/coin-toss-setup`, branch `worktree-coin-toss-setup`.
- Go tests: `go test ./cmd/... ./internal/... -race` (never `./...`). UI: `make test-web`, `make build-storybook`.
- RNG order in `engine.New` unchanged: shuffle deck 0, shuffle deck 1, then `g.rng.IntN(2)` = toss winner. A seed's old first player is its toss winner.
- Action ids exactly `order:first`, `order:second`; action type `order`; phase id `setup`; event types `shuffle`, `coin_toss`, `order` (detail `first` | `second`).
- `Turn()` / `view.turn` is 0 during setup, 1 after the choice.
- Setup events carry no card. Opening `draw` events keep today's per-seat filtering.
- UI copy: `Đi trước`, `Đi sau`, `Claude đang chọn…`, `Claude chọn đi trước` / `Claude chọn đi sau`, log `Xào bài`, `<who> thắng tung đồng xu`, `<who> chọn đi trước` / `đi sau`, phase label `Chuẩn bị`.
- The UI never computes the toss or the order; it reads events and `legal`.
- Under reduced motion every new animation becomes `fadeIn`; the choice dialog always appears.
- Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. **Claude wins and answers before the page has loaded** — the snapshot already has `order` and turn 1: no overlay is stuck open; the table shows turn 1 normally (Task 5, `CoinToss` test "closed when order is in the snapshot").
2. **Reload during setup when the human won** — the overlay opens at the choice step and the choice still works (Task 5, test "snapshot in setup opens at choice").
3. **Human chooses `order:second`** — the deal step then contains Claude-seat draws and is queued by the replay; the draws must still play and the table must become Claude's turn without a stuck overlay (Task 5, replay test "order second step is replayed").
4. **A key held on the choice dialog** — Enter repeated sends `order:*` once (Task 5, test "held Enter sends once").
5. **Agent sends a normal action during setup** (e.g. `end_turn`) — rejected as illegal, state unchanged (Task 1, `TestSetupRejectsOtherActions`).

---

### Task 1: Engine setup phase, toss and order

**Files:**
- Modify: `internal/engine/phase.go` (add `PhaseSetup`)
- Modify: `internal/engine/actions.go` (`ActOrder`, `LegalActions` setup case, `Apply` case)
- Modify: `internal/engine/game.go` (`New` stops in setup; new `chooseOrder`)
- Modify: `internal/engine/types.go` (`EvShuffle`, `EvCoinToss`, `EvOrder`)
- Create: `internal/engine/setup_test.go`
- Modify: every `internal/engine/*_test.go` that builds a game (`newDefault`, `secretGame` and direct `New` calls) to go through a local helper `started(t, g) *Game` that plays `order:first` for `g.Actor()`; fix log-sequence assertions to the new event list.

**Interfaces:**
- Produces: `const PhaseSetup Phase = "setup"`; `const ActOrder ActionType = "order"`; `EvShuffle`, `EvCoinToss`, `EvOrder EventType`; `New` returns a game in setup; `Apply(winner, "order:first"|"order:second")`.

- [ ] **Step 1: Write failing tests in `setup_test.go`**

```go
func TestNewStopsInSetup(t *testing.T)            // phase setup, Turn()==0, hands 0, decks 30, Current()==Actor()
func TestNewSetupEventOrder(t *testing.T)         // types: game_start, shuffle(p0), shuffle(p1), coin_toss(winner), phase_start(detail "setup"); no Card on any
func TestSetupLegalOnlyWinner(t *testing.T)       // LegalActions(winner) ids == [order:first order:second], types ActOrder; LegalActions(other)==nil
func TestSetupRejectsOtherActions(t *testing.T)   // Apply(winner,"end_turn") -> ErrIllegalAction; Apply(other,"order:first") -> ErrNotYourTurn; log length unchanged
func TestOrderFirst(t *testing.T)                 // Current()==winner, Turn()==1, phase main1, hands 3/3 (+0 draw turn 1), events order(detail first), first_player(winner), 6 draws alternating starting winner, turn_start
func TestOrderSecond(t *testing.T)                // Current()==other(winner), first player's hand 3 (no turn-1 draw), the winner's hand 3
func TestTossWinnerIsOldFirstPlayer(t *testing.T) // for seeds 1..20: winner equals PlayerID of a fresh rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) after two Shuffle(30) then IntN(2)
func TestSetupViewHidesNothingSecret(t *testing.T)// secretGame: View(1) JSON and ViewEvents for seat 1 contain no "SECRET-"
```

- [ ] **Step 2: Run** `go test ./internal/engine/ -run 'Setup|Order|Toss' ` — expect FAIL (undefined `PhaseSetup` etc.).

- [ ] **Step 3: Implement.** `New`: after the shuffle loop, `winner := PlayerID(g.rng.IntN(2))`, `g.turn = 0`, `g.current = winner`, emit the events in the order above, set `g.phase = PhaseSetup` (emit its `phase_start` directly, not through `enterPhase`, since there is no previous phase), return. `LegalActions`: `case PhaseSetup: return [order:first, order:second]` before the main switch appends `end_turn`. `Apply` case `ActOrder` calls `g.chooseOrder(p, act.ID == "order:first")`:

```go
func (g *Game) chooseOrder(winner PlayerID, first bool) // emit order; set current; emit first_player; turn=1; deal StartHand alternating from current; emit turn_start; enterPhase(PhaseDraw)
```

`enterPhase` emits `phase_end setup` (phase not empty) and must not take the End->Draw turn-pass branch. Confirm `Apply`'s tail (hand_empty check, `openNextDecision`, `resumeEnd`) is a no-op after a deal.

- [ ] **Step 4: Run** `go test ./internal/engine/ -run 'Setup|Order|Toss'` — PASS.

- [ ] **Step 5: Migrate the rest of the engine tests** to `started(t, New(...))`; replace `TestNewDealsStartingHands` by the setup tests; run `go test ./internal/engine/ -race` — PASS.

- [ ] **Step 6: Commit** `feat(engine): setup phase with coin toss and order choice (RUL-008)`.

### Task 2: Engine mid-match reshuffle event

**Files:**
- Modify: `internal/engine/effects.go:249-253` (`summon_card` deck take)
- Test: `internal/engine/effects_test.go` (or the existing summon_card test file)

**Interfaces:**
- Consumes: `EvShuffle` (Task 1).
- Produces: a deck `summon_card` logs `summon` then `shuffle` (player = owner, no card).

- [ ] **Step 1: Failing tests** `TestSummonCardFromDeckEmitsShuffle` (last two event types `summon`, `shuffle`; shuffle player == owner; `Card == nil`) and `TestSummonCardFromHandNoShuffle` (no `shuffle` after the summon).
- [ ] **Step 2: Run** `go test ./internal/engine/ -run SummonCard` — FAIL.
- [ ] **Step 3: Implement**: keep the `g.rng.Shuffle` where it is; after `g.placeEffectUnit(...)`, `if zone == ZoneDeck { g.emit(Event{Player: a.owner, Type: EvShuffle}) }`.
- [ ] **Step 4: Run** `go test ./internal/engine/ -race` — PASS (existing Dragon Egg seed-replay tests unchanged).
- [ ] **Step 5: Commit** `feat(engine): summon_card from the deck logs a shuffle (RUL-008)`.

### Task 3: Go packages outside the engine

**Files:**
- Create: `internal/engine/enginetest/enginetest.go`
- Modify tests building games in: `internal/agent/{lessons,workdir}_test.go`, `internal/chat/chat_test.go`, `internal/effects/effects_test.go`, `internal/match/{match,decision}_test.go`, `internal/mcpserver/tools_test.go`, `internal/server/{cards,effects,keywords,packs,server}_test.go`
- Modify: `internal/chat/prompt.go:52` area (labels), `internal/mcpserver/tools.go:177` (`play` description)
- Test: `internal/mcpserver/tools_test.go`, `internal/server/server_test.go`

**Interfaces:**
- Produces: `func Start(tb testing.TB, g *engine.Game)` in package `enginetest`: `tb.Helper()`, applies `order:first` for `g.Actor()`, `tb.Fatal` on error. Server-level tests that drive a real match play `order:first` through the same API the UI uses (WS/REST action) right after creating the match.

- [ ] **Step 1: Failing MCP tests**: `TestAgentChoosesOrder` (seed where the toss winner is seat 1: `wait_for_my_turn` returns `your_turn` with legal ids exactly `order:first`, `order:second`; `play order:second` returns events incl. `order` and `first_player` with player 0; then the human is current) and extend `TestNoLeakAcrossTools` with a setup-phase pass (every tool result before the choice contains no human deck card name). Seed pick: loop seeds like `humanFirstSeed`, checking `g.Actor() == 1`.
- [ ] **Step 2: Run** `go test ./internal/mcpserver/ -run 'AgentChoosesOrder|NoLeak'` — FAIL (or compile errors in old tests).
- [ ] **Step 3: Implement** `enginetest.Start`; route every listed test's game through it (or play the order through the server/match API where the test exercises a live match). `play` description gains: `In phase setup the coin-toss winner plays order:first or order:second (go first or second); nothing else is legal then.` Chat labels: `EvShuffle: "xào bài"`, `EvCoinToss: "thắng tung đồng xu"`, `EvOrder: "chọn thứ tự"`.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` — all PASS.
- [ ] **Step 5: Commit** `feat: agent and tests handle the setup phase (RUL-008)`.

### Task 4: UI types, log lines, shuffle effect, staggered draws

**Files:**
- Modify: `ui/src/types/game.ts` (`Phase` + `"setup"`, `ActionType` + `"order"`)
- Modify: `ui/src/consts/phases.ts` (`PHASE_LABEL.setup = "Chuẩn bị"`, not in `PHASES`), `ui/src/consts/table.ts` (`DRAW_STAGGER_MS`, `SHUFFLE_MS`)
- Modify: `ui/src/utils/describeEvent.ts` (+ test)
- Modify: `ui/src/utils/boardEffects.ts` (+ test): kind `{ kind: "shuffle"; owner: EffectOwner }`
- Modify: `ui/src/components/duel/EffectsLayer.tsx` (+ stories): shuffle on the deck pile, draw stagger
- Modify: `ui/src/components/board/PileZone.tsx` (a stable selector on the deck pile if `EffectsLayer` needs one)
- Modify: `ui/src/theme/index.ts` (keyframe `deckShuffle`)
- Modify: `ui/src/components/help/HowToPlayDialog.tsx`, `docs/HowToPlay.md` (Thiết lập line)

**Interfaces:**
- Produces: `BoardEffect` kind `shuffle`; `describeEvent` lines for `shuffle`, `coin_toss`, `order`, `phase_start setup`; `DRAW_STAGGER_MS`, `SHUFFLE_MS` exported from `@/consts`.

- [ ] **Step 1: Failing vitest cases**: `describeEvent` rows `["shuffle", ev({type:"shuffle",player:0}), 0, "Bạn: Xào bài"]` style matching existing row format, `coin_toss` player 1 -> `Claude thắng tung đồng xu`, `order` detail `second` player 0 -> `Bạn chọn đi sau`; `boardEffects` turns a `shuffle` entry for seat 1 into `{kind:"shuffle", owner:"opponent"}` and keeps entry order (summon before shuffle for a Dragon Egg step); three `draw` entries yield three `draw` effects in order.
- [ ] **Step 2: Run** `make test-web` — FAIL.
- [ ] **Step 3: Implement.** `EffectsLayer`: the i-th `draw` of one effects array starts after `i * DRAW_STAGGER_MS`; a `shuffle` plays `deckShuffle` (`SHUFFLE_MS`) on that owner's deck pile, starting after the step's flights before it. Reduced motion: shuffle is `fadeIn`, draws appear without flight (existing reduced-motion path). Add `EffectsLayer` stories `OpeningDeal` (six draws alternating) and `DeckShuffle` (summon then shuffle) asserting each animation runs, like the existing stories. Update the rules text in both `docs/HowToPlay.md` and `HowToPlayDialog`: `Đầu ván xào deck rồi tung đồng xu; người thắng chọn đi trước hoặc đi sau, rồi mỗi người rút 3 lá. Lượt đếm từ 1.`
- [ ] **Step 4: Run** `make test-web` and `make build-storybook` — PASS.
- [ ] **Step 5: Commit** `feat(ui): shuffle effect, staggered draws, setup log lines (RUL-008)`.

### Task 5: UI coin toss overlay and choice

**Files:**
- Create: `ui/src/utils/opening.ts` (+ `opening.test.ts`)
- Create: `ui/src/components/duel/CoinToss.tsx` (+ `CoinToss.stories.tsx`), export from `components/duel/index.ts`
- Modify: `ui/src/pages/DuelPage.tsx` (mount, `duelKeysEnabled` input), `ui/src/hooks/useDuelKeys.ts` (`openingOpen` in `duelKeysEnabled`, + test)
- Modify: `ui/src/theme/index.ts` (keyframe `coinFlip`)
- Modify: `ui/src/fixtures/scenarios.ts` (setup scenarios), `ui/src/pages/DuelPage.stories.tsx` (`Opening*` stories), `ui/src/utils/replay.test.ts`

**Interfaces:**
- Consumes: Task 4 types and copy.
- Produces:

```ts
export type Seat = "me" | "opponent";
export interface Opening { winner: Seat; order?: "first" | "second"; }
/** From the shown view + log: undefined when there is no coin_toss in the log. */
export function openingFrom(view: PlayerView, log: GameEvent[]): Opening | undefined;
export interface CoinTossProps {
  opening: Opening;
  /** True while view.phase === "setup" and the human holds the order:* legal actions. */
  canChoose: boolean;
  /** Snapshot taken mid-setup: skip the flip, open at the result/choice. */
  skipFlip: boolean;
  reducedMotion?: boolean;
  onChoose: (order: "first" | "second") => void;
  /** Called once the overlay has finished (after Claude's choice beat, or at once after the human chooses). */
  onDone: () => void;
}
```

`DuelPage` shows `CoinToss` while the opening is in progress: `openingFrom` is defined and either `view.phase === "setup"` or the `order` event arrived in a step applied during this page session (not in the first snapshot) and `onDone` has not fired. A first snapshot that already holds `order` never opens it. `onChoose` sends the legal action whose id is `order:${order}` (only if present in `legal`). `duelKeysEnabled` gets `openingOpen` and is false while it is open.

- [ ] **Step 1: Failing tests**: `opening.test.ts` (no coin_toss -> undefined; coin_toss player = you -> winner "me"; order event fills `order`); `CoinToss` / DuelPage vitest: "snapshot in setup opens at choice" (human winner, `skipFlip`, both buttons, Enter on `Đi sau` calls `onChoose("second")`), "held Enter sends once", "Claude deciding" shows `Claude đang chọn…` and no buttons, "Claude chose" shows `Claude chọn đi trước` then calls `onDone`, "closed when order is in the snapshot", Esc and outside click do nothing; `replay.test.ts` "order second step is replayed" (human `order:second` step whose entries include seat-1 draws ends applied after ticks, legal non-empty only for later human turn); `useDuelKeys` test: `openingOpen: true` disables keys.
- [ ] **Step 2: Run** `make test-web` — FAIL.
- [ ] **Step 3: Implement** `openingFrom`, `CoinToss` (Chakra overlay over the table; coin with faces `Bạn` / `Claude`, `coinFlip` keyframe landing on the winner's face; buttons in a `data-native-keys` bar; arrows move focus between them; one send guarded by a ref; reduced motion -> `fadeIn`, no flip), the `DuelPage` wiring and the `duelKeysEnabled` input. Stories: `CoinToss` `HumanWins`, `ClaudeDeciding`, `ClaudeChose`, `ReducedMotion`; `Pages/DuelPage` `OpeningHumanWins`, `OpeningClaudeWins`, `DragonEggFromDeck` (summon then shuffle).
- [ ] **Step 4: Run** `make test-web` and `make build-storybook` — PASS.
- [ ] **Step 5: Commit** `feat(ui): coin toss overlay and first/second choice (RUL-008)`.

### Task 6: Agent strategy and project docs

**Files:**
- Modify: `agent/strategy.md`, `docs/TECHNICAL_OVERVIEW.md`, `CLAUDE.md`, `TODO.md`

- [ ] **Step 1: Edit.** `strategy.md` one bullet: `**Tung đồng xu**: thắng xu thì chọn order:first hoặc order:second. Đi trước: summon trước nhưng lượt 1 không rút, không Battle. Đi sau: thêm 1 lá và được tấn công trước.` `TECHNICAL_OVERVIEW.md`: phase list starts with `setup`; events `shuffle`, `coin_toss`, `order`; action `order:first|second`. `CLAUDE.md`: in Layout's engine line mention `setup`; in the `summon_card` bullet add "a deck take emits `shuffle` after `summon`"; a short **Setup** paragraph (toss winner = old first player of a seed; turn 0; only `order:*` legal; `enginetest.Start` for tests). `TODO.md`: `RUL-008` done entry following the file's format.
- [ ] **Step 2: Verify** `go test ./cmd/... ./internal/... -race` and `make test-web` still PASS; `git diff --stat` shows no `agent/lessons.md` change.
- [ ] **Step 3: Commit** `docs: setup phase, coin toss and shuffle events (RUL-008)`.
