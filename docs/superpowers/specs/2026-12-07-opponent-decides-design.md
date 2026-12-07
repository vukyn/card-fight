# A step the opponent decides; Scales of Fate (EFX-081)

Owner decisions 2026-12-07. Small change.

## Why

Scales of Fate / Cán Cân Định Mệnh (`CRD-028`): "Chỉ khi đối thủ có nhiều quái hơn bạn: đối thủ chọn quái của họ để
Thu hồi về deck cho đến khi bằng số quái của bạn." Every `ctx.offer` today is decided by the card's owner. Thu hồi về
deck from a spell already exists (`ctx.recall(player, slot, "deck")` in `on_choice` of a cast decision, `EFX-073`), so
the only missing piece is a step the **opponent** of the card's owner answers. `EFX-085` (Law of One's purge) reuses it.

## Approaches

- **Chosen:** a key on the existing offer, `ctx.offer{ step = "<s>", decider = "opponent" }`. The engine opens the
  decision for the other seat; the card, its trigger and its hooks stay the owner's.
- Refused: a whole engine-built window (like the trap windows) for Scales alone. More code, and `EFX-085` would need
  another one.
- Refused (owner): the opponent picks every monster in one multi-select step. The 16-option cap cannot list the
  combinations; it would need a new decision kind in the engine and the UI.

## Mechanic (Lua API v67; v65 and v66 went to EFX-084 and EFX-091)

- `ctx.offer{ decider = "opponent" }`: `decider` is `"owner"` (default) or `"opponent"`; anything else is a script
  error. Same hooks as `offer`. `private = true` with `decider = "opponent"` is a script error (a private step reads the
  owner's hand or deck, which the opponent must not see).
- Engine: `offer.byOpponent`; `Decision.ByOpponent` (`json:"by_opponent,omitempty"`), `Decision.Decider` = the other
  seat. `choice_options` and `on_choice` still run with `ctx.owner` = the card's owner (the caster), so `own_field()` is
  the caster's and `opp_field()` the decider's. The open and answer `decision` events carry the decider as `player`.
- The step is public, like every non-private decision. A human decider on a timeout plays the first option (the
  existing `timeoutAnswer`; there is no `Bỏ qua` here). The agent answers it like any decision of its own; its prompt
  gains one line: a decision may come from the opponent's card (`by_opponent`).
- UI: the decision panel already shows the deciding seat's options; it names the card as the opponent's when
  `by_opponent` (builder: the existing header shows the card name; check the stories).

## Card

| id | where | kind | text |
|---|---|---|---|
| `scales_of_fate` | MYT 110 | instant spell, epic, faction-less | Chỉ khi đối thủ có nhiều quái hơn bạn: đối thủ chọn quái của họ để Thu hồi về deck cho đến khi bằng số quái của bạn. / Only while your opponent has more monsters than you: your opponent picks their own monsters to return to their deck until they have as many as you. |

- `can_cast`: `#opp_field() > #own_field()`.
- `on_cast`: `ctx.offer{ step = "pick", decider = "opponent" }`.
- `choice_options`: one option per opponent monster (`pick:<slot>`, label the monster's name, `card` its id); none
  when the opponent's count is already <= the caster's (the offer is dropped, the effect ends). No skip.
- `on_choice`: `ctx.recall(opponent, slot, "deck")`, then, if the opponent still has more monsters (counts re-read
  each step, owner), `ctx.offer` the next step the same way. A token picked just vanishes (existing recall rule).
- Thu hồi về deck: no Bị phá, no Xuống mộ, no Bất tử save (existing `recall`). Printings `normal`, `foil`; art from the
  owner.

## Docs and pins

`docs/lua-api.md` (v67, the `decider` key), `docs/mechanics.md` (decisions), `docs/card-design.md` register,
`docs/factions/shared.md`, faction docs, pool pin (+1, MYT 110), agent-text golden (approved with the card in
`CRD-028`), agent prompt line, `TODO.md` close `EFX-081` (and `EFX-085` now unblocked), `docs/decisions.md`.
