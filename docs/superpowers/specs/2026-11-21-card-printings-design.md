# Card Fight: series, rarity and printings (`COL-001`)

Date: 2026-11-21. The owner approved this design in conversation. TODO: `COL-001`.

## Purpose

The game is heading toward collecting cards: a gacha shop selling packs per series (`COL-003`) and a deck builder that uses owned cards (`COL-002`). This item lays the data foundation for both:

- each card belongs to a series and has a number within it;
- each card has a rarity;
- each card has one or more **printings**, each with its own look.

The owner decided that **a card's printing replaces the global `K` skin toggle**. A card always shows its own printing; the player no longer picks a look for every card at once.

## Approaches

Which printing does a card show during a match? There is no collection yet, so "the card you own" cannot answer it.

| approach | trade-off | chosen |
|---|---|---|
| The deck names the printing; the engine carries the printing on each card (display only) | Touches the engine and the view. It maps straight onto `COL-002`/`COL-003`: owned cards have printings, and a deck is built from them | **owner chose** |
| Every card always shows its first printing | No engine change, but a match can never show a second printing | no |
| Pick a printing at random from the seed when the match is created | Looks varied, but ties nothing to ownership | no |

Printing styles shipped now: the owner chose **all 5** (`normal`, `fullart`, `foil`, `colorless`, `manga`).

## Design (approved)

**Card data**: the format of `data/cards/*.yaml` changes from a list into an object with the series at the top:

```yaml
series: { code: BAS, name: Cơ bản }
cards:
  - id: slime
    no: 1
    name: Slime
    atk: 1
    def: 2
    rarity: common
    printings:
      - style: normal
```

- `id` stays the rules id and must be unique across the pool. The engine plays a card by `id`.
- `no` is the card's number within its series:
  - a positive integer, unique within the series;
  - the collector's code shown to players is `<code>-<no padded to 3 digits>`, e.g. `BAS-001`;
  - `code` is unique across the pool.
- `rarity` is one of `common | rare | epic | legendary`.
- `printings` is a non-empty list:
  - each entry has a `style` from `normal | fullart | foil | colorless | manga`, and a style appears at most once per card;
  - `image` (optional) belongs to the printing, a bare file name under the same rules as today's `image:`;
  - the first printing is the card's default printing.
- The old list format is no longer read. Loading it fails with a clear error.
- **The owner set the data:**
  - each of today's 20 cards has only `printings: [{style: normal}]`;
  - only some special cards will get extra styles later.
- Rarity for the 20 cards is my call, ranked by ATK+DEF; the owner edits the YAML afterwards. All 20 go into series `BAS`; `no` follows the current file order.

**Decks**:
- Each line in `data/decks/*.yaml` takes an optional `printing: <style>`. Without it, the line uses the card's default printing.
- The same card may appear on several lines with different printings; the 30-card count adds them all up.
- A printing the card does not have is a load error.

**Engine**:
- `engine.Card` gains `Printing string` (JSON `printing`). It is display-only: no rule reads it, and two printings of a card play exactly alike.
- `View`/`ViewEvents` carry it, so a face-up card shows its own printing: on the field, in the discard pile, and in the effects of the opponent's cards.
- The opponent's hand is already hidden, and that does not change.

**Agent**:
- The agent never sees printing, series or rarity. MCP results (`View`, events) strip `printing` before they are returned, and a test guards this.
- The agent prompt and `BuildArgs` do not change.

**API**: `GET /api/cards` returns, for each card:
- `series {code,name}`, `no`, `rarity`;
- `printings [{style, image?}]`, where `image` is a ready-to-use URL.

The old per-card `image` field is removed.

**UI**:
- Remove `K`, the skin button on the toolbar, `useSkin`, `skinStorage`, `consts/skins.ts` and the `Skin` type.
- `CardFace` picks its face from the card's `printing`:
  - `normal` is today's `ParchmentFace`, and `fullart` is today's `FullArtFace`;
  - three new faces are built in CSS: `foil` (normal plus a slow rainbow sheen, with no movement when reduced motion is on), `colorless` (normal in greyscale), and `manga` (white background, thick ink border, screentone dots, bold type);
  - a card with no `printing` (an old fixture) or an unknown style falls back to `normal`.
- The art comes from the `image` of the printing in the catalogue. Without art, the card shows its art-less face as it does today.
- A rarity mark sits in a corner of the card.
- The detail panel shows the collector's code (`BAS-001`), the rarity and the printing's name. Vietnamese labels are a design call.
- A face-down card shows only its back.
- Each face gets a story: the 5 styles, the 4 rarity marks, with and without art, and the `detail` size.
- `docs/HowToPlay.md` and the keyboard model in `CLAUDE.md` drop `K`.

## Constraints

- Every invariant in `card-fight/CLAUDE.md` stays as it is:
  - loopback;
  - the agent sandbox;
  - hidden information: `TestNoLeakAcrossTools` stays green;
  - deterministic shuffle: the same seed gives the same order as before.
- Images keep today's rules: a bare file name with `.png/.jpg/.jpeg/.webp`, opened through `os.Root`, and a missing file is only a warning.
- Chakra v3: no inline keyframes in the style prop; put them in the theme or in real `@keyframes`.
- Gates:
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## My calls after the builder check (the owner can override them)

- **Where the agent must not see printing:** everything that reaches the agent, meaning MCP results and the post-game review prompt when it carries events or the view. The human seat (WS) keeps printing for both sides. `log.jsonl` may keep it, because the agent cannot read files.
- **Decks:**
  - a line is `{id, count, printing?}`;
  - several lines with the same `id`, with or without the same printing, are allowed and are not merged;
  - expansion follows line order, then `count`;
  - the 30-card rule sums every `count`.

  An existing deck with no `printing` therefore expands to the same order as before, and the same seed still gives the same shuffle.
- **Card files:**
  - a missing or empty `series`, `code` or `name` is a load error;
  - `no` is unique within a series only;
  - the error for the old list format names the file and says to move to the new format.
- **UI art:** look up the printing in the catalogue by (card `id`, `printing`). If that printing is missing, use the `normal` face with no image, and never borrow another printing's image.
- **Rarity of the 20 cards:**
  - rank by ATK+DEF in the split 8 `common` / 6 `rare` / 4 `epic` / 2 `legendary`;
  - on ties, the earlier card in the file gets the lower rarity.

  No test may depend on the rarity counts.
- **The old skin `localStorage` key** is ignored and not cleaned up.

## Left to the builder

- The exact look of the three new faces and the rarity mark, inside the token-based theme.
- How MCP strips `printing`: a separate copy, or a filter function.

## Out of scope

- The shop, packs, odds and the collection (`COL-003`).
- The deck builder (`COL-002`).
- Drawing real art.
- Multiple series: the loader accepts many files, each with its own series, but this item ships only `BAS`.
