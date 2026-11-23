# Card Fight: effect keywords and the "Xuống mộ" trigger (`EFX-003`)

Date: 2026-11-23. The owner chose the keyword set, their meaning, approach A (keywords as structured data) and this order: keywords first, then summon costs (`RUL-005`, `2026-11-22-summon-costs-design.md`). TODO: `EFX-003` (new).

## Purpose

Card effect text is free prose today: "Khi bị phá: rút 1 lá." The owner wants every effect written with a fixed set of **keywords**:

- each keyword drawn in its own colour;
- each keyword with a tooltip that explains it;
- the rules guide teaching them.

This prepares the summon-cost mechanics, whose keywords join the same system. It also adds a second trigger, **Xuống mộ**, because the owner wants some effects to fire whenever a card reaches the graveyard, not only when it is destroyed.

## The keywords

| keyword | meaning | colour | live in this work |
|---|---|---|---|
| **Bị phá:** … | effect that fires when this monster is destroyed | orange (proposed) | yes |
| **Xuống mộ:** … | effect that fires when this card reaches its owner's graveyard | purple (proposed) | yes |
| **Hiến tế (X)** | summon cost: send X of your monsters to the graveyard | yellow (owner) | defined only; used by `RUL-005` |
| **Trả máu (X)** | summon cost: pay X HP | red (owner) | defined only; used by `RUL-005` |
| **Tự huỷ:** … | condition under which this monster destroys itself | grey (proposed) | defined only; used by `RUL-005` |

The colours marked proposed are the designer's to confirm. Every colour must stay readable on both the light parchment face and the dark panels.

## What triggers what (owner, 2026-11-23)

| a card reaches the graveyard because it… | Bị phá | Xuống mộ |
|---|---|---|
| lost a battle | ✅ | ✅ (Bị phá first) |
| was sacrificed (`RUL-005`) | ❌ | ✅ |
| self-destructed (`RUL-005`) | ✅ | ✅ (Bị phá first) |
| was discarded from the hand in the End phase | ❌ | ✅ |

- A token never reaches the graveyard (it vanishes), so it triggers neither.
- A card has at most one effect, with one trigger. So one event fires at most one of a card's hooks. "Bị phá first" matters only for the order of events in the log.

**Discarding a "Xuống mộ" card in the End phase fires its effect.** Example: discarding Goblin Scout draws 1. The hand stays over the limit, so the player discards again. This is not a loop: the player picks what to discard, and an empty deck draws nothing.

**The End phase waits for decisions.** A "Xuống mộ" effect fired by an End phase discard may offer a decision. The End phase then pauses until it is answered, before the hand-limit check and the turn pass. This is the same rule the owner set for self-destruct at End phase in `RUL-005`, and the same pause both features need, so it is built once here.

## Card changes

- **Goblin Scout:** "Xuống mộ: rút 1 lá." (was "Khi bị phá: rút 1 lá.")
- **Slime:** "Bị phá: có thể triệu hồi 1 Slime con (ATK 1 / DEF 1) vào ô trống, tư thế tùy chọn." Only the keyword changes.

## Goals

- An effect's trigger is **data**, never prose. The keyword the player reads always matches the hook that runs.
- One definition per keyword (label, colour, explanation). That one definition feeds:
  - the card text;
  - the tooltips;
  - the rules guide;
  - the agent prompt.
- **Tooltips in the duel and in the shop:** hovering a keyword wherever effect text is shown pops up its explanation. That covers the card detail panel in the duel and the card detail in the pack-opening overview.
- The agent (Claude) reads each card's trigger, and knows the keyword meanings.

## Non-goals

- More than one effect per card.
- New effects beyond Goblin Scout's change.
- The cost and self-destruct mechanics themselves (`RUL-005`).

## Anti-goals

- **A keyword that lies.** For example, text says Xuống mộ while the script runs on destruction.
- **Keyword definitions copied by hand into several places, then drifting apart.**
- **A tooltip that hides game state, or blocks the keyboard flow.**

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. Keywords as structured data.** The effect declares `trigger`; its `text` is only the body. Costs and self-destruct come from their own fields (`RUL-005`). The UI composes "keyword + body". | Cannot be misspelt. The loader checks that trigger and script agree, and the agent gets a clean trigger. Two card files to migrate. | ✅ |
| B. Free text, the UI highlights known keyword prefixes. | Almost no data change, but a typo silently loses its colour, and the text can disagree with the script. | |

## Design

### Card data

```yaml
effect:
  trigger: graveyard            # destroyed | graveyard
  script: goblin_scout.lua
  text: "rút 1 lá."             # the body only, without the keyword
```

- `trigger` is required on every effect; its values are `destroyed` (Bị phá) and `graveyard` (Xuống mộ).
- The loader rejects:
  - a missing or unknown trigger;
  - a body that starts with a keyword;
  - a script whose trigger hook does not match the declared trigger (the effects loader checks this, see below).

### Engine and effects

- A new Lua trigger hook, `on_graveyard(ctx)`, beside `on_destroyed(ctx)`.
  - A script defines exactly the hook its card's `trigger` names. A load error names the file otherwise.
  - Same `ctx` and the same permissions as `on_destroyed`: `draw`, `offer`, `free_slots`, `summon_token`.
  - A decision offered from `on_graveyard` behaves exactly like one offered from `on_destroyed`.
- The engine fires `on_graveyard` whenever a non-token card enters its owner's graveyard:
  - from `destroy` (battle today; self-destruct later), after `on_destroyed`;
  - from the End phase discard;
  - from sacrifice later (`RUL-005`), which fires only `on_graveyard`.
- The existing `effect` event names which trigger fired. Its `Detail` is `destroyed` today; it gains `graveyard`.
- **End phase pause, general from the start** (design call; `RUL-005` reuses it unchanged):
  - While any decision is open or queued during the End phase, the phase does not run its hand-limit check or pass the turn.
  - Once the last one closes, the End phase continues from where it paused.
  - It works from any entry point: the discard action, and offers queued when the End phase begins.
  - The decider can be either player, and several decisions can come in a row.
  - Only the discard case is reachable with today's cards, so the opponent-decider, phase-start and several-decision cases are tested with a fake `Effects`.
  - `match.WaitForTurn` and the UI replay must cope with a turn that has not passed yet.
- `engine.Card` gains `Trigger` (`destroyed` | `graveyard`, empty with no effect); `Text` stays the body. Both views carry them. Hidden information is unchanged: a card's trigger is as public as its text.

### Keyword definitions

The five definitions live **once, in Go** (label, colour token name, one-line explanation in Vietnamese, and a `live` flag):

- **Only live keywords reach players and Claude** (design call). In this work Bị phá and Xuống mộ are live. Hiến tế, Trả máu and Tự huỷ are defined but not live: they are not sent to the guide or the agent prompt. `RUL-005` flips them live in the same change that ships their rules. That way the guide and the prompt never describe a mechanic that does not exist yet, and Claude never writes lessons about one.

- `GET /api/cards` (or a sibling endpoint, builder's call) sends them to the UI.
- They are merged into the agent's prompt, so Claude reads the same explanations.
- The UI holds no copy of the explanations. It maps each colour token name to a theme token.

### UI

- **Composed text.** Wherever effect text is shown, it reads as a coloured keyword then the body, for example **Xuống mộ:** rút 1 lá. The places:
  - the card faces at detail size;
  - the card detail panel;
  - the shop overview detail;
  - the rules guide.
- With `RUL-005`, cost keywords ("Hiến tế (2)", "Trả máu (3)") and "Tự huỷ: …" join the same line format through the same component.
- **Tooltip.** Hovering a keyword shows its explanation, in the duel's card detail and in the pack-opening overview detail. Pressing a key or moving the cursor closes it. It never takes focus away from the table and never blocks a duel key.
- **The log** still says "Hiệu ứng <card>: …", now with the composed text.
- **Rules guide** (`HowToPlayDialog` + `docs/HowToPlay.md`, in sync):
  - a section listing the keywords, each in its colour with its explanation, built from the same definitions;
  - the effects tab uses the new wording, and shows Goblin Scout as Xuống mộ;
  - the trigger table above, written for players, with only the rows that exist now (battle loss, End phase discard). `RUL-005` adds the sacrifice and self-destruct rows.
- On the Storybook track, the keyword colours and the tooltip look go through the designer first.

### Agent

- The `play` tool description, the prompt and `agent/strategy.md` explain both triggers, using the shared definitions.
- They point out that discarding Goblin Scout in the End phase now draws a card.

## Calls made in the design (not asked of the owner; check them)

- Proposed colours: Bị phá orange, Xuống mộ purple, Tự huỷ grey. The owner set Hiến tế yellow and Trả máu red.
- A battle loss fires Bị phá then Xuống mộ, in that order.
- Only live keywords (Bị phá, Xuống mộ) appear in the guide and the agent prompt until `RUL-005` ships.
- The End phase pause is built general now, so `RUL-005` does not rework the engine core.
- Keyword definitions live in Go and reach the UI through the API, never copied by hand.
- The tooltip closes on any key or cursor move and never takes focus.

## Left to the builder

- Endpoint shape for the definitions, and the field names.
- Colour token names and the exact theme colours (designer).
- The tooltip component (Chakra v3 `Tooltip`), and whether keyboard focus can also open it in the detail panel.
- Event `Detail` values beyond `destroyed` / `graveyard`, if more are needed.
- Tests. Each rule here needs one that fails without it:
  - the trigger/hook mismatch load error;
  - a discard firing Xuống mộ;
  - a battle loss firing both triggers in order;
  - a token firing nothing;
  - the End phase pausing for a decision from a discarded card;
  - the composed text and tooltip.
