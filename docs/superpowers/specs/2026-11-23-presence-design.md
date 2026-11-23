# Card Fight: the Hiện diện keyword (`RUL-007`)

Date: 2026-11-23. Short design for a small change. The owner approved it in conversation.

## Purpose

The owner wants a summon condition **Hiện diện ("XXX")**: a card with it can be summoned from the hand only while a monster named XXX is on its owner's own field. It sits beside Hiến tế and Trả máu, but it is a condition, not a price: XXX stays on the field. It makes strong cards harder to bring out, because the player must first get XXX onto the field and keep it there. The first card to carry it is Goblin King, with `Hiện diện ("Goblin Queen")`.

## Rules

- A card's `cost:` may carry `presence`, written in one of two forms (exactly one per card):
  - `presence: { name: "Goblin Queen" }`: a monster whose name equals the text;
  - `presence: { contains: "Goblin" }`: a monster whose name contains the text.
  Matching is case-sensitive and compares the whole display name (`Card.Name`). The text is 1-40 characters after trimming.
- **Own field only.** The opponent's field never satisfies it.
- **Monsters and tokens both count**, in either stance (a token's name, e.g. "Slime con", is matched like a card's).
- `presence` may stand alone in `cost:` or sit beside `sacrifice` and/or `hp`. A `cost:` with none of the three is still a load error.
- **With Hiến tế:** the summon is legal only when at least one matching monster stays on the field after the sacrifices. A sacrifice set that would remove every matching monster is not legal. With two matching monsters, one of them may be sacrificed. (Owner: "ko hiến tế XXX"; the "one may go if another stays" detail is the controller's call.)
- Nothing is paid and no event is emitted for presence: the summon is simply absent from `LegalActions` while the condition fails. The UI and the agent need no rule code; they read `legal`.
- Tokens cannot have `presence` (token data has no `cost`).

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. `presence` inside `cost:`** (`summonActions` filters) | Sits where the owner placed it (beside Hiến tế); one filter in the engine, `legal` stays the single authority; `RulesText` already prints the cost line. | ✅ |
| B. A separate `summon_condition:` field | Conceptually tidy, but a new read path in the loader, engine, UI and rules text for no gain. | |

## What changes

- **`internal/cards`:** `costYAML` gains `Presence *presenceYAML` (`name` / `contains`, exactly one, 1-40 chars after trim; anything else is a load error naming the card). It maps to `engine.Cost.Presence` (`{Name string, Contains string}`, JSON `presence` with `name`/`contains`, omitted when absent).
- **`internal/engine`:** `summonActions` skips a hand card whose presence is unmet on the owner's field, and, for a card with Hiến tế, skips any sacrifice set after which no matching monster remains. Views and `GET /api/cards` carry the presence (part of `cost`).
- **Keyword:** id `presence`, label "Hiện diện", colour token `keyword.presence` (emerald, proposed; `text` + `textOnDark` like the others), explain: "Chỉ summon được lá này khi trên field của bạn có quái mang tên đã ghi (quái hoặc token). Quái đó không bị tiêu hao.", live.
- **Agent:** the prompt is built from the keyword list; the `play` tool description / prompt rule text and `strategy.md` state the rule in one line.
- **UI:** `RulesText` prints the presence first inside the cost part: `Hiện diện ("Goblin Queen")`, or `Hiện diện (tên có "Goblin")` for `contains`, then Hiến tế / Trả máu, keyword coloured with its tooltip. `rulesLines` / types / fixtures gain it. The summon flow needs no change.
- **Data:** Goblin King gets `cost: { presence: { name: "Goblin Queen" } }`.
- **Guide and docs:** `HowToPlayDialog` + `docs/HowToPlay.md` (summon rules + keyword list), `CLAUDE.md`, `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`RUL-007`).

## Tests that pin it

- No Goblin Queen on own field: no `summon:` for Goblin King; Queen on the opponent's field only: still none.
- Goblin Queen (or a token named "Goblin Queen") on own field: King's summons listed.
- `contains` matches a substring; `name` does not match a longer name.
- With Hiến tế: a set sacrificing the only match is absent; with two matches, a set sacrificing one is present.
- Loader: both forms set, neither set, empty/too-long text, presence on a token, each a load error.
