# Wolf Pup and Stone Golem Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give Wolf Pup and Stone Golem their Bị phá effects (EFX-030, EFX-031) with the existing Lua API.

**Architecture:** Card data + two Lua scripts + one token; no engine or API change (API stays v11). Wolf Pup copies Dragon Egg's private-step pattern in one step; Stone Golem summons tokens directly in `on_destroyed`.

**Tech Stack:** Go 1.27.4, gopher-lua scripts in `data/cards/effects/`, YAML card data.

**Spec:** `docs/superpowers/specs/2026-11-26-wolf-golem-design.md`

## Global Constraints

- Wolf Pup text: `Triệu hồi ĐB 1 Wolf Pup khác từ deck.` trigger `destroyed`.
- Stone Golem text: `Triệu hồi ĐB 2 token "Đá vụn" 0/2 ở thế Phòng thủ (nếu còn ô trống).` trigger `destroyed`.
- Wolf Pup decision: `private = true`, step `summon`, opens whenever the owner has a free slot (even with no pup in the deck); ids `attack:<slot>`, `defense:<slot>`, `skip`; labels `Tấn công, ô N`, `Phòng thủ, ô N`, `Bỏ qua` (N = slot+1); `skip` last.
- Token `rubble_token`: name `Đá vụn`, atk 0, def 2, printings `normal`, `fullart`, `colorless`, `manga` in that order, **no `image`**; no art record.
- Golem tokens: `defense`, the lowest two free slots, no decision.
- Go tests: `go test ./cmd/... ./internal/... -race` (never `./...`). `gofmt -l internal cmd` empty.
- Never touch `agent/lessons.md`. Stage explicit paths only.
- Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Under heavy machine load the 50 ms Lua deadline can fail tests with "context deadline exceeded" (`EFX-037`); rerun before debugging.

## Review Focus

1. Wolf Pup destroyed with no Wolf Pup left in the deck: the decision still opens (private), only `Bỏ qua`.
2. Wolf Pup destroyed with a full field otherwise: its own slot is free, so the decision opens.
3. Wolf Pup sacrificed (Hiến tế) or discarded: no effect, no decision.
4. Stone Golem with exactly one free slot (its own): one token, no error.
5. The opponent's view of the Wolf Pup decision carries `options: []` and no deck information.

---

### Task 1: Card data, scripts and Go tests

**Files:**
- Modify: `data/cards/basic.yaml` (`wolf_pup`, `stone_golem`, `tokens:`)
- Create: `data/cards/effects/wolf_pup.lua`, `data/cards/effects/stone_golem.lua`
- Create: `internal/effects/wolf_golem_test.go`
- Modify as needed: `internal/cards/cards_test.go`, other tests that pin the list of effect cards or tokens (find them by running the suite)
- Maybe: `internal/mcpserver/*_test.go` (one private no-leak test for Wolf Pup)

**Interfaces:** consumes the v11 Lua API (`offer`, `free_slots`, `has_card`, `summon_card`, `summon_token`) and the test harnesses already in `internal/effects` (see `dragonegg_test.go`, `healers_test.go`, `elves_test.go`).

- [ ] **Step 1: Write failing tests** in `internal/effects/wolf_golem_test.go`:
  - `TestWolfGolemTextMatchesData`: both cards' `effects.list` is exactly one `destroyed` effect with the Global Constraints text; `rubble_token` loads with name `Đá vụn`, 0/2, the four printings in order, empty images.
  - `TestWolfPupSummonsFromDeck`: pup destroyed in battle, deck holds a pup; the owner's decision is private, options are `attack:<s>`/`defense:<s>` for every free slot plus `skip` last; `choose:defense:<s>` puts a Wolf Pup there in defense, the deck shrinks by one, events include `summon` with `from: "deck"` then `shuffle`.
  - `TestWolfPupNoPupInDeckOnlySkip`: deck without a pup -> the decision still opens, options exactly `[skip]`.
  - `TestWolfPupOwnSlotCountsFree`: the other four slots full -> the decision opens with the pup's old slot only.
  - `TestWolfPupSkip`: `choose:skip` moves nothing.
  - `TestWolfPupSacrificedNoEffect`: used as Hiến tế -> no decision.
  - `TestWolfPupDecisionHiddenFromOpponent`: the opponent's view has `private: true`, `options: []`.
  - `TestStoneGolemTwoRubbleTokens`: Golem destroyed with ≥2 free slots -> two `rubble_token` units in defense in the lowest two free slots, no decision opened.
  - `TestStoneGolemOneSlotOneToken`: only the Golem's own slot free -> exactly one token there.
  - `TestStoneGolemSacrificedNoTokens`: used as Hiến tế -> no tokens.
- [ ] **Step 2: Run** `go test ./internal/effects/ -run 'WolfGolem|WolfPup|StoneGolem' -race` — FAIL.
- [ ] **Step 3: Implement** the YAML and the two scripts as the spec says (Wolf Pup script mirrors `dragon_egg.lua`'s first step, one step only; Golem loops `free_slots` up to 2). Header comment in each script, as in `dragon_egg.lua`.
- [ ] **Step 4: Run** the focused tests, then the full Go suite and `gofmt -l internal cmd`; fix tests elsewhere that pin the old card list (e.g. a "plain card" picker that may now pick Wolf Pup or Stone Golem; filter them out the way `TestGoblinScoutTextMatchesBehaviour` filters by `Cost`/`Undying`).
- [ ] **Step 5: Commit** `feat(cards): Wolf Pup and Stone Golem Bị phá effects (EFX-030, EFX-031)`.

### Task 2: Agent prompt, rules text and records

**Files:**
- Modify: `internal/agent/claude.md.tmpl`, `internal/agent/workdir_test.go` (`TestPromptWolfGolem`)
- Modify: `docs/HowToPlay.md`, `ui/src/components/help/HowToPlayDialog.tsx` (same lines, near Elf Archer / Treant)
- Modify: `CLAUDE.md` (a **Wolf Pup and Stone Golem** paragraph after Battle Mage, spec/plan paths; Triệu hồi ĐB users list; guards), `TODO.md` (rows `EFX-030`/`EFX-031` done, open entries removed, card-pool Done paragraph updated, fix the wrong "has_card in on_destroyed" advice by removal), `docs/decisions.md` (`## EFX-030`, `## EFX-031` records, newest-first order like the others)

- [ ] **Step 1: Failing test** `TestPromptWolfGolem`: CLAUDE.md contains `Wolf Pup`, `choose:attack:<ô>`, `choose:defense:<ô>`, `choose:skip`, `Bỏ qua`, `Stone Golem`, `Đá vụn`, `0/2`, `Phòng thủ`.
- [ ] **Step 2: Implement** the prompt lines (Wolf Pup: private decision, only `Bỏ qua` when the deck has no pup, Hiến tế/discard do not trigger; Golem: compulsory tokens, Đá vụn vanishes when destroyed, good Hiến tế fodder), the rules lines in both rules files, and the records.
- [ ] **Step 3: Verify** `go test ./internal/agent/ -race`; `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit`; `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` clean.
- [ ] **Step 4: Commit** `docs(cards): Wolf Pup and Stone Golem rules, prompt and records`.
