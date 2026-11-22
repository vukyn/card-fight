# Card Fight: simulated pack opening (`COL-003`, narrowed)

Date: 2026-11-22. The owner approved the scope, the approach, the animation list and the numbers in conversation. TODO: `COL-003`.

## Purpose

The game is heading toward collecting cards (`COL-001` laid the data: series, rarity, printings). The owner narrowed `COL-003` to its first, standalone slice: **a shop where the player opens packs per series, gacha-style, with published odds, and nothing is kept**. It exists to make opening a pack feel good and to put the roll on the server, so the later collection builds on it instead of replacing it.

## Goals

- A shop page lists one pack per series, each with its odds tables (rarity and printing) and the list of cards it can contain.
- Opening a pack asks the server, which rolls the cards; the UI only shows what came back.
- The opening is a sequence of animations (below); the whole flow is keyboard-playable like the duel table.
- The odds the player reads are the odds the server rolls with: one table feeds both, and a test checks the roll's distribution against it.

## Non-goals (this item)

- No collection, no currency, no balance, no saved state of any kind. Opening is free and forgets its result.
- No change to decks, matches, the engine or the agent. Opened cards never enter play.
- No deck builder (`COL-002`), no pity counter, no duplicate rules.
- No sound.

## Anti-goals

- Odds shown that differ from the odds rolled.
- An animation the player cannot skip, or that still moves under `prefers-reduced-motion: reduce`.
- A pack that can be opened only with a mouse.

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. Server rolls.** `data/packs/*.yaml`, a new `internal/shop` package, `GET /api/packs` and `POST /api/packs/{id}/open`; the UI only displays | One small Go package and two endpoints. The server is already the authority when the collection arrives; one table feeds both the published odds and the roll | **owner chose** |
| B. UI rolls in TypeScript | No Go change, faster now; but the roll must move to the server once cards are owned (a rewrite), and the odds would live in two places | no |

## Design

### Pack data

`data/packs/<name>.yaml`, one pack per file:

```yaml
id: bas_booster
name: Gói Cơ bản
series: BAS
size: 5
slots:
  - count: 4
    rarity: { common: 60, rare: 28, epic: 10, legendary: 2 }
  - count: 1
    rarity: { rare: 75, epic: 20, legendary: 5 }
printing:
  special: 5      # percent per non-normal printing the card has
```

- The owner approved the numbers: 5 cards. The first 4 slots roll common 60 / rare 28 / epic 10 / legendary 2. The 5th is guaranteed rare or better. The figures for that guaranteed slot (rare 75 / epic 20 / legendary 5) are my call, keeping the same order of rarity.
- The weights in a slot table are percentages that must sum to 100. A load error names the file otherwise.
- A rarity with no card in the series is a load error, so a roll can never land on an empty bucket.
- Within a rarity, every card of the series is equally likely.
- **Printing roll** (owner approved 5%): after a card is picked, each of its non-`normal` printings has `special`% chance, and the rest goes to `normal`. A card with only `normal` always gets `normal`. If the special printings would add up to more than 100%, that is a load error. The card's own printings decide the roll, never a global list.
- `series` must name a series in the card pool. Every field is strict: an unknown key is an error (`KnownFields(true)`, as in `cards`).
- This item ships one pack, `bas_booster`. Its name is a design call.

### Server

- New package `internal/shop`:
  - `LoadPacks(dir, pool, meta)` validates the pack files above.
  - `Open(pack, rng)` returns the cards in slot order.
  - The random source is injected. Production uses an unseeded `math/rand/v2` source, so opening is not reproducible and need not be. Tests pass a seeded PCG.
- `GET /api/packs` returns, for each pack:
  - `id`, `name`, `series {code,name}` and `size`;
  - the slot tables and the printing `special`%;
  - `cards`: the ids it can contain, grouped by rarity.
- `POST /api/packs/{id}/open` returns `{cards: [{id, printing}]}` in **reveal order**: sorted by rarity, low to high, then by slot order. The pack has no other side effect.
  - It answers 404 for an unknown pack.
  - It keeps the JSON content-type guard and body cap that `POST /api/matches` has, so the same CSRF stance holds once opening costs currency.
- Both endpoints sit inside `hostAllowList` like every other route. Nothing new is reachable off loopback.
- `cmd/arena` loads `data/packs` at startup next to cards and decks.

### UI

- **Routing.** The app is hash-routed today: `#<matchId>` is a match and no hash is the start screen. The shop gets `#shop`, and the start screen gets a "Cửa hàng" entry. `#shop` must never be parsed as a match id.
- **Shop page.**
  - Pack tiles; the selected pack shows its odds tables (rarity and printing, as percentages) and its card list.
  - "Mở gói" opens it.
- **Opening flow**, every step keyboard-driven:
  1. The chosen pack zooms to the centre.
  2. **Tear.** Press Enter or click to tear the pack open; dragging across the pack also tears it.
  3. **Deal.** The cards fly out of the torn pack face down and line up.
  4. **Rarity tease.** Each back glows in its rarity's colour before it is flipped.
  5. **Flip.** Enter, Space or a click flips the next card. The cursor moves with `←`/`→`, and Enter flips the highlighted card.
     - A **legendary** card gets its own beat before the flip: it shakes, then flashes.
     - A card in a **special printing** (any non-`normal`) flashes once as it turns face up.
  6. **Flip all / skip.** One key (`A`) or button flips every remaining card quickly, in order.
  7. **Overview.** Once all cards are face up, they settle into a grid that shows the whole pack. Selecting a card opens the existing card detail (collector code, rarity, printing).
  8. **Next.** "Mở tiếp" brings a new pack flying in; "Về shop" goes back. Esc goes back from any step after the overview.
- **Hover/focus.** A pack tile in the shop bobs gently under hover or keyboard focus.
- **Reduced motion.** Under `prefers-reduced-motion: reduce`, every animation above becomes a plain fade. The order and the steps stay the same.
- **Card faces** reuse `CardFace` and `CardBack`, with art taken from the exact printing (`cardArt`) as in the duel.
- **Keyframes** live in the theme, never inline (Chakra v3).
- **Copy** is Vietnamese; identifiers, routes and paths are English.

### Storybook

Stories for:
- the shop page: one pack, odds tables, card list, loading and error;
- each opening step, frozen at that step;
- a legendary flip and a special-printing flip;
- the overview grid;
- reduced motion.

The headless gate (`make build-storybook`) renders them all.

## Constraints

- Every invariant in `card-fight/CLAUDE.md` stays: loopback, the Host allowlist, the agent sandbox, hidden information and the deterministic match shuffle. The pack roll's randomness is separate from the match seed and must not touch it.
- Gates:
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.
- **Distribution test:** open many packs with a seeded source, for example 20,000. Each rarity's share per slot table must fall inside a stated tolerance of its published weight, and so must the special-printing share for a card that has special printings. The test must fail if the roll ignores the table.

## My calls after the builder check (the owner can override them)

- **Order.**
  - `Open` returns cards in slot order: slot tables in file order, each table's `count` in turn, so the guaranteed slot comes last.
  - The **server** sorts the POST response into reveal order: by rarity, low to high; ties keep that slot order.
  - The UI never re-sorts.
- **Repeats inside one pack are allowed.**
  - Each pick is independent, as in real booster packs.
  - The distribution test measures independent picks.
- **Printing odds shown.**
  - The shop states the rule as the server applies it: "mỗi bản in đặc biệt 5%, còn lại là bản thường".
  - The card list marks each card's printings.
  - `GET /api/packs` therefore carries each listed card's printing styles, so the UI never assumes a printing the card lacks.
- **Pack art.**
  - A pack YAML may name an optional `image:` under the same rules as card art: a bare file name, `.png/.jpg/.jpeg/.webp`, served from `data/cards/images/`.
  - Without one, the pack is drawn in CSS from tokens, with the series name and code on it. `bas_booster` ships with no image.
- **Routing.**
  - `#shop` is checked before `parseMatchHash`, which stays as it is.
  - A reload anywhere in the shop lands on the shop page. A pack mid-opening is simply gone; nothing was kept, so nothing is lost.
- **When the roll happens.**
  - The POST fires when the tear starts. The tear animation plays meanwhile, and the deal waits for the response.
  - If the call fails, the UI shows a short error with "Thử lại" and "Về shop".
  - Once packs cost currency, the follow-up must decide whether a torn pack whose call failed has been paid for.
- **Distribution tolerance.**
  - The test uses a fixed seeded PCG, so it is deterministic and never flaky.
  - The bound is 4 standard deviations of the binomial share for each published weight, at 20,000 packs.
- **Storybook gate.** `make build-storybook` already renders every story headless (vitest + Playwright), so the stories are part of the gate, not just the build.

## Left to the builder

- The exact look and timing of each animation, inside the token theme.
- How the shop page is laid out.
- How the tear-by-drag gesture is detected.
- The JSON field names beyond those fixed above.

## Out of scope

- The collection, currency, pity, duplicates and dust (`COL-003` follow-ups, new codes when raised).
- The deck builder (`COL-002`).
- Packs that mix series.
- Sound.
