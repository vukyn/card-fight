# Mask Vietnamese Names Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The hidden-card mask also hides a hidden card's full `name_vi`, case-insensitive and diacritic-insensitive (`AGT-017`).

**Architecture:** `*Match` gets an `id → name_vi` table through a setter. `maskCards` takes that table and masks each hidden or forced card's `name_vi` by matching on per-rune folded text with Unicode token boundaries, then replacing the original span. The server sets the table from `Config.Meta`.

**Tech Stack:** Go 1.27, `github.com/vukyn/kuery/text` (`FoldVN`, already a dependency through kuery v1.73.0).

**Spec:** `docs/superpowers/specs/2026-11-30-mask-name-vi-design.md`

## Global Constraints

- `name_vi` never enters `engine.Card`, any match view, MCP result or `log.jsonl` field (`WEB-025`); only the mask reads it.
- Full `name_vi` only; never mask single Vietnamese words.
- Folding: đ/Đ become d, combining marks are stripped, case is ignored (kuery `text.FoldVN` rules, applied per rune so offsets stay aligned).
- Token boundary: the runes on both sides are not `\p{L}` / `\p{N}`, or are the text ends. Never Go `\b`.
- Replacement text is `HiddenMark` (`[lá ẩn]`); the rest of the text keeps its original runes.
- Existing English masking behaviour and every existing mask test are unchanged.
- Never `go test ./...`; use `go test ./cmd/... ./internal/... -race`. `gofmt -l internal cmd` is empty.

## Review Focus

1. A name whose first or last letter carries a diacritic (Ước, Ấn, Đường): it must match at the text start, end and beside punctuation. `\b` silently fails here.
2. Two hidden cards whose folded names overlap, or one hidden name inside another hidden name: both masked, no panic, no garbled runes.
3. A `name_vi` equal to the English name (Slime): masked once, no double `[lá ẩn]`.
4. A public card's `name_vi` that contains a hidden card's `name_vi`: the public one stays readable.
5. A text with runes whose fold is not 1:1, such as emoji, `ß` or a combining mark already decomposed in the input: no panic and no misaligned replacement. Fold rune by rune and treat any rune whose fold is not exactly one rune as itself, lowercased.

---

### Task 1: Mask `name_vi` in `internal/match`

**Files:**
- Modify: `internal/match/mask.go`, `internal/match/match.go` (the `*Match` field + setter)
- Test: `internal/match/mask_test.go`

**Interfaces:**
- Produces: `func (m *Match) SetNamesVI(names map[string]string)`. It stores the table under the match lock; nil or empty means English-only. It is called once, before play starts.
- Produces: `maskCards(text string, hidden, public, forced []engine.Card, namesVI map[string]string) string`. Every existing caller passes the match's table; tests pass `nil` for today's behaviour.

- [ ] **Step 1: Write the failing tests** in `internal/match/mask_test.go`:
  - `TestMaskCardsVietnameseName`: hidden Promise (`id` `promise`, `Name` "Promise"), table `{"promise": "Lời Hẹn Ước"}`. `"Úp Lời Hẹn Ước chờ đòn"` reads `"Úp [lá ẩn] chờ đòn"`.
  - `TestMaskCardsVietnameseNameFolded`: `"loi hen uoc"`, `"LỜI HẸN ƯỚC"` and `"Lời hẹn ước!"` each come back with the name replaced by `[lá ẩn]`, and the `!` kept.
  - `TestMaskCardsVietnameseBoundary`:
    - `"Lời Hẹn Ướcx"` is unchanged;
    - `"(Lời Hẹn Ước)"` reads `"([lá ẩn])"`;
    - `"Ước Lời Hẹn Ước"` with hidden name "Lời Hẹn Ước" reads `"Ước [lá ẩn]"`;
    - with hidden Rising Mountain "Núi Dâng", `"núi dâng"` at the start and `"…Núi Dâng"` at the end are both masked.
  - `TestMaskCardsVietnamesePublicKept`: hidden "Slime" (table `"slime": "Slime"`), public `baby_slime` "Baby Slime" (table "Slime Con"). `"Slime Con chặn"` is unchanged and `"Slime"` alone is masked. Also: a hidden card whose `name_vi` equals a public card's `name_vi` stays readable.
  - `TestMaskCardsVietnameseForced`: a forced card is masked even when its `name_vi` is public.
  - `TestMaskCardsNoTableUnchanged`: with `namesVI == nil`, the output equals today's English-only output on a text holding both names.
  - `TestMaskCardsVietnameseOddRunes`: a text with an emoji, `ß` and a decomposed "U+0055 U+031B" next to the hidden name does not panic, and masks only the name.
  - `TestMaskHiddenUsesNamesVI`: through `New` + `SetNamesVI` + `MaskHidden` on a real game with Promise face down for the agent (reuse the face-down helpers already in `mask_test.go`), "Lời Hẹn Ước" is masked.

- [ ] **Step 2: Run** `go test ./internal/match -run 'MaskCards|MaskHidden'`. Expected: FAIL to compile (`maskCards` arity, `SetNamesVI` undefined).

- [ ] **Step 3: Implement.**
  - Add the `namesVI map[string]string` field and `SetNamesVI` on `*Match`, and thread `m.namesVI` into every `maskCards` call (`maskLocked`, `currentMaskLocked`).
  - Add the Vietnamese pass to `maskCards`, run **after** the English pass on its output. It collects the full `name_vi` of hidden (non-public) and forced cards, minus the `name_vi`s of public cards, as the existing English logic does for names.
  - Matching:
    1. Fold text and names per rune with one helper, `foldRunes(s string) []rune` (one output rune per input rune, via `text.FoldVN(string(r))` when it yields exactly one rune; otherwise `unicode.ToLower(r)`).
    2. Set aside public `name_vi` spans first (Review Focus 4).
    3. Mask longest names first.
    4. Replace matched rune ranges of the original text, right to left, so the indexes stay valid.
  - Keep the existing English pass untouched.

- [ ] **Step 4: Run** `go test ./internal/match -race`. Expected: PASS, every old test included.

- [ ] **Step 5: Commit** `feat(match): mask hidden cards' Vietnamese names`, staging `internal/match/mask.go internal/match/match.go internal/match/mask_test.go`.

### Task 2: Wire the table from the server, and docs

**Files:**
- Modify: `internal/server/server.go` (right after `match.New` at the match-creation site)
- Test: a new `internal/server/mask_vi_test.go`
- Docs: `CLAUDE.md` (the `AGT-010` bullet "what is masked"), `TODO.md` (close `AGT-017`: delete its entry, mark the index row done), `docs/decisions.md` (an `AGT-017` record: problem, owner decisions 1-4, accepted cost, guards)

**Interfaces:**
- Consumes: `(*match.Match).SetNamesVI(map[string]string)` from Task 1; `Config.Meta map[string]cards.CardMeta` (`NameVI` field).

- [ ] **Step 1: Write the failing test** `TestMatchMasksVietnameseName` in `internal/server/mask_vi_test.go`. Build a server whose `Config.Meta` carries `promise → NameVI "Lời Hẹn Ước"`, create a match through the real create path, and get the `*match.Match`. Then put Promise face down for the agent seat with the engine test helpers, and assert `m.MaskHidden("Úp Lời Hẹn Ước")` reads `"Úp [lá ẩn]"`. If no existing helper reaches the created match's engine state, assert instead that the created match's table is set: add an unexported test accessor in `internal/match` (`export_test.go` is not reachable from `server`, so use a small exported `NamesVI()` getter documented "for tests").

- [ ] **Step 2: Run it.** Expected: FAIL (the table is not set).

- [ ] **Step 3: Implement.** Build `map[string]string{id: meta.NameVI}` once from `s.cfg.Meta` (skip empty), and call `m.SetNamesVI(...)` right after `match.New`.

- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` and `gofmt -l internal cmd`. Expected: PASS, empty gofmt output.

- [ ] **Step 5: Docs.** Update the `CLAUDE.md` "what is masked" bullet with one sentence: the hidden card's full `name_vi` too, diacritic- and case-insensitive, whole name only, from the server's meta via `SetNamesVI` (`AGT-017`). Close `AGT-017` in `TODO.md` the way earlier items were closed (index row `done` with a one-line summary; entry removed), and add its record to `docs/decisions.md`. Then run the TODO audit: `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` must report 0 errors.

- [ ] **Step 6: Commit** `feat(server): give each match the Vietnamese card names`, staging the server files and the three docs explicitly.
