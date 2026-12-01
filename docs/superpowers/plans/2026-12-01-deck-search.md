# Deck search from monsters (`EFX-058`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Filtered deck reads and monster-triggered searches (Lua API v51), the Lễ vật tag, and five cards.

**Architecture:** Widen `effectAPI.DeckCards` (filters, gate allowance) and `takeFromDeck`/`Search` (any card, more triggers); add card `tags` from a Go table; scripts use the existing private offer machinery.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML, React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-12-01-deck-search-design.md`

## Global Constraints

- Lua API **v51** (sandbox comment, CLAUDE.md "Narrow API (v51)").
- `deck_cards` keys: `kind` (`monster|environment|spell|trap|card`), at most one of `name|contains|faction|tag`; answers in `can_cast`, `can_activate` and private choice hooks.
- `search(id)`: any non-token card; `on_choice` with trigger `cast|destroyed|graveyard|summoned|per_turn`.
- Tag table: `offering` = "Lễ vật" / "Offering"; tagged `hung_kings_offering`, `square_rice_cake`.
- Cards: `kinh_duong_vuong` MYT 55, `cao_lo` 56, `golden_silver_horn_kings` 57, `hung_king_xviii` 58 (legendary: normal + foil + fullart); images exist in `data/cards/images/`, art records exist.
- Every option has `label` and `label_en`; the search step is private and always opens; skip id `skip`.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint .` (2 known errors), vitest unit + storybook (kill 6006/6007), `make build`, TODO audit (`python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md`) 0 errors.
- Agent golden regenerated only with owner approval: report if it fails.
- Explicit `git add` paths, never `.superpowers/` or `agent/lessons.md`; trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

See the spec's list; each item gets a test in the task that owns it (1, 3, 4 in Task 3; 2 in Task 3; 5 in Task 1).

---

### Task 1: Engine + sandbox API (v51)

**Files:** `internal/engine/deck_spells.go`, `internal/engine/effects.go` (EffectAPI signature for the filter), `internal/effects/sandbox.go`, `internal/effects/effects.go`; tests `internal/engine/deck_search_test.go`, `internal/effects/v51_api_test.go`.

- [ ] Tests first: filters each (name, contains, faction, tag, kind spell/trap/card), two filters → script error, unknown tag → script error, `deck_cards` in `can_activate` answers, elsewhere nil; `search` of a monster/trap/spell from `on_choice` of `destroyed`/`summoned`/`per_turn`/`graveyard`, refused in other hooks; RNG order unchanged for the existing Wayfinding test.
- [ ] Implement; keep existing environment/monster behaviour and tests green.
- [ ] Commit `feat(effects): filtered deck reads and monster searches, Lua API v51 (EFX-058)`.

### Task 2: Tags

**Files:** `internal/cards` (tag table, YAML `tags`, load errors), `internal/engine/types.go` (`Card.Tags`), `/api/cards`, `ui` (types, detail line "Lễ vật" via a tags list from `/api/cards` or a fixed label map from the server — follow how factions are served), `data/cards/myt.yaml` (tag the two shipped cards), `GLOSSARY.md` if English twins are pinned.

- [ ] Tests first: load ok, unknown tag error, token with tags error, `/api/cards` carries tags, UI detail line story/vitest.
- [ ] Commit `feat(cards): card tags and the Lễ vật set (EFX-058)`.

### Task 3: Cards

**Files:** `data/cards/myt.yaml`, `data/cards/effects/{kinh_duong_vuong,cao_lo,golden_silver_horn_kings,hung_king_xviii}.lua`, `data/cards/effects/taishang_laojun.lua` (+ its YAML effect), faction docs (`make faction-docs`); tests `internal/effects/deck_search_cards_test.go`, `internal/mcpserver/deck_search_test.go` (private step no leak).

- [ ] Tests first: each card's search (take and skip), step opens with only `skip` when the card is absent, Hung King XVIII gate (no Lễ vật → not legal; HP ≤ 2 → not legal) and pay 2 HP then pick, lethal battle → Kinh Duong Vuong opens nothing, Purple-Gold Gourd draws with Horn Kings on the field, Hung King's Offering's Hung King XVIII check matches the new card, agent sees no options of the human's step.
- [ ] Commit `feat(cards): Kinh Duong Vuong, Cao Lo, Horn Kings, Hung King XVIII; Taishang Laojun search (EFX-058)`.

### Task 4: Prompt and docs

**Files:** `internal/agent/claude.md.tmpl` (+ TestPrompt asserts), `CLAUDE.md` (v51 bullet; tags), `docs/decisions.md` (record with the newest), `TODO.md` (close `EFX-058`, update `CRD-010`/`CRD-013`/`CRD-016`), `docs/card-design.md`, `docs/HowToPlay.md` + `HowToPlayDialog` if they describe searches, `docs/TECHNICAL_OVERVIEW.md` (API, tags).

- [ ] Prompt asserts first; docs; all gates.
- [ ] Commit `docs: deck search from monsters and the Lễ vật set (EFX-058)`.
