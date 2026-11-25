# Deck builder (COL-002) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Each account builds named, legal, ownership-limited 30-card decks and plays with them.

**Architecture:** One deck rule set in `internal/cards` (`BuildDeck`) used by the YAML loader and the account decks. `internal/decks` stores decks in SQLite (migration `0003_decks`) and checks ownership against `internal/collection`. The server adds `/api/my-decks*`, lists account decks in `/api/decks` as `my:<id>`, and resolves `my:<id>` for the human seat at match start. The UI adds `#decks` (list + editor built from the catalog pieces) and the start-screen deck choice.

**Tech Stack:** Go, Bun over SQLite (kuery), React 19 + Chakra v3, Vitest, Storybook.

**Spec:** `docs/superpowers/specs/2026-11-25-deck-builder-design.md`

## Global Constraints

- Deck rules (one implementation, `cards.BuildDeck`): ids in the pool only (never tokens), printing must be one the card has, exactly `Ruleset.DeckSize` (30), ≤ `limits.Max(id)` copies per card with printings added together (3 by default), banned (0) refused.
- Vietnamese rule messages (first broken rule only, card **names** not ids): `Deck cần đúng 30 lá (đang có N)`, `<Tên>: tối đa N bản`, `<Tên> bị cấm`, `<Tên> không có bản in <style>`, `Lá không tồn tại: <id>`; ownership `<Tên> (<bản in>): bạn chỉ có N bản` (bản in label: Thường / Foil / Tràn viền / Không màu / Manga). The YAML loader keeps naming the deck file in front of the message.
- Ownership: per (card, printing), deck count ≤ owned count in `collection`; checked on save and on match start.
- Tables: `decks (id INTEGER PK, user_id → users ON DELETE CASCADE, name TEXT NOT NULL, updated_at, UNIQUE (user_id, name))`, `deck_cards (deck_id → decks ON DELETE CASCADE, card_id TEXT, printing TEXT, count INTEGER NOT NULL, PRIMARY KEY (deck_id, card_id, printing))`.
- Name: trimmed, 1–40 characters; duplicate per account → 409 `{"error":"Tên deck đã có"}`; empty/too long → 400 `{"error":"Tên deck 1–40 ký tự"}`.
- API (gated; POST/PUT/DELETE keep the JSON content-type guard 415 + 64 KiB cap 413): `GET /api/my-decks` → `[{id, name, updated_at, size}]` (`[]` when none); `GET /api/my-decks/{id}` → `{id, name, cards: [{card_id, printing, count}]}`; `POST /api/my-decks {name, cards}` → 201 `{id}`; `PUT /api/my-decks/{id}` → 200 `{id}`; `DELETE /api/my-decks/{id}` → 204; another account's id or unknown id → 404 `{"error":"Không tìm thấy deck"}`; rule/ownership failure → 400 `{"error": "<message>"}`.
- `GET /api/decks` → shipped `{key, name}` plus the account's `{key: "my:<id>", name, mine: true}`; `POST /api/matches` `human_deck: "my:<id>"` resolves the logged-in account's deck and re-validates (rules + ownership; 400 with the message); `agent_deck` with a `my:` key → 400 `unknown deck`.
- UI copy: start entry `Bộ deck`; page title `Bộ deck`; `Tạo deck`, `Sửa`, `Xoá` (confirm `Xoá deck "<tên>"?`), editor `Lưu`, counter `N / 30`, name label `Tên deck`, deck lines `−` / `+`, unsaved leave confirm `Bỏ thay đổi chưa lưu?`.
- Editor keys: catalog keys, plus `Enter` adds one copy of the highlighted card in the printing chosen in the detail (default the first owned printing), `Backspace`/`Delete` removes one copy from the selected deck line, `Ctrl+S`/`⌘S` saves when legal, Esc leaves (confirm when unsaved). `Sở hữu` defaults to `Đã có` in the editor.
- Gates: `go test ./cmd/... ./internal/... -race`, gofmt, vet; `cd ui && npm test && npx tsc -b && npm run lint`; `make build-storybook` (stop :6006 first). Stage explicit paths; never commit `agent/lessons.md`. Test passwords only via the existing `fixture-value-not-a-credential` constants, in every commit.

## Review Focus

- A deck using 2 foil + 1 normal of a 3-limit card is legal; 2 foil + 2 normal is refused (printings add) — test in Task 1.
- Saving a deck that needs a foil the account owns only as normal → refused with the ownership message — test in Task 2.
- Account B GET/PUT/DELETE on account A's deck id → 404, and starting a match with `my:<A's id>` while logged in as B → 400 — tests in Task 3.
- The shipped YAML decks still load with the refactored rules (same errors naming the file) — test in Task 1.
- Editor: adding beyond what you own or beyond the copy limit is blocked in the UI before save (the `+` disabled, Enter does nothing) — story in Task 4.

---

### Task 1: one deck rule set (`cards.BuildDeck`)

**Files:** Modify `internal/cards/cards.go` (extract), `internal/cards/cards_test.go`, `internal/cards/limits_test.go`; Create `internal/cards/deck.go`, `internal/cards/deck_test.go`.

**Interfaces:**
- Produces:
  ```go
  type DeckLine struct { ID string; Count int; Printing string } // empty Printing = the card's default
  type DeckError struct{ Msg string } // Error() returns Msg (Vietnamese, first rule broken)
  func BuildDeck(name string, lines []DeckLine, pool map[string]engine.Card, meta map[string]CardMeta, limits Limits) (Deck, error)
  func PrintingLabel(style string) string // Thường/Foil/Tràn viền/Không màu/Manga
  ```
  `LoadDecks` calls `BuildDeck` and wraps the error as `<file>: <msg>`.

- [ ] Step 1: failing tests — each message in Global Constraints from a crafted deck (size 28, 4 copies across printings, limit 2, ban, unknown printing, unknown id, token id); legal deck order preserved (lines in order, count expanded); `LoadDecks` on shipped data unchanged (`TestDeckExpansionOrderUnchanged` still passes).
- [ ] Step 2: run → FAIL. Step 3: implement. Step 4: `go test ./cmd/... ./internal/... -race` → PASS. Step 5: commit `refactor(cards): one deck rule set with Vietnamese messages`.

### Task 2: `internal/decks` (store + service + ownership)

**Files:** Modify `internal/store/migrations.go` (+ `0003_decks`), `internal/store/store_test.go`; Create `internal/decks/decks.go`, `internal/decks/decks_test.go`.

**Interfaces:**
- Consumes: `cards.BuildDeck`, `cards.DeckLine`, `collection.Service.List`.
- Produces:
  ```go
  type Summary struct { ID int64 `json:"id"`; Name string `json:"name"`; UpdatedAt time.Time `json:"updated_at"`; Size int `json:"size"` }
  type Line struct { CardID string `json:"card_id"`; Printing string `json:"printing"`; Count int `json:"count"` }
  type Detail struct { ID int64 `json:"id"`; Name string `json:"name"`; Cards []Line `json:"cards"` }
  type Service struct{ /* db, pool, meta, limits, collection */ }
  func New(db *bun.DB, pool map[string]engine.Card, meta map[string]cards.CardMeta, limits cards.Limits, col *collection.Service) *Service
  func (s *Service) List(ctx, userID) ([]Summary, error)          // never nil, sorted by name
  func (s *Service) Get(ctx, userID, id) (Detail, error)          // ErrNotFound for another account's id
  func (s *Service) Create(ctx, userID, name string, lines []Line) (int64, error)
  func (s *Service) Update(ctx, userID, id, name string, lines []Line) error
  func (s *Service) Delete(ctx, userID, id) error
  func (s *Service) Resolve(ctx, userID, id) (cards.Deck, error)  // rules + ownership, for match start
  var ErrNotFound, ErrNameTaken, ErrBadName error                 // rule/ownership errors are *cards.DeckError
  ```
  Lines normalised before storing (same card+printing merged; empty printing → default). Create/Update in one transaction (replace lines).

- [ ] Step 1: failing tests — create/list/get/update/delete round trip; name trim + 1–40 + per-account unique (two accounts may share a name); ownership message when short of a printing; other account → ErrNotFound on Get/Update/Delete/Resolve; user delete cascades decks and lines; Resolve re-checks ownership.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: gates PASS. Step 5: commit `feat(decks): account decks with ownership`.

### Task 3: server routes + match start

**Files:** Modify `internal/server/server.go` (`Config.Decks *decks.Service`, routes, `handleDecks`, `handleCreate`), Create `internal/server/decks.go` + `internal/server/decks_test.go`, Modify `cmd/arena/main.go`, `docs/TECHNICAL_OVERVIEW.md`, `CLAUDE.md` (a **Decks** note under Collection; Isn't line lists decks).

**Interfaces:** Consumes Task 2. Produces the JSON in Global Constraints. Nil `Config.Decks` → the old behaviour (only shipped decks; `my:` keys unknown).

- [ ] Step 1: failing tests — CRUD through HTTP with a logged-in client; 415/413 guards on POST/PUT/DELETE; second account sees 404 for the first account's deck; `/api/decks` lists `my:<id>` only for its owner; `POST /api/matches` with `human_deck: "my:<id>"` starts a match whose human deck matches the saved lines, with another account's id → 400, with `agent_deck: "my:<id>"` → 400 `unknown deck`; a deck that stopped being owned (simulate by editing the collection row) → 400 with the ownership message.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: gates PASS. Step 5: commit `feat(server): account decks API and match start`.

### Task 4: UI — `#decks`, editor, start screen, docs

**Files:** Create `ui/src/apis/decks.ts` (+ test), `ui/src/pages/DecksPage.tsx` (+ stories), `ui/src/components/decks/*` (deck list, editor deck column) + stories, `ui/src/utils/deckRules.ts` (+ test: the UI-side mirror used only to disable `+`/Enter and show the live message — the server stays the authority); Modify `ui/src/App.tsx` (`#decks`), `ui/src/utils/matchHash.ts` (`isDecksHash`), start page/screen (deck list with mine marked, `Bộ deck` entry), `CLAUDE.md` (a **Deck builder keyboard** bullet), `docs/HowToPlay.md` + `HowToPlayDialog.tsx` (deck rules: 30, ≤3 per card, limit list, only owned cards), `README.md`, `TODO.md` (COL-002 done: index row + `## Done` entry with spec + plan; nothing finished left under Not done).

- [ ] Step 1: failing tests/stories — `deckRules.test.ts` (counts per card summed over printings, limit and ownership caps, the same first-message order as the server); stories `Pages/DecksPage` (`List`, `Empty`, `DeleteConfirm`), `Decks/Editor` (`AddByEnter`, `CapByOwnership` — `+` disabled at the owned count, `CapByLimit`, `IncompleteNoSave` — `Lưu` disabled with `Deck cần đúng 30 lá (đang có N)`, `SaveError` — server 400 shown, `UnsavedLeave`), `Pages/StartPage` lists `my:` decks for the human seat only.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: all gates; smoke with curl + cookie jar on :8099 (register, open packs until 30 cards owned or use the API to create a deck from owned pulls, start a match with `my:<id>`); remove the scratch dir, kill the port. Step 5: commit `feat(ui): deck builder` (docs in the same commit).
