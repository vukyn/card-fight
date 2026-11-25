# Collection (COL-004 part A) — design

Approved by the owner 2026-11-25 ("A": the collection lives in the card catalog page). Builds on the
accounts of `ACC-001`. Part B (earning currency, pack prices, pity, duplicates) is `COL-006`.

## Intent

Cards opened in the shop are kept, per account, so the deck builder (`COL-002`) can later build from
what the player owns. The player can see what they own and what they lack in the catalog page they
already use for browsing cards.

## Goals

- **Store** (migration `0002_collection` in `internal/store`):
  - `collection (user_id → users ON DELETE CASCADE, card_id TEXT, printing TEXT, count INTEGER NOT
    NULL, PRIMARY KEY (user_id, card_id, printing))`;
  - `wallets (user_id PK → users ON DELETE CASCADE, balance INTEGER NOT NULL DEFAULT 0)`; a missing
    row reads as balance 0.
- **Packs have a price**: optional `price:` in the pack YAML (integer ≥ 0, default 0; negative is a load
  error); the shipped pack stays 0. `GET /api/packs` carries `price`.
- **Opening a pack** (`POST /api/packs/{id}/open`, already gated by the session):
  - one DB transaction: check balance ≥ price, subtract the price, add every pull to the account's
    collection (`count + 1` per card+printing, upsert);
  - balance too low → 402 `{"error":"Không đủ tiền để mở gói"}` and nothing is rolled or saved;
  - the roll still happens on the server exactly as today (same RNG, same odds);
  - the answer keeps today's pull list and adds `balance` (after the price).
- **`GET /api/collection`** → `{balance, cards: [{card_id, printing, count}]}` for the logged-in
  account (cards sorted by card id, then printing; empty list, never null).
- **Shop UI**: the balance shows in the shop header (`Số dư: N`), and each pack tile / the open button
  shows its price (`Giá: 0`). Opening updates the shown balance from the answer.
- **Catalog UI (`#cards`)**:
  - loads `/api/collection` beside `/api/cards`;
  - a new filter **Sở hữu**: `Tất cả` / `Đã có` / `Chưa có` (a card counts as owned when any printing
    has count ≥ 1; tokens are never owned and are hidden by `Đã có`, shown by `Chưa có` only with the
    token filter allowing them);
  - each tile shows `×N` (total copies, all printings) when N ≥ 1;
  - the detail shows the owned count under each printing (`Đang có: N`, or `Chưa có`);
  - a failing `/api/collection` does not break the page: counts are hidden and the filter is disabled
    with a short note.

## Non-goals

- Earning currency, any non-zero shipped price, pity, duplicates (`COL-006`).
- Building decks from the collection (`COL-002`); the shipped decks stay usable by every account.
- A collection for Claude.
- Trading, removing or crafting cards.

## Approaches considered

1. **Collection inside the catalog page (picked, owner "A")**: one grid, one filter bar, one keyboard
   model; the deck builder will reuse the same page pieces.
2. A separate `#collection` page: cleaner split but duplicates the grid and filters. Rejected.

## Left to the builder

The exact placement of the balance and price in the shop, the Chakra components for the new filter
and the tile badge, the transaction API (Bun `RunInTx`).
