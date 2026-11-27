# Equip grants (EFX-041) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An equip spell can be limited to one faction and can grant Bất tử, as card data.

**Architecture:** `engine.EquipStats` gains `Undying` and `Faction`. The engine reads the grant from the
spell zones on every read (as it already does for ATK), never mutating `Unit.Card`. Views carry
`undying_bonus`; the UI and the agent read `card.undying + undying_bonus`.

**Tech Stack:** Go (engine, cards loader), React 19 + Chakra v3 (ui), Storybook.

**Spec:** `docs/superpowers/specs/2026-11-27-equip-grants-design.md`

## Global Constraints

- No card ships. No change to `data/cards/basic.yaml`.
- YAML: `equip: { atk?, undying?, faction? }`; at least one of `atk` / `undying`; `atk` 1-9 (`maxEffect`), `undying` 1-9 (`maxUndying`), `faction` an id from `engine.Factions`.
- Effective Bất tử = `Card.Undying + sum(equip.Undying)` capped at 9 (`maxUndying`; engine needs its own constant `MaxUndying = 9` and the loader reuses it).
- `UndyingUsed` is never touched by attach/detach.
- Faction match is `Presence{Faction: f}.Matches(unit.Card)` (tokens never match).
- View field: `undying_bonus` (JSON, `omitempty`), set only on view copies, value = `effective - Card.Undying`.
- Copy is Vietnamese; identifiers English. Rules text edits go to both `docs/HowToPlay.md` and `HowToPlayDialog`.
- Run Go tests as `go test ./cmd/... ./internal/...`, never `./...`.

## Review Focus

1. An equip with `undying` but no `atk` adds 0 ATK (no `atk_aura` change, no crash on `Equip.ATK == 0`) — Task 1 test `TestEquipUndyingOnlyNoATK`.
2. A unit that used its save, then gets a second Bất tử equip, has exactly one more save this turn — Task 1 `TestEquipUndyingStacksAfterUse`.
3. The grant leaves with the equip (Gió lốc path, `destroySpellZone`), and `UndyingUsed` above the new total does not go negative in `undying_bonus` or the UI — Task 1 `TestEquipUndyingLeavesWithSpell`.
4. A faction-limited equip with no matching own unit yields no `cast:` action at all (the hand menu must not show "Dùng") — Task 1 `TestEquipFactionLimit`.
5. Bất tử from an equip on a unit whose battle damage ended the game still does not save (`!g.over` gate kept) — Task 1 `TestEquipUndyingNoSaveAfterLethal`.

---

### Task 1: Engine — faction limit, effective Bất tử, `undying_bonus` in views

**Files:**
- Modify: `internal/engine/types.go` (`EquipStats`, `Unit`, new const `MaxUndying`)
- Modify: `internal/engine/field_spells.go` (`fieldCastActions`, new `undyingGrant`)
- Modify: `internal/engine/battle.go` (`battleDestroy`)
- Modify: `internal/engine/view.go` (side copy)
- Test: `internal/engine/field_spells_test.go`

**Interfaces:**
- Produces: `EquipStats{ATK int "json:\"atk,omitempty\""; Undying int "json:\"undying,omitempty\""; Faction string "json:\"faction,omitempty\""}`; `const MaxUndying = 9`; `func (g *Game) effectiveUndying(p PlayerID, slot int) int` (0 for empty slot; `min(Card.Undying + sum equips' Undying, MaxUndying)`); `Unit.UndyingBonus int "json:\"undying_bonus,omitempty\""` set only on view copies.
- ⚠️ Changing `ATK`'s tag to `omitempty` changes `/api/cards` JSON for an undying-only equip only; Iron Sword keeps `"atk":2`.

- [ ] **Step 1: Write failing tests** in `field_spells_test.go`, using the existing helpers (`equipOn`, `actionIDs`, `forestUnit`):
  - `TestEquipFactionLimit`: equip `Equip{ATK:1, Faction:"forest"}`; own field = forest unit slot 0, non-faction unit slot 1, a token slot 2 → `actionIDs(g,p,"cast:")` is exactly `["cast:<h>:0"]`; with only the non-forest unit and the token → no `cast:` ids.
  - `TestEquipUndyingGrantsSave`: unit `Undying 0` + equip `{Undying:1}`; attacked and losing → `protect` event, unit stays, `UndyingUsed == 1`; second loss same turn → destroyed.
  - `TestEquipUndyingStacksAfterUse`: unit `Undying 1`, `UndyingUsed 1`, then equip `{Undying:1}` → one more save.
  - `TestEquipUndyingLeavesWithSpell`: unit with equip `{Undying:1}`, `UndyingUsed 1`; `destroySpellZone(p, z)` → next battle loss destroys it; view `UndyingBonus == 0`.
  - `TestEquipUndyingOnlyNoATK`: equip `{Undying:2}` → `spellBonus == 0`, view `ATKAura == 0`, view `UndyingBonus == 2`.
  - `TestEquipUndyingCapped`: unit `Undying 8` + two equips `{Undying:2}` → `effectiveUndying == 9`, view `UndyingBonus == 1`.
  - `TestEquipUndyingNoSaveAfterLethal`: equip-granted save, battle damage takes owner HP to 0 → no `protect`, unit destroyed.
  - `TestEquipUndyingInBothViews`: `View(0)` and `View(1)` both carry the same `undying_bonus` for the unit.
- [ ] **Step 2:** `go test ./internal/engine/ -run 'TestEquip'` → FAIL (unknown fields).
- [ ] **Step 3:** Implement. `fieldCastActions`: skip a unit when `c.Equip.Faction != "" && !(Presence{Faction: c.Equip.Faction}).Matches(u.Card)`. `battleDestroy`: `g.effectiveUndying(owner, idx) > u.UndyingUsed`. View: `c.UndyingBonus = g.effectiveUndying(p, i) - u.Card.Undying` (≥ 0 by construction). Update the `UndyingUsed` comment ("at most the effective Bất tử").
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` → PASS.
- [ ] **Step 5:** Commit `feat(engine): equips can be faction-limited and grant Bất tử (EFX-041)`.

### Task 2: Loader — `equip: {atk?, undying?, faction?}`

**Files:**
- Modify: `internal/cards/cards.go` (`equipYAML`, `parseFieldSpell`; `maxUndying` = `engine.MaxUndying`)
- Test: `internal/cards/spell_test.go`

**Interfaces:**
- Consumes: Task 1 `EquipStats`, `engine.MaxUndying`.

- [ ] **Step 1: Failing tests:**
  - `TestEquipGrantsLoaded`: `equip: {undying: 1, faction: dragon}` loads to `EquipStats{Undying:1, Faction:"dragon"}`; `equip: {atk: 2, undying: 1}` loads both.
  - Extend `TestFieldSpellValidated` with cases and the exact error substrings: `equip: {}` → `needs equip: {atk} or {undying}`; `undying: 0` and `10` → `equip.undying 0 out of range 1-9` / `10 ...`; `faction: elves` → `equip.faction "elves" unknown`; `faction` alone → the `needs` error.
- [ ] **Step 2:** `go test ./internal/cards/ -run 'Equip|FieldSpell'` → FAIL.
- [ ] **Step 3:** Implement; pointer keys as the existing `ATK *int` (`Undying *int`, `Faction *string`). Faction validated against `engine.Factions` the way `envYAML.Faction` already is (reuse that check).
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` → PASS (shipped data unchanged).
- [ ] **Step 5:** Commit `feat(cards): load equip undying and faction (EFX-041)`.

### Task 3: UI, agent prompt, rules text, docs

**Files:**
- Modify: `ui/src/types/game.ts` (`Unit.undying_bonus?: number`; card `equip?: {atk?, undying?, faction?}` if typed there)
- Modify: `ui/src/components/board/FieldZone.tsx:108` (shield), `ui/src/components/duel/DuelTable.tsx:284` (`hết Bất tử lượt này`), unit detail chip `Bất tử (N)` shows the effective N for a unit on the field (find where `flagLines` / `rulesLines` gets the unit's card; pass `card.undying + undying_bonus` for field units only, never for hand/catalog)
- Add a helper `effectiveUndying(unit): number` in `ui/src/utils/` with vitest cases (0 + 0, 1 + 1, missing fields).
- Story: `Duel/DuelTable` `EquipGrantsUndying` — a unit with `undying` absent, `undying_bonus: 1`, an equip strip on it; play function asserts `[data-shield]` present and the detail shows `Bất tử (1)`.
- Modify: `internal/agent/claude.md.tmpl` near line 124: equip may be limited to a Phe (only those units are legal targets) and may grant Bất tử; view field `undying_bonus`, saves = `card.undying + undying_bonus`. Extend `TestPromptFieldSpells` to assert both phrases (`undying_bonus`, `Phe`).
- Modify: `docs/HowToPlay.md:160` and `HowToPlayDialog.tsx:713` (same sentence in both): "Lá Trang bị có thể chỉ gắn được cho quái một Phe, và có thể cho quái được gắn Bất tử (cộng vào Bất tử của quái); bỏ lá thì mất phần Bất tử đó, số lần đã dùng trong lượt vẫn tính."
- Modify: `CLAUDE.md` Spell cards paragraph: `equip: {atk?, undying?, faction?}` and the `undying_bonus` rule. `TODO.md`: close `EFX-041` (move per writing-todo; index row done; full record to `docs/decisions.md`); `EFX-032` row/text keeps pointing at Giáp vảy rồng as still unshipped.

- [ ] **Step 1:** vitest for `effectiveUndying` → FAIL; implement → PASS (`make test-web`).
- [ ] **Step 2:** Wire shield/labels/chip; add story.
- [ ] **Step 3:** Prompt + test; rules text; docs; TODO close.
- [ ] **Step 4:** `make test`, `make test-web`, `make build-storybook` → all pass; awk check on `TODO.md` prints nothing.
- [ ] **Step 5:** Commit `feat(ui): show equip-granted Bất tử; docs and prompt (EFX-041)`.
