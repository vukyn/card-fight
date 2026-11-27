# On-summon trigger and Baby Goblin (`EFX-039`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `summoned` trigger fired only by a Triệu hồi thường, and the card Baby Goblin that uses it.

**Architecture:** The summon apply path fires `on_summoned` through a new optional `engine.SummonEffects` after the existing summon order; the Lua runner adds the hook; Baby Goblin reuses Dragon Egg's private three-step script.

**Tech Stack:** Go engine + gopher-lua, React UI keyword plumbing.

**Spec:** `docs/superpowers/specs/2026-11-27-summon-trigger-design.md`

## Global Constraints

- Trigger id `summoned`, keyword label "Khi được Triệu hồi thường", colour token `keyword.summoned`, defined only in `internal/cards/keywords.go` (live, not `InText`); hook `on_summoned`.
- Fires only for `summon:*` (the event with `Normal: true`), never for `summon_card`, `summon_self`, tokens or effect placements.
- Order: existing summon order unchanged, then `effect` (`detail` `summoned`), then `on_summoned`; only while not game over and the same `*Unit` is in its slot.
- `on_summoned` may `offer`, `draw`, `summon_token`, `heal`, `damage`; `add_atk`, `add_counter`, `pay_hp`, `sacrifice*`, `summon_card`, `summon_self` raise.
- Optional interface `engine.SummonEffects{ OnSummoned(api EffectAPI, owner PlayerID, card Card) }`; never a new method on `engine.Effects`. Lua API comment v18.
- Baby Goblin: id `baby_goblin`, no 36, name `Baby Goblin`, name_vi `Goblin Con`, 1/1, common, faction `goblin`, effect `[{trigger: summoned, text: "Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck."}]`, script `baby_goblin.lua`, printings `normal`, `foil`, no image.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook` (known eslint error `ui/src/components/card/CardArt.tsx:20` only), `make build`.
- Never commit `.superpowers/`, `agent/lessons.md`; stage explicit paths.

## Review Focus

1. A Baby Goblin summoned by another Baby Goblin firing again (chain). Test in Task 1 and Task 3.
2. The trigger firing on a sacrifice summon before the sacrificed cards' Xuống mộ, or after a game-ending event. Test in Task 1.
3. The private source step leaking whether a Baby Goblin is in hand/deck to the agent. Test in Task 3.
4. The trigger firing for the opponent's view / a decision opening for the wrong seat. Test in Task 1.

---

### Task 1: Engine and loader — the `summoned` trigger

**Files:** `internal/cards/cards.go` (trigger rules), `internal/cards/keywords.go`, `ui/src/theme/index.ts` (token + `.text`/`.textOnDark`), `ui/src/fixtures/keywords.ts`, `internal/engine/` (`TriggerSummoned`, `SummonEffects`, `hookSummoned`, fire in the summon apply path), tests in `internal/engine/summoned_test.go`, `internal/cards/*_test.go`, `internal/server/keywords_test.go` (count +1), `internal/cards/keywords_test.go`.

- [ ] Failing tests: `TestSummonedFiresOnNormalSummon` (fake `SummonEffects`, events end `summon` … `effect` detail `summoned`, hook called once with owner + card); `TestSummonedAfterSacrificedGraveyard` (Hiến tế summon: sacrificed `Xuống mộ` effect events come before the `summoned` effect); `TestSummonedNotOnEffectSummon` (`summon_card`, `summon_self`, `summon_token` never call it); `TestSummonedNotWithoutTrigger`; `TestSummonedNoInterfaceNoCall`; loader: `summoned` on a spell/trap is a load error; keyword `summoned` live with label/colour.
- [ ] Run, fail; implement; run all Go tests; commit `feat(engine): summoned trigger fired by a Triệu hồi thường (EFX-039)`.

### Task 2: Lua runner — `on_summoned`

**Files:** `internal/effects/effects.go` (hook consts, `knownHooks`, `triggerHooks`), `internal/effects/sandbox.go` (v18 comment, permissions), runner `OnSummoned`, `var _ engine.SummonEffects = (*Runner)(nil)`; tests `internal/effects/summoned_test.go`.

- [ ] Failing tests: hook loads for a `summoned` card, missing hook / extra hook are load errors; `TestSummonedHookPermissions` (offer, draw, summon_token, heal, damage allowed; add_atk, add_counter, pay_hp, sacrifice, sacrifice_self, summon_card, summon_self raise); an offer from `on_summoned` opens after the summon action.
- [ ] Run, fail; implement; run all Go tests; commit `feat(effects): Lua API v18 on_summoned (EFX-039)`.

### Task 3: Baby Goblin, agent, UI and docs

**Files:** `data/cards/basic.yaml` (no 36), `data/cards/effects/baby_goblin.lua`, pool pins in `internal/cards/cards_test.go` (35 → 36, rename `ThirtyFive` → `ThirtySix`) and `internal/cards/factions_test.go`, tests `internal/effects/baby_goblin_test.go`, `internal/mcpserver/baby_goblin_test.go`, `internal/agent/claude.md.tmpl` + `TestPromptBabyGoblin`, `ui/src/components/help/HowToPlayDialog.stories.tsx` (Keywords list), `docs/HowToPlay.md` + `ui/src/components/help/HowToPlayDialog.tsx`, `CLAUDE.md` (v18 bullet, trigger + card paragraph, keyword count, pool test name), `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`EFX-039` done; new open `EFX-050` phase-start trigger; Baby Goblin row in `EFX-033` shipped), `docs/decisions.md` (`EFX-039` record).

- [ ] Failing tests: `TestBabyGoblinTextMatchesData`; `TestBabyGoblinSummonsFromHand` / `FromDeck` (deck reshuffles); `TestBabyGoblinSkip`; `TestBabyGoblinNoChain` (the second pup's arrival opens no decision); `TestBabyGoblinOpensWithNoneLeft` (only `Bỏ qua`); `TestBabyGoblinNoSlotNoOffer`; `TestBabyGoblinPrivateStepNoLeak` (agent never sees the human's options); `TestPromptBabyGoblin`.
- [ ] Run, fail; implement; run every gate; TODO audit `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` clean; commit `feat(cards): Baby Goblin; docs (EFX-039)`.
