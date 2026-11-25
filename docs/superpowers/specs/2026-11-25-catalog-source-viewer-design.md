# Card Fight: view a card's Lua script and art prompt in the catalog (`WEB-014`)

Date: 2026-11-25. Short design for a small change, approved by the owner in conversation.

## Purpose

In the card catalog (`Tra cứu bài`) the detail panel names a card's script file and says whether an art prompt record exists, but the owner cannot read either without opening the repo. The owner wants to read the Lua code and the art prompt of each card right there, and copy a prompt to paste into Gemini.

## Approaches

| approach | trade-off | chosen |
|---|---|---|
| **A. Two read-only text routes + a viewer dialog** | Small; files are opened like card images (`os.Root`, bare names); no new dependency. | ✅ |
| B. Ship the texts inside `/api/cards` | One request, but every catalog load carries every script and prompt. | |
| C. Render the `.md` with a markdown library | Prettier, but a new dependency for a text the owner mostly copies from. | |

## Rules

### Server

- `GET /api/cards/{id}/script` → the card's Lua file (`effects.script`) from the effects directory, `Content-Type: text/plain; charset=utf-8`.
- `GET /api/cards/{id}/art` → `data/cards/art/<id>.md`, `Content-Type: text/plain; charset=utf-8`. Tokens included (they may have a record).
- `id` must be a known card or token id (looked up in the loaded pool/tokens); the file name comes from the data, never from the request. Unknown id, no script / no record, a non-regular file, or an unset directory → JSON 404 (as other `/api/` 404s). Files open through `os.Root`. Size cap 256 KiB (a larger file → 404 and a log line; the effect loader already caps scripts at 64 KiB).
- Both routes sit behind the session gate like every `/api/` route and inside `hostAllowList`. The agent cannot reach `/api/`.
- New `Config.EffectsDir` (wired in `cmd/arena` to `data/cards/effects`), next to `ArtDir`.

### UI

- In `CatalogDetail`, the script name and "Có ghi chép prompt" become buttons; a card without a script / record keeps today's plain text.
- A button opens `SourceDialog` (Chakra v3 Dialog), title `<card name> · <file name>`; body scrollable, monospace, `white-space: pre`. Loading, error ("Không tải được tệp") and long content states.
  - Lua: the whole file in one block with a `Sao chép` button.
  - Prompt record: the file as text; every fenced block (```` ``` ````…```` ``` ````) is its own boxed block with its own `Sao chép` button; text outside fences renders as plain paragraphs (no markdown library).
  - `Sao chép` uses `navigator.clipboard.writeText` and shows "Đã chép" briefly; when the clipboard API is missing it is hidden.
- Keys: with a detail open, `S` opens the script viewer and `P` the prompt viewer (when that card has one); inside the dialog Esc closes it and returns to the detail (the catalog's Esc does not also close the detail). `/` and the grid keys do nothing while the dialog is open. The catalog hint bar adds `S` / `P`.
- Texts are fetched on open (not prefetched), cached per id for the page's life.

## Tests that pin it

- Server: script and art return the file bytes with `text/plain`; unknown id 404; card without script 404; card without record 404; a path-like id (`..%2Fx`, `a/b`) 404; behind the gate without a session 401.
- UI: unit test of the fence splitter (text / block / text, an unclosed fence = text); stories `SourceDialog/Lua`, `SourceDialog/PromptRecord` (two blocks, two copy buttons), `Loading`, `Error`; a catalog story where clicking the script name opens the dialog and Esc returns to the detail.
- Docs: CLAUDE.md (routes + catalog keys), `docs/TECHNICAL_OVERVIEW.md`, `TODO.md` (`WEB-014` done).
