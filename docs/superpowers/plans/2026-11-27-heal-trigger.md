# Heal trigger + Sylvan Sovereign (EFX-045) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A monster can react to its owner's healing (`heal` trigger, `on_heal(ctx, amount)`), and Sylvan Sovereign ships using it.

**Architecture:** `effectAPI.Heal` fires the trigger synchronously after a positive heal, through an optional `HealEffects` interface; the sandbox adds the hook with a narrow allow-list (API v19); the keyword and the card are data.

**Tech Stack:** Go 1.27.4, gopher-lua; React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-11-27-heal-trigger-design.md`

## Global Constraints

- Trigger id `heal`, label `Khi hồi máu`, color `keyword.heal`, explain `Mỗi khi bạn hồi máu (hồi được ít nhất 1 HP) trong lúc quái này ở trên field của bạn.`; monsters only.
- Fires only when `gained > 0`, for the healed player's own field units in slot order with the trigger and a loaded script, tokens never; `effect` event `detail` `heal` before each hook; stops once the game is over.
- Lua API **v19**: `on_heal(ctx, amount)`; allowed: `ctx.damage` + read-only (`owner_hp`, `max_hp`, `max_field`, `hand_count`, `spell_cards`, `counter`); every other acting call raises (`heal`, `offer`, `draw`, `summon_*`, `add_atk`, `add_counter`, `pay_hp`, `sacrifice*`, `destroy_spell`, `discard`). Engine enforces the same.
- Card `sylvan_sovereign`: no 37, name `Sylvan Sovereign`, `name_vi` `Thần Rừng`, atk 7, def 7, rarity `legendary`, `faction: forest`, `cost: {sacrifice: 2}`, effect `heal` text `đối thủ mất số HP bằng số HP bạn vừa hồi.`, script `sylvan_sovereign.lua` (deals `amount` in chunks of at most 9 until done or game over), printings `normal`, `foil`, no image.
- Rules text in `docs/HowToPlay.md` and `HowToPlayDialog` (same wording).
- Go tests `go test ./cmd/... ./internal/...` (never `./...`); UI `make test-web`, `make build-storybook`.
- Stage explicit paths only; never commit `agent/lessons.md`, `.superpowers/`, `ui/node_modules`.

## Review Focus

1. Two Sovereigns: a heal of 4 deals 8; the second stops if the first ended the game — Task 2 test.
2. A heal at full HP (gained 0) fires nothing — Task 1 test.
3. A heal by the opponent never fires your Sovereign — Task 1 test.
4. A heal of 12 deals 12 (chunks over the 9 cap) — Task 2 test.
5. `heal` inside `on_heal` raises, so no loop even if a future card tries — Task 2 test.

---

### Task 1: Keyword, loader, engine trigger

**Files:** `internal/cards/keywords.go` (+ test pins: keyword count 19 → 20), `internal/cards/cards.go` (`heal` a monster-only trigger), `internal/engine/{effects.go,types.go}` (`TriggerHeal`, optional `HealEffects` interface `OnHeal(api EffectAPI, owner PlayerID, card Card, amount int)`, firing in `Heal`), `ui/src/theme/index.ts` + `ui/src/fixtures/keywords.ts` (token + fixture so the keyword list tests stay green). Tests: `internal/engine/heal_trigger_test.go`, keyword tests in `internal/cards` and `internal/server`.

- [ ] Failing tests: `TestHealTriggerFiresPerOwnUnit`, `TestHealTriggerNotOnZero`, `TestHealTriggerNotForOpponentHeal`, `TestHealTriggerTokensNever`, `TestHealTriggerStopsAtGameOver`, `TestHealTriggerEventOrder` (heal → effect `heal` → hook), keyword order/label/explain tests.
- [ ] RED → implement → full Go suite green, gofmt clean.
- [ ] Commit `feat(engine): a trigger on healing (EFX-045)`.

### Task 2: Sandbox v19 + Sylvan Sovereign

**Files:** `internal/effects/{effects.go,sandbox.go}` (hook `on_heal`, trigger mapping, allow-list, v19 comment), engine `effectAPI` hook guard, `data/cards/basic.yaml` (card after `goblin_village`), `data/cards/effects/sylvan_sovereign.lua`, tests `internal/effects/sylvan_sovereign_test.go` + hook guard tests, `internal/mcpserver` agent-view test, pool/faction pins → 37.

- [ ] Failing tests: `TestOnHealAllowList` (every refused call raises; `damage` works), `TestSylvanSovereignDamagesEqualToHeal`, `TestSylvanSovereignChunksOver9`, `TestTwoSovereignsAddUp`, `TestSovereignStopsAtGameOver`, `TestSovereignOpponentHealNothing`, `TestSylvanSovereignTextMatchesData`, `TestSovereignDamageInAgentView`.
- [ ] RED → implement → full Go suite green.
- [ ] Commit `feat(cards): Sylvan Sovereign, on_heal hook (Lua API v19, EFX-045)`.

### Task 3: UI, prompt, docs

**Files:** log line check (`describeEvent`: the `effect` `heal` + `damage` lines read well), a story (e.g. `Pages/DuelPage` `SovereignHealDamage`), `internal/agent/claude.md.tmpl` + prompt test, `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` + `docs/decisions.md`.

- [ ] Failing story/test → implement → `make test-web`, `make build-storybook`, Go suite green; TODO awk check prints nothing.
- [ ] Commit `feat(ui): heal trigger rules text, close EFX-045`.
