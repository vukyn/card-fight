# Defense battles, opening redraw, four-card hand Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** No HP damage from a battle won against a Defense monster (`RUL-026`), a 4-card opening hand (`RUL-028`) and a free, simultaneous, once-per-player opening redraw (`RUL-027`).

**Architecture:** `RUL-026` is one branch in `resolveBattle`. `RUL-028` is `DefaultRuleset.StartHand`. `RUL-027` adds an opening step inside `PhaseSetup` after `order`: both players hold legal `redraw` / `keep`, answers are recorded, and when both are in the engine resolves them first player first and starts turn 1; `Game.CanAct(p)` lets two seats act at once, and `match`, MCP and the UI follow it.

**Tech Stack:** Go 1.27.4, React 19 + Chakra v3, Storybook/vitest.

**Spec:** `docs/superpowers/specs/2026-12-01-opening-hand-design.md`

## Global Constraints

- Defense battle won: target destroyed, **no** `damage` to its owner; DEF higher: attacker's owner still loses `DEF − ATK`.
- `DefaultRuleset.StartHand` = 4.
- Opening actions: ids exactly `redraw` and `keep`, `ActionType` `opening`; events `opening_choice` {player} (no detail) and `redraw` {player} (no cards); resolution order the first player first; a redraw returns the whole hand to the deck, shuffles with `g.rng`, draws the same count.
- `func (g *Game) CanAct(p PlayerID) bool`; `Actor()` unchanged outside the opening step, inside it the first undecided player (first player first).
- View field `opening: {decided, opponent_decided}` (JSON keys exactly), omitted outside the step.
- Timeouts play `keep`: human `DecisionTimeout` (45 s), agent `-agent-turn-timeout` when set.
- UI copy: dialog title "Đổi bài đầu trận?", buttons "Giữ bài" / "Đổi bài", waiting hint "Claude đang cân nhắc đổi bài…", log "<who> đổi bài đầu trận".
- The agent reads English only (`TestAgentFacingTextHasNoVietnamese`). Never edit `agent/lessons.md`; the prompt states the new battle rule overrides older lessons.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd` empty, `cd ui && npx tsc -b && npx eslint .` (2 known errors CardArt.tsx, ShopPage.tsx), `npx vitest run --project unit`, `npx vitest run --project storybook` (kill ports 6006/6007 after), `make build`, TODO audit 0 errors.
- Agent golden `internal/cards/testdata/agent_text.golden.json` is not regenerated without the owner; report if it fails.
- Explicit `git add` paths; commit trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. Answers in either order resolve the same way (first player first): Task 3 test.
2. The other seat sees neither the redrawn cards nor the choice before both answered: Task 3 + Task 4 (MCP) tests.
3. Human timeout after the agent answered plays `keep` and starts turn 1: Task 4 test.
4. Redraw keeps card counts (hand and deck sizes unchanged): Task 3 test.
5. A WS reconnect mid-opening shows the dialog again: Task 5 story / reducer test.

---

### Task 1: `RUL-026` Defense battles deal no HP damage

**Files:** Modify `internal/engine/battle.go` (`resolveBattle`); tests that pin Defense-loss damage (grep `Defense`/`StanceDefense` with `hp` asserts in `internal/engine`, `internal/effects`, `internal/mcpserver`).

- [ ] **Step 1:** Write `TestDefenseLossDealsNoDamage` (attacker 5 vs DEF 3 in Defense: target destroyed, defender HP unchanged, no `damage` event) and `TestDefenseBounceStillHurtsAttacker` (ATK 2 vs DEF 4: attacker's owner −2) in `internal/engine/defense_battle_test.go`; run, first FAILS.
- [ ] **Step 2:** Skip `g.damage(opp, diff)` when the target is defending; keep everything else.
- [ ] **Step 3:** Fix every test that pinned the old damage (assert the new value, do not delete the test's other checks). Run the full Go gates.
- [ ] **Step 4:** Commit `feat(engine): no HP damage from a won Defense battle (RUL-026)`.

### Task 2: `RUL-028` four-card opening hand

**Files:** Modify `internal/engine/types.go` (`DefaultRuleset`); seeded tests across `internal/...`.

- [ ] **Step 1:** `TestDefaultStartHandIsFour` (after `enginetest.Start`, each hand has 4 before the first player's draw step — check the exact count against the Draw phase rules) — FAIL.
- [ ] **Step 2:** `StartHand: 4`.
- [ ] **Step 3:** Fix every failing seeded test: prefer pinning `StartHand: 3` in that test's Ruleset when the test is about something else and its seed choice relied on the old deal; pick a new seed when the test is about the deal. Full Go gates.
- [ ] **Step 4:** Commit `feat(engine): four-card opening hand (RUL-028)`.

### Task 3: `RUL-027` engine opening step

**Files:** Modify `internal/engine/game.go` (`chooseOrder`, `Actor`, new `CanAct`), `internal/engine/actions.go` (legal actions in the step, `Apply` seat check via `CanAct`), `internal/engine/view.go` (`opening`), `internal/engine/types.go` (event / action type consts); Test `internal/engine/opening_test.go`; `internal/engine/enginetest` (`Start` plays `order:first` then `keep` for both so existing tests start at turn 1 as before).

**Interfaces — Produces:** `ActionOpening ActionType = "opening"`; `EvOpeningChoice = "opening_choice"`, `EvRedraw = "redraw"`; `func (g *Game) CanAct(p PlayerID) bool`; `PlayerView.Opening *OpeningView` with `Decided bool \`json:"decided"\``, `OpponentDecided bool \`json:"opponent_decided"\``; `enginetest.Start` keeps both hands.

- [ ] **Step 1:** Tests: `TestOpeningBothKeepStartsTurnOne`, `TestOpeningRedrawKeepsCounts` (RF4), `TestOpeningResolvesFirstPlayerFirst` (answers second-then-first give the same hands as first-then-second; RF1), `TestOpeningChoiceHiddenUntilBoth` (other seat's view: `opponent_decided` true, no cards, `ViewEvents` hides the redraw `draw`s; RF2), `TestOpeningActionsOnlyOnce`, `TestCanActBothDuringOpening`, `TestOpeningReplayDeterministic` — FAIL.
- [ ] **Step 2:** Implement. Turn 1's `turn_start` and Draw phase move from `chooseOrder` to the step's resolution.
- [ ] **Step 3:** `go test ./internal/engine -race`, then the full Go gates (other packages use `enginetest.Start`).
- [ ] **Step 4:** Commit `feat(engine): simultaneous opening redraw (RUL-027)`.

### Task 4: `RUL-027` match, MCP and timeouts

**Files:** `internal/match/match.go` (waits and backlog use `CanAct`; decision timer arms for the human's opening choice and plays `keep`), `internal/match/agent_timeout.go` (the agent's opening choice is timed, expiry plays `keep`), `internal/server/ws.go` (`decision_deadline` while the human is undecided), `internal/mcpserver/tools.go` (`play` description: `redraw` / `keep`; `wait_for_my_turn` returns when the agent can act); tests in `internal/match/opening_test.go`, `internal/mcpserver/opening_test.go`, `internal/server` deadline test.

- [ ] **Step 1:** Tests: `TestHumanOpeningTimeoutKeeps` (RF3), `TestAgentOpeningTimeoutKeeps`, `TestAgentOpeningNoLimitArmsNothing`, `TestWaitForMyTurnWakesForOpening`, `TestOpeningNoLeakToAgent` (RF2), `TestStateOpeningDeadline` — FAIL.
- [ ] **Step 2:** Implement.
- [ ] **Step 3:** Full Go gates.
- [ ] **Step 4:** Commit `feat(match): opening redraw seats, timeouts and MCP (RUL-027)`.

### Task 5: `RUL-027` UI

**Files:** `ui/src/types/game.ts` (`opening`), new `ui/src/components/duel/OpeningDialog.tsx` + story, `ui/src/pages/DuelPage.tsx` (show it after `CoinToss` while `opening && !opening.decided` and `legal` has `keep`; hint while the human decided and Claude has not), `ui/src/utils/describeEvent.ts` (`redraw` line), stories `Duel/OpeningDialog` (`Default`, `Countdown`), `Pages/DuelPage` `OpeningRedraw` (incl. a reconnect snapshot mid-opening, RF5), vitest for `describeEvent`.

- [ ] **Step 1:** vitest `redraw` log case; stories — FAIL.
- [ ] **Step 2:** Implement (Chakra v3 per `docs/chakra-v3.md`; keyboard arrows + Enter as `DecisionDialog`; countdown from `decision_deadline`).
- [ ] **Step 3:** UI gates (tsc, eslint, vitest unit + storybook).
- [ ] **Step 4:** Commit `feat(ui): opening redraw dialog (RUL-027)`.

### Task 6: Prompt and docs

**Files:** `internal/agent/claude.md.tmpl` (+ `TestPrompt*` asserts: no damage from a won Defense battle, overrides older lessons; opening redraw, simultaneous, when a hand is a brick; 4 cards), `docs/HowToPlay.md` + `ui/src/components/help/HowToPlayDialog.tsx` (+ `ui/src/components/help/examples.ts` if it shows a Defense loss), `CLAUDE.md` (Match opening paragraph), `docs/decisions.md` (records `RUL-026`, `RUL-027`, `RUL-028` with the newest records, above `EFX-070`), `TODO.md` (close the three), `docs/card-design.md` (−DEF cards note), `docs/TECHNICAL_OVERVIEW.md` if it describes the opening.

- [ ] **Step 1:** Prompt asserts FAIL, edit, PASS.
- [ ] **Step 2:** Docs; TODO audit 0 errors.
- [ ] **Step 3:** All gates incl. `make build`.
- [ ] **Step 4:** Commit `docs: defense battles, opening redraw, four-card hand (RUL-026, RUL-027, RUL-028)`.
