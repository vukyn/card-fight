# Card Fight: activated effects — Mỗi lượt and Dưới mộ (`EFX-005`)

Date: 2026-11-23. The owner approved the design in conversation. TODO: `EFX-005` (opened by `EFX-004`).

## Purpose

So far every effect fires by itself: Bị phá, Xuống mộ, Tiêu diệt. The owner wants a second kind, effects **the player chooses to activate**, through two new keywords:

- **Mỗi lượt** (`per_turn`): the card's effect can be activated once per turn, only while the card is on its owner's field.
- **Dưới mộ** (`from_graveyard`): the card's effect can be activated while the card lies in its owner's graveyard.

No shipped card uses them yet. They are tools for cards the owner will design next.

## Goals

- **Activation is a legal action.** It is listed by `LegalActions` and applied by `Apply`, so the human and the agent use it like any other move. The UI and MCP still never evaluate rules.
- **One Lua hook `on_activate(ctx)`** runs the effect for both keywords.
- **Once per turn**, for each card instance.
- **The graveyard can be opened and browsed** in the UI. It is public, so either side's can be viewed, and the player's activatable cards can be activated from there.

## Non-goals

- Activating on the opponent's turn, or responding to the opponent's moves (no chain).
- Activation costs. If a card needs one later, it is added then.
- A banished / removed-from-play zone. A Dưới mộ card stays in the graveyard.
- Shipping a card that uses either keyword.

## Anti-goals

- **A card activated twice in one turn.**
- **An activation listed outside its owner's Main 1 / Main 2,** or while a decision is open.
- **An effect that can read or move hidden information.** The graveyard is public, and hands and decks stay hidden.
- **A graveyard index that changes under the player** between listing and applying.

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. A new `activate` action in the engine, plus the Lua hook `on_activate`** | It reuses the legal-action path, the same as summon and attack, and each card keeps its own effect in Lua. It needs engine, Lua, agent and UI work. | ✅ (owner) |
| B. An engine-only keyword rule | Every card's effect is different, so it cannot express card effects. | |
| C. Activation through the decision dialog | Activation is a player's own initiative, not an answer to an offer. It would also need an offer source with nothing to trigger it. | |

## Rules (owner-approved)

- **When:** in the activating player's own Main 1 or Main 2, while no decision is open or queued. Never in Draw, Battle or End, and never on the opponent's turn.
- **Mỗi lượt:**
  - A field monster whose card has `effect.trigger: per_turn` can be activated once per turn.
  - A monster summoned this turn may activate. Changing stance or attacking does not matter.
  - The flag resets at its owner's turn start, alongside `Attacked`.
- **Dưới mộ:**
  - A graveyard card whose card has `effect.trigger: from_graveyard` can be activated once per turn per copy, identified by its graveyard index.
  - After activation the card **stays in the graveyard**.
  - The used set resets at its owner's turn start. Cards never leave the graveyard today, so indices are stable.
- Activation **does not use the turn's summon** and has no cost.
- **Tokens** have no effects, so they never activate.

## Card data and Lua

- `effect.trigger` accepts `per_turn` and `from_graveyard`. Both map to the hook `on_activate`, using the same load checks as the other triggers: a script defines exactly the hook its trigger needs.
- `on_activate(ctx)`:
  - gets the trigger `ctx`;
  - may `draw`, `summon_token` and `offer` (a decision opens after the action resolves, as today);
  - may call `ctx.add_atk(n)` only when activated as **Mỗi lượt**, since the source is then a field unit. As **Dưới mộ**, `add_atk` is a script error (there is no unit).
- The Lua sandbox widening (`on_activate`, `add_atk` in it) is owner-approved here. Nothing else changes.

## Engine

- **Actions:**
  - `activate:field:<slot>` (`Action.FieldIdx` = slot);
  - `activate:grave:<idx>` (a new `Action.GraveIdx`, -1 when unused).
  - Type `ActActivate`.
  - Listed during the owner's Main phases, after summons and stance changes, in slot order, then graveyard order.
- **State:**
  - `Unit.Activated bool` (`json:"activated,omitempty"`), reset at turn start;
  - a per-player set of graveyard indices activated this turn, reset at that player's turn start.
- **Apply:**
  1. mark the card used;
  2. emit `activate` (Player owner, Card, Slot for field or `Detail` `"grave:<idx>"`);
  3. emit the `effect` event (`Detail` `per_turn` / `from_graveyard`);
  4. call `Effects.OnActivate(api, owner, card)`, with the source slot known for Mỗi lượt;
  5. after that, the existing `hand_empty` check, the decision opening and the End-phase logic run as for any action.
- **Views:** `activated` on units. Graveyards are already in both views.

## Keywords

- `per_turn` "Mỗi lượt": colour token `keyword.per_turn` (teal, proposed), live. Explain: "Khi quái này ở trên field, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2."
- `from_graveyard` "Dưới mộ": colour token `keyword.from_graveyard` (indigo, proposed), live. Explain: "Khi lá này nằm trong mộ, người sở hữu được kích hoạt hiệu ứng một lần mỗi lượt, trong Main 1 hoặc Main 2. Lá vẫn nằm lại trong mộ."
- They are the 8th and 9th keywords.

## Agent

- The prompt, the `play` description and `strategy.md` explain the two keywords, the action ids and the timing.
- The chat labels the `activate` event.

## UI

- **Field:** a monster's action menu shows "Kích hoạt" when `activate:field:<slot>` is legal. Enter or a click sends it.
- **Graveyard viewer:**
  - Clicking either side's discard pile, or pressing `G` (your own graveyard), opens a dialog listing that graveyard's cards, newest last.
  - Each card renders with `RulesText` at a readable size.
  - Cards whose `activate:grave:<idx>` is legal are lit and have a "Kích hoạt" button.
  - The arrows move between cards, Enter activates a lit card, and Esc closes. The duel keys are off while it is open.
  - Opening Claude's graveyard is read-only.
- **Log:** "<who> kích hoạt <card>".
- **Rules guide** (both copies): the activated-effects rules and the two keywords (nine in all). The keyboard model gains `G`.

## Calls made in the design (not asked of the owner; check them)

- A Dưới mộ copy is identified by its graveyard index, and activation leaves it in place.
- Activations are listed after summons and stance changes.
- `G` opens your own graveyard, and a click opens either side's.
- `add_atk` in `on_activate` works only for Mỗi lượt.
- Colours: teal and indigo.

## Left to the builder

- Event field details beyond those named.
- The exact dialog layout (Storybook track: the designer first).
- Test layout. Each rule above needs a failing-without-it test. These include:
  - a second activation in the same turn;
  - activation outside Main, or with a decision open;
  - the flags resetting next turn;
  - the graveyard card staying after activation;
  - `add_atk` from the graveyard being an error;
  - a token never activating.
