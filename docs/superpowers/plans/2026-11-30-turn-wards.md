# Turn-wide wards (EFX-055 cards 3 and 4) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Per-side "no destroy" / "no damage" wards for the rest of the turn, set by a trap result; traps with the two triggers `attacked` + `opp_effect`; cards Guardian Veil and Warding Charm.

**Architecture:** Two turn-number flags on `Game` checked at the choke points (`battleDestroy`, `destroyByEffect`, `damage`); the ward is a field of the trap result applied when the trap link resolves.

**Tech Stack:** Go engine, gopher-lua, YAML cards, React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-11-30-turn-wards-design.md`

## Global Constraints

- Lua API v39.
- Ward active while `g.turn <= flag` (flag = the turn it fired; 0 = none); no reset step.
- Card 3 (`destroy`): battle destroys and `destroyByEffect` of the owner's units are stopped (event `ward` detail `"turn"`); battle HP damage still applies; Tự huỷ, sacrifice, return untouched; a stopped destroy is not a destroy (no Bị phá / Xuống mộ / Tiêu diệt / battle-destroy window).
- Card 4 (`damage`): every `damage` to the owner (battle, `ctx.damage`) is 0, event `ward` detail `"damage"` with `amount` prevented; HP costs untouched.
- Trap may list exactly `attacked` + `opp_effect` together; any other multi-trigger trap stays a load error.
- `ward` result: `attacked` (alone or with `attacker_atk`; invalid with `cancel`, `redirect`, `target_def`, `destroy`), `opp_effect` (alone or with `negate`). Invalid = logged, `{}`.
- Cards: BAS no 64 `guardian_veil` (Guardian Veil / Màn Chắn Thiêng), no 65 `warding_charm` (Warding Charm / Bùa Hộ Thân); trap, rare, no faction, no limit; normal + foil + fullart with `image: <id>.webp` (images already in `data/cards/images/`, art records in `data/cards/art/` already written); texts "Lượt này, quái của bạn không bị phá huỷ." / "Lượt này, bạn không nhận sát thương." with natural English twins; no `can_trigger`.
- Never `go test ./...`; `go test ./cmd/... ./internal/... -race`; gofmt. Stage explicit paths; never commit `.superpowers/`, `agent/lessons.md`; trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. Guardian Veil fired in the `attacked` window: the battle that triggered it is covered (monster stays, HP damage still applies).
2. Warding Charm fired against Battle Mage's activation (`opp_effect`): the 2 damage is prevented; a later direct attack the same turn is prevented too; next turn damage is normal.
3. A ward from the opponent's turn must not carry into the owner's next turn.
4. A Sealing Rune-like negate of the ward trap's link leaves no ward set.
5. Game-over paths: lethal damage while the damage ward is active cannot end the game.

---

### Task 1: Engine wards

**Files:** `internal/engine/types.go` (`TrapResult.Ward`, the opp_effect result type's ward field, `SideView.Wards`), `internal/engine/game.go` or a new `internal/engine/wards.go`, `battle.go` (`battleDestroy`), `field_spells.go` (`destroyByEffect`), the damage function, `trap.go` / `chain.go` (apply on resolve); test `internal/engine/wards_test.go`.

- [ ] Failing tests: `TestWardDestroyStopsBattleDestroy`, `TestWardDestroyStopsEffectDestroy`, `TestWardDestroyKeepsBattleDamage`, `TestWardDestroyNoBiPhaNoKillNoWindow`, `TestWardDestroyIgnoresSelfDestructAndSacrifice`, `TestWardDamageStopsBattleAndEffectDamage`, `TestWardDamageKeepsHPCosts`, `TestWardDamagePreventsLethal`, `TestWardLastsOnlyThisTurn` (real end_turn), `TestWardFromAttackedWindowCoversThatBattle`, `TestWardFromOppEffectWindow`, `TestNegatedWardTrapSetsNothing`, `TestWardInBothViews`.
- [ ] Run — FAIL; implement; `go test ./internal/engine/ -race` PASS; gofmt.
- [ ] Commit `feat(engine): turn-wide destroy and damage wards from trap results (EFX-055)`.

### Task 2: Loader and Lua v39

**Files:** `internal/cards/cards.go` (trap may list `attacked` + `opp_effect`), `internal/effects/{effects.go,sandbox.go}` (one script serving both triggers; parse `ward`; v39 comment); tests `internal/cards/trap_test.go`, `internal/effects/v39_api_test.go`.

- [ ] Failing tests: `TestTrapTwoTriggersAttackedAndOppEffect`, `TestTrapOtherTriggerPairsRejected`, `TestWardResultAttacked` (alone, with attacker_atk; invalid combos), `TestWardResultOppEffect` (alone, with negate), `TestWardResultBadValue`.
- [ ] Run — FAIL; implement; `go test ./internal/cards/ ./internal/effects/ -race` PASS.
- [ ] Commit `feat(effects): Lua API v39 ward results, two-trigger traps (EFX-055)`.

### Task 3: The two cards, agent, MCP

**Files:** `data/cards/basic.yaml` (nos 64, 65), `data/cards/effects/{guardian_veil,warding_charm}.lua`, `internal/effects/wards_cards_test.go`, `internal/mcpserver/wards_test.go`, `internal/agent/claude.md.tmpl` + `TestPromptWards`, `internal/mcpserver/tools.go` play description, pool pins (`TestBasicPoolHasSixtyThreeCardsNormalFirst` -> 65, totals), `make faction-docs` (shared.md), agent golden if a test requires it (say so).

- [ ] Failing tests: `TestWardCardsTextMatchesData`, `TestGuardianVeilInAttackWindow`, `TestGuardianVeilAgainstCataclysm`, `TestWardingCharmAgainstBattleMage`, `TestWardingCharmInAttackWindow`, `TestWardTrapNoLeakToAgent`, `TestPromptWards`.
- [ ] Run — FAIL; implement; full Go suite PASS.
- [ ] Commit `feat(cards): Guardian Veil and Warding Charm (EFX-055 cards 3 and 4)`.

### Task 4: UI

**Files:** side ward pill (where the side lock pill / player strip lives), `describeEvent` lines for `ward` `turn` / `damage`, the trap window title if it reads the trigger (a two-trigger trap fires from either window; no new window), keyword unchanged; stories `Board/PlayerStrip` (or the side component) `Wards`, vitest cases.

- [ ] Vitest first (red); implement; tsc, eslint (2 known only), vitest unit + storybook; kill 6006/6007.
- [ ] Commit `feat(ui): turn ward pills and log lines (EFX-055)`.

### Task 5: Docs

CLAUDE.md (v39 bullet; section **Turn wards: Guardian Veil and Warding Charm**; pool pin 65), `docs/HowToPlay.md` + `HowToPlayDialog` (same wording), `docs/TECHNICAL_OVERVIEW.md`, `docs/decisions.md` (`EFX-055` record: cards 3 and 4, owner answers), `TODO.md` (EFX-055: cards 3 and 4 shipped, only card 9 left), `docs/card-design.md` register. TODO audit 0 errors; `make build`.
- [ ] Commit `docs: EFX-055 cards 3 and 4, turn wards`.
