# Simulated pack opening (`COL-003`, narrowed) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a shop where the player opens free packs per series. The server rolls the cards from one published odds table. The UI plays the opening as a keyboard-driven animation sequence, and nothing is kept.

**Architecture:**
- **Task 1 (Go):**
  - new `internal/shop` package: it loads `data/packs/*.yaml`, rolls a pack with an injected random source and sorts the result into reveal order;
  - two endpoints: `GET /api/packs` and `POST /api/packs/{id}/open`.
- **Task 2 (UI):** the shop page behind `#shop`, with pack tiles, odds tables and the card list.
- **Task 3 (UI):** the opening flow. A pure reducer drives the steps. Animations are theme keyframes with a fade fallback under reduced motion.

**Tech Stack:** Go 1.27 + yaml.v3 + `math/rand/v2`; React 19 + Chakra v3; Storybook 10 (headless gate); Vitest.

**Spec:** `docs/superpowers/specs/2026-11-22-pack-opening-design.md`. Read it, including the section "My calls after the builder check".

## Global Constraints

- **Branch and commits:**
  - work on branch `feat/pack-opening`;
  - never commit to `main`, and never push during a task;
  - commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  - stage explicit paths; never commit `agent/lessons.md`;
  - never run the real `claude` CLI in tests.
- **`card-fight/CLAUDE.md` invariants stay unchanged:** loopback, `hostAllowList`, the agent sandbox, hidden information and file permissions. **The match shuffle seed (`Config.Seed`) is never read or advanced by the pack roll.**
- **Nothing is persisted:**
  - no file is written;
  - no collection, currency or balance;
  - decks, the engine, `match`, `agent` and `mcpserver` are untouched.
- **The numbers:**
  - `bas_booster`, name `Gói Cơ bản`, series `BAS`, `size: 5`;
  - slot 1: `count: 4`, `{common: 60, rare: 28, epic: 10, legendary: 2}`;
  - slot 2: `count: 1`, `{rare: 75, epic: 20, legendary: 5}`;
  - `printing.special: 5`;
  - `bas_booster` has no `image`.
- **Rarity rank:** `common < rare < epic < legendary`. Reveal order is ascending rank, and ties keep slot order. The **server** sorts; the UI never re-sorts.
- **Repeats inside one pack are allowed.** Each pick is independent and uniform within the rarity's cards of the series.
- **Printing roll:** each non-`normal` printing the card has gets `special`%, and the rest goes to `normal`. A card with only `normal` always gets `normal`.
- **Copy is Vietnamese; identifiers, routes and paths are English.** Fixed strings (tests use them verbatim):
  - `Cửa hàng`, `Mở gói`, `Mở tiếp`, `Về shop`, `Lật hết`, `Thử lại`;
  - the printing rule line: `Mỗi bản in đặc biệt 5%, còn lại là bản thường`, with the number from the data.
- **Chakra v3:** keyframes live in `ui/src/theme/index.ts`, never inline. Under `prefers-reduced-motion: reduce` every animation is a plain fade.
- **Gates for every task:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## Review Focus

1. **Published odds drift from rolled odds.** The UI must render the tables straight from `GET /api/packs`, never from a constant. Task 2 test: `odds table renders the API weights` uses a fixture with unusual weights (e.g. `common: 61`) and asserts that text.
2. **A double Enter or a held key during the tear fires two POSTs.** Only one open per pack is allowed. Task 3 test: the reducer test `tear while tearing is ignored`, plus the story `TearOnce`, which counts calls to the mocked `openPack`.
3. **Flipping past the end, or `A` after all cards are face up, breaks state.** Task 3 reducer tests: `flip on the last face-up card is a no-op` and `flipAll when all flipped is a no-op`.
4. **`#shop` must not be swallowed as a match id, and a reload on `#shop` lands on the shop.** Task 2 test: `matchHash` `"#shop" is not a match id`, plus the story `App` on `#shop`.
5. **A failed open leaves the player stuck mid-tear.** Task 3 reducer test: `failed moves to error with retry`, plus the story `OpenFails`, which shows `Thử lại` and `Về shop`.

---

### Task 1: Server — packs, roll, API

**Files:**
- Create:
  - `internal/shop/shop.go`, `internal/shop/shop_test.go`;
  - `internal/shop/testdata/` (valid and invalid pack and card fixtures);
  - `data/packs/bas_booster.yaml`.
- Modify:
  - `internal/server/server.go` (+ a new `internal/server/packs.go` for the handlers), `internal/server/server_test.go`;
  - `cmd/arena/main.go`;
  - `docs/TECHNICAL_OVERVIEW.md` (packages, endpoints), `README.md` (where packs live).

**Interfaces:**
- Produces (Go):
  ```go
  package shop
  type Slot struct { Count int; Rarity map[string]int }          // yaml: count, rarity
  type Pack struct { ID, Name, Series, Image string; Size int; Slots []Slot; Special int } // yaml printing.special -> Special
  type Pull struct { ID, Printing, Rarity string }
  type Catalog struct { /* packs + cards of each series by rarity, with their printings */ }
  func LoadPacks(dir string, meta map[string]cards.CardMeta) (*Catalog, error)
  func (c *Catalog) Packs() []Pack                                  // sorted by ID
  func (c *Catalog) Cards(packID string) map[string][]CardChoice    // rarity -> cards
  type CardChoice struct { ID string; Printings []string }          // styles, file order
  func (c *Catalog) Open(packID string, rng *rand.Rand) ([]Pull, error) // slot order; unknown id -> ErrUnknownPack
  func RevealOrder(pulls []Pull) []Pull                             // stable by rarity rank, copy
  var ErrUnknownPack error
  ```
  - `server.Config` gains:
    - `Packs *shop.Catalog` (nil means no packs);
    - `PackSource rand.Source` (nil means a PCG seeded from `time.Now().UnixNano()` at `New`).

    The server keeps one `*rand.Rand` built from that source, guarded by a mutex.
- Produces (HTTP):
  - `GET /api/packs` returns `[{id, name, series:{code,name}, size, image?, slots:[{count, rarity:{<rarity>:<pct>}}], special, cards:{<rarity>:[{id, printings:[style]}]}}]`. `image` is `/cards/img/<file>`.
  - `POST /api/packs/{id}/open` returns `{cards:[{id, printing, rarity}]}` in reveal order.
    - It returns 404 `{error}` for an unknown id.
    - It returns 415 unless the Content-Type is `application/json`.
    - The body is capped at `maxCreateBody` (413). The body is ignored beyond being valid JSON, and `{}` is fine.

- [ ] **Step 1: Write the failing tests.**
  - `shop`:
    - `TestLoadBasBooster`: loads the real `data/packs` against the real `data/cards` and checks the Global Constraints numbers.
    - `TestWeightsMustSumTo100`.
    - `TestSizeMustEqualSlotCounts`.
    - `TestUnknownSeriesRejected`.
    - `TestRarityWithNoCardsRejected`: a weight > 0 on a rarity the series lacks.
    - `TestUnknownRarityRejected`.
    - `TestUnknownKeyRejected` (`KnownFields(true)`).
    - `TestSpecialOver100Rejected`: `special` × the most special printings any series card has > 100.
    - `TestImageMustBeBareName`.
    - `TestOpenSlotOrderAndSize`: 5 pulls; the 5th has rarity ≠ `common` for every one of 2,000 seeded packs.
    - `TestRevealOrderStable`: input `[epic, common, rare, common]` with distinct ids gives `[common₁, common₂, rare, epic]`.
    - `TestOnlyNormalCardAlwaysNormal`.
    - `TestOpenUnknownPack` returns `ErrUnknownPack`.
    - `TestOpenDistributionMatchesTable`:
      - `rand.New(rand.NewPCG(1, 2))`, 20,000 packs;
      - for every slot table, each rarity's observed share satisfies `|obs − p| ≤ 4·sqrt(p(1−p)/n)`, where `n` is that table's draw count;
      - for a fixture card with 2 special printings, each special's share is within the same bound of 0.05.

      This test must fail if `Open` ignores the weights. Check it by temporarily making the roll uniform, confirming red, then restoring.
  - `server`:
    - `TestAPIPacksShape`;
    - `TestOpenPackRevealOrder`: seeded `PackSource`; ranks are non-decreasing; ids are in the pack's card lists;
    - `TestOpenPackUnknown404`;
    - `TestOpenPackRequiresJSON` (415);
    - `TestOpenPackBodyCap` (413);
    - `TestOpenPackLeavesMatchSeedAlone`: a `Config.Seed` counter is not called by opens;
    - `TestPacksBehindHostAllowList`: a foreign Host gets 403 on both routes.
- [ ] **Step 2:** Run `make test` and confirm it fails; write the failures down. Implement. Run `make test` and confirm it passes; `-race` passes.
- [ ] **Step 3:** Write `data/packs/bas_booster.yaml` per Global Constraints, wire `cmd/arena` (load `filepath.Join(*data, "packs")`, `log.Fatal` on error) and update the docs. All gates green.
- [ ] **Step 4: Commit** `feat(shop): packs per series with published odds; server rolls (COL-003)`.

### Task 2: UI — shop page and routing

**Files:**
- Create:
  - `ui/src/types/pack.ts`, `ui/src/apis/packs.ts`;
  - `ui/src/components/shop/{PackTile,OddsTable,PackCardList,index}.tsx` (+ stories);
  - `ui/src/pages/ShopPage.tsx` (+ stories);
  - `ui/src/fixtures/packs.ts`.
- Modify:
  - `ui/src/consts` (`ENDPOINTS.packs`);
  - `ui/src/utils/matchHash.ts` (+ test);
  - `ui/src/App.tsx`;
  - `ui/src/pages/StartPage.tsx` (+ stories): a `Cửa hàng` entry that sets `#shop`.

**Interfaces:**
- Consumes: Task 1 HTTP shapes.
- Produces:
  - Types:
    - `type PackInfo = { id; name; series: {code; name}; size; image?; slots: {count: number; rarity: Partial<Record<Rarity, number>>}[]; special: number; cards: Partial<Record<Rarity, {id: string; printings: PrintingStyle[]}[]>> }`;
    - `type PackPull = { id: string; printing: PrintingStyle; rarity: Rarity }`.
  - APIs:
    - `getPacks(): Promise<PackInfo[]>`;
    - `openPack(id: string): Promise<PackPull[]>` POSTs `{}` with `Content-Type: application/json` and throws `Error(message)` on non-2xx.
  - Routing: `isShopHash(hash: string): boolean` is true for `"#shop"` only. `App` checks it before `parseMatchHash`, and `parseMatchHash("#shop")` returns `undefined`.
  - `ShopPage({ onBack, renderOpening? })`:
    - it lists pack tiles, and the selected pack shows `OddsTable` + `PackCardList` + `Mở gói`;
    - `Esc` or `Về shop` returns to the start screen;
    - Task 3 fills in the opening.
  - `OddsTable` renders one row per slot table, in rarity rank order, with `RARITY_LABEL` and `<n>%`. The printing line comes from `special`.
  - `PackTile`:
    - draws the pack in CSS from tokens (series name + code), or the `image` when present;
    - it bobs under hover and focus via theme keyframe `packBob`, with no motion under reduced motion.

- [ ] **Step 1: Write the failing tests:**
  - `matchHash`: `"#shop" is not a match id`;
  - `isShopHash` true only for `#shop`;
  - `apis/packs`: `openPack` sends JSON content type and throws the server's `error`.
- [ ] **Step 2:** Run `npm test` and confirm it fails; implement; confirm it passes.
- [ ] **Step 3: Stories (`play` functions assert):**
  - `ShopPage`:
    - `OnePack`;
    - `OddsFromApi`: the fixture `common: 61` shows `61%` (Review Focus 1);
    - `Loading`, `LoadError`;
    - `KeyboardOnly`: Tab and Enter reach `Mở gói`.
  - `PackTile`: `Plain`, `WithImage`, `ReducedMotion`.
  - `StartPage` shows `Cửa hàng`.
  - An `App` story on `#shop` renders the shop (Review Focus 4).
- [ ] **Step 4:** All gates green.
- [ ] **Step 5: Commit** `feat(ui): card shop page with published odds (COL-003)`.

### Task 3: UI — opening flow and animations

**Files:**
- Create:
  - `ui/src/utils/packOpening.ts` (+ test): reducer;
  - `ui/src/hooks/usePackKeys.ts` (+ test);
  - `ui/src/components/shop/PackOpening.tsx` (+ stories);
  - `ui/src/components/shop/RevealCard.tsx`.
- Modify:
  - `ui/src/pages/ShopPage.tsx`: wire the opening;
  - `ui/src/theme/index.ts`: keyframes;
  - `card-fight/CLAUDE.md`: a shop line in the keyboard model;
  - `docs/HowToPlay.md`: a "Cửa hàng" section;
  - `TODO.md`: close `COL-003` as narrowed and give a fresh code to the follow-up (collection, currency, pity, duplicates).

**Interfaces:**
- Consumes:
  - `openPack`, `PackPull` and `PackInfo` (Task 2);
  - `CardFace`, `CardBack` and `cardArt` from `@/components/card` / `@/utils`;
  - `CardDetail` for the overview selection;
  - `useReducedMotion` from `@/hooks`.
- Produces:
  ```ts
  type OpeningStep = "ready" | "tearing" | "dealing" | "revealing" | "overview" | "error";
  interface OpeningState { step: OpeningStep; pulls: PackPull[]; flipped: boolean[]; cursor: number; error?: string }
  type OpeningEvent =
    | { type: "tear" } | { type: "opened"; pulls: PackPull[] } | { type: "failed"; error: string }
    | { type: "dealt" } | { type: "flip"; index?: number } | { type: "flipAll" }
    | { type: "move"; delta: -1 | 1 } | { type: "retry" } | { type: "next" };
  function openingReducer(state: OpeningState, event: OpeningEvent): OpeningState;
  const INITIAL_OPENING: OpeningState; // step "ready"
  ```
  - The flow is `ready` →(`tear`)→ `tearing` →(`opened`)→ `dealing` →(`dealt`)→ `revealing` →(last flip)→ `overview`.
    - `failed` → `error`, and `retry` → `tearing`.
    - `next` → `ready` with an empty state.
  - In `revealing`:
    - `flip` without an index flips the first face-down card; with an index it flips that card if it is face down.
    - `move` walks the cursor and clamps it.
    - `flipAll` marks every card flipped.
  - The component fires `openPack` exactly once on entering `tearing` (and again on `retry`).
  - Keys (`usePackKeys`; it ignores form fields):
    - `Enter`: tear in `ready`; flip the cursor card in `revealing`; open the detail of the cursor card in `overview`;
    - `Space`: flip next;
    - `←` / `→`: move;
    - `A`: flip all;
    - `Esc`: back to the shop from `ready`, `overview` and `error`.
  - A drag across the pack also tears; pointer down then a move of 40px or more counts.
- Animations, in theme keyframes. Names are fixed, timing is the builder's call:
  - `packZoom` (the selected pack to the centre);
  - `packTear` (the two halves split);
  - `cardDeal` (fly from the pack to the row, staggered);
  - `rarityGlow` (the back glows in the rarity colour, the same colours as `RarityMark`);
  - `cardFlip` (rotateY);
  - `legendaryShake` + `flashBurst` (before a legendary flip);
  - `printingFlash` (once, as a non-`normal` printing turns face up);
  - `overviewSettle` (the cards move into the grid);
  - `packFlyIn` (on `Mở tiếp`).

  Under reduced motion every one of them is replaced by a fade (`fadeIn`). The steps and their order stay the same.

- [ ] **Step 1: Write the failing tests:**
  - `packOpening.test.ts`:
    - `tear moves ready to tearing`;
    - `tear while tearing is ignored`;
    - `opened moves to dealing with all cards face down`;
    - `flip without index flips first face-down`;
    - `flip on the last face-up card is a no-op`;
    - `last flip moves to overview`;
    - `flipAll flips every card and moves to overview`;
    - `flipAll when all flipped is a no-op`;
    - `move clamps`;
    - `failed moves to error with retry`;
    - `retry moves error to tearing`;
    - `next resets`.
  - `usePackKeys`: `A flips all`, `typing in an input does nothing`.
- [ ] **Step 2:** Run `npm test` and confirm it fails; implement; confirm it passes.
- [ ] **Step 3: Stories (`play` asserts).** For `PackOpening`, each story is frozen at its step through an initial-state prop:
  - `Ready`, `Tearing`, `Dealing`, `Revealing`, `LegendaryFlip`, `SpecialPrintingFlip`, `Overview` (selecting a card shows `CardDetail`);
  - `FlipAllButton`: `Lật hết` flips everything;
  - `TearOnce` (Review Focus 2);
  - `OpenFails` (Review Focus 5);
  - `ReducedMotion`: no element runs any keyframe except `fadeIn`.
- [ ] **Step 4:** Docs: `CLAUDE.md` keyboard model, `HowToPlay.md`. Close `COL-003` in `TODO.md` per the repo's TODO rules:
  - move it to `## Done` as a short paragraph;
  - set its index row to `done`;
  - issue a new open code for the collection/currency follow-up;
  - `awk '/^## Not done/{f=1;next} /^## /{f=0} f && /^- \[x\]/' TODO.md` prints nothing.

  All gates green.
- [ ] **Step 5: Commit** `feat(ui): pack opening with tear, deal, flip and overview animations (COL-003)`.
