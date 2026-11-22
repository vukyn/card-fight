# Card Fight: token cards with art and their own frame (`EFX-002` follow-up)

Date: 2026-11-22. The owner approved this design in conversation.

## Purpose

Slime's effect summons a "Slime con" token, which today shows the art-less face. The owner wants:
- tokens to show their own art (the owner made `slime_token.webp` and `slime_token_manga.webp` with Gemini);
- a card frame of their own, so a token is never mistaken for a real card.

## Decided with the owner

- **Tokens are declared in the card data**, with art and printings. They are never in a deck, a pack or the collection.
- **The token's printing follows the source card's printing:**

  | source printing | token printing |
  |---|---|
  | `manga` | `manga` |
  | `colorless` | `colorless` |
  | `fullart` | `fullart` |
  | `foil` | `normal` |
  | `normal` | `normal` |

  If the token lacks the mapped printing, it uses `normal`.
- **A token frame of its own:**
  - a silver, dashed border;
  - a small `TOKEN` band in place of the rarity gem;
  - no collector code.

  The `manga` token keeps the manga face and adds the `TOKEN` band. The `fullart` and `colorless` tokens use those faces with the same `TOKEN` band and silver border.
- **The owner reviews the look in Storybook** before merge.

## Design

### Data

`data/cards/*.yaml` gains an optional top-level `tokens:` list:

```yaml
tokens:
  - id: slime_token
    name: Slime con
    atk: 1
    def: 1
    printings:
      - style: normal
        image: slime_token.webp
      - style: fullart
        image: slime_token.webp
      - style: colorless
        image: slime_token.webp
      - style: manga
        image: slime_token_manga.webp
```

- A token has no `no`, `rarity` or `effect`, and its `id` must end in `_token`. Token ids are unique across cards and tokens. The first printing must be `normal`. Decoding is strict.
- Tokens are **not** in the card pool. A deck line or a pack that names a token is a load error.
- `GET /api/cards` lists tokens too, with `token: true` and their printings, but no series, number or rarity.
- `cards.LoadPool` returns the tokens alongside, as a `map[string]Token` or as `CardMeta` entries with a `Token` flag (the builder's call). `cmd/arena` hands the tokens to `internal/effects`.

### Effects

- **`ctx.summon_token(player, slot, stance, {id})`:**
  - only `id` is read from the table, and the name, ATK and DEF come from the tokens data;
  - an unknown id is a script error;
  - the old `name`/`atk`/`def` fields, if present, are ignored.

  This is a v2 API refinement: CLAUDE.md says so. `slime.lua` passes `{ id = "slime_token" }`.
- **The Runner sets the token's `Printing`** from the source card's printing, using the mapping table and falling back to `normal`. The engine still treats `Printing` as display-only, and the agent never sees it.

### UI

- `cardArt` finds tokens in the catalogue by id, like cards. A token's image comes only from its exact printing, the same rule as cards.
- **Every face draws a token frame when `card.token` is true:**
  - a silver dashed border, from a theme token, e.g. `token.edge`;
  - the `TOKEN` band where the rarity gem sits;
  - no rarity mark.

  `CardDetail` shows `Token` in place of the collector code and rarity.
- **Stories:** `CardFace` `TokenFrames` shows the Slime con in normal, fullart, colorless and manga, at detail, hand and board sizes, with the real art. `DuelTable` `TokenOnBoard` is updated to show the art.

### Art records

`data/cards/art/slime_token.md` records both prompts:
- the normal image was cropped 84 px at the bottom to drop the Gemini mark;
- the manga image was made from the Slime con image plus `slime_manga.webp` as references.

## Constraints

- **Every invariant in CLAUDE.md stays:**
  - the Lua sandbox, with a fresh state per call;
  - hidden information: the agent never sees `printing`;
  - the deterministic shuffle: tokens are not in decks.
- **Gates:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## Left to the builder

- The exact Go type for tokens.
- The frame's colours and band styling within the theme.
- The story layout.
