# Trap aftermath (`EFX-070`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Traps can place a token, lock the attacker, summon a monster and move the attack onto it, or put a summoned monster to sleep, through new `on_trigger` result keys; four cards use them.

**Architecture:** New fields on `engine.TrapResult` / a new `SummonTrapResult` action, applied by `answerTrap` / `resumeSummon` after the trap leaves its zone; the Lua result parsers accept the keys (API v47). The hooks stay read-only.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML card data, React/Chakra UI (theme token only).

**Spec:** `docs/superpowers/specs/2026-11-30-trap-aftermath-design.md`

## Global Constraints

- Lua API version becomes **v47** (planned as v45; renumbered at the rebase onto EFX-062 v45 and EFX-065 v46); the `sandbox.go` version comment and the `CLAUDE.md` "Narrow API (v47)" line say so.
- Lock through the locked unit's owner's next turn: `AttackLockTurn = g.turn + 2`, for both the attacker lock and `sleep`. Spell `lock_attack` stays `turn + 1`.
- New result keys: `token = "<token id>"`, `lock_attacker = true`, `summon = { id = "<card id>" }` (attacked traps); `summoned = "sleep"` (opp_summon traps).
- Invalid combinations make the whole result `{}` (logged), Lua side and engine guard both: `lock_attacker` with `attacker` or `destroy`; `summon` with `cancel`, non-empty `redirect`, `attacker`, `destroy` or `ward`.
- Every `choice_options`-style engine option carries `label` and `label_en` (`AGT-016`). Source step: `hand` "Từ tay" / "From hand", `deck` "Từ deck" / "From deck", private.
- Card ids / numbers: `spider_web` MYT 44, `brick_house_pig` MYT 45, `brick_wall` MYT 46, `cursed_spindle` MYT 47 (planned as 39-42; renumbered at the rebase, main took 39-43). Faction `fairy_tale` "Cổ Tích" / "Fairy Tale".
- Images already converted: `data/cards/images/{spider_web,brick_house_pig,brick_wall,cursed_spindle}.webp` (from `cwebp -q 88 -crop 0 0 896 1040`); printings `normal` + `foil`, traps also `fullart`.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd` empty, `cd ui && npx tsc -b && npx eslint .` (2 known errors: CardArt.tsx, ShopPage.tsx), `npx vitest run --project unit`, `make build`.
- Never `git add -A`; stage explicit paths. Commit trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never touch `agent/lessons.md`.
- The agent reads English only: prompt lines English; `TestAgentFacingTextHasNoVietnamese` must pass.

## Review Focus

1. Brick Wall with the Pig in both hand and deck: the source step is private (the opponent's view shows `options: []`). Test in Task 1.
2. Brick Wall when no Pig or no free slot is left at resolve: the attack resumes unchanged. Test in Task 1.
3. Spider Web cancelling an extra attack: the extra attack is spent and the lock holds through turn T+2. Test in Task 1.
4. A negated aftermath trap applies nothing (token, lock, summon, sleep). Test in Task 1.
5. 72 Transformations with a full field: cancel happens, the token placement drops. Test in Task 3.

---

### Task 1: Engine results

**Files:**
- Modify: `internal/engine/effects.go` (`TrapResult`, `SummonTrap*` consts, `HasCard`), `internal/engine/trap.go`, `internal/engine/summon_trap.go`, `internal/engine/placement.go` (only if the summon reuses it)
- Test: `internal/engine/trap_aftermath_test.go`

**Interfaces:**
- Produces: `TrapResult.Token string`, `TrapResult.LockAttacker bool`, `TrapResult.Summon string` (card id, "" = none), `const SummonTrapSleep = "sleep"`; `effectAPI.HasCard` answers true/false also when `a.hook == hookTrapGate` (owner's own zone).

- [ ] **Step 1: Write failing tests** with a fake `TrapEffects` / `SummonTrapEffects` (existing pattern in `redirect_test.go`, `summon_trap_test.go`):
  - `TestTrapTokenPlacedAfterCancel`: result `{Cancel, Token: "<declared token id>"}`; after the answer the owner gets the placement decision (window `place`), the token lands; attack cancelled.
  - `TestTrapTokenDropsOnFullField`.
  - `TestTrapLockAttackerThroughNextTurn`: attack in turn T, `{Cancel, LockAttacker}`; `lock` event; attacker has no attack in T+2, attacks again in T+4.
  - `TestTrapLockAttackerOnExtraAttack` (Review Focus 3).
  - `TestTrapLockInvalidWithRecallOrDestroy`: whole result ignored.
  - `TestTrapSummonRedirectsFromHand`, `TestTrapSummonFromDeckShuffles`, `TestTrapSummonDirectAttackBecomesBattle`.
  - `TestTrapSummonSourceStepPrivate` (Review Focus 1): copies in hand and deck; the attacker's `View` has the decision with `options: []`.
  - `TestTrapSummonNothingLeftResumes` (Review Focus 2): no copy / full field at resolve → attack resolves against the original target.
  - `TestTrapSummonInvalidCombos`.
  - `TestSummonTrapSleep`: summoned unit to defense (`change_stance` `detail` `effect`), locked through T+2, its Khi được Triệu hồi thường still runs.
  - `TestNegatedAftermathAppliesNothing` (Review Focus 4): a chain trap negating the trap link.
  - `TestHasCardInTrapGate`.
- [ ] **Step 2: Run** `go test ./internal/engine -run 'TestTrap(Token|Lock|Summon)|TestSummonTrapSleep|TestNegatedAftermath|TestHasCardInTrapGate'` — FAIL.
- [ ] **Step 3: Implement.** In `answerTrap`'s step after the link: Thu hồi / draw as today; then cancel; then `LockAttacker` (helper `lockUnit(p, slot, untilTurn)` shared with `LockAttack`'s event); then summon (pause `pendingAttack`, open the private source step when both zones hold a copy, then the placement steps, then `retarget` onto the landed unit and `resumeAttack`; model on `openRedirect` / `answerRedirect`; a new window name for the source step); `Token` is queued as a placement for the owner (`queuePlacement`, the token card from the effects layer — add what the effects layer must hand over, e.g. `TrapResult.TokenCard Card`, filled by the runner). Engine guards for the invalid combos next to the existing ones. `resumeSummon`: `SummonTrapSleep` → stance defense + lock.
- [ ] **Step 4: Run** the tests — PASS; then `go test ./internal/engine -race`.
- [ ] **Step 5: Commit** `feat(engine): trap results that act after firing (EFX-070)`.

### Task 2: Sandbox v47

**Files:**
- Modify: `internal/effects/effects.go` (result parsers, `OnTrigger` / `OnTriggerSummon`), `internal/effects/sandbox.go` (v47 comment, `has_card` in `can_trigger`)
- Test: `internal/effects/v47_api_test.go`

**Interfaces:**
- Consumes: Task 1 fields.
- Produces: Lua `on_trigger` returns `token`, `lock_attacker`, `summon = {id}`; `summoned = "sleep"`; `ctx.has_card` in `can_trigger`.

- [ ] **Step 1: Failing tests**: `TestOnTriggerToken` (known token ok; unknown id, non-string → `{}`), `TestOnTriggerLockAttacker` (true ok; non-true or with `attacker` / `destroy` → `{}`), `TestOnTriggerSummon` (known monster ok; token id, unknown id, missing `id`, extra key, with `cancel` / `redirect` / `attacker` / `destroy` / `ward` → `{}`), `TestOnTriggerSummonSleep`, `TestHasCardInCanTrigger` (answers; still raises/false in other non-private hooks).
- [ ] **Step 2: Run** `go test ./internal/effects -run 'TestOnTrigger(Token|LockAttacker|Summon)|TestHasCardInCanTrigger'` — FAIL.
- [ ] **Step 3: Implement** in the parsers next to `cancel` / `attacker` handling; update the `sandbox.go` version history comment (v47).
- [ ] **Step 4: Run** `go test ./internal/effects -race` — PASS.
- [ ] **Step 5: Commit** `feat(effects): Lua API v45 trap aftermath keys (EFX-070)`.

### Task 3: Faction and cards

**Files:**
- Modify: `internal/engine/types.go` (`Factions` + `fairy_tale`), `data/cards/myt.yaml`, `data/cards/effects/seventy_two_transformations.lua`, `ui/src/theme/index.ts` (`faction.fairy_tale`), `ui/src/fixtures/factions.ts`, `docs/factions/fairytale.md` + `docs/factions/tay_du.md` (`make faction-docs`; "needs" columns)
- Create: `data/cards/effects/{spider_web,brick_wall,cursed_spindle}.lua`. The art records `data/cards/art/{spider_web,brick_house_pig,brick_wall,cursed_spindle}.md` and the images are already committed; update `data/cards/art/seventy_two_transformations.md` only if its text section quotes the effect
- Test: `internal/effects/trap_aftermath_cards_test.go`, `internal/mcpserver/trap_aftermath_test.go`

- [ ] **Step 1: Failing tests**: `TestSeventyTwoTokenOnlyForSunWukong`, `TestSeventyTwoFullFieldStillCancels` (Review Focus 5), `TestSpiderWebCancelsAndLocks`, `TestBrickWallGate` (no pig / no slot → no window), `TestBrickWallSummonsAndRedirects`, `TestCursedSpindleSleeps`, `TestFairyTaleFaction`; MCP `TestBrickWallSourceStepNoLeakToAgent`.
- [ ] **Step 2: Run** them — FAIL.
- [ ] **Step 3: Implement** data (texts VN + `text_en` per GLOSSARY), scripts, faction, theme, art records, `make faction-docs`.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` and `cd ui && npx tsc -b && npx vitest run --project unit` — PASS.
- [ ] **Step 5: Commit** `feat(cards): Spider Web, Brick Wall, Cursed Spindle, Brick House Pig (EFX-070)`.

### Task 4: Agent, rules text, docs

**Files:**
- Modify: `internal/agent/claude.md.tmpl` (+ `TestPromptTraps` assertions), `docs/HowToPlay.md`, the `HowToPlayDialog` traps section, `CLAUDE.md` (API v47 bullet, card mentions), `docs/decisions.md` (record `EFX-070` at the top), `TODO.md` (close `EFX-070`; `CRD-011` / `CRD-013` / `CRD-016` lines), `docs/card-design.md` (mechanic register), `docs/TECHNICAL_OVERVIEW.md` if it lists API versions

- [ ] **Step 1:** Add the prompt lines and their `TestPromptTraps` asserts; run `go test ./internal/agent -run TestPrompt` — FAIL then PASS after the edit.
- [ ] **Step 2:** Docs edits; `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` → 0 errors.
- [ ] **Step 3:** Full gates (Global Constraints).
- [ ] **Step 4: Commit** `docs: trap aftermath (EFX-070)`.
