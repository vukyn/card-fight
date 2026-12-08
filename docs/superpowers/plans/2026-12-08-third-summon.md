# Third Summon Window Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Count the turn player's summons, open a `third_summon` window for the other player when the count first reaches 3, and ship Omen Comet (hand trap: sacrifice every monster) and Falling Stars (trap: destroy this turn's summons).

**Architecture:** A per-turn summon counter beside `specialSummons` marks a due window; `settle` / `stepCheckpoint` opens it once the chain, triggers and decisions are clear. The window reuses the RUL-030 public-facts rule and hand mark, starts a chain with the chosen hand card or trap, and applies engine-owned result keys (`sacrifice_board`, `summon_self`, `opp_token`, `destroy_summoned`) at resolution. Hooks stay read-only.

**Tech Stack:** Go 1.27.4 (engine, effects, cards, match), gopher-lua, React 19 + Chakra v3 UI.

**Spec:** `docs/superpowers/specs/2026-12-08-third-summon-design.md`

## Global Constraints

- Window name `third_summon`; trap trigger `opp_third_summon`; keyword label "Khi đối thủ Triệu hồi lá thứ 3", EN "On Opponent's Third Summon".
- Count only `p == g.current`; Normal Summon + every `noteSpecialSummon` unit counts 1; due the first time the count reaches >= 3 in a turn, once per turn; reset in the Draw phase.
- Window opens on public facts only: a firable `opp_third_summon` trap, or a non-empty hand and an unused `handTrapUsed` mark. Private: the other seat sees `options: []`; a `hand:<idx>` answer is published as `hand`.
- Skip-only `third_summon` windows are auto-skipped by the server for both seats (`autoSkipLocked`), and by `enginetest` and the UI the same way as `chain`.
- `ctx.event` in the window: `{kind = "third_summon", count = n}`; the RUL-030 chain-window event gains `kind = "chain"`.
- Result keys valid only in a third-summon link (else a script error for that effect): `sacrifice_board`, `summon_self` (hand only), `opp_token` (hand only), `destroy_summoned` (trap only); applied in that order: `sacrifice_board`, `summon_self`, `opp_token`; `destroy_summoned` alone.
- `sacrifice_board`: owner's field then opponent's, slot order, `sacrificeUnit` + `sacrificeToGraveyard` (Xuống mộ raised, no Bị phá, no Bất tử, tokens and created cards vanish, equips to graveyard, foreign unit to its owner's graveyard); stop on game over.
- `summon_self`: from the owner's graveyard to the owner's field, attack stance, first free slot. `opp_token`: one token on the opponent's field, attack stance, first free slot, `noteSpecialSummon(owner)`. Both skip silently when no slot / card gone.
- `destroy_summoned`: every unit the turn player controls with `SummonedTurn == g.turn`, through the effect-destroy path (Bị phá, wards, immunity; Bất tử does not save).
- Lua API v68 (`docs/lua-api.md` header, `internal/effects/sandbox.go` changelog paragraph).
- Cards: Omen Comet `omen_comet` MYT 111 epic 6/2 `special_only: true` trigger `from_hand`; Falling Stars `falling_stars` MYT 112 rare trap `opp_third_summon`; token `star_shard_token` Star Shard / Mảnh Sao 6/2. Texts verbatim from the spec. Normal + foil (cards), normal + fullart (token).
- Never `go test ./...`; gates: `go test ./cmd/... ./internal/... -race`, `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint .` (2 known errors: CardArt.tsx, ShopPage.tsx), `npx vitest run --project unit`, `--project storybook`.
- Agent-text golden only with the owner's approval; stage explicit paths; never touch `agent/lessons*`.

## Review Focus

1. A 3rd summon during an attack step (a kill-trigger token): the answer must route to the third-summon window, not `answerTrap` (`decision.go` `pendingAttack` branch) — test in Task 1.
2. A batch crossing 3 (2 → 5 tokens) and a 4th summon later in the turn: exactly one window per turn — test in Task 1.
3. Omen Comet's own summon and token (the non-turn player's) never add to the count and never reopen the window; the token fires the turn player's `opp_special_summon` reactions — test in Task 1 / Task 3.
4. A skip-only window (no hand, mark used, no trap) never waits for a human or the agent — test in Task 1 (`autoSkipLocked`).
5. The hand index of an Omen Comet answer never reaches a public event or MCP history — test in Task 1 (`publicAnswer`).

---

### Task 1: Engine — summon count, the `third_summon` window, result application

**Files:**
- Create: `internal/engine/third_summon.go`, `internal/engine/third_summon_test.go`
- Modify: `internal/engine/game.go` (fields), `internal/engine/phase.go` (`drawPhase` reset), `internal/engine/special_summon.go` (`noteSpecialSummon`), `internal/engine/actions.go` (Normal Summon landing), `internal/engine/steps.go` (`settle` / `stepCheckpoint`), `internal/engine/decision.go` (routing before `pendingAttack`, `publicAnswer`), `internal/engine/chain.go` (shared hand-option listing with an event, link resolution for the new kind), `internal/engine/types.go` (`TriggerOppThirdSummon`, `ThirdSummonWindow`), `internal/engine/effects.go` (result type, interface methods), `internal/engine/enginetest/enginetest.go` (auto-skip), `internal/match/follow_up.go` (auto-skip)

**Interfaces:**
- Produces: `TriggerOppThirdSummon = "opp_third_summon"`; `ThirdSummonWindow = "third_summon"`; `type ThirdSummonResult struct { SacrificeBoard, SummonSelf, DestroySummoned bool; OppToken string }`; on the effects interface (beside the hand-trap methods): `CanTriggerThirdSummon(api EffectAPI, owner int, c Card, ev LinkInfo) bool` and `OnTriggerThirdSummon(api EffectAPI, owner int, c Card, ev LinkInfo) (ThirdSummonResult, error)`, used for both hand cards and traps; `LinkInfo` gains `Kind string` (`"chain"` in the RUL-030 window, `"third_summon"` here) and `Count int`. `Game.SummonCount(p int) int` for tests and views.
- Consumes: `handTrapUsed`, `handWindow`, `noteSpecialSummon`, `sacrificeUnit`, `sacrificeToGraveyard`, `destroyByEffect` (or the existing effect-destroy helper), `placeEffectUnit`, `startChain`, `toGraveyard`.

- [ ] **Step 1: Write failing tests** in `third_summon_test.go` with a fake effects implementation:
  - `TestThirdSummonCountsEveryUnit`: Normal Summon + 2 tokens → `SummonCount(current) == 3`; a summon by the non-turn player does not count; Draw phase resets to 0.
  - `TestThirdSummonWindowOpensOnceForBatch`: 2 summons, then a 3-token batch → one `third_summon` decision for the non-turn player; skip; a 6th summon opens nothing.
  - `TestThirdSummonWindowWaitsForChain`: 3rd summon inside a resolving chain → the window opens only after the chain is empty.
  - `TestThirdSummonWindowDuringAttack`: a kill-trigger token as the 3rd summon during an attack → the decision's `Window == "third_summon"` and answering `skip` closes it without touching `pendingAttack`.
  - `TestThirdSummonPublicFacts`: non-empty hand with no firable card and unused mark → window opens with only `skip`, `Private: true`; the other seat's view shows `options: []`; mark used + no trap → no window.
  - `TestThirdSummonHandAnswer`: `hand:<idx>` → card to graveyard, `hand_trap` event, mark set, `publicAnswer` reads `hand`; result `{SacrificeBoard, SummonSelf, OppToken:"x_token"}` → both fields empty except the card on its owner's field (attack) and the token on the opponent's; equips in graveyards, tokens gone, Xuống mộ raised, no `destroy` events; the turn player's count unchanged.
  - `TestThirdSummonTrapDestroysThisTurnsSummons`: a set trap (set an earlier turn) answers with `DestroySummoned` → units with `SummonedTurn == turn` the turn player controls are destroyed (Bất tử does not save), older units stay.
  - `TestThirdSummonKeysRefusedElsewhere`: the same keys from a chain-window hand link are rejected (effect error, nothing applied).
- [ ] **Step 2: Run** `go test ./internal/engine -run ThirdSummon` — expect FAIL (undefined).
- [ ] **Step 3: Implement** the counter and due flag (`summons [2]int`, `thirdSummonDue`, `thirdSummonDone bool`), the count hook in `noteSpecialSummon` and at the Normal Summon landing, the opening in `settle` / `stepCheckpoint` (only when chain empty, `g.decision == nil`, no queued triggers, game not over; clears `thirdSummonDue`), options and answer in `third_summon.go`, routing by `Window` before the `pendingAttack` branch, the link kind and its result application, `publicAnswer`, and auto-skip for `ThirdSummonWindow` in `enginetest` and `internal/match/follow_up.go`.
- [ ] **Step 4: Run** `go test ./internal/engine ./internal/match -race` — expect PASS, existing chain / hand-trap tests unchanged.
- [ ] **Step 5: Commit** `feat(engine): third-summon window and board sacrifice (EFX-078, EFX-079)` with the explicit paths above.

### Task 2: Effects, card loader and keyword — `opp_third_summon`, `ctx.event.kind`, result keys (Lua API v68)

**Files:**
- Modify: `internal/effects/effects.go` (trigger→hook map, trap gate, the two new methods, `kind` / `count` in `ctx.event` for both windows), `internal/effects/sandbox.go` (result parser `thirdSummonResult(v, hand bool)`, v68 changelog paragraph), `internal/cards/cards.go` (trigger constant mirror, `Triggers`, trap allow-list), `internal/cards/keywords.go` (+ `keywords_test.go` pins), `internal/server/keywords_test.go` if it pins counts
- Test: `internal/effects/v68_api_test.go`, `internal/cards/opp_third_summon_test.go`

**Interfaces:**
- Consumes: Task 1's `ThirdSummonResult`, `CanTriggerThirdSummon`, `OnTriggerThirdSummon`, `LinkInfo.Kind/Count`.
- Produces: Lua result keys `sacrifice_board`, `summon_self`, `opp_token`, `destroy_summoned`; a trap card with trigger `opp_third_summon` loads.

- [ ] **Step 1: Failing tests:**
  - effects: a `from_hand` script returning `{sacrifice_board=true, summon_self=true, opp_token="t_token"}` in a third-summon link parses to `ThirdSummonResult{true,true,false,"t_token"}`; an unknown token id, `destroy_summoned` from a hand card, or `summon_self` from a trap is a script error; `ctx.event.kind` reads `"third_summon"` here and `"chain"` in the RUL-030 window; `count` reads the turn player's count.
  - cards: a trap with `opp_third_summon` loads; a monster with it fails; keyword `opp_third_summon` is in the catalogue with the labels from Global Constraints (update pins: live count +1).
- [ ] **Step 2: Run** `go test ./internal/effects ./internal/cards -run 'V68|ThirdSummon|Keyword'` — expect FAIL.
- [ ] **Step 3: Implement** the registrations, the parser and the event fields; header line `docs/lua-api.md` is Task 4's, the `sandbox.go` paragraph is this task's.
- [ ] **Step 4: Run** `go test ./internal/effects ./internal/cards ./internal/server -race` — PASS.
- [ ] **Step 5: Commit** `feat(effects): opp_third_summon trigger and result keys (Lua API v68)`.

### Task 3: Cards — Omen Comet, Falling Stars, Star Shard token

**Files:**
- Modify: `data/cards/myt.yaml` (two cards after `scales_of_fate`, token under `tokens:`), pins in `internal/cards` (`TestShippedDataLoads` pool count, faction / price / keyword pins), `docs/factions/shared.md` (`make faction-docs`)
- Create: `data/cards/effects/omen_comet.lua`, `data/cards/effects/falling_stars.lua`, `data/cards/art/{omen_comet,falling_stars,star_shard_token}.md` + `.webp` when the owner's images arrive (`cwebp -q 88 -crop 0 0 896 1040` for 896×1200, `-crop 0 0 864 1000` for 864×1152)
- Test: `internal/effects/third_summon_cards_test.go`

- [ ] **Step 1: Failing test** (real scripts through the effects runner + engine): opponent's turn, 3 summons → Omen Comet in hand answers; both fields emptied, Omen Comet on its owner's field 6/2 attack, `star_shard_token` 6/2 on the opponent's, hand mark spent; Omen Comet's gate is closed in a RUL-030 chain window (`kind == "chain"`). Falling Stars set an earlier turn → destroys only this turn's summons.
- [ ] **Step 2: Run** `go test ./internal/effects -run ThirdSummonCards` — FAIL.
- [ ] **Step 3: Add** card data (texts verbatim from the spec), scripts (gate `return ctx.event.kind == "third_summon"`), art records in the existing format; update pins; `make faction-docs`; agent-text golden only if the owner approved.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` and `gofmt -l internal cmd` — PASS / empty.
- [ ] **Step 5: Commit** `feat(cards): Omen Comet, Falling Stars and Star Shard (CRD-028)`.

### Task 4: UI, docs, agent prompt, records

**Files:**
- Modify: `ui/src/utils/autoSkip.ts` (+ test), `ui/src/components/duel/DecisionDialog.tsx` (title for `third_summon`, hand options shown as in `chain`), `ui/src/pages/DuelPage.tsx` if it switches on window names, `ui/src/fixtures/keywords.ts`, `ui/src/theme/index.ts` (colour), `ui/src/components/help/HowToPlayDialog.tsx` + stories chip list, `ui/src/utils/describeEvent.ts` if it names windows
- Docs: `docs/HowToPlay.md`, `docs/mechanics.md` (window section, count, result keys), `docs/lua-api.md` (v68 header, event kind, result keys), `docs/TECHNICAL_OVERVIEW.md`, `data/cards/GLOSSARY.md`, `internal/agent/claude.md.tmpl` (+ its prompt test), `internal/mcpserver/tools.go` description if it lists windows, `docs/card-design.md` register, `docs/decisions.md` (`EFX-078`, `EFX-079` records), `TODO.md` (close both, index rows), `CLAUDE.md` hidden-information bullet (third-summon window joins the chain-window rule)

- [ ] **Step 1: Failing tests:** `autoSkip.test.ts` treats a skip-only `third_summon` window like `chain`; a `DecisionDialog` story for the window (title, hand + trap + skip options); HowToPlay chip list includes the new keyword.
- [ ] **Step 2: Run** `npx vitest run --project unit` / `--project storybook` — FAIL.
- [ ] **Step 3: Implement** UI and write the docs; TODO audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md` reports 0 errors.
- [ ] **Step 4: Run** every gate in Global Constraints; kill ports 6006/6007 after storybook.
- [ ] **Step 5: Commit** `docs: third-summon window, Omen Comet and Falling Stars (EFX-078, EFX-079)` plus the UI commit.
