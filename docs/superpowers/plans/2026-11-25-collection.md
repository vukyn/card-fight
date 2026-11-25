# Collection (COL-004 part A) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Opened cards are kept per account with a balance; the shop shows balance and price; the catalog shows what you own.

**Architecture:** Migration `0002_collection` adds `collection` and `wallets`. A new `internal/collection` package owns reads and the transactional pack purchase. `handleOpenPack` rolls, then saves in one transaction; `GET /api/collection` reads. The UI adds the balance/price to the shop and an ownership filter, tile badge and per-printing counts to the catalog.

**Tech Stack:** Go, Bun over SQLite (kuery), React 19 + Chakra v3, Vitest, Storybook.

**Spec:** `docs/superpowers/specs/2026-11-25-collection-design.md`

## Global Constraints

- Tables: `collection (user_id → users ON DELETE CASCADE, card_id TEXT, printing TEXT, count INTEGER NOT NULL, PRIMARY KEY (user_id, card_id, printing))`; `wallets (user_id PK → users ON DELETE CASCADE, balance INTEGER NOT NULL DEFAULT 0)`; a missing wallet row reads as 0.
- Pack YAML `price:` optional integer ≥ 0, default 0; negative = load error; shipped pack stays 0; `GET /api/packs` items carry `price`.
- Open pack: one transaction — balance ≥ price else 402 `{"error":"Không đủ tiền để mở gói"}` with nothing saved; subtract price; upsert `count + 1` per pull. Roll unchanged (same RNG and odds). Answer = today's JSON plus `balance`.
- `GET /api/collection` → `{"balance": N, "cards": [{"card_id","printing","count"}]}` for the session user, sorted by card id then printing; `cards` is `[]` never null.
- Copy: shop `Số dư: N`, price `Giá: N`; catalog filter label `Sở hữu`, options `Tất cả` / `Đã có` / `Chưa có`; tile badge `×N` (all printings summed, only when N ≥ 1); detail per printing `Đang có: N` or `Chưa có`. A failed collection load hides counts, disables the filter and shows `Không tải được bộ sưu tập`.
- Tokens are never owned: `Đã có` hides them.
- Gates: `go test ./cmd/... ./internal/... -race`, gofmt, vet; `cd ui && npm test && npx tsc -b && npm run lint`; `make build-storybook` (stop :6006 first). Stage explicit paths; never commit `agent/lessons.md`. Test passwords: only the named `fixture-value-not-a-credential` constants, in every commit.

## Review Focus

- Two pack opens racing on the same account at price > 0 with balance for one: exactly one succeeds — test in Task 1 (transaction, not read-then-write outside it).
- A user deleted → their collection and wallet rows cascade away — test in Task 1.
- Opening the same card twice adds to one row (`count 2`), different printings stay separate rows — test in Task 1.
- The catalog with an empty collection: `Đã có` shows the empty state, not an error — story in Task 3.
- `/api/collection` without a session → 401 (gate already covers it) — test in Task 2.

---

### Task 1: store migration + `internal/collection` + pack price

**Files:**
- Modify: `internal/store/migrations.go` (+ `0002_collection`), `internal/store/store_test.go`
- Create: `internal/collection/collection.go`, `internal/collection/collection_test.go`
- Modify: `internal/shop/shop.go` (+ `Pack.Price int`, YAML `price`, validation), `internal/shop/shop_test.go`, `data/packs/bas_booster.yaml` (`price: 0`)

**Interfaces:**
- Produces:
  ```go
  type Entry struct { CardID string `json:"card_id"`; Printing string `json:"printing"`; Count int `json:"count"` }
  type Service struct{ /* db */ }
  func New(db *bun.DB) *Service
  func (s *Service) Balance(ctx context.Context, userID int64) (int, error)
  func (s *Service) List(ctx context.Context, userID int64) ([]Entry, error) // sorted, never nil
  func (s *Service) Buy(ctx context.Context, userID int64, price int, pulls []shop.Pull) (balance int, err error)
  var ErrInsufficientFunds error
  ```
  `Buy` runs in one `RunInTx`: read balance (0 when no row), fail with `ErrInsufficientFunds` if `< price`, write the new balance (upsert), upsert each pull with `count = count + 1`.

- [ ] **Step 1: Failing tests** — store: `0002` creates both tables and cascades on user delete. collection: empty account → balance 0, `List` = `[]`; `Buy(price 0, pulls [goblin_scout/normal, goblin_scout/normal, goblin_scout/foil])` → `List` = `[{goblin_scout foil 1} {goblin_scout normal 2}]`; balance seeded 5, `Buy(price 3)` → 2, `Buy(price 3)` again → `ErrInsufficientFunds` and `List` unchanged; two goroutines `Buy(price 3)` from balance 5 → exactly one succeeds. shop: `price: -1` → load error naming the file; missing `price` → 0.
- [ ] **Step 2:** run → FAIL.
- [ ] **Step 3:** implement.
- [ ] **Step 4:** `go test ./cmd/... ./internal/... -race` → PASS.
- [ ] **Step 5:** commit `feat(collection): store, service and pack price`.

### Task 2: server — open saves, `/api/collection`, price in packs

**Files:**
- Modify: `internal/server/packs.go`, `internal/server/server.go` (`Config.Collection *collection.Service`, route `GET /api/collection`), `cmd/arena/main.go`, server tests (`internal/server/packs_test.go` or new `collection_test.go`), `docs/TECHNICAL_OVERVIEW.md`, `CLAUDE.md` (Isn't line: DB holds accounts, sessions, collections, wallets; a short **Collection** note under Accounts)

**Interfaces:**
- Consumes: Task 1 `collection.Service`, `shop.Pack.Price`; `userFrom(ctx)` from `internal/server/auth.go`.
- Produces: the JSON shapes in Global Constraints. Nil `Config.Collection` keeps today's behaviour (no save, no `balance`) for tests that do not wire it; `cmd/arena` always sets it.

- [ ] **Step 1: Failing tests** — logged-in open → 200 with `balance: 0`, then `GET /api/collection` lists the pulls with counts; open at price 1 with balance 0 → 402 exact message and `GET /api/collection` still empty; `GET /api/packs` items have `price`; `GET /api/collection` without cookie → 401; two accounts keep separate collections.
- [ ] **Step 2:** run → FAIL.
- [ ] **Step 3:** implement (roll as today, then `Buy`; on error no answer body but the error).
- [ ] **Step 4:** gates → PASS.
- [ ] **Step 5:** commit `feat(server): save opened packs to the account collection`.

### Task 3: UI — shop balance/price, catalog ownership, docs

**Files:**
- Create: `ui/src/apis/collection.ts` (+ test)
- Modify: `ui/src/types/pack.ts` (`price`, open answer `balance`), `ui/src/apis/packs.ts`, `ui/src/pages/ShopPage.tsx` + stories, `ui/src/components/shop/PackTile.tsx` (+ stories) or the open button, `ui/src/utils/catalog.ts` (+ test: `CatalogFilter.owned: "all" | "yes" | "no"`, owned counts input), `ui/src/components/catalog/*` (filter, tile `×N`, detail per printing), `ui/src/pages/CardsPage.tsx` + stories, `CLAUDE.md` (catalog keyboard paragraph: the new filter), `docs/HowToPlay.md` + `HowToPlayDialog` (shop section: cards are kept per account, balance, price 0), `TODO.md` (COL-004 done with a `## Done` entry, spec + plan; COL-006 stays open)

**Interfaces:**
- Consumes: Task 2 JSON.
- Produces: `getCollection(): Promise<{balance: number; cards: {card_id: string; printing: PrintingStyle; count: number}[]}>`; `ownedCounts(entries) → Record<string, Partial<Record<PrintingStyle, number>>>` helper in `utils/catalog.ts`; `filterCatalog(cards, filter, owned?)`.

- [ ] **Step 1: Failing tests** — `catalog.test.ts`: `owned: "yes"` keeps only cards with any count ≥ 1 and drops tokens; `"no"` the rest; no owned map → filter ignored. Stories: `Pages/ShopPage` shows `Số dư: 0` and `Giá: 0`, and after an open the balance comes from the answer; `Pages/CardsPage` `OwnedFilter` (Đã có shows only owned tiles with `×N`), `OwnedEmpty` (empty state), `CollectionFails` (`Không tải được bộ sưu tập`, filter disabled); `Components/Catalog` detail shows `Đang có: 2` under normal and `Chưa có` under foil.
- [ ] **Step 2:** run → FAIL.
- [ ] **Step 3:** implement.
- [ ] **Step 4:** all gates; smoke: `make build`, `bin/arena -addr 127.0.0.1:8099 -state <scratch>`, curl with a cookie jar: register, open a pack, `GET /api/collection` lists 5 pulls; remove the scratch dir and kill the port.
- [ ] **Step 5:** commit `feat(ui): balance, price and the collection in the catalog` (docs in the same commit).
