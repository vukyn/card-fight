# Re-mask Cost Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Measure the re-mask cost per play with 300 masked items. If one play costs more than 2 ms, build the mask once per pass with byte-identical output (`AGT-015`).

**Architecture:** First a benchmark through the real `playLocked` → `remaskLocked` path. Then, only if it crosses the threshold, add a `masker` built once per pass from the inputs `maskCards` uses; `maskCards` becomes "build masker, apply".

**Tech Stack:** Go 1.27 `testing.B`.

**Spec:** `docs/superpowers/specs/2026-11-30-remask-cost-design.md`

## Global Constraints

- Threshold: optimise only if the re-mask work per play is **> 2 ms** with **300 masked panel items**, a hand of 5, 3 face-down cards, and the `name_vi` table set.
- Mask output must stay byte-identical; every existing test in `internal/match`, `internal/agent` and `internal/chat` passes unchanged.
- No cache survives a pass.
- Never `go test ./...`; use `go test ./cmd/... ./internal/... -race`. `gofmt -l internal cmd` must be empty.

## Review Focus

1. A `set:` item's forced card must still be masked when a copy of it is public (`AGT-014`). The masker cache is keyed by forced id within one pass only.
2. A panel item whose text has no `[lá ẩn]` must stay untouched, the same as today.
3. Benchmark honesty: the timer must cover only the re-mask, or one `playLocked`, not the setup. Use `b.ResetTimer` and `b.StopTimer` where needed, and report ns/op per play.

---

### Task 1: Benchmark, then decide

**Files:**
- Create: `internal/match/remask_bench_test.go`
- Modify (only if over the threshold): `internal/match/mask.go`
- Test (only if optimised): `internal/match/masker_test.go`
- Docs: `docs/decisions.md` (an `AGT-015` record with the numbers), `TODO.md` (close `AGT-015`)

- [ ] **Step 1: Benchmark** `BenchmarkRemask300`.
  - Build a real match with the existing helpers in `internal/match` tests: the agent seat holds 5 hand cards and 3 face-down cards, and `SetNamesVI` is given the real table (load it with `cards.LoadPool` from `../../data/cards`, as other tests do, or use a small fixed table naming the hidden cards).
  - Seed 300 agent panel items and reasons that each hold `[lá ẩn]` plus raw text naming hidden cards in both languages.
  - Time `remaskLocked()` per op under the lock, which is exactly the work `playLocked` adds.
  - Also add `BenchmarkMaskCardsOne`, a single `maskCards` call.
- [ ] **Step 2: Run** `go test ./internal/match -run '^$' -bench 'Remask300|MaskCardsOne' -benchmem -count 5`. Record the median ns/op on this machine.
- [ ] **Step 3: Decide.**
  - **≤ 2 ms per op:** go to Step 6 and skip Steps 4-5.
  - **> 2 ms per op:** go to Step 4.
- [ ] **Step 4 (only if > 2 ms): Masker.**
  - Add `type masker struct{...}`, `newMasker(hidden, public, forced []engine.Card, namesVI map[string]string) *masker` and `(*masker) apply(text string) string`. They hold everything `maskCards` computes from its card inputs: patterns compiled once, names folded once.
  - `maskCards` = `newMasker(...).apply(text)`.
  - `remaskLocked` and `currentMaskLocked` build one masker per pass. A per-forced-id map handles items with a forced card.
  - Write `TestMaskerMatchesMaskCards` first: a corpus of every input string used in `mask_test.go` and `remask_test.go`, plus 200 seeded-random mixes of hidden and public English and Vietnamese names, punctuation and NUL. The masker output must equal a frozen copy of the pre-change `maskCards`, kept in the test file as `maskCardsReference`.
- [ ] **Step 5 (only if optimised):** re-run the benchmarks and record before and after.
- [ ] **Step 6: Docs.**
  - Add an `AGT-015` record to `docs/decisions.md`: machine, numbers, decision, and whether code changed.
  - Close `AGT-015` in `TODO.md` the way finished items are closed (index row `done` with a one-line summary; entry removed).
  - The TODO audit must report 0 errors: `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md`.
- [ ] **Step 7: Verify and commit.** Run `go test ./cmd/... ./internal/... -race` and `gofmt -l internal cmd`. Commit `perf(match): measure re-mask cost (AGT-015)`, staging explicit paths.
