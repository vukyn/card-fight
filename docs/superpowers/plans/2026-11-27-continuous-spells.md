# Continuous spells and Forest Labyrinth — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the continuous spell kind (lifetime, upkeep, side attack lock) and ship Forest Labyrinth (no 48).

**Architecture:**
- **Card data:** a continuous spell is data only, `Card.Continuous`.
- **Engine:** the engine places it in the lowest free Phép/Bẫy zone (`SpellSlot.TurnsLeft`). It reads the lock live in `attackActions` and in the views (`SideView.AttacksLocked`). It runs the upkeep and tick once in the End phase, after the Cuối lượt effects.
- **Clients:** the UI and the agent read `legal`, `turns_left` and `attacks_locked`.

**Tech Stack:** Go (engine, cards loader, MCP, prompt template), React 19 + Chakra v3 + Vitest/Storybook.

**Spec:** `docs/superpowers/specs/2026-11-27-continuous-spells-design.md`

## Global Constraints

- Kind id `continuous`, label `Liên tục`, constant `engine.SpellContinuous`.
- Data `continuous: { turns: 1-9, upkeep_hp?: 1-99, lock_opponent_attacks: true }`, plus `text:` (1-`maxFieldText` chars). No effects and no script.
- JSON names:
  - `continuous` on a card (`omitzero`);
  - `turns_left` on a spell slot (omitted when 0);
  - `attacks_locked` on a side (omitted when false).
- `destroy` event details:
  - `"upkeep"` when the upkeep cannot be paid (HP ≤ upkeep), with no HP lost and no tick;
  - `"expired"` when the turns reach 0.
- The upkeep's `cost` event carries `card` = the spell and `zone`.
- Card: `forest_labyrinth`, no 48, `Forest Labyrinth` / `name_vi: Mê Cung Rừng Rậm`, epic, faction forest, `continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true }`, text `"Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công. Mỗi End phase của bạn: mất 3 HP."`, printings `normal` + `foil` with `forest_labyrinth.webp`, and `data/limits.yaml` `forest_labyrinth: 1`.
- Go tests run as `go test ./cmd/... ./internal/...` (never `./...`).

## Review Focus

1. **Cast in turn T with `turns: 3`:** it locks T+1 and T+3, pays 3 at the End of T, T+2 and T+4, and is gone after the End of T+4 (9 HP in all). Test in Task 2.
2. **HP exactly 3 at an own End phase:** the card is destroyed (`upkeep`), the HP stays 3, and the lock is lifted for the opponent's next turn. Test in Task 2.
3. **Gust destroys it mid-life:** the opponent's attacks come back at once (live read) and no stale countdown is left. Test in Task 2.
4. **Two continuous spells, one owner:** each pays and ticks in zone order. If the first payment drops HP to ≤ the second upkeep, the second is destroyed. Test in Task 2.
5. **Under the side lock, `to_battle` and stance changes stay legal** while no `attack:*` is listed, including for a Bay unit and a unit with extra attacks. Test in Task 2.

---

### Task 1: Card data — the `continuous` kind in the loader

**Files:**
- Modify: `internal/engine/types.go`:
  - `SpellContinuous = "continuous"` beside `SpellEnvironment`;
  - `ContinuousStats` with `Turns int json:"turns"`, `UpkeepHP int json:"upkeep_hp,omitempty"`, `LockOpponentAttacks bool json:"lock_opponent_attacks,omitempty"`;
  - `Card.Continuous ContinuousStats json:"continuous,omitzero"`.
- Modify: `internal/cards/cards.go`:
  - `cardYAML.Continuous *continuousYAML` (`yaml:"continuous"`);
  - `checkSpellKind` accepts `continuous`;
  - `parseFieldSpell` treats continuous as a field spell (it needs `text`, takes no effects), plus a `parseContinuous` step.
- Test: `internal/cards/continuous_test.go` (new).

**Interfaces:**
- Produces: `engine.SpellContinuous`, `engine.ContinuousStats{Turns, UpkeepHP int; LockOpponentAttacks bool}`, `Card.Continuous`.

- [ ] **Step 1: Write the failing tests** with `fieldSpell("continuous", data, textLine)` and `tokenDir`:
  - `TestContinuousLoaded`: `continuous: {turns: 3, upkeep_hp: 3, lock_opponent_attacks: true}` loads as `Spell == engine.SpellContinuous` and `Continuous == {3, 3, true}`. Without `upkeep_hp` it loads with `UpkeepHP == 0`.
  - `TestContinuousValidated`: each of the following is a load error naming card `x`:
    - no `continuous` key;
    - `turns: 0`, and `turns: 10`;
    - `upkeep_hp: 0`, and `upkeep_hp: 100`;
    - `lock_opponent_attacks` missing, or false;
    - effects present;
    - no `text`;
    - `continuous:` on an instant (`fieldSpell("instant", ...)`);
    - `continuous:` on a monster.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/cards/ -run Continuous`
Expected: FAIL (`spell "continuous" must be instant` or undefined `SpellContinuous`).

- [ ] **Step 3: Implement.** The error text follows the equip/environment ones, for example `card "x" is a continuous spell and needs continuous: {turns, lock_opponent_attacks: true}`. Update the `checkSpellKind` message that lists the kinds.

- [ ] **Step 4: Run the package**

Run: `go test ./internal/cards/`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(cards): continuous spell kind (RUL-015)`

---

### Task 2: Engine — cast, side lock, upkeep and tick

**Files:**
- Modify: `internal/engine/types.go` (`SpellSlot.TurnsLeft int json:"turns_left,omitempty"`).
- Modify: `internal/engine/view.go` (`SideView.AttacksLocked bool json:"attacks_locked,omitempty"`, set in `side()`).
- Modify: `internal/engine/field_spells.go`:
  - the `fieldCastActions` case `SpellContinuous`: `cast:<h>` while `freeSpellSlot(p) >= 0`;
  - the `castField` branch;
  - `attacksLocked`;
  - `continuousUpkeep`;
  - `destroySpellZone` gains a detail.
- Modify: `internal/engine/actions.go:315` (`attackActions` returns nil when `g.attacksLocked(p)`).
- Modify: `internal/engine/phase.go` (the `PhaseEnd` case: `g.continuousUpkeep(g.current)` after `g.turnEnd()`, before `g.endPhase()`).
- Test: `internal/engine/continuous_test.go` (new).

**Interfaces:**
- Consumes: `SpellContinuous`, `Card.Continuous` (Task 1).
- Produces:
  - `func (g *Game) attacksLocked(p PlayerID) bool`: true while `other(p)` has a slot whose `Card.Spell == SpellContinuous && Card.Continuous.LockOpponentAttacks`;
  - `func (g *Game) continuousUpkeep(p PlayerID)`;
  - `func (g *Game) destroySpellZoneDetail(p PlayerID, z int, detail string)`. `destroySpellZone(p, z)` calls it with `""`, so every existing caller is unchanged.

- [ ] **Step 1: Write the failing tests.** Use `setup(t)` (seat 0, turn 3, Main 1), a helper `labyrinth()` returning the Global-Constraints card as an `engine.Card`, `g.hands[0] = []Card{labyrinth()}`, `mustApply`, `actionIDs` and `hasActionID`.
  - `TestContinuousCastTakesLowestFreeZone`: with zone 0 taken by an equip:
    - `cast:0` is legal;
    - the event is `cast`, `Detail "continuous"`, `Zone "1"`;
    - `g.spells[0][1]` holds `{EquipTo: -1, TurnsLeft: 3}`;
    - both views carry `turns_left: 3`.

    With all 3 zones full, `cast:0` is not listed.
  - `TestContinuousLockLifecycle` (Review Focus 1):
    1. Seat 1 has an attack-stance unit summoned on turn 1. Seat 0 casts in turn 3, and `g.hp[0]` starts at 30.
    2. In each of seat 1's turns 4 and 6, after `to_battle`, `actionIDs(g, 1, "attack:")` is empty, and `View(1).Me.AttacksLocked` and `View(0).Opponent.AttacksLocked` are true.
    3. `g.hp[0]` reads 27, 24 and 21 after the End of turns 3, 5 and 7. `turns_left` reads 2, 1, then the zone is nil.
    4. The End of turn 7 emits `destroy` with `Zone "<z>"` and `Detail "expired"`, and the card is in `g.discard[0]`.
    5. In turn 8, after `to_battle`, seat 1 has an `attack:` action again.
  - `TestContinuousUpkeepUnpaidDestroys` (Review Focus 2): with `g.hp[0] = 3` at the End of turn 3:
    - `destroy` carries `Detail "upkeep"`, and there is no `cost` event;
    - the HP stays 3 and the zone is empty;
    - in turn 4 seat 1 can attack.
  - `TestContinuousDestroyedLiftsLockAtOnce` (Review Focus 3): after the cast, `destroySpellZone(0, z)` makes `attacksLocked(1)` false at once, and no `turns_left` remains in the views.
  - `TestTwoContinuousPayInZoneOrder` (Review Focus 4): two copies in zones 0 and 1 with `g.hp[0] = 5`:
    - zone 0 pays (HP 2, a `cost` event with `Zone "0"`) and ticks;
    - zone 1 is destroyed with `upkeep`;
    - the event order is cost(0), destroy(1).
  - `TestSideLockKeepsBattleAndStance` (Review Focus 5): while locked, seat 1 in turn 4 has:
    - `to_battle` legal;
    - in battle, no `attack:` for a Bay unit with `Attacked = true, ExtraAttacks = 1`, nor for a plain unit;
    - in Main 2, `stance:<i>` legal for a unit that has not attacked.
  - `TestContinuousOpponentTurnNoUpkeep`: the End of seat 1's turn 4 neither ticks nor charges seat 0's spell.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/engine/ -run 'Continuous|SideLock'`
Expected: compile errors (`TurnsLeft`, `AttacksLocked` undefined), then FAIL.

- [ ] **Step 3: Implement.**
  - **`continuousUpkeep(p)`:** walks `g.spells[p]` in ascending zone order and stops when `g.over`. For a continuous slot:
    1. **Upkeep due** (`UpkeepHP > 0`):
       - if `g.hp[p] > UpkeepHP`, the HP drops by it, with `emit(Event{Player: p, Type: EvCost, Card: &c, Amount: UpkeepHP, Zone: z})`;
       - otherwise `destroySpellZoneDetail(p, z, "upkeep")` and `continue`.
    2. **Tick:** `TurnsLeft--`; at 0, `destroySpellZoneDetail(p, z, "expired")`.
  - **`castField`:** a continuous spell takes `freeSpellSlot(p)`, emits `cast` with `Detail: c.Spell, Zone: strconv.Itoa(z)`, and stores `&SpellSlot{Card: c, EquipTo: -1, TurnsLeft: c.Continuous.Turns}`.

- [ ] **Step 4: Run the engine and effects packages.** Gust's `spell_cards` and `destroy_spell` paths must still pass.

Run: `go test ./internal/engine/ ./internal/effects/`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(engine): continuous spells — cast, side lock, upkeep (RUL-015, EFX-046)`

---

### Task 3: The card Forest Labyrinth

**Files:**
- Modify: `data/cards/basic.yaml`, appended after `binding_roots` (no 47).
- Modify: `data/limits.yaml` (`limits: {forest_labyrinth: 1}`, keeping the header comment).
- Already present: `data/cards/images/forest_labyrinth.webp` and `data/cards/art/forest_labyrinth.md`. Add both in this commit.
- Modify: `internal/cards/cards_test.go`:
  - the pool count goes from 47 to 48;
  - rename `TestBasicPoolHasFortySevenCardsNormalFirst` to `TestBasicPoolHasFortyEightCardsNormalFirst`.
- Modify: `internal/cards/factions_test.go` (`"forest_labyrinth": "forest"`).
- Test: `internal/effects/forest_labyrinth_test.go` (new; it uses `spellDuel`, `shipped` and `playHand` like `binding_roots_test.go`).

**Interfaces:**
- Consumes: Tasks 1 and 2.

- [ ] **Step 1: Write the failing tests**
  - `TestForestLabyrinthData`: no 48, the name, `name_vi`, epic, forest, `SpellContinuous`, `Continuous == {3, 3, true}`, the exact text, and `r.Handles("forest_labyrinth") == false`.
  - `TestForestLabyrinthLimit`: `cards.LoadLimits("../../data/limits.yaml", pool)` gives `forest_labyrinth` a cap of 1.
  - `TestForestLabyrinthInGame`: with `spellDuel(t, shipped(t, "forest_labyrinth"), []engine.Card{ogre})`:
    1. seat 0 ends its turn, and seat 1 summons the Ogre and ends its turn;
    2. seat 0 plays `cast:<h>` and ends its turn, and its HP is now 27;
    3. seat 1 enters `to_battle` and has no `attack:` action;
    4. seat 1 ends its turn, and seat 0 ends its turn: its HP is 24 and `turns_left` is 1.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/effects/ -run ForestLabyrinth`
Expected: FAIL (unknown card `forest_labyrinth`).

- [ ] **Step 3: Add the YAML and the limit.**

- [ ] **Step 4: Run all Go tests.** Bump any other pin that names the pool size or the card list.

Run: `go test ./cmd/... ./internal/...`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(cards): Forest Labyrinth (no 48), with art`

---

### Task 4: Agent prompt and MCP

**Files:**
- Modify: `internal/agent/claude.md.tmpl`:
  - a **Liên tục** bullet beside **Trang bị** / **Môi trường** (around line 141);
  - a Forest Labyrinth card line next to the other Rừng cards;
  - one sentence in **Bị trói** about `attacks_locked`.
- Test: `internal/agent/workdir_test.go` (`TestPromptContinuousSpells`).
- Test: `internal/mcpserver/continuous_test.go` (new, built on `readyGame`).

- [ ] **Step 1: Write the failing tests**
  - `TestPromptContinuousSpells` asserts the prompt contains each of:
    - `**Liên tục**`;
    - `turns_left`;
    - `attacks_locked`;
    - `Forest Labyrinth`;
    - `mất 3 HP`;
    - `HP ≤ 3`;
    - `Gió lốc`.
  - `TestContinuousLockInAgentView`: the human seat 0 casts Forest Labyrinth (a deck of 30 copies), and the turn passes to seat 1, then `to_battle`. Then:
    - `get_state` contains `"attacks_locked":true` and `"turns_left":2`;
    - `legal_actions` contains no `attack:`.

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/agent/ ./internal/mcpserver/ -run 'Continuous'`
Expected: the prompt test FAILS. The MCP test may already pass after Task 3, which is fine: it pins the view.

- [ ] **Step 3: Write the prompt lines** in Vietnamese, in the same register as the **Môi trường** bullet.

- [ ] **Step 4: Run both packages**

Run: `go test ./internal/agent/ ./internal/mcpserver/`
Expected: PASS.

- [ ] **Step 5: Commit** — `feat(agent): prompt covers continuous spells and attacks_locked`

---

### Task 5: UI — kind, countdown pill, locked side, log lines

**Files:**
- Modify: `ui/src/types/game.ts`:
  - `spell` adds `"continuous"`;
  - `Card.continuous?: { turns: number; upkeep_hp?: number; lock_opponent_attacks?: boolean }`;
  - `SpellSlot.turns_left?: number`;
  - `SideView.attacks_locked?: boolean`.
- Modify: `ui/src/utils/spell.ts` (`SPELL_KIND_LABEL.continuous = "Liên tục"`).
- Modify: `ui/src/components/card/TypeEmblem.tsx` (`continuous: { icon: LuHourglass, name: "hourglass" }`).
- Modify: `ui/src/components/board/SpellZone.tsx`:
  - a pill `{n} lượt` with `data-turns-left={n}` when `slot.turns_left` is set;
  - the hidden text adds `còn N lượt`.
- Modify: `ui/src/components/board/FieldZone.tsx` and the row that renders it:
  - a new prop `sideLock?: string` carrying the locking card's name;
  - when set, the "Bị trói" pill shows and the hidden text adds `Bị trói: không tấn công được khi <name> còn trên sân`.
- Modify: `ui/src/components/duel/DuelTable.tsx`:
  - compute `sideLock` for each side when `side.attacks_locked` is set: the name of the first slot on the other side whose `card.spell === "continuous" && card.continuous?.lock_opponent_attacks`;
  - pass it to the field row;
  - `cardAt` adds the same note.
- Modify: `ui/src/utils/describeEvent.ts`:
  - `cost` with a card appends ` (<name>)`;
  - `destroy` with `detail` `expired` reads `<name> hết hạn`;
  - `destroy` with `detail` `upkeep` reads `<name> bị phá: không đủ HP trả phí duy trì`.
- Test: `ui/src/utils/describeEvent.test.ts`, `ui/src/utils/spell.test.ts`, and the stories:
  - `Board/SpellZone` `Continuous`;
  - `Board/FieldRow` `SideLocked`;
  - `Pages/DuelPage` `ForestLabyrinthLifecycle`;
  - `Card/CardTypeFrames`: a continuous spell is in the list it renders.

- [ ] **Step 1: Write the failing tests**
  - Vitest cases:
    - `cost` with `card: labyrinth` gives `Bạn trả 3 máu (Forest Labyrinth)`;
    - `destroy` with `zone: "1", detail: "expired"` gives `Forest Labyrinth hết hạn`;
    - `destroy` with `detail: "upkeep"` gives `Forest Labyrinth bị phá: không đủ HP trả phí duy trì`;
    - `typeName` of a continuous card is `Lá Phép Liên tục`.
  - Story `SpellZone` `Continuous`: `[data-turns-left="2"]` has the text `2 lượt`.
  - Story `FieldRow` `SideLocked` (`sideLock: "Forest Labyrinth"`): every unit shows `[data-attack-locked]`, and the hidden text contains `khi Forest Labyrinth còn trên sân`.
  - Story `DuelPage` `ForestLabyrinthLifecycle` replays a Claude `cast` (detail `continuous`, zone `0`), then `cost`, then `destroy` (detail `expired`). The log shows the three lines. Mid-way, the snapshot with `turns_left: 2` shows the pill on Claude's spell zone 0, and `me.attacks_locked: true` shows the pill on your units.

- [ ] **Step 2: Run them to see them fail**

Run: `cd ui && npx vitest run --project unit src/utils/describeEvent.test.ts src/utils/spell.test.ts`
Expected: FAIL.

- [ ] **Step 3: Implement** as listed under **Files**.

- [ ] **Step 4: Run the UI checks**

Run: `cd ui && npx tsc -b && npx vitest run`
Expected: PASS. The `EffectsLayer` `Trap Set` story is a known pre-existing timing flake; when it fails, rerun the file before judging.

- [ ] **Step 5: Commit** — `feat(ui): Liên tục kind, countdown pill, locked side and log lines`

---

### Task 6: Rules text, CLAUDE.md and TODO bookkeeping

**Files:**
- Modify: `docs/HowToPlay.md` and `ui/src/components/help/HowToPlayDialog.tsx`, with the same wording in both:
  - the Liên tục kind (zone, turns, upkeep, destroyed when unpaid);
  - the side lock;
  - Forest Labyrinth and its 1-copy limit.
- Modify: `CLAUDE.md`:
  - the **Spell cards** paragraph names the fourth kind;
  - a new **Continuous spells** paragraph covers the data, the cast, the lock, the upkeep order, the events, the views, the UI and the guards from Tasks 1-5;
  - the pool pin is renamed;
  - `data/limits.yaml` notes its first entry.
- Modify: `TODO.md` and `docs/decisions.md`, following the writing-todo rules:
  - close `RUL-015` and `EFX-046` (both halves shipped);
  - update `EFX-034`: Mê cung rừng rậm shipped as Forest Labyrinth (no 48), and 2 of 8 are left.

- [ ] **Step 1:** Edit the files.
- [ ] **Step 2: Verify.** `todo.py audit` exits 0, and the `HowToPlayDialog` stories pass.

Run: `cd ui && npx vitest run --project storybook src/components/help`
Expected: PASS.

- [ ] **Step 3: Commit** — `docs: continuous spells, Forest Labyrinth; close RUL-015, EFX-046`
