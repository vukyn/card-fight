# Token cards with art and their own frame Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Tokens are declared in the card data with art and printings, inherit their printing from the source card, and render in a token frame of their own.

**Architecture:**
- **Task 1 (Go):** a `tokens:` section in the card YAML; tokens in `/api/cards`; `ctx.summon_token` reads token stats from the data; the Runner maps the source card's printing to the token's printing.
- **Task 2 (UI):** the token frame on every face, art lookup for tokens, stories, and the art record.

**Tech Stack:** Go 1.27 + yaml.v3 + gopher-lua; React 19 + Chakra v3; Storybook 10.

**Spec:** `docs/superpowers/specs/2026-11-22-token-cards-design.md`.

## Global Constraints

- **Worktree and commits:**
  - work in `/Users/vuky10/vukyn/repo/pet-platform/card-fight-token-cards`, branch `feat/token-cards`;
  - never cd into `../card-fight`; never use bare `git stash`;
  - never commit to `main`, and never push;
  - commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  - stage explicit paths; never commit `agent/lessons.md`; never run the real `claude` CLI;
  - the worktree has no `ui/node_modules`: run `cd ui && npm ci` before any UI gate.
- **The printing map**, verbatim: `manga→manga`, `colorless→colorless`, `fullart→fullart`, `foil→normal`, `normal→normal`. If the token lacks the mapped printing, it gets `normal`.
- **Token rules:**
  - an id ending `_token`, unique across cards and tokens;
  - no `no`, `rarity` or `effect`;
  - the first printing is `normal`;
  - never in the pool, decks or packs, and a deck or pack naming one is a load error;
  - `GET /api/cards` lists it with `token: true`.
- **The Slime con data:**
  - `slime_token`, name `Slime con`, ATK 1, DEF 1;
  - printings `normal`, `fullart` and `colorless` use `slime_token.webp`, and `manga` uses `slime_token_manga.webp`.

  Both image files are already in `data/cards/images/` (uncommitted in the worktree; Task 1 commits them).
- **The token frame:**
  - a silver dashed border;
  - a `TOKEN` band in place of the rarity gem;
  - no collector code or rarity in `CardDetail` (it shows `Token`).
- **The agent never sees `printing`**, and every CLAUDE.md invariant stays.
- **Gates:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## Review Focus

1. **A token sneaks into a deck, a pack roll, or the shop's card list.** Task 1 tests:
   - `TestDeckNamingTokenRejected`;
   - `TestPackNeverRollsToken`: the shop catalogue built from the real data has no token;
   - the existing pack tests stay green.
2. **A manga Slime spawns a normal token, or a foil Slime spawns a "foil" token.** Task 1 test `TestTokenPrintingFollowsSource`, with all 5 source printings.
3. **A token shows another printing's image, or a missing printing borrows art.** Task 2 test `cardArt` `token uses its own printing's art only`.
4. **The token frame is missing on some face or size**, for example on fullart. Task 2 story `TokenFrames` asserts the `TOKEN` band and the token border marker on every face × size.
5. **The agent learns the printing through the token.** Task 1 test `TestTokenPrintingStrippedForAgent`: no `printing` appears in MCP results after a manga Slime's token is summoned.

---

### Task 1: Token data, API, printing inheritance

**Files:**
- Modify:
  - `internal/cards/cards.go` (+ test);
  - `internal/shop` (only if it needs to skip tokens; + test);
  - `internal/server/cards.go` (+ test);
  - `internal/effects/effects.go`, `sandbox.go` (+ tests);
  - `cmd/arena/main.go`;
  - `data/cards/basic.yaml` (the `tokens:` section);
  - `data/cards/effects/slime.lua` (`summon_token(..., { id = "slime_token" })`);
  - `CLAUDE.md`: the Lua API line for `summon_token`, and the token data rules in the card-images bullet.
- Add: `data/cards/images/slime_token.webp`, `data/cards/images/slime_token_manga.webp`.

**Interfaces:**
- Produces:
  - **Go:** `cards.Token{ID, Name string; ATK, DEF int; Printings []Printing}`; `LoadPool` also returns `map[string]cards.Token` (or an equivalent; name it in your report).
  - **Lua:** `effects.Load(dir, meta, tokens)` (or an equivalent constructor taking the tokens). `ctx.summon_token(player, slot, stance, {id})` reads stats from the tokens data, and an unknown id is a script error.
  - **Printing:** the Runner sets the token Card's `Printing` per the printing map.
  - **API:** `/api/cards` items for tokens are `{id, name, atk, def, token: true, printings: [...]}`, with no `series`, `no` or `rarity`.

- [ ] **Step 1: Write the failing tests:**
  - `TestTokensLoaded`;
  - `TestTokenIDMustEndToken`;
  - `TestTokenIDCollidesWithCardRejected`;
  - `TestTokenFirstPrintingNormal`;
  - `TestTokenUnknownKeyRejected`;
  - `TestDeckNamingTokenRejected`;
  - `TestPackNeverRollsToken`;
  - `TestAPICardsListsTokens`;
  - `TestSummonTokenUnknownIDErrors`;
  - `TestTokenStatsFromData`;
  - `TestTokenPrintingFollowsSource`;
  - `TestTokenPrintingStrippedForAgent`.

  Existing Slime tests stay green with the new `slime.lua`.
- [ ] **Step 2:** Run `make test` and confirm it fails; implement; confirm it passes; `-race` passes.
- [ ] **Step 3: Commit** `feat(cards): token cards in the data; token printing follows its source`.

### Task 2: Token frame, art lookup, stories, art record

**Files:**
- Modify:
  - `ui/src/types/game.ts`: `CardInfo` may be a token: `token?: true`, and series, no and rarity become optional for tokens;
  - `ui/src/utils/cardArt.ts` (+ test);
  - the faces: `ui/src/components/card/{ParchmentFace,FullArtFace,MangaFace,ColorlessFace,FoilFace,CardFace}.tsx` (`card.token` → token frame);
  - `RarityMark` or a new `TokenBand.tsx`;
  - `ui/src/components/panel/CardDetail.tsx`: `Token` in place of the code and rarity;
  - `ui/src/theme/index.ts`: a `token.*` colour token;
  - fixtures and stories (`CardFace` `TokenFrames`; `DuelTable` `TokenOnBoard` with art).
- Create: `data/cards/art/slime_token.md`, from the art record template, with both prompts verbatim from the brief below.

**Interfaces:**
- Consumes: the Task 1 `/api/cards` token items, and `card.token` / `card.printing` in the views.
- Produces:
  - `cardArt` finds tokens by id, and an image comes only from the exact printing;
  - token faces carry `data-token-frame` and a `TOKEN` band (the `aria-label` is `Token`).

**The Slime con prompts, for `slime_token.md`, verbatim:**
- **Normal** (made with `slime.webp` attached; cropped 84 px at the bottom; `cwebp -q 88 -crop 0 0 768 940`):
```
Redraw the attached slime as its tiny offspring, "Slime con": a much smaller, younger version of the same green slime monster, same glossy translucent jelly body, same color and soft inner glow, same simple dot eyes and small smile, but rounder and chubbier with a slightly bigger head-to-body feel, only a few tiny air bubbles inside and no leaf, a single small droplet of slime splashing off its side as if it has just split from a bigger slime. Show its small size clearly: it sits on a mossy forest floor next to a single small mushroom that is taller than it, a fallen leaf nearby looks huge beside it. Cute, curious and playful. Same painterly digital art style as the attached image, warm rim light from the left, soft dusk atmosphere in a misty forest, rich but not oversaturated colors. Full body, creature centered, clear silhouette, the slime filling the middle of the frame, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark. Portrait orientation, 3:4 aspect ratio.
```
- **Manga** (made with the Slime con image and `slime_manga.webp` attached; `cwebp -q 88`, not cropped):
```
Redraw the first attached image (a tiny baby slime) as a black-and-white manga illustration, matching the ink style of the second attached image (the big slime in manga style). Keep the same character design and pose: a small round glossy slime blob sitting on a mossy forest floor, two simple dot eyes and a small smile, a few tiny air bubbles inside, a small droplet of slime splashing off its side, a single mushroom taller than it beside it and a fallen oak leaf that looks huge next to it. Style: classic Japanese manga ink art, bold clean line work with varied line weight, the slime's body translucent with a few clean white highlight shapes and light screentone inside, darker screentone and crosshatching on the forest floor and tree trunks, soft radiating lines behind the slime, high contrast pure black and white, no color, no gray gradients except screentone. Background forest drawn with light ink strokes so the slime stands out. Full body, centered, clear silhouette, leave some empty space at the bottom. No text, no speech bubbles, no sound effects lettering, no panel borders, no card frame, no watermark. Portrait orientation, 3:4 aspect ratio.
```

- [ ] **Step 1: Write the failing tests:**
  - `cardArt`: `token uses its own printing's art only`, and `token missing printing falls back to normal art`;
  - a `CardDetail` story asserts `Token`, with no `BAS-` code.
- [ ] **Step 2:** Implement; all gates green.
- [ ] **Step 3: Stories:** `TokenFrames` (Review Focus 4), `TokenOnBoard` with art.
- [ ] **Step 4: Commit** `feat(ui): token frame and token art`.
