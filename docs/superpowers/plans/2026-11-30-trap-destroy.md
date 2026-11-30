# Traps that destroy a monster (EFX-064) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A trap trigger on an own monster's battle destroy, trap results that destroy a monster by effect, `flying` on the attack-trap event, and the card Lời Hẹn Ước.

**Architecture:** A third trap window modelled on `openSummonWindow` / `answerSummonTrap` (`internal/engine/summon_trap.go`), opened at the end of a battle's `values` step before the destroyed monster's queued triggers drain; the fired trap is link 1 of a chain; destroys go through `destroyByEffect`.

**Tech Stack:** Go engine, gopher-lua sandbox, YAML cards, React 19 + Chakra v3 UI.

**Spec:** `docs/superpowers/specs/2026-11-30-trap-destroy-design.md`

## Global Constraints

- Lua API v38. Trigger id `ally_battle_destroyed`, label "Khi quái của bạn bị phá trong chiến đấu", EN "When Your Monster Is Destroyed in Battle", colour token `keyword.ally_battle_destroyed` (trap tone family).
- Window: private, `window: "trap"`, options `trap:<zone>` + `skip` "Bỏ qua"; decider = the destroyed monster's owner; either seat's turn.
- Opens only when: the battle really destroyed that side's monster (no Bất tử save), the killer is the same `*Unit` in its slot, the game is not over. A tie opens nothing.
- Order: after battle damage and after the destroyed monster reached the graveyard, **before** its Bị phá / Xuống mộ (and before the attacker's Tiêu diệt, `after_attack`, Thu hồi).
- Results: `ally_battle_destroyed` takes only `{destroy = "killer"}` or `{}`; `attacked` gains `destroy = "attacker"`, alone or with `cancel`; invalid with non-empty `redirect`, non-zero `attacker_atk` or `target_def`. Invalid = logged, counts as `{}`, trap still spent.
- Destroys use `destroyByEffect` (Arcane Ward keeps the unit, `ward` event; Bất tử never saves); only if the target is still the same `*Unit` and the game is not over.
- Card `promise` (Promise / Lời Hẹn Ước), MYT no 10, trap, rare, `lac_hong`, no limit, printings normal + foil + fullart, no image yet.
- No hidden-information leak: a face-down trap's id/name reaches the other seat only when it fires.
- Never `go test ./...`; `go test ./cmd/... ./internal/... -race`; gofmt empty. Stage explicit paths; never commit `.superpowers/` or `agent/lessons.md`; trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. The attacker's own monster dies in its own turn (attack into a stronger attack-stance unit): the attacker's owner gets the window, and after a `skip` the turn goes on normally (Battle phase actions still legal).
2. The trap destroys the killer, whose own Bị phá / Xuống mộ then run, and the original destroyed monster's Bị phá / Xuống mộ still run after — nothing runs twice or is lost.
3. An `opp_effect` trap (Sealing Rune) answering the fired Lời Hẹn Ước: Sealing Rune only answers monsters, so no window; but a chain window must still work if a future trap answers traps — keep the link generic.
4. Arcane Ward on the killer: `ward` event, killer stays, trap still spent.
5. A lethal battle (damage ended the game): no window.

---

### Task 1: Engine window and destroy results

**Files:** `internal/engine/types.go` (trigger const, `TrapResult.DestroyAttacker`, `AttackSide.Flying`), new `internal/engine/battle_destroy_trap.go`, `internal/engine/battle.go` (hook the window), `internal/engine/trap.go` (`destroy = attacker`), effects interfaces in `internal/engine/effects.go`; test `internal/engine/battle_destroy_trap_test.go`.

**Interfaces (produces):** `TriggerAllyBattleDestroyed`; optional interface `BattleDestroyTrapEffects{ CanTriggerBattleDestroyed(api, owner, card, info) bool; OnTriggerBattleDestroyed(api, owner, card, info) BattleDestroyResult }` with `BattleDestroyInfo{Destroyed, Killer AttackSide}` and `BattleDestroyResult{DestroyKiller bool}` (names may differ; state them in the report); `TrapResult.DestroyAttacker bool`; `AttackSide.Flying bool`.

- [ ] Failing tests: `TestBattleDestroyWindowOpensForDefenderOwner`, `TestBattleDestroyWindowOpensInOwnTurnForDeadAttacker`, `TestBattleDestroyNoWindowOnTie`, `TestBattleDestroyNoWindowOnUndyingSave`, `TestBattleDestroyNoWindowOnLethalDamage`, `TestBattleDestroyNoWindowInSetTurn`, `TestBattleDestroyTrapRunsBeforeBiPha` (event order: destroy, trap, effect, killer destroy..., then the victim's Bị phá effect), `TestBattleDestroyKillerByEffect`, `TestBattleDestroyKillerWarded`, `TestBattleDestroySkipContinuesTurn`, `TestBattleDestroyWindowPrivate` (other seat sees blank card, no options), `TestTrapDestroyAttacker` (alone: no battle, attacker destroyed), `TestTrapDestroyAttackerWithCancel`, `TestTrapDestroyAttackerInvalidCombos`, `TestAttackSideFlying`.
- [ ] Run — FAIL; implement; `go test ./internal/engine/ -race` PASS; gofmt.
- [ ] Commit `feat(engine): trap window on an own monster's battle destroy; destroy results (EFX-064)`.

### Task 2: Cards loader, keyword, Lua v38

**Files:** `internal/cards/cards.go` (trigger allowed on traps), `internal/cards/keywords.go` + `data/cards/GLOSSARY.md`, UI theme token for the keyword colour (`ui/src/theme*`, wherever `keyword.opp_summon` lives), `internal/effects/{effects.go,sandbox.go}` (hooks for the new trigger, `ctx.event.destroyed` / `killer`, result parsing, `flying` on `ctx.event.attacker`, `destroy = "attacker"`, v38 comment block); tests `internal/cards/*_test.go`, `internal/effects/v38_api_test.go`.

- [ ] Failing tests: `TestAllyBattleDestroyedTrapOnly` (load error on monster/spell), `TestAllyBattleDestroyedKeyword`, `TestBattleDestroyedEventFields`, `TestBattleDestroyedResult` (`destroy = "killer"` ok; anything else `{}`), `TestAttackedDestroyAttackerResult` (ok alone / with cancel; invalid combos `{}`), `TestAttackerFlyingInEvent`, read-only hooks raise acting calls.
- [ ] Run — FAIL; implement; `go test ./internal/cards/ ./internal/effects/ -race` PASS.
- [ ] Commit `feat(effects): Lua API v38 ally_battle_destroyed traps, destroy results (EFX-064)`.

### Task 3: Lời Hẹn Ước, agent, MCP

**Files:** `data/cards/myt.yaml` (no 10), `data/cards/effects/promise.lua`, `internal/effects/promise_test.go`, `internal/mcpserver/promise_test.go`, `internal/agent/claude.md.tmpl` + `TestPromptBattleDestroyTrap`, `internal/mcpserver/tools.go` play description, pool pins, `make faction-docs` (`docs/factions/lac_hong.md`: drop Promise from the planned list), agent golden only if a test requires it (say so).

- [ ] Failing tests: `TestPromiseTextMatchesData`, `TestPromiseDestroysKiller`, `TestPromiseInOwnTurn`, `TestPromiseWardedKiller`, `TestPromiseWindowNoLeakToAgent` (mcpserver: agent's set Promise not named to the human; human's set Promise not named to the agent before it fires), `TestPromptBattleDestroyTrap`.
- [ ] Run — FAIL; implement; full Go suite PASS.
- [ ] Commit `feat(cards): Promise / Lời Hẹn Ước (EFX-064)`.

### Task 4: UI

**Files:** `DecisionDialog` (title "Phản hồi quái bị phá" for trigger `ally_battle_destroyed`, naming destroyed monster and killer from the step's events), the waiting hint (no card name), `describeEvent` if any new line is needed, keyword chip list story; stories `Duel/DecisionDialog` `BattleDestroyWindow`.

- [ ] Vitest first (red), then implement; tsc, eslint (2 known errors only), vitest unit + storybook; kill 6006/6007.
- [ ] Commit `feat(ui): battle-destroy trap window (EFX-064)`.

### Task 5: Docs

CLAUDE.md (v38 API bullet, keyword count 27, a **Battle-destroy traps and Lời Hẹn Ước** section with guards), `docs/HowToPlay.md` + `HowToPlayDialog` (same wording), `docs/TECHNICAL_OVERVIEW.md`, `docs/decisions.md` (`EFX-064` record with owner answers), `TODO.md` (close `EFX-064`; note in `docs/factions/fairytale.md` and `tay_du.md` that Táo Độc / Thiên La are now buildable on their faction items), `docs/card-design.md` register. TODO audit 0 errors; `make build`.
- [ ] Commit `docs: EFX-064 battle-destroy traps and Lời Hẹn Ước`.
