# Grave Calling and Wayfinding (EFX-055 cards 1 and 2)

Approved by the owner 2026-11-29: names and rarities as proposed; `can_cast` may read the owner's own deck,
so neither card is cast for nothing; the deck pick has a `Bỏ qua`. Earlier (2026-11-28): card 1's milled
monster fires its Xuống mộ; card 2's searched environment is shown to the opponent.

## Cards

- **Grave Calling** (`grave_calling`, no 59, Chiêu Hồn): instant spell, common, no faction, trigger
  `cast`, text "Chọn 1 quái trong deck của bạn, đưa xuống mộ."
- **Wayfinding** (`wayfinding`, no 60, Dò Đường): instant spell, common, no faction, trigger `cast`, text
  "Chọn 1 lá Môi trường trong deck của bạn, đưa lên tay."

## Lua API v31

- `ctx.deck_cards{ kind = "monster" | "environment" }`: the owner's own deck, one `{id, name}` per distinct
  id, sorted by name then id (never deck order). Exactly the key `kind`; anything else is a script error.
  Answers in `can_cast` and in `choice_options` / `on_choice` of a **private** decision; the engine answers
  nil elsewhere (as `hand_cards`). `monster` excludes spells, traps and tokens.
- `ctx.mill(id)`: only `on_choice` with `ctx.trigger == "cast"`. Takes the first card with that id from the
  owner's deck (nearest the top; a monster), shuffles the deck with the match RNG, emits `mill` {player,
  card} (public) and `shuffle`, then sends the card to the graveyard through `toGraveyard` (Xuống mộ fires).
- `ctx.search(id)`: only `on_choice` with `ctx.trigger == "cast"`. Takes the first environment spell with
  that id from the deck into the owner's hand (superseded 2026-11-29: a random position, `hand_idx` owner-only, see the Fortune Reading spec), emits `search` {player, card} (public in both
  views: the opponent sees the card), shuffles, emits `shuffle`.
- A missing card, a wrong kind, a bad id or any other hook is a script error and moves nothing.

## Decisions

Both cards open one private step: `card:<id>` (label = card name) for the first 15 distinct ids by name,
plus `skip` "Bỏ qua". Option ids fit 32 chars for card ids up to 27.

## UI

Log lines "<player> đưa <card> từ deck xuống mộ" and "<player> lấy <card> từ deck lên tay"; a `search` flies
into the hand like a draw (the card shown to both). Rules text in `docs/HowToPlay.md` + `HowToPlayDialog`.
