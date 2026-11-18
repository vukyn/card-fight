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
