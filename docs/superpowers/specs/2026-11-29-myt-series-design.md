# MYT series frame and a coming-soon pack (`CRD-006`)

## Intent

The owner wants a second card series on fairy-tale and legend themes, one of them Vietnamese (`CRD-006`). This change builds **only the series frame**. The factions and their cards are written as `TODO.md` items, one per faction, and built later, one wave at a time. The series' pack goes on the shop shelf now with a "Sắp ra mắt" mark, and it cannot be bought until the cards exist.

## Owner decisions (2026-11-29)

- Code and name: `MYT` "Miền Cổ Tích".
- Four themes, each one a faction: Lạc Hồng, Rừng Cổ Tích, Nghìn Lẻ Một Đêm, Tây Du.
- A pack of its own (not mixed with BAS), at the same size and price as BAS: 5 cards, 100 vàng.
- Approach 2: work faction by faction. The series comes first, and the factions and cards become TODO items, split per faction.
- The pack is on the shelf now, marked "Sắp ra mắt", and cannot be bought.

Already decided on 2026-11-28: about 55 cards, and a deck may mix series.

## Goals

- `data/cards/myt.yaml` declares `series: { code: MYT, name: Miền Cổ Tích }` with an empty `cards:` list, and the loader accepts it.
- `data/packs/myt_booster.yaml` declares the pack with `coming_soon: true`.
- The shop shows it beside the BAS pack, with a "Sắp ra mắt" badge. `Mở gói` is disabled and Enter does nothing on it. The price still shows.
- The server refuses to open it, even when called directly, and charges nothing.
- `TODO.md`:
  - one new item per faction, each holding its cards;
  - one item for the launch: pack art, removing `coming_soon`, the series pins;
  - `CRD-008` narrowed to "a monster in several factions".

## Non-goals

- No faction ids in `engine.Factions`. A faction id arrives with its first card, in that faction's wave.
- No cards, no art, no decks.
- No multi-faction monsters (`CRD-008`).

## Anti-goals

- A player must never be able to pay for, or open, a pack that has no cards. That includes a direct `POST /api/packs/myt_booster/open`.
- The BAS pack, and its odds, must not change.

## Approaches

The open question is how the shop learns the `MYT` series name while the series has no cards. Today `shop.LoadPacks` builds its series names from the card metadata, so a series with no cards is "unknown series".

1. **`cards.LoadSeries(dir)` reads the `series:` header of every card file, and `LoadPacks` takes that list** (chosen). The series lives in its card file, as BAS does, so the cards arrive into a file that already exists. It costs a second pass over the headers at startup, which is cheap, and a signature change for `LoadPacks` and its tests.
2. **The pack YAML carries its own `series_name`.** Smaller, but the name then lives in two places, and the two could drift apart once the cards arrive.
3. **A placeholder card in `myt.yaml`.** It would appear in the catalog and could be pulled. Rejected.

## Design

### Cards

`cards.LoadSeries(dir string) ([]Series, error)` returns every file's series, in file-name order, with the same checks as `LoadPool`:

- `series.code` and `series.name` are present;
- each code appears once.

An empty `cards:` list is legal. It already is today, but the pin `TestBasicPoolHasFiftyFiveCardsNormalFirst` counts the whole pool, so it keeps passing while `MYT` is empty.

### Shop

- `LoadPacks(dir, meta, series)` takes series names from the series list.
- Pack YAML gains `coming_soon: true` (`Pack.ComingSoon`).
- A coming-soon pack keeps every validation (id, name, series, size, slots, printing, price), except the check that each slot's rarities have cards in the series.
- `Catalog.Open` on a coming-soon pack returns `shop.ErrComingSoon` before it rolls anything.

### Server

- `GET /api/packs` carries `coming_soon` (omitted when false). Its `cards` is empty.
- `POST /api/packs/{id}/open` on a coming-soon pack answers **409** `{"error":"Gói sắp ra mắt"}`. Nothing is charged or saved.
- The route keeps its content-type guard (415) and body cap (413).

### UI

- `PackInfo.coming_soon?: boolean`.
- **Shelf:** a "Sắp ra mắt" badge on the pack cover (`data-coming-soon`). With no art, the cover keeps its pattern fallback.
- **Info section:** the badge again beside the name. `Mở gói` is disabled, and so is Enter (the rule a short balance already uses).
- **Details dialog:** the odds table shows as it does for any pack. The card list reads "Chưa có lá nào".
- The showcase is empty, so no cards fan out behind the pack.

### TODO.md

- New items, one per faction, each listing that faction's cards as they are designed, and its faction id:
  - `CRD-010` Lạc Hồng;
  - `CRD-011` Rừng Cổ Tích, with the proposed id `fairytale` and label "Cổ Tích", so it does not clash with BAS's Rừng;
  - `CRD-012` Nghìn Lẻ Một Đêm;
  - `CRD-013` Tây Du.
- `CRD-014`, the launch:
  - pack art;
  - drop `coming_soon`;
  - a series pin test;
  - a few faction-less cards to reach about 55, if needed.
- `CRD-006` closes as done (the frame), and its record moves to `docs/decisions.md`.
- `CRD-008` keeps only "a monster may belong to several factions".

## Tests

- **`internal/cards`:** `LoadSeries` lists BAS and MYT, refuses a duplicate code, and refuses a missing name.
- **`internal/shop`:**
  - a coming-soon pack with no cards loads;
  - `Open` returns `ErrComingSoon`;
  - a normal pack with no cards for one of its rarities is still refused.
- **`internal/server`:** `coming_soon` in the list; 409 on open, with the wallet unchanged.
- **Stories:**
  - `Pages/ShopPage` `ComingSoon`: the badge shows, `Mở gói` is disabled, and Enter posts nothing;
  - `PackDetailDialog` "Chưa có lá nào".

## Left to the builder

- The badge's exact look: a token colour that passes axe contrast.
- File names of the new test cases.
