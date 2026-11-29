# Engine-owned placement: slot first, then stance (`WEB-023`)

## Intent

The owner wants every placement to pick the **slot first, then the stance**, the same way everywhere (owner, 2026-11-29: "đổi thành ô trước cho đồng nhất"). They also chose that the **engine** owns these steps, so a script no longer builds its own `attack:<slot>` / `defense:<slot>` list.

The Lạc Hồng and Tây Du cards that place monsters (`CRD-010`, `CRD-013`/`CRD-016`) should be written against this API from the start.

## Today

16 scripts place a monster or a token through `summon_card`, `summon_self` or `summon_token`, each with its own slot and stance handling:

- **A combined slot × stance list:** Slime, Wolf Pup, Knight's Page, Dragon Tomb, Blood Resurrection, and the stance step of Dragon Egg, Baby Goblin, Goblin Queen, Goblin Village, Elite Swordsman, Squire and Dragon Whelp.
- **A slot pick with a fixed stance:**
  - Dark Elf: defence; one free slot places at once.
  - Dragon Matriarch: defence, offered as `hand:<ô>` / `deck:<ô>`.
- **No choice at all:**
  - Goblin Rally: defence in the lowest free slot.
  - Stone Golem: compulsory, the lowest free slots.

The ids differ per card (`stance:<id>:<n>`, `place:<id>`, `hand:<ô>` ...).

The hand summon in the UI asks for the stance first (one menu entry per stance), then the slot.

## Design

### Lua API (v35)

The existing calls gain a short form that leaves the slot and the stance to the engine:

- `ctx.summon_card(zone, id)`;
- `ctx.summon_self()`;
- `ctx.summon_token(player, {id})`, own field only.

The short form queues a **placement**. A script may also pass `stance = "attack" | "defense"` to fix the stance and skip that step, as Dark Elf and Matriarch need: `ctx.summon_card(zone, id, {stance = "defense"})`, and likewise for the other two calls.

Allowed in the same hooks as today's long form. The long form keeps working, but every shipped card moves to the short form (owner decision 2: Goblin Rally and Stone Golem ask for the slot too, with a fixed defence stance).

### Engine

A placement is an engine-built offer: the decision's `window` is `"place"`, and its `card` is the card or token being placed. It queues with the other offers and opens in turn.

1. **Slot step.** The options are the free slots, `slot:<n>` "Ô n+1", ascending. It is skipped when exactly one slot is free. With no free slot the placement drops, and nothing moves.
2. **Stance step.** The options are `attack` "Tấn công" and `defense` "Phòng thủ". It is skipped when the script fixed the stance.
3. **Placement.**
   - After the last step the engine takes the card from its zone (first copy, as today) or builds the token, and places it through the existing `placeEffectUnit` path. A deck take reshuffles.
   - If the card has left the zone in the meantime, or the slot is no longer free, nothing happens and the step logs why.

Both steps have **no skip**: once a placement opens, the monster lands. The decision is **public**, since the card becomes public the moment it lands. The human's 45 s timeout picks the first option, as for any decision without a skip.

The private steps that pick *which* card (Goblin Queen's hand pick, Wolf Pup's "a pup in the deck?") stay script decisions and stay private. Only the slot and the stance move to the engine, after the card is chosen.

### UI

- **`DecisionDialog`:** a `place` window is titled "Đặt <card>" and shows the options the engine built. No other change.
- **Hand summon:** the slot comes first. The cursor walks the empty slots (`←`/`→`), Enter opens the stance menu (Tấn công / Phòng thủ), and Esc steps back. With one empty slot it goes straight to the stance menu. A sacrifice step stays before the slot step. The legal action ids are unchanged (`summon:<hand>:<slot>:<stance>[:<sac>]`).

### Agent

The prompt and the `play` description name the `place` window: `choose:slot:<n>`, then `choose:attack` / `choose:defense`.

## Owner decisions (2026-11-30)

1. The placement steps are **public** and have **no skip** (the card lands anyway).
2. **Stone Golem and Goblin Rally ask for the slot too** (their stance stays fixed in defence): every one of the 16 placing cards moves to the short form. The long form keeps working in the API (tests and future cards may use it) but no shipped card uses it.
3. **All 16 cards are migrated in this one change**, with their tests.

## Tests

- **Engine:**
  - the slot step is skipped with one free slot;
  - a fixed stance skips the stance step;
  - with no free slot the placement drops;
  - a card gone by the last step moves nothing;
  - a deck take shuffles;
  - the human timeout picks the first option;
  - the `place` window reaches both views.
- **Effects:** v35 argument checks, and each migrated card's flow end to end.
- **UI:** the stories `DecisionDialog` `PlaceWindow` and `DuelPage` slot-then-stance for the hand summon.

## Left to the builder

- The exact Lua argument parsing.
- The label wording.
- Splitting the migration commits per card.
