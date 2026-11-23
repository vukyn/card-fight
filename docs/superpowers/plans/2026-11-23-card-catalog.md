# Card Catalog Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `#cards` page that lists every card with search, filters and a detail panel, so the owner sees which cards still lack art or an effect.

**Architecture:** `GET /api/cards` gains `script` and `art_record`; everything else is UI: pure filter/sort helpers in `ui/src/utils/catalog.ts`, presentational components in `ui/src/components/catalog/`, a `CardsPage` wired into `App.tsx` hash routing beside `#shop`.

**Tech Stack:** Go stdlib `net/http` (`os.Root`), React 19 + Chakra v3, Vitest, Storybook 10 (headless gate).

**Spec:** `docs/superpowers/specs/2026-11-23-card-catalog-design.md`

## Global Constraints

- Read-only page: no write endpoint, no YAML/image/Lua writes.
- Missing art = at least one printing has no `image`. Missing effect = no `text`, and a token is never "missing effect".
- Sort: series code, then `no`; tokens last, by id.
- Search: name or id, case- and diacritic-insensitive (`đ` folds to `d`).
- Copy (Vietnamese, exact): chips `thiếu art`, `thiếu eff`; count `N / M lá`; empty state `Không có lá nào khớp`; no effect `Chưa có hiệu ứng`; missing printing image `chưa có ảnh`; art record `Có ghi chép prompt` / `Chưa có ghi chép prompt`; start-screen entry `Tra cứu bài`; back button `Về màn hình chính`.
- Keyboard: `/` focuses search (without typing `/`), arrows move the grid cursor, `Enter` opens the detail, `Esc` leaves search → closes detail → leaves the page (in that order). Keys typed in a form field do nothing else.
- Chakra v3 syntax only (`docs/chakra-v3.md`), structure per `docs/frontend-structure.md`.
- Gates: `make test`, `go test ./cmd/... ./internal/... -race`, `cd ui && npm test && npx tsc -b && npm run lint`, `make build-storybook` (stop any Storybook on :6006 first).
- New fixture rows in `ui/src/fixtures/cards.ts` are appended at the END (inserting shifts collector numbers other stories assert).
- Never commit `agent/lessons.md`; stage explicit paths.

## Review Focus

- A card whose printings are mixed (normal has art, manga none) counts as missing art and its detail marks only the manga one `chưa có ảnh` — test in Task 2 and story in Task 3.
- `/` pressed while the search box already has focus types a `/` rather than being swallowed — test in Task 4.
- Filters that hide the card under the cursor: the cursor clamps into the new result (or none when empty), never points past the list — test in Task 2 (`clampCursor`).
- `art_record` for an id whose `.md` is a directory or missing → false, and `ArtDir` empty → false without touching disk — test in Task 1.
- `/api/cards` or keywords failing: the page shows an error with a retry, keywords failing alone still renders cards (body-only effect) — story in Task 4.

---

### Task 1: `/api/cards` carries `script` and `art_record`

**Files:**
- Modify: `internal/server/cards.go` (`handleCards`), `internal/server/server.go` (`Config`), `cmd/arena/main.go` (wiring)
- Test: `internal/server/cards_test.go` (or the existing test file covering `/api/cards`)
- Docs: `CLAUDE.md` "Card images" paragraph — one sentence naming both fields.

**Interfaces:**
- Produces: JSON item fields `script` (string, `omitempty`) and `art_record` (bool, `omitempty`); `server.Config.ArtDir string`.

- [ ] **Step 1: Failing tests** `TestCardsListScriptAndArtRecord`: with a temp `ArtDir` holding `goblin_scout.md` (file) and `slime.md/` (a directory), and a pool where goblin_scout has `Effect{Script:"goblin_scout.lua"}`: goblin_scout item has `script == "goblin_scout.lua"`, `art_record == true`; slime `art_record == false`; a card with no effect has no `script` key in the raw JSON. `TestCardsArtRecordDisabled`: `ArtDir == ""` → every `art_record` false.
- [ ] **Step 2:** `go test ./internal/server -run TestCards` → FAIL.
- [ ] **Step 3:** Add `ArtDir` (comment: holds `<card_id>.md` prompt records; empty disables). In `handleCards` open `os.OpenRoot(ArtDir)` once per request (skip when empty or it fails), `Stat(id + ".md")` and require `Mode().IsRegular()`. Fill `script` from `s.cfg.Meta[id].Effect` (nil-safe). Tokens get `art_record` too. `cmd/arena`: `ArtDir: filepath.Join(*data, "cards", "art")`.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` → PASS.
- [ ] **Step 5:** Commit `feat(server): cards list script and art record`.

### Task 2: catalog helpers and `#cards` hash

**Files:**
- Modify: `ui/src/types/game.ts` (`CardInfo` gains `script?: string; art_record?: boolean`), `ui/src/utils/matchHash.ts` (+ test), `ui/src/utils/index.ts`
- Create: `ui/src/utils/catalog.ts`, `ui/src/utils/catalog.test.ts`

**Interfaces:**
- Produces:
  ```ts
  export type Tri = "all" | "yes" | "no";
  export interface CatalogFilter { query: string; rarity: Rarity | "all"; art: Tri; effect: Tri; token: "hide" | "only" | "all" }
  export const DEFAULT_FILTER: CatalogFilter; // query "", rarity/art/effect "all", token "all"
  export function foldText(s: string): string;          // lowercase, NFD, strip marks, đ→d
  export function missingArt(card: CardInfo): boolean;
  export function missingEffect(card: CardInfo): boolean;
  export function sortCatalog(cards: CardInfo[]): CardInfo[];       // new array
  export function filterCatalog(cards: CardInfo[], f: CatalogFilter): CardInfo[];
  export function clampCursor(cursor: number, length: number): number; // -1 when length 0
  export function isCardsHash(hash: string): boolean;   // "#cards" exactly; parseMatchHash returns undefined for it
  ```
  `art: "yes"` = has art (not missing), `"no"` = missing; same for `effect`. A token with `rarity` filter ≠ `all` is excluded.

- [ ] **Step 1: Failing tests** in `catalog.test.ts`: `foldText("Đá Cổ")==="da co"`; search `"goblin"` and `"GOBLIN_S"` both match goblin_scout, `"slime con"` matches the token by name; `missingArt` true for a card with `[{normal, image},{manga}]`, false when all have images, true for a card with one image-less printing; `missingEffect` false for a token without text; sort order `BAS-001, BAS-002, …, then tokens by id`; `effect:"no"` + `token:"hide"` returns only real cards without text; `clampCursor(5, 3)===2`, `clampCursor(0,0)===-1`, `clampCursor(-1, 4)===0`. In `matchHash.test.ts`: `isCardsHash("#cards")` true, `"#Cards"`/`"cards"` false, `parseMatchHash("#cards")` undefined.
- [ ] **Step 2:** `cd ui && npx vitest run src/utils` → FAIL.
- [ ] **Step 3:** Implement. Sort series by code then `no`, tokens after all series.
- [ ] **Step 4:** `npm test && npx tsc -b && npm run lint` → PASS.
- [ ] **Step 5:** Commit `feat(ui): catalog filter helpers`.

### Task 3: catalog components + stories

**Files:**
- Create: `ui/src/components/catalog/{CatalogFilters,CatalogGrid,CatalogDetail}.tsx`, `index.ts`, `Catalog.stories.tsx`
- Modify: `ui/src/fixtures/cards.ts` only by appending (a mixed-printing card and fields `script`/`art_record` on existing fixture entries via a helper, never by reordering rows)

**Interfaces:**
- Consumes: Task 2 helpers and types.
- Produces:
  ```ts
  CatalogFilters({ filter, onChange, total, shown, searchRef }: { filter: CatalogFilter; onChange(f: CatalogFilter): void; total: number; shown: number; searchRef: RefObject<HTMLInputElement | null> })
  CatalogGrid({ cards, cursor, onPick }: { cards: CardInfo[]; cursor: number; onPick(index: number): void })   // click = onPick
  CatalogDetail({ card, keywords }: { card: CardInfo; keywords?: Keyword[] })
  export const CATALOG_COLUMNS = 6; // grid columns used by arrow up/down
  ```
- Tiles: `CardFace` of `printings[0]` at a small size, collector code (`collectorCode`) or `Token`, chips `thiếu art` / `thiếu eff`; the cursor tile is outlined and `aria-current`. Empty `cards` → `Không có lá nào khớp`. Count text `N / M lá`.
- Detail: every printing as a `CardFace` at detail size with `PRINTING_LABEL` caption, and `chưa có ảnh` under an image-less one; `EffectText` with keywords or `Chưa có hiệu ứng`; `script` in monospace when present; art record line.

- [ ] **Step 1:** Stories with `play` assertions: `Grid` (count of tiles = fixture length, chips present on a missing card), `GridEmpty` (empty text), `DetailMixedPrintings` (exactly one `chưa có ảnh`), `DetailNoEffect` (`Chưa có hiệu ứng`), `Filters` (typing in search calls `onChange` with that query).
- [ ] **Step 2:** `make build-storybook` → FAIL (components missing).
- [ ] **Step 3:** Implement the three components.
- [ ] **Step 4:** `cd ui && npx tsc -b && npm run lint && npm test`, `make build-storybook` → PASS.
- [ ] **Step 5:** Commit `feat(ui): catalog grid, filters and detail`.

### Task 4: `CardsPage`, routing, start-screen entry, docs

**Files:**
- Create: `ui/src/pages/CardsPage.tsx`, `ui/src/pages/CardsPage.stories.tsx`, `ui/src/hooks/useCatalogKeys.ts` + `useCatalogKeys.test.ts`
- Modify: `ui/src/pages/index.ts`, `ui/src/App.tsx`, `ui/src/pages/StartPage.tsx` + `ui/src/components/duel/StartScreen.tsx` (an `onCards` entry `Tra cứu bài` beside `Cửa hàng`), `CLAUDE.md` (a "Card catalog keyboard" bullet beside "Shop keyboard"), `README.md` if it lists screens, `TODO.md` (new code `COL-005`, done, per writing-todo: index row + `## Done` paragraph)

**Interfaces:**
- Consumes: Tasks 2–3.
- Produces: `CardsPage({ onBack, api }: { onBack(): void; api?: { getCards(): Promise<Record<string, CardInfo>>; getKeywords?(): Promise<Keyword[]> } })`; `useCatalogKeys({ count, columns, cursor, setCursor, detailOpen, openDetail, closeDetail, searchRef, onBack })`.
- Page state: load `loading | error | ready`; error shows the message and `Thử lại`. Keywords failing alone is ignored (body-only effects). Filter change re-clamps the cursor with `clampCursor`. Layout: filters on top, grid left, detail right when open.
- `App.tsx`: `#cards` renders `CardsPage`; `onBack` clears the hash like the shop; `hashId` must not clear `#cards`.

- [ ] **Step 1: Failing tests** `useCatalogKeys.test.ts`: `/` outside an input focuses search and is `preventDefault`ed; `/` inside the input is untouched; `ArrowRight` at the last index stays; `ArrowDown` moves by `columns`, clamped to the last card; `Enter` opens detail; `Esc` order: in input → blur; detail open → close; else → `onBack`.
- [ ] **Step 2:** `npx vitest run src/hooks/useCatalogKeys.test.ts` → FAIL.
- [ ] **Step 3:** Implement hook, page, routing, start entry.
- [ ] **Step 4:** Stories `Pages/CardsPage`: `Loaded`, `FilteredMissingArt` (play: pick art=thiếu, every visible tile has the `thiếu art` chip), `EmptyResult`, `DetailOpen`, `Loading`, `Error` (play: `Thử lại` refetches), `KeywordsFail` (cards still render). Run all gates in Global Constraints → PASS.
- [ ] **Step 5:** Commit `feat(ui): card catalog page`, docs in the same commit.
