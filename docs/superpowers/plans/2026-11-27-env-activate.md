# Activated environments + Goblin Village (EFX-044) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An environment can carry a once-per-turn `per_turn` ability (`activate:env`), and Goblin Village ships using it.

**Architecture:** Loader lets an environment carry a `per_turn` effect; the engine lists `activate:env` like `activate:field` (`internal/engine/actions.go`) and runs `on_activate` with no source unit; the sandbox widens `destroy_spell` to a `per_turn` choice (API v17); the UI adds an env-zone menu.

**Tech Stack:** Go 1.27.4, gopher-lua; React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-11-27-env-activate-design.md`

## Global Constraints

- Only trigger `per_turn` on an environment; `environment` / `environment.atk` optional when effects exist, else the old rule.
- `activate:env`: owner only, own Main 1/2, no decision open or queued, loaded script, not used this turn, gate open. Mark reset at owner's turn start and whenever the env zone changes card or empties.
- Events `activate` (`zone: "env"`) then `effect` (`detail` `per_turn`). `ctx.trigger == "per_turn"`, slot -1, no source unit.
- Lua API **v17**: `destroy_spell` also allowed in `on_choice` of a `per_turn` decision; the engine enforces it too.
- View: `SideView.env_activated` (omitempty).
- Card `goblin_village`: no 35, name `Goblin Village`, `name_vi` `Làng Goblin`, `type: spell`, `spell: environment`, `rarity: epic`, `faction: goblin`, no `environment.atk`, effects `per_turn` text `Chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ.`, script `goblin_village.lua`, printings `normal`, `foil`, no image.
- Card behaviour as spec goal 5 (public first step, Goblin Queen's private summon steps excluding King/Queen, destroy branch: sacrifice own Goblin then destroy an opponent spell).
- Rules text in `docs/HowToPlay.md` and `HowToPlayDialog` (same wording).
- Go tests `go test ./cmd/... ./internal/...` (never `./...`); UI `make test-web`, `make build-storybook`.
- Stage explicit paths only; never commit `agent/lessons.md`, `.superpowers/`, `ui/node_modules`.

## Review Focus

1. Environment replaced or destroyed after use: the new environment can be activated the same turn; a destroyed one is no longer listed — Task 1 test.
2. The opponent's environment is never activatable by you; yours not on the opponent's turn — Task 1 test.
3. Unit-only API calls from an env `on_activate` fail cleanly (script error, nothing changes), no nil-unit panic — Task 2 test.
4. Goblin Village's private summon step opens with no Goblin in hand (only `Bỏ qua`), and the opponent's view of it carries no options — Task 2 test (mcpserver no-leak).
5. Destroy branch cannot pick your own spell or a token to sacrifice — Task 2 test.

---

### Task 1: Loader + engine `activate:env`

**Files:** `internal/cards/cards.go` (env effects rule), `internal/engine/{actions.go,field_spells.go,phase.go or wherever turn-start resets marks,view.go,types.go,effects.go}`. Tests: `internal/cards/spell_test.go`, new `internal/engine/env_activate_test.go`.

**Interfaces:** Produces action id `activate:env`; `SideView.EnvActivated bool` (`json:"env_activated,omitempty"`); effect call `Effects.OnActivate(api, owner, envCard, "per_turn")` with `effectAPI{slot: -1, unit: nil, trigger: TriggerPerTurn, hook: hookActivate}`; the activation gate through the existing `ActivationGate` with the env card.

- [ ] Failing tests: loader (env with `per_turn` effect and no atk loads; env with any other trigger refused; env with no effects and no atk refused); engine `TestEnvActivateListedOnce`, `TestEnvActivateResetsAtTurnStart`, `TestEnvActivateNotForOpponentOrOffTurn`, `TestEnvActivateNewEnvSameTurn`, `TestEnvActivateGoneWhenDestroyed`, `TestEnvActivateGate`, `TestEnvActivateEvents`, `TestEnvActivatedInView`.
- [ ] RED → implement → `go test ./cmd/... ./internal/...` green, gofmt clean.
- [ ] Commit `feat(engine): activate an environment once per turn (EFX-044)`.

### Task 2: Sandbox v17 + Goblin Village

**Files:** `internal/effects/sandbox.go` (v17 comment; `destroy_spell` guard), `internal/engine/effects.go` (`DestroySpell` engine guard), `data/cards/basic.yaml` (card after `knights_shield`), `data/cards/effects/goblin_village.lua`, tests in `internal/effects` (`goblin_village_test.go`, destroy_spell guard tests in `spell_api_test.go`), `internal/mcpserver` no-leak test, pool/faction pins → 35.

**Interfaces:** Consumes Task 1's `activate:env`.

- [ ] Failing tests: `TestDestroySpellInPerTurnChoice`, `TestDestroySpellStillRaisesElsewhere`, `TestEnvActivateUnitCallsFail` (Review Focus 3), `TestGoblinVillage*` (gate cases, summon branch incl. no-Goblin-in-hand and King/Queen excluded, destroy branch incl. own spell / token never offered, re-check drops), `TestGoblinVillagePrivateStepNoLeak`, `TestGoblinVillageTextMatchesData`.
- [ ] RED → implement → full Go suite green.
- [ ] Commit `feat(cards): Goblin Village, destroy_spell in a per_turn choice (Lua API v17, EFX-044)`.

### Task 3: UI, prompt, docs

**Files:** `ui/src/types/game.ts` (`env_activated?`), the duel cursor/menu code that builds zone menus (env zone stop + "Kích hoạt" when `activate:env` is in `legal`; dim when `env_activated`), story `Pages/DuelPage` or `Duel/DuelTable` `EnvironmentActivate`, `describeEvent` (log line for `activate` with `zone: env`), `internal/agent/claude.md.tmpl` + prompt test, `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` + `docs/decisions.md`.

- [ ] Failing story/vitest first → implement → `make test-web`, `make build-storybook`, full Go suite green; TODO awk check prints nothing.
- [ ] Commit `feat(ui): activate your environment, rules text, close EFX-044`.
