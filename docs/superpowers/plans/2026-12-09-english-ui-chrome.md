# English UI, PR 1: i18n, `uiLang`, error codes and the chrome (WEB-026)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a `uiLang` setting (default `vi`) driving `i18next` + `react-i18next`, give every server JSON error a stable `code`, and translate the login, start, catalog, decks, shop and settings screens plus the duel toolbar and the generic dialogs. Packs and shipped decks get an English name (`name_en`). The duel table and the one-line Sacrifice golden change are PR 2.

**Architecture:** One i18next instance (`ui/src/i18n`), resources bundled inline, Vietnamese source (`vi.ts`) and a typed English twin (`en.ts`). The settings store pushes `uiLang` into the instance on every change. The server writes `{error, code, params?}` through one helper. The UI throws an `ApiError` and turns it into text at render, so an error on screen follows a language switch.

**Tech Stack:** Go 1.27.4 (`internal/server`, `internal/cards`, `internal/decks`); React 19 + Chakra v3 + Vite + Storybook 10 + vitest 4; i18next + react-i18next (new).

**Spec:** `docs/superpowers/specs/2026-12-09-english-ui-design.md`

## Global Constraints

- `uiLang` default **`vi`**; store `cardfight.settings` version 2; a version-1 object reads with `uiLang: "vi"` and every other field kept.
- `vi.ts` holds today's strings **word for word**: no existing test or story changes its expected text.
- `name_en` (packs, shipped decks): optional in the loaders, required of every shipped file by a test; served beside `name`; read by `internal/server` only, never by agent, MCP, match or chat code.
- Error bodies: `error` byte-identical to today; `code` from the spec's 33-code table; `params` name cards by id and printings by style.
- Never touched: `internal/cards/testdata/agent_text.golden.json`, `TestAgentTextUnchanged`, `internal/cards/keywords.go`, `agent/lessons*`, `docs/HowToPlay.md`, `components/help/*`, duel-table files other than `PanelActions` in `DuelTable.tsx` (PR 2), `docs/frontend-structure.md`, `docs/chakra-v3.md` (shared across repos).
- `name_vi` never enters a view. Dark-only theme. Chakra v3 syntax only.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`, `cd ui && npx tsc -b && npx eslint .` (exactly 2 known errors CardArt.tsx, ShopPage.tsx + 1 known warning GameLog.tsx; no new one; if ShopPage's error line is touched the count stays ≤ 2), `npx vitest run --project unit`, `npx vitest run --project storybook` then `lsof -ti :6006,:6007 | xargs kill -9`, `make build`, `python3 "$HOME/Library/Application Support/orca/claude-profiles/f9473053-361e-40e9-ad68-237e149105e2/home/skills/writing-todo/todo.py" audit TODO.md` → 0 errors.
- Stage explicit paths; never `git add -A`. One commit per task.

## Review Focus

1. **Stale text after a switch.** A `useMemo` / `useCallback` producing text without `i18n.language` in its deps, or a page storing `err.message` instead of the error object, keeps the old language. The EN stories' live-switch steps (Tasks 4, 5) catch the pages they cover; read the rest.
2. **Compatibility of error bodies.** Every existing server test that asserts `error` text must pass unchanged; `TestNoBareErrorBodies` must find zero `"error":` map literals left (Task 1).
3. **Deck errors in the right languages.** `deck_*` params carry a card id: the shown name follows `cardNameLang`, the sentence follows `uiLang`, the printing follows `uiLang` (Task 3 test).
4. **DeckEditor dirty state.** A name-language or UI-language switch with a saved deck open must not mark it dirty, and must not write a draft (Task 5).
5. **`name_en` leaking to the agent.** No deck or pack name reaches the prompt today (deck keys only); the Task 6 source scan and an unchanged `TestAgentTextUnchanged` must both hold.
6. **Storybook stability.** The new packages in `optimizeDeps.include` so vite does not re-optimize mid-run; every EN story restores `vi` on cleanup, or later stories in the same browser run read English (Task 2).

---

### Task 1: Server — stable error codes

**Files:**
- Create: `internal/server/errors.go` (code constants, `errorBody`, `writeError`, `writeErrorParams`)
- Modify: `internal/server/{auth,decks,packs,server,cards}.go` (every error body through the helper; `resolveHumanDeck` returns a status plus an `errorBody` instead of a bare string), `internal/cards/deck.go` (`DeckError.Code`, `DeckError.Params`; each `deckErr` call names its code and params), `internal/decks/decks.go` (`deck_not_owned`)
- Test: `internal/server/error_codes_test.go`, `internal/cards/deck_error_test.go`

**Interfaces:**
- Produces: `type errorBody struct { Error string \`json:"error"\`; Code string \`json:"code"\`; Params map[string]any \`json:"params,omitempty"\` }`; `func writeError(w http.ResponseWriter, status int, code, msg string)`; `func writeErrorParams(w http.ResponseWriter, status int, code, msg string, params map[string]any)`; `cards.DeckError{Msg, Code string; Params map[string]any}`.
- Codes (constants `code…`, values as in the spec table): `not_logged_in bad_credentials username_taken invalid_username invalid_password server_error bad_content_type body_too_large bad_json not_found deck_not_found deck_name_taken deck_bad_name too_many_cards deck_unknown_card deck_bad_count deck_no_printing deck_too_small deck_too_large deck_banned deck_over_limit deck_not_owned unknown_pack pack_coming_soon insufficient_funds pack_save_failed pack_open_failed collection_read_failed unknown_deck match_running review_running match_start_failed agent_start_failed`.

- [ ] **Step 1: Failing tests.**
  - `TestErrorCodesStable` (`error_codes_test.go`): a table of the 33 codes, each with its status and today's fixed `error` text (the five `deck_*` sentence codes with a sample formatted text). It asserts that the constant values equal the strings and that there are no duplicates. It is the pin the UI's `SERVER_ERROR_CODES` mirrors.
  - `TestErrorBodiesCarryCode`: on real routes via `serve(t, s)`, check the body's `code` and that its `error` is unchanged:
    - unauthenticated `GET /api/collection` → 401 `not_logged_in`;
    - a wrong password → 401 `bad_credentials`, `error == "Sai tên đăng nhập hoặc mật khẩu"`;
    - a username already registered → 409 `username_taken`;
    - `text/plain` POST → 415 `bad_content_type`;
    - a 19-card deck save → 400 `deck_too_small`, `params == {"min":20,"count":19}`;
    - a pack open on an empty wallet → 402 `insufficient_funds`;
    - a `coming_soon` pack from the fixture in `collection_test.go` → 409 `pack_coming_soon`;
    - a second create → 409 `match_running`;
    - `agent_deck: "my:1"` → 400 `unknown_deck`.
  - `TestNoBareErrorBodies`: read every non-test `.go` file in `internal/server`; fail on any `"error":` inside a `map[string]string{` literal.
  - `TestDeckErrorCodes` (`internal/cards/deck_error_test.go`): one case per `BuildDeck` rule, each checking `Code`, `Params` (card **id**, printing **style**) and `Msg` unchanged from today:
    - unknown id → `deck_unknown_card` `{card}`;
    - count 0 → `deck_bad_count`;
    - a missing printing → `deck_no_printing` `{card, printing:"fullart"}`;
    - 19 cards → `deck_too_small` `{min:20,count:19}`;
    - 31 cards → `deck_too_large` `{max:30,count:31}`;
    - a banned card → `deck_banned`;
    - 4 copies → `deck_over_limit` `{card, limit:3}`.
  - In `internal/decks/decks_test.go`, extend the ownership cases (the `bạn chỉ có` assertions): the error is a `*cards.DeckError` with `Code == "deck_not_owned"` and `Params{card, printing, have}`.
- [ ] **Step 2: Run** `go test ./internal/server ./internal/cards ./internal/decks -run 'ErrorCodes|ErrorBodies|NoBareError|DeckErrorCodes|Own'`. Expect FAIL (undefined).
- [ ] **Step 3: Implement.** Replace every error `writeJSON` with the helper. Keep `writeJSON` for success bodies. Params use JSON numbers for counts.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` → PASS (existing `error`-text assertions untouched), `gofmt -l internal cmd` → empty.
- [ ] **Step 5: Commit**
  ```bash
  git add internal/server/errors.go internal/server/auth.go internal/server/decks.go internal/server/packs.go internal/server/server.go internal/server/cards.go internal/server/error_codes_test.go internal/cards/deck.go internal/cards/deck_error_test.go internal/decks/decks.go internal/decks/decks_test.go
  git commit -m "feat(server): stable error codes beside the error text (WEB-026)"
  ```

### Task 2: UI — i18n instance, `uiLang` setting, the guard test

**Files:**
- Modify: `ui/package.json`, `ui/package-lock.json` (`npm install --save-exact i18next react-i18next`; first check `npm view react-i18next peerDependencies` accepts `react ^19`), `ui/vitest.config.ts` (storybook project `optimizeDeps.include` += `"i18next"`, `"react-i18next"`), `ui/src/main.tsx` and `ui/.storybook/preview.tsx` (`import "@/i18n";` first), `ui/src/utils/settingsStorage.ts` (+ test), `ui/src/hooks/useSettings.ts`, `ui/src/components/settings/SettingsForm.tsx` (the `uiLang` row) and its stories
- Create: `ui/src/i18n/{index.ts,vi.ts,en.ts,resources.test.ts}`, `ui/src/i18n/i18next.d.ts` (drop it if `tsc` hits TS2589), `ui/src/fixtures/uiLang.ts` (+ export from `fixtures/index.ts`)

**Interfaces:**
- Produces:
  - `Settings.version: 2`, `Settings.uiLang: Lang`, `DEFAULT_SETTINGS.uiLang = "vi"`.
  - `i18n` (the instance), `setUiLanguage(lang: Lang): void` (changes the language and sets `document.documentElement.lang` when `document` exists), `type Messages` (the shape of `vi` with string leaves).
  - `vi`, `en: Messages`.
  - `uiLangStory(lang: Lang): () => () => void`, a story `beforeEach` that sets `uiLang` and restores `vi`.
- Key groups created now: `common` (`ok`, `cancel`, `back`, `loading`, `save` …), `settings` (every `SettingsForm` / `SettingsDialog` / `SettingsPage` string, plus `settings.uiLang` = `Ngôn ngữ giao diện · Interface language` in **both** bundles), `errors` (one per server code + `deck_full`). Tasks 3–5 add the others.

- [ ] **Step 1: Failing tests.**
  - `settingsStorage.test.ts`, new cases:
    - `"defaults uiLang to vi"`;
    - `"reads a version-1 object with uiLang vi and keeps its fields"`: a stored `{version:1, cardNameLang:"vi", agentView:"advanced"}` → `uiLang` is `"vi"`, the other two kept, `version` 2;
    - `"round-trips uiLang"`;
    - `"falls back to vi on an invalid uiLang"`;
    - `"mergeSettings returns the same object for a no-op uiLang patch"`.
  - The existing `"defaults to today's look when empty"` case expects `version: 2, uiLang: "vi"`.
  - `ui/src/i18n/resources.test.ts`:
    - `"en and vi have the same keys"` (flatten; fold `_one|_other` suffixes);
    - `"every vi plural has en _one and _other"`;
    - `"placeholders match per key"` (`/{{\s*(\w+)\s*}}/g` sets equal);
    - `"no empty value"`;
    - `"every server error code has a text"`, over `SERVER_ERROR_CODES`, a literal copy of Task 1's 33 codes with a comment pointing at `TestErrorCodesStable`;
    - `"changeLanguage switches t"`: `i18n.t("settings.title")` is `"Cài đặt"`, then `"Settings"` after `setUiLanguage("en")`; reset in `afterEach`.
- [ ] **Step 2: Run** `cd ui && npx vitest run --project unit src/utils/settingsStorage.test.ts src/i18n` → FAIL.
- [ ] **Step 3: Implement.** Create the instance as in the spec (`initAsync: false`, inline resources, `lng: readSettings().uiLang`, `fallbackLng: "vi"`, `escapeValue: false`). `applySettings` calls `setUiLanguage(next.uiLang)` when `uiLang` changed. Add the `uiLang` row first in the language group of `SettingsForm` (the existing `Segmented`, items `Tiếng Việt` / `English`, labels not translated so both stay findable). Translate the settings components through `useTranslation()`.
- [ ] **Step 4: Stories.** `Settings/SettingsForm` `English` (`beforeEach: uiLangStory("en")`): the group headings are English, and the `uiLang` segment shows `English` checked. `Pages/SettingsPage` `English`: heading `Settings`; a click on `Tiếng Việt` → heading `Cài đặt` (a live switch). Existing stories unchanged.
- [ ] **Step 5: Run** `npx tsc -b && npx eslint .` (2 errors + 1 warning, the known ones), `npx vitest run --project unit`, `npx vitest run --project storybook` (then kill 6006/6007) → PASS.
- [ ] **Step 6: Commit**
  ```bash
  git add ui/package.json ui/package-lock.json ui/vitest.config.ts ui/src/main.tsx ui/.storybook/preview.tsx ui/src/i18n/index.ts ui/src/i18n/vi.ts ui/src/i18n/en.ts ui/src/i18n/resources.test.ts ui/src/i18n/i18next.d.ts ui/src/fixtures/uiLang.ts ui/src/fixtures/index.ts ui/src/utils/settingsStorage.ts ui/src/utils/settingsStorage.test.ts ui/src/hooks/useSettings.ts ui/src/components/settings/SettingsForm.tsx ui/src/components/settings/SettingsDialog.tsx ui/src/components/settings/SettingsForm.stories.tsx ui/src/pages/SettingsPage.tsx ui/src/pages/SettingsPage.stories.tsx
  git commit -m "feat(ui): i18next and the interface language setting (WEB-026)"
  ```

### Task 3: UI — `ApiError`, `DeckProblem` and the shared card vocabulary

**Files:**
- Modify: `ui/src/apis/http.ts` (`ApiError`; `errorMessage` kept as the fallback text), `ui/src/apis/{auth,decks,packs,matches}.ts` (throw `ApiError`; `createMatch`'s 409 returns `{ conflict: ApiError }`), `ui/src/utils/deckRules.ts` (+ test), `ui/src/utils/packOpening.ts` (+ test: its two texts become keys), `ui/src/utils/cardLabels.ts`, `ui/src/utils/spell.ts` (kind labels and the type line only), `ui/src/components/card/{RarityMark,TagLine,CardBack}.tsx`, `ui/src/i18n/{vi,en}.ts` (`cards.*`, `errors.*`), `ui/src/i18n/errors.ts`
- Test: `ui/src/apis/http.test.ts` (new), `ui/src/i18n/errors.test.ts` (new), `deckRules.test.ts`, `packOpening.test.ts`

**Interfaces:**
- Produces:
  - `class ApiError extends Error { status: number; code?: string; params?: Record<string, string | number> }`.
  - `type DeckProblem = { code: string; params: Record<string, string | number> }`; `deckRules` checks return `DeckProblem | undefined` (were `string | undefined`).
  - `errorText(error: unknown, nameOf?: (cardId: string) => string): string`: `ApiError` / `DeckProblem` with a known code → `i18n.t("errors." + code, {...params, card: nameOf?.(card) ?? card, printing: t("cards.printing." + printing)})`; an unknown code → the server's `error`; any other `Error` → its message.
  - `rarityLabel(r)`, `printingLabel(s)`, `spellKindLabel(k)` replace the `RARITY_LABEL` / `PRINTING_LABEL` / `SPELL_KIND_LABEL` records (call sites updated; any record kept for a PR 2 caller reads `i18n.t` through a getter).
- Consumes: Task 1's body shape, Task 2's instance.

- [ ] **Step 1: Failing tests.**
  - `http.test.ts`:
    - `"getJson throws ApiError with code and params"` (mocked `fetch` body `{error:"Deck cần ít nhất 20 lá (đang có 19)", code:"deck_too_small", params:{min:20,count:19}}`, status 400);
    - `"a body without code still throws its error text"`.
  - `errors.test.ts`:
    - `"translates by code in vi and en"`: `deck_too_small` → the vi sentence, then `"A deck needs at least 20 cards (it has 19)"` after `setUiLanguage("en")`;
    - `"unknown code falls back to error"`;
    - `"card param resolves through nameOf"`: `deck_banned` with `{card:"goblin_scout"}` and `nameOf = () => "Goblin Scout"` contains `Goblin Scout`;
    - `"printing param follows uiLang"`: `deck_not_owned` with `fullart` → `Tràn viền` in vi, `Full Art` in en;
    - `"plain Error keeps its message"`.
  - `deckRules.test.ts`: every existing case now expects a `DeckProblem` (`{code:"deck_too_small", params:{min:20,count:19}}` and the rest), and `errorText(problem, nameOf)` in vi equals the old string exactly. Add `"deck_full when adding past the maximum"`.
- [ ] **Step 2: Run** `npx vitest run --project unit src/apis src/i18n src/utils/deckRules.test.ts src/utils/packOpening.test.ts` → FAIL.
- [ ] **Step 3: Implement.** Update every caller that showed `err.message` or a deckRules string so that it keeps the error object or problem and renders `errorText(...)`. The decks and shop components are rendered in Task 5; here just keep them compiling and their vi text identical.
- [ ] **Step 4: Run** `npx tsc -b && npx eslint .`, `npx vitest run --project unit`, `npx vitest run --project storybook` (kill 6006/6007): PASS, no story text changed.
- [ ] **Step 5: Commit**
  ```bash
  git add ui/src/apis/http.ts ui/src/apis/http.test.ts ui/src/apis/auth.ts ui/src/apis/decks.ts ui/src/apis/packs.ts ui/src/apis/matches.ts ui/src/i18n/errors.ts ui/src/i18n/errors.test.ts ui/src/i18n/vi.ts ui/src/i18n/en.ts ui/src/utils/deckRules.ts ui/src/utils/deckRules.test.ts ui/src/utils/packOpening.ts ui/src/utils/packOpening.test.ts ui/src/utils/cardLabels.ts ui/src/utils/spell.ts ui/src/components/card/RarityMark.tsx ui/src/components/card/TagLine.tsx ui/src/components/card/CardBack.tsx <each caller file changed>
  git commit -m "feat(ui): errors and card labels follow the interface language (WEB-026)"
  ```

### Task 4: UI — login, start screen, catalog, toolbar and generic dialogs

**Files:**
- Modify: `ui/src/pages/{LoginPage,StartPage,CardsPage}.tsx`, `ui/src/components/duel/StartScreen.tsx`, `ui/src/components/duel/ConfirmDialog.tsx` (default `confirmLabel` / `cancelLabel` from `t`), `ui/src/components/duel/DuelTable.tsx` (**`PanelActions` only**), `ui/src/components/catalog/{CatalogDetail,CatalogFilters,CatalogGrid,SourceDialog}.tsx`, `ui/src/App.tsx` if it holds visible text, `ui/src/i18n/{vi,en}.ts` (`auth`, `start`, `catalog`, `common`)
- Stories: `ui/src/pages/{LoginPage,StartPage,CardsPage}.stories.tsx`, `ui/src/components/duel/{StartScreen,ConfirmDialog}.stories.tsx`

- [ ] **Step 1: Failing stories** (`beforeEach: uiLangStory("en")`):
  - `Pages/LoginPage` `English`: buttons `Log in` / `Register`; a login whose mocked response is `{error:"Sai tên đăng nhập hoặc mật khẩu", code:"bad_credentials"}` shows `Wrong username or password`.
  - `Pages/StartPage` `English`: menu entries `Shop`, `Card Catalog`, `Decks`, `Settings`, `How to Play`, `Log out`; a 409 `match_running` opens the confirm dialog with English title, body and buttons.
  - `Pages/CardsPage` `English`: filter labels English, kind and rarity options `Monster`, `Spell`, `Trap`, `Rare`; a card's type line reads `Equip Spell` for an equip; then `updateSettings({uiLang:"vi"})` → `Lá Phép Trang bị` (live switch).
  - `Components/ConfirmDialog` `English`: default buttons `OK` / `Cancel` (wording per `en.ts`).
- [ ] **Step 2: Run** `npx vitest run --project storybook` → the new stories FAIL, the old ones pass.
- [ ] **Step 3: Implement** with `useTranslation()`. Aria labels and `title` attributes are translated too. Keyboard hint text follows `docs/ui-keys.md` (keys unchanged).
- [ ] **Step 4: Run** `npx tsc -b && npx eslint .`, `npx vitest run --project unit`, `npx vitest run --project storybook` (kill 6006/6007) → PASS.
- [ ] **Step 5: Commit**
  ```bash
  git add ui/src/pages/LoginPage.tsx ui/src/pages/LoginPage.stories.tsx ui/src/pages/StartPage.tsx ui/src/pages/StartPage.stories.tsx ui/src/pages/CardsPage.tsx ui/src/pages/CardsPage.stories.tsx ui/src/components/duel/StartScreen.tsx ui/src/components/duel/StartScreen.stories.tsx ui/src/components/duel/ConfirmDialog.tsx ui/src/components/duel/ConfirmDialog.stories.tsx ui/src/components/duel/DuelTable.tsx ui/src/components/catalog/CatalogDetail.tsx ui/src/components/catalog/CatalogFilters.tsx ui/src/components/catalog/CatalogGrid.tsx ui/src/components/catalog/SourceDialog.tsx ui/src/i18n/vi.ts ui/src/i18n/en.ts
  git commit -m "feat(ui): login, start, catalog and toolbar in English (WEB-026)"
  ```

### Task 5: UI — decks, deck editor snapshot, shop

**Files:**
- Modify: `ui/src/pages/{DecksPage,ShopPage}.tsx`, `ui/src/components/decks/{DeckCardDetail,DeckColumn,DeckEditor,DeckList}.tsx`, `ui/src/components/shop/{ComingSoonBadge,OddsTable,PackCardList,PackDetailDialog,PackOpening,PackShelf,RevealCard,TornPack}.tsx`, `ui/src/utils/deckDraft.ts` (+ test), `ui/src/i18n/{vi,en}.ts` (`decks`, `shop`)
- Stories: `ui/src/pages/{DecksPage,ShopPage}.stories.tsx`, `ui/src/components/decks/DeckEditor.stories.tsx`, `ui/src/components/shop/PackOpening.stories.tsx`

**Interfaces:**
- Produces: `deckSnapshot(name: string, lines: DeckCard[]): string`, the JSON of `{name: name.trim(), cards}` with `cards` sorted by `card_id`, then `printing` (no catalogue argument). `DeckEditor`'s local `snapshot` is deleted, and its three call sites use `deckSnapshot`.

- [ ] **Step 1: Failing tests.**
  - `deckDraft.test.ts`:
    - `"deckSnapshot ignores line order"`: the same lines in two orders → equal;
    - `"deckSnapshot sorts by id then printing"`: `normal` and `foil` lines of one card in either order → equal;
    - `"deckSnapshot trims the name"`.
  - Story `Decks/DeckEditor` `LanguageSwitchStaysClean`: open a saved deck, check that the save control shows saved and no unsaved mark, run `updateSettings({cardNameLang: "vi"})` then `updateSettings({uiLang: "en"})`, and check it still shows saved with no unsaved mark and no draft written (the story's storage stub stays empty). Restore both settings on cleanup.
  - Story `Pages/DecksPage` `English`: list and editor chrome English; a save refused with `{code:"deck_too_small", params:{min:20,count:19}}` shows `A deck needs at least 20 cards (it has 19)`.
  - Story `Pages/ShopPage` `English`: the wallet reads `Gold`, the buy button and price are English, the details dialog's odds headings are English; an `insufficient_funds` open shows the English text. The pack name stays as served (data, non-goal).
  - Story `Shop/PackOpening` `English`: reveal step labels English.
- [ ] **Step 2: Run** `npx vitest run --project unit src/utils/deckDraft.test.ts`, then `npx vitest run --project storybook` → FAIL.
- [ ] **Step 3: Implement.** On a language switch the displayed lines re-sort by the new names (`sortLines`), and the baseline does not change.
- [ ] **Step 4: Run** `npx tsc -b && npx eslint .` (if `ShopPage.tsx`'s known error line moves, the count stays ≤ 2), `npx vitest run --project unit`, `npx vitest run --project storybook` (kill 6006/6007) → PASS.
- [ ] **Step 5: Commit**
  ```bash
  git add ui/src/utils/deckDraft.ts ui/src/utils/deckDraft.test.ts ui/src/pages/DecksPage.tsx ui/src/pages/DecksPage.stories.tsx ui/src/pages/ShopPage.tsx ui/src/pages/ShopPage.stories.tsx ui/src/components/decks/DeckCardDetail.tsx ui/src/components/decks/DeckColumn.tsx ui/src/components/decks/DeckEditor.tsx ui/src/components/decks/DeckEditor.stories.tsx ui/src/components/decks/DeckList.tsx ui/src/components/shop/ComingSoonBadge.tsx ui/src/components/shop/OddsTable.tsx ui/src/components/shop/PackCardList.tsx ui/src/components/shop/PackDetailDialog.tsx ui/src/components/shop/PackOpening.tsx ui/src/components/shop/PackOpening.stories.tsx ui/src/components/shop/PackShelf.tsx ui/src/components/shop/RevealCard.tsx ui/src/components/shop/TornPack.tsx ui/src/i18n/vi.ts ui/src/i18n/en.ts
  git commit -m "feat(ui): decks and shop in English; deck snapshot sorted by id (WEB-026)"
  ```

### Task 6: `name_en` for packs and shipped decks

**Files:**
- Modify: `internal/shop/shop.go` (`name_en` in the pack YAML, `Pack.NameEN`, 1-40 trimmed chars when present), `internal/cards/cards.go` (`deckYAML.NameEN`, `Deck.NameEN`, same check), `internal/server/packs.go` and `internal/server/server.go` (`handleDecks`: `name_en,omitempty` on shipped items; none on `my:` items), `data/packs/{bas_booster,myt_booster}.yaml`, all 13 `data/decks/*.yaml` (the owner reviews the English names in the PR), `ui/src/types/{pack,deck}.ts` (`name_en?: string`), `ui/src/utils/localize.ts` (+ test), `ui/src/components/duel/StartScreen.tsx`, `ui/src/components/shop/{PackShelf,PackDetailDialog,PackOpening,TornPack}.tsx`, `ui/src/pages/ShopPage.tsx`, `ui/src/fixtures/packs.ts` (fixture `name_en`)
- Test: `internal/shop/shop_test.go`, `internal/cards/names_en_test.go`, `internal/server/packs_test.go`, `internal/server/server_test.go`, `internal/server/name_en_scope_test.go`, `ui/src/utils/localize.test.ts`

**Interfaces:**
- Produces: `shop.Pack.NameEN string`, `cards.Deck.NameEN string`, JSON `name_en` (omitted when empty), `localName(item: { name: string; name_en?: string }, lang: Lang): string`.

- [ ] **Step 1: Failing tests.**
  - Go:
    - `TestPackNameENLoads` (`internal/shop`): `name_en` is read; a 41-char or blank-after-trim value is a load error; absent is fine.
    - `TestDeckNameENLoads` (`internal/cards`): the same rules for decks.
    - `TestShippedNamesEN` (`internal/cards/names_en_test.go`, loads `data/packs` + `data/decks`): every one of the 2 packs and 13 decks has a non-empty `name_en`.
    - `TestPacksServeNameEN` / `TestDecksServeNameEN`: `GET /api/packs` and `GET /api/decks` carry `name_en` beside the unchanged `name`; a `my:` deck has no `name_en` key.
    - `TestNameENStaysOutOfAgent` (`name_en_scope_test.go`, a source scan): no non-test `.go` file under `internal/agent`, `internal/mcpserver`, `internal/match`, `internal/chat` contains `NameEN`.
    - `TestAgentTextUnchanged` passes with the golden untouched.
  - UI:
    - `localize.test.ts` `"localName picks name_en in en and falls back to name"`: covers `vi`, `en` with `name_en`, and `en` without it.
    - Story `Pages/ShopPage` `English` (Task 5) now expects the pack's English name; `Duel/StartScreen` `English` (Task 4) expects a shipped deck's English name and an account deck's own name.
- [ ] **Step 2: Run** `go test ./internal/shop ./internal/cards ./internal/server -run 'NameEN|ServeNameEN'` and `npx vitest run --project unit src/utils/localize.test.ts`. Expect FAIL.
- [ ] **Step 3: Implement.** The YAML `name_en` goes right under `name:`.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race`, `gofmt -l internal cmd`, `npx tsc -b && npx eslint .`, `npx vitest run --project unit`, `npx vitest run --project storybook` (kill 6006/6007). Expect PASS.
- [ ] **Step 5: Commit**
  ```bash
  git add internal/shop/shop.go internal/shop/shop_test.go internal/cards/cards.go internal/cards/names_en_test.go internal/server/packs.go internal/server/server.go internal/server/packs_test.go internal/server/server_test.go internal/server/name_en_scope_test.go data/packs/bas_booster.yaml data/packs/myt_booster.yaml data/decks/*.yaml ui/src/types/pack.ts ui/src/types/deck.ts ui/src/utils/localize.ts ui/src/utils/localize.test.ts ui/src/components/duel/StartScreen.tsx ui/src/components/duel/StartScreen.stories.tsx ui/src/components/shop/PackShelf.tsx ui/src/components/shop/PackDetailDialog.tsx ui/src/components/shop/PackOpening.tsx ui/src/components/shop/TornPack.tsx ui/src/pages/ShopPage.tsx ui/src/pages/ShopPage.stories.tsx ui/src/fixtures/packs.ts
  git commit -m "feat: English names for packs and shipped decks (WEB-026)"
  ```
  (`data/decks/*.yaml` is a glob of tracked files only: check `git status --short data/decks` shows exactly the 13 first.)

### Task 7: Records and the full gate

**Files:**
- Modify:
  - `TODO.md`: the `WEB-026` row and entry say what is left (PR 2's scope from the spec, the `⚠️` DeckEditor line removed as fixed); add a `WEB-032` row after `WEB-028` and a `- [ ] WEB-032` entry under Not done: **HowToPlay is Vietnamese only**, raised 2026-12-09 out of `WEB-026`, the open question is the source format (one Markdown per language, or keys), with `→ ui/src/components/help/*`, `docs/HowToPlay.md`.
  - `docs/decisions.md`: a `## WEB-026` section with a **progress note**, "PR 1 shipped …, item open". It records the owner decisions 1–7 in one line each, the pinned i18next / react-i18next versions, the store's version 2, the 33 codes (pointing at `TestErrorCodesStable`), `name_en` (optional in loaders, required of shipped data by `TestShippedNamesEN`), the PR 2 Sacrifice golden approval (one line, PR 2 only), and the guards (test and story names).
  - `docs/ui-keys.md`: a `## UI language` section: `uiLang` vs the card languages; the `ui/src/i18n` layout; a new string adds a `vi` and an `en` key in the same change; error bodies `{error, code, params}` and render-time `errorText`; `uiLangStory` for stories; `name_en` for packs and shipped decks (`localName`); what stays Vietnamese until PR 2 and `WEB-032`.
  - `CLAUDE.md`: one gotcha line: "UI text lives in `ui/src/i18n` (`vi.ts` source, `en.ts` twin, `resources.test.ts` guard); server error bodies carry `code` (`internal/server/errors.go`)".

- [ ] **Step 1:** Write the records. Run the TODO audit → 0 errors.
- [ ] **Step 2: Run every gate** in Global Constraints, in order. Run `make build` last. Then `git status --short` shows no `??` outside the plan's files and no `agent/lessons*` change.
- [ ] **Step 3: Commit**
  ```bash
  git add TODO.md docs/decisions.md docs/ui-keys.md CLAUDE.md
  git commit -m "docs: English UI PR 1 progress, WEB-032 opened (WEB-026)"
  ```
