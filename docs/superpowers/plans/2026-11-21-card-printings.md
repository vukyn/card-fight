# Series, rarity and printings (`COL-001`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Each card gets a series, a number within the series, a rarity and printings. Each card shown in a match uses its own printing. The global `K` skin toggle is removed.

**Architecture:**
- **Task 1 (Go):**
  - the new card YAML format with series, rarity and printings;
  - decks name a printing;
  - `engine.Card.Printing` is display-only;
  - stripping `printing` on every path that reaches the agent;
  - `/api/cards` returns series, rarity and printings.
- **Task 2 (UI):**
  - remove skins;
  - `CardFace` picks its face by printing (3 new faces);
  - the rarity mark;
  - the detail panel;
  - stories, docs, and closing `COL-001`.

**Tech Stack:** Go 1.27 + yaml.v3; React 19 + Chakra v3; Storybook 10; Vitest.

**Spec:** `docs/superpowers/specs/2026-11-21-card-printings-design.md` (including the section "My calls after the builder check")

## Global Constraints

- **Branch and commits:**
  - work on branch `feat/card-printings`;
  - never commit to `main`, and never push during a task;
  - commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`;
  - stage explicit paths, and never commit `agent/lessons.md`;
  - never run the real `claude` CLI in tests.
- **`card-fight/CLAUDE.md` invariants stay unchanged:** loopback, the agent sandbox (`BuildArgs` and the prompt template stay as they are), hidden information (`TestNoLeakAcrossTools`), deterministic shuffle, and file permissions `0o750`/`0o600`.
- **Fixed values:**
  - `style` ∈ `normal | fullart | foil | colorless | manga`;
  - `rarity` ∈ `common | rare | epic | legendary`;
  - the collector code is `<code>-<no padded to 3 digits>` (e.g. `BAS-001`);
  - series `BAS`, name `Cơ bản`.
- **Data:**
  - each of the 20 cards has only `printings: [{style: normal}]`;
  - rarity ranks ATK+DEF as 8 `common` / 6 `rare` / 4 `epic` / 2 `legendary`, and on ties the earlier card in the file gets the lower rarity;
  - no test may depend on the rarity counts.
- **The agent never sees `printing`:** not in MCP results (view, history, events, play results) and not in the launcher's prompts (game prompt and review prompt). The human seat (WS) keeps `printing`. `log.jsonl` may keep it.
- **Card image:** looked up by (card `id`, `printing`). If that printing is missing, use the `normal` face with no image, and never borrow another printing's image.
- **Chakra v3:** no inline keyframes in a style prop. The foil sheen does not move under `prefers-reduced-motion: reduce`.
- **Closing `COL-001` (Task 2):**
  - move it out of `## Not done` into `## Done` as a short paragraph;
  - its index row becomes `done`;
  - `awk '/^## Not done/{f=1;next} /^## /{f=0} f && /^- \[x\]/' TODO.md` prints nothing.
- **Gates for every task:**
  - `make test`;
  - `go test ./cmd/... ./internal/... -race`;
  - `cd ui && npm test && npx tsc -b && npm run lint`;
  - `make build-storybook`.

## Review Focus

1. **Shuffle changes after the deck format change.** An old deck with no `printing` must keep the same card order and the same shuffle for the same seed. Task 1 test: `TestDeckExpansionOrderUnchanged`.
2. **The agent reads `printing` through a path that was missed** (`get_state`, `history`, the `play` result, the opening prompt, the review prompt). Task 1 test: `TestAgentNeverSeesPrinting`. It uses a deck with `foil` and asserts that none of these paths contains `"printing"` or `foil`.
3. **Two printings of one card must play differently nowhere** (the same `id` with different printings). Task 1 test: `TestPrintingDoesNotChangeRules`.
4. **A card in the view whose `printing` is missing or not in the catalogue** (an old fixture, a replay) must render the `normal` face with no image and must not crash. Task 2 test: `unknown printing falls back to normal without art`.
5. **No trace of the skin key is left:** `K` does nothing (no cycling, no error) and the toolbar has no skin button. Task 2 test: `useDuelKeys` `K is not a shortcut`, plus the story `DuelPage` `NoSkinToggle`.

---

### Task 1: Server — data, engine, agent, API

**Files:**
- Modify:
  - `internal/cards/cards.go` (+ test), `data/cards/basic.yaml`;
  - `internal/engine/types.go` (+ test);
  - `internal/mcpserver/tools.go` (+ test), `internal/agent/launcher.go` (+ test);
  - `internal/server/server.go` (+ `server_test.go`), `cmd/arena/main.go`;
  - `docs/TECHNICAL_OVERVIEW.md`, `docs/HowToPlay.md` (the card data section, if it has one).

**Interfaces:**
- Produces:
  - `engine.Card` gains the field `Printing string \`json:"printing,omitempty"\``. No rule in `engine` reads it.
  - `cards.CardMeta`:
    - `{ Series Series; No int; Rarity string; Printings []Printing }`;
    - `cards.Series{Code, Name string}`;
    - `cards.Printing{Style, Image string}`, where `Image` is a bare file name and may be empty.
  - `cards.LoadPool(dir) (map[string]engine.Card, map[string]CardMeta, error)`:
    - the card in the pool carries `Printing` = the default printing (the first one);
    - the old list format errors with the file name and the phrase `old list format`.
    - `LoadImages` is merged into it or removed; `cmd/arena` builds the image map from `CardMeta`.
  - `cards.LoadDecks(dir, pool, meta)`:
    - a deck line is `{id, count, printing?}`;
    - a printing the card lacks is an error;
    - expansion follows line order, then `count`.
  - `GET /api/cards` returns each card as `{id,name,atk,def, series:{code,name}, no, rarity, printings:[{style, image?}]}`:
    - `image` is the URL `/cards/img/<file>`;
    - the old per-card `image` field is removed.
  - `engine.StripPrinting(v View) View` and `engine.StripPrintingEvents([]Event) []Event` return copies with every `Printing` cleared. Every path in `mcpserver` and `agent/launcher.go` that sends a view, history or events to the agent calls them.

- [ ] **Step 1: Write the failing tests** (`cards`):
  - `TestLoadSeriesFormat`: `slime` has `BAS`, `no` 1, `rarity common`, printings `[normal]`;
  - `TestOldListFormatRejected`;
  - `TestMissingSeriesRejected`;
  - `TestDuplicateNoInSeriesRejected`;
  - `TestDuplicateStyleRejected`;
  - `TestUnknownStyleRejected`;
  - `TestUnknownRarityRejected`;
  - `TestDeckPrintingUnknownRejected`;
  - `TestDeckSameCardTwoPrintings`: two lines of `slime` give `normal` and `foil` in line order, and the 30-card count sums them;
  - `TestDeckExpansionOrderUnchanged`: the expanded `aggro` and `balanced` decks list the same ids in the same order as before (snapshot the ids before the change);
  - `TestBasicPoolHasTwentyNormalCards`: the 20 cards each have exactly `[normal]` and a valid rarity.

  Tests for `engine` and `mcpserver`/`agent`/`server`:
  - `TestPrintingDoesNotChangeRules`: two games with the same seed, decks that differ only in `Printing`, the same actions, give the same events once printing is cleared;
  - `TestAgentNeverSeesPrinting`;
  - `TestViewCarriesPrintingForHuman`;
  - `TestAPICardsShape`.

  Update the old tests that use the `image` field or the list format.
- [ ] **Step 2:** Run `make test` and confirm it fails; write the failures down. Implement. Run `make test` and confirm it passes; `-race` passes; `TestNoLeakAcrossTools` stays green.
- [ ] **Step 3:** Convert `data/cards/basic.yaml` to the new format with the rarity split from Global Constraints. The decks stay as they are (no `printing`). Update the docs. All gates green; the UI is not changed yet, so `npx tsc -b` passes because the UI still reads `image`. If it does not, Task 2 owns the fix: record that in the report and do not touch the UI.
- [ ] **Step 4: Commit** `feat(cards): series, rarity and printings; decks name a printing (COL-001)`.

### Task 2: UI — faces per printing, drop skins

**Files:**
- Modify:
  - `ui/src/types/game.ts`: `Card.printing?: PrintingStyle`; the new `CardInfo` shape; remove `Skin`;
  - `ui/src/fixtures/*`;
  - `ui/src/components/card/*`: `CardFace`, `faceProps`, the new `FoilFace`, `ColorlessFace`, `MangaFace`, and `RarityMark` (+ stories);
  - `ui/src/components/panel/CardDetail.tsx` (+ stories);
  - every component that takes `skin`: `Hand`, `FieldRow`, `FieldZone`, `PileZone`, `PlayerStrip`, `DuelTable`, `EffectsLayer`, `useAgentView`;
  - `ui/src/hooks/useDuelKeys.ts` (+ test), `ui/src/pages/DuelPage.tsx` (+ stories);
  - `ui/src/theme/index.ts`: the foil keyframes;
  - `card-fight/CLAUDE.md` (keyboard model, no `K`), `docs/HowToPlay.md` (drop `K` and the "Skin" paragraph), `TODO.md` (close `COL-001`).
- Delete: `ui/src/hooks/useSkin.ts`, `ui/src/utils/skinStorage.ts` (+ test), `ui/src/consts/skins.ts`.

**Interfaces:**
- Consumes: the Task 1 JSON. A card in the view has `printing?`; `/api/cards` has the shape described in Task 1.
- Produces:
  - `type PrintingStyle = "normal" | "fullart" | "foil" | "colorless" | "manga"`;
  - `type Rarity = "common" | "rare" | "epic" | "legendary"`;
  - `CardInfo = Card & { series: {code: string; name: string}; no: number; rarity: Rarity; printings: {style: PrintingStyle; image?: string}[] }`;
  - `cardArt(catalog, card): { style: PrintingStyle; image?: string; info?: CardInfo }` in `ui/src/utils/`:
    - `style` = `card.printing` if the catalogue has it, otherwise `"normal"`;
    - `image` comes only from that exact printing.

    Every `catalog[x.id]?.image` call site is replaced by this helper.
  - `collectorCode(info): string` → `BAS-001`.
  - `CardFace({ card, image?, style, rarity?, size, stance?, state?, effectText? })`: the `skin` prop is gone.
  - Vietnamese labels (a design call; tests use these exact strings):
    - rarity: `Thường`, `Hiếm`, `Sử thi`, `Huyền thoại`;
    - printing: `Thường`, `Tràn viền`, `Foil`, `Không màu`, `Manga`.

- [ ] **Step 1: Write the failing tests:**
  - `cardArt.test.ts`:
    - `uses the card's own printing`;
    - `unknown printing falls back to normal without art`;
    - `missing printing uses normal`;
    - `never borrows another printing's image`;
  - `collectorCode` pads to 3 digits;
  - `useDuelKeys` `K is not a shortcut`.
- [ ] **Step 2:** Run `npm test` and confirm it fails; write the failures down. Implement. Run `npm test` and confirm it passes.
- [ ] **Step 3: Stories:**
  - `CardFace`: `Normal`, `FullArt`, `Foil`, `Colorless`, `Manga`, each with and without art; `RarityMarks` (4 levels); `ReducedMotionFoil`;
  - `CardDetail`: shows `BAS-001`, the rarity and the printing name;
  - `DuelPage` `NoSkinToggle`: there is no button named after a skin, and pressing `K` changes nothing in the DOM.
- [ ] **Step 4:** Update `CLAUDE.md` and `HowToPlay.md`. All gates green. Close `COL-001`.
- [ ] **Step 5: Commit** `feat(ui): card faces follow each card's printing; drop the K skin toggle (COL-001)`.
