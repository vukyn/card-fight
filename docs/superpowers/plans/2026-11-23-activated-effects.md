# Activated effects — Mỗi lượt and Dưới mộ (`EFX-005`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add player-activated effects. **Mỗi lượt** activates from the field and **Dưới mộ** from the graveyard, each once per turn, in the owner's Main phases. This is done through a new `activate` legal action and a Lua hook `on_activate`, plus a graveyard viewer in the UI.

**Architecture:**
- The triggers `per_turn` / `from_graveyard` map to the hook `on_activate`.
- The engine lists `activate:*` actions, tracks per-turn use, and calls `Effects.OnActivate`.
- Live keywords feed the agent and the UI.
- The UI adds "Kích hoạt" to the field menu and a `GraveyardDialog` (`G` key or a click on a discard pile).

**Tech Stack:** Go 1.27.4 + gopher-lua, React 19 + Chakra UI v3 + Storybook/vitest.

**Spec:** `docs/superpowers/specs/2026-11-23-activated-effects-design.md`

## Global Constraints

- **When:** only in the activating player's own Main 1 / Main 2, while no decision is open or queued. Never in Draw, Battle or End, and never on the opponent's turn.
- **Mỗi lượt** (`per_turn`): a field monster whose card has trigger `per_turn`, once per turn. A monster summoned this turn may activate. Stance and attacks do not matter. `Unit.Activated bool` (`json:"activated,omitempty"`) is reset at its owner's turn start, with `Attacked`.
- **Dưới mộ** (`from_graveyard`): a graveyard card whose card has trigger `from_graveyard`, once per turn per graveyard index. It **stays in the graveyard**. The per-player used-index set is reset at that player's turn start.
- Activation does not use the summon, and has no cost. Tokens never activate.
- **Action ids:**
  - `activate:field:<slot>` (`FieldIdx` = slot);
  - `activate:grave:<idx>` (new `Action.GraveIdx int` `json:"grave_idx"`, -1 when unused);
  - type `ActActivate = "activate"`;
  - listed after summons and stance changes: field slots ascending, then graveyard indices ascending.
- **Apply order:**
  1. mark used;
  2. emit `activate` (`EvActivate = "activate"`; Player owner, Card, Slot for field, `Detail` `"grave:<idx>"` for the graveyard);
  3. emit `effect` (`Detail` `per_turn` / `from_graveyard`);
  4. call `Effects.OnActivate(api, owner, card)` (the api knows the source slot, -1 for the graveyard);
  5. then the existing `hand_empty` check, the decision opening and the End-phase logic.
- **Lua:** `on_activate(ctx)` may `draw`, `summon_token` and `offer`. `ctx.add_atk` is allowed there only for `per_turn` (source on the field); for `from_graveyard` it is a script error. `on_kill`'s rules are unchanged.
- **Keywords:**
  - `per_turn` "Mỗi lượt", colour `keyword.per_turn` (teal), explain "Khi quái này ở trên field, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2.";
  - `from_graveyard` "Dưới mộ", colour `keyword.from_graveyard` (indigo), explain "Khi lá này nằm trong mộ, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2. Lá vẫn nằm lại trong mộ.";
  - both live, the 8th and 9th.
- No shipped card uses them; tests use fixture cards.
- The UI never evaluates rules: it lights only `legal` actions. Never run `go test ./...`. gofmt must be clean. Stage explicit paths. Never touch `agent/lessons.md`. Rules text uses "quái", "người sở hữu", "đối phương", "kích hoạt", and both guides say the same.

## Review Focus

1. **The same card in the graveyard twice** (two copies): each activates once per turn independently. Test in Task 1.
2. **A Mỗi lượt monster that leaves the field and is summoned again in the same turn:** a new unit, so it may activate again. Documented and tested in Task 1 (`TestResummonedUnitMayActivate`).
3. **Activation that queues a decision during Main:** the decision opens, then the player keeps their Main phase. Test in Task 1.
4. **Graveyard dialog open while Claude's replay or a decision arrives:** it closes or stays harmless, and the duel keys come back on close. Test in Task 4.

---

### Task 1: Engine, Lua, data

**Files:**
- `internal/cards/cards.go` (`TriggerPerTurn = "per_turn"`, `TriggerFromGraveyard = "from_graveyard"`)
- `internal/engine/types.go` (`Unit.Activated`, `EvActivate`)
- `internal/engine/actions.go` (`ActActivate`, `Action.GraveIdx`, listing, apply)
- `internal/engine/phase.go` (resets at turn start)
- `internal/engine/effects.go` (`OnActivate`, `hookActivate`, the `add_atk` and `offer` permissions)
- `internal/effects/effects.go` (+ ctx: `on_activate`, the trigger→hook map)
- every fake `Effects`
- Tests: `internal/engine/activate_test.go` (new), `internal/effects/effects_test.go`, `internal/cards/cards_test.go`

**Interfaces:**
- Produces:
  - `engine.Effects.OnActivate(api EffectAPI, owner PlayerID, card Card)`;
  - `ActActivate`, `Action.GraveIdx`;
  - `Unit.Activated`;
  - `EvActivate`;
  - `cards.TriggerPerTurn` / `cards.TriggerFromGraveyard`;
  - every new `Action` sets `GraveIdx: -1` (`newAction` does).

- [ ] **Step 1: Write failing tests**
  - `TestActivateFieldOncePerTurn`: listed in Main 1, applied, then not listed again this turn. Listed again next own turn.
  - `TestActivateGraveStays`: after `activate:grave:0`, the card is still at discard index 0, and it is not listed again this turn.
  - `TestTwoGraveCopiesIndependent`.
  - `TestActivateTiming`: none listed in Battle, in End, on the opponent's turn, or with a decision open.
  - `TestSummonedThisTurnMayActivate`.
  - `TestResummonedUnitMayActivate`.
  - `TestActivateEventOrder`: `activate` → `effect` (`Detail` `per_turn`) → the hook's events.
  - `TestActivateOfferOpensDecision`: the decision opens, and after the answer the actor still has Main actions.
  - `TestTokenNeverActivates`.
  - Lua tests:
    - `add_atk` in `on_activate` for `per_turn` works;
    - `add_atk` for `from_graveyard` is a script error;
    - a trigger `per_turn` card without `on_activate` is a load error.
- [ ] **Step 2:** The tests fail.
- [ ] **Step 3:** Implement. Free and other action ids stay byte-identical; check the existing order tests.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` passes and gofmt is clean.
- [ ] **Step 5:** Commit `feat: activated effects (Mỗi lượt, Dưới mộ) in the engine`.

### Task 2: Keywords and agent

**Files:** `internal/cards/keywords.go` (+ test), the server keyword test, `internal/agent/claude.md.tmpl` (+ `workdir_test.go`), `agent/strategy.md`, `internal/mcpserver/tools.go` (`play`), `internal/chat/prompt.go` (label `activate`).

**Interfaces:** Produces the two live keywords, 8th and 9th, with the exact copy.

- [ ] **Step 1: Write failing tests**
  - 9 live keywords, the last two exact.
  - The endpoint returns 9.
  - The prompt contains both labels, both action id forms and the timing.
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement. Update the tests that pin seven keywords.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat: Mỗi lượt and Dưới mộ keywords for the UI and the agent`.

### Task 3: UI field activation and log

**Files:**
- `ui/src/types/game.ts` (`Action.type` `"activate"`, `grave_idx`, `Unit.activated?`)
- `ui/src/utils/cursor.ts` (+ test: a field unit with a legal `activate:field` is a cursor stop, and its menu includes it)
- `ui/src/utils/actionLabel.ts` ("Kích hoạt")
- `ui/src/utils/describeEvent.ts` (+ test: "<who> kích hoạt <card>")
- `ui/src/theme/index.ts` (`keyword.per_turn`, `keyword.from_graveyard`)
- UI keyword fixtures
- `ui/src/pages/DuelPage.stories.tsx`

**Interfaces:** Consumes `activate:field:<slot>` from `legal` and the `activate` event.

- [ ] **Step 1: Write failing tests**
  - The cursor and menu unit tests.
  - The log line.
  - Story `Pages/DuelPage/ActivateFromField`: the menu has "Kích hoạt", Enter sends `activate:field:1` once, and a held Enter sends nothing extra.
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** All UI gates pass.
- [ ] **Step 5:** Commit `feat(ui): activate a field monster's effect`.

### Task 4: Graveyard viewer, guide, docs

**Files:**
- `ui/src/components/duel/GraveyardDialog.tsx` + stories (new)
- `ui/src/hooks/useDuelKeys.ts` (+ test: `G`)
- `ui/src/pages/DuelPage.tsx` (open on `G` or a pile click; duel keys off while open; send `activate:grave:<idx>`)
- `ui/src/components/board/PileZone.tsx` (clickable discard)
- `HowToPlayDialog` + stories, `docs/HowToPlay.md`, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md`

**Interfaces:**
- `GraveyardDialog({ open, owner: "me" | "opponent", cards: Card[], legal: Action[], keywords?, onActivate(id), onClose })`:
  - a list of the cards, oldest first, each with `RulesText`;
  - a card whose `activate:grave:<idx>` is in `legal` is lit, with a "Kích hoạt" button;
  - the arrows move, Enter activates a lit card, Esc closes;
  - the opponent's graveyard is read-only.

- [ ] **Step 1: Write failing tests**
  - `useDuelKeys` maps `G` once while held.
  - Stories `Duel/GraveyardDialog`:
    - `Mine` (one lit card: Enter calls `onActivate("activate:grave:1")`);
    - `Opponent` (no button);
    - `Empty` ("Mộ trống").
  - Story `Pages/DuelPage/ActivateFromGraveyard`: `G` opens, Enter activates and sends once, and Esc gives the keyboard back to the table.
  - Story `Pages/DuelPage/GraveyardClickOpponent`: a click opens Claude's graveyard read-only.
  - Help: nine keywords exactly, plus the activated-effects rules.
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement:
  - The guide (both copies, same words): when activation is possible, once per turn, a Dưới mộ card stays, `G` / a click opens the graveyard.
  - `CLAUDE.md`: `on_activate`, the actions, the state, the event, the `add_atk` and `offer` permissions, and `G` in the keyboard model.
  - `docs/TECHNICAL_OVERVIEW.md`.
  - `TODO.md`: `EFX-005` done (dated 2026-11-23, spec + plan, no card uses it yet).
- [ ] **Step 4:** Full gates:
  - `go test ./cmd/... ./internal/... -race`; gofmt;
  - `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`;
  - `make build`.
- [ ] **Step 5:** Commit `feat(ui): graveyard viewer and the activated-effects guide`, then `docs: activated effects (EFX-005)`.
