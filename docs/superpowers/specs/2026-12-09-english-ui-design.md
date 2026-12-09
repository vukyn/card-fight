# A full English UI: `uiLang`, i18next and server error codes (WEB-026)

Owner decisions 2026-12-09 (final), plus two answers the same day: the Sacrifice explanation is reworded in PR 2
with a one-line golden regeneration (approved for that change only), and packs and shipped decks get `name_en`
in PR 1. Two PRs: PR 1 builds the machinery and translates the chrome and every page
except the duel table. PR 2 translates the duel table. `WEB-026` closes after PR 2. HowToPlay moves to a new item,
`WEB-032`.

## Why

`WEB-025` made card names and card text follow a language setting. Everything else stays Vietnamese: the pages,
the dialogs, the log, the type line, the pills, the cost-line connectives and the server's error messages. A
player who reads only English can read the cards but cannot use the app. This item makes the rest of the UI
follow its own language setting.

## Goals

### The setting: `uiLang`

- `Settings` gains `uiLang: Lang` (`"vi" | "en"`), **default `vi`**. It is separate from `cardNameLang` and
  `cardTextLang`: a player can read an English UI with Vietnamese cards, or the other way round.
- Same store, `cardfight.settings` (`ui/src/utils/settingsStorage.ts`). `version` goes from `1` to `2`. The store
  already reads per field with a default for each, so the migration is that rule applied once more: a version-1
  object reads with `uiLang: "vi"` and keeps every other field; `readSettings` always returns version 2;
  `writeSettings` writes version 2. The legacy `cardfight.agentView` fallback stays.
- `mergeSettings` handles `uiLang` like the other language keys (same object back on a no-op patch).
- Shown on the settings page (`#settings`) and in the in-match dialog (`S`). It is the first row of the language
  group, labelled in both languages (`Ngôn ngữ giao diện · Interface language`), so a player who switched by
  mistake can find the way back.

### The library: `i18next` + `react-i18next`

- New dependencies in `ui/package.json`, **pinned exactly** (`npm install --save-exact`), with a
  `react-i18next` whose `peerDependencies` accept `react ^19`. The builder records the two versions in the
  `WEB-026` progress note.
- **Layout** (`docs/frontend-structure.md` has no folder for this; that file is byte-identical across seven
  repos, so it is not edited, and the layout is recorded in `docs/ui-keys.md` instead):

  ```
  ui/src/i18n/
    index.ts          the i18next instance, setUiLanguage, errorText, re-exports; barrel
    vi.ts             export const vi = { ... } as const   (the source text)
    en.ts             export const en: Messages = { ... }  (Messages = same shape as vi, string leaves)
    errors.ts         ApiError text, DeckProblem text, SERVER_ERROR_CODES
    resources.test.ts key parity, placeholders, plurals, every server code has a text
  ```

- One namespace (`translation`), keys grouped by screen: `common`, `auth`, `start`, `catalog`, `decks`, `shop`,
  `settings`, `cards` (type line, rarity, printing, tag line), `errors`. PR 2 adds `duel`, `log`, `rules`,
  `pills`.
- **Vietnamese stays the source text.** `vi.ts` holds today's strings word for word, so every existing test and
  story still finds the text it looks for (default `vi`).
- The instance is created at module load with both resource bundles inline, `initAsync: false` (no backend, no
  suspense), `lng` from `readSettings().uiLang`, `fallbackLng: "vi"`, `interpolation.escapeValue: false` (React
  escapes). `ui/src/main.tsx` and `.storybook/preview.tsx` import `@/i18n` before anything renders.
- **The language follows `uiLang`.** `useSettings`' `applySettings` calls `setUiLanguage(next.uiLang)` when it
  changes, so a switch from the settings page, the dialog or `updateSettings` (stories, tests) changes the
  language at once. `setUiLanguage` also sets `document.documentElement.lang` (`index.html` starts at `vi`).
- **Text outside React** (label helpers in `ui/src/utils`) reads `i18n.t` at call time. A component that shows
  such text calls `useTranslation()` (which re-renders it on a language change). A `useMemo` / `useCallback` that
  produces text lists `i18n.language` in its dependencies.
- Plurals: Vietnamese has one plural form, so `vi` keys carry `_other` only and `en` keys `_one` + `_other`
  (i18next's `count`).
- **Tests in either language.** Unit tests switch with `i18n.changeLanguage("en")` and reset in `afterEach`.
  Stories switch with a fixture, `uiLangStory("en")` (`ui/src/fixtures/uiLang.ts`), which returns a
  `beforeEach` that sets `uiLang` and restores `vi` on cleanup.
- **Guard test** `resources.test.ts`: `vi` and `en` have the same key set once plural suffixes are folded; every
  `vi` `_other` has an `en` `_one` and `_other`; the `{{placeholders}}` of each key are the same set in both
  languages; no value is empty; every code in `SERVER_ERROR_CODES` has an `errors.<code>` text in both.
- TypeScript: `en` is typed `Messages`, built from `typeof vi`, so a missing key fails `tsc` as well as the test.
  Typed `t()` keys (`CustomTypeOptions` in an `i18next.d.ts`) are tried. If they trip `TS2589` (excessive depth),
  they are dropped and the test is the guard.

### Server errors carry a code

- Every JSON error body becomes `{"error": <unchanged text>, "code": <stable code>, "params"?: {...}}`. `error`
  is byte-identical to today, so any existing client and test keeps working. One helper writes it
  (`writeError` / `writeErrorParams`, `internal/server/errors.go`). No `writeJSON(... {"error": ...})` call is
  left (a source-scan test).
- `cards.DeckError` gains `Code string` and `Params map[string]any` beside `Msg`. `Msg` is unchanged (the loader's
  startup errors and the logs still read it). Params name a card by **id** (`card`) and a printing by **style**
  (`printing`), never by display name. The UI resolves both in the player's languages: the card name through
  the catalogue and `cardNameLang`, the printing through `cards.printing.<style>`.
- The UI translates by `code` and falls back to `error` when it has no text for the code. An `ApiError`
  (`status`, `code?`, `params?`, `message` = the server's `error`) is thrown by the `ui/src/apis` helpers, and the
  text is made **at render** (`errorText(error, nameOf?)`), so a language switch also changes an error already on
  screen. A page keeps the error object in state, not its message.
- The client's own deck checks (`ui/src/utils/deckRules.ts`) return a `DeckProblem {code, params}` with the same
  codes, so the editor's live warning and the server's refusal read the same in both languages. One code is
  client-only: `deck_full` ("Deck đã đủ N lá").
- Go tests pin every code and its Vietnamese text, and each family's body shape on a real route.

#### Error code inventory (33)

Inventoried 2026-12-09 from `internal/server/{auth,decks,packs,server,cards}.go`, `internal/cards/deck.go` and
`internal/decks/decks.go`. Vietnamese today: 22. English protocol text today, coded too so the UI never shows
them raw: 11.

| code | status | `error` today | where |
| --- | --- | --- | --- |
| `not_logged_in` | 401 | Chưa đăng nhập | `requireSession`, `/api/auth/me`, decks, packs, collection handlers |
| `bad_credentials` | 401 | Sai tên đăng nhập hoặc mật khẩu | login |
| `username_taken` | 409 | Tên đăng nhập đã có người dùng | register |
| `invalid_username` | 400 | Tên đăng nhập 3–20 ký tự: chữ thường, số, _ | register |
| `invalid_password` | 400 | Mật khẩu 8–72 ký tự | register |
| `server_error` | 500 | lỗi máy chủ | auth, decks, resolve deck |
| `bad_content_type` | 415 | content-type must be application/json | every guarded POST/PUT |
| `body_too_large` | 413 | body too large | same |
| `bad_json` | 400 | bad json | same |
| `not_found` | 404 | not found | card source, unknown `/api/` path |
| `deck_not_found` | 404 | Không tìm thấy deck | `writeDeckError` |
| `deck_name_taken` | 409 | Tên deck đã có | `writeDeckError` |
| `deck_bad_name` | 400 | Tên deck 1–40 ký tự | `writeDeckError` |
| `too_many_cards` | 400 | too many cards | deck body line cap |
| `deck_unknown_card` | 400 | Lá không tồn tại: %s | `BuildDeck`; params `card` |
| `deck_bad_count` | 400 | %s: số lượng phải ≥ 1 | `BuildDeck`; `card` |
| `deck_no_printing` | 400 | %s không có bản in %s | `BuildDeck`; `card`, `printing` |
| `deck_too_small` | 400 | Deck cần ít nhất %d lá (đang có %d) | `BuildDeck`; `min`, `count` |
| `deck_too_large` | 400 | Deck tối đa %d lá (đang có %d) | `BuildDeck`; `max`, `count` |
| `deck_banned` | 400 | %s bị cấm | `BuildDeck`; `card` |
| `deck_over_limit` | 400 | %s: tối đa %d bản | `BuildDeck`; `card`, `limit` |
| `deck_not_owned` | 400 | %s (%s): bạn chỉ có %d bản | `decks` ownership; `card`, `printing`, `have` |
| `unknown_pack` | 404 | unknown pack | pack open |
| `pack_coming_soon` | 409 | Gói sắp ra mắt | pack open |
| `insufficient_funds` | 402 | Không đủ tiền để mở gói | pack open (`COL-004`) |
| `pack_save_failed` | 500 | không lưu được gói | pack open |
| `pack_open_failed` | 500 | (the roll error's text) | pack open |
| `collection_read_failed` | 500 | không đọc được bộ sưu tập | `GET /api/collection` |
| `unknown_deck` | 400 | unknown deck | match create, either seat |
| `match_running` | 409 | a match is already running | `takeForced` |
| `review_running` | 409 | review đang chạy | `takeForced` |
| `match_start_failed` | 400 / 500 | (the engine's or match's error text) | `engine.New`, `match.New` |
| `agent_start_failed` | 500 | start agent: … | `launcher.Start` |

The WebSocket `{"type":"error","message"}` frames (play, restart, chat) are English developer text, shown only
in the duel. They are not coded here. PR 2 decides whether the duel maps the chat sentinels.

### English names for packs and shipped decks (`name_en`)

- `data/packs/*.yaml` and `data/decks/*.yaml` gain `name_en` beside `name` (the Vietnamese name, unchanged).
- **Loader: optional, 1-40 characters once trimmed when present** (`shop` loader for packs; `deckYAML` in
  `internal/cards/cards.go` for decks). It is optional so test fixtures that write pack or deck YAML keep loading.
  **Every shipped file gets one anyway**, pinned by a shipped-data test (`TestShippedNamesEN`: each of the 2
  packs and 13 decks has a non-empty `name_en`).
- Carried as `shop.Pack.NameEN` and `cards.Deck.NameEN`. Served as `name_en` (omitted when empty) next to `name`
  by `GET /api/packs` and by `GET /api/decks` for shipped decks. Account decks (`my:<id>`) have one name, the
  player's, and no `name_en`.
- The UI picks `name_en` when `uiLang` is `en` and it is non-empty, otherwise `name` (`localName(item, lang)` in
  `ui/src/utils/localize.ts`): the start screen's deck pickers, the shop shelf, the details dialog, pack opening
  and the torn pack.
- **Never reaches the agent.** Today no deck or pack name reaches the agent's prompt, MCP results, lessons or
  `games.md`: they use deck **keys** (`LessonScopes`, `gameLine`) and card names. `NameEN` is read only by
  `internal/server`. A source-scan test fails if `internal/agent`, `internal/mcpserver`, `internal/match` or
  `internal/chat` reads `NameEN` of a deck or pack. `TestAgentTextUnchanged` stays green with the golden
  untouched in PR 1.
- Series names (`Thế giới Huyền ảo`, `Miền Cổ Tích`, in `data/cards/*.yaml` `series`) are not part of this
  answer and stay Vietnamese (non-goal).

### Language may change anywhere

- In a match (the `S` dialog) and with the deck editor open. Every PR 1 screen re-renders on a switch, with no
  reload and no lost state.
- **`DeckEditor`'s dirty snapshot is sorted by card id, then printing** (a pure `deckSnapshot(name, lines)` in
  `ui/src/utils/deckDraft.ts`), never by display name. A language switch therefore never marks a saved deck
  dirty. The displayed list keeps its name order (`sortLines`), re-sorted on a switch.

### English terms

English reuses what the agent already reads: keyword `label_en`, faction `label_en` and counter `label_en`
(served by `/api/keywords`, `/api/factions`, `/api/counters`; fixed in `data/cards/GLOSSARY.md`). The UI never
re-types those: the duel pills and rules lines take them from the served data (PR 2). Main UI terms:

| Vietnamese | English | source |
| --- | --- | --- |
| Quái | Monster | `type` values, `text_en` |
| Lá Phép / Phép | Spell | `text_en` |
| Lá Bẫy / Bẫy | Trap | `text_en` |
| Dùng ngay · Trang bị · Môi trường · Liên tục | Instant · Equip · Environment · Continuous | `spell` kinds (`docs/mechanics.md`) |
| Hiến tế | Sacrifice | keyword `label_en` |
| Hiện diện | Presence | keyword `label_en` |
| Triệu hồi thường | Normal Summon | keyword `label_en` |
| Triệu hồi ĐB | Special Summon | keyword `label_en` |
| Thu hồi | Recall | keyword `label_en` |
| Phe | Faction | `GLOSSARY.md` § Factions |
| Nhóm | Tag | `GLOSSARY.md` § Card tags |
| mộ | Graveyard | keyword `graveyard` / `from_graveyard` |
| sân | Field | keyword `on_field` |
| tay | Hand | keyword `from_hand` |
| lượt | Turn | keywords `turn_start`, `per_turn` |
| Chuẩn bị · Draw · Main 1 · Battle · Main 2 · End | Setup · Draw · Main 1 · Battle · Main 2 · End | `consts/phases.ts` (already English but `setup`) |
| chuỗi | Chain | `RUL-018` |
| Đầu hàng | Concede | `RUL-023` action `concede` |
| ván | Match | `match` everywhere in code |
| vàng | Gold | `COL-007` |
| gói | Pack | `data/packs` |
| bản in | Printing | `printings` |
| Thường · Hiếm · Sử thi · Huyền thoại | Common · Rare · Epic · Legendary | `rarity` ids |
| Thường · Foil · Tràn viền · Không màu · Manga | Normal · Foil · Full Art · Colorless · Manga | `printing` styles |
| Bộ sưu tập | Collection | |
| Cửa hàng | Shop | |
| Tra cứu bài | Card Catalog | |
| Bộ deck | Decks | |
| Cài đặt | Settings | |
| Cách chơi | How to Play | |
| Ván mới | New Match | |
| Đăng nhập · Đăng ký · Đăng xuất | Log in · Register · Log out | |

### PR 1: infrastructure, setting, error codes, chrome and pages

- **Server:** `internal/server/errors.go` (new), `auth.go`, `decks.go`, `packs.go`, `server.go`, `cards.go`;
  `internal/cards/deck.go` (`DeckError.Code`/`Params`); `internal/decks/decks.go` (`deck_not_owned`).
- **`name_en`:** `internal/shop/shop.go`, `internal/cards/cards.go` (`deckYAML`, `Deck.NameEN`),
  `internal/server/{packs,server}.go`, `data/packs/*.yaml` (2), `data/decks/*.yaml` (13), `ui/src/types/{pack,deck}.ts`,
  `ui/src/utils/localize.ts`.
- **Infrastructure:** `ui/package.json` + lock, `ui/vitest.config.ts` (add `i18next`, `react-i18next` to the
  storybook project's `optimizeDeps.include`), `ui/src/i18n/*`, `ui/src/fixtures/uiLang.ts`, `ui/src/main.tsx`,
  `ui/.storybook/preview.tsx`, `ui/src/utils/settingsStorage.ts`, `ui/src/hooks/useSettings.ts`,
  `ui/src/apis/{http,auth,decks,packs,matches}.ts`.
- **Shared card vocabulary** (catalog, decks and shop show it): `ui/src/utils/cardLabels.ts` (rarity,
  printing), the type/kind line in `ui/src/utils/spell.ts` (`SPELL_KIND_LABEL`, the `Lá Phép` / `Lá Bẫy` line),
  `ui/src/components/card/{RarityMark,TagLine,CardBack}.tsx`.
- **Pages and chrome:** `pages/{LoginPage,StartPage,CardsPage,DecksPage,ShopPage,SettingsPage}.tsx`;
  `components/duel/StartScreen.tsx` (start menu, deck pickers), `components/duel/ConfirmDialog.tsx` (default
  labels), the `PanelActions` toolbar in `components/duel/DuelTable.tsx` (`Đầu hàng`, `Cách chơi`, `Ván mới`,
  `Cài đặt`; nothing else in that file); `components/catalog/*`, `components/decks/*`, `components/shop/*`,
  `components/settings/*`; `utils/deckRules.ts` (`DeckProblem`), `utils/packOpening.ts` (its two error texts).
- **Stories:** at least one EN story per touched page (`Login`, `Start`, `Cards`, `Decks`, `Shop`, `Settings`),
  each asserting English text and one live switch; `DeckEditor` `LanguageSwitchStaysClean`.
- **Records:** the `WEB-026` progress note in `docs/decisions.md` (the item stays open), a `## UI language`
  section in `docs/ui-keys.md`, `TODO.md` (`WEB-026` entry narrowed to PR 2's scope, `WEB-032` opened), one
  `CLAUDE.md` gotcha line (UI text lives in `ui/src/i18n`, Vietnamese source + English twin, a new string adds
  both).

### PR 2: the duel table (spec only; its own plan later)

Every file below has Vietnamese literals today (counted 2026-12-09). Listed so nothing is lost:

- **Log sentences:** `ui/src/utils/describeEvent.ts` (85 lines) + its test; `utils/battleDestroy.ts`,
  `utils/negation.ts`, `utils/unitMods.ts` (one line each).
- **Rules lines and cost connectives:** `ui/src/utils/rulesLines.ts` (`Phe X`, `tên có "X"`,
  `Hiến tế (1 Phe Goblin)`, the presence parts) and `utils/equips.ts` (`presenceText`, the `Bị trói` lines). In
  English the cost line must read like the Sacrifice explanation's own example, `Sacrifice (1 Goblin faction)`
  and `Sacrifice (1 "X")`.
- **The Sacrifice keyword's `explain_en`** (`internal/cards/keywords.go`) is reworded to match the new English
  cost line. Owner decision 2026-12-09: regenerate the agent-text golden for **this change only**. The English
  cost line reads `Sacrifice (1 Goblin)` (faction), `Sacrifice (1 "X")` (exact name) and
  `Sacrifice (1 with "X" in its name)` (name part). The explanation's example becomes `for example Sacrifice
  (1 Goblin) or Sacrifice (1 "X")`. The edit goes into `data/cards/GLOSSARY.md` (§ Keyword explanations) first,
  then `keywords.go`, then `UPDATE_GOLDEN=1 go test ./internal/cards/ -run TestAgentTextUnchanged`. **The golden
  diff is exactly one line**, the `sacrifice` `explain` (checked with `git diff --stat` + `git diff -U0` in
  review). The Vietnamese `Explain` is unchanged. A `rulesLines` test pins the three English cost-line shapes,
  and a Go test pins that the example inside `ExplainEN` equals the faction shape.
- **Pills and chips:** `components/board/CounterPills.tsx` (counter pills take `label_en`; `Bị trói`, extra
  attacks), the `Chỉ Triệu hồi thường` chip, `utils/spell.ts` lock sentences, `utils/cardLabel.ts` (spoken card
  labels), `components/card/StatValue.tsx` (spoken bonus), `consts/counters.ts`, `consts/phases.ts` (`setup`).
- **Board:** `components/board/{FieldZone (notes), FieldRow, EnvZone, Hand, PhaseBar, PileZone, PlayerStrip,
  SpellRow, SpellZone, WaterLevel, ActionMenu}.tsx`.
- **Duel dialogs and chrome:** `components/duel/{DecisionDialog (titles), CoinToss, OpeningDialog,
  GraveyardDialog, ChainStrip, RevealOverlay}.tsx`, the rest of `DuelTable.tsx` (53 lines), `pages/DuelPage.tsx`;
  `utils/actionLabel.ts`.
- **Side panels:** `components/panel/{AgentPanel, ChatPanel, GameLog, CardDetail, SidePanel}.tsx`.
- `[lá ẩn]` is the server's mask inside agent text (`match.HiddenMark`). It stays Vietnamese on the wire. PR 2
  may show it as `[hidden card]` at render.
- Gates and records as PR 1. `WEB-026` closes with PR 2's record.

### `WEB-032`: HowToPlay in English (out of this item)

`HowToPlayDialog` (290 Vietnamese lines), `components/help/examples.ts` and `docs/HowToPlay.md` stay Vietnamese.
`WEB-029`..`WEB-031` belong to other in-flight branches, so the next free code is `WEB-032`. PR 1 opens it in
`TODO.md`. It needs its own decision on the source (one Markdown per language, or keys), because the dialog
repeats the doc.

## Non-goals

- Card data: names and text stay under `cardNameLang` / `cardTextLang` (`WEB-025`).
- Series names (`data/cards/*.yaml` `series.name`) and account deck names (the player's own text) stay as written.
  Pack and shipped deck names are in scope (`name_en`, PR 1).
- The agent: no agent-facing text changes, except the one approved PR 2 line (the Sacrifice `explain_en`
  example). `name_vi` and `name_en` never enter a view or the prompt.
- The banter chat (Vietnamese by design, `AGT-008`), the agent's reasons and panel text (the agent writes
  English already).
- A third language, or detecting the browser language.

## Constraints

- Agent text unchanged and golden untouched in PR 1. PR 2 regenerates the golden for the Sacrifice `explain_en`
  line only. `name_vi` never in a view; pack and deck `name_en` never in agent text.
- Dark-only theme; Chakra v3 syntax only (`docs/chakra-v3.md`).
- Track B (Storybook): stories render the real components; EN variants use `uiLangStory("en")`.
- Gates: `go test ./cmd/... ./internal/... -race` (never `./...`), `gofmt -l internal cmd`,
  `cd ui && npx tsc -b && npx eslint .` (exactly 2 known errors CardArt.tsx, ShopPage.tsx and 1 known warning
  GameLog.tsx; no new one; if ShopPage's error line is touched, the count stays ≤ 2), `npx vitest run --project
  unit`, `npx vitest run --project storybook` (then kill ports 6006/6007), `make build`, the TODO audit at 0
  errors.

## Approaches

- **i18next + react-i18next, Vietnamese source, typed `en` twin (chosen by the owner).** It does plurals and
  interpolation, re-renders on a language change, and can be reached from non-React helpers.
- A hand-written `t()` over two objects: rejected by the owner (plurals, interpolation and re-render would be
  rewritten).
- Translating server errors by matching the Vietnamese text: rejected. Texts carry card names and numbers, and a
  text edit would silently break the match. A code is stable.
- Translating errors when they are thrown: rejected. An error already on screen would keep the old language
  after a switch.

## Left to the builder

- Exact key names inside each group, and the English wording of each string (the glossary above fixes the terms).
- Whether `errorText` lives in `i18n/errors.ts` or `i18n/index.ts`.
- How each page's stories mock the error body (`{error, code, params}`) in its existing fetch mock.
