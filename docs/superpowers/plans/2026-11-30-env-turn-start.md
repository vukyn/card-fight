# Environment turn-start effects Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** environments may carry `turn_start` and a new `opp_turn_start` trigger; ship Flaming Mountains.

**Architecture:** `turnStart` (`internal/engine/phase.go`) raises, after the current player's monster links, a link for
the current player's environment (`turn_start`) and one for the opponent's (`opp_turn_start`); the runner calls
`on_opp_turn_start` with Đầu lượt's ctx (`hookTurnStart`, trigger `opp_turn_start`).

**Tech Stack:** Go, gopher-lua, React (theme token only).

**Spec:** `docs/superpowers/specs/2026-11-30-env-turn-start-design.md`

## Global Constraints

- Trigger id `opp_turn_start`, label "Đầu lượt của đối thủ", EN "Start of Opponent's Turn", colour `keyword.opp_turn_start`.
- Lua API v44. Card `flaming_mountains`, MYT no 38, epic, `tay_du`, `environment: {atk: 1, faction: tay_du}`.

## Review Focus

- The environment replaced or destroyed between raise and resolve: the link must not run (zone pointer check).
- A Đầu lượt monster's effect ending the game: the environment links must not run.
- `add_atk` / `add_def` / `add_counter(kind)` from an environment's `turn_start`: a refusal, never a silent no-op or panic.
- A damage ward on the player whose turn starts: `ward` event, no HP loss.
- `opp_turn_start` on a monster, spell or trap: load error.

---

### Task 1: card data and keyword
**Files:** `internal/cards/cards.go`, `internal/cards/keywords.go`, test `internal/cards/env_turn_start_test.go`.
- [ ] Test `TestEnvTurnStartLoads` (env with `turn_start` + `opp_turn_start` + `per_turn` loads; `HasTrigger` true for
      each), `TestOppTurnStartEnvOnly` (monster, instant, trap, equip with `opp_turn_start`: error), keyword live.
- [ ] Run, FAIL. Add `TriggerOppTurnStart` (cards + engine), env trigger set, keyword. Run, PASS. Commit.

### Task 2: engine
**Files:** `internal/engine/{types.go,effects.go,phase.go}`, test `internal/engine/env_turn_start_test.go`.
**Produces:** `OppTurnStartEffects{OnOppTurnStart(api EffectAPI, owner PlayerID, card Card)}`; env links reuse
`TurnStartEffects.OnTurnStart` for `turn_start`.
- [ ] Tests: order (monster, own env, opponent env; `effect` events carry `Zone` `env` and the trigger); opponent's env
      fires only at the opponent's turn start; env replaced before resolve does not run; game over stops; `AddATK`,
      `AddDEF`, `AddCounter` refuse with no unit in `hookTurnStart`.
- [ ] Run, FAIL. Implement. Run, PASS. Commit.

### Task 3: effects runner
**Files:** `internal/effects/{effects.go,sandbox.go}`, test `internal/effects/env_turn_start_test.go`.
- [ ] Tests: script with `on_opp_turn_start` loads only with the trigger; `ctx.trigger == "opp_turn_start"`;
      `damage`/`draw`/`heal` allowed, `offer`/`add_atk` raise.
- [ ] Run, FAIL. Implement (hook name, trigger map, `OnOppTurnStart`, v44 comment). PASS. Commit.

### Task 4: Flaming Mountains
**Files:** `data/cards/myt.yaml`, `data/cards/effects/flaming_mountains.lua`, `data/cards/art/flaming_mountains.md`,
test `internal/effects/flaming_mountains_test.go`; pool-count pins.
- [ ] Tests: data; at the opponent's turn start they lose 1 HP; not at the owner's; a ward stops it. FAIL, add, PASS.

### Task 5: UI, prompt, docs
- [ ] Theme token, `HowToPlay` (md + dialog), agent prompt test, CLAUDE.md, TODO/decisions, card-design register,
      `docs/factions/tay_du.md`. Full Go + UI suites. Commit.
