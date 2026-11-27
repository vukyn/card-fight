# Eight Ready Faction Cards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship the eight engine-ready faction cards. Add `faction` to the `ctx.own_field()` entries, which takes the Lua API to v14.

**Architecture:** One small API addition. Then the card YAML in `data/cards/basic.yaml`, plus one Lua script per card in `data/cards/effects/`. Each script copies the pattern of an existing card. The docs follow.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML.

**Spec:** `docs/superpowers/specs/2026-11-27-ready-faction-cards-design.md`

## Global Constraints

- **Card table:** ids, `no` 26–33, `name`, `name_vi`, stats, rarity, faction and the Vietnamese rules text come exactly from the spec's card table.
- **Names:** `name` is ASCII English. `name_vi` has every word capitalised. The rules text is Vietnamese; a card named inside it uses its English name.
- **Printings:** every new card has `normal` and `foil` printings and no `image`.
- **Option labels:** ids and labels are given in the spec's behaviour section. Every option list ends with `skip` "Bỏ qua".
- **Private steps** (Dragon Matriarch, Knight's Page):
  - `on_destroyed` / `on_activate` offer `private = true`.
  - The step opens even when no matching card is in the hand or deck.
  - `choice_options` re-checks `free_slots`.
- **Gates:**
  - Forest Cleric `can_activate`: `owner_hp() < max_hp()`. Forest Rain `can_cast`: the same.
  - Dragon Matriarch `can_activate`: a free slot.
  - Goblin Elder `can_activate`: another own unit whose faction is `goblin`.
- **Tests and checks:**
  - Go tests: `go test ./cmd/... ./internal/... -race`, never `./...`. If one fails with "context deadline exceeded", rerun it.
  - `gofmt -l internal cmd` must print nothing.
- **Git:** never touch `agent/lessons.md`. Stage explicit paths only. Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. A token or a card with no faction never counts as a Goblin for Goblin Elder, in the gate or in the options.
2. The opponent's view of the private steps for Dragon Matriarch and Knight's Page has empty `options` and reveals no hand or deck card.
3. A gate that is closed (Forest Cleric or Forest Rain at full HP, Dragon Matriarch with a full field, Goblin Elder with no other Goblin) keeps the action out of `legal`.
4. A Hiến tế or discard of Thornbush or Knight's Page does not trigger them. A battle that ends the game drops their effect, which is the engine's `!g.over` rule.
5. The card pool, deck and pack tests that count or pin shipped cards still pass. Update those counts.

---

### Task 1: `own_field()` gains `faction` (API v14)

**Files:**
- `internal/effects/sandbox.go`: the `own_field` builder and the API version comment.
- The engine side if `own_field`'s data comes from there; grep for `OwnField`.
- Tests next to `TestOwnFieldListsOwnUnits` / `TestOwnFieldArgsAndReadOnly`.

- [ ] **Step 1: Write the failing test.** A faction card reports `faction = "<id>"`, a card with no faction reports `""`, and a token reports `""`.
- [ ] **Step 2: Implement it** and bump the API comment to v14.
- [ ] **Step 3: Run the gates.** Commit `feat(effects): own_field lists each unit's faction (Lua API v14)`.

### Task 2: The eight cards

**Files:**
- `data/cards/basic.yaml`.
- `data/cards/effects/{dragon_matriarch,fire_dragonkin,goblin_elder,forest_cleric,thornbush,forest_rain,knights_page,cavalier}.lua`.
- Tests in a new `internal/effects/ready_faction_test.go`, plus an MCP no-leak test for the two private steps in `internal/mcpserver/`.
- The existing tests that pin the pool size, the card numbers or the faction map. `internal/cards/factions_test.go` `TestFactionLoaded` lists every card's faction, so add the new ones there.

**Patterns to copy:**

| Card | Copy from |
|---|---|
| Dragon Matriarch | `dragon_egg.lua` and `wolf_pup.lua` |
| Goblin Elder | `treant.lua` |
| Forest Cleric | `forest_guardian.lua` |
| Thornbush, Fire Dragonkin | `battle_mage.lua` (it uses `ctx.damage`) |
| Forest Rain | `lucky_rummage.lua` (cast shape) |
| Knight's Page | `wolf_pup.lua` |
| Cavalier | `elf_archer.lua` |

- [ ] **Step 1: Write failing tests** in `internal/effects/ready_faction_test.go`.
  - `TestReadyFactionTextMatchesData`: the effects, name, name_vi, no, rarity and faction match the spec for all eight.
  - One behaviour test per card, the gate cases from Review Focus 3, and Review Focus 1 and 4.
  - In `internal/mcpserver/`: the private steps hide their options from the opponent (Review Focus 2).
- [ ] **Step 2: Implement** the data and the scripts.
- [ ] **Step 3: Run the gates.** Commit `feat(cards): eight ready faction cards (EFX-032..035)`.

### Task 3: Docs

**Files:**
- `CLAUDE.md`:
  - the API section: v14, and `own_field` carries `faction`;
  - a new paragraph for the eight cards;
  - the guard test names.
- `docs/TECHNICAL_OVERVIEW.md`: the API version.
- `internal/agent/claude.md.tmpl`: one line per card, with the decision ids of the private steps. Add a `TestPromptReadyFactionCards` string check in `internal/agent/workdir_test.go`.
- `docs/HowToPlay.md` and `ui/src/components/help/HowToPlayDialog.tsx`: the same text in both.
- `TODO.md`: the engine column of these eight rows becomes "shipped (2026-11-27)". The build-order step 1 is marked done. The items stay open.
- `docs/decisions.md`: a dated note for the partial progress, following how the file records it.

- [ ] **Step 1: Edit** all the files above.
- [ ] **Step 2: Run the checks.**
  - The todo audit, which must be clean: `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md`.
  - The Go gates.
  - `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit`.
- [ ] **Step 3: Commit** `docs: eight ready faction cards (EFX-032..035)`.
