# Exposed face-down cards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans.

**Spec:** `docs/superpowers/specs/2026-12-01-exposed-sets-design.md`

## Review Focus
- An exposed card that is then destroyed by Gust or fires: no stale `exposed` on a new card in the same zone.
- Mị Châu stolen (control change) exposes the controller's side, not the owner's.
- The agent's own exposed set card is not masked in its reasons; an unexposed one still is.
- A set made while exposed logs exactly one `expose`; hiding then re-exposing logs again.
- A negated Hoả Nhãn Kim Tinh reveals nothing.

### Task 1: engine
`Card.ExposesSets`, `SpellSlot.Shown` / `ExposeLogged` / view `Exposed`, `exposed(p)`, `visibleSet`, `Game.side`,
`SpellCards`, `EvExpose` at the end of `Apply` (`logExposures`), `SummonTrapRevealSets` in `resumeSummon`.
Tests `internal/engine/expose_test.go`.

### Task 2: cards and Lua
`exposes_sets` parse (monsters only), sandbox `reveal_sets = true` result, v55. Tests in `internal/cards`, `internal/effects`.

### Task 3: mask
`internal/match/mask.go` treats an exposed face-down card as public. Test in `internal/match`.

### Task 4: My Chau, Fiery Golden Eyes
Data, scripts, art records, pins, card tests, MCP no-leak test for an unexposed set.

### Task 5: UI, prompt, docs
SpellZone "Lộ" pill and name, `describeEvent` `expose`, prompt, HowToPlay, CLAUDE.md, TODO, decisions, register.
