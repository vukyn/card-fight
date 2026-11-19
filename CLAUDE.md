# CLAUDE.md — card-fight

Browser card game (1 vs 1): a human plays real time against a Claude agent. The agent is a
`claude` CLI child process, spawned per match, that plays only through MCP tools served by this
same binary. Module `github.com/vukyn/card-fight`, Go 1.27.4 (read `go.mod`). Runs on the owner's
own machine; never deployed.

Read first: `README.md` (run, flags, where files live; Vietnamese), `docs/TECHNICAL_OVERVIEW.md`
(packages, data flow, MCP tools, exact CLI invocation), `docs/HowToPlay.md` (rules), `TODO.md`
(open and finished work). Design spec + plan: `docs/superpowers/`. CLI behaviour notes:
`docs/notes/claude-cli-spike.md`.

## What it is / isn't

- **Is**: a standalone Go binary — stdlib `net/http`, `github.com/coder/websocket` for the UI,
  `github.com/modelcontextprotocol/go-sdk` for the agent seat, `gopkg.in/yaml.v3` for cards and
  decks, and a legacy vanilla-JS UI in `web/` embedded with `go:embed` (no build step, no npm),
  being replaced by `ui/` (see next bullet).
- **In transition**: the UI is moving to `ui/` (React 19 + Chakra v3 + Storybook, dark-only duel
  table; conventions in `docs/frontend-structure.md` + `docs/chakra-v3.md`). `web/` keeps serving
  the game until phase 2 ends. `make web` (Vite), `make storybook`, `make build-storybook` (tsc +
  build + every story rendered headless; first run needs
  `cd ui && npx playwright install chromium-headless-shell`), `make test-web`. Storybook binds
  127.0.0.1; phase 2's Vite dev server must also bind 127.0.0.1 and proxy only `/api` and `/ws`,
  never `/mcp`.
- **Isn't**: a platform clean-arch service. No `internal/domains`, no DI, no DB, no kuery, no
  Chakra/React in `web/` (React/Chakra live only in `ui/`, until phase 2 ends), no fly.toml. The platform service conventions do not apply here.

## Layout

```
cmd/arena/            flags, loopback check, wiring, graceful shutdown
internal/engine/      pure rules: New, LegalActions, Apply, View(seat); no I/O; constants in Ruleset; phase state machine in phase.go (`enterPhase` is the single phase-transition point)
internal/cards/       loads and validates YAML cards and decks
internal/match/       one live match: engine + seats (human 0, agent 1), log.jsonl, update fan-out
internal/server/      REST + WebSocket for the UI, serves web/, Host allowlist
internal/mcpserver/   MCP streamable-HTTP adapter at /mcp/{matchID} (server name `cardfight`)
internal/agent/       spawns/restarts `claude`, parses stream-json, builds the agent workdir,
                      post-game review, FileLessons (agent/lessons.md)
web/                  index.html, app.js, style.css (embedded)
data/cards, data/decks  card and deck YAML (decks are 30 cards)
agent/strategy.md     hand-written strategy, merged into the agent prompt
agent/lessons.md      lessons the agent writes itself (see invariants)
runs/<match-id>/      per-match logs + the agent workdir (gitignored)
```

## Commands

```bash
make run          # go run ./cmd/arena  -> http://127.0.0.1:8080
make test         # go test ./cmd/... ./internal/...
go test ./cmd/... ./internal/... -race   # never ./... : ui/node_modules ships a Go package (flatted)
mprocs            # repo-local mprocs.yaml: run (autostart) + test
```

Playing needs the `claude` CLI installed and logged in with a subscription (no API key). Each
match spends subscription quota: one play session plus one review session.

## Invariants — do not weaken without an explicit owner decision

**Loopback is the security boundary.** Nothing else authenticates the MCP endpoint.

- **Loopback-only listener.** `loopbackURL` (`cmd/arena/main.go:25`) refuses any `-addr` host
  other than `127.0.0.1`, `localhost` or `::1` — including `""`, `0.0.0.0` and `::`. The process
  exits with code 2 instead of listening.
- **Host allowlist.** `hostAllowList` (`internal/server/server.go:206`) wraps the whole mux and
  answers 403 unless the Host is `127.0.0.1`, `localhost` or `::1`. It is the DNS-rebinding
  defence; it also covers `/mcp/`.
- **WebSocket same-origin.** `websocket.Accept(w, r, nil)` (`internal/server/ws.go:88`) keeps
  coder/websocket's default Origin check (Origin host must equal Host). Never pass
  `InsecureSkipVerify` or broad `OriginPatterns`. `TestWSRejectsForeignOrigin` guards it.
- **JSON content-type CSRF guard.** `POST /api/matches` rejects any Content-Type other than
  `application/json` with 415 (`internal/server/server.go:120`), so a cross-site HTML form
  cannot start a match. Its body is capped at 64 KiB (`maxCreateBody`, 413 above it).
- **`/mcp/` is unauthenticated by design.** The loopback listener plus the Host allowlist are
  its only protection. ⚠️ Any change that binds off loopback (multiplayer, LAN play, a deploy)
  must add real auth to `/mcp/` first — anyone who can reach it can play the agent's seat and
  overwrite `agent/lessons.md`.

**The agent child stays sandboxed.** The CLI args are built in `internal/agent/workdir.go:118`:

- `--tools ""` — no built-in tools (no file, shell or web access). The agent cannot read logs,
  the opponent's hand or deck order; it sees only what `View(seat)` exposes.
- `--strict-mcp-config --mcp-config .mcp.json` — only the generated MCP config is loaded; user
  or project MCP servers are ignored.
- `--allowedTools "mcp__cardfight__*"` — only this game's tools.
- env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1` keeps the user's own `CLAUDE.md` out of the prompt.

Never widen any of these. A test asserts the empty `--tools` argument survives the command line.

**Hidden information.** Every action goes through `engine.Apply`, which rejects anything not in
`LegalActions`; the UI and MCP never evaluate rules. MCP results are filtered through
`View`/`ViewEvents` for the agent's seat, and WS messages through the human's seat, so neither
side sees the other's draws. `TestNoLeakAcrossTools` guards the MCP side.

**`agent/lessons.md` is written at runtime and read back into the next prompt.** After game over
the launcher resumes the session with a review prompt; the agent calls `submit_lessons`, which
`FileLessons.Write` saves atomically (temp file + rename) after copying the old text to
`agent/lessons.history/<match-id>.md` (gitignored). The next match's workdir merges
`strategy.md` + `lessons.md` into its generated `CLAUDE.md`. So:

- `agent/lessons.md` is a **tracked** file that changes when you play. Review its diff before
  committing; do not commit a play session's lessons by accident.
- Its content is model-written text that becomes prompt input. `submit_lessons` caps it at
  1500 words and 16 KiB (`maxLessonsWords`, `maxLessonsBytes` in `internal/mcpserver/tools.go`)
  and only accepts it after game over. Keep both caps.

**Deterministic shuffle.** `internal/engine/game.go` seeds `math/rand/v2` PCG from the match
seed on purpose: a seed reproduces a match, and tests pick seeds for a known first player. It is
not a security token, so do not switch it to `crypto/rand` (the line carries a `#nosec G404`).

**File permissions.** Runtime files (`runs/`, lessons, agent workdir) are created `0o750` for
directories and `0o600` for files.

## Gotchas

- One match at a time. A second `POST /api/matches` gets 409 unless `force` is set, which stops
  the running agent (or a running review) and closes the old match.
- If the `claude` process dies mid-match the UI shows `stopped` with a restart button (resumes
  the session). Restart is refused once the match is over, on purpose.
- The CLI returns `thinking` blocks redacted, so the agent panel shows only visible text and the
  `reason` sent with each move.
- `internal/agent/testdata/fakeclaude` is a stand-in `claude` binary used by the launcher tests.
