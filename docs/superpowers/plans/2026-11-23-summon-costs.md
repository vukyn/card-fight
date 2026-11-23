# Summon costs and self-destruct (`RUL-005`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Cards can declare a summon cost (**Hiến tế (X)** sacrifice, **Trả máu (X)** HP) and self-destruct conditions (**Tự huỷ**). The engine enforces them. The agent, the UI and the rules guide show them.

**Architecture:**
- `internal/cards` parses `cost` and `self_destruct` onto `engine.Card`.
- The engine:
  - lists only payable summons, with the sacrifice set in the action;
  - applies cost → sacrifice → place → Xuống mộ;
  - fires the five self-destruct conditions at fixed hook points, reusing EFX-003's `destroy`/`toGraveyard` and End phase pause.
- The keyword definitions flip live, and gain the condition labels.
- The UI renders rules text from the card, and adds a sacrifice step to the summon flow.

**Tech Stack:** Go 1.27.4 (uses `json:",omitzero"`), React 19 + Chakra UI v3 + Storybook/vitest.

**Spec:** `docs/superpowers/specs/2026-11-22-summon-costs-design.md` (approved, revised 2026-11-23). It builds on EFX-003, already merged (`docs/superpowers/specs/2026-11-23-effect-keywords-design.md`).

## Global Constraints

- **Costs:**
  - `cost.sacrifice` is an integer 1-3 (`MaxField`). `cost.hp` is an integer 1-99. Either may be absent; both absent means free.
  - HP cost: legal only if HP > `cost.hp`. Paying never ends the game, and is not damage.
  - Sacrifice: any of the player's own monsters, tokens included.
  - The new card may take any slot empty **after** the sacrifices.
  - Still one summon per turn.
  - Costs apply only to summons from the hand. `summon_token` pays nothing, and tokens have no self-destruct.
- **Apply order of a costed summon:**
  1. card leaves the hand;
  2. HP paid;
  3. sacrificed monsters leave the field;
  4. the new card is placed (`summoned_turn` = this turn);
  5. each sacrificed card goes to the graveyard, firing **Xuống mộ only, never Bị phá**. A token vanishes.
- **Action id:** `summon:<hand>:<slot>:<stance>` (free or HP-only), or `summon:<hand>:<slot>:<stance>:<s1>,<s2>` (sacrifice slots, ascending). `Action.sacrifice` carries the slots.
- **Self-destruct conditions:** `after_attack`, `own_turn_end`, `opponent_turn_end`, `hand_empty`, `targeted`. A non-empty, distinct list.
  - A self-destruct counts as destroyed: graveyard, then **Bị phá, then Xuống mộ**. The owner loses no HP.
  - `after_attack`: right after its attack resolves, if it is still on the field. An attack whose target self-destructed on `targeted` counts as resolved.
  - `own_turn_end`: when its owner's End phase begins. `opponent_turn_end`: when the opponent's End phase begins. Both fire before the discard.
  - `hand_empty`: checked once after each action fully resolves (step 5 effects included), before decisions open. Summoning it with the last hand card destroys it at once.
  - `targeted`: when an opponent's attack picks it, it is destroyed before battle. The attacker counts as having attacked, no battle happens and nobody loses HP.
  - Several at once: a snapshot fixed when the check runs, no re-check. Field order (slot 0 first), the current player's field first.
  - The End phase waits for decisions from End phase self-destructs, using EFX-003's pause.
  - Conditions are checked only while the game is not over.
- **Keywords:**
  - `sacrifice` "Hiến tế" (yellow), `blood` "Trả máu" (red), `self_destruct` "Tự huỷ" (grey) become live.
  - The UI shows "Hiến tế (2)", "Trả máu (3)", and "Tự huỷ: <conditions>".
  - Condition labels (Vietnamese, defined once in Go):
    - `after_attack` "sau khi đánh"
    - `own_turn_end` "cuối lượt của mình"
    - `opponent_turn_end` "cuối lượt đối phương"
    - `hand_empty` "khi hết bài trên tay"
    - `targeted` "khi bị nhắm đến"
- Card prices are the owner's: **no change to `data/cards/*.yaml` prices**. Tests use fixtures.
- The UI and MCP never evaluate rules. The UI reads sacrifice counts from `legal` actions, never from the cost.
- Never run `go test ./...`; use `go test ./cmd/... ./internal/...`. Stage explicit paths. Never touch `agent/lessons.md`.

## Review Focus

1. **Full field, sacrifice frees the slot:** a 3-monster field with a "Hiến tế (1)" card in hand must list summons into each sacrificed slot. Test in Task 2 (`TestSacrificeOnFullField`).
2. **Both costs on one card:** legal only when both are payable. Applying it pays HP and sacrifices. Test in Task 2 (`TestCombinedCost`).
3. **Self-destruct during an opponent's attack on a `targeted` monster that is also `after_attack`:** it goes once, not twice, and no panic. Test in Task 3 (`TestTargetedAlsoAfterAttackGoesOnce`).
4. **Game over inside a self-destruct snapshot** (e.g. a Xuống mộ effect empties a deck): no further self-destruct fires, and no turn pass. Test in Task 3 (`TestSelfDestructStopsOnGameOver`, using a test-only helper `ForceGameOverForTest` in `export_test.go`).
5. **Sacrifice step in the UI:** Esc returns to the stance menu with nothing sent, and a held Enter never sends twice. Test in Task 6.

---

### Task 1: Cost and self-destruct in card data

**Files:**
- Modify: `internal/engine/types.go` (`Cost`, `Card.Cost`, `Card.SelfDestruct`, condition consts)
- Modify: `internal/engine/actions.go` (`Action.Sacrifice`)
- Modify: `internal/cards/cards.go` (`cardYAML.Cost`, `cardYAML.SelfDestruct`, validation, copy onto `engine.Card`)
- Test: `internal/cards/cards_test.go`

**Interfaces:**
- Produces:
  - `engine.Cost{Sacrifice int \`json:"sacrifice,omitempty"\`; HP int \`json:"hp,omitempty"\`}`;
  - `engine.Card.Cost Cost \`json:"cost,omitzero"\``;
  - `engine.Card.SelfDestruct []string \`json:"self_destruct,omitempty"\``;
  - consts `engine.SDAfterAttack="after_attack"`, `SDOwnTurnEnd="own_turn_end"`, `SDOpponentTurnEnd="opponent_turn_end"`, `SDHandEmpty="hand_empty"`, `SDTargeted="targeted"`, and `engine.SelfDestructConditions` (that order);
  - `engine.Action.Sacrifice []int \`json:"sacrifice,omitempty"\``.
  - YAML keys `cost: {sacrifice, hp}` and `self_destruct: [...]` on a card. Not allowed on tokens: strict decoding already rejects unknown keys there; keep it so.

- [ ] **Step 1: Write failing tests**
  - `TestCostParsed`: `cost: {sacrifice: 2, hp: 3}` gives `Card.Cost == engine.Cost{Sacrifice: 2, HP: 3}`.
  - `TestCostRanges`: `sacrifice: 0`, `sacrifice: 4`, `hp: 0` and `hp: 100` are each a load error naming file, card and key.
  - `TestSelfDestructParsed`: `[after_attack, targeted]` is kept in file order.
  - `TestSelfDestructInvalid`: an empty list, an unknown value and a duplicate are each a load error.
  - `TestShippedCardsHaveNoCost`: the real `data/cards` has every `Cost` zero and no `SelfDestruct`, since prices are the owner's.
- [ ] **Step 2:** `go test ./internal/cards/` fails.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat(cards): summon cost and self-destruct in card data`.

### Task 2: Engine summon costs

**Files:**
- Modify: `internal/engine/actions.go` (`mainActions`: summons via a new `summonActions`; `Apply` `ActSummon`)
- Modify: `internal/engine/types.go` (`EvCost`, `EvSacrifice`)
- Test: `internal/engine/cost_test.go` (new)

**Interfaces:**
- Consumes: Task 1 types.
- Produces:
  - `(g *Game) summonActions(p PlayerID) []Action`, in stable order: hand index, then stance (attack, defense), then sacrifice sets in lexicographic order of ascending slots, then slot.
  - Events:
    - `EvCost = "cost"` (Player payer, Amount HP, Detail `"hp"`);
    - `EvSacrifice = "sacrifice"` (Player owner, Card the sacrificed card, Slot its slot).
  - Apply order as in Global Constraints. The events come in the order `cost`, each `sacrifice`, `summon`, then the sacrificed cards' Xuống mộ `effect` events (via `toGraveyard`).

- [ ] **Step 1: Write failing tests** (fixture cards built in the test)
  - `TestFreeSummonUnchanged`: the action ids for a cost-free card equal the old format, and `Sacrifice` is nil.
  - `TestHPCostLegality`:
    - HP 30, cost 29: listed;
    - HP 29, cost 29: not listed (the spec says HP must be greater);
    - after applying, HP drops by the cost, a `cost` event carries `Amount` 29, and no `damage` event appears.
  - `TestSacrificeLegality`:
    - "Hiến tế (2)" with 1 monster on the field: no summon;
    - with 2 monsters: every pair is listed, with id suffix `:0,1` style and `Sacrifice == []int{0,1}`.
  - `TestSacrificeOnFullField`: 3 monsters, "Hiến tế (1)": summons are listed into each slot freed by its own sacrifice, and never into a slot still occupied.
  - `TestSacrificeApplyOrder`:
    - after `summon:0:1:attack:1`, slot 1 holds the new card;
    - the sacrificed card is in the discard;
    - the events are `sacrifice` then `summon`;
    - a sacrificed `graveyard`-trigger card fires `OnGraveyard` and never `OnDestroyed` (recording fake);
    - a sacrificed `destroyed`-trigger card fires nothing;
    - a sacrificed token vanishes and fires nothing.
  - `TestSacrificedEffectCannotTakeSlot`: a fake `OnGraveyard` that summons a token into the chosen slot fails, because the new card is already there.
  - `TestCombinedCost`: "Hiến tế (1) + Trả máu (3)" is legal only when both are payable; applying it does both.
  - `TestCostedSummonUsesTurnSummon`: after a costed summon, no further summon is listed this turn.
- [ ] **Step 2:** `go test ./internal/engine/` fails.
- [ ] **Step 3:** Implement `summonActions` and the `ActSummon` apply path. Sacrificed slots leave the field without the `destroy` event; their cards go through `toGraveyard` after the new card is placed.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` passes.
- [ ] **Step 5:** Commit `feat(engine): summon costs (Hiến tế, Trả máu)`.

### Task 3: Engine self-destruct

**Files:**
- Modify: `internal/engine/battle.go` (`resolveAttack`: `targeted`, `after_attack`)
- Modify: `internal/engine/phase.go` (End phase start: `own_turn_end`, `opponent_turn_end`)
- Modify: `internal/engine/actions.go` (`Apply`: the `hand_empty` check before `openNextDecision`)
- Create: `internal/engine/selfdestruct.go`
- Modify: `internal/engine/export_test.go` (`(*Game).ForceGameOverForTest(winner PlayerID)`)
- Modify: `internal/engine/types.go` (`EvSelfDestruct`)
- Test: `internal/engine/selfdestruct_test.go` (new)

**Interfaces:**
- Consumes: Task 1 consts; EFX-003 `destroy` (emits `destroy`, fires Bị phá, then `toGraveyard`/Xuống mộ) and the End phase pause (`endPhase`/`resumeEnd`).
- Produces:
  - `EvSelfDestruct = "self_destruct"` (Player owner, Card, Detail = condition), emitted just before that monster's `destroy`;
  - `(g *Game) selfDestructAll(cond string, owners ...PlayerID)`: snapshot, then destroy in order;
  - `(g *Game) hasSD(u *Unit, cond string) bool`.

- [ ] **Step 1: Write failing tests**
  - `TestAfterAttackSelfDestructs`:
    - a surviving `after_attack` attacker is gone after the battle, with events `self_destruct` (Detail `after_attack`), then `destroy`;
    - a direct attack also triggers it;
    - an attacker destroyed in the battle produces no `self_destruct` event.
  - `TestTargetedSelfDestructs`:
    - attacking a `targeted` monster destroys it before battle;
    - the attacker has `Attacked == true`;
    - no `damage` event, and neither HP changes.
  - `TestTargetedAlsoAfterAttackGoesOnce`: a `targeted` defender facing an `after_attack` attacker. Both go, each with exactly one `self_destruct` event.
  - `TestOwnTurnEnd`: an `own_turn_end` monster summoned this turn is gone once `end_turn` enters the End phase, before any discard.
  - `TestOpponentTurnEnd`:
    - it survives its owner's End phase;
    - it goes at the opponent's next End phase.
  - `TestHandEmptyOnLastCardSummon`: summoning a `hand_empty` card with the last hand card destroys it in the same `Apply`.
  - `TestHandEmptySavedByStep5Draw`: sacrificing a Goblin-like `graveyard` card whose fake `OnGraveyard` draws 1 keeps the `hand_empty` monster.
  - `TestHandEmptySnapshot`:
    - an empty hand, slot 0 a `hand_empty` card whose Bị phá draws, slot 1 another `hand_empty` card;
    - both go in one check, slot 0 first.
  - `TestEndPhaseWaitsForSelfDestructDecision`:
    - an `own_turn_end` monster whose fake Bị phá offers a decision;
    - the turn does not pass until the owner chooses;
    - same for `opponent_turn_end`, where the decider is the non-current player.
  - `TestSelfDestructOrder`: two `own_turn_end` monsters in slots 2 and 0 go slot 0 first. The current player's monsters go before the opponent's `opponent_turn_end` ones.
  - `TestSelfDestructStopsOnGameOver`: once game over is set mid-snapshot, the remaining monsters stay and `Turn()` is unchanged.
- [ ] **Step 2:** `go test ./internal/engine/` fails.
- [ ] **Step 3:** Implement:
  - The `targeted` check sits in `resolveAttack` before the battle math: set `Attacked`, self-destruct the target, then apply the attacker's `after_attack`.
  - The End phase start conditions run in `enterPhase` for `PhaseEnd`, before `endPhase()`.
  - The `hand_empty` check runs at the end of `Apply`'s action switch, before `openNextDecision`.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` passes.
- [ ] **Step 5:** Commit `feat(engine): self-destruct conditions`.

### Task 4: Keywords live, condition labels, agent

**Files:**
- Modify: `internal/cards/keywords.go` (`sacrifice`, `blood`, `self_destruct` → `Live: true`; `Keyword.Conditions`)
- Modify: `internal/server/keywords.go` and its test, if the shape needs it
- Modify: `internal/agent/claude.md.tmpl`, `agent/strategy.md`, the `play` tool description in `internal/mcpserver/tools.go`
- Test: `internal/cards/keywords_test.go`, `internal/server/keywords_test.go`, `internal/agent/workdir_test.go`

**Interfaces:**
- Produces:
  - `cards.Condition{ID, Label string}` (JSON `id,label`);
  - `cards.Keyword.Conditions []Condition \`json:"conditions,omitempty"\``, set only on `self_destruct`, with the five ids and labels in Global Constraints order;
  - `GET /api/keywords` returns all five, `self_destruct` carrying `conditions`.

- [ ] **Step 1: Write failing tests**
  - `TestKeywordsAllLive`: `LiveKeywords()` has 5 entries in order, and `self_destruct.Conditions` matches the five labels exactly.
  - `TestKeywordsEndpointConditions`: the JSON has `conditions` only on `self_destruct`.
  - `TestWorkdirCosts`: the generated `CLAUDE.md` contains:
    - "Hiến tế", "Trả máu", "Tự huỷ";
    - the sacrifice action id example `summon:<hand>:<slot>:<stance>:<s1>,<s2>`;
    - each condition label.
- [ ] **Step 2:** The tests fail.
- [ ] **Step 3:** Implement. The template explains:
  - costs: HP must stay above the cost, and sacrifice fires Xuống mộ;
  - the five conditions with their timing, including the deliberate last-card `hand_empty` case;
  - that `cost` and `self_destruct` appear on cards in the view.

  The `play` description mentions `sacrifice` on summon actions. `strategy.md` gets one line on weighing a sacrifice against the cards lost.
- [ ] **Step 4:** `go test ./cmd/... ./internal/...` passes.
- [ ] **Step 5:** Commit `feat: summon cost keywords live for the UI and the agent`.

### Task 5: Rules text on the card (UI)

**Files:**
- Modify: `ui/src/types/game.ts` (`Card.cost?: {sacrifice?: number; hp?: number}`, `Card.self_destruct?: string[]`, `Action.sacrifice?: number[]`), `ui/src/types/keyword.ts` (`conditions?: {id; label}[]`)
- Create: `ui/src/components/card/RulesText.tsx` + `RulesText.stories.tsx`
- Modify: the four faces + `faceProps.ts` (detail size renders `RulesText` from `card`; the separate `effect` prop is removed and callers updated)
- Test: stories; `ui/src/utils/rulesLines.test.ts`

**Interfaces:**
- Consumes: EFX-003 `EffectText`/keyword chip styling (reuse its chip + tooltip), and `Keyword` from `getKeywords`.
- Produces:
  - `RulesText({ card: Card; keywords?: Keyword[] })` renders up to three lines, in order:
    - cost: chips "Hiến tế (X)" / "Trả máu (X)", joined by " · ";
    - self-destruct: chip "Tự huỷ:" plus the condition labels joined by ", ";
    - effect: the EFX-003 keyword chip plus the body.

    Each chip has the keyword's tooltip. Without `keywords`, it draws plain text with the same labels where known; the effect body is always shown.
  - `rulesLines(card, keywords): string[]`: plain text, the same lines, for the log and tests.

- [ ] **Step 1: Write failing tests**
  - `rulesLines` gives `["Hiến tế (2) · Trả máu (3)", "Tự huỷ: sau khi đánh, khi bị nhắm đến", "Xuống mộ: rút 1 lá."]` for a card with all three, and `[]` for a vanilla card.
  - Stories `Card/RulesText`:
    - `CostOnly`, `SelfDestructOnly`, `AllThree`: each chip shows its tooltip on hover;
    - `NoKeywords`: no crash.
  - Card-face detail stories still pass axe.
- [ ] **Step 2:** The tests fail.
- [ ] **Step 3:** Implement, and update every caller of the removed `effect` prop.
- [ ] **Step 4:** `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook` pass.
- [ ] **Step 5:** Commit `feat(ui): cost and self-destruct on the card`.

### Task 6: Summon flow with a sacrifice step, log and board

**Files:**
- Modify: `ui/src/utils/cursor.ts` (new mode `{ kind: "sacrifice"; handIdx; stance; need; candidates: number[]; chosen: number[]; idx; menuAt }`), `ui/src/utils/cursor.test.ts`
- Modify: `ui/src/utils/actionLabel.ts` (summon menu entries show the cost, e.g. "Summon thế Tấn công (Hiến tế 2 · Trả máu 3)")
- Modify: `ui/src/components/duel/DuelTable.tsx` (hint "Chọn N quái để hiến tế · Enter chọn/bỏ · Esc huỷ"; chosen sacrifices marked; pointer clicks toggle)
- Modify: `ui/src/utils/describeEvent.ts` (+ test) and `ui/src/utils/boardEffects.ts` (+ test)
- Modify: `ui/src/pages/DuelPage.stories.tsx` (new stories)

**Interfaces:**
- Consumes: `Action.sacrifice` from `legal`.
- Produces:
  - Flow for a stance entry whose legal summons carry `sacrifice`:
    - enter `sacrifice` mode with `need` = that list's length and `candidates` = the union of their slots, ascending;
    - `←`/`→` walk the candidates; Enter toggles;
    - when `chosen.length == need`, the slot step starts with the slots of the legal summons whose sacrifice equals `chosen` (sorted); with exactly one such slot, it sends at once;
    - Esc in the sacrifice step returns to the stance menu, sending nothing;
    - Esc in the slot step returns to the sacrifice step, with the choice kept.
  - HP-only summons need no extra step.
  - Log lines:
    - `cost`: "<who> trả <n> máu";
    - `sacrifice`: "<who> hiến tế <card>";
    - `self_destruct`: "<card> tự huỷ (<condition label>)", using the keyword conditions, or the raw id when they are absent.
  - Board: `sacrifice` animates like a destroy (fly to graveyard). `self_destruct` adds nothing, since its `destroy` already animates.

- [ ] **Step 1: Write failing tests**
  - `cursor.test.ts`:
    - "Hiến tế (2)" with candidates [0,1,2]: toggling 0 then 2 enters slot mode with the slots from the matching actions;
    - Esc from sacrifice mode gives the menu and `send` undefined;
    - Esc from slot mode gives sacrifice mode with `chosen` kept;
    - a single matching slot sends that action id;
    - toggling an already chosen candidate removes it.
  - `describeEvent` / `boardEffects` unit tests for the three new events.
  - Story `Pages/DuelPage/SacrificeSummon`: keyboard through the stance, sacrifice and slot steps sends exactly one `summon:…:0,2`. A held Enter (`repeat`) sends nothing extra.
  - Story `Pages/DuelPage/SacrificeEscape`: Esc in the sacrifice step sends nothing and shows the stance menu.
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** All UI gates pass.
- [ ] **Step 5:** Commit `feat(ui): sacrifice step, cost and self-destruct in the log`.

### Task 7: Rules guide and docs

**Files:**
- Modify: `ui/src/components/help/HowToPlayDialog.tsx` (+ `examples.ts` if needed), help stories
- Modify: `docs/HowToPlay.md`, `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md`

**Interfaces:**
- Consumes: keywords (all five live), `RulesText`.

- [ ] **Step 1: Write failing tests**
  - Story `Help/HowToPlayDialog/Keywords` lists exactly the five labels.
  - Story `Help/HowToPlayDialog/SummonCosts`: the summon tab shows "Hiến tế" and "Trả máu" with an example card rendered through `RulesText`.
- [ ] **Step 2:** They fail.
- [ ] **Step 3:** Implement the guide:
  - Summon tab: costs, with the HP > cost rule and the sacrifice slot rule.
  - New "Tự huỷ" content: the five conditions and their timing, including the last-card case.
  - The trigger table gains the rows "bị hiến tế → Xuống mộ" and "tự huỷ → Bị phá + Xuống mộ".

  Use the same terms as EFX-003 ("quái", "người sở hữu", "đối phương", "kích hoạt"; no log details). `docs/HowToPlay.md` says the same. `CLAUDE.md` documents:
  - the YAML keys and their ranges;
  - the action id with sacrifice;
  - the apply order;
  - the five conditions and the snapshot rule;
  - the new events;
  - the UI sacrifice step in the keyboard model.

  `docs/TECHNICAL_OVERVIEW.md` gets the action id and events. `TODO.md`: `RUL-005` done (dated, linking spec + plan).
- [ ] **Step 4:** Full gates:
  - `go test ./cmd/... ./internal/... -race`;
  - the UI gates;
  - `make build`.
- [ ] **Step 5:** Commit `feat(ui): summon costs and self-destruct in the rules guide`, then `docs: summon costs and self-destruct (RUL-005)`.
