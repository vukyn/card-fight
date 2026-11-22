# Slime's choice effect and pending decisions (`EFX-002`, slice 2) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** When Slime is destroyed, its owner may summon a "Slime con" token (ATK 1 / DEF 1) into an empty slot in a chosen stance. The decision is taken through a new engine "pending decision" state that either seat answers, the human through a dialog and the agent through MCP.

**Architecture:**
- **Task 1:** the engine gains a pending-decision queue, `Actor()`, public `view.decision`, `choose:*` actions, `decision` events and token cards, all driven by a fake `Effects` in tests.
- **Task 2:** the Lua API v2 (`offer`, `free_slots`, `summon_token`, and the hooks `choice_options` / `on_choice`), `slime.lua`, waking the agent through `match`/MCP, and the agent prompt.
- **Task 3:** the UI decision dialog, the status line, the log lines, docs and TODO.

**Tech Stack:** Go 1.27 + gopher-lua v1.1.2; React 19 + Chakra v3; Storybook 10; Vitest.

**Spec:** `docs/superpowers/specs/2026-11-22-slime-choice-effect-design.md`. Read it whole, including "My calls after the builder check".

## Global Constraints

- **Worktree and commits:**
  - work in `/Users/vuky10/vukyn/repo/pet-platform/card-fight-slime-effect`, branch `feat/slime-effect`;
  - never commit to `main`, and never push during a task;
  - commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  - stage explicit paths; never commit `agent/lessons.md`;
  - never run the real `claude` CLI;
  - the worktree has no `ui/node_modules` yet: run `cd ui && npm ci` once before any UI gate.
- **`card-fight/CLAUDE.md` invariants stay:** loopback, the Host allowlist, the agent sandbox (`BuildArgs` unchanged), hidden information (`TestNoLeakAcrossTools` green), the deterministic shuffle, file permissions. The Lua sandbox stays as is: a fresh state per call, the same removals, the 50 ms deadline, and the owner's threat model.
- **The effect text** is exactly `Khi bị phá: có thể triệu hồi 1 Slime con (ATK 1 / DEF 1) vào ô trống, tư thế tùy chọn.`
- **The token:** id `slime_token`, name `Slime con`, ATK 1, DEF 1, `Card.Token = true`, no text, and never handled by `Effects`.
  - A destroyed token leaves the field and **does not go to the discard**; the `destroy` event is still emitted with `token: true`.
  - A token summoned by an effect does **not** use up the turn's summon, and it **cannot attack or change stance in the turn it appears**: set `Attacked` and `StanceChanged` to true at summon. The default `SummonedCanAttack` is true, so `SummonedTurn` alone is not enough.
- **The decision flow:**
  - offers are queued FIFO while hooks run and are opened only after the triggering action finishes resolving, inside `Apply` and before it returns;
  - an offer whose options come back empty, or that comes up after game over, is dropped;
  - while a decision is open, only the decider has legal actions (`choose:<id>`), everyone else has none, and phases do not advance;
  - game over clears the queue.
- **Option rules:**
  - ids match `^[a-z0-9_:-]{1,32}$`, are unique, and there are at most 16 options;
  - labels are 1–60 characters;
  - an invalid option list is treated as a script error, and the offer is dropped.
- **Decisions are public.** `view.decision` is identical for both seats, and the `decision` events are never filtered.
- **Copy:**
  - Vietnamese copy, English identifiers;
  - option labels as `slime.lua` writes them: `Tấn công, ô N`, `Phòng thủ, ô N`, `Bỏ qua`;
  - the status line `Claude đang quyết định hiệu ứng <tên lá>…`;
  - the log lines `Hiệu ứng <tên lá>: chờ <tên người chơi> quyết định`, `<tên người chơi> chọn: <label>` and `<tên lá> biến mất`.
- **Gates for every task:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## Review Focus

1. **The turn player can still act, or the match stalls, while a decision is open**: for example `end_turn` slips through, the phase advances, or the decider gets no legal actions. Task 1 tests:
   - `TestDecisionBlocksTurnPlayer`;
   - `TestDecisionOnlyDeciderActs`;
   - `TestEndTurnRefusedDuringDecision`.
2. **The agent never wakes for its own decision during the human's turn, or busy-loops while the human decides during the agent's turn.** Task 2 tests:
   - `TestWaitForTurnWakesDecider`;
   - `TestAgentWaitsWhileHumanDecides`: the agent's `play` is refused, and `wait_for_my_turn` returns `still_waiting` until the human answers.
3. **The token re-triggers Slime, or lands in the discard.** Task 1 tests: `TestTokenVanishesOnDestroy` and `TestTokenNeverHandled`.
4. **The dialog shows before the replay has shown the Slime dying, or Esc silently declines.** Task 3 stories: `DecisionWaitsForReplay` and `DecisionEscDoesNothing`.
5. **A reload or reconnect mid-decision loses the dialog or the "Claude đang quyết định" line.** Task 3 story `DecisionRestoredFromView`: the dialog and the line are rendered from `view.decision` alone, with an empty log.

---

### Task 1: Engine — pending decisions, actor, tokens

**Files:**
- Modify:
  - `internal/engine/effects.go` (API growth, `effectAPI` source context);
  - `internal/engine/types.go` (`Card.Token`, `ActChoose`, `EvDecision`, `ChoiceOption`, `Decision`);
  - `internal/engine/game.go` (queue and open decision fields, `Actor()`);
  - `internal/engine/actions.go` (`LegalActions` / `Apply` for decisions; opening after each action);
  - `internal/engine/battle.go` (a token vanishes);
  - `internal/engine/view.go` (`Actor`, `Decision`; `StripPrinting` also strips `Decision.Card`).
- Create: `internal/engine/decision.go` (+ `decision_test.go`).
- Update the existing fake effects in engine tests to the grown interfaces.

**Interfaces:**
- Produces:
  ```go
  type ChoiceOption struct{ ID string `json:"id"`; Label string `json:"label"` }
  type Decision struct {
      Decider PlayerID       `json:"decider"`
      Card    Card           `json:"card"`
      Options []ChoiceOption `json:"options"`
  }
  // EffectAPI gains:
  Offer()                                   // only valid inside OnDestroyed; queues {owner, card}; elsewhere a no-op returning nothing
  FreeSlots(p PlayerID) []int
  SummonToken(p PlayerID, slot int, stance Stance, c Card) error // checks slot empty, stance, 0–99 stats, ID suffix "_token", name 1–30; sets Token, Attacked, StanceChanged, SummonedTurn; emits EvSummon with Slot
  // Effects gains:
  ChoiceOptions(api EffectAPI, owner PlayerID, card Card) []ChoiceOption
  OnChoice(api EffectAPI, owner PlayerID, card Card, id string)
  func (g *Game) Actor() PlayerID
  // Card gains Token bool `json:"token,omitempty"`
  const ActChoose ActionType = "choose"      // id "choose:<option id>"
  const EvDecision EventType = "decision"    // Detail "open" on open, "<option id>" on answer; Player = decider; Card = source
  // PlayerView gains Actor PlayerID `json:"actor"` and Decision *Decision `json:"decision,omitempty"`
  ```
  - The engine validates options (Global Constraints) before opening, and `Apply` rejects an id not in the open decision.

- [ ] **Step 1: Write the failing tests** (`decision_test.go`). Use a fake `Effects` whose `slime` card offers on destroy, returns `attack:<slot>`, `defense:<slot>` and `skip` options for the owner's free slots, and summons a `slime_token` on choice.
  - `TestDecisionOpensAfterAttackResolves`: the human's Slime is destroyed by the agent seat's attack, damage is already applied, `view.decision.decider == human`, and the event order is `destroy`, `damage`, `decision(open)`.
  - `TestDecisionBlocksTurnPlayer`: the turn player's `LegalActions` are empty and `Apply(turnPlayer, "end_turn")` errors.
  - `TestDecisionOnlyDeciderActs`: the decider's legal actions are exactly `choose:attack:N`, `choose:defense:N` per free slot, plus `choose:skip`.
  - `TestEndTurnRefusedDuringDecision`, and the phase is unchanged.
  - `TestChooseSummonsToken`: right slot, stance and stats, with `Token` set; afterwards `Actor()` returns the turn player and the turn player's legal actions are back.
  - `TestChooseSkip`.
  - `TestNoFreeSlotNoDecision`.
  - `TestTieTwoSlimesQueueInOrder`: defender's offer first; if the first answer fills the last slot, the second offer is dropped.
  - `TestTokenVanishesOnDestroy`: not in the discard, and the `destroy` event has `token`.
  - `TestTokenNeverHandled`.
  - `TestTokenCannotActTheTurnItAppears`, but can on its owner's next turn.
  - `TestGameOverClearsOffers`.
  - `TestInvalidOptionsDropOffer`: duplicate ids, a bad id character, 17 options, an empty label.
  - `TestDecisionPublicInBothViews`.
  - `TestActorIsCurrentWithoutDecision`.
- [ ] **Step 2:** Run `make test` and confirm it fails; write the failures down. Implement. Run `make test` and confirm it passes; `-race` passes; every existing engine test stays green.
- [ ] **Step 3: Commit** `feat(engine): pending decisions, actor and token cards (EFX-002)`.

### Task 2: Lua API v2, Slime script, agent wiring

**Files:**
- Modify:
  - `internal/effects/effects.go`, `internal/effects/sandbox.go` (+ tests and testdata): the new hooks, the ctx functions, and load checks for hook pairs;
  - `internal/match/match.go` (+ test): `WaitForTurn` / `infoLocked` use `Actor()`; `TurnInfo` gains `Decision *engine.Decision`;
  - `internal/mcpserver/tools.go` (+ test): `decision` in `wait_for_my_turn` / `get_state` / `legal_actions` results, stripped of printing;
  - `internal/agent/claude.md.tmpl` (+ test);
  - `data/cards/basic.yaml` (the Slime `effect`);
  - `CLAUDE.md`: the Lua sandbox "Narrow API" lists v2, and the hidden-information section notes that decisions are public.
- Create: `data/cards/effects/slime.lua`, exactly as in the spec.

**Interfaces:**
- Consumes: the Task 1 engine API.
- Produces:
  - Lua hooks `on_destroyed(ctx)`, `choice_options(ctx)` (returns an array of `{id, label}`) and `on_choice(ctx, id)`.
  - New `ctx` functions:
    - `ctx.offer()`, a script error outside `on_destroyed`;
    - `ctx.free_slots(player)`, which returns a Lua array of 0-based slot numbers;
    - `ctx.summon_token(player, slot, stance, {id, name, atk, def})`, where an engine error becomes a script error.
  - A load error when exactly one of `choice_options` / `on_choice` is defined.
  - A script error or deadline in `choice_options` drops the offer; in `on_choice`, the decision closes with no effect.
- **The agent prompt bullet (Vietnamese)** says:
  - some effects ask for a decision: you get `your_turn` with only `choose:*` actions, even during the opponent's turn, and you pick one with `play`;
  - if `view.decision` exists and you are not the decider, call `wait_for_my_turn` and do not end your turn;
  - Slime con cannot attack in the turn it appears.

- [ ] **Step 1: Write the failing tests.**
  - `effects`:
    - `TestSlimeOffersAndSummons`, with the real `slime.lua` and real data, attack and defense;
    - `TestSlimeSkip`;
    - `TestSlimeNoSlotNoDecision`;
    - `TestOfferOutsideOnDestroyedErrors`;
    - `TestChoiceHooksMustPair`;
    - `TestChoiceOptionsErrorDropsOffer`;
    - `TestOnChoiceErrorClosesDecision`;
    - `TestSummonTokenArgsValidated`;
    - `TestSlimeTextMatchesBehaviour` (the anti-drift guard);
    - `TestSlimeReplayDeterministic`, where the same seed and actions, including choices, give an identical log.
  - `match`: `TestWaitForTurnWakesDecider` (Review Focus 2) and `TestAgentWaitsWhileHumanDecides`.
  - `mcpserver`:
    - `TestDecisionInToolResults`;
    - `TestPlayChooseOverMCP`;
    - `TestNoLeakAcrossTools` stays green, and a new `TestDecisionNoHandLeak` checks that the human's hand names never appear in any MCP result while a decision is open.
  - `agent`: `TestPromptExplainsDecisions`.
- [ ] **Step 2:** Run `make test` and confirm it fails; write the failures down. Implement. Run `make test` and confirm it passes; `-race` passes.
- [ ] **Step 3: Commit** `feat(effects): Slime offers a token summon through a pending decision (EFX-002)`.

### Task 3: UI dialog, status line, log, docs, TODO

**Files:**
- Modify:
  - `ui/src/types/game.ts`: `Card.token?`, `PlayerView.actor`, `PlayerView.decision?`, `Decision`, `ChoiceOption`;
  - `ui/src/utils/describeEvent.ts` (+ test);
  - `ui/src/pages/DuelPage.tsx` and/or `ui/src/components/duel/DuelTable.tsx`: show the dialog and the status line; who may act comes from `view.actor`;
  - `ui/src/hooks/useDuelKeys.ts`: disabled while the dialog is open;
  - fixtures and stories;
  - `docs/HowToPlay.md`, `docs/TECHNICAL_OVERVIEW.md`;
  - `CLAUDE.md`: the keyboard model gains a decision dialog line;
  - `TODO.md`: `EFX-002` notes that choices shipped.
- Create: `ui/src/components/duel/DecisionDialog.tsx` (+ stories).

**Interfaces:**
- Consumes: `view.decision {decider, card, options}`, `view.actor`, `legal` holding `choose:*`, and the `decision` events (`detail` `"open"` or the option id).
- Produces:
  - `DecisionDialog({ decision, catalog, onChoose(id) })`:
    - it shows the source card at `detail` size with its effect text, and one button per option `label`;
    - arrows move between buttons, Enter picks, Esc does nothing;
    - it opens only when `view.decision.decider === view.you` **and** the replay is idle;
    - `onChoose` sends the legal action `choose:<id>`.
  - **The status line** `Claude đang quyết định hiệu ứng <tên lá>…` shows when `view.decision.decider !== view.you`.
  - **`describeEvent`:**
    - `decision` with `open` → `Hiệu ứng <card.name>: chờ <player name> quyết định`;
    - `decision` with any other detail → `<player name> chọn: <label>`, with the label found from `view.decision` or the last open event's options, else the raw id;
    - `destroy` with `card.token` → `<card.name> biến mất`.

- [ ] **Step 1: Write the failing tests:** the `describeEvent` cases above, and `useDuelKeys` `disabled while a decision dialog is open`.
- [ ] **Step 2:** Run `npm test` and confirm it fails; implement; confirm it passes.
- [ ] **Step 3: Stories (`play` asserts):**
  - `DecisionDialog`:
    - `SlimeOptions`, with 5 options (2 free slots × 2 stances, plus skip);
    - `EnterPicks`;
    - `DecisionEscDoesNothing`.
  - `DuelPage`:
    - `DecisionWaitsForReplay`;
    - `OpponentDeciding`, showing the status line with no dialog;
    - `DecisionRestoredFromView` (Review Focus 5).
  - `DuelTable`: `TokenOnBoard`, an art-less `Slime con`.
- [ ] **Step 4:** Docs and TODO. All gates green; the TODO awk check prints nothing.
- [ ] **Step 5: Commit** `feat(ui): decision dialog for card effects (EFX-002)`.
