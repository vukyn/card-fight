# CLAUDE.md — card-fight

Browser card game (1 vs 1): a human plays real time against a Claude agent. The agent is a
`claude` CLI child process, spawned per match, that plays only through MCP tools served by this
same binary. Module `github.com/vukyn/card-fight`, Go 1.27.4 (read `go.mod`). Runs on the owner's
own machine; never deployed.

## Where things are documented

| file | what |
|---|---|
| `README.md` | run, flags, where files live (Vietnamese) |
| `docs/TECHNICAL_OVERVIEW.md` | packages, data flow, MCP tools, exact CLI invocation |
| `docs/HowToPlay.md` | the rules for players; `HowToPlayDialog` repeats it, so **a rule change edits both** |
| `docs/mechanics.md` | engine reference: every keyword, card type, window, chain, counter and card-group rule |
| `docs/lua-api.md` | the card-effect Lua API (hooks, calls, where each is allowed, load errors) |
| `docs/ui-keys.md` | UI serving, `/api/cards` fields, card data rules (names, `text_en`, art), every keyboard model |
| `TODO.md` | open work by code (`AREA-NNN`); full record of a finished item in `docs/decisions.md` under the same code |
| `docs/superpowers/` | design specs + plans |
| `docs/card-design.md` | card design method, checklist, the register of every mechanic (update it when a card list is fixed or a card ships); skill `.claude/skills/card-design` |
| `docs/card-watchlist.md` | shipped cards suspected weak, dead or stuck in hand, with the evidence from lessons and play, before a `TODO.md` item |
| `docs/notes/claude-cli-spike.md` | CLI behaviour notes |
| `docs/frontend-structure.md`, `docs/chakra-v3.md` | UI conventions |

**Keep this file small** (Claude Code warns above ~40 KB). A new feature's details go to `docs/mechanics.md`,
`docs/lua-api.md` or `docs/ui-keys.md` and its record to `docs/decisions.md`; this file only gains a line for a
new **invariant**, layout entry, command or gotcha.

## What it is / isn't

- **Is**: a standalone Go binary — stdlib `net/http`, `github.com/coder/websocket` for the UI,
  `github.com/modelcontextprotocol/go-sdk` for the agent seat, `gopkg.in/yaml.v3` for cards and decks,
  `github.com/vukyn/kuery` + Bun over SQLite (modernc, pure Go) for accounts. The UI is `ui/` (React 19 +
  Chakra v3 + Vite + Storybook, dark-only duel table), built into the binary with `go:embed` via `internal/web`.
  **`make build-web` must run before `go build`** (or use `make build`); a fresh checkout has only
  `internal/web/dist/.gitkeep`, which still compiles and tests (the server then has no UI to serve).
- **Isn't**: a platform clean-arch service. No `internal/domains`, no DI, no fly.toml. The only DB is a small
  SQLite file (`state/cardfight.db`: accounts, sessions, collections, wallets, decks) opened through kuery.
  React/Chakra live only in `ui/`. The platform service conventions do not apply here.

## Layout

```
cmd/arena/            flags, loopback check, wiring, graceful shutdown
cmd/factiondoc/       regenerates the shipped-cards block of docs/factions/*.md
cmd/thumbs/           `make thumbs`: one committed 256 px webp per art file in data/cards/images/thumbs (WEB-030)
internal/engine/      pure rules: New, LegalActions, Apply, View(seat); no I/O; constants in Ruleset; phase state machine in phase.go (`enterPhase` is the single phase-transition point; the game starts in `setup`)
internal/cards/       loads and validates YAML cards and decks
internal/effects/     card effects: Lua scripts (gopher-lua) in a sandbox, behind engine.Effects
internal/match/       one live match: engine + seats (human 0, agent 1), log.jsonl, update fan-out, hidden-card masking
internal/server/      REST + WebSocket for the UI, card list + images, SPA fallback, Host allowlist
internal/shop/        pack loading + roll (packs from data/packs)
internal/collection/  per-account owned printings + wallet; Buy = one transaction (balance check, charge, add pulls)
internal/decks/       per-account named decks; rules via cards.BuildDeck, ownership checked on save and at match start (Resolve)
internal/store/       SQLite (kuery bun/db) + migrations: `store.Open(dir)` -> `<dir>/cardfight.db`
internal/auth/        accounts and sessions: argon2id passwords, session tokens stored as SHA-256 only, 30 days
internal/chat/        the banter chat (a second, sandboxed Claude)
internal/web/         go:embed of the built UI (dist/ is gitignored except .gitkeep)
internal/mcpserver/   MCP streamable-HTTP adapter at /mcp/{matchID} (server name `cardfight`)
internal/agent/       spawns/restarts `claude`, parses stream-json, builds the agent workdir, post-game review, FileLessons
internal/proctree/    starts a child so killing it ends its whole process tree (unix: process group; windows: Job Object)
state/                SQLite database dir, flag `-state` (gitignored)
ui/                   React UI source (Vite -> ui/dist -> internal/web/dist by build-web)
data/cards, data/decks  card and deck YAML (decks are 20-30 cards, `Ruleset.DeckMin`/`DeckMax`, each seat its own size (`RUL-033`); at most `cards.MaxCopies` = 3 copies of a card, printings counted together)
data/limits.yaml      limit list `limits: {<card id>: 1 | 2 | ban}`; `LoadDecks` refuses a deck over it, startup stops
data/cards/effects    card effect scripts (.lua), named by a card's `effects.script`
data/cards/art        one prompt record per art file (`<card_id>.md`), added in the same commit as the image
data/packs            pack YAML (shop packs and their roll tables)
agent/strategy.md     hand-written strategy, merged into the agent prompt
agent/lessons/        lessons the agent writes itself, one file per scope (see invariants)
runs/<match-id>/      per-match logs + the agent workdir (gitignored)
```

## Commands

```bash
make run          # go run ./cmd/arena  -> http://127.0.0.1:8080 (serves the last build-web output)
make build-web    # npm ci + vite build, moved to internal/web/dist (before go build)
make build        # build-web, then go build -o bin/arena ./cmd/arena
make web          # Vite dev server on 127.0.0.1:5173; needs `make run` beside it
make test         # go test ./cmd/... ./internal/...
make faction-docs # regenerate docs/factions/*.md card blocks (TestFactionDocsUpToDate fails on drift)
make thumbs       # data/cards/images/thumbs/*.webp, committed; run after adding or changing art (needs cwebp; TestEveryArtHasThumb)
make test-web     # ui unit tests (vitest)
make storybook    # Storybook on 127.0.0.1:6006
make build-storybook  # tsc + build + every story rendered headless; first run needs
                      # `cd ui && npx playwright install chromium-headless-shell`
go test ./cmd/... ./internal/... -race   # never ./... : ui/node_modules ships a Go package (flatted)
mprocs            # repo-local mprocs.yaml: run, test, storybook, ui (none autostart)
```

Playing needs the `claude` CLI installed and logged in with a subscription (no API key). Each match spends
subscription quota: one play session plus one review session.

Adding a card moves pins: `TestShippedDataLoads` (pool count), faction / price / keyword pins in `internal/cards`,
the agent-text golden (`UPDATE_GOLDEN=1 go test ./internal/cards/ -run TestAgentTextUnchanged`, **only with the
owner's approval**), `make faction-docs`, `data/cards/GLOSSARY.md` for a new keyword or counter.

## Invariants — do not weaken without an explicit owner decision

**Loopback is the security boundary.** The MCP endpoint adds only a per-match bearer token (`SRV-003`).

- **Loopback-only listener.** `loopbackURL` (`cmd/arena/main.go`) refuses any `-addr` host other than
  `127.0.0.1`, `localhost` or `::1` — including `""`, `0.0.0.0` and `::`. The process exits with code 2.
- **Host allowlist.** `hostAllowList` (`internal/server/server.go`) wraps the whole mux and answers 403 unless the
  Host is `127.0.0.1`, `localhost` or `::1`. It is the DNS-rebinding defence; it also covers `/mcp/`.
- **WebSocket same-origin.** `websocket.Accept(w, r, nil)` (`internal/server/ws.go`) keeps coder/websocket's default
  Origin check (Origin host must equal Host). Never pass `InsecureSkipVerify` or broad `OriginPatterns`
  (`TestWSRejectsForeignOrigin`).
- **JSON content-type CSRF guard.** `POST /api/matches` rejects any Content-Type other than `application/json` with
  415 (`handleCreate`), so a cross-site HTML form cannot start a match. Body capped at 64 KiB (`maxCreateBody`, 413).
- **`/mcp/{id}` takes a per-match bearer token** (`SRV-003`). `match.New` draws 32 bytes from `crypto/rand`
  (`MCPToken`, 64 hex chars); the agent's `.mcp.json` (0600) carries it as `"headers": {"Authorization": "Bearer
  <token>"}`; the handler (`internal/mcpserver/tools.go`) answers 404 for an unknown id and 401 unless the header is
  exactly that token (`CheckMCPToken`, constant time). **Never log the token.** It keeps other local processes off the
  agent's seat and off `submit_lessons`; it is not a login. ⚠️ Any change that binds off loopback (multiplayer, LAN,
  a deploy) needs real auth and TLS first: the token travels in clear over plain HTTP.

**Accounts** (`ACC-001`). `requireSession` (`internal/server/auth.go`) sits between `hostAllowList` (outermost) and the mux.

- **Gated:** every `/api/` route except `/api/auth/`, and `/ws/`. Without a valid `cf_session` they answer 401
  `{"error":"Chưa đăng nhập"}`; a WebSocket is refused before `websocket.Accept`. The path is cleaned before the
  check (`gated`). A valid session puts the user in the request context (`userFrom`).
- **Public:** `/api/auth/register|login|logout|me`, the UI files and SPA fallback, `/cards/img/`, and **`/mcp/`,
  deliberately not session-gated** (the agent sends its match's bearer token instead).
- **Cookie** `cf_session`: `HttpOnly`, `SameSite=Strict`, `Path=/`, `Max-Age=2592000` (`auth.SessionTTL`), never
  `Secure` (plain-HTTP loopback). Logout always clears it and answers 204.
- **Stored hashed:** passwords as argon2id, session tokens only as SHA-256; neither plaintext is stored or logged.
  Unknown-user logins verify against a dummy hash (`auth.New`), so they cost the same as a wrong password.
- The auth POSTs keep the 415 content-type guard and the 413 `maxCreateBody` cap.
- A nil `Config.Auth` disables the gate (tests only; `cmd/arena` always sets it). Server tests log in through
  `serve(t, s)` (`internal/server/auth_test.go`).
- **UI on a lost session:** a REST 401 outside `/api/auth/` calls `notifyUnauthorized` and drops to the login screen;
  on every WebSocket `lost`, `useMatch` calls `checkSession` (`GET /api/auth/me`): null logs out, a failed check
  (server down) logs nobody out (`WEB-013`).

**Collection** (`COL-004`, `COL-007`). `data/packs/bas_booster.yaml` costs `price: 100`. Opening a pack is one transaction (`Buy`): balance >= price, else 402
`Không đủ tiền để mở gói` with nothing saved; then charge and add every pull. A new account's wallet opens at
`collection.StarterBalance` (1000) **inside the transaction that creates the user** (`auth.Service.OnRegister` ->
`collection.GrantStarter`; a hook error rolls the account back; `ON CONFLICT DO NOTHING`, never a top-up). A nil
`Config.Collection` saves nothing (tests only).

**Decks** (`COL-002`). `internal/decks`, routes `/api/my-decks*`. Deck rules are one implementation, `cards.BuildDeck`.
Ownership (per card and printing) is checked **on save and again on match start** (`Resolve`). An account deck is
`my:<id>`, accepted for the **human seat only** (`agent_deck: "my:<id>"` is 400 `unknown deck`); another account's
id is 404 / `unknown deck`. Sentinels are English; only the server maps them to Vietnamese. POST/PUT/DELETE keep the
415 and 413 guards. A nil `Config.Decks` means shipped decks only (tests only).

**The agent child stays sandboxed.** CLI args are built by `BuildArgs` (`internal/agent/workdir.go`):

- `--tools ""` — no built-in tools (no file, shell or web access); it sees only what `View(seat)` exposes.
- `--strict-mcp-config --mcp-config .mcp.json` — only the generated MCP config is loaded.
- `--allowedTools "mcp__cardfight__*"` — only this game's tools.
- env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1` keeps the user's own `CLAUDE.md` out of the prompt.

Never widen any of these. A test asserts the empty `--tools` argument survives the command line.

- **The banter chat runs a second, separate Claude** (`AGT-008`, `BuildArgs` in `internal/chat/runner.go`):
  `-p --no-session-persistence --output-format text --model haiku --tools "" --strict-mcp-config --mcp-config
  .mcp.json --setting-sources project --system-prompt <fixed>`, prompt on stdin, env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`,
  cwd `runs/<id>/chat/` holding only an empty `{"mcpServers":{}}` (if that dir cannot be prepared, calls are skipped,
  never run in the process cwd). No tools, no MCP server, no `--allowedTools`, no `--resume`, no session files; detached
  when its match is replaced; 30 s timeout, one call at a time, at most 3 replies per turn. Its prompt is built from the
  human seat's `History` + the chat (player text framed as untrusted) + both fields as the human's `View` shows them
  (face-down cards only counted, `AGT-021`), never the agent's `View` or hand. **The playing
  agent never receives chat**: chat is not in entries, `History`, `View`, MCP results or `log.jsonl` (it goes to
  `runs/<id>/chat.jsonl`), and `agent`/`mcpserver` do not import `internal/chat` (`TestChatNeverReachesPlayingAgent`).
  Keep the chat sandbox at least as strict as the agent's.

**Hidden information.**

- Every action goes through `engine.Apply`, which rejects anything not in `LegalActions` (the one exception is
  `concede`, `RUL-023`: accepted from either seat whenever `Game.CanConcede`, never listed); the UI and MCP never
  evaluate rules. MCP results are filtered through `View`/`ViewEvents` for the agent's seat, WS messages through the
  human's seat, so neither side sees the other's draws (`TestNoLeakAcrossTools`). The agent reads and writes English
  only (`AGT-016`).
- **Decisions are public by default** (`EFX-002`): the open decision (decider, source card, options) and the
  `decision` events reach both seats, carrying only public data. An option's `card` is part of the options.
- **A private step** (`ctx.offer{ private = true }`) names hand or deck cards: the decider sees the options, the other
  seat sees the decision with `options: []`. The Engine never serialises `Decision.Step`. The answer event carries the
  chosen `label` / `label_en` (the opponent learns only what the answer reveals). **A private step always opens while a
  slot is free, even with nothing to pick** (only `Bỏ qua`), so opening it reveals nothing about hand or deck. Card ids
  stay <= 27 chars so `card:<id>` fits the 32-char option-id cap.
- **The chain window and the third-summon window open on public facts only** (`RUL-030`, `EFX-078`): a non-empty hand and an unused hand-trap mark, never what the hand holds. The opponent sees the window open with `options: []`; a `hand:<idx>` answer is published as `hand` and the `hand_trap` event names the card, so the hand index never reaches a public event, the agent panel or MCP history. The same holds for the third-summon window (a firable `opp_third_summon` trap, or a non-empty hand and an unused mark; its `hand:<idx>` answer reads `hand` too). A skip-only window is auto-skipped by the server, for both seats, inside the play that opened it (`autoSkipLocked`).
- **Face-down cards**: nothing may let the other seat (view, event, MCP result, Lua) learn a face-down id or name before
  it fires or leaves the field, except an explicit, logged exposure (`EFX-063`). Details in `docs/mechanics.md`.
- **The agent's own hidden cards are masked in what the human reads** (`AGT-010`, `AGT-012`..`AGT-015`, `AGT-017`).
  The prompt asks the agent never to name its unplayed hand, deck or face-down cards; the server enforces it:
  `match.(*Match).MaskHidden` replaces, while the game is not over, every hidden name of the agent with `[lá ẩn]`
  (`match.HiddenMark`). Hidden = the agent's hand, its deck (`AGT-022`) and face-down Phép/Bẫy minus every name public
  on the table. Masked = each full name and id as a whole token (case-insensitive), each distinctive name word (3+
  letters, not part of a public name, not in `genericNameWords`), and the full `name_vi` (diacritic- and case-insensitive, via
  `Match.SetNamesVI`). `playLocked` stores each `play` reason masked against the state **after** the action (a card set
  by `set:` stays masked even when a copy is public); WS entries, the human's `History`, `log.jsonl` and the chat prompt
  read it masked, the agent's own seat reads it raw (`Entry.raw`, `seatReason`). `Launcher.pump` publishes every stream
  item through `maskItem`; `runs/<id>/agent-stream.jsonl` keeps the raw line. **Re-masked on reveal** (`AGT-013`): after
  every `playLocked`, `remaskLocked` re-masks every reason and panel item holding `[lá ẩn]` against the state now and
  sends `entry_patch` / `agent_patch {index}`; everything shows after game over. `log.jsonl` keeps the reason as masked.
  The agent's MCP `legal` names each hand action's card, and `play` takes an optional `card` guard checked under the
  match lock (`match.PlayGuarded`); the human's `legal` is unchanged.
- **The agent panel never shows a tool result's payload** (`WEB-004`, `ParseLine` in `internal/agent/stream.go`): a
  `tool_result` is forwarded with empty text; an error keeps only its message before ". Legal:" with `choose:` ids masked
  (`errorSummary`, 200 runes).

**`agent/lessons/` is written at runtime and read back into the next prompt** (`AGT-019`). One file per scope:
`general.md`, `as-<agent deck key>.md`, `vs-<faction id>.md`. The server sets the match's `match.LessonScopes` at creation
(`AsDeck` = the agent's deck key, `VsFaction` = `match.MainFaction` of the human deck, `mixed` when it has no faction).
The next workdir merges `strategy.md` + `general` + `as-<deck>` + `vs-<faction>` into its generated `CLAUDE.md`, so the
prompt grows with decks and factions, not with games. After game over the launcher resumes the session with a review
prompt that shows each file with numbered lines; the agent calls `submit_lessons` once with `general`, `as_deck`,
`vs_faction`, each a list of line edits (`add` / `replace` / `delete` with a required `why`; `replace` / `delete` quote the line's first words in `old`, `AGT-027`; a line not named stays word
for word; empty = keep that file; `AGT-024`), and the result `ScopedLessons.Write` saves atomically (temp + rename) after copying each old text to
`agent/lessons.history/<match-id>-<scope>.md` (gitignored). So:

- They are **tracked** files that change when you play. Review their diff before committing; never commit a play
  session's lessons by accident.
- They are model-written text that becomes prompt input. `submit_lessons` caps each file (`general` 1500 words,
  `as_deck` / `vs_faction` 800 (`AGT-025`): `match.GeneralLessonsWords`, `match.ScopedLessonsWords`) and 16 KiB (`maxLessonsBytes`,
  `internal/mcpserver/tools.go`), only after game over and once per file per match (a refused field may be resent; `AGT-025`), refuses a field whose scope the match lacks, a
  malformed edit or a `general` line opening with a game label `gNN` (`applyLessonEdits`, `AGT-026`), checks every field before writing any, and refuses a text under 60% of that file's old word count once it holds a third of its cap
  (`lessonsShrinkRefusal`, `AGT-018`). Keep all of these. Scope stems are checked (`^[a-z0-9_]{1,40}$` keys) before they
  become a path.
- `agent/lessons/games.md` (`AGT-020`) is the game log: at game over `Launcher.review` appends one line per match
  (`gameLine`: decks, the human deck's main faction, result, turn, reason; `ScopedLessons.AppendGame`, idempotent by match
  id). It is tracked too, never in the prompt, and `submit_lessons` cannot write it.
- The read-only MCP tool `search_lessons(query)` (`internal/mcpserver/search_lessons.go`, any time, play or review) lists
  the lesson files, returns one by name, or the lines containing a word, at most 40 lines / 8 KiB. It reads **only** the
  lesson files and the game log, never a log of a match or anything hidden.
- The read-only MCP tool `my_decklist` (`internal/mcpserver/my_decklist.go`, any time; `AGT-022`) and the prompt's
  "Your deck" section give the agent its **own** deck: the list as the match started (`Match.AgentStartDeck`, fixed at
  `match.New`) and, in the tool, what the deck holds now, as counts sorted by name then id (`Game.DeckContents`), never
  the deck order and never the opponent's deck.

**Deterministic shuffle.** `internal/engine/game.go` seeds `math/rand/v2` PCG from the match seed on purpose: a seed
reproduces a match, and tests pick seeds for a known first player. It is not a security token; do not switch it to
`crypto/rand` (the line carries `#nosec G404`). Every random engine pick (shuffles, random hand positions, steals)
draws from `g.rng`.

**Match opening** (`RUL-008`, `RUL-027`, `RUL-028`). `engine.New` stops in `PhaseSetup` (turn 0, no hands) after
`game_start`, `shuffle` (seat 0, then 1) and `coin_toss`. Only the toss winner acts, with `order:first` /
`order:second`; the answer deals `StartHand` (4) alternately from the first player. Then both players answer
`redraw` / `keep` (type `opening`, once, free, at the same time; `Game.CanAct(p)`); each answer emits `opening_choice`
with no detail, the choice stays sealed until both answered, then the first player's resolves first and turn 1 starts.
Views carry `opening {decided, opponent_decided}`; the agent panel shows `[Claude đang chọn ở bước mở màn]` meanwhile.
The winner's pick is the `g.rng.IntN(2)` draw that used to pick the first player, so RNG order is unchanged.
Timeouts play `keep`. Everything goes through `Apply`, so seed + log replays a match. Tests outside the engine start a
game with `enginetest.Start(t, g)`. The UI (`CoinToss`) reads `coin_toss` / `order` and `legal`; it never computes either.

**Card effects run in a Lua sandbox** (`EFX-001`; API in `docs/lua-api.md`). Scripts run inside the game server,
inside `match.Play`'s lock (`internal/effects/sandbox.go`, `effects.go`):

- **Threat model.** It guards against accidents and keeps matches deterministic and hidden information safe. It does
  **not** defend against a malicious script (long builtins, huge strings can hang or exhaust a match). Scripts are repo
  files under `data/cards/effects/` that only the owner writes; the agent, MCP and the UI cannot add or change them.
- **Fresh state per call:** a new `*lua.LState` (`SkipOpenLibs: true`) per hook call; scripts compiled once at load to
  `*lua.FunctionProto`; no state survives between calls or matches.
- **Opened:** `base`, `table`, `string`, `math`. **Never opened:** `os`, `io`, `package`, `debug`, `channel`,
  `coroutine`. **Removed:** `dofile`, `loadfile`, `load`, `loadstring`, `require`, `module`, `collectgarbage`,
  `getfenv`, `setfenv`, `newproxy`, `print`, `_printregs`, `math.random`, `math.randomseed` (no randomness or clock).
- **Deadline:** 1,000,000 VM instructions per call and at load (`instructionBudget`, `internal/effects/budget.go`,
  deterministic), plus a 1 s wall-clock backstop (`callTimeout`); checked between VM instructions only. A script error
  or the budget stops that effect only: actions taken stand, the error is logged with the card id, the match goes on.
- **Scripts get no engine state, hand list, deck order or RNG** beyond the narrow calls in `docs/lua-api.md`.
- Widening the API or the triggers, or opening `os`/`io`/a loader, needs an owner decision.

**Card data rules** (details in `docs/ui-keys.md`). Card names are English with a required `name_vi` (display only:
never in `engine.Card`, a view, an MCP result or the prompt). Every new card ships a `text_en` beside every `text`
and names other cards only through `{card:<id>}`. An environment with an `effects` block may have no aura (`environment:` omitted or empty); an environment with `lock` needs neither aura nor effects; without effects or lock it still needs atk and/or def (`TestEnvironmentWithoutAuraLoads`, `TestEnvironmentWithoutAuraOrEffectsFails`). The agent-text golden
(`internal/cards/testdata/agent_text.golden.json`) is regenerated only with the owner's approval.

**Engine design rule** (owner): the same rule with another number is card data, not a script; a per-card extra is an
optional Lua hook at an engine-owned moment, added only when a card needs it.

**File permissions.** Runtime files (`runs/`, lessons, agent workdir) are created `0o750` for directories and `0o600`
for files, `state/cardfight.db` included (chmod after open in `store.Open`).

## Gotchas

- One match at a time. A second `POST /api/matches` gets 409 unless `force` is set, which stops the running agent (or
  review), closes the old match and drops it (`SRV-001`); a closed match answers `match.ErrClosed`. The old agent is
  stopped **outside** `s.mu` (`SRV-002`, `takeForced`; `createMu` is taken before `s.mu`). Match ids are the creation
  second, de-duplicated against the map and existing `runs/<id>/` dirs.
- If the `claude` process dies mid-match the UI shows `stopped` with a restart button (resumes the session). After game
  over, Restart only re-runs a review that ended without `submit_lessons` saving (`AGT-005`, `Match.LessonsSaved`).
- The CLI returns `thinking` blocks redacted: the agent panel shows only visible text and each move's `reason`.
- Killing `claude` kills its whole process tree (`AGT-004`, `internal/proctree`); `WaitDelay` (2 s) stops `Wait`
  hanging on a stdout a survivor still holds (a `claude.cmd` -> node wrapper would otherwise orphan the real process).
- `internal/agent/testdata/fakeclaude` is a stand-in `claude` for the launcher tests;
  `FAKECLAUDE_GRANDCHILD=<file>` makes it start a `sleep 30` sharing its stdout.
- The human seat has a 45 s timer on every open decision (`DecisionTimeout`, `internal/match`): it plays `skip`, or the
  first option when there is none (`timeoutAnswer`). The agent seat is timed only with `-agent-turn-timeout`.
- Card YAML scripts and images are opened through `os.Root` with bare file names only.
- UI text lives in `ui/src/i18n` (`vi.ts` source, `en.ts` twin, `resources.test.ts` guard); server error bodies carry `code` (`internal/server/errors.go`).
