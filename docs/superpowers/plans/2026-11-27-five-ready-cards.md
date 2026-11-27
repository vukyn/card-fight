# Five ready cards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship Dragon Scale Armor, Dragon Heart, Goblin Axe, Goblin Rally and Knighting Ceremony (no 39-43) with art.

**Architecture:** Data + Lua scripts on the existing API; no engine change.

**Tech Stack:** Go 1.27.4, gopher-lua.

**Spec:** `docs/superpowers/specs/2026-11-27-five-ready-cards-design.md`

## Global Constraints

- Card fields, texts and behaviours exactly as the spec's table. Numbers 39-43 after `sylvan_sovereign` (38). Pool pins → 43 cards (`TestBasicPoolHasFortyThreeCardsNormalFirst`, `TestShippedDataLoads`, `TestFactionLoaded`).
- Art: copy from `/private/tmp/claude-501/-Users-vuky10-vukyn-repo-pet-platform/25e4d0d1-d6de-4e58-9e45-9c08b4dcbd34/scratchpad/art5/<id>.webp` to `data/cards/images/<id>.webp`, `image:` on both printings, a Vietnamese record per card.
- No engine / sandbox / API change. If a behaviour cannot be written with today's API, stop and report.
- Private steps open whenever a slot is free and never leak hand/deck contents to the other seat.
- Go tests `go test ./cmd/... ./internal/...` (never `./...`); UI `make test-web`, `make build-storybook`.
- Stage explicit paths only; never commit `agent/lessons.md`, `.superpowers/`, `ui/node_modules`.

## Review Focus

1. Goblin Rally with fewer than two Goblins in the deck: summons what exists, then only `Bỏ qua`; the opponent's view of both steps has no options — Task 2 test.
2. Goblin Rally's id list matches every Phe Goblin card in the pool except King/Queen — Task 2 test.
3. Dragon Heart / Knighting Ceremony with two eligible units pick the right slot; the gate is closed with none — Task 2 tests.
4. Equips only target their faction and never a token — Task 1 test.
5. Goblin Rally's deck take reshuffles (summon_card from deck) and places in defense — Task 2 test.

---

### Task 1: Equips + all art
Files: `data/cards/basic.yaml` (39 `dragon_scale_armor`, 41 `goblin_axe`; image lines for all five once their cards exist — add the three instants' entries in Task 2), five webps, five art records, `internal/cards` tests (`TestDragonScaleArmorLoaded`, `TestGoblinAxeLoaded`), engine/effects test that each equip targets only its faction (`TestFactionEquipsTarget`). Commit `feat(cards): Dragon Scale Armor, Goblin Axe, art for five cards`.

### Task 2: Three instants
Files: `data/cards/basic.yaml` (40, 42, 43 with images), `data/cards/effects/{dragon_heart,goblin_rally,knighting_ceremony}.lua`, `internal/effects/five_cards_test.go` (`TestDragonHeart*`, `TestGoblinRally*` incl. ids-pin, under-two, skip, reshuffle, defense, `TestKnightingCeremony*`, `TestFiveCardsTextMatchesData`), `internal/mcpserver` `TestGoblinRallyPrivateStepNoLeak`, pool/faction pins → 43. Commit `feat(cards): Dragon Heart, Goblin Rally, Knighting Ceremony`.

### Task 3: Prompt, rules text, docs
`internal/agent/claude.md.tmpl` + prompt test, `docs/HowToPlay.md` + `HowToPlayDialog.tsx` (same lines), `CLAUDE.md` (cards paragraph, pool pin name), `TODO.md` (rows in `EFX-032`/`033`/`035` shipped 2026-11-27, index summaries updated, items stay open) + `docs/decisions.md` progress note. TODO audit 0/0. Commit `docs: five ready cards`.
