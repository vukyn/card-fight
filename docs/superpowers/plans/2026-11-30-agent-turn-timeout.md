# Agent Turn Timeout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A configurable per-turn time limit for the agent seat (`-agent-turn-timeout`, default 0 = unlimited). On expiry the server answers the agent's open decision or ends its turn, with reason `timeout` (`AGT-006`).

**Architecture:** `internal/match` gains an agent turn clock beside the human decision timer. It reuses `afterFunc`/`now` (fakeable), `timeoutAnswer`, and the `Apply` path. The server passes the duration from a new flag into each match. The agent prompt mentions the limit when it is set.

**Tech Stack:** Go 1.27; `internal/match`, `internal/server`, `cmd/arena`, `internal/agent`.

**Spec:** `docs/superpowers/specs/2026-11-30-agent-turn-timeout-design.md`

## Global Constraints

- Default `0` means unlimited: no timer is armed and behaviour is byte-identical to today (every existing test unchanged).
- Every auto-play goes through the same path as the human timeout (`Apply` under the match lock, reason `timeout`, logged to `log.jsonl`); the engine stays clock-free.
- The clock counts the whole agent turn from its start; it never resets on actions.
- Auto-play order: an open agent decision gets `timeoutAnswer`; else `end_turn` if legal; else the turn is marked expired and auto-play resumes after the next play that leaves the agent to act.
- An agent decision in the human's turn gets the same `d` from when it opens, then `timeoutAnswer`.
- A negative flag value exits with code 2.
- Never `go test ./...`; use `go test ./cmd/... ./internal/... -race`. `gofmt -l internal cmd` must be empty.

## Review Focus

1. **Re-entrancy.** An auto-play runs inside the timer callback under the lock and may itself start the human's turn or open a new decision. The expired-turn loop must terminate, never double-play, and never deadlock (the timer callback must not call a function that takes the lock again).
2. **Stale timers.** A timer that fires after the turn changed, the decision closed or the match closed must do nothing. Key it the way the human timer does (turn number plus decision open-event key).
3. **The agent's late `play`**: when the agent submits after an auto-play, it gets an error naming the new legal list, and the panel / reason flow is unchanged.
4. **Human timer interplay.** In an expired agent turn where the human has a window open, the human's 45 s timer still runs. Its answer must trigger the expired-turn auto-play right after.
5. **Game over** inside an auto-play (`end_turn` can trigger End-phase damage) stops the loop and disarms everything.

---

### Task 1: The agent clock in `internal/match`

**Files:**
- Modify: `internal/match/match.go` (fields, `SetAgentTurnTimeout`, arm and disarm in the places the human timer uses)
- Create: `internal/match/agent_timeout.go` (the clock logic)
- Test: `internal/match/agent_timeout_test.go`

**Interfaces:**
- Produces: `func (m *Match) SetAgentTurnTimeout(d time.Duration)`. It is stored under the lock; `d <= 0` means off. It is called once, before play.

- [ ] **Step 1: Write the failing tests** with the fake `afterFunc` / `now` from the existing decision-timer tests (`internal/match/trap_timeout_test.go` shows how):
  - `TestAgentTurnTimeoutEndsTurn`
  - `TestAgentTurnTimeoutAnswersOpenDecision`
  - `TestAgentTurnClockDoesNotReset`: actions at t=10s and t=20s with d=30s; it fires at 30s
  - `TestAgentTurnExpiredWhileHumanWindowOpen`: at expiry the human has a window open, so nothing is played; the human answers, then the agent is auto-played at once
  - `TestAgentDecisionInHumanTurnTimesOut`
  - `TestAgentTurnTimeoutZeroArmsNothing`
  - `TestAgentTurnTimerDisarmedOnGameOverAndNewTurn`
  - `TestAgentTurnStaleTimerNoop`
  - `TestAgentLatePlayGetsLegalError`

  Assert that each auto-play entry's reason is `timeout` and that it is in `log.jsonl`.
- [ ] **Step 2: Run** `go test ./internal/match -run AgentTurn -race`. Expected: FAIL (undefined).
- [ ] **Step 3: Implement.**
  - Arm the turn clock when a play (or match start) leaves the agent's seat as the current player of a new turn number.
  - Arm the per-decision clock when an agent decision opens outside its turn.
  - Callbacks lock, re-check the key, and auto-play through the same internal path as `trapTimeout` (reason `timeout`).
  - After every play, run the expired-turn loop. It is bounded: stop when the turn changes, the game ends, or the agent no longer has to act.
- [ ] **Step 4: Run** `go test ./internal/match -race`. Expected: PASS, every old test included.
- [ ] **Step 5: Commit** `feat(match): per-turn time limit for the agent`, staging explicit paths.

### Task 2: Flag, wiring, prompt, docs

**Files:**
- Modify: `cmd/arena/main.go` (flag `-agent-turn-timeout`, default `0`, help "per-turn time limit for the agent, 0 = unlimited"; negative exits 2), `internal/server/server.go` (`Config.AgentTurnTimeout`; call `m.SetAgentTurnTimeout` right after `match.New`), `internal/agent` (prompt template data plus one sentence shown only when set; find how the template gets its data, e.g. `{{.StartHP}}`)
- Test: `cmd/arena` flag test (follow the existing `loopbackURL` test style), a server test that the created match has the timeout, `TestPromptTurnTimeout` (`internal/agent`)
- Docs: `README.md` (flag list, Vietnamese), `docs/TECHNICAL_OVERVIEW.md` if it lists flags, `CLAUDE.md` (one line in the Trap cards timeout paragraph: "The agent seat has no timeout (`AGT-006`)" becomes the new rule), `TODO.md` (close `AGT-006`), `docs/decisions.md` (`AGT-006` record: owner decisions 1-2, builder calls)

- [ ] **Step 1: Write the failing tests:**
  - flag parse;
  - negative value exits 2;
  - the server passes the value to the match;
  - the prompt contains the sentence with N when set, and not when 0.
- [ ] **Step 2: Run them.** Expected: FAIL.
- [ ] **Step 3: Implement** the wiring and the prompt sentence. The Vietnamese prompt sentence: "Mỗi lượt của bạn có {{N}} giây; hết giờ server tự kết thúc lượt (hoặc tự bỏ qua quyết định đang mở)." Note: `AGT-016` may later translate the prompt; keep the sentence in one template spot.
- [ ] **Step 4: Run** `go test ./cmd/... ./internal/... -race` and `gofmt -l internal cmd`. Then run the TODO audit: `python3 "$HOME/Library/Application Support/orca/claude-profiles/6aa261f5-8328-4d74-91e7-6af54b3c282f/home/skills/writing-todo/todo.py" audit TODO.md` must report 0 errors.
- [ ] **Step 5: Commit** `feat(server): -agent-turn-timeout flag`, staging explicit paths.
