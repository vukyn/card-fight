# Bất tử and Thu hồi Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship two engine-owned keywords, Bất tử (`undying: N`) on Phoenix Warrior and Thu hồi (`recall: true`) on Shadow Assassin.

**Architecture:**
- **Engine.** The card data flags ride on `engine.Card` like `Taunt`. `resolveAttack` routes its battle destroys through `battleDestroy` and ends with `recall`. Two new events: `protect` and `return`.
- **UI.** The UI reads the flags for chips and the events for the log and board effects; it never evaluates rules.

**Tech Stack:** Go engine/cards/server; React 19 + Chakra v3 UI (vitest + Storybook play stories).

**Spec:** `docs/superpowers/specs/2026-11-26-undying-recall-design.md`

## Global Constraints

**Data:**
- `undying`: integer 1-9; omitted = 0. `recall`: bool. Both are cards only, never tokens.

**Bất tử:**
- Only battle destruction is stopped. Self-destruct (all conditions), sacrifice and non-battle destroys are never stopped.
- `Unit.UndyingUsed int` is the JSON field `undying_used,omitempty`. It resets for **both** players' units at every turn start (`drawPhase`).
- A save emits `protect` (player = owner, `Card`, `Slot`), with no `destroy`, no Bị phá and no Xuống mộ. HP damage still applies. The attacker's Tiêu diệt does not fire on a saved defender.

**Thu hồi:**
- Order: battle → the defender's effects → Tiêu diệt → `after_attack` → Thu hồi.
- It never runs in the `targeted` branch, never runs after game over, and only runs when the same `*Unit` is in its slot.
- A return emits `return` (player = owner, `Card`, `Slot`). The card goes to the end of the hand. No destroy and no graveyard.

**Keywords and UI:**
- Keyword `undying`, label `Bất tử`, colour token `keyword.undying`. Keyword `recall`, label `Thu hồi`, colour token `keyword.recall`. Both are live.
- Chip text: `Bất tử (N)` and `Thu hồi`, placed after Khiêu khích, in that order.

**Invariants (`CLAUDE.md`):**
- Never `./...` for go test.
- Do not commit `agent/lessons.md`.
- The UI never evaluates rules.

## Review Focus

1. **Extra attack after a save.** A Phoenix saved while attacking, which still holds `extra_attacks`, must be able to attack again in the same turn, and a second save is refused once `UndyingUsed == Undying` → test `TestUndyingSecondBattleDestroys` (Task 1).
2. **Tie between two Bất tử units.** Both are saved, neither is destroyed, and both take a use → test `TestUndyingTieBothSaved` (Task 1).
3. **Recall when the game ends in the same attack.** A direct attack brings HP to 0: no `return` event, and the card stays on the field → test `TestRecallNotAfterGameOver` (Task 2).
4. **Recall into a full hand.** The hand may exceed 5; the End-phase discard handles it, and the return is never refused → test `TestRecallIntoFullHand` (Task 2).
5. **A unit whose `undying_used` ≥ `undying` must show the note `hết Bất tử lượt này`; a fresh one shows nothing** → test in Task 5 (`cardAt` story `UndyingSpent`).

---

### Task 1: Engine — Bất tử

**Files:**
- Modify: `internal/engine/types.go`
  - `Card`: add `Undying int` (`json:"undying,omitempty"`) and `Recall bool` (`json:"recall,omitempty"`) beside `Taunt`.
  - `Unit`: add `UndyingUsed int` (`json:"undying_used,omitempty"`).
  - New event `EvProtect EventType = "protect"`.
- Modify: `internal/engine/battle.go` (`resolveAttack` switch; new `battleDestroy`)
- Modify: `internal/engine/phase.go` (`drawPhase`: reset `UndyingUsed` on both fields)
- Test: `internal/engine/undying_test.go`

**Interfaces:**
- Produces:
  - `func (g *Game) battleDestroy(owner PlayerID, idx int) (saved bool)`. It saves when `u.Card.Undying > u.UndyingUsed`: it increments `UndyingUsed`, emits `protect` and returns true. Otherwise it calls `g.destroy` and returns false.
  - `Card.Undying` and `Card.Recall`, which Tasks 2 and 3 use.

- [ ] **Step 1: Write the failing tests** in `undying_test.go`. The helper `undyingUnit(atk, def int, st Stance, n int) *Unit` sets `Card.Undying = n`. Use `effectDuel` and `mustApply(t, g, 0, "attack:0:0")`.
  - `TestUndyingSavedAsDefender`: attacker 7/0 against an undying 2/0 in attack stance, `n=1`.
    - The defender is still in slot 0 with `UndyingUsed == 1`.
    - `hp[1]` drops by 5.
    - The events include `protect` (Player 1, Slot 0) and no `destroy`.
  - `TestUndyingSavedAsAttacker`: an undying 2/0 attacks a 7/0 in attack stance.
    - The attacker stays.
    - `hp[0]` drops by 5.
  - `TestUndyingTieBothSaved`: 5/0 undying against 5/0 undying.
    - Both stay, each with `UndyingUsed == 1`.
    - There are two `protect` events.
  - `TestUndyingTieOtherDestroyed`: undying 5/0 against a plain 5/0. The plain one is destroyed and the undying one stays.
  - `TestUndyingNoKillOnSave`: a `kill`-trigger attacker with `killCounter` against an undying defender. Kills = 0.
  - `TestUndyingSecondBattleDestroys`: the attacker has `ExtraAttacks = 1` and attacks the undying defender twice. The first attack saves it; the second destroys it (`destroy` event, discard length 1).
  - `TestUndyingResetsEveryTurnStart`: set `UndyingUsed = 1` on both seats' undying units, then run the turn pass (`end_turn` from main2). Both are 0 after `turn_start`.
  - `TestViewCarriesUndyingUsed`: after a save, `g.View(1)` and `g.View(0)` both show the unit with `UndyingUsed == 1` (it is public field state).
  - `TestUndyingNotAgainstSelfDestruct`: an undying unit with `self_destruct: [targeted]` is attacked. It is destroyed, with no `protect`.
- [ ] **Step 2: Run** `go test ./internal/engine/ -run Undying`. Expected: FAIL to compile (`Undying` undefined).
- [ ] **Step 3: Implement.**
  - Add the fields and the event.
  - Add `battleDestroy` and replace the four `g.destroy` calls inside the `resolveAttack` switch with it.
  - In `case diff > 0`, call `g.kill(p, ai, atkUnit)` only when `battleDestroy(opp, ti)` returned false.
  - In `drawPhase`, set `UndyingUsed = 0` for every unit on both fields.
- [ ] **Step 4: Run** `go test ./internal/engine/ -race`. Expected: PASS (all old tests too).
- [ ] **Step 5: Commit** `feat(engine): Bất tử saves a unit from battle destruction N times per turn (EFX-012)`

### Task 2: Engine — Thu hồi

**Files:**
- Modify: `internal/engine/types.go`: `EvReturn EventType = "return"`.
- Modify: `internal/engine/battle.go`: new `recall`. Call it at the end of the direct branch and of the battle branch, after `afterAttack`; never in the `targeted` branch.
- Test: `internal/engine/recall_test.go`

**Interfaces:**
- Consumes: `Card.Recall` (Task 1).
- Produces: `func (g *Game) recall(p PlayerID, ai int, atkUnit *Unit)`. It does nothing when `g.over`, when `g.fields[p][ai] != atkUnit` or when `!atkUnit.Card.Recall`. Otherwise it empties the slot, appends the card to `g.hands[p]` and emits `return` (Player p, Card, Slot ai).

- [ ] **Step 1: Write the failing tests**, one per row of the spec table plus the Review Focus rows. The helper `recallUnit(atk, def int, st Stance) *Unit` sets `Card.Recall = true`.
  - `TestRecallAfterDirect`
  - `TestRecallAfterKill`
  - `TestRecallAfterBounceOffDefense`: attacking a 0/9 defender; the Assassin's owner takes the difference.
  - `TestRecallAfterUndyingSave`
  - `TestRecallNotOnTie`
  - `TestRecallNotWhenDestroyed`
  - `TestRecallNotOnTargeted`: the target has `self_destruct: [targeted]`; the recaller stays on the field.
  - `TestRecallNotAfterGameOver`: a direct attack brings HP to 0.
  - `TestRecallIntoFullHand`: the hand already holds 5; afterwards it holds 6.

  In each "yes" case assert:
  - the slot is nil;
  - the last hand card has the Assassin's id;
  - there is one `return` event with Slot 0;
  - there is no `destroy` for it, and the discard is unchanged.
- [ ] **Step 2: Run** `go test ./internal/engine/ -run Recall`. Expected: FAIL (`recall`/`EvReturn` undefined or assertions).
- [ ] **Step 3: Implement** `recall` as in Interfaces and wire the two calls.
- [ ] **Step 4: Run** `go test ./internal/engine/ -race`. Expected: PASS.
- [ ] **Step 5: Commit** `feat(engine): Thu hồi returns a unit to hand after its attack resolves (EFX-014)`

### Task 3: Cards, keywords, API, shipped cards

**Files:**
- Modify: `internal/cards/cards.go`
  - `cardYAML`: add `Undying int` (`yaml:"undying"`) and `Recall bool` (`yaml:"recall"`).
  - Copy them where `card.Taunt = c.Taunt` (≈l.381).
  - Validate `undying` in 0..9, giving `"%s: card %q undying %d out of range 1-9"`.
  - A token block has strict decoding, so these keys are already refused there; verify.
- Modify: `internal/cards/keywords.go`: add after `taunt`:
  - `{ID: "undying", Label: "Bất tử", Color: "keyword.undying", Explain: "Mỗi lượt, N lần đầu quái này bị phá trong battle (tấn công hoặc bị tấn công) thì nó ở lại trên field. Sát thương vẫn tính. Không cản Tự huỷ, Hiến tế hay hiệu ứng phá.", Live: true}`
  - `{ID: "recall", Label: "Thu hồi", Color: "keyword.recall", Explain: "Sau khi quái này đánh xong (đã tính sát thương) mà vẫn còn trên field, nó trở về tay người sở hữu. Không tính là bị phá.", Live: true}`
- Modify: `internal/server/cards.go`: add `Undying int` (`json:"undying,omitempty"`) and `Recall bool` (`json:"recall,omitempty"`) to `item`, filled from `c`.
- Modify: `data/cards/basic.yaml`
  - `phoenix_warrior`: `cost: { sacrifice: 2 }`, `undying: 1`.
  - `shadow_assassin`: `recall: true`.
- Test: `internal/cards/cards_test.go`, `internal/server` cards test, `internal/cards` keyword test

- [ ] **Step 1: Write the failing tests.**
  - `TestUndyingParsed` (`undying: 2` → `Card.Undying == 2`).
  - `TestUndyingOutOfRange` (`undying: 10` errors and names the card).
  - `TestRecallParsed`.
  - `TestShippedUndyingRecall`: only `phoenix_warrior` has `Undying == 1` and Sacrifice 2; only `shadow_assassin` has `Recall`.
  - Keyword test: the live ids include `undying` and `recall`, in that order right after `taunt`.
  - Server test: `GET /api/cards` lists `"undying":1` for phoenix and `"recall":true` for the assassin.
- [ ] **Step 2: Run** `go test ./internal/cards/ ./internal/server/`. Expected: FAIL.
- [ ] **Step 3: Implement** as in Files.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race`. Expected: PASS, except the known Windows-only failures `TestChatArgsSandboxed`, `TestChatLogFilePerms` and `TestWSChatRoundTrip`.
- [ ] **Step 5: Commit** `feat(cards): undying and recall keywords; Phoenix Warrior and Shadow Assassin get them`

### Task 4: Agent, chat and MCP wording

**Files:**
- Modify: `internal/chat/prompt.go`: verbs `engine.EvProtect: "Bất tử cứu quái"` and `engine.EvReturn: "quái trở về tay"`.
- Modify: `internal/agent/claude.md.tmpl` and `agent/strategy.md`: one line each where Khiêu khích is explained, naming Bất tử (survives battle N times per turn, damage still applies) and Thu hồi (returns to hand after its attack, can be summoned again).
- Modify: `internal/mcpserver/tools.go`: wherever `taunt` is named in a tool description, also name `undying` and `recall`.
- Test: the chat describe test (the one that holds `TestDescribeSetupEvents`) and `internal/agent` `TestWorkdir*`.

- [ ] **Step 1: Write the failing tests.**
  - `TestDescribeProtectReturn`: both verbs appear in the described lines.
  - `TestWorkdirUndyingRecall`: the generated `CLAUDE.md` contains `Bất tử` and `Thu hồi`.
- [ ] **Step 2: Run** `go test ./internal/chat/ ./internal/agent/`. Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race`. Expected: PASS (the known Windows-only 3 aside).
- [ ] **Step 5: Commit** `feat(agent): name Bất tử and Thu hồi in the prompt, chat and MCP text`

### Task 5: UI — types, chips, log, note

**Files:**
- Modify: `ui/src/types/game.ts`
  - `Card`: add `undying?: number` and `recall?: boolean`.
  - `Unit`: add `undying_used?: number`.
  - `GameEvent` type union: add `"protect" | "return"`.
- Modify: `ui/src/theme/index.ts`: tokens `keyword.undying` (text `#8a4b00`, textOnDark `#ffb347`) and `keyword.recall` (text `#4b3a8f`, textOnDark `#b7a6ff`).
- Modify: `ui/src/fixtures/keywords.ts`: the two keywords, same text as Go.
- Modify:
  - `ui/src/utils/rulesLines.ts` and `ui/src/components/card/RulesText.tsx`: items after taunt, `Bất tử (N)` then `Thu hồi`.
  - `ui/src/components/catalog/cardOf.ts` and `ui/src/components/shop/PackOpening.tsx`: carry `undying` and `recall` where `taunt` is carried.
- Modify: `ui/src/utils/describeEvent.ts`
  - `protect` → `<card> Bất tử: không bị phá`.
  - `return` → `<card> trở về tay`.
- Modify: `ui/src/components/duel/DuelTable.tsx` `cardAt`: push `hết Bất tử lượt này` when `unit.card.undying && (unit.undying_used ?? 0) >= unit.card.undying`.
- Modify: `ui/src/components/board/FieldZone.tsx` (shield). A unit with `(unit.card.undying ?? 0) > (unit.undying_used ?? 0)`:
  - gets `data-shield`;
  - shows a shield overlay: a soft ring/glow in the `keyword.undying` colour plus a small shield badge, `aria-hidden`;
  - the screen-reader label gains `, còn Bất tử`.

  It has no shield once spent. Reduced motion shows the shield static, with no pulse.
- Test: `rulesLines.test.ts`, `describeEvent.test.ts`, `RulesText.stories.tsx` (`UndyingRecall`), `DuelTable.stories.tsx` (`UndyingSpent`), `FieldZone.stories.tsx` (`Shielded`, `ShieldSpent`)

- [ ] **Step 1: Write the failing tests.**
  - `rulesLines` for `{taunt, undying: 1, recall}` equals `["Khiêu khích", "Bất tử (1)", "Thu hồi", …]`.
  - `describeEvent` for both events gives the exact texts above.
  - Story `UndyingRecall`: both chips are visible, and hovering one shows its explain text.
  - Story `UndyingSpent`: a cursor on a unit with `undying: 1, undying_used: 1` shows the note text; a cursor on `undying_used: 0` does not.
  - Story `Shielded`: `undying: 1`, no `undying_used` → `[data-shield]` is present and the label contains `còn Bất tử`.
  - Story `ShieldSpent`: `undying: 1, undying_used: 1` → no `[data-shield]`. A unit without `undying` also has no shield.
- [ ] **Step 2: Run** `npx vitest run src/utils/rulesLines.test.ts src/utils/describeEvent.test.ts` and the two story files. Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `npx tsc -b`, `npx eslint src` and `npx vitest run`. Expected: all pass.
- [ ] **Step 5: Commit** `feat(ui): Bất tử and Thu hồi chips, log lines and spent note`

### Task 6: UI — board effects

**Files:**
- Modify: `ui/src/utils/boardEffects.ts`
  - New effect `{ kind: "return"; owner: EffectOwner; from: CursorPos; card: Card }`.
  - `protect` maps to the existing `{ kind: "hit", at: <slot>, amount: 0 }`.
  - `return` maps to the new effect; the slot comes from the event's `slot` and the row from the owner.
- Modify: `ui/src/components/duel/EffectsLayer.tsx`: place `return` as a `Flight` from the slot rect to `ANCHOR.hand(owner)`, face up (the card is public). Extend the `Flight` kind union.
- Test: `boardEffects.test.ts`, `EffectsLayer.stories.tsx` (`Return`, `Protect`)

- [ ] **Step 1: Write the failing tests.**
  - `boardEffects` for a step with `protect` (player 1, slot 2) → `[{kind:"hit", at:{row:"oppField", idx:2}, amount:0}]`.
  - For `return` (player 0, slot 0, card) → `[{kind:"return", owner:"me", from:{row:"myField", idx:0}, card}]`.
  - Story `Return`: `[data-effect="return"] [data-card="shadow_assassin"]` appears and runs `boardFly`.
  - Story `Protect`: the slot runs the hit shake.
- [ ] **Step 2: Run** them. Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `npx tsc -b`, `npx eslint src` and `npx vitest run`. Expected: all pass.
- [ ] **Step 5: Commit** `feat(ui): animate Bất tử saves and Thu hồi returns`

### Task 7: Docs and TODO

**Files:**
- `docs/HowToPlay.md` plus `ui/src/components/help/HowToPlayDialog.tsx`: one rules entry per keyword. If a test lists the guide's keywords, it must still pass.
- `docs/TECHNICAL_OVERVIEW.md`: the new events and the card fields.
- `CLAUDE.md`: a paragraph after **Khiêu khích**, giving the data keys, the rules, the order, the events and the spec path.
- `TODO.md`: move `EFX-012` and `EFX-014` to Done with the date 2026-11-26 and the spec and plan paths.

- [ ] **Step 1: Edit the docs.** Run `npx vitest run src/components/help`. Expected: PASS.
- [ ] **Step 2: Commit** `docs: Bất tử and Thu hồi (EFX-012, EFX-014)`
