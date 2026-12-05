# Summon onto the opponent's field by sacrificing their monsters (`RUL-031`)

## Intent

Yu-Gi-Oh's Kaiju / Lava Golem shape for MYT's shared cards (`CRD-028`): a monster in your hand is
Special Summoned onto the **opponent's** field, under their control, by sacrificing **their**
monsters. It breaks a board (removes N of their monsters, immune or not) at the price of giving
them a body. Cards waiting on it: River Serpent / Thuồng Luồng (sacrifice 1, also `EFX-076`),
Molten Giant / Khổng Lồ Dung Nham (sacrifice 2, Special Summon only, also `EFX-077`). This item
ships the mechanism only, tested with test cards; the two cards ship with their own items.

## Owner decisions (2026-12-06)

1. It does **not** use the turn's summon (it is a Triệu hồi ĐB).
2. The **summoner** picks the stance.
3. It does **not** open the opponent's `opp_summon` traps (those answer a Normal Summon).
4. The sacrificed monsters reach the graveyard as every sacrifice does: **Xuống mộ fires** (for
   their owner), no Bị phá, Bất tử does not save them, a token vanishes.

## Approaches

- **(chosen) Card data + its own action type.** `summon_opp: { sacrifice: N }` (N 1-3) on a monster;
  `special_only: true` keeps a card out of Normal Summon and set. A new action
  `summon_opp:<hand>:<slot>:<stance>:<sacrifice slots>` (type `summon_opp`), listed in Main 1 / Main 2
  of your turn, every turn, as long as the hand holds the card, independent of `g.summoned`.
  Same rule with another number = data (engine design rule).
- Reusing `summon:` ids: refused; it would read as the turn's summon to the UI, the agent and the
  `summoned` flag, and the sacrifice slots would be ambiguous (own vs opponent field).
- A Lua `on_activate` from the hand: refused; the API has no hand activation, and the summon cost
  belongs to the engine like every other Hiến tế.

## Rules

- **Legal:** your turn, Main phase, no open decision; the card in your hand has `summon_opp`; the
  opponent has at least N monsters (any, tokens and your own foreign units included, each counts 1;
  no weights). One action per (hand card, sacrifice set of exactly N opponent slots, target slot,
  stance); target slots = the opponent's free slots plus the sacrificed slots.
- **Apply** (mirrors `summon`): the card leaves the hand; the sacrificed units leave the opponent's
  field (`sacrifice` events, no destroy); the card takes the slot on the opponent's field as a
  **foreign** unit (`Unit.Foreign`, owner = summoner, `RUL-021`), `SummonedTurn` = this turn, the
  chosen stance; a `summon` event with `foreign: true`, `special: true`, player = the controller
  (as Trọng Thủy's); then the sacrificed cards reach their owners' graveyards (Xuống mộ links).
- **Not:** no `summoned` mark, no `opp_summon` window, no Khi được Triệu hồi thường (`on_summoned`
  with normal), no HP cost path. A `special_only` card is never in `summonActions` / set actions.
- **Leaving:** as every foreign unit: home to its owner's zones.

## Surfaces

- `engine.Card`: `SummonOpp *SummonOpp{Sacrifice int}`, `SpecialOnly bool` (views and `/api/cards`).
- Loader: `summon_opp.sacrifice` 1-3; only on a monster; not with `summon_to` or `summon_by_tag`.
- MCP / agent: the agent's `legal` names the hand card (as summons do); prompt bullet under
  **Ownership and control**.
- UI: hand menu entry "Triệu hồi lên sân đối thủ" for a `summon_opp` action; then the sacrifice step
  and the slot step on the **opponent's row** (`oppField`), then the stance pick, all read from
  `legal`; `actionLabel` and the log line. Rules text line via `rulesLines` ("Triệu hồi ĐB lên sân
  đối thủ: hiến tế N quái của đối thủ"; "Chỉ Triệu hồi ĐB").
- Docs: `docs/mechanics.md` (Ownership and control), `docs/HowToPlay.md` + `HowToPlayDialog`,
  `docs/card-design.md` register, TODO / decisions; GLOSSARY if a keyword label is added.

## Tests

Engine: listing (N opponent monsters needed, sets of exactly N, target slots, both stances, not
gated by `summoned`, not in the opponent's turn), apply (foreign, owner, sacrificed to graveyards,
Xuống mộ fires, Bất tử ignored, token vanishes, own foreign unit goes home), no `opp_summon`
window, `special_only` keeps a card out of `summon` / `set`. Loader: range and conflicts. Agent
prompt line. UI: cursor steps on `oppField`, rules line, action label.
