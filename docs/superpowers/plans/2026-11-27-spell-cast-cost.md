# Spell cast cost (EFX-042) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An instant spell's `on_cast` may `pay_hp`, its cast decision's `on_choice` may `add_counter(kind, slot)` on an own unit, and `can_cast` may read `own_field()` (Lua API v16).

**Architecture:** The engine (`internal/engine/effects.go`) enforces every permission itself; the sandbox (`internal/effects/sandbox.go`) mirrors the guard with a script error. Nothing changes in cast flow (`cast.go`): `on_cast` already runs with `hook: hookCast, trigger: TriggerCast`, the gate with `hookCastGate`, and a cast decision's `on_choice` with `hookChoice` + `TriggerCast`.

**Tech Stack:** Go 1.27.4, gopher-lua.

**Spec:** `docs/superpowers/specs/2026-11-27-spell-cast-cost-design.md`

## Global Constraints

- `pay_hp(n)`: allowed in `on_activate` (unchanged) and `on_cast`; everywhere else a script error, **`on_choice` of a cast decision included**. Same rules: n integer 1-99 (`maxHPPayment`), owner HP must be > n, `cost` event `detail` `hp`.
- `add_counter(kind, slot)` (two args): only `on_choice` with trigger `cast`. `slot` = an own unit (tokens count); empty / out-of-range / non-integer slot, unknown kind, other hook or trigger = script error. At `MaxCounters` (2): no change, no event. Event = existing `EvCounter` (player owner, card = the unit, slot, amount = new count, detail = kind).
- `add_counter(kind)` (one arg) unchanged: `kill` / `turn_end`, source unit. One-arg in a cast choice = script error; two-arg in `kill` / `turn_end` = script error.
- `own_field()` additionally allowed in `can_cast` (engine `OwnField` answers there too).
- The engine enforces each rule itself, never only the sandbox.
- Lua API **v16**. No card ships. Go tests: `go test ./cmd/... ./internal/...`, never `./...`.
- Stage explicit paths only; never commit `agent/lessons.md` or `.superpowers/`.

## Review Focus

1. A spell that pays HP when HP == n must be refused (script error in `on_cast`), HP unchanged, no `cost` event — test in Task 1 (engine) and Task 2 (sandbox).
2. `add_counter(kind, slot)` on an **opponent's** slot (the slot index exists on their side) must fail, not touch their unit — Task 1 test.
3. A unit already at 2 of a kind: no event, count stays 2 — Task 1 test.
4. Hook matrix: `pay_hp` from `on_choice` with trigger `cast` must raise (the most tempting widening) — Task 2 test.
5. `own_field()` still raises in `on_field`, `on_attack`, `on_cast` and the trigger hooks after the gate widening — Task 2 test (update `TestOwnFieldOnlyInChoiceAndGate`).

---

### Task 1: Engine permissions

**Files:**
- Modify: `internal/engine/effects.go` (`EffectAPI` interface near `AddCounter`; `OwnField`, `AddCounter`, `PayHP`)
- Test: `internal/engine/cast_test.go` (new tests), `internal/engine/own_field_test.go` (`TestOwnFieldNilElsewhere` loses `hookCastGate` if it lists it)
- Any test fake implementing `EffectAPI` that breaks on the new method.

**Interfaces:**
- Produces: `EffectAPI.AddCounterAt(kind string, slot int) error` — `ErrBadCounter`-wrapped error unless `a.hook == hookChoice && a.trigger == TriggerCast`, kind valid, `0 <= slot < len(fields[owner])` and that slot holds a unit. Game over: return nil, no change. Cap: nil, no event.
- Produces: `PayHP` accepts `a.hook == hookActivate || a.hook == hookCast` (error text: `only allowed in on_activate or on_cast`).
- Produces: `OwnField` answers in `hookCastGate` too.

- [ ] **Step 1: Write failing tests** in `internal/engine/cast_test.go`, driving the API directly with `effectAPI{g: g, hook: ..., owner: 0, card: instant(...), slot: -1, trigger: TriggerCast}` (same package):
  - `TestPayHPInCast`: hook `hookCast`, HP 30, `PayHP(3)` → nil, HP 27, last event `EvCost` amount 3 detail `hp`. HP 3, `PayHP(3)` → error wrapping `ErrBadPayment`, HP 3, no new event.
  - `TestPayHPRefusedInCastChoice`: hook `hookChoice`, trigger `TriggerCast` → `ErrBadPayment`, HP unchanged.
  - `TestAddCounterAtInCastChoice`: own unit in slot 1 (a token in slot 2 too) → `AddCounterAt("growth", 1)` nil, `Counters["growth"] == 1`, event `EvCounter` slot 1 amount 1 detail `growth`; token slot 2 works; third call on slot 1 after reaching 2 → nil, count 2, no event.
  - `TestAddCounterAtRefused`: each → `ErrBadCounter` and no change: wrong hook (`hookCast`, `hookKill`), wrong trigger (`hookChoice` + `TriggerPerTurn`), unknown kind, slot -1, slot `MaxField`, empty own slot, a slot empty on the owner's side but filled on the opponent's.
  - `TestOwnFieldInCastGate`: `hookCastGate` lists the owner's units.
- [ ] **Step 2: Run** `go test ./internal/engine/ -run 'PayHPInCast|PayHPRefusedInCastChoice|AddCounterAt|OwnFieldInCastGate'` → compile failure / FAIL.
- [ ] **Step 3: Implement** the three changes. `AddCounterAt` shares the increment/event code with `AddCounter` (extract a helper over `*Unit, slot`). Add `AddCounterAt` to every `EffectAPI` implementer/fake the compiler names.
- [ ] **Step 4: Run** `go test ./internal/engine/...` → PASS (fix `TestOwnFieldNilElsewhere` only by removing `hookCastGate` from its "nil" list).
- [ ] **Step 5: Commit** `feat(engine): pay HP in a cast, counter on a chosen unit, own field in the cast gate (EFX-042)`.

### Task 2: Sandbox API v16 + docs

**Files:**
- Modify: `internal/effects/sandbox.go` (v16 comment after v15; `add_counter`, `pay_hp`, `own_field`)
- Test: `internal/effects/extra_test.go` (`TestPayHPOnlyInOnActivate` → rename `TestPayHPOnlyInActivateAndCast`), `internal/effects/counters_test.go` (`TestAddCounterRaisesOutsideKillAndTurnEnd` stays for the one-arg form), new `internal/effects/cast_cost_test.go`, the `own_field` hook test (`TestOwnFieldOnlyInChoiceAndGate`)
- Docs: `CLAUDE.md` ("Narrow API (v15)" → v16; the `add_counter`, `pay_hp`, `own_field`, `on_cast` bullets; guard test names), `docs/TECHNICAL_OVERVIEW.md` (a `Lua API v16` line after v15), `TODO.md` + `docs/decisions.md` (close `EFX-042`, open `EFX-049`)

**Interfaces:**
- Consumes: Task 1's `AddCounterAt(kind string, slot int) error`, widened `PayHP`, `OwnField`.
- `add_counter` dispatches on `L.GetTop()`: 1 → today's path; 2 → `slot := intArg(L, "add_counter", 2, "slot", 0, maxSlot)`, guard `hook == hookChoice && trigger == cards.TriggerCast` else `L.RaiseError("add_counter(kind, slot) is only allowed in on_choice of a cast effect, ...")`, then `api.AddCounterAt`; any other count → arg error. One-arg form in a cast choice keeps raising through today's guard.

- [ ] **Step 1: Write failing tests** in `internal/effects/cast_cost_test.go` (use `spellCard()` / `castLoadErr` / `loadTriggers` helpers already in the package):
  - `TestPayHPInOnCast`: an `on_cast` that calls `ctx.pay_hp(3)` at HP 30 → HP 27; at HP 3 → logged script error, HP 3.
  - `TestPayHPRaisesInCastChoice`: `on_cast` offers, `on_choice` calls `pay_hp(1)` → script error, HP unchanged.
  - `TestAddCounterSlotInCastChoice`: Whelp-like unit on slot 0; spell offers, `on_choice` calls `ctx.add_counter("growth", 0)` → counter 1.
  - `TestAddCounterSlotArgsValidated`: in a cast choice, `("growth", -1)`, `("growth", 1.5)`, `("growth", "0")`, `("nope", 0)`, an empty slot, three args, and one-arg `("growth")` each raise.
  - `TestAddCounterSlotRaisesOutsideCastChoice`: two-arg form raises in `on_kill`, `on_turn_end`, `on_cast`, `on_choice` of a `per_turn` decision, `can_cast`.
  - `TestOwnFieldInCanCast`: `can_cast` returning `#ctx.own_field() > 0` → false on an empty field, true with a unit.
  - Update `TestPayHPOnlyInActivateAndCast` (pay_hp raises everywhere else) and the `own_field` hook test (allowed in `can_cast`; still raises in `on_field`, `on_attack`, `on_cast`, trigger hooks).
- [ ] **Step 2: Run** `go test ./internal/effects/ -run 'PayHP|AddCounterSlot|OwnField'` → FAIL.
- [ ] **Step 3: Implement** the sandbox changes and the v16 comment: `// Lua API v16: v15 plus ctx.pay_hp(n) in on_cast, ctx.add_counter(kind, slot) (on_choice of a cast decision only: an own unit, tokens included) and ctx.own_field() in can_cast.`
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/...` and `go vet ./cmd/... ./internal/...` → PASS.
- [ ] **Step 5: Docs.** `CLAUDE.md` bullets as in Global Constraints, new guard names listed. `TODO.md`: move `EFX-042` out of Not done (index row `done`, closed 2026-11-27), full record to `docs/decisions.md` under `EFX-042`; Tim rồng row → "`EFX-042` shipped (`add_counter(kind, slot)` in a cast choice; gate on `own_field()`)", Long mộ row → "`EFX-042` shipped (`pay_hp` in `on_cast`); gate needs `EFX-049`"; new open `EFX-049` "A cast gate cannot read the owner's public graveyard (Long mộ needs a Phe Rồng monster there)". Run `awk '/^## Not done/{f=1;next} /^## /{f=0} f && /^- \[x\]/' TODO.md` → nothing.
- [ ] **Step 6: Commit** `feat(effects): Lua API v16, pay_hp in on_cast, add_counter(kind, slot), own_field in can_cast (EFX-042)`, staging explicit paths.
