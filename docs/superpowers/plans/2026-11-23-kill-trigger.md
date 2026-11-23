# Tiêu diệt trigger and Legendary Dragon (`EFX-004`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the **Tiêu diệt** trigger (an attacking monster that destroys a monster) with a Lua `ctx.add_atk`, add ATK bonuses on field units, and give Legendary Dragon "Hiến tế (2)" and "Tiêu diệt: +1 ATK."

**Architecture:**
- Trigger `kill` → hook `on_kill`.
- The engine fires it after the defender's death effects and before `after_attack`.
- `ctx.add_atk` raises the source unit's `ATKBonus`, and battle uses the effective ATK.
- A live keyword feeds the agent, the UI and the guide.

**Tech Stack:** Go 1.27.4 + gopher-lua, React 19 + Chakra UI v3.

**Spec:** `docs/superpowers/specs/2026-11-23-kill-trigger-design.md`

## Global Constraints

- **Tiêu diệt:** fires only when this monster attacks and the battle destroys the defender while the attacker survives. It never fires on a direct attack, a mutual destruction (tie), or while defending. Token victims count.
- **Order in one attack:**
  1. battle;
  2. the destroyed defender's Bị phá, then Xuống mộ;
  3. the attacker's Tiêu diệt (`effect` event `Detail` `kill`);
  4. the `after_attack` self-destruct check.
- **Bonus:**
  - `Unit.ATKBonus int` (`json:"atk_bonus,omitempty"`). Effective ATK = `Card.ATK + ATKBonus`, capped at 99, used by every battle calculation, direct damage included.
  - The bonus is lost when the unit leaves the field. Graveyard and hand cards keep their base ATK.
- **Lua:** `on_kill(ctx)`. `ctx.add_atk(n)`: n an integer 1-9, allowed only in `on_kill` (a script error elsewhere). It raises the source unit's bonus, and does nothing if the unit is no longer on the field.
- **Event:** `buff` (Player owner, Card, Slot, Amount = ATK actually gained after the cap, Detail `atk`).
- **Keyword:** `kill` "Tiêu diệt", colour `keyword.kill` (deep pink), live, seventh. Explain: "Kích hoạt khi quái này tấn công và phá được một quái của đối phương."
- **Legendary Dragon data:** `cost: {sacrifice: 2}`; `effect: {trigger: kill, script: legendary_dragon.lua, text: "+1 ATK."}`.
- Never run `go test ./...`; use `go test ./cmd/... ./internal/...`. `gofmt -l internal cmd` must print nothing. Stage explicit paths. Never touch `agent/lessons.md`. The UI never evaluates rules.

## Review Focus

1. **A buffed monster attacking directly** deals its effective ATK. Test in Task 1.
2. **The cap:** at ATK 99 effective, `add_atk` gains 0 and **no `buff` event is emitted**. Test in Task 1 (`TestBonusCap`).
3. **A buffed monster that changes stance, or survives being attacked,** keeps its bonus. One that dies and is summoned again starts at the base. Test in Task 1.
4. **Tie with Tiêu diệt:** no buff, and no `effect` event for the dead attacker. Test in Task 1.

---

### Task 1: Engine, Lua and Legendary Dragon data

**Files:**
- `internal/cards/cards.go` (`TriggerKill = "kill"`)
- `internal/engine/types.go` (`Unit.ATKBonus`, `EvBuff`)
- `internal/engine/battle.go` (effective ATK, kill firing)
- `internal/engine/effects.go` (`OnKill`, `hookKill`, `AddATK` on the effect API with the source slot)
- `internal/effects/effects.go` + the ctx builder (`on_kill`, `ctx.add_atk`)
- `data/cards/basic.yaml`, `data/cards/effects/legendary_dragon.lua`
- every fake `Effects` in tests
- Tests: `internal/engine/kill_test.go` (new), `internal/effects/effects_test.go`, `internal/cards/cards_test.go`

**Interfaces:**
- Produces:
  - `engine.Effects.OnKill(api EffectAPI, owner PlayerID, card Card)`;
  - `EffectAPI.AddATK(n int) error`;
  - `(u *Unit) EffectiveATK() int`;
  - `EvBuff = "buff"`;
  - `cards.TriggerKill`.

- [ ] **Step 1: Write failing tests**
  - `TestKillFiresAfterDefenderDies`: the event order is `destroy` (defender) → the defender's effects → `effect` (`Detail` `kill`) → `buff`. The attacker's `ATKBonus` is 1.
  - `TestKillNotOnTieDirectOrDefending`: none of the three fires `OnKill`.
  - `TestKillOnToken`: destroying a token fires it.
  - `TestEffectiveATKInBattle`: a 9+2 attacker beats an 11-DEF defender by 0 (no change), and a direct attack deals 11.
  - `TestBonusCap`: base 98 + 5 → effective 99, with the `buff` Amount 1. A further kill at 99 emits no `buff`.
  - `TestBonusLostOffField`: the bonus is kept after a stance change and after surviving an attack. After the unit is destroyed and the card is summoned again, `ATKBonus` is 0, and the discard card has base ATK.
  - `TestKillBeforeAfterAttack`: an attacker with `after_attack` gets its buff event before its `self_destruct`.
  - Lua tests:
    - `add_atk` outside `on_kill` is a script error;
    - `add_atk(0)`, `add_atk(10)` and `add_atk(1.5)` are errors;
    - a trigger `kill` card whose script lacks `on_kill` is a load error.
  - Data test: Legendary Dragon has `Cost{Sacrifice: 2}` and trigger `kill`.
- [ ] **Step 2:** The tests fail.
- [ ] **Step 3:** Implement. Also update `TestShippedCardsHaveNoCost` (RUL-005), which now meets Legendary Dragon's price. Exempt it by id with a comment, or assert the dragon's exact price.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` passes and gofmt is clean.
- [ ] **Step 5:** Commit `feat: Tiêu diệt trigger, ATK bonus, Legendary Dragon effect`.

### Task 2: Keyword and agent

**Files:**
- `internal/cards/keywords.go` (+ test), `internal/server/keywords_test.go`
- `internal/agent/claude.md.tmpl` (+ `workdir_test.go`), `agent/strategy.md`
- `internal/mcpserver/tools.go` (`play` description)
- `internal/chat/prompt.go` (label for `buff`)

**Interfaces:** Produces the live keyword `kill`, seventh, with the exact copy.

- [ ] **Step 1: Write failing tests**
  - 7 live keywords, the seventh exact.
  - The endpoint returns 7.
  - The prompt contains "Tiêu diệt" and explains `atk_bonus` (effective ATK = `card.atk` + `atk_bonus`).
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement. Update the tests that pin six keywords.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat: Tiêu diệt keyword for the UI and the agent`.

### Task 3: UI, guide and docs

**Files:**
- `ui/src/types/game.ts` (`Unit.atk_bonus?: number`), `ui/src/theme/index.ts` (`keyword.kill`)
- the field card / board components and `CardDetail` (effective ATK + "+N" mark)
- `ui/src/utils/describeEvent.ts` (`buff` line, e.g. "Legendary Dragon được +1 ATK")
- UI keyword fixtures, `HowToPlayDialog` + stories
- `docs/HowToPlay.md`, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`EFX-004` done)

**Interfaces:** Consumes `unit.atk_bonus`, the `buff` event and the `kill` keyword.

- [ ] **Step 1: Write failing tests**
  - `describeEvent` turns a `buff` event into the line.
  - Story: a field unit with `atk_bonus: 2` shows 11 and a "+2" mark. Its detail shows "9+2".
  - Story: the Help Keywords tab has seven labels exactly.
  - The help trigger table includes the Tiêu diệt row.
  - The `keyword.kill` chip passes axe.
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement:
  - Both guides state the trigger and the order in the same words ("quái", "người sở hữu", "đối phương"; "kích hoạt").
  - `CLAUDE.md` documents `on_kill`, `ctx.add_atk`, `ATKBonus`, the `buff` event and the order.
  - `TODO.md`: `EFX-004` done (dated 2026-11-23, linking spec + plan).
- [ ] **Step 4:** Full gates:
  - `go test ./cmd/... ./internal/... -race`; gofmt;
  - `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`;
  - `make build`.
- [ ] **Step 5:** Commit `feat(ui): ATK bonus and Tiêu diệt in the UI and the guide`, then `docs: Tiêu diệt (EFX-004)`.
