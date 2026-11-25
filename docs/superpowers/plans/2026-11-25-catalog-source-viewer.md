# Catalog source viewer (`WEB-014`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Read a card's Lua script and art prompt record from the catalog detail panel, with copy buttons.

**Architecture:** Two read-only `text/plain` routes resolve the file name from loaded card data and open it through `os.Root`; the UI opens a `SourceDialog` that fetches on demand and splits fenced blocks into copyable boxes.

**Tech Stack:** Go 1.27.4 stdlib `net/http`; React 19 + Chakra UI v3 + Storybook/vitest.

**Spec:** `docs/superpowers/specs/2026-11-25-catalog-source-viewer-design.md`

## Global Constraints

- Routes `GET /api/cards/{id}/script`, `GET /api/cards/{id}/art`; `Content-Type: text/plain; charset=utf-8`; file name from data only; `os.Root`; cap 256 KiB; every failure a JSON 404 like other `/api/` 404s; behind the session gate and `hostAllowList`.
- `Config.EffectsDir` beside `Config.ArtDir`; `cmd/arena` wires `filepath.Join(*data, "cards", "effects")`.
- UI copy: buttons "Sao chép" / "Đã chép"; error "Không tải được tệp"; dialog title `<card name> · <file name>`. Keys `S` (script), `P` (prompt) with a detail open; Esc in the dialog closes only the dialog.
- No new npm dependency. Chakra v3 syntax only (`docs/chakra-v3.md`). The UI never evaluates rules.
- Never `go test ./...` (use `go test ./cmd/... ./internal/... -race`); gofmt clean; stage explicit paths; never `agent/lessons.md`.

## Review Focus

1. **Esc inside the dialog** closes only the dialog, the detail stays open (catalog Esc must not fire too). Story in Task 2.
2. **A prompt record with an unclosed fence** renders as text, no crash. Unit test in Task 2.
3. **Token record** (`slime_token`) is served by `/art`. Test in Task 1.
4. **Typing `S`/`P` in the search field** types the letter, opens nothing. Unit test in Task 2 (`useCatalogKeys`).
5. **Clipboard API missing** (plain HTTP): the copy button is hidden, viewer still works. Story or unit test in Task 2.

---

### Task 1: Server routes

**Files:** `internal/server/server.go` (Config.EffectsDir, routes), `internal/server/cards.go` (handlers, shared `serveDataText(w, r, dir, name string)`), `cmd/arena/main.go`, test `internal/server/source_test.go` (new).

- [ ] **Step 1: Failing tests** `TestCardScriptServed` (goblin_scout-like test card → body equals the file, `text/plain; charset=utf-8`), `TestCardArtServed` (card and a token), `TestCardSourceNotFound` table (unknown id, card without script, card without record, ids `..%2Fx` and `a%2Fb`, file over 256 KiB) → 404 JSON, `TestCardSourceNeedsSession` → 401 without a session (use the existing gate test helpers).
- [ ] **Step 2: Run** `go test ./internal/server -race -run 'CardScript|CardArt|CardSource'` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race`, `gofmt -l internal cmd` — PASS, empty.
- [ ] **Step 5: Commit** `feat(server): card script and art record routes (WEB-014)`.

### Task 2: UI viewer, keys, docs

**Files:** `ui/src/api/*` (fetch helpers `fetchCardScript(id)`, `fetchCardArt(id)`), `ui/src/utils/fences.ts` (+test: `splitFences(text): { kind: "text" | "code"; body: string }[]`), `ui/src/components/catalog/SourceDialog.tsx` (+stories), `ui/src/components/catalog/CatalogDetail.tsx`, `ui/src/pages/CardsPage.tsx`, `ui/src/hooks/useCatalogKeys.ts` (+test), `ui/src/components/catalog/Catalog.stories.tsx`, `CLAUDE.md` (catalog keyboard + `/api/cards/{id}/…` routes), `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`WEB-014` done row + Done entry, dated 2026-11-25).

- [ ] **Step 1: Failing unit tests:** `splitFences` (text/code/text; language tag after ```` ``` ```` dropped from the body; unclosed fence → one text part); `useCatalogKeys`: `S`/`P` with a detail open call the open handlers, ignored in a form field and with no detail; Esc while the source dialog is open does nothing in the catalog hook.
- [ ] **Step 2: Implement** fetch helpers, `SourceDialog`, buttons, keys, hint bar.
- [ ] **Step 3: Stories** with play assertions: `SourceDialog/Lua` (one block, one "Sao chép"), `SourceDialog/PromptRecord` (two code boxes, two copy buttons), `Loading`, `Error` ("Không tải được tệp"), `NoClipboard` (no copy button); `Catalog` story: click the script name → dialog with the file name in the title; Esc → dialog gone, detail still shown (fetch mocked as existing stories do).
- [ ] **Step 4: Docs.**
- [ ] **Step 5: Run** `cd ui && npx tsc -b && npx eslint . && npx vitest run --project unit && npx vitest run --project storybook`; `go test ./cmd/... ./internal/... -race` — all pass.
- [ ] **Step 6: Commit** `feat(ui): view a card's script and art prompt in the catalog (WEB-014)`.
