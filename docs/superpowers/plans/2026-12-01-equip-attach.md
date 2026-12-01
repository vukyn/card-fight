# Equip DEF, Bay, on-attach triggers and the wedding gifts (`EFX-061`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship equip DEF and Bay grants, the equip trigger `equip_attached` with `ctx.equipped()`
(Lua API v52), the Mị Nương summon restriction (`summon_by_tag`, monster `one_per_field`), and five
MYT cards.

**Architecture:**
- The equip grants are read live from the zones (`effectiveDEF`, the new `effectiveFlying`), like
  equip ATK and Khiêu khích.
- `equip_attached` is raised as a link where an equip's cast resolves (`field_spells.go`, where
  `Pending` / `EquipTo` are set), like `equip_destroyed`.
- The summon restriction is checked on every summon path, in the same places `NoSpecialSummon` is.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML, React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-12-01-equip-attach-design.md`

## Global Constraints

- **Lua API v52**: the sandbox comment and the CLAUDE.md "Narrow API (v52)" bullet. If main already
  holds a v52 at rebase, renumber.
- **Equip YAML:** `def` takes 1..`maxEffect`. `flying: true` is a grant on its own, beside `atk`,
  `undying`, `taunt` and `immune_effect_destroy`.
- **`equip_attached`:**
  - equips only;
  - an equip may list `equip_attached` and/or `equip_destroyed`, each at most once;
  - Lua hook `on_attached(ctx)`;
  - keyword label "Khi gắn" / "When attached".
- **`ctx.equipped()`:** `{ id, name, faction, slot }` in `on_attached` and in the choice hooks of a
  decision it offered; nil elsewhere, and nil once the unit has left.
- **`summon_by_tag: <tag>`** (monsters only, a known tag):
  - never a normal summon or a set;
  - a special summon only when the placing card carries the tag;
  - every other path refuses it with `ErrBadSummon`.
- **`one_per_field`** also applies to monsters: a summon or placement is refused while the owner's
  field holds the same id.
- **Cards, MYT 59-63.** Renumber at rebase if main took them.
  - `nine_tusk_elephant` 59, `nine_spur_rooster` 60, `nine_mane_horse` 61: epic equips,
    `equip: { atk: 2, def: 2, faction: lac_hong }`, `tags: [offering]`, shared script
    `nine_gifts.lua`.
  - `iron_horse` 62: rare equip, `equip: { atk: 2, flying: true }`.
  - `mi_nuong` 63: epic monster, 2/2, Phe Lạc Hồng, `summon_by_tag: offering`,
    `one_per_field: true`. Trên sân it grants +3 ATK and Bất tử 1 to Sơn Tinh / Thủy Tinh.
  - Images arrive from the owner: `data/cards/images/<id>.webp`, with art records in
    `data/cards/art/`.
- **The gift step:**
  - it is private and opens only when all of these are public facts: the target id is `son_tinh` or
    `thuy_tinh`, no `mi_nuong` is on the owner's field, and a slot is free;
  - options `hand` "Từ tay" / "From hand" and `deck` "Từ deck" / "From deck", each listed only when
    that zone holds Mị Nương, plus `skip` "Bỏ qua" / "Skip";
  - a pick calls `summon_card(zone, "mi_nuong")` with no stance, so the player picks it.
- **Gates:**
  - `go test ./cmd/... ./internal/... -race` (never `./...`) and `gofmt -l internal cmd`;
  - `cd ui && npx tsc -b && npx eslint .` (2 known errors: CardArt.tsx, ShopPage.tsx);
  - vitest unit, then storybook (kill ports 6006/6007 after);
  - `make build`;
  - TODO audit: `python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md` reports 0 errors.
- Regenerate the agent golden only with owner approval; report it if it fails.
- Commits:
  - stage explicit paths with `git add`; never `.superpowers/` or `agent/lessons.md`;
  - trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

The spec's five items. Task 1 tests items 4 and 5, Task 2 tests item 3, and Task 3 tests items 1
and 2.

---

### Task 1: Equip DEF and Bay grants

**Files:**
- `internal/engine/types.go` (`EquipStats.DEF`, `Flying`; view `FlyingGranted`);
- `internal/engine/field_spells.go` (`equipDEF`, `effectiveFlying`);
- `internal/engine/effects.go` (`effectiveDEF`);
- `internal/engine/actions.go` (`attackActions`);
- `internal/engine/battle_destroy_trap.go` / `trap.go` (`AttackSide.Flying` from `effectiveFlying`);
- `internal/engine/view.go`;
- `internal/cards/cards.go` (YAML keys, validation);
- `/api/cards` equip data;
- UI: types, the `rulesLines` equip line, the Bay chip from `flying_granted` in the field detail.

**Tests:** `internal/engine/equip_grants_test.go`, `internal/cards/equip_grants_test.go`, a vitest case,
and story `Board/FieldRow` `FlyingGranted`.

- [ ] **Write the tests first:**
  - equip DEF adds to battle DEF and to the view `def_aura`, stacks with `self_def` and material DEF,
    caps at `MaxDEF`, and is gone when the equip leaves;
  - a Bay equip gives `attack:<i>:direct` past monsters, a defender's Khiêu khích (printed or from an
    equip) blocks it, and Bay is gone when the equip leaves;
  - a trap's `AttackSide.Flying` is true for granted Bay;
  - views carry `flying_granted` only when the card does not print Bay;
  - YAML: `def` out of range is an error, and `flying` alone is a valid grant.
- [ ] Implement.
- [ ] Commit `feat(engine): equip DEF and Bay grants (EFX-061)`.

### Task 2: `equip_attached`, `ctx.equipped()`, `summon_by_tag`, monster one per field (v52)

**Files:**
- `internal/engine/field_spells.go` (raise the link at attach; optional
  `engine.EquipEffects.OnEquipAttached`, or a new optional interface; follow the `equip_destroyed`
  shape);
- `internal/engine/effects.go` (`Equipped()`);
- `internal/engine/placement.go` (`placeHookOK` for the new trigger's choice; the `summon_by_tag`
  check in `PlaceCard` and every other place `NoSpecialSummon` is checked);
- the summon actions (normal summon and set refuse `SummonByTag`);
- `onePerFieldBlocked` for monsters;
- `internal/engine/types.go` (`Card.SummonByTag`, `TriggerEquipAttached`);
- `internal/cards/cards.go` + `keywords.go` + `data/cards/GLOSSARY.md` (keyword `equip_attached`, with
  colour token in `ui/src/theme`);
- `internal/effects/sandbox.go` / `effects.go` (`on_attached`, `ctx.equipped`, v52 comment);
- `internal/cards/factiondoc.go` (the restriction line);
- UI `rulesLines` (the restriction and one-per-field lines on a monster).

**Tests:** `internal/engine/equip_attached_test.go`, `internal/engine/summon_by_tag_test.go`,
`internal/effects/v52_api_test.go`, `internal/cards/equip_attached_test.go`, and the keyword pins.

- [ ] **Write the tests first:**
  - the hook runs once after the cast resolves, with an `effect` event (`zone`, `detail`
    `equip_attached`);
  - a negated cast (chain) does not fire it;
  - `ctx.equipped()` is right in the hook and nil elsewhere;
  - an offer from the hook opens with the equip as the card;
  - `summon_card` in that `on_choice` places;
  - `summon_by_tag` refused by:
    - normal summon and set (no action listed);
    - a summon trap and `summon_self`;
    - `summon_card` from an untagged card;
    - a merge;
  - `summon_by_tag` allowed from a tagged card;
  - a monster with `one_per_field` is refused while a copy is on the field;
  - load errors:
    - `equip_attached` off an equip;
    - `summon_by_tag` on a spell;
    - an unknown tag.
- [ ] Implement.
- [ ] Commit `feat(effects): equip attach trigger and summon-by-tag, Lua API v52 (EFX-061)`.

### Task 3: The five cards

**Files:**
- `data/cards/myt.yaml`;
- `data/cards/effects/nine_gifts.lua` and `mi_nuong.lua`;
- `docs/factions/lac_hong.md` (`make faction-docs`; move the rows out of Planned).

**Tests:** `internal/effects/wedding_gifts_test.go`, `internal/mcpserver/wedding_gifts_test.go`,
`internal/cards/lac_hong_test.go` (card numbers).

- [ ] **Write the tests first:**
  - a gift on Sơn Tinh: the step opens with `hand` / `deck` / `skip` as held; a pick runs the slot
    and stance placement, and a deck pick shuffles;
  - `skip` places nothing;
  - the step opens with only `skip` when neither zone holds Mị Nương;
  - a gift on another Lạc Hồng monster, or with Mị Nương already on the field, or with a full field,
    opens nothing;
  - the gift gives +2/+2 and is castable only on Lạc Hồng;
  - Mị Nương gives Sơn Tinh / Thủy Tinh +3 ATK and Bất tử 1, and nothing to others;
  - Iron Horse goes on any monster and grants Bay;
  - MCP: the opponent sees the decision with `options: []` and no `mi_nuong` string.
- [ ] Implement, run `make faction-docs`, and commit
  `feat(cards): wedding gifts, Iron Horse and Mi Nuong (EFX-061)`.

### Task 4: Prompt and docs

**Files:**
- `internal/agent/claude.md.tmpl` (+ a `TestPromptEquipAttach` assert);
- the agent golden (owner approval);
- `CLAUDE.md` (v52 bullet; the equip grants in the spell paragraph; Bay and Khiêu khích notes);
- `docs/decisions.md`;
- `TODO.md` (close `EFX-061`, update `CRD-010`);
- `docs/card-design.md` register;
- `docs/HowToPlay.md` + `HowToPlayDialog` (Khi gắn, equip DEF/Bay);
- the art records.

- [ ] Prompt assert first; then the docs; then run all gates.
- [ ] Commit `docs: equip attach, grants and the wedding gifts (EFX-061)`.
