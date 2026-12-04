# Cổ Tích: Rừng sâu (`CRD-011` section 1) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship the seven Rừng sâu cards and the Sói Con token; let an environment with an effect have no aura.

**Architecture:** One loader change (an aura-less environment with effects). Everything else is card data and Lua scripts on the existing API, following the shapes of the cards that use it today.

**Tech Stack:** Go 1.27.4, gopher-lua, YAML, React 19 + Chakra v3.

**Spec:** `docs/superpowers/specs/2026-12-04-deep-forest-design.md`

## Global Constraints

- **Cards:** MYT 72-78, faction `fairy_tale`. Ids: `big_bad_wolf`, `little_red_riding_hood`, `huntsman`, `grandmother`, `straw_house_pig`, `wood_house_pig`, `dark_forest`, plus the token `wolf_cub_token` (Wolf Cub / Sói Con, 2/1). Stats and rarities are as the spec table states.
- **Printings:** `normal` + `foil` for every card, plus `fullart` for the legendary and the epic environment; the token gets `normal`. Images exist in `data/cards/images/`, art records in `data/cards/art/`.
- **Private steps:**
  - they always open while a slot is free;
  - every option has `label` and `label_en`;
  - the skip id is `skip`, "Bỏ qua" / "Skip";
  - every summon uses the short form, so the player picks slot and stance.
- **Gates:**
  - `go test ./cmd/... ./internal/... -race` (never `./...`) and `gofmt -l internal cmd`;
  - `cd ui && npx tsc -b && npx eslint .` (2 known errors: CardArt.tsx, ShopPage.tsx);
  - vitest unit, then storybook (kill ports 6006/6007 after);
  - `make build`;
  - TODO audit with 0 errors.
- **Agent golden:** regenerate only in Task 2 (owner-approved for this set). Task 1 reports a failing golden, nothing more.
- **Commits:** stage explicit paths with `git add`; never `.superpowers/` or `agent/lessons.md`. Trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

The spec's five items. Task 1 tests all five.

---

### Task 1: Aura-less environment and the cards

**Files:**
- `internal/cards/cards.go` (environment validation);
- the aura readers, if a nil or zero aura needs care;
- `data/cards/myt.yaml`;
- `data/cards/effects/{big_bad_wolf,little_red_riding_hood,huntsman,grandmother,straw_house_pig,wood_house_pig,dark_forest}.lua`;
- `docs/factions/fairy_tale.md` (`make faction-docs`, and the Planned rows removed);
- the pool and number tests.

**Tests:** `internal/cards/env_no_aura_test.go` and `internal/effects/deep_forest_test.go`, plus an MCP no-leak test for Cô Bé's step in `internal/mcpserver/deep_forest_test.go`.

- [ ] **Write the tests first:**
  - Loader:
    - an environment with a `per_turn` effect and no aura loads;
    - one with neither aura nor effects fails;
    - the aura-less environment gives 0 ATK/DEF in battle and views.
  - Each card:
    - **Sói Già:** −4 DEF on its target in battle, floor 0, nothing on a direct attack; heal 2 on a kill it survives, none when it dies.
    - **Thợ Săn:** −2/−2.
    - **Bà Ngoại:** heal 3 on destroy.
    - **Cô Bé:** the step shows `hand` / `deck` as held, plus `skip`, and only `skip` with no Huntsman; a pick places with slot and stance; the opponent sees `options: []`.
    - **Pig chain:** straw → wood → brick, skip works, and a deck without the next pig shows only skip.
    - **Dark Forest:** `activate:env` is not listed with a full field; it places a 2/1 Wolf Cub in the picked slot and stance, once per turn.
    - A lethal battle opens no Bị phá step.
- [ ] Implement.
- [ ] Commit `feat(cards): Cổ Tích Rừng sâu cards and aura-less environments (CRD-011)`.

### Task 2: Prompt, golden and docs

**Files:**
- `internal/agent/claude.md.tmpl` (+ assert);
- the agent golden (regenerate);
- `CLAUDE.md` (spell paragraph: an environment with an effect may have no aura);
- `docs/decisions.md`;
- `TODO.md` (`CRD-011`, `CRD-017`);
- `docs/card-design.md`;
- `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, where they say an environment always gives a bonus.

- [ ] Prompt assert first; then the docs; then all gates.
- [ ] Commit `docs: Cổ Tích Rừng sâu (CRD-011)`.
