# Binding Roots: targeting and the attack lock — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An effect can list the opponent's field monsters and lock one out of attacking until the end of its owner's next turn; Binding Roots (no 45) ships with it.

**Architecture:** The engine owns the lock (`Unit.AttackLockTurn`, read by `attackActions` and by the views); two Lua calls expose it (`ctx.opp_field()`, `ctx.lock_attack(slot)`, API v21); the card script builds a public decision like Gust. The UI and MCP only read `legal` and the new `attack_locked` view flag.

**Tech Stack:** Go (engine, gopher-lua sandbox, MCP), React 19 + Chakra v3 + Vitest/Storybook.

**Spec:** `docs/superpowers/specs/2026-11-27-binding-roots-design.md`

## Global Constraints

- Lua API comment becomes **v21**; both new calls are in it.
- Lock expiry: `AttackLockTurn = g.turn + 1`; active while `g.turn <= AttackLockTurn`.
- `lock_attack` only in `on_choice` with trigger `cast`; `opp_field` only in `choice_options`, `on_choice`, `can_activate`, `can_cast`.
- View flag JSON name `attack_locked` (omitted when false); event type `lock`, `detail` `"attack"`, `player` = the locked unit's owner.
- Card: `binding_roots`, no 45, `Binding Roots` / `name_vi: Rễ Quấn`, spell instant, rare, faction forest, text `"Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ."`, printings `normal` + `foil` with `binding_roots.webp`.
- Pill label `Bị trói`; accessible text `Không tấn công được đến hết lượt tới`.
- Run Go tests as `go test ./cmd/... ./internal/...` (never `./...`).

## Review Focus

1. A lock set in the caster's turn T must still block in turn T+1 and be gone in T+2 (the caster's next turn included). Test in Task 1.
2. A locked unit with `ExtraAttacks` or Bay must get no `attack:*` at all, direct included. Test in Task 1.
3. A Bất tử save keeps the lock; any leave-and-return (Thu hồi, then a new summon) starts unlocked. Test in Task 1.
4. The gate must refuse when every opponent unit is already locked, so a second Binding Roots is never cast for nothing. Test in Task 3.
5. The agent's own locked unit: the view shows `attack_locked` and `legal` has no attack for it. Test in Task 4.

---

### Task 1: Engine lock, views, event and EffectAPI calls

**Files:**
- Modify: `internal/engine/types.go` (`Unit`, event types)
- Modify: `internal/engine/actions.go:315` (`attackActions`)
- Modify: `internal/engine/view.go:60-70` (view copies)
- Modify: `internal/engine/effects.go` (`EffectAPI`, `FieldUnit`, `OwnField`, new `OppField`, `LockAttack`, `ErrBadLock`)
- Modify: `internal/effects/effects_test.go` (`recAPI` stubs so the package compiles)
- Test: `internal/engine/attack_lock_test.go` (new)

**Interfaces:**
- Produces:
  - `Unit.AttackLockTurn int` (`json:"-"`)
  - `Unit.AttackLocked bool` (`json:"attack_locked,omitempty"`, set only on view copies)
  - `EvLock EventType = "lock"`
  - `FieldUnit.AttackLocked bool`
  - `EffectAPI.OppField() []FieldUnit`
  - `EffectAPI.LockAttack(slot int) error`
  - `var ErrBadLock = errors.New("bad lock_attack")`
  - unexported `func (g *Game) attackLocked(u *Unit) bool { return g.turn <= u.AttackLockTurn }`

- [ ] **Step 1: Write the failing tests** in `internal/engine/attack_lock_test.go`. Use `setup(t)` (seat 0 current, turn 3), `g.setField`, `unit(...)`, `castAPI(g, hook, trigger)` (owner 0):

```go
func TestLockAttackBlocksThroughOpponentsNextTurn(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(3, 3, StanceAttack, 1))
	if err := castAPI(g, hookChoice, TriggerCast).LockAttack(0); err != nil { t.Fatal(err) }
	u := g.fields[1][0]
	if u.AttackLockTurn != 4 { t.Fatalf("lock turn %d, want 4", u.AttackLockTurn) }
	e := g.log[len(g.log)-1]
	if e.Type != EvLock || e.Player != 1 || *e.Slot != 0 || e.Detail != "attack" || e.Card.ID != u.Card.ID { t.Fatalf("event %+v", e) }
	if !g.View(0).Opp.Field[0].AttackLocked || !g.View(1).Me.Field[0].AttackLocked { t.Fatal("views miss attack_locked") }
	// g.Apply(0, "end_turn"); g.Apply(1, "to_battle"): no LegalActions(1) id has prefix "attack:0:".
	// g.Apply(1, "end_turn"); g.Apply(0, "end_turn"); g.Apply(1, "to_battle") (turn 6): "attack:0:" is back
	// and g.View(1).Me.Field[0].AttackLocked is false. Seat 0's field is empty, so the attack is "attack:0:direct".
}
```

  Add these tests too:
  - `TestLockAttackCoversExtraAndFlyingDirect`: the locked unit has `ExtraAttacks = 1` and `Card.Flying = true`, and the opponent field is non-empty. Assert no action id starts with `attack:0:`, and that changing stance stays legal.
  - `TestLockAttackKeptByUndyingGoneOnLeave`:
    - a Bất tử save leaves the same `*Unit` with its `AttackLockTurn`;
    - a unit placed fresh in that slot has `AttackLockTurn == 0`.
  - `TestLockAttackRefused`: a table of cases, each expecting `errors.Is(err, ErrBadLock)` with no state change and no new log entry:
    - hook `hookCast`;
    - trigger `TriggerPerTurn`;
    - an empty slot;
    - slot `-1` and slot `MaxField`.
  - `TestLockAttackAfterGameOverNoop`: after `g.over = true`, it returns nil and sets nothing.
  - `TestOppFieldListsOpponentUnits`: the entries' slot, id, name, def and faction match `OwnField` for seat 1. A token's faction is `""`. `AttackLocked` is set on a locked unit. It returns `nil` in `hookCast` / `hookField`.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/engine/ -run 'LockAttack|OppField'`
Expected: compile errors (`LockAttack`, `EvLock`, `OppField` undefined).

- [ ] **Step 3: Implement**
  - `attackActions`: `continue` when `g.attackLocked(u)`.
  - `side()` in `view.go`: `c.AttackLocked = g.attackLocked(u)`.
  - `OppField`: the same hook guard and entry building as `OwnField`, on `g.fields[other(a.owner)]`. Factor the loop into one helper both call, and fill `AttackLocked` there.
  - `LockAttack` checks, in this order:
    1. the hook is `hookChoice` with trigger `TriggerCast`, else `ErrBadLock`;
    2. `g.over` returns nil;
    3. the owner is valid, the slot is in range and the slot is non-nil, else `ErrBadLock`.

    Then it sets `AttackLockTurn = g.turn + 1` and emits the event.
  - Add `OppField` and `LockAttack` stubs to `recAPI` in `internal/effects/effects_test.go`:
    - fields `oppField []engine.FieldUnit`, `locked []int`, `lockErr error`;
    - `LockAttack` appends to `locked` unless `lockErr` is set.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/engine/ ./internal/effects/`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(engine): attack lock and opponent field read (EFX-038, EFX-046)`

---

### Task 2: Lua calls `ctx.opp_field()` and `ctx.lock_attack(slot)` (API v21)

**Files:**
- Modify: `internal/effects/sandbox.go` (the API comment at line ~60, the `own_field` block at ~501, a new `opp_field` and `lock_attack`)
- Test: `internal/effects/lock_api_test.go` (new)

**Interfaces:**
- Consumes: `EffectAPI.OppField`, `EffectAPI.LockAttack`, `FieldUnit.AttackLocked`, `recAPI.oppField/locked/lockErr` (Task 1).
- Produces:
  - Lua `ctx.opp_field()` returns entries `{slot, id, name, def, faction, attack_locked}`;
  - `ctx.own_field()` entries gain `attack_locked`;
  - Lua `ctx.lock_attack(slot)`.

- [ ] **Step 1: Write the failing tests** in `lock_api_test.go`, with inline scripts and `recAPI`, following `own_field_test.go`:
  - `TestOppFieldInChoiceAndGates`:
    - `opp_field()` in `choice_options`, `on_choice`, `can_activate` and `can_cast` sees the `recAPI.oppField` entries, with `attack_locked` read back as a Lua boolean;
    - in `on_cast`, `on_destroyed` and `on_field` it raises (the log contains `opp_field is only allowed`).
  - `TestOwnFieldCarriesAttackLocked`.
  - `TestLockAttackOnlyInCastChoice`:
    - `ctx.lock_attack(1)` in a cast's `on_choice` gives `locked == []int{1}`;
    - in `on_cast` and in a `per_turn` `on_choice` it raises, and `locked` stays empty.
  - `TestLockAttackArgsValidated`: each of these raises, with nothing locked:
    - `lock_attack()`;
    - `lock_attack("1")`;
    - `lock_attack(1.5)`;
    - `lock_attack(-1)`;
    - `lock_attack(1, 2)`.

    An engine error (`lockErr`) raises too.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/effects/ -run 'OppField|OwnFieldCarries|LockAttack'`
Expected: FAIL (`attempt to call a nil value (field 'opp_field')`).

- [ ] **Step 3: Implement** both calls next to `own_field`:
  - one shared entry builder for both field reads;
  - `lock_attack` uses `argCount(L, "lock_attack(slot)", 1)`, `intArg(L, "lock_attack", 1, "slot", 0, maxSlot)` and a hook/trigger guard like `sacrifice`.
  - Add the v21 paragraph to the API comment.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/effects/`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(effects): ctx.opp_field and ctx.lock_attack (Lua API v21)`

---

### Task 3: The card Binding Roots

**Files:**
- Modify: `data/cards/basic.yaml` (append after no 44)
- Create: `data/cards/effects/binding_roots.lua`
- Already present: `data/cards/images/binding_roots.webp` and `data/cards/art/binding_roots.md` (include them in this commit)
- Modify: `internal/cards/cards_test.go:76,323-328` (pool 44 → 45; rename `TestBasicPoolHasFortyFourCardsNormalFirst` → `TestBasicPoolHasFortyFiveCardsNormalFirst`)
- Test: `internal/effects/binding_roots_test.go` (new)

**Interfaces:**
- Consumes: the Lua calls (Task 2).
- Produces:
  - card id `binding_roots`;
  - decision option ids `slot:<n>` with label `<name> (ô <n+1>)`.

- [ ] **Step 1: Write the failing tests** in `binding_roots_test.go`:
  - `TestBindingRootsTextMatchesData`: no 45, `Binding Roots`, `name_vi` `Rễ Quấn`, rare, faction `forest`, instant, the exact text above, and the trigger `cast`.
  - `TestBindingRootsGate`, with `r.CanCast(&recAPI{oppField: ...}, 0, roots)`:
    - false with no opponent unit;
    - false when every opponent unit has `AttackLocked: true`;
    - true with one unlocked token.
  - `TestBindingRootsOptions`:
    - `OnCast` offers one public decision;
    - `ChoiceOptions` lists only the unlocked units as `{ID: "slot:2", Label: "Bruiser (ô 3)"}`, with no `skip`;
    - `OnChoice(..., "slot:2")` gives `locked == []int{2}`.
  - `TestBindingRootsInGame` uses `spellDuel(t, shipped(t, "binding_roots"), []engine.Card{ogre})`:
    1. seat 0 ends its turn;
    2. seat 1 summons the Ogre in attack and ends its turn;
    3. seat 0 casts `cast:<h>`, sees the decision `[{slot:0, "Ogre (ô 1)"}]` and plays `choose:slot:0`;
    4. the log holds a `lock` event;
    5. in seat 1's next turn the Ogre has no `attack:0:*` (`to_battle` first);
    6. two turns later it has one again.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/effects/ ./internal/cards/ -run 'BindingRoots|BasicPool'`
Expected: FAIL (unknown card `binding_roots`).

- [ ] **Step 3: Add the card**
  - The YAML follows `forest_rain` (no 31), with `effects.script: binding_roots.lua` and one `cast` effect.
  - The script follows the spec's Script bullet:
    - `can_cast` loops `opp_field()` for one `attack_locked == false`;
    - `on_cast` is `ctx.offer{}`;
    - `choice_options` gives one `slot:<n>` per unlocked unit, capped at 16;
    - `on_choice` parses `^slot:(%d+)$` and calls `ctx.lock_attack(tonumber(n))`.
  - Header comment: the card and "public pick, no skip, already-locked units are not listed".

- [ ] **Step 4: Run all Go tests.** Other tests may pin the card list or count (`internal/server` `/api/cards`, packs); bump them to 45.

Run: `go test ./cmd/... ./internal/...`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(cards): Binding Roots (no 45), with art`

---

### Task 4: Agent prompt and MCP

**Files:**
- Modify: `internal/agent/claude.md.tmpl` (a card line near the other Rừng cards, around line 82; a keyword-style paragraph near **Bay**, around line 110)
- Test: `internal/agent/workdir_test.go` (`TestPromptBindingRoots`, modelled on `TestPromptFlying`)
- Test: `internal/mcpserver/binding_roots_test.go` (new, built on `readyGame` from `ready_faction_test.go`)

**Interfaces:**
- Consumes: the card (Task 3), the view flag (Task 1).

- [ ] **Step 1: Write the failing tests**
  - `TestPromptBindingRoots` asserts the prompt contains each of:
    - `Binding Roots`;
    - `attack_locked`;
    - `không tấn công được`;
    - `lượt tới`;
    - `vẫn đổi thế`;
    - `phí 2 HP` (the warning about a locked Dark Knight's activation).
  - `TestBindingRootsLockInAgentView`:
    1. the human seat 0 casts Binding Roots on the agent's Bruiser;
    2. the turn passes to seat 1;
    3. the agent's state tool result shows `"attack_locked":true` on its unit;
    4. its legal list has no id with the prefix `attack:0:`.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/agent/ ./internal/mcpserver/ -run 'BindingRoots'`
Expected: the prompt test FAILS. The MCP test may already pass after Task 1, which is fine: it pins the behaviour.

- [ ] **Step 3: Write the prompt lines** (Vietnamese, same register as the Bay paragraph). They must cover four points:
  - the card's text;
  - what `attack_locked` means and when it ends;
  - that the locked unit can still change stance and activate;
  - that activating a locked Dark Knight wastes its 2 HP.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/agent/ ./internal/mcpserver/`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(agent): prompt covers Binding Roots and attack_locked`

---

### Task 5: UI — pill, detail note and log line

**Files:**
- Modify: `ui/src/types/game.ts` (unit: `attack_locked?: boolean`)
- Modify: `ui/src/theme/index.ts:186-193` (`counter.locked: { bg: "#0b5f59", fg: "#ccfbf1" }`, the Rừng hue; comment it like `extra`)
- Modify: `ui/src/components/board/CounterPills.tsx` (prop `attackLocked?: boolean` and a `Bị trói` pill with `data-attack-locked`; the null check includes it)
- Modify: `ui/src/components/board/FieldZone.tsx:104,153,166`:
  - `parts` gets `Không tấn công được đến hết lượt tới` when locked;
  - the pill box also shows when `attack_locked`;
  - pass the prop.
- Modify: `ui/src/components/duel/DuelTable.tsx:285` (`cardAt` note: push `Bị trói: không tấn công được đến hết lượt tới`)
- Modify: `ui/src/utils/describeEvent.ts` (case `"lock"`)
- Test: `ui/src/utils/describeEvent.test.ts`, story `ui/src/components/board/FieldRow.stories.tsx` (a locked unit), story `Pages/DuelPage` `BindingRootsLock`

- [ ] **Step 1: Write the failing tests**
  - `describeEvent` test: `{type: "lock", player: 1, card: {name: "Ogre"}, slot: 0, detail: "attack"}` renders text containing `Ogre`, `bị trói` and `không tấn công được lượt tới`.
  - Story `FieldRow` `AttackLocked`: its play function finds `[data-attack-locked]` with text `Bị trói`, and the slot's hidden text contains `Không tấn công được đến hết lượt tới`.
  - Story `Pages/DuelPage` `BindingRootsLock` replays a `cast` → decision answer → `lock`. Then:
    - the log shows the line;
    - Claude's slot 0 shows the pill.

- [ ] **Step 2: Run them to see them fail**

Run: `cd ui && npx vitest run src/utils/describeEvent.test.ts`
Expected: FAIL.

- [ ] **Step 3: Implement.** The `lock` line follows the `protect` case: `line(name, plain(" bị trói: không tấn công được lượt tới"))`, with the owner named as the other unit lines do.

- [ ] **Step 4: Run the UI checks**

Run: `cd ui && npx tsc -b && npx vitest run`
Expected: PASS (the unit and storybook projects).

- [ ] **Step 5: Commit** — `feat(ui): Bị trói pill, detail note and lock log line`

---

### Task 6: Rules text, CLAUDE.md and TODO bookkeeping

**Files:**
- Modify: `docs/HowToPlay.md` and `ui/src/components/help/HowToPlayDialog.tsx` (same wording in both):
  - the card;
  - the lock: until the end of the owner's next turn, no attack of any kind, stance changes and activations still allowed;
  - the pill.
- Modify: `CLAUDE.md`:
  - the API list gets a v21 bullet (`ctx.opp_field()` and `ctx.lock_attack(slot)` with their hooks and errors);
  - a short **Attack lock** paragraph naming the guards from Tasks 1–5;
  - the card guards line.
- Modify: `TODO.md` and `docs/decisions.md`, by the writing-todo skill:
  - close `EFX-038`;
  - mark the per-unit half of `EFX-046` shipped, and keep the code open for the side lock (`RUL-015`);
  - update `EFX-034` (Rễ quấn shipped as Binding Roots, 3 of 8 left).

- [ ] **Step 1:** Edit the files.
- [ ] **Step 2: Verify.** `HowToPlayDialog` stories still render.

Run: `cd ui && npx vitest run --project storybook` (or the full `npx vitest run`)
Expected: PASS.

- [ ] **Step 3: Commit** — `docs: Binding Roots, attack lock, API v21; close EFX-038`
