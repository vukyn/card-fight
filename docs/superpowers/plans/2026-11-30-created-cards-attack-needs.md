# Created cards and attack conditions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** `ctx.create_card` with vanishing created cards (Lang Lieu), and `attack_needs` card data.
**Spec:** `docs/superpowers/specs/2026-11-30-created-cards-attack-needs-design.md`

## Review Focus
- A created card through every graveyard route (cast, End-phase discard, Lucky Rummage discard, destroy, sacrifice, Thu hồi to deck): never in `discard`, no Xuống mộ.
- `create` event's `hand_idx` for the opponent: cleared.
- `attack_needs` counting the unit itself: never.
- A unit whose condition is met by a token with the right name.

### Task 1: engine created cards
`internal/engine` (`types.go` `Card.Created`, `EvCreate`; `effects.go` `CreateInHand`; `battle.go` drop in `toGraveyard`/`destroy`; recall to deck; `view.go` hand_idx). Tests `internal/engine/created_test.go`.

### Task 2: Lua `create_card`, pool on the Runner
`internal/effects` (`Runner.SetCards`, sandbox `create_card`), `cmd/arena`, test helpers. Tests `internal/effects/create_card_test.go`.

### Task 3: `attack_needs`
`internal/cards` (parse), `internal/engine` (`attackActions`, view `attack_asleep`). Tests `internal/cards/attack_needs_test.go`, `internal/engine/attack_needs_test.go`.

### Task 4: Lang Lieu
`data/cards/myt.yaml`, script, art record, pins. Test in `internal/effects/lac_hong_test.go`.

### Task 5: UI, prompt, docs
`describeEvent` `create`, `boardEffects`/`handArrivals`, "Tạo ra" pill, "Đang ngủ" pill, `attack_needs` chip, prompt, HowToPlay, CLAUDE.md, TODO, decisions, register.
