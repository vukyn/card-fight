# Thu hồi Random Hand Position Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Thu hồi puts the card at a random hand position, which only its owner learns (`EFX-021`). The UI flights land on hand indexes instead of the newest card copy (`WEB-017`).

**Architecture:** The engine inserts at `g.rng.IntN(len+1)` and records the index in an owner-only `hand_idx` on the `return` event. The UI computes arrival indexes from the step's draws and returns.

**Tech Stack:** Go 1.27.4 engine; React 19 + TypeScript UI (vitest).

**Spec:** `docs/superpowers/specs/2026-11-26-recall-random-position-design.md`

## Global Constraints

- Insert index `k = g.rng.IntN(len(g.hands[p])+1)`, drawn once per return, in `recall`.
- Event field `HandIdx *int` with `json:"hand_idx,omitempty"`, set only on `return`. `ViewEvents` clears it when `viewer != e.Player`.
- No new event type, no log line, no new action.
- The UI falls back to "end of hand" when `hand_idx` is missing.
- Go: `go test ./cmd/... ./internal/... -race` (never `./...`). `gofmt -l internal cmd` must be empty. A "context deadline exceeded" failure under load means rerun.
- UI: `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`.
- Never touch `agent/lessons.md`. Stage explicit paths only. Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. The opponent (agent MCP, human WS) never receives `hand_idx` for the other seat's return.
2. The same seed gives the same position, and positions other than the end actually occur.
3. A return into an empty hand gets `k = 0`.
4. A kill draw and a return in the same step: both flights land on the right cards.
5. Two copies of one card id arrive in one step and land on different hand cards.

---

### Task 1: Engine — random insert and owner-only `hand_idx`

**Files:** `internal/engine/battle.go` (`recall`), `internal/engine/types.go` (`Event`), `internal/engine/view.go` (`ViewEvents`, plus `cloneEvent` if it copies pointers); tests in `internal/engine/` (next to the existing recall tests; grep `EvReturn`) and `internal/mcpserver/` (one no-leak test).

- [ ] **Step 1: Failing tests:**
  - the returned card sits at `hand_idx`, and the rest keep their order;
  - over seeds, at least one return lands before the end;
  - the same seed and actions give the same index;
  - an empty hand gives index 0;
  - `ViewEvents(evts, owner)` keeps `hand_idx`, and `ViewEvents(evts, other)` drops it (check the JSON too);
  - MCP: a human return seen through the agent seat's results has no `hand_idx`.
- [ ] **Step 2: Implement.** Fix any existing tests that assumed "last card" (grep the recall and return tests).
- [ ] **Step 3: Run the full Go suite and gofmt.** Commit `feat(engine): Thu hồi returns to a random hand position (EFX-021)`.

### Task 2: UI — arrival indexes and flights (`WEB-017`)

**Files:** `ui/src/types` (the event type gets `hand_idx?: number`), `ui/src/utils/boardEffects.ts` (`return` effect `handIdx`, `handArrivals`, the `drawDelays` comment), `ui/src/components/duel/EffectsLayer.tsx` (`place`: aim at the arrival index), plus their unit tests. Add a story only if one already covers a Thu hồi return; then update its fixture with `hand_idx`.

- [ ] **Step 1: Failing unit tests:**
  - a return with `hand_idx: 0` while the hand holds 3 cards: the arrival index is 0;
  - a kill draw and then a return at `hand_idx` before the drawn card: the drawn card's index shifts by +1;
  - two copies of one id in one step: two different indexes;
  - no `hand_idx`: the arrival is at the end.
- [ ] **Step 2: Implement.** `EffectsLayer` aims each own-hand flight at its arrival index from `handArrivals`.
- [ ] **Step 3: Run the UI gates.** Commit `fix(ui): hand flights land on their hand index (EFX-021, WEB-017)`.

### Task 3: Docs and records

**Files:** `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `docs/HowToPlay.md`, `ui/src/components/help/HowToPlayDialog.tsx`, `internal/agent/claude.md.tmpl` (+ a `TestPrompt…` string check if one covers Thu hồi), `TODO.md`, `docs/decisions.md`.

- [ ] **Step 1: Edit**, as the spec's Docs section says.
- [ ] **Step 2: Check.** Run the writing-todo audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` (it must come back clean). Then run the Go and UI gates.
- [ ] **Step 3: Commit** `docs: Thu hồi random hand position (EFX-021, WEB-017)`.
