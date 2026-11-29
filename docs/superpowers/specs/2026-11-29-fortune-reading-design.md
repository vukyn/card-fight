# Fortune Reading (`EFX-055` card 11): design

Status: approved by the owner 2026-11-29 ("duyệt, subagent").

## Intent

Card 11 of the eleven faction-less cards (`EFX-055`): "show 3 lá top deck cho bản thân và đối phương xem, chọn 1
(public), và bỏ 2 lá vào deck xào lại". A small, open card-selection spell: both players see the three cards, the
caster may take one.

## Owner decisions (2026-11-28 and 2026-11-29)

- Name **Fortune Reading**, `name_vi` **Bói Vận Mệnh**, id `fortune_reading`, no **62**; **common** instant spell
  (`spell: instant`), **no faction**, no limit.
- **Not castable with fewer than 3 cards in the deck.** Castable in Main 1 or Main 2 (any cast window).
- The three top cards are shown to **both** players; the pick is **public** (both see which card is taken).
- **The pick may be skipped** (`Bỏ qua`): then no card is taken. In every case the cards left are shuffled back
  into the deck (the whole deck is shuffled). The human's 45 s decision timeout picks `skip`.
- **An overlay** shows the three faces to both players while the caster decides (owner chose option b).

## Card

```yaml
- id: fortune_reading
  no: 62
  name: Fortune Reading
  name_vi: Bói Vận Mệnh
  type: spell
  spell: instant
  rarity: common
  printings: [normal, foil, fullart]   # images added when the owner sends the art
  effects:
    script: fortune_reading.lua
    list:
      - trigger: cast
        text: "Lật 3 lá trên cùng deck của bạn cho cả hai bên xem. Bạn có thể chọn 1 lá trong đó đưa lên tay; xào các lá còn lại vào deck."
```

## Behaviour

- **Gate** (`can_cast`): `ctx.deck_count() >= 3`.
- **Cast** (`on_cast`): `ctx.reveal_top(3)`, then `ctx.offer{ step = "pick" }` (public).
- **Step `pick`**: one option per revealed card, `top:<pos>` (pos 0 = top) labelled with the card name (duplicates
  keep their own option, so two copies show twice), plus `skip` "Bỏ qua".
- **Answer**: `top:<pos>` → `ctx.take_revealed(pos)`; `skip` → nothing. Either way the reveal ends (below).

## Engine and Lua API (v33)

- `ctx.deck_count()`: read-only, every hook (cast gate included): the owner's deck size (already public in views).
- `ctx.reveal_top(n)`: only in `on_cast`; integer `1 <= n <= 5` and `n <=` deck size, else a script error. Marks the
  top n cards of the owner's deck as **revealed** (the cards stay in the deck, in place) and emits one public
  `reveal` event per card, top first: `{player = owner, card, detail = "<pos>"}`. One reveal at a time per game; a
  second call while one is active is a script error.
- `ctx.revealed()`: in `choice_options` / `on_choice` of a decision whose source card is the one that revealed:
  a fresh array of `{pos, id, name}` for the revealed cards still in place (nil elsewhere / when nothing is revealed).
- `ctx.take_revealed(pos)`: only in `on_choice` with `ctx.trigger == "cast"` while a reveal is active; moves that
  revealed card to a random position of the owner's hand (`g.rng.IntN(len(hand)+1)`, as Thu hồi; EFX-021
  precedent: a card that becomes publicly known in hand must not be trackable by index), emitting `search`
  `{player, card, hand_idx}` (both seats see the card, as Wayfinding, whose `search` lands the same way; `hand_idx`
  only the owner, `ViewEvents` clears it for the other seat). The insert index is drawn at the take, before the
  end-of-effect shuffle, so the RNG order is take-insert then shuffle. After game over it does nothing. A bad pos, a pos already taken or no active reveal is a script error and moves nothing. At most one
  take per reveal.
- **The reveal ends** when the effect that made it is done: after the cast if it offered no decision, or when its
  decision (and any follow-up step) closes for any reason: answered, skipped, timed out, dropped by an empty option
  list, or game over. At the end the engine shuffles the owner's whole deck with the match RNG (`shuffle` event) —
  unless the game is over — and clears the reveal.
- **Views**: while a reveal is active, both seats' views carry it on the revealing side:
  `SideView.revealed: [{pos, card}]` (omitted when none). Public, so no redaction.

## UI

- **Overlay** (`RevealOverlay` or similar, Storybook story first): while either side's `revealed` is non-empty,
  show the revealed faces (the card's own printing) with "<who> lật lá đầu deck" for both players (no count: it would
  read wrong once a card is taken); it never blocks the
  caster's `DecisionDialog` (the caster still answers there) and closes when `revealed` empties. Reduced motion:
  fade only.
- Log line per `reveal` event or grouped: "<who> lật lá đầu deck: <card>" (builder's choice of grouping); `search`
  already logs "lấy … từ deck lên tay".
- Banter chat describer: `reveal` verb.

## Agent and docs

- Prompt card line: castable with 3+ cards in deck; both players see the three cards; public `choose:top:<pos>` or
  `choose:skip`; the rest is shuffled.
- `docs/HowToPlay.md` + `HowToPlayDialog` (one identical line); CLAUDE.md (API v33, a Fortune Reading paragraph);
  TECHNICAL_OVERVIEW; TODO `EFX-055` row 11 shipped (item stays open: 3, 4, 5, 9 remain); `docs/decisions.md`.

## Non-goals

- No reveal of the opponent's deck; no generic "look at top n privately".
- Art later (record in `data/cards/art/` with the image).
