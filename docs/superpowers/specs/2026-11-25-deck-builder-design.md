# Deck builder (COL-002) — design

Approved by the owner 2026-11-25 (option **A**: a deck may only use cards the account owns).
Builds on accounts (`ACC-001`) and the collection (`COL-004` part A).

## Intent

Each account builds its own named decks from the cards it owns and plays with them. Claude keeps
the shipped decks; Aggro and Balanced stay available to every account.

## Goals

- **Store** (migration `0003_decks`): `decks (id INTEGER PK, user_id → users ON DELETE CASCADE, name
  TEXT NOT NULL, updated_at)` and `deck_cards (deck_id → decks ON DELETE CASCADE, card_id TEXT,
  printing TEXT, count INTEGER NOT NULL, PRIMARY KEY (deck_id, card_id, printing))`.
- **One validation for every deck**, shared by the YAML loader and the account decks
  (`cards.BuildDeck(name, lines, pool, meta, limits)`): every id in the pool (tokens never), every
  printing one the card has, exactly `Ruleset.DeckSize` (30) cards, at most `cards.MaxCopies` (3)
  copies of a card (printings added together) or its lower limit from `data/limits.yaml`, a banned
  card refused. Messages in Vietnamese for the UI.
- **Ownership (owner decision A)**: for every (card, printing) the deck's count ≤ the account's
  owned count in `collection`. Checked on save and again when a match starts with that deck (the
  collection only grows today, but the check is cheap and keeps the rule true if it ever shrinks).
- **API** (all gated by the session; POST/PUT/DELETE keep the JSON content-type guard + 64 KiB cap):
  - `GET /api/my-decks` → `[{id, name, updated_at, size}]` for the account;
  - `GET /api/my-decks/{id}` → `{id, name, cards: [{card_id, printing, count}]}`;
  - `POST /api/my-decks` `{name, cards}` → 201 `{id}`; `PUT /api/my-decks/{id}` same body → 200;
    `DELETE /api/my-decks/{id}` → 204;
  - another account's deck id → 404 (never 403: do not confirm it exists);
  - name: trimmed, 1–40 characters, unique per account (409 `Tên deck đã có`);
  - an invalid deck → 400 with the first rule broken (e.g. `Deck cần đúng 30 lá (đang có 28)`,
    `Goblin King: tối đa 2 bản`, `Dragon Egg bị cấm`, `Squire (foil): bạn chỉ có 1 bản`).
  - A save may store an **incomplete** deck? **No**: only legal decks are saved; the builder keeps an
    unfinished deck in the page until it is legal (a draft in `localStorage` per account is the
    builder's call).
- **Match start**: `GET /api/decks` keeps the shipped decks (`{key, name}`) and adds the account's
  decks as `{key: "my:<id>", name, mine: true}`. `POST /api/matches` accepts `human_deck: "my:<id>"`
  (the logged-in account's deck, re-validated with ownership); `agent_deck` only takes a shipped key
  (a `my:` key there → 400).
- **UI**:
  - start screen: `Deck của bạn` lists the shipped decks and the account's decks (marked), plus a
    `Bộ deck` entry; Claude's list shows shipped decks only;
  - `#decks`: the account's decks (name, size, edit, delete with a confirm), `Tạo deck`;
  - the editor: the catalog grid and filters (with `Sở hữu` defaulting to `Đã có`), Enter or click
    adds one copy of the highlighted card in its printing (the printing picker in the detail chooses
    which), a deck column on the right lists lines (card, printing, count, `−`/`+`), the counter
    `N / 30`, the first broken rule shown live, `Lưu` enabled only when the deck is legal; name field;
  - keyboard: the catalog keys plus `Enter` add, `Backspace`/`Delete` remove one copy of the
    highlighted line in the deck column, `Ctrl+S` / `⌘S` save; Esc leaves (asks to confirm if there
    are unsaved changes).

## Non-goals

- Decks for Claude; sharing or importing decks; deck art or descriptions.
- Removing owned cards; any economy (`COL-006`).

## Approaches considered

1. **Ownership-limited decks (picked, owner A)** — gives the collection and shop a purpose.
2. Any card in the pool, ownership ignored — rejected by the owner.
3. Saving incomplete drafts on the server — rejected: one rule ("a saved deck is a legal deck")
   keeps match start simple; drafts live in the page.

## Left to the builder

Package layout (suggested `internal/decks` for the account decks), the editor's exact layout, how the
printing picker looks, the draft-in-localStorage detail.
