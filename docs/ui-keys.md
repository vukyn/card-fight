# UI serving, card data and keyboard

The UI never evaluates rules: it only offers `legal` actions. Rules text lives in `docs/HowToPlay.md` and `HowToPlayDialog`: a rule change edits both.

## Serving

- **SPA fallback** (`spaHandler`, `internal/server/server.go`): a path that is a file in the UI FS is served. Any other path except `/api/`, `/ws/`, `/mcp/`, `/cards/` gets `index.html`. Those four prefixes answer a JSON 404 when unmatched, never the app shell. All of it sits inside `hostAllowList`. Server tests inject a fake UI through `Config.UI` (`fstest.MapFS`).
- **`GET /api/cards`** lists each card with:
  - `type`, always: `monster` (monster or token), `spell` (Lá Phép, with `spell` = its kind), `trap` (Lá Bẫy);
  - `effects` (`[{trigger, text}]`, only a card with an effect);
  - `text` (an equip / environment spell's rules, its only ones; omitted when empty);
  - `printings[{style, image?, focus_y?}]` (`image` is a URL);
  - `script` (the `effects.script` file name, only a card with an effect);
  - `art_record` (true when `data/cards/art/<id>.md` is a regular file, tokens included; `Config.ArtDir`);
  - `limit` (copies a deck may hold, only for a card `data/limits.yaml` lowers, 0 = banned; `Config.Limits`; the deck builder reads it);
  - `name_vi`.
- **Card images.** `GET /cards/img/{file}` serves from `data/cards/images/`. A printing's `image:` must be a **bare file name** (no `/`, `\`, `..`) with extension `.png/.jpg/.jpeg/.webp`, opened through `os.Root`. A missing file only logs a warning at startup; the UI falls back to the art-less card. Answered with `Cache-Control: no-cache` (a revisit revalidates with a 304). In the UI, `CardArt` loads art lazily (`loading="lazy"`, `decoding="async"`); a face that must show its art the moment it appears (a pack reveal, a flying card, the reveal overlay) passes `eager` (`WEB-029`).
- **Art thumbnails** (`WEB-030`). Every file in `data/cards/images/` has a committed 256 px wide WebP thumbnail with the same stem in `data/cards/images/thumbs/` (`cards.ThumbName`: `<stem>.webp`), built by `make thumbs` (`cmd/thumbs`, `cwebp -q 75 -m 6 -resize 256 0`; builds missing or stale ones, removes orphans; needs `cwebp` on PATH). `TestEveryArtHasThumb` fails on a missing or orphan thumbnail (it never checks mtimes: a checkout resets them). `GET /cards/img/thumbs/{file}` serves them under the same rules as the full art (bare `.webp` name, `os.Root` opened through the images root, same headers); a missing one is a 404. The UI derives the URL (`thumbUrl`: `/cards/img/<stem>.<ext>` -> `/cards/img/thumbs/<stem>.webp`; `/api/cards` is unchanged). `CardFace` shows the thumbnail at `board` and `hand` size (the pack reveal flip and the reveal overlay included) and the full art at `detail` size; pack covers show the full art; the pack shelf's fanned cards and the decision dialog's option icons use `ThumbImage`. A thumbnail that fails to load falls back to the full art, then to the pattern.
- **Art focus.** A printing may set `focus_y: 0-100` (vertical %, from the top; out of range stops the load; `cards.Printing.FocusY`, `*int` so 0 is kept), served as `printings[].focus_y` (omitted when unset). `CardArt` crops with `object-fit: cover` at `object-position: 50% <focus_y>%`. Unset = `DEFAULT_FOCUS_Y`: 20 for the framed windows (normal, foil, colorless, manga), which are wider than the portrait art, so a head stays in; 50 for full art. Set it only for an art the default still cuts (Squire: 10 on normal + foil). `cardArt()` and the catalog / deck builder pass it to `CardFace` as `focusY`.
- **Script and art routes** (`WEB-014`): `GET /api/cards/{id}/script` and `GET /api/cards/{id}/art` return the card's Lua file (`Config.EffectsDir`) and art record as `text/plain; charset=utf-8`. The file name comes from loaded card data, never from the request; opened through `os.Root`; 256 KiB cap. Any miss (unknown id, no script, no record, a token's script) is a JSON 404. Session-gated like every `/api/` route.

## Card data rules

- **Tokens** are declared in a card file's top-level `tokens:` list: `id` ending in `_token`, `name`, `atk`, `def`, `printings` with `normal` first; no `no` / `rarity` / `effect`; strict decoding. Token ids are unique across cards and tokens. A token is never in the pool, a deck or a pack (a deck line naming one is a load error). `GET /api/cards` lists tokens as `{id, name, atk, def, type: "monster", token: true, printings}`, with no `series`, `no` or `rarity`.
- **Names are English** (owner decision). Every card and token `name` is ASCII English. Its Vietnamese name is `name_vi` beside it, every word capitalised (`Hiệp Sĩ Bóng Tối`; the shipped-data test checks it).
  - The loader requires `name_vi` for every card and token: missing or blank is `name_vi is required`; 1-30 characters (`checkNameVI`).
  - `name_vi` is **display only**: it lives in `CardMeta` / `Token`, never in `engine.Card`, so no match view, MCP result or prompt carries it. `GET /api/cards` serves it; the `#cards` detail shows it under the English name (`CatalogDetail`, `data-name-vi`).
  - Name matching (Hiện diện, `sacrifice_match`, `count_own_field`, `hand_cards`) reads `name`.
- **Bilingual card data.** Every new card ships `name_vi` and a `text_en` beside every `text` (each `effects.list` entry and a field spell's `text:`). A text names other cards and tokens only through `{card:<id>}`, never literally (faction words and partial names such as "King, Queen" stay words).
  - The loader (`internal/cards/i18n.go`) refuses: a `text` without `text_en` (`text_en is required`); a blank `text_en`; a `text_en` that opens with an English keyword label + ":" (set `trigger`); a field spell's `text_en` over 200 runes; a placeholder naming no card or token of any file of the directory.
  - The engine copies (`Effect.Text`, `Card.Text`) are English: `text_en` with each `{card:id}` resolved to the English `name` (`AGT-016`). `CardMeta.Loc` keeps both languages raw.
  - English terms come from `data/cards/GLOSSARY.md` (keyword, faction and counter labels), written exactly and case-matched, because the UI highlights in-text terms by exact label.
- **Draw label** (`EFX-086`). An `effects.list` line by which its activator draws or searches a card from their deck to their hand carries `draws: true` (a line that only makes the opponent draw does not) (rules and the test that keeps it honest in `docs/lua-api.md`, Card-data rules). It is engine-only: `GET /api/cards`, views, MCP results and the agent text never carry it, so the UI shows nothing for it; a new card that draws or searches must set it (or, when only the opponent draws, be listed in `drawsLabelExceptions` with the reason), or `TestShippedDrawsLabelsMatchScripts` fails.
- **Agent-text golden.** The golden `internal/cards/testdata/agent_text.golden.json` (`TestAgentTextUnchanged`) pins the English the agent reads; regenerate it only with the owner's approval, since a failure means the data changed the agent's text.
- **Art records.** Every art file has its prompt recorded in `data/cards/art/<card_id>.md` (rules in `data/cards/art/README.md`): add or update that entry in the same commit as the image. Then run `make thumbs` and commit the thumbnail with them.

## Vite dev

- `make web` binds 127.0.0.1 and proxies only `/api`, `/ws` and `/cards` to 127.0.0.1:8080 (port only overridable via `CARDFIGHT_PORT`, never the host) — never `/mcp`, which only the agent's per-match token guards and which relies on loopback. `/ws` must not set `changeOrigin` (the server checks Origin host == Host).

## Keyboard: duel table

- Playable without a mouse: arrows move a cursor over the hand, fields and HP box; Enter plays the highlighted legal action; Esc cancels. Fields are fixed slots (`null` = empty); no cursor stop is an empty slot, except in the summon slot step.
- **Summon: slot first, then stance** (`WEB-023`). A hand card's menu has one `Summon` entry (`summonEntryLabel`).
  - One empty slot: straight to the stance pick. More: the cursor jumps to the first empty slot; `←`/`→` walk only the empty slots (the `field_idx` of that card's legal summons); Enter opens the **stance pick** (the menu again, mode `menu.pick`, rows `Tấn công` / `Phòng thủ`, `stancePick`); Enter on a row summons. Mouse: click a lit empty slot, then a row.
  - Esc in the stance pick goes back to the slot step (several slots), else to the sacrifice step or the menu. Esc in the slot step returns to the menu.
  - A sacrifice cost adds a **sacrifice step** before the slot: choose N monsters with `←`/`→` + Enter to toggle (a click toggles a candidate). Esc there goes back to the menu. Esc in the slot step then goes back to the sacrifice step with the choice kept. One legal slot goes straight to the stance pick.
- **Keys:**
  - `V` view mode: the cursor reaches every visible card, yours and Claude's, on any turn; Enter does nothing; Esc/V go back.
  - `B` enter battle, `E` end battle, `T` end turn.
  - `L` open/close the log; inert while the settings hide the log, and the `PlayerStrip` `L` hint goes.
  - `G` graveyard viewer (yours; a click on either pile opens that one, the opponent's read-only): arrows move; Enter activates a lit `Dưới mộ` card (once per `legal`, a held Enter never repeats); Esc closes and returns the keyboard to the table. `duelKeysEnabled` keeps the duel keys off while it is open.
  - `H` rules guide (`HowToPlayDialog`; also `Cách chơi` on the start screen and in the side panel's action row).
  - `S` settings (`SettingsDialog` around `SettingsForm`; also `Cài đặt` in the side panel's action row): card languages, panel show/hide, agent view; `useSettings` in `DuelPage`. `duelKeysEnabled` takes `settingsOpen`, so no duel key acts while it is open. Esc closes it; focus returns to `data-duel-root`. A hidden block (`DuelTable` `panels` -> `SidePanel`) is not rendered at all; the card detail always is; the action row `Cách chơi` / `Ván mới` / `Cài đặt` sits outside every hideable block.
  - `Q` concede (`RUL-023`; also `Đầu hàng` in the side panel's action row, shown only while `view.can_concede`): a `ConfirmDialog` "Đầu hàng?" with focus on Huỷ, so a stray Enter cancels; confirming sends `concede`. `confirmOpen` covers it, so no duel key acts while it is open; with no `can_concede`, `Q` does nothing.
  - Space skips the replay of Claude's moves.
  - `C` focuses the chat input (without typing a "c"; nothing while the chat is locked or hidden by the settings). In the chat, Enter sends and Esc returns focus to `data-duel-root`. `shortcutShown` in `useDuelKeys` is the one rule for `L` / `C`.
- **Spell and environment zones** (`RUL-011`) are cursor stops only when nothing is legal and in `V` mode (the rule for Claude's monsters). Exception: your own environment is also a stop while `activate:env` is legal (`isEnvActivation`, menu entry `Kích hoạt`).
- **Equip:** an equip's casts collapse into one `Dùng` entry in the hand menu, then an **equip target step** like the slot step: `←`/`→` over legal target monsters, Enter casts, Esc returns to the menu; one target casts at once. An equip with `equip.opponent` (`EFX-068`, Golden Headband) walks the opponent's row instead (cursor mode `row`).
- `useDuelKeys` ignores typing in form fields (no duel key acts while you type in the chat), and is disabled during dialogs and in the log, so those keep Enter/Space.
- **Decision dialog** (`EFX-002`, `DecisionDialog`): opens when `view.decision.decider` is you **and** the replay is idle (so Claude's move that destroyed your card shows first). Arrows move between option buttons; Enter picks (sends that option's legal `choose:<id>`, once). Esc and a click outside do nothing; declining is the explicit `Bỏ qua` option. `duelKeysEnabled` keeps the duel keys off while it is open. When Claude decides, the table hint reads `Claude đang quyết định hiệu ứng <tên lá>…`.
- **Keyword tooltip** (`EFX-003`, `EffectText`): a keyword (`Bị phá:`, `Xuống mộ:`) is coloured bold text, no fill, inline in one " · "-separated `RulesText` paragraph (tokens `keyword.<id>.text` on light faces, `.textOnDark` on dark). It explains itself on hover only, is never focusable, takes no focus; any keydown closes it without handling the key, so `T`, `B`, `E` and the arrows still act.
- **Chat lock.** While the server's `chat_status` says off, busy (Claude typing) or no replies left, the send button is disabled and the input is `readOnly` + `aria-disabled`, never `disabled`: a disabled input drops focus to `body`, and the table would then play the letters typed for the chat.

## Keyboard: catalog

- `#cards`, `CardsPage` + `useCatalogKeys`; `Tra cứu bài` on the start screen.
- `/` focuses the search (nothing when focus is already in a form field). `←`/`→` move over the grid (`CATALOG_COLUMNS` = 6); `↑`/`↓` move by a row (clamped to the last card). Enter opens the highlighted card's detail (a click does both).
- `S` / `P` (detail open, not in a form field) open the card's Lua script / art prompt record in `SourceDialog`. The script name and `Có ghi chép prompt` in the detail are the same buttons.
  - A script is one Lua box highlighted by `highlight.js` core + Lua only (`highlightCode`, `ui/src/utils/highlight.ts`).
  - A record is Markdown through `react-markdown` + `remark-gfm`, raw HTML not rendered; an unclosed fence runs to the end, as CommonMark says (`WEB-018`).
  - Every code box has a small copy icon (`LuCopy` → `LuCheck`, `aria-label` `Sao chép` / `Đã chép`), hidden without `navigator.clipboard`.
- Esc steps back one level: in a form field it blurs, else an open detail closes, else it leaves to the start screen. While `SourceDialog` is open, Esc closes only it and every catalog key stands down (`sourceOpen`).
- A filter change re-clamps the cursor; the detail follows it (closed when nothing matches). The grid is `sortCatalog(filterCatalog(...))`; the count is over all cards, tokens included.
- `Series` select (before `Phe`): `Tất cả` plus each series of the listed cards by code (`catalogSeries`); a pick hides tokens, which have no series (`CRD-032`). Also in the deck builder.
- `Phe` select: `Tất cả`, each faction from `/api/factions` in order, then `Không phe (đánh thuê)` (value `none`, `FACTIONLESS`): only cards without a faction, the mercenaries any deck may run.
- `Sở hữu` select (`Tất cả` / `Đã có` / `Chưa có`, left column) filters by `GET /api/collection`. Tiles show `×N`; the detail shows `Đang có: N` / `Chưa có` per printing. When the collection fails to load, the select is disabled with the note `Không tải được bộ sưu tập` and no counts show.

## Shop

- **Screen** (`#shop`, `ShopPage`, `WEB-021`):
  - `PackShelf` shows the selected pack large, with up to four of its rarest cards with art fanned out behind it (`packShowcase`, `ui/src/utils/packShowcase.ts`); neighbours dimmed; arrows and one dot per pack. Below: only series, name, size, price, `Mở gói` / `Chi tiết`.
  - The odds (tables with a bar per row) and the card list live in `PackDetailDialog` (two tabs). A listed card the catalogue holds shows its face on hover or keyboard focus (`HoverCard`, `data-card-preview`).
  - A balance below the price disables `Mở gói`; no shortfall line (owner decision).
  - Pack art is full bleed; `PackWrapper` draws the wrapper (crimped zigzag top and bottom with ridged seal strips, darker sides, a sheen) on the shelf and in `TornPack`. The selected pack's gold glow is a `drop-shadow`, so it follows the zigzag.
  - The selected pack keeps its full size (`PACK_W`: 18rem, at most 70vw; neighbours 9rem) with rounded corners. On a short window the page scrolls (`↑`/`↓`) rather than shrink it.
- **Coming-soon packs** (`CRD-006`): pack YAML `coming_soon: true` puts the pack on the shelf with a "Sắp ra mắt" badge (`ComingSoonBadge`, `data-coming-soon`); `Mở gói` and Enter are off whatever the balance; `POST /api/packs/{id}/open` answers 409 `Gói sắp ra mắt` (`shop.ErrComingSoon`, nothing charged). Its series may have no card yet: `cards.LoadSeries` reads every card file's `series:` header and `shop.LoadPacks(dir, meta, series...)` takes them. The first one was `MYT` "Miền Cổ Tích" and `myt_booster` (factions and cards `CRD-010`..`CRD-013`); `CRD-014` put it on sale (art `pack_myt_booster.webp`, same tables and price as BAS), so no shipped pack is coming soon today. The path stays for future packs (story `ShopPage` `ComingSoon`).
- **MYT waves:**
  - Lạc Hồng wave (`CRD-015`): `data/cards/myt.yaml`, nos 1-5, faction `lac_hong`; tokens `egg_sac_token`, `lac_viet_child_token`, `pearl_token` declared ahead of their sources.
  - Tây Du wave (`CRD-016`): `data/cards/myt.yaml`, nos 11-29 (+3 tokens), faction `tay_du`. Environments with an effect also show their ATK line (`envBonusLine`).
- **Shop keyboard** (`PackOpening` + `usePackKeys`):
  - `←`/`→` change the pack from anywhere on the page, wrapping.
  - Enter opens the selected pack unless focus is on a button or link (which keeps its own click), and never while the balance is short.
  - `↑`/`↓` and PageUp/PageDown scroll the page, or the details body while open (focus on a tab never blocks it).
  - `I` opens the details; `I` or Esc closes them; `←`/`→` switch their tabs. Esc leaves the shop.
  - A held Enter, `I` or Esc never repeats; typing in a field acts on nothing; Tab still walks every button.
- **Opening:**
  - Enter tears the pack (click or a 40px drag too).
  - Space flips the next face-down card. `←`/`→` move the cursor; Enter flips it (or the next face-down card when the highlighted one is already face up). `A` (or `Lật hết`) flips the rest.
  - Overview (grid of `OVERVIEW_COLUMNS` = 3): the detail panel always shows the highlighted card, hidden until the grid has settled and the last flip's reveal (legendary beat included) has played (`revealMs` in `motion.ts`, `LegendaryFlip`). `←`/`→` step through cards; `↑`/`↓` change row (`moveRow`; down onto a shorter row lands on the last card); a click moves the cursor.
  - Enter is `Mở tiếp`, ignored until that same moment, so Enter mashed through the last flips never skips the overview.
  - Esc returns to the shop (also from the unopened pack and the error).
  - The steps are a pure reducer (`utils/packOpening.ts`): an event that does not fit the step changes nothing, so a held Enter posts `POST /api/packs/{id}/open` once.
  - Buttons sit in a `data-native-keys` bar and keep their own Enter/Space.
  - Every animation is a theme keyframe; under reduced motion each becomes `fadeIn`.

## Keyboard: deck builder

- `#decks`, `DecksPage` + `DeckEditor` + `useDeckEditorKeys`; `Bộ deck` on the start screen.
- **List:** native Tab/Enter on `Tạo deck` / `Sửa` / `Xoá` (confirm `Xoá deck "<tên>"?`); Esc leaves to the start screen.
- **Editor zones:** the grid (`EDITOR_COLUMNS` = 4) or the deck column. Tab / Shift+Tab switch zones only on the page itself, a grid tile or a deck line. On a button, link, form field or `data-native-keys` region (`keepsNativeKeys`), Tab moves focus natively, so every button stays reachable (`/` and `N` are ways into the tab order).
- **Grid:** arrows move; Enter (or a click on a tile) adds one copy of the highlighted card in the printing chosen in the detail; `[` / `]` change that printing (default: the first owned printing, else the card's first).
- **Deck column:** `↑`/`↓` select a line; Enter adds one copy; `Backspace`/`Delete` remove one.
- **Anywhere:** `/` search; `N` the name field; `Ctrl+S` / `⌘S` save (also from inside a field; the browser's save dialog never opens); Esc blurs a field, else leaves (`Bỏ thay đổi chưa lưu?` when dirty). A held key never repeats an add/remove.
- `+` and Enter are disabled at the copy limit or the owned count (`ui/src/utils/deckRules.ts`). It mirrors the server's rule order only for that and the live message: the copy limit is each card's `limit` from `GET /api/cards` (`catalogLimit`), else 3. The server stays the authority; its 400 shows on save.
- `Lưu` is enabled only when the deck is legal and the name is 1–40 characters.
- **Drafts:** unsaved changes live in `localStorage` under `cf:deck-draft:<username>:<id|new>` (every access in try/catch), restored on open with a notice and `Bỏ bản nháp`, cleared on save, on a confirmed leave, and when that deck is deleted.

## UI language

- **`uiLang`** (`vi` | `en`, default `vi`) is the interface language, separate from `cardNameLang` and `cardTextLang`: an English UI can show Vietnamese cards and the other way round. It lives in `cardfight.settings` (version 2), first row of the settings page and the in-match dialog (`S`).
- **Layout:** `ui/src/i18n/index.ts` (i18next setup), `vi.ts` (source), `en.ts` (typed twin), `resources.test.ts` (parity guard). A new string adds a `vi` and an `en` key in the same change; `vi` text stays what the UI said before.
- **Errors:** server bodies are `{error, code, params?}`. The UI keeps the object and translates at render with `errorText`; an unknown code falls back to `error`. Five codes are client-only (no server twin): `pack_empty`, `pack_malformed`, `pack_open_timeout`, `deck_full` (the live deck check) and `unknown` (a `DeckProblem` with no text).
- **Stories:** call `uiLangStory("en")` (`ui/src/fixtures/uiLang.ts`) for an English story; it restores the default after.
- **`name_en`:** packs and shipped decks carry `name_en` beside `name`; `localName(item, lang)` (`ui/src/utils/localize.ts`) picks it when `uiLang` is `en`. Account decks have one name.
- **Still Vietnamese:** HowToPlay (`WEB-032`), series names, chat replies and the WebSocket error frames.
- **Which setting a text follows:** chrome (sentences, labels, aria labels, hints, pills, notes, log sentences, dialog titles, countdowns) → `uiLang`; card text and served terms (rules lines and cost connectives, effect lines, option labels, keyword / faction / tag / counter / condition labels) → `cardTextLang`; card names → `cardNameLang`. A served term inside a chrome sentence comes from the localized catalogue, never re-typed in `en.ts`.
- **Log sentences:** English lines are past tense, one key per sentence for both seats (two whole-sentence keys `…Mine` / `…Claude` when the wording differs). `{{who}}`, `{{card}}` ... are slots filled with styled segments by `fill` / `slot` (`ui/src/utils/segments.ts`); never glue fragments in code.
- **`agentText(text, t)`** (`ui/src/utils/agentText.ts`) renders the server's two Vietnamese marks, `match.HiddenMark` and `match.OpeningSealText`, in the interface language. Display only, never on the chat.
- **Guard:** a new Vietnamese literal outside `ui/src/i18n` fails `strayVietnamese.test.ts`; a deliberate one goes in its `STRAY_ALLOWED` with the reason.
