# Equip taunt + Knight's Shield (EFX-047) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An equip can grant Khiêu khích, and Knight's Shield ships using it.

**Architecture:** Same shape as `EFX-041` (equip grants Bất tử): `EquipStats.Taunt`, an effective-value helper read by the attack-target rule, a view-only `taunt_granted` flag, the loader accepting `equip.taunt`, then the card and docs.

**Tech Stack:** Go 1.27.4; React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-11-27-equip-taunt-design.md`

## Global Constraints

- YAML `equip: {atk?, undying?, taunt?, faction?}`; at least one of `atk` / `undying` / `taunt` (`taunt: true`); `atk` / `undying` 1-9 as today; `faction` from `engine.Factions`.
- Effective Khiêu khích = `Card.Taunt` || any attached equip with `Taunt`; read from the zones, never stored. Lost on the next read once the equip leaves.
- View: `taunt_granted` (JSON `taunt_granted,omitempty`) on a unit view copy only when granted and not printed.
- Card: `knights_shield`, no 34, name `Knight's Shield`, `name_vi` `Khiên Hiệp Sĩ`, `type: spell`, `spell: equip`, `rarity: rare`, `faction: knight`, `equip: {taunt: true, faction: knight}`, `text: "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích."`, printings `normal`, `foil`, no `image`.
- Rules text in `docs/HowToPlay.md` and `HowToPlayDialog` (edit both, same sentence).
- Go tests: `go test ./cmd/... ./internal/...`, never `./...`. UI: `make test-web`, `make build-storybook`.
- Stage explicit paths only; never commit `agent/lessons.md`, `.superpowers/`, `ui/node_modules`.

## Review Focus

1. Defender has only a granted-taunt monster: the attacker may target only that monster; direct attack stays as the taunt rule says — Task 1 test.
2. Gust destroys the shield (or the unit leaves): the next `LegalActions` no longer restricts targets — Task 1 test.
3. A card with printed taunt plus a taunt equip: no `taunt_granted` in the view, still taunt — Task 1 test.
4. `equip: {taunt: false}` alone is a load error (needs one of the three) — Task 2 test.
5. The field-unit detail chip shows Khiêu khích for a granted unit, the hand copy of the same card does not — Task 3 story.

---

### Task 1: Engine

**Files:** `internal/engine/types.go` (`EquipStats.Taunt`, `Unit.TauntGranted` view-only beside `UndyingBonus`), `internal/engine/field_spells.go` (`effectiveTaunt(p PlayerID, slot int) bool` beside `effectiveUndying`), `internal/engine/actions.go` (~291/303 taunt rule), `internal/engine/view.go` (set `TauntGranted` like `UndyingBonus`). Test: `internal/engine/field_spells_test.go`.

**Interfaces:** Produces `EquipStats.Taunt bool` (`json:"taunt,omitempty"`), `Unit.TauntGranted bool` (`json:"taunt_granted,omitempty"`).

- [ ] Step 1: failing tests `TestEquipTauntRestrictsTargets`, `TestEquipTauntGoneWhenEquipDestroyed`, `TestEquipTauntGoneWhenUnitLeaves`, `TestEquipTauntOnPrintedTauntNoFlag`, `TestEquipTauntInBothViews`, `TestEquipTauntOnToken`.
- [ ] Step 2: run `go test ./internal/engine/ -run EquipTaunt` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: `go test ./cmd/... ./internal/...` → PASS; gofmt clean.
- [ ] Step 5: commit `feat(engine): an equip can grant Khiêu khích (EFX-047)`.

### Task 2: Loader + card

**Files:** `internal/cards/cards.go` (equip YAML `taunt`, the "needs one of" rule and its message), `data/cards/basic.yaml` (the card after `cavalier`), tests in `internal/cards/spell_test.go` and the pool/price/faction pins (34 cards), `internal/effects` card-text test if one checks every shipped card.

**Interfaces:** Consumes Task 1's `EquipStats.Taunt`.

- [ ] Step 1: failing tests `TestEquipTauntLoaded`, `TestEquipNeedsAGrant` (`{}`, `{taunt: false}`, `{faction: knight}` refused), `TestKnightsShieldShipped` (fields as in Global Constraints; `cast:<h>:<s>` only for an own Hiệp sĩ, never a token; after casting, that unit is the only legal attack target for the opponent).
- [ ] Step 2: run → FAIL. Step 3: implement. Step 4: full Go suite → PASS.
- [ ] Step 5: commit `feat(cards): Knight's Shield, equip taunt in card data (EFX-047)`.

### Task 3: UI, prompt, docs

**Files:** `ui/src/types/game.ts` (`equip.taunt?`, unit `taunt_granted?`), the field-unit detail in `ui/src/components/duel/DuelTable.tsx` (where `effectiveUndying` spreads the card: also `taunt: card.taunt || taunt_granted`), a story in `Duel/DuelTable` (`EquipGrantsTaunt`), `internal/agent/claude.md.tmpl` + `TestPromptFieldSpells`, `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, `CLAUDE.md`, `TODO.md` + `docs/decisions.md` (close `EFX-047`; `EFX-035` row for Khiên hiệp sĩ "shipped (2026-11-27)", item stays open).

- [ ] Step 1: failing story/test. Step 2: run → FAIL. Step 3: implement.
- [ ] Step 4: `make test-web`, `make build-storybook`, full Go suite → PASS; TODO awk check prints nothing.
- [ ] Step 5: commit `feat(ui): granted Khiêu khích on the field, rules text, close EFX-047`.
