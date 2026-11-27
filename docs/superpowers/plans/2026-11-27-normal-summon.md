# Normal summon (EFX-043) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A `normal: true` marker on the summon event of a normal summon, and an in-text keyword "Triệu hồi thường".

**Architecture:** Engine sets `Event.Normal` only in the `summon:*` apply path. The keyword is data in `internal/cards/keywords.go`, served by `/api/keywords`; the UI colours it through the existing in-text term path and a new theme token.

**Tech Stack:** Go 1.27.4; React 19 + Chakra v3 (vitest, Storybook).

**Spec:** `docs/superpowers/specs/2026-11-27-normal-summon-design.md`

## Global Constraints

- `Event.Normal bool` with JSON tag `normal,omitempty`; set only on the `summon:*` action's `summon` event. Never on `placeEffectUnit` paths (Triệu hồi ĐB, `summon_card` hand/deck/grave, `summon_self`, `summon_token`). `Event.Detail` stays the stance.
- Keyword: id `normal_summon`, label `Triệu hồi thường`, color `keyword.normal_summon`, `Live: true`, `InText: true`, placed right after `special_summon`. Explain exactly: `Đưa quái từ tay lên field bằng lượt summon của lượt, trả giá của nó (Hiến tế, Trả máu, Hiện diện). Triệu hồi ĐB, token xuất hiện, hay quái do hiệu ứng đưa lên đều không phải Triệu hồi thường.`
- Theme token `keyword.normal_summon`: `text` `#334e68`, `textOnDark` `#9fb3c8`.
- No card ships; no log-line or animation change.
- Go tests: `go test ./cmd/... ./internal/...`, never `./...`. UI: `make test-web`, `make build-storybook`.
- Stage explicit paths only; never commit `agent/lessons.md` or `.superpowers/`.

## Review Focus

1. A normal summon with a sacrifice cost (Hiến tế) still carries `normal: true` on its `summon` event, and the `sacrifice` events do not — Task 1 test.
2. An effect hand take (`summon_card("hand", ...)`) has no `normal` — Task 1 test.
3. The agent's view (`ViewEvents` for the other seat) keeps `normal` (public) — Task 1 test.
4. "Triệu hồi thường" and "Triệu hồi ĐB" in one body are both coloured, each with its own tooltip — Task 2 test.
5. The JSON of an effect summon has no `normal` key at all (omitempty) — Task 1 test.

---

### Task 1: Engine marker + keyword (Go)

**Files:**
- Modify: `internal/engine/types.go` (`Event`, beside `From`), `internal/engine/actions.go` (~419, the `summon:*` emit), `internal/cards/keywords.go`
- Test: new `internal/engine/normal_summon_test.go`; update `internal/cards/keywords_test.go`, `internal/server/keywords_test.go` (in-text set is now `special_summon` + `normal_summon`), `internal/agent/workdir_test.go` (prompt contains "Triệu hồi thường")

**Interfaces:**
- Produces: `Event.Normal bool` (`json:"normal,omitempty"`); keyword `normal_summon` in `Keywords()` / `LiveKeywords()` at index 12.

- [ ] **Step 1: Failing tests** in `internal/engine/normal_summon_test.go`:
  - `TestNormalSummonMarked`: `summon:*` → the `summon` event has `Normal == true`, `Detail` the stance.
  - `TestNormalSummonWithSacrificeMarked`: a Hiến tế summon → `summon` event `Normal`, `sacrifice` events not.
  - `TestEffectSummonsNotNormal`: through `effectAPI`, `SummonToken`, `SummonCard` from hand, deck and grave, and `SummonSelf` → every `summon` event `Normal == false`, and `json.Marshal` of it has no `"normal"` key.
  - `TestNormalMarkerInBothViews`: `ViewEvents` for seat 0 and seat 1 both keep `Normal` on a normal summon.
  - Keyword tests: order lists gain `normal_summon` after `special_summon`; assert label, color, `InText`, explain exactly as in Global Constraints.
- [ ] **Step 2: Run** `go test ./internal/engine/ ./internal/cards/ ./internal/server/ ./internal/agent/` → FAIL.
- [ ] **Step 3: Implement** the field, the one assignment in `actions.go`, the keyword entry (doc comment on `Normal`: "set only on a normal summon from the hand (`summon:*`)").
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/...` → PASS; `gofmt -l internal` empty.
- [ ] **Step 5: Commit** `feat(engine): mark a normal summon, keyword Triệu hồi thường (EFX-043)`.

### Task 2: UI token, types, rules text, docs

**Files:**
- Modify: `ui/src/theme/index.ts` (token after `special_summon`), `ui/src/types/game.ts` (event `normal?: boolean`), `ui/src/fixtures/keywords.ts` (entry after `special_summon`, same text as Go)
- Test: `ui/src/utils/effectTerms.test.ts` (both terms in one body), `ui/src/components/card/EffectText.stories.tsx` (a story with both terms, e.g. `NormalAndSpecialSummon`, asserting both coloured spans)
- Docs: `docs/HowToPlay.md` + `ui/src/components/help/HowToPlayDialog.tsx` (one sentence beside the Triệu hồi ĐB text, same wording in both), `CLAUDE.md` (keywords paragraph: eighteen keywords incl. `normal_summon` = "Triệu hồi thường" (steel blue, `EFX-043`); in-text terms: two now; the `summon` event's `normal`), `TODO.md` + `docs/decisions.md` (close `EFX-043`: index row `done`, record moved per the file's convention; rows of Baby Goblin / Bẫy goblin note `EFX-043` shipped)

**Interfaces:**
- Consumes: Task 1's keyword (id, label, color, explain) and `normal` JSON field.

- [ ] **Step 1: Failing tests**: `effectTerms.test.ts` case "colours Triệu hồi thường and Triệu hồi ĐB in one body" (two term spans, labels exact); the story's play function finds both terms.
- [ ] **Step 2: Run** `cd ui && npx vitest run src/utils/effectTerms.test.ts` → FAIL.
- [ ] **Step 3: Implement** token, type, fixture; docs.
- [ ] **Step 4: Run** `make test-web` and `make build-storybook` → PASS; `awk '/^## Not done/{f=1;next} /^## /{f=0} f && /^- \[x\]/' TODO.md` prints nothing.
- [ ] **Step 5: Commit** `feat(ui): Triệu hồi thường colour and rules text, close EFX-043`.
