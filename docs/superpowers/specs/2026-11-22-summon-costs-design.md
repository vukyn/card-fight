# Card Fight: summon costs and self-destruct (`RUL-005`)

Date: 2026-11-22, revised 2026-11-23. The owner chose per-card costs (no default by rarity) and approach A (engine rules declared in card data). TODO: `RUL-005` (new).

**Builds on `EFX-003`** (`2026-11-23-effect-keywords-design.md`), which ships first. That work provides:
- the keyword system (**Hiến tế (X)**, **Trả máu (X)**, **Tự huỷ:** are defined there);
- the `on_graveyard` trigger (**Xuống mộ**);
- the End phase pause for decisions.

## Purpose

Strong cards (epic, legendary) cost nothing today. Any card is summoned from the hand, once per turn, and attacks that same turn (`RUL-004`). So a Legendary Dragon (9/7) reaches the field as easily as a Slime (1/2), and the Aggro deck (20 of 30 cards rare or higher) has no reason to play weak cards.

The owner wants three new mechanics as a **price for strong cards**, so weak cards earn a place again:

- **Sacrifice** (keyword **Hiến tế (X)**): send your own monsters to the graveyard to summon.
- **Blood** (keyword **Trả máu (X)**): pay HP to summon.
- **Self-destruct** (keyword **Tự huỷ:**): the monster destroys itself when a condition happens.

**The owner sets each card's price.** There is no default by rarity: a card with no price is summoned free, as today.

## Goals

- A card's YAML can declare a **summon cost**: sacrifice N, pay N HP, or both.
- A card's YAML can declare one or more **self-destruct conditions** (list below).
- The engine enforces all of it. `LegalActions` lists only summons whose cost can be paid. The UI and MCP still never evaluate rules.
- Both seats see each card's cost and self-destruct conditions. They are public card data, like ATK and DEF.
- The agent (Claude) can read them and plan with them.
- The human sees them in the card detail panel, can pick the sacrifices with the keyboard or the mouse, and can learn them in the rules guide.

## Non-goals

- Choosing the actual prices for the 20 cards. The owner does it, card by card. The mechanism ships with whichever prices the owner has listed by then (possibly none).
- Costs for anything other than a normal summon from the hand. Tokens summoned by effects (`summon_token`) pay nothing and have no self-destruct.
- Other costs: discarding from the hand, banishing, and so on.
- Self-destruct triggered by effects, or Lua access to costs. Lua stays as it is.
- Deck-building limits by rarity (a possible later lever, not this work).

## Anti-goals

- **A cost that can kill its payer.** Paying HP can never end the game.
- **A stuck match.** For example: a summon that removes its card from the hand and then cannot complete, or a self-destruct that waits on something that never happens.
- **Hidden information leaking.** Costs and conditions are card data. Showing them must not reveal a hand, a deck order or a draw.
- **Rules evaluated in the UI or in MCP.**

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. Engine rules declared in card data.** YAML `cost` + `self_destruct`. The engine checks costs in `LegalActions`, puts sacrifices in the summon action id, and fires the self-destruct conditions itself. | One place for the rules. The legal list is always right, for the agent too, and the data is easy for the owner to fill in. Touches engine, view, agent prompt and UI. | ✅ |
| B. Costs in the engine, self-destruct in Lua (new triggers + `ctx.destroy_self`). | Flexible for future effects, but it widens the Lua sandbox (an owner decision). Every card needs a script for a simple keyword, and the agent learns the condition only from the text. | |
| C. Like A, but sacrifices picked through a decision dialog (the Slime mechanism). | Short action ids and an existing UI, but the summon splits into two steps, with a half-done state (summoned but not yet paid). | |

## Card data

Two new optional keys on a card in `data/cards/*.yaml`:

```yaml
- id: legendary_dragon
  ...
  cost: { sacrifice: 2, hp: 3 }       # either key may be absent; both absent = free
  self_destruct: [after_attack]       # one or more conditions; absent = never
```

- `cost.sacrifice`: integer 1 to `MaxField` (3).
- `cost.hp`: integer 1 to 99.
- `self_destruct`: a non-empty list of distinct values from `after_attack`, `own_turn_end`, `opponent_turn_end`, `hand_empty`, `targeted`.
- The loader rejects anything else with an error that names the file and the card, like the other card keys (strict keys).

These fields are carried on `engine.Card`, so they travel with the card wherever it goes (hand, field, discard, events), and they appear in both views.

## Rules

### Summon cost

A summon from the hand is legal only if its whole cost can be paid at that moment:

- **HP:** the player's HP must be **greater than** `cost.hp`. Paying leaves at least 1 HP.
- **Sacrifice:** the player must have at least `cost.sacrifice` monsters on their field. Any of their own monsters can be sacrificed, tokens included. The monsters chosen are part of the action.
- **The slot** can be any slot that is empty **after** the sacrifices, so the new card may take a sacrificed monster's slot.
- **Still once per turn.** A costed summon uses the turn's one summon, like any other.

Applying a costed summon:

1. The card leaves the hand.
2. The HP is paid (a public `cost` event with the amount; it is not damage and can never end the game).
3. The sacrificed monsters leave the field.
4. The new card is placed in its slot and stance, with `summoned_turn` = this turn. It can attack this turn, as today (`RUL-004`).
5. Each sacrificed monster goes to its owner's graveyard. A token vanishes, as today. **A sacrifice fires Xuống mộ, never Bị phá** (owner, 2026-11-23). So a sacrificed Goblin Scout draws, and a sacrificed Slime does nothing. A decision offered by a Xuống mộ effect opens after the action resolves, as today.

Placing the new card (step 4) before the sacrificed monsters' effects run (step 5) means no effect can fill the chosen slot first.

**Action id.** The summon action keeps its current shape and adds the sacrificed slots, ascending, only when the card has a sacrifice cost:

```
summon:<hand>:<slot>:<stance>            free, or HP cost only (unchanged)
summon:<hand>:<slot>:<stance>:<s1>,<s2>  with sacrifice: the slots of the sacrificed monsters
```

The field has 3 slots, so the number of combinations stays small. `Action` gains a `sacrifice []int` field (the slots), so the UI and the agent never parse the id.

### Self-destruct

When its condition happens, a monster **counts as destroyed**: it goes to its owner's graveyard, and it fires **Bị phá then Xuống mộ** (`EFX-003`). Its owner loses no HP. An event names the reason (`self_destruct` with the condition), followed by the usual `destroy`.

| condition | when it fires |
|---|---|
| `after_attack` | Right after this monster's attack has been resolved, if it is still on the field. **An attack whose target self-destructed on `targeted` counts as resolved** (owner, 2026-11-22), so an `after_attack` attacker goes too. |
| `own_turn_end` | When its owner's End phase begins. Its first End phase is the turn it was summoned, so it stays for that one turn of its owner. |
| `opponent_turn_end` | When the opponent's End phase begins, so the first one after it arrived. It holds the field through one opponent turn, then goes. |
| `hand_empty` | Whenever its owner's hand is empty while it is on the field, checked after every action resolves. **This includes summoning it with the last card in the hand:** it is destroyed at once. The owner wants this on purpose, so players have to plan. A card drawn in the same action (for example a sacrificed Goblin Scout's draw) refills the hand first, so the monster stays. |
| `targeted` | When an opponent's attack picks it as the target. It is destroyed **before** the battle is resolved. The attacker counts as having attacked this turn, no battle happens and nobody loses HP. |

Shared rules:

- A monster with several conditions goes at the first one that happens.
- Conditions are checked only while the game is not over.
- **One snapshot per check, no re-check** (owner, 2026-11-22). The set of monsters that self-destruct together is fixed once, when the check runs. They then go in field order (slot 0 first), the current player's field before the opponent's. A draw from one of their Bị phá or Xuống mộ effects does not save a `hand_empty` monster already in that set, and does not start another check. Example: an empty hand, a `hand_empty` Goblin Scout in slot 0 and another `hand_empty` monster in slot 1. Both go, even though the Goblin Scout draws.
- **When the `hand_empty` check runs:** once after each action has fully resolved (a sacrifice's step 5 effects included, so a sacrificed Goblin Scout's draw does refill the hand first), and before decisions open.
- **The End phase waits for self-destruct decisions** (owner, 2026-11-22):
  - `own_turn_end` and `opponent_turn_end` fire when the End phase begins, before the discard.
  - If a Bị phá or Xuống mộ effect of one of them offers a decision (Slime), the End phase pauses until every such decision is answered. The decider is the monster's owner, who may be the player whose turn is ending or the opponent.
  - Only then come the discard (if the hand is over the limit) and the turn pass.
  - So a Slime token from an `own_turn_end` Slime arrives in its owner's own turn.
  - This uses the End phase pause that `EFX-003` builds. While it is open, `Actor()` is the decider, as for any decision.
- Outside the End phase, decisions offered by self-destruct effects open after the action resolves, as today.

## What each part changes

- **`internal/cards`:** parse and validate `cost` and `self_destruct`, and carry them to `engine.Card`.
- **`internal/engine`:**
  - `LegalActions`: costed summons with their sacrifice sets.
  - `Apply`: paying a cost and sacrificing.
  - The five self-destruct hooks: battle, the End phase, after each action resolves, attack declaration.
  - New event types.
  - `Card` and `Action` fields. Views carry them for both seats.
  - `Ruleset` is unchanged.
- **`internal/mcpserver` and the agent:**
  - The `play` tool description, the agent prompt and `agent/strategy.md` explain costs, the new action id and the five conditions.
  - The agent sees costs and conditions on cards in its view.
- **UI:**
  - The card detail shows the cost and the conditions as keywords from `EFX-003`, built from the data (for example **Hiến tế (2)** · **Trả máu (3)** and **Tự huỷ:** sau khi đánh), with their colours and tooltips.
  - The summon flow becomes **stance → sacrifices → slot**. The sacrifice step lets the player toggle their own monsters (keyboard and mouse) until exactly N are chosen; the slot step then offers the slots empty after those sacrifices.
  - The log describes cost payments and self-destructs.
  - The board shows a self-destruct as a destroy (same animation).
  - Storybook stories cover each new state (Storybook design track).
- **Rules guide and docs:** `HowToPlayDialog` and `docs/HowToPlay.md` get the three mechanics, in sync.

## Calls made in the design (not asked of the owner; check them)

- HP cost: HP must be **greater than** the cost, so paying never ends the game.
- Tokens may be sacrificed.
- A self-destructed monster counts as destroyed: Bị phá then Xuống mộ. (A sacrifice fires only Xuống mộ: owner's rule.)
- The new card is placed before the sacrificed monsters' effects run.
- Costs apply only to a summon from the hand. Effect tokens pay nothing.
- `own_turn_end` fires first on the turn the monster arrived. `opponent_turn_end` fires at the next opponent End phase.
- Self-destruct order: field order, current player first.
- Cost and condition text in the UI is generated from data, not written per card.

## Left to the builder

- Event type names and their exact fields.
- How the costs and conditions look on the card face, if at all. The detail panel is required; a small badge on the face is optional. On the Storybook track the look goes through the designer first.
- How the UI marks chosen sacrifices.
- The exact Vietnamese wording of the generated text, as long as it stays consistent with the rules guide.
- Test layout. Each rule above needs a test that fails without it, including the `hand_empty` summon case, the Goblin Scout draw that saves it, a sacrifice whose effect could fill a slot, an HP cost exactly equal to the HP (illegal), and `targeted` leaving the attacker marked as attacked.
