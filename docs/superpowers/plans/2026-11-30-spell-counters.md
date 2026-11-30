# Continuous spells with scripts, counters and activation (`EFX-062`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Continuous spells that run scripts at turn start / turn end, hold counters on their zone, and can be activated once per turn; Lua API v45; four MYT cards.

**Architecture:** The spell zone (`SpellSlot`) gains counters and an activation mark; the engine runs a continuous spell's `turn_start` / `turn_end` hooks after the monsters' and lists `activate:zone:<n>`; scripts reach zone counters through new `EffectAPI` calls.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML; React 19 + Chakra v3 (`ui/`).

**Spec:** `docs/superpowers/specs/2026-11-30-spell-counters-design.md`

## Global Constraints

- Go tests `go test ./cmd/... ./internal/... -race` (never `./...`); UI `make test-web`, `cd ui && npx tsc -b`; `make build-storybook` when a component changes (kill 6006/6007 after).
- Counter kinds: `bolt` "Lẫy" / "Bolt" max 5, `elixir` "Kim Đan" / "Elixir" max 3; existing kinds keep max 2; each kind carries its own max.
- Zone counters are public, lost when the spell leaves; zone `counter` events carry `zone`, not `slot`.
- `turn_start` hooks of continuous spells run after the monsters' Đầu lượt hooks; `turn_end` after the monsters' Cuối lượt hooks and before the upkeep tick; zone order; never after game over.
- `activate:zone:<n>`: owner's Main 1 / Main 2, no decision open, once per turn per zone, optional `can_activate`; a chain link (`RUL-018`).
- Continuous spell with effects: triggers only `turn_start`, `turn_end`, `per_turn`; `turns` optional (absent = never expires); no lasting data needed. Without effects: old rules unchanged.
- `one_per_field: true` blocks a cast while the caster's own zones hold the same id. `counters_start` only on a continuous spell with effects.
- Lua API v45 (v43 = AGT-016, v44 = EFX-071). Cards MYT 38-41 exactly as the spec table (texts verbatim). Nỏ Thần enters with 1 Lẫy (owner).
- Hidden info: nothing new is hidden; zone counters are public. Determinism: no RNG.
- ⚠️ Another branch (`AGT-016`, English agent prompt) rewrites `internal/agent/claude.md.tmpl`; keep prompt edits to one paragraph.
- Commit trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`; stage explicit paths; never commit `agent/lessons.md` or `.superpowers/`.

## Review Focus

1. A continuous spell destroyed (Gust) mid-turn: its counters and activation mark go with it; a new spell in that zone starts clean (Task 1 `TestZoneStateClearedOnLeave`).
2. A negated zone activation (opp_effect trap) keeps the once-per-turn mark and changes no counter (Task 1 `TestNegatedZoneActivationKeepsMark`).
3. Nỏ Thần at game-ending damage: the counter reset after a lethal hit does not panic and nothing runs after game over (Task 5 `TestCrossbowLethalShot`).
4. `one_per_field` with the first copy destroyed: the second becomes castable again (Task 1 `TestOnePerFieldAfterLeave`).
5. Lò Luyện Đan expiring at the End phase with Kim Đan left: turn_end adds first, then the tick removes it; no activation after it is gone (Task 5 `TestFurnaceExpiresAfterThreeTurns`).

---

### Task 1: Engine zone counters, triggers and activation

**Files:** `internal/engine/types.go` (`SpellSlot.Counters`, `.Activated`; `CounterKind.Max`; new kinds; `Card.OnePerField`, `Card.CountersStart`), `internal/engine/field_spells.go` (cast with counters_start, one_per_field, clear on leave), `internal/engine/phase.go` (`turnStart` / `turnEnd` run zone hooks; reset marks), `internal/engine/actions.go` (`activate:zone:<n>`), `internal/engine/effects.go` (`EffectAPI` zone calls; `Effects` optional interface for zone hooks, asserted like `TurnStartEffects`), `internal/engine/view.go` (zone `counters`, `activated`); new tests `internal/engine/spell_counters_test.go`.

**Interfaces — Produces:**
- `CounterKind{ID, Label, LabelEN string; Max int}`; `func counterMax(kind string) int`.
- `SpellSlot.Counters map[string]int` (view `counters: [{kind,label,count}]`), `SpellSlot.Activated bool` (view `activated`, omitted false).
- Optional interface `ZoneEffects { OnZoneTurnStart(api EffectAPI, owner PlayerID, card Card, zone int); OnZoneTurnEnd(...); OnZoneActivate(...); CanActivateZone(api, owner, card, zone) bool }`.
- `EffectAPI`: `ZoneCounter(kind string) int`, `AddZoneCounter(kind string) error`, `UseZoneCounter(kind string) bool`, `SetZoneCounter(kind string, n int) error`, `AddSpellCounter(name, kind string) bool`, `SpellCounter(name, kind string) int`, `Zone() int` (-1 when not a zone hook); `Boost` allowed in a `per_turn` choice.
- Unit counter code reads `counterMax(kind)` instead of `MaxCounters`.

- [ ] Step 1: failing tests (fake ZoneEffects): `TestZoneCountersStartAndCap`, `TestZoneTurnStartAfterMonsters`, `TestZoneTurnEndBeforeUpkeepTick`, `TestActivateZoneOncePerTurn`, `TestActivateZoneGate`, `TestActivateZoneOnlyInMain`, `TestNegatedZoneActivationKeepsMark`, `TestZoneStateClearedOnLeave`, `TestOnePerFieldBlocksSecondCast`, `TestOnePerFieldAfterLeave`, `TestContinuousWithoutTurnsNeverExpires`, `TestAddSpellCounterByName`, `TestZoneCountersInBothViews`, `TestUnitCountersStillCapAtTwo`, `TestBoostInPerTurnChoice`.
- [ ] Step 2: RED. Step 3: implement. Step 4: full suite PASS (existing continuous / counters tests unedited). Step 5: commit `feat(engine): continuous spell zone counters, hooks and activation (EFX-062)`.

### Task 2: Card loader

**Files:** `internal/cards/cards.go` (continuous with `effects`: triggers `turn_start` / `turn_end` / `per_turn` only, each once, script required; `turns` optional with effects; `one_per_field`; `counters_start` kinds known, values 1..max), `internal/cards/keywords.go` (if trigger card-type rules live there), test `internal/cards/continuous_effects_test.go`.

- [ ] Step 1: failing tests `TestContinuousWithEffectsLoads`, `TestContinuousEffectTriggersValidated` (cast / attacked / kill refused; duplicate trigger refused), `TestContinuousNoTurnsOnlyWithEffects`, `TestOnePerFieldParsed`, `TestCountersStartValidated` (unknown kind, 0, above max, on a non-continuous card).
- [ ] Step 2-5: RED, implement, PASS, commit `feat(cards): continuous spells with effects (EFX-062)`.

### Task 3: Lua API v45

**Files:** `internal/effects/sandbox.go` (`ctx.counter` / `add_counter` / `use_counter` / `set_counter` in zone hooks; `ctx.add_spell_counter`, `ctx.spell_counter`; `ctx.damage` / `ctx.heal` in zone hooks, `damage` cap 99 there; `boost` in a `per_turn` choice; `ctx.zone`; header v45), `internal/effects/effects.go` (`Runner` implements `ZoneEffects`; load rules for zone hooks); test `internal/effects/v45_api_test.go`.

- [ ] Step 1: failing tests `TestZoneCounterCalls` (each allowed / refused hook), `TestSpellCounterByNameOnlyInMonsterPerTurn`, `TestDamageFromZoneHookCap`, `TestBoostInPerTurnChoiceSandbox`, `TestZoneHooksLoadRules`.
- [ ] Step 2-5: RED, implement, PASS, commit `feat(effects): spell zone hooks and counters, Lua API v45 (EFX-062)`.

### Task 4: UI

**Files:** `ui/src/components/board/SpellZone*` (counter pills `data-zone-counters`, dim when `activated`), cursor / menu (`activate:zone:<n>` stop with "Kích hoạt", like `isEnvActivation`), `ui/src/utils/describeEvent.ts` (zone `counter` line "<card>: <label> <n>", zone activate line), types, `docs/HowToPlay.md` + `HowToPlayDialog`, stories `Board/SpellZone` `ZoneCounters`, `Pages/DuelPage` `CrossbowFires`.

- [ ] Step 1: failing vitest cases + stories. Step 2-5: RED, implement, `make test-web`, tsc, build-storybook, commit `feat(ui): spell zone counters and activation (EFX-062)`.

### Task 5: Four cards

**Files:** `data/cards/myt.yaml` (MYT 38-41), scripts `data/cards/effects/{divine_crossbow,golden_turtle,an_duong_vuong,alchemy_furnace}.lua`, pins (pool 102 → 106, Lạc Hồng / Tây Du test rows, prompt counts), golden regen (diff = four cards), `make faction-docs`, `data/cards/art/<id>.md` records with the spec's prompts (status "chưa vẽ"; no image yet; printings name `<id>.webp`); tests `internal/effects/spell_counter_cards_test.go`, `internal/mcpserver/spell_counter_cards_test.go`.

- [ ] Step 1: failing tests `TestSpellCounterCardsTextMatchesData`, `TestCrossbowEntersWithOneBolt`, `TestCrossbowTurnStartAddsUpToFive`, `TestCrossbowFiresAndResets`, `TestCrossbowBonusFromKingAndMyChau` (fake unit named "My Chau"), `TestCrossbowOnePerField`, `TestCrossbowLethalShot`, `TestTurtleAddsBolt` (gate false without Nỏ Thần / at 5), `TestAnDuongVuongSummonsTurtleFromDeck`, `TestFurnaceTurnEndAddsElixir`, `TestFurnaceHealOrBoost`, `TestFurnaceExpiresAfterThreeTurns`, mcpserver `TestZoneCountersInAgentView`.
- [ ] Step 2-5: RED, data + scripts + pins, PASS, commit `feat(cards): Divine Crossbow, Golden Turtle, An Duong Vuong, Alchemy Furnace (EFX-062)`.

### Task 6: Agent prompt and docs

**Files:** `internal/agent/claude.md.tmpl` + `TestPromptSpellCounters`, `CLAUDE.md` (v45 bullet; Continuous spells section updated in place), `docs/TECHNICAL_OVERVIEW.md`, `docs/card-design.md` register, `TODO.md` (`EFX-062` done; `CRD-010` 15 shipped, `CRD-013` 26 shipped; `EFX-069` waits only on its own trigger), `docs/decisions.md` record.

- [ ] Step 1: failing `TestPromptSpellCounters`. Step 2: edits. Step 3: full suite + TODO audit (errors []). Step 4: commit `docs: EFX-062 shipped`.
