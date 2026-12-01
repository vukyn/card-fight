# Deck search from monsters, filters and the Lễ vật set (`EFX-058`)

Date 2026-12-01. Lua API v51. Owner answers 2026-12-01: scope a (engine + Kinh Duong Vuong, Cao Lo,
Golden & Silver Horn Kings, Hung King XVIII, and Taishang Laojun's Alchemy Furnace search; Âu Cơ waits
on `EFX-057`); "lấy X từ deck lên tay" lets the player choose (take it or skip); Hung King XVIII's
activation is gated (not legal with no Lễ vật in the deck); the Lễ vật set is Hung King's Offering,
Square Rice Cake (Bánh Chưng) and, when they ship, the three Nine-* equips (`EFX-061`); art supplied.

## Intent

Today `ctx.deck_cards{ kind = "monster" | "environment" }` lists the deck only in a cast gate or a
private choice, and `ctx.search(id)` takes only an environment and only in a cast's `on_choice`. Five
cards need monster-triggered searches by name, faction, kind or a named set.

## API (v51)

- **`ctx.deck_cards{ ... }`** keeps `kind` and gains filters. Keys: `kind` one of `monster`,
  `environment`, `spell` (any spell), `trap`, `card` (any non-token card); at most one of `name`
  (equality), `contains` (substring, 1-40 chars), `faction` (an id from `engine.Factions`), `tag` (an
  id from the tag table, below). `kind` defaults to `card` when a filter is given; an empty table or
  an unknown key / value is a script error. Answers in a cast gate, **an activation gate
  (`can_activate`)** and the choice hooks of a private decision, nil elsewhere. Same order and dedup
  as today (one per id, by name then id).
- **`ctx.search(id)`** takes the first card with that id (any non-token card, nearest the top) from
  the owner's deck to a random hand position, shuffles, emits `search` (public card, `hand_idx` owner
  only), exactly as today. Allowed in `on_choice` when `ctx.trigger` is `cast`, `destroyed`,
  `graveyard`, `summoned` or `per_turn`. A missing card is a script error and moves nothing.
- The monster triggers `destroyed`, `graveyard`, `summoned`, `per_turn` already may `offer`; a private
  step from them reads the deck through `deck_cards` / `has_card` as today.

## Tags and the Lễ vật set

Card YAML gains `tags: [<id>, ...]` (cards only, not tokens; ids from a Go table
`cards.Tags`: `offering` = "Lễ vật" / "Offering"; an unknown id is a load error). `engine.Card.Tags`
carries it; `/api/cards` and the views carry `tags`. The UI shows "Lễ vật" as a line in the card
detail (beside `Phe:`), never on the face. Tagged now: `hung_kings_offering`, `square_rice_cake`.
`GET /api/cards` tag labels follow the language settings like factions.

## Cards

| card | data | script |
| --- | --- | --- |
| Kinh Duong Vuong / Kinh Dương Vương (`kinh_duong_vuong`, MYT 55, rare 3/4, Lạc Hồng) | Bị phá: "lấy Lạc Long Quân từ deck lên tay." | `on_destroyed` offers a **private** step that always opens: `card:lac_long_quan` "Lấy Lạc Long Quân" when the deck has it, plus `skip`; `search` on pick |
| Cao Lo / Cao Lỗ (`cao_lo`, MYT 56, rare 3/3, Lạc Hồng) | Khi được Triệu hồi thường: "lấy Nỏ Thần từ deck lên tay." | same shape with `divine_crossbow` from `on_summoned` |
| Golden & Silver Horn Kings / Kim Giác Ngân Giác (`golden_silver_horn_kings`, MYT 57, epic 4/4, Hiến tế 1, Tây Du) | Khi được Triệu hồi thường: "lấy Bình Hồ Lô từ deck lên tay." | same with `purple_gold_gourd`; its English name must equal Purple-Gold Gourd's `HORN_KINGS` ("Golden & Silver Horn Kings") so the trap's draw clause finally matches |
| Hung King XVIII / Vua Hùng Thứ 18 (`hung_king_xviii`, MYT 58, legendary 4/6, Hiến tế 1, Lạc Hồng; normal + foil + fullart) | Mỗi lượt: "trả 2 HP, lấy 1 lá Lễ vật từ deck lên tay." Its English name must equal what Hung King's Offering checks. | `can_activate`: HP > 2 and `#deck_cards{tag="offering"} > 0`; `cost`: `pay_hp(2)`; a private step `card:<id>` per Lễ vật in the deck (label = name) plus `skip`; `search` |
| Taishang Laojun (shipped, MYT 18) | gains Khi được Triệu hồi thường: "lấy Lò Luyện Đan từ deck lên tay." | `on_summoned` same shape with `alchemy_furnace` |

The private step always opens (even when the named card is not in the deck: then only `skip`), so
opening it tells the opponent nothing (CLAUDE.md private-step rule). The human's timeout picks `skip`.
Art (owner 2026-12-01): `<id>.webp`, records in `data/cards/art/`.

## Agent, UI, docs

Prompt: the new searches (private step, `choose:card:<id>` / `choose:skip`) and the Lễ vật tag; UI:
the tag line in the detail and the existing `search` log line; CLAUDE.md v51 bullet; decisions
record; TODO closes `EFX-058` and updates `CRD-010`/`CRD-013`/`CRD-016` lines; faction docs via
`make faction-docs`; card-design register.

## Review focus

1. The private step opens whether or not the named card is in the deck; the opponent's view of it has
   no options.
2. Hung King XVIII with no Lễ vật left: `activate` not legal (no HP lost).
3. A search from Bị phá when the game just ended (lethal battle): nothing opens.
4. Purple-Gold Gourd with Horn Kings on the field now draws 1.
5. `deck_cards` refuses two filters at once and an unknown tag.
