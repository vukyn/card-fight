# Card catalog (tra cứu lá bài) — design

Approved by the owner 2026-11-23. Short design (small change).

## Intent

The owner adds art and effects card by card, by asking Claude in chat. They need one
screen that shows every card in the pool and makes it obvious which ones still lack
art or an effect, so they can pick the next card to work on. It comes before
`COL-002` (deck builder), which will later reuse the same list/filter pieces.

## Goals

- A new page at `#cards`, opened from the start screen next to the shop, `Esc`/back
  returns to the start screen (same hash routing as `#shop`).
- A grid of every card from `GET /api/cards`, sorted by series then collector number
  (`BAS-001`…), tokens last. Each tile is the card's default printing face at a small
  size (missing image = the empty art frame the faces already draw) plus chips
  "thiếu art" / "thiếu eff" when they apply.
- A filter bar: text search (name or id, case- and diacritic-insensitive), rarity,
  art (có / thiếu), effect (có / thiếu), token (ẩn / chỉ token / tất cả). A count
  "N / M lá" shows how many match. Empty result shows an empty state.
- A detail panel for the selected card: every printing rendered side by side, each
  labelled, a printing with no image marked "chưa có ảnh"; effect keyword chip and
  text (or "Chưa có hiệu ứng"); the Lua script file name; whether an art record
  `data/cards/art/<id>.md` exists.
- Keyboard: `/` focuses search, arrow keys move across the grid, `Enter` opens the
  detail, `Esc` leaves search / closes detail / leaves the page. Mouse works too.

## Definitions

- **Missing art:** at least one of the card's printings has no `image`. (A card
  whose printings all have images has art.)
- **Missing effect:** the card has no effect text. Tokens are never "missing effect".

## Non-goals / anti-goals

- No editing on this page: no YAML, image or Lua writes. Adding art/effects stays a
  chat request to Claude.
- No collection/ownership state (`COL-004`), no deck building (`COL-002`).
- The agent never sees this page or these fields; nothing changes in the match view.

## Backend (the only Go change)

`GET /api/cards` gains two fields per item:

- `script` — the effect's bare `.lua` file name, omitted when the card has none
  (from `CardMeta.Effect.Script`).
- `art_record` — `true` when `<ArtDir>/<id>.md` exists as a regular file. New
  `server.Config.ArtDir`, set by `cmd/arena` to `<data>/cards/art`; empty disables
  it (always false). Checked per request via `os.Root` like `handleCardImage`
  (the id is already a validated card id). Applies to tokens too.

## Approaches considered

1. **UI page over the existing `/api/cards` + two fields (picked).** Everything the
   page needs is already served; the two fields are cheap and read-only.
2. Pure UI, no backend change — loses the script name and art-record status the
   owner asked to see.
3. A Storybook-only catalog — no live data, the owner would need Storybook running
   to check what is missing. Rejected.

## Design track

Storybook first (card-fight is Track B): stories for the page (loaded, filtered,
empty result, detail open, loading, fetch error) over fixtures, then the page is
wired into `App.tsx`. Gate: `make test`, UI `npm test && npx tsc -b && npm run lint`,
`make build-storybook`.

## Left to the builder

Component split, exact tile size, the filter controls' Chakra components, the
diacritic folding helper (reuse one if the UI has it).
