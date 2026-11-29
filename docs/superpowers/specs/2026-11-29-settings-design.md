# Settings: card language and duel panels — design

Date: 2026-11-29 · Status: approved by owner 2026-11-29

## Intent

A **Settings** screen for card-fight. Two reasons from the owner:

1. **A calmer duel table.** The right-hand column stacks five blocks (card detail, the agent's
   reason bubble, the agent panel, the chat, the game log). The owner wants to hide the ones
   they do not need so the table stops being visually noisy.
2. **Cards readable in English or Vietnamese.** Card names already exist in both languages
   (`name` = EN, `name_vi` = VI) but a match shows only the English name; effect text exists
   only in Vietnamese. The owner wants every card text translated to English, a per-player
   choice of language for **names** and for **text** separately, and a rule that every new card
   ships with both languages.

It is also the home for future settings, so its storage and layout must take new entries
without a redesign.

## Goals

- Settings reachable two ways: a page at `#settings` (from the start screen) and a dialog
  opened from inside a match. Both render the **same** settings form component.
- Setting: **card name language** — `en` | `vi`.
- Setting: **card text language** — `en` | `vi`.
- Setting: **show/hide** each of the reason bubble, agent panel, chat, game log. A hidden block
  gives its height back to the blocks that remain.
- **Card detail is always shown**: it has no toggle.
- The existing agent-panel view (`basic` | `advanced`, `ui/src/utils/agentViewStorage.ts`)
  moves into the same settings store and form.
- Every card text, keyword label and keyword explanation in the data has an English version;
  the loader refuses a card or keyword missing either language.
- A language change applies at once, also mid-match, with no reload.

## Non-goals (logged as TODO entries, not built here)

- **What the Claude agent receives.** The agent's view and prompt stay exactly as today. A
  setting must never change the agent's input. → new `AGT-` entry: decide the agent's card
  language (EN, VI, or both) once both exist.
- **UI chrome and log sentences.** Buttons, headings, dialogs and the sentences
  `describeEvent` builds stay Vietnamese. Only card names *inside* log lines follow the name
  setting. → new `WEB-` entry: full EN UI (chrome + log sentences).
- **Decision-dialog options and titles** (Lua-built labels). → new `EFX-` entry.
- Moving card data from YAML to SQLite (see Approaches, decision 3).
- Per-account (server-side) settings.

## Anti-goals

- First open of the game after this ships must look **exactly like today**: all panels shown,
  names EN, text VI, agent view basic. Nobody loses a panel they did not hide.
- No second copy of the card data that can drift from the first (no separate translation file).
- The agent's behaviour must not change as a side effect.

## Constraints

- Card-fight is a **Storybook design track** repo: the designer writes stories for the settings
  page, the in-match dialog and the panel-hidden table states first; coder ports. Unhappy paths:
  storage blocked, a card missing from the catalogue, very long EN text.
- **Fully keyboard-playable**: the in-match dialog opens with a key and is operable by keyboard;
  the key must not collide with `useDuelKeys`.
- Chakra v3 only (`docs/chakra-v3.md`); layout per `docs/frontend-structure.md`.
- `localStorage` access can throw (existing pattern in `agentViewStorage.ts`): every read/write
  in try/catch, defaults on failure.
- Effect-text rules already enforced by the loader still hold for `text_en` (non-empty, must not
  start with a keyword label, field-spell `maxFieldText` rune cap) — in the EN form.

## Approaches

### 1. Where translations live — **picked: A**

- **A. Inline sibling fields in the YAML (picked).** `name` + `name_vi` (exists), `text` +
  `text_en` on each effect and on equip/environment/continuous spells, and EN twins on keywords
  (`Label`/`LabelEN`, `Explain`/`ExplainEN`, condition `Label`/`LabelEN` in
  `internal/cards/keywords.go`). The loader rejects anything missing either language, the way
  `checkNameVI` validates today — so the "new cards need EN + VI" rule is enforced by code, not
  by documentation. Server serves both; the client picks.
- B. A separate translation file keyed by id (`data/cards/i18n/en.yaml`). Rejected: easy to
  forget when adding a card; two copies drift.
- C. Server picks per request (`?lang=`). Rejected: touches the match protocol and sends one
  language only, so a language switch needs a refetch.

### 2. Where settings are stored — **picked: A**

- **A. `localStorage`, one versioned settings object (picked).** Generalises the existing
  `agentViewStorage.ts`; per browser. Fits an owner-machine-only app.
- B. Per account in `state/cardfight.db`. Rejected for now: migration + API for little gain.

### 3. YAML → SQLite for card data — **decided: stay on YAML**

Owner asked whether to move card data into SQLite for extensibility. Kept on YAML because:
cards are hand-authored content reviewed in PR diffs (a binary DB loses the diff); the loader
already validates everything at boot, and the bilingual rule is one more check there; cards sit
next to their `.lua` scripts and images; 62 cards is small. SQLite stays the store for runtime
state (accounts, collection). Revisit when a real need appears (in-app card editor, thousands of
cards, querying not served by an in-memory map) — and even then, YAML-as-source compiled into
SQLite at boot is the likely shape.

## The how, as decided

### Data

- `effects.list[].text_en`, and the spell-level display `text_en`, required wherever `text` is.
- `name_vi` becomes **required in the loader** for cards and tokens (today the loader treats it
  as optional and only `names_test.go` insists).
- `keywords.go`: EN twins for label, explanation and condition labels; `/api/keywords` serves
  them.
- `/api/cards` serves `name_vi` (already) and the EN texts.
- **The match view is not widened.** The duel already loads the catalogue (`DuelPage` →
  `getCards`) and resolves cards by id; the language switch happens there. `name_vi` stays out
  of the engine/match view, so the agent's input is unchanged (keeps the guarantee in
  `names_test.go`).
- `effectTerms` must match keywords in the active text language (EN labels inside EN text), or
  keyword highlighting breaks.

### Settings store

- One key, e.g. `cardfight.settings`, JSON with a `version`. Shape (initial):
  `{ version, cardNameLang: "en"|"vi", cardTextLang: "en"|"vi", panels: { bubble, agent, chat, log: boolean }, agentView: "basic"|"advanced" }`.
- Defaults = today's look: `en`, `vi`, all panels `true`, `basic`.
- One-time read of the old `cardfight.agentView` key into the new object.
- Unknown/invalid fields fall back field by field to defaults (a bad value never resets the
  rest).
- A React hook exposes it to the page, the dialog and the duel; a change re-renders open
  consumers at once.

### Card names inside text (owner decision 2026-11-29: follow the name setting)

- A card named inside another card's `text` / `text_en` is written as a placeholder
  `{card:<id>}` (cards and tokens). The loader refuses an unknown id. Every literal card name in
  the current texts is converted during the translation pass.
- **The client** resolves a placeholder to `name` or `name_vi` per the **name** setting.
- **The engine / agent copy** gets placeholders resolved to the English `name` at load, so the
  text the agent and the prompt read stays byte-identical to today (pin with a test comparing
  the resolved VI text against the pre-change shipped text).
- Cost lines built from names (`Hiện diện ("Goblin Queen")`, `Hiến tế (1 "A" + 1 "B")`): a
  `name` match shows the matched card's name per the name setting (look the card up by its
  English name). A `contains` substring (`tên có "Goblin"`) stays literal: it is a matching
  rule, not a card name.

### Scope of "card language"

Follows the setting:
- **name setting:** card names on every face and detail, names inside texts (placeholders),
  name-matched cost lines, card names inside log lines;
- **text setting:** effect text, spell text, keyword chips + tooltips/explanations (cost words
  Hiến tế / Hiện diện / Trả máu are keywords, so they come with it), self-destruct condition
  labels, **faction labels** (`Phe: …`, catalogue/deck-builder filter) and **counter kinds**
  (Trưởng thành / Thiện / Ác).

Where: hand, field, card detail, catalogue, deck builder, shop/pack reveal, graveyard dialog,
log. Factions and counter kinds get EN twins in Go (`engine.Factions`, `engine.CounterKinds`),
served by `/api/factions` and alongside counters; the agent prompt built from them stays
byte-identical.

Stays VI (owner decision 2026-11-29, into the full-EN-UI TODO): the type/kind line ("Lá Phép
Trang bị", "PHÉP · Trang bị"), status pills ("Bị trói", "Miễn phá", "N lượt"), the
"Chỉ Triệu hồi thường" chip, and **decision-dialog options and titles** (built by Lua scripts;
changing them touches the Lua API, 84 labels and the agent view — its own TODO).

### UI

- `#settings` route next to `#shop`/`#cards`/`#decks`, entered from the start screen.
- In-match: a settings button in the duel plus a keyboard shortcut, opening a dialog with the
  same form.
- Form groups: **Card language** (name, text), **Duel panels** (four toggles; card detail
  listed as always on), **Agent** (view). New settings land as new groups.

### TODO.md

Add (next free codes from the index, never by counting):
- `WEB-…` this feature (settings page + dialog + panel toggles);
- `CRD-…` bilingual card data + loader rule + the EN translation;
- `AGT-…` agent card language (non-goal);
- `WEB-…` full EN UI chrome + log sentences, type/kind line, status pills, flag chips (non-goal);
- `EFX-…` decision options/titles follow the language setting (Lua labels → ids the client
  resolves; Lua API change, owner decision needed).

Also document the bilingual rule in `CLAUDE.md` where card data rules live.

## Left to the builder

- Exact EN keyword glossary (e.g. Khiêu khích → Taunt, Bay → Flying, Bất tử → Undying,
  Triệu hồi ĐB → Special Summon). Decide it **before** translating texts, apply it consistently;
  owner reviews in the PR.
- The in-match shortcut key and the button's placement.
- Field names in Go structs / TS types and the hook's name.
- How catalogue-miss falls back (the view's own name, as today).

## Known interactions (from `CLAUDE.md`)

- `L` already opens/closes the log in the duel (focus into the log). With the log panel hidden by
  the setting, `L` should do nothing (or the builder may make it show the log temporarily) — pick
  one and pin it in a story. Duel keys already taken: arrows, Enter, Esc, Space, `V B E T L G H C`.
- The agent prompt is built from the same keyword list (`keywords.go`). Adding `LabelEN` /
  `ExplainEN` must leave the prompt byte-identical (pin with a prompt test).
- The rules guide (`HowToPlayDialog` "Từ khoá" tab, `docs/HowToPlay.md`) is UI chrome: stays VI.
- `CLAUDE.md` "Card names are English" section says `name_vi` is catalog-display only and
  optional to the loader; this feature changes both statements — update that section.
