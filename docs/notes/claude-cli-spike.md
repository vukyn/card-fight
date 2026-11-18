# Claude CLI spike (Claude Code 2.1.327, Windows 11, Go 1.27.3)

Throwaway MCP server: go-sdk v1.8.0, `mcp.NewStreamableHTTPHandler` on `127.0.0.1:8765/mcp`, tool `ping` (optional `sleep` seconds) returns `pong`. Not committed. 7 `claude -p` runs, all in a scratch dir with `.mcp.json` + one-line `CLAUDE.md`, stdin redirected from `/dev/null` (otherwise CLI waits 3s: "no stdin data received").

Base command (Step 2 as in plan) worked: MCP connected, `ping` called, result returned. Fixtures: `internal/agent/testdata/stream-sample.jsonl` (this exact run, 6 lines), `internal/agent/testdata/stream-thinking-sample.jsonl` (thinking lines from the `--effort high` run).

## Findings

1. **`thinking` block with `alwaysThinkingEnabled` only: NO.** Run 1 (plan flags) had no thinking block and `thinking_tokens: 0`. `MAX_THINKING_TOKENS=8000` + settings: also NO. **`--effort high` + settings: YES.** Line `type:"assistant"` with content block `{"type":"thinking","thinking":"","signature":"..."}`; also `type:"system",subtype:"thinking_tokens"` lines (`estimated_tokens`, `estimated_tokens_delta`) before it, and `usage.output_tokens_details.thinking_tokens: 235` in `result`. **Thinking text is EMPTY (redacted)**: only signature, no readable text. Use `thinking_tokens` events / presence of block as "agent is thinking" signal; cannot show thought text.
2. **Project `CLAUDE.md` loaded with `--setting-sources project`: YES** (model quoted it verbatim). **User-level `~/.claude/CLAUDE.md` leaks: YES** (model listed `C:\Users\VuKy\.claude\CLAUDE.md` = `@RTK.md`, plus the user's global instructions/privacy rule). `--setting-sources` does not control CLAUDE.md memory files. **Hooks do NOT leak:** model reported no hooks; no caveman/RTK-style output (answers in normal prose; `grep` for caveman in outputs only hits the model quoting the `@RTK.md` import). Also `init` shows plugins (orca-agent-view, builtin cc-plugin-*) and ~19 skills / slash_commands present even with `--tools ""` (harmless, tools list is only `mcp__cardfight__ping`).
   - **Isolation fix: env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`** removes ALL CLAUDE.md (user and project; model saw none). So the launcher should set this env and pass its own instructions via `--append-system-prompt` (or `--system-prompt`) instead of relying on a CLAUDE.md in cwd. (Not tested: `--append-system-prompt`, `CLAUDE_CONFIG_DIR` override.)
3. **`mcp__cardfight__ping` called without permission prompt: YES.** `--allowedTools "mcp__cardfight__*"` in `-p` mode, `permissionMode:"default"`; tool_use then tool_result immediately. Init `tools` = `["mcp__cardfight__ping"]` (`--tools ""` removed built-ins); `mcp_servers` = `[{"name":"cardfight","status":"connected","source":"dynamic"}]`.
4. **`session_id`:** present on the first line `{"type":"system","subtype":"init",...,"session_id":"<uuid>"}`, and on every other line (assistant, user, system, result, tool_progress) and in the final `type:"result"` line. Other `init` keys: `cwd, tools, mcp_servers, model, permissionMode, slash_commands, agents, skills, plugins`. Not tested: `--session-id`.
5. **`--resume <session_id>`: YES.** Same flags + `--resume <id>` continued; model recalled previous question; session_id unchanged (no fork). Must run with same cwd. Note: resumed run re-triggered `ping` because project CLAUDE.md says to call it first.
6. **MCP tool blocking 60s: NO timeout.** `ping{sleep:60}` took 64s total and succeeded. While blocked, CLI emits `type:"tool_progress"` heartbeat lines every 30s (`tool_use_id: "<id>-heartbeat-N"`, `elapsed_time_seconds`, `heartbeat:true`). **`MCP_TOOL_TIMEOUT` works:** `MCP_TOOL_TIMEOUT=10000` (ms) + `sleep=30` -> tool_result `is_error:true`, content `MCP server "cardfight" tool "ping" timed out after 10s`. So a blocking `wait_for_turn`-style tool is OK; set `MCP_TOOL_TIMEOUT` above the max human think time if needed (default is long enough for >=60s).

## Other stream facts for the parser (Task 10)
- Line types seen: `system/init`, `system/thinking_tokens`, `assistant` (blocks: `thinking`, `text`, `tool_use` with `name` = `mcp__<server>__<tool>`, `input`, `caller`), `user` (block `tool_result`: `tool_use_id`, `content` string = JSON text of tool result, `is_error`), `rate_limit_event`, `tool_progress`, `result` (`subtype:"success"`, `stop_reason`, `total_cost_usd`, `usage`, `session_id`).
- Without `--include-partial-messages` each assistant message arrives as a whole line (not tested with partial flag).
- Tool result content is the text content of the MCP result (`{"r":"pong"}` here came from structured output; the text content `pong` was NOT what appeared, because go-sdk typed tools put the structured JSON into content). Beware when asserting tool-result text.
- `model: "sonnet"` resolves to `claude-sonnet-5-5`.
- Cost of tiny run ~ $0.015 (first, cold cache) down to ~$0.004.

## Corrections for Task 10
Plan's flag list is valid as-is; additions/changes:
```
env: CLAUDE_CODE_DISABLE_CLAUDE_MDS=1      # stops ~/.claude/CLAUDE.md (and project CLAUDE.md) leaking; pass rules via --append-system-prompt
     MCP_TOOL_TIMEOUT=<ms>                 # optional, only if tools block longer than default
args: -p "<prompt>" --output-format stream-json --verbose --model sonnet --tools ""
      --strict-mcp-config --mcp-config <.mcp.json> --allowedTools "mcp__cardfight__*"
      --settings "{\"alwaysThinkingEnabled\":true}" --setting-sources project --effort high
      [--resume <session_id>]
stdin: redirect from /dev/null (or provide prompt via stdin) to avoid 3s wait warning
```
- `--effort high` is REQUIRED to get thinking blocks (settings and `MAX_THINKING_TOKENS` alone give none); thinking text is empty/redacted, do not rely on it for display.
- Hooks need no extra handling (none leaked with `--setting-sources project`); `--settings` `disableAllHooks` was not needed.
- Take `session_id` from first `system/init` line.

## Task 10 smoke run (2026-11-19, one run)
Real server (`arena.exe -addr 127.0.0.1:49623 -runs <scratch>/runs`, built from `./cmd/arena`), `POST /api/matches` (`Content-Type: application/json`, human `balanced`, agent `aggro`). Launcher spawned `C:\Users\VuKy\.local\bin\claude.exe` (exec.LookPath finds the `.exe` directly; no `.cmd` shim on this machine) via `exec.Command`, no shell, `cmd.Dir = runs/<id>/agent`, stdin = null device, env `+CLAUDE_CODE_DISABLE_CLAUDE_MDS=1 MCP_TOOL_TIMEOUT=120000`. Exact args (`BuildArgs`):
```
-p "Bạn là người chơi 1. Gọi wait_for_my_turn và chơi tới hết ván." --output-format stream-json --verbose
--model sonnet --effort high --tools "" --strict-mcp-config --mcp-config .mcp.json
--allowedTools mcp__cardfight__* --settings {"alwaysThinkingEnabled":true} --setting-sources project
--append-system-prompt-file CLAUDE.md          [+ --resume <session_id> on restart]
```
- `--append-system-prompt-file` is a real (help-hidden) flag: `--append-system-prompt-file <missing>` fails with `Append system prompt file not found: <abs path>`. Used instead of `--append-system-prompt <content>`, so the ~32K Windows command-line limit does not apply. Relative path resolves against cwd.
- Go's Windows arg escaping kept `""` and the `--settings` JSON intact (init `tools` = only the 6 `mcp__cardfight__*` tools, `mcp_servers` cardfight `connected`, model `claude-sonnet-5-5`).
- Observed: init (session id captured) → `wait_for_my_turn` (human moved first, so it blocked) → after the human's `end_turn` over WS: `thinking` block (empty text, as expected) → visible Vietnamese text "Đối thủ chưa có lá nào trên field. Mình summon Dark Knight (ATK 8) ở stance Attack để lượt sau đánh mạnh." → `play{summon:2:attack, reason:…}` → `play{end_turn, reason:…}` → `wait_for_my_turn` again. Reasons landed in `log.jsonl`. So the system prompt from the file is followed and the user's `~/.claude/CLAUDE.md` did not show (no RTK/caveman behaviour).
- Tool results in this CLI version arrive as `content: [{"type":"text","text":…}]` (array), not a string as in the spike fixture; `ParseLine` handles both.
- Workdir held only `.mcp.json` and `CLAUDE.md`; `agent-stream.jsonl` and `log.jsonl` in the run dir. Killed after ~45 s (server + claude.exe force-killed; the in-process `Launcher.Close()` path is covered by unit tests).

## E2E 1 (2026-11-19, one real match)
Driver: throwaway Go WebSocket client (outside the repo, no browser: nobody could click). `arena.exe -addr 127.0.0.1:18431`, `POST /api/matches` human `balanced` vs agent `aggro`, human = seat 0 playing only from `legal` (attack, else summon in attack stance, else `end_turn`). Match `20261119-005238`: 8 turns, agent won (human HP 0, agent 30/30), 28 s wall time, 11 agent plays.

| check | result | evidence |
|---|---|---|
| `go test ./... -race` | PASS | all packages ok |
| Agent stream items seen over WS | PASS | kinds: init, thinking (3, empty text as expected), text (6), tool_use (16), tool_result (16), result |
| Every agent play has a reason | PASS | 11/11 agent events in `log.jsonl` carry `reason` |
| No illegal-action loops | PASS | 0 illegal-action errors in `agent-stream.jsonl`, 0 WS `error` messages |
| Reaches game_over | PASS | `game_over` seq 54, `hp_zero`, turn 8 |
| Kill claude.exe mid-match, then restart | PASS | after play #2 killed the arena's child claude.exe (found by `ParentProcessId` of arena.exe; two unrelated claude.exe left alone). UI got `agent_status {"state":"stopped","exit_code":4294967295}`; `restart_agent` gave `running`, new `init`, agent called `wait_for_my_turn` and played #3 to #11 |
| Review runs (status done) | PASS | `agent_status` `done`; review process finished (`submit_lessons` called once, no child claude left) |
| `agent/lessons.md` updated, history exists | PASS | 38 B to 4499 B; `agent/lessons.history/20261119-005238.md` holds the old text |
| Hidden hand never reached agent | PASS | human cards drawn but never summoned/destroyed: Shield Bearer (absent from `agent-stream.jsonl`), Berserker (present, but only as the agent's own draw/hand: its deck holds 3) |
| Reload mid-match (snapshot) | PARTIAL | driver got a `snapshot` on connect; no browser, so UI rendering and button enabling were not checked |

Issues seen:
- Agent called a non-existent tool `mcp__cardfight__end_turn` 5 times before using `play(action_id="end_turn")`; harmless, but the template lists `end_turn` among action ids in a way that looks like a tool (`AGT-001`).
- The `reason` is also attached to the opponent's `turn_start`/`draw` entries produced by the same `end_turn` apply; this was first noted as WS-only, but `match.Play` stamped it on every entry, so `log.jsonl` and `get_history` had it too (`WEB-002`, fixed).
- Agent restart took one extra `wait_for_my_turn` round trip; nothing lost.
- The UI itself (panel rendering, buttons) was not exercised: see `WEB-003`.
