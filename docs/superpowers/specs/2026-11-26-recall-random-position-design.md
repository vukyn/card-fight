# Thu hồi returns to a random hand position (EFX-021, WEB-017)

Date: 2026-11-26. Owner decisions taken in chat on 2026-11-26.

## Intent

A card Thu hồi returns today goes to the end of its owner's hand. Every summon and discard
action names a hand index, so the opponent can follow that card afterwards. After it returns
it must be hidden like any other hand card.

Owner decisions:
- **A:** insert the returned card at a random position. The rest of the hand keeps its order.
  The whole hand is not shuffled.
- Fold `WEB-017` into the same change.
- No new log line. The `return` event is enough.

## Engine (EFX-021)

- `recall` (`internal/engine/battle.go`) inserts the card at `k = g.rng.IntN(len(hand)+1)`
  instead of appending.
  - The match RNG keeps a seed replayable.
  - It costs one RNG draw per return. Logs written before this change stop replaying from
    their first return. This is accepted: there is no replay feature yet (`RPL-001`).
- The `return` event gains `HandIdx *int` (`json:"hand_idx,omitempty"`), the index `k`. It is
  set on `return` events only.
- `ViewEvents` clears `HandIdx` for every viewer except the event's player. The opponent's UI,
  the agent's MCP results for a human return, and the human's WS messages for an agent return
  never carry it. The owner's own view keeps it.
- Nothing else changes:
  - `return` still names the card, which is public;
  - all the Thu hồi ordering rules stay as they are;
  - the hand may still go past 5.

## UI (EFX-021 + WEB-017)

The hand's newest cards are no longer always the step's arrivals.

- `handArrivals` (`ui/src/utils/boardEffects.ts`) gives each of your arriving cards its real
  final hand index:
  - start from `handLength - arrivals`;
  - walk the step's effects in order: a draw takes the current end, and a return inserts at
    its `hand_idx`;
  - an earlier arrival at or after that index shifts by +1.
- The `return` `BoardEffect` carries `handIdx` from the event.
- When `hand_idx` is missing (an old log), fall back to the end, as today.
- `EffectsLayer` aims every flight into your hand at that arrival's index, not at the newest
  copy of the card id (`WEB-017`). Two copies arriving in one step land on two different cards.
- The opponent's hand is only a counter, so it needs no index. `drawDelays` keeps its
  per-owner delays.
- Fix the false `drawDelays` comment. Draws and a return can share an `attack` step: a kill
  draw, or a defender's Bị phá / Xuống mộ draw, comes before the return.
- Unit tests:
  - a kill draw and your own return in the same step, the return inserted before the drawn card;
  - two copies of one id arriving in one step;
  - a return without `hand_idx`.

## Docs

- `CLAUDE.md` (Thu hồi paragraph: "a random position of the owner's hand, `hand_idx`
  owner-only") and `docs/TECHNICAL_OVERVIEW.md:96`.
- `docs/HowToPlay.md` + `HowToPlayDialog`: one clause, "về một vị trí ngẫu nhiên trên tay".
- Agent prompt: one clause in the Thu hồi line.
- `TODO.md`: mark `EFX-021` and `WEB-017` done, with a Done paragraph. Add both records to
  `docs/decisions.md`.

## Left to the builder

Test names, and the exact shape of the UI arrival walk.
