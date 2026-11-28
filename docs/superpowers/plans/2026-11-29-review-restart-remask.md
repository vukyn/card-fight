# Review restart and re-masking Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Re-run a post-game review that ended without lessons (AGT-005); unmask earlier panel items and reasons once their card is public (AGT-013).

**Architecture:** `internal/match` owns the re-mask (raw text + render funcs, patched after every play, broadcast as patch updates); `internal/server` forwards patches; the UI reducer applies them. `internal/agent` reports a lessons-less review as `stopped` and `Restart` resumes the review.

**Tech Stack:** Go, React/TS (vitest).

**Spec:** `docs/superpowers/specs/2026-11-29-review-restart-remask-design.md`

## Global Constraints

- Tests: `go test ./cmd/... ./internal/...` (never `./...`); UI `cd ui && npx tsc -b && npx vitest run --project unit`.
- Lock order `l.mu -> m.mu`; render funcs run under `m.mu` and must not lock.
- Backlog slices/raw messages are replaced, never mutated in place.

## Review Focus

- Two plays reveal the same item twice: the second re-mask must not re-broadcast an unchanged item.
- A reconnect after a patch: the snapshot carries the patched item and reason.
- A `set:` reason whose set card later fires: the forced mask lifts once the card is no longer face down.
- Game over: every masked item and reason is revealed in the same apply.
- `Restart` racing the automatic review: refused while `reviewing`.

---

### Task 1: Match lessons flag + re-masked reasons

**Files:** Modify `internal/match/match.go`, `internal/match/mask.go`, `internal/mcpserver/tools.go`. Test `internal/match/remask_test.go`, `internal/mcpserver` lessons test.

**Interfaces — Produces:** `func (m *Match) MarkLessonsSaved()`, `func (m *Match) LessonsSaved() bool`; `Entry.forced []engine.Card` (unexported); `Update.Index int` (`json:"index,omitempty"`); update kinds `"entry_patch"` (Entries = the one patched entry) and `"agent_patch"`; `func (m *Match) remaskLocked()` called at the end of `playLocked`.

- [ ] Tests: `TestReasonUnmaskedOnceSummoned` (agent reason names a hand card, card then summoned by a later agent play: `History(m.Human)` reason shows the name, an `entry_patch` update is broadcast with that seq, a new `Subscribe` backlog carries the patched reason); `TestReasonUnmaskedAtGameOver`; `TestSetReasonStaysMaskedWhileFaceDown` (set reason with a public copy stays masked after another play); `TestRemaskNoPatchWhenUnchanged`; `TestLessonsSavedFlag` + MCP `submit_lessons` sets it.
- [ ] Run, see FAIL; implement; run, PASS; commit.

### Task 2: Agent items re-masked

**Files:** `internal/match/match.go` (`PublishAgentMasked`), `internal/agent/launcher.go` (pump uses it). Tests `internal/match/remask_test.go`, `internal/agent/launcher_test.go`.

**Interfaces — Produces:** `func (m *Match) PublishAgentMasked(render func(mask func(string) string) any)` publishes kind `"agent"`; items whose JSON holds `HiddenMark` are re-rendered in `remaskLocked`, patched as `Update{Kind: "agent_patch", Index: n, Agent: b}`.

- [ ] Tests: `TestAgentItemUnmaskedOnceSummoned` (index = position among agent items, backlog patched, `agent_status` updates do not shift the index); `TestPumpMasksHiddenCardsKeepsRawLog` still green.
- [ ] FAIL, implement, PASS, commit.

### Task 3: WS + UI patches

**Files:** `internal/server/ws.go`, `ui/src/types/protocol.ts`, `ui/src/utils/matchState.ts`. Tests `internal/server` WS test, `ui/src/utils/matchState.test.ts`.

- [ ] WS sends `{"type":"entry_patch","seq":N,"reason":R}` and `{"type":"agent_patch","index":n,"item":...}`; snapshot already reads the patched backlog.
- [ ] Reducer: `entry_patch` replaces `reason` of the log entry with that `seq`; `agent_patch` replaces `agentItems[index]` (ignored when out of range).
- [ ] FAIL, implement, PASS, commit.

### Task 4: Review restart (AGT-005)

**Files:** `internal/agent/launcher.go`, `internal/agent/testdata/fakeclaude`. Tests `internal/agent/launcher_test.go`.

- [ ] Tests: `TestReviewWithoutLessonsReportsStopped`; `TestRestartAfterGameOverRerunsReview` (the second spawn resumes with the review prompt; status `done` once `MarkLessonsSaved` ran); `TestRestartAfterGameOverRefused` (lessons saved, no session, stopped run).
- [ ] FAIL, implement, PASS, commit.

### Task 5: Docs

- [ ] CLAUDE.md (Hidden information: re-mask on reveal; Gotchas: review restart), `TODO.md` (AGT-005 done, AGT-013 new done), `docs/decisions.md`, `agent/lessons.md` (the 3-match lessons). Commit.
