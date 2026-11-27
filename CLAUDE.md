# CLAUDE.md — card-fight

Browser card game (1 vs 1): a human plays real time against a Claude agent. The agent is a
`claude` CLI child process, spawned per match, that plays only through MCP tools served by this
same binary. Module `github.com/vukyn/card-fight`, Go 1.27.4 (read `go.mod`). Runs on the owner's
own machine; never deployed.

Read first: `README.md` (run, flags, where files live; Vietnamese), `docs/TECHNICAL_OVERVIEW.md`
(packages, data flow, MCP tools, exact CLI invocation), `docs/HowToPlay.md` (rules), `TODO.md`
(open work, plus one line per finished item; the full record of a finished item is in
`docs/decisions.md` under the same code). Design spec + plan: `docs/superpowers/`. CLI behaviour notes:
`docs/notes/claude-cli-spike.md`.

## What it is / isn't

- **Is**: a standalone Go binary — stdlib `net/http`, `github.com/coder/websocket` for the UI,
  `github.com/modelcontextprotocol/go-sdk` for the agent seat, `gopkg.in/yaml.v3` for cards and
  decks, `github.com/vukyn/kuery` + Bun over SQLite (modernc, pure Go) for accounts. The UI is `ui/` (React 19 + Chakra v3 + Vite + Storybook, dark-only duel table;
  conventions in `docs/frontend-structure.md` + `docs/chakra-v3.md`), built into the binary with
  `go:embed` via `internal/web`. **`make build-web` must run before `go build`** (or use
  `make build`); a fresh checkout has only `internal/web/dist/.gitkeep`, which still compiles
  and tests (the server then has no UI to serve).
- **Isn't**: a platform clean-arch service. No `internal/domains`, no DI, no fly.toml. The only
  DB is a small SQLite file (`state/cardfight.db`: accounts, sessions, collections, wallets, decks) opened through kuery. React/Chakra live only in `ui/`. The platform service conventions do not apply here.

## Layout

```
cmd/arena/            flags, loopback check, wiring, graceful shutdown
internal/engine/      pure rules: New, LegalActions, Apply, View(seat); no I/O; constants in Ruleset; phase state machine in phase.go (`enterPhase` is the single phase-transition point; the game starts in `setup`, see Match opening)
internal/cards/       loads and validates YAML cards and decks
internal/effects/     card effects: Lua scripts (gopher-lua) in a sandbox, behind engine.Effects
internal/match/       one live match: engine + seats (human 0, agent 1), log.jsonl, update fan-out
internal/server/      REST + WebSocket for the UI, card list + images, SPA fallback, Host allowlist
internal/shop/        pack loading + roll (packs from data/packs)
internal/collection/  per-account owned printings + wallet; Buy = one transaction (balance check, charge, add pulls)
internal/decks/       per-account named decks; rules via cards.BuildDeck, ownership checked on save and at match start (Resolve)
internal/store/       SQLite (kuery bun/db) + migrations: `store.Open(dir)` -> `<dir>/cardfight.db`
internal/auth/        accounts and sessions: argon2id passwords, session tokens stored as SHA-256 only, 30 days
state/                SQLite database dir, flag `-state` (gitignored)
internal/web/         go:embed of the built UI (dist/ is gitignored except .gitkeep)
internal/mcpserver/   MCP streamable-HTTP adapter at /mcp/{matchID} (server name `cardfight`)
internal/agent/       spawns/restarts `claude`, parses stream-json, builds the agent workdir,
                      post-game review, FileLessons (agent/lessons.md)
internal/proctree/    starts a child so killing it ends its whole process tree (unix: own process group;
                      windows: Job Object); the agent launcher and the chat runner start `claude` through it
ui/                   React UI source (Vite -> ui/dist -> internal/web/dist by build-web)
data/cards, data/decks  card and deck YAML (decks are 30 cards, at most `cards.MaxCopies` = 3 copies of a card, printings counted together)
data/limits.yaml      limit list: `limits: {<card id>: 1 | 2 | ban}` lowers a card below 3 (missing file = none); `LoadDecks` refuses a deck over it, startup stops (`RUL-010`)
data/cards/effects    card effect scripts (.lua), named by a card's `effects.script`
data/packs            pack YAML (shop packs and their roll tables)
agent/strategy.md     hand-written strategy, merged into the agent prompt
agent/lessons.md      lessons the agent writes itself (see invariants)
runs/<match-id>/      per-match logs + the agent workdir (gitignored)
```

## Commands

```bash
make run          # go run ./cmd/arena  -> http://127.0.0.1:8080 (serves the last build-web output)
make build-web    # npm ci + vite build, moved to internal/web/dist (before go build)
make build        # build-web, then go build -o bin/arena ./cmd/arena
make web          # Vite dev server on 127.0.0.1:5173; needs `make run` beside it
make test         # go test ./cmd/... ./internal/...
make test-web     # ui unit tests (vitest)
make storybook    # Storybook on 127.0.0.1:6006
make build-storybook  # tsc + build + every story rendered headless; first run needs
                      # `cd ui && npx playwright install chromium-headless-shell`
go test ./cmd/... ./internal/... -race   # never ./... : ui/node_modules ships a Go package (flatted)
mprocs            # repo-local mprocs.yaml: run, test, storybook, ui (none autostart)
```

Playing needs the `claude` CLI installed and logged in with a subscription (no API key). Each
match spends subscription quota: one play session plus one review session.

## Invariants — do not weaken without an explicit owner decision

**Loopback is the security boundary.** The MCP endpoint adds only a per-match bearer token (`SRV-003`).

- **Loopback-only listener.** `loopbackURL` in `cmd/arena/main.go` refuses any `-addr` host
  other than `127.0.0.1`, `localhost` or `::1` — including `""`, `0.0.0.0` and `::`. The process
  exits with code 2 instead of listening.
- **Host allowlist.** `hostAllowList` in `internal/server/server.go` wraps the whole mux and
  answers 403 unless the Host is `127.0.0.1`, `localhost` or `::1`. It is the DNS-rebinding
  defence; it also covers `/mcp/`.
- **WebSocket same-origin.** `websocket.Accept(w, r, nil)` in `internal/server/ws.go` keeps
  coder/websocket's default Origin check (Origin host must equal Host). Never pass
  `InsecureSkipVerify` or broad `OriginPatterns`. `TestWSRejectsForeignOrigin` guards it.
- **JSON content-type CSRF guard.** `POST /api/matches` rejects any Content-Type other than
  `application/json` with 415 (the content-type check in `handleCreate`,
  `internal/server/server.go`), so a cross-site HTML form cannot start a match. Its body is
  capped at 64 KiB (`maxCreateBody`, 413 above it).
- **`/mcp/{id}` takes a per-match bearer token** (`SRV-003`). `match.New` draws 32 bytes from
  `crypto/rand` (`MCPToken`, 64 hex chars); the agent's `.mcp.json` (0600) carries it as
  `"headers": {"Authorization": "Bearer <token>"}`, and the handler (`internal/mcpserver/tools.go`)
  answers 404 for an unknown id and 401 unless the header is exactly that token
  (`CheckMCPToken`, constant time). Never log the token. It keeps other local processes off the
  agent's seat (and off `submit_lessons`, which rewrites `agent/lessons.md`); it is not a login,
  so loopback + the Host allowlist stay the boundary. ⚠️ Any change that binds off loopback
  (multiplayer, LAN play, a deploy) still needs real auth and TLS first: the token travels in
  clear over plain HTTP. `TestHandlerHTTP`, `TestMCPTokenPerMatch` and the workdir test guard it.

**Accounts** (`ACC-001`, spec `docs/superpowers/specs/2026-11-25-accounts-design.md`). `requireSession`
in `internal/server/auth.go` sits between `hostAllowList` (still outermost: Host check first) and the mux.

- **Gated:** every `/api/` route except `/api/auth/`, and `/ws/`. Without a valid `cf_session` they answer
  401 `{"error":"Chưa đăng nhập"}`; a WebSocket is refused before `websocket.Accept`. The path is
  cleaned before the check (`gated`). A valid session puts the user in the request context (`userFrom`).
- **Public:** `/api/auth/register`, `/api/auth/login`, `/api/auth/logout`, `/api/auth/me` (the last two
  read the cookie themselves), the UI files and SPA fallback, `/cards/img/`, and **`/mcp/`, deliberately
  not session-gated**: the agent never logs in; it sends its match's bearer token instead, and loopback + the Host allowlist stay the boundary
  (see above).
- **Cookie** `cf_session`: `HttpOnly`, `SameSite=Strict`, `Path=/`, `Max-Age=2592000` (30 days,
  `auth.SessionTTL`), never `Secure` (plain-HTTP loopback). Logout always clears it (`Max-Age=0` on the
  wire) and answers 204, cookie or not.
- **Stored hashed:** passwords as argon2id (`cryp.HashArgon2id`), session tokens only as their SHA-256;
  neither a plaintext password nor a raw token is ever stored or logged. Unknown-user logins verify
  against a dummy hash built in `auth.New`, so they cost the same as a wrong password.
- The auth POSTs keep the JSON content-type guard (415) and the `maxCreateBody` cap (413).
- A nil `Config.Auth` disables the gate and the routes: tests only. `cmd/arena` always sets
  `Auth: auth.New(db)`. Server tests log in through `serve(t, s)` (`internal/server/auth_test.go`),
  which wires a real `auth.Service` and gives `ts.Client()` a session cookie.
- **UI on a lost session:** a REST 401 outside `/api/auth/` calls `notifyUnauthorized` (`ui/src/apis/http.ts`) and `App`
  drops to the login screen. A WebSocket refused with 401 only looks like a dropped socket in the browser, so
  `useMatch` calls `checkSession` (`ui/src/apis/auth.ts`, `GET /api/auth/me`) on every `lost`: null (401) takes the same
  path; a failed check (server down, network) logs nobody out (`WEB-013`; `apis/auth.test.ts`, story
  `Pages/DuelPage` `DropChecksSession`).

**Collection** (`COL-004`, spec `docs/superpowers/specs/2026-11-25-collection-design.md`). `internal/collection` keeps each
account's owned printings and wallet. Opening a pack is one transaction (`Buy`): balance >= price else 402
`Không đủ tiền để mở gói` with nothing saved (the roll is discarded), then the price is charged and every pull adds 1.
`GET /api/collection` is gated like the rest of `/api/`. A nil `Config.Collection` saves nothing (tests only; `cmd/arena` sets it).
**Prices and the starter wallet** (`COL-007`): `data/packs/bas_booster.yaml` costs `price: 100`. A new account's wallet opens at
`collection.StarterBalance` (1000, ten packs) **inside the transaction that creates the user**: `auth.Service.OnRegister`
is wired to `collection.GrantStarter` in `cmd/arena`, a hook error rolls the account back, and an existing wallet is
never topped up (`ON CONFLICT DO NOTHING`), so accounts made before 2026-11-26 keep their balance. The shop shows
`Giá: N vàng` / `Số dư: N vàng`; `PackOpening`'s `canOpenAgain` (from `ShopPage`) disables "Mở tiếp" and its Enter when
the balance cannot pay the next pack (`TestGrantStarter`, `TestRegisterRunsOnRegister`, `TestRegisterHookErrorRollsBack`,
story `Shop/PackOpening` `NextPackUnaffordable`).

**Decks** (`COL-002`, spec `docs/superpowers/specs/2026-11-25-deck-builder-design.md`). `internal/decks` keeps each account's named decks
(`/api/my-decks*`, `internal/server/decks.go`). The deck rules are one implementation shared with the YAML decks, `cards.BuildDeck`.
Ownership (per card and printing, deck count <= owned count) is checked **on save and again on match start** (`Resolve`), so a deck
that stopped being owned is refused at start with the ownership message. An account deck is `my:<id>` in `GET /api/decks` and is
accepted for the **human seat only**; `agent_deck: "my:<id>"` is 400 `unknown deck`. Another account's id is 404 on the routes and
`unknown deck` at match start. The decks sentinels are English (`decks: not found`, ...); only the server maps them to Vietnamese.
POST/PUT/DELETE keep the JSON content-type guard (415) and the `maxCreateBody` cap (413). A nil `Config.Decks` means shipped decks
only (tests only; `cmd/arena` sets it).

**The agent child stays sandboxed.** The CLI args are built by `BuildArgs` in
`internal/agent/workdir.go`:

- `--tools ""` — no built-in tools (no file, shell or web access). The agent cannot read logs,
  the opponent's hand or deck order; it sees only what `View(seat)` exposes.
- `--strict-mcp-config --mcp-config .mcp.json` — only the generated MCP config is loaded; user
  or project MCP servers are ignored.
- `--allowedTools "mcp__cardfight__*"` — only this game's tools.
- env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1` keeps the user's own `CLAUDE.md` out of the prompt.

Never widen any of these. A test asserts the empty `--tools` argument survives the command line.

- **The banter chat runs a second, separate Claude** (`AGT-008`), built by `BuildArgs` in
  `internal/chat/runner.go`: `-p --no-session-persistence --output-format text --model haiku
  --tools "" --strict-mcp-config --mcp-config .mcp.json --setting-sources project
  --system-prompt <fixed>`, prompt on stdin, env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`, cwd
  `runs/<id>/chat/` holding only an empty `{"mcpServers":{}}` (if that dir cannot be prepared,
  calls are skipped, never run in the process cwd). No tools, no MCP server, no `--allowedTools`,
  no `--resume`, no session files; the chat is detached whenever its match is replaced; 30 s
  timeout, one call at a time, at most 3 replies per turn. Its prompt is built from the human
  seat's `History` + the chat (player text framed as untrusted), never the agent's `View` or hand.
  **The playing agent never receives chat**: chat is not in entries, `History`, `View`, MCP results
  or `log.jsonl` (it goes to `runs/<id>/chat.jsonl`), and `agent`/`mcpserver` do not import
  `internal/chat` (`TestChatNeverReachesPlayingAgent`). Keep the chat sandbox at least as strict
  as the agent's.

**Hidden information.** Every action goes through `engine.Apply`, which rejects anything not in
`LegalActions`; the UI and MCP never evaluate rules. MCP results are filtered through
`View`/`ViewEvents` for the agent's seat, and WS messages through the human's seat, so neither
side sees the other's draws. `TestNoLeakAcrossTools` guards the MCP side.
**Decisions are public by default** (`EFX-002`): the open decision (`view.decision`: decider, source card,
options) and the `decision` events reach both seats in full, and carry only public data;
`TestDecisionNoHandLeak` checks that no MCP result names a human hand card while one is open.
**A private step** (`EFX-008`, `EFX-010`; `ctx.offer{ private = true }`) is the exception: its
choices name hand or deck cards, so the decider sees the options and the non-decider sees the
decision (`view.decision.private`, decider, source card) with `options: []`. The Engine never
serialises `Decision.Step`. The answer's `decision` event carries the chosen `label` (the log
and the opponent learn only what the answer reveals, e.g. the Goblin summoned, not what stays in
hand). A private step always opens while a slot is free, even with nothing to pick (the choice
list then holds only `Bỏ qua`), so opening it tells the opponent nothing about hand or deck.
`TestPrivateDecisionNoHandLeak` (`internal/mcpserver`), `TestPrivateDecisionHiddenFromOpponent`,
`TestAnswerEventCarriesLabel`, `TestHandReadsOnlyInPrivateChoice`, `TestHandCardsDedupKeepsFirstOrder`, `TestEndPhaseMultiStepDecision` and `TestPrivateOfferDropsWhenFieldFilledMeanwhile` (`internal/engine`; the last runs the shipped scripts: the first step re-checks `free_slots`, so an offer whose field filled while queued drops) guard it. `TestGoblinQueenSoldierIDsFitStepCap` (`internal/effects`) guards the 23-char soldier id limit.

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

**Match opening** (`RUL-008`, spec `docs/superpowers/specs/2026-11-24-coin-toss-setup-design.md`).
`engine.New` stops in `PhaseSetup` (`setup`, turn 0, no hands dealt) after `game_start`, `shuffle`
(seat 0, then 1) and `coin_toss`. The toss winner is the `g.rng.IntN(2)` draw that used to pick the
first player, so a seed's old first player is its toss winner and RNG order is unchanged. Only the
winner acts, with exactly `order:first` / `order:second` (type `order`); the answer logs `order` and
`first_player`, deals alternately from the first player and enters turn 1. The choice goes through
`Apply` like every action, so seed + log still replays a match. Claude chooses through `play`. Tests
outside the engine start a fresh game with `enginetest.Start(t, g)` (`order:first` for the winner).
The UI (`CoinToss`) reads `coin_toss` / `order` and `legal`; it never computes either. A first
snapshot that already holds `order` opens no overlay.

**Card effects run in a Lua sandbox** (`EFX-001`). A card's `effects.script` (gopher-lua) runs
inside the game server, inside `match.Play`'s lock. `internal/effects` (`sandbox.go`, `effects.go`):

- **Threat model.** The sandbox guards against accidents, and keeps matches deterministic and
  hidden information safe. It does **not** defend against a deliberately malicious script: a
  script can still hang a match or exhaust memory through long-running builtins (pattern
  functions, `table.sort`) or huge strings (`string.rep`, `..`). Scripts are repo files under
  `data/cards/effects/` that only the owner writes; the agent, MCP and the UI cannot add or
  change them.
- **Fresh state per call:** a new `*lua.LState` (`SkipOpenLibs: true`) per hook call; scripts are
  compiled once at load to `*lua.FunctionProto`, so no state survives between calls or matches.
- **Opened:** `base`, `table`, `string`, `math` (full libraries). **Never opened:** `os`, `io`,
  `package`, `debug`, `channel`, `coroutine`. **Removed:** `dofile`, `loadfile`, `load`,
  `loadstring`, `require`, `module`, `collectgarbage`, `getfenv`, `setfenv`, `newproxy`, `print`,
  `_printregs`, `math.random`, `math.randomseed` (no randomness or clock, so a seed replays a match).
- **Deadline:** 1,000,000 VM instructions per call and for the top-level run at load
  (`instructionBudget`, `internal/effects/budget.go`: deterministic, the same script stops at the same
  instruction on any machine), plus a 1 s wall-clock backstop (`callTimeout`). gopher-lua checks
  its context **between VM instructions only** (`budgetContext` counts the `Done()` call it makes
  before each one): it cuts a runaway Lua loop (even inside `pcall`), not one
  long builtin call. A script error or the budget stops that effect only: actions it already
  took stand, the error is logged with the card id, the match goes on. In `choice_options` it
  drops the offer; in `on_choice` the decision closes with no further effect.
- **Narrow API (v20):**
  - Hooks: `on_destroyed(ctx)`, `on_graveyard(ctx)`, `on_kill(ctx)`, `on_turn_end(ctx)`, `on_activate(ctx)`, `on_field(ctx)`, `on_attack(ctx)` and `on_summoned(ctx)` are the eight monster trigger hooks (spells add `on_cast`, below); a card lists any number of effects (`EFX-017`, one per trigger) and its one script
    defines one hook per listed trigger (`destroyed`, `graveyard`, `kill`, `turn_end`, `per_turn` / `from_graveyard`, which both name `on_activate`, `on_field`, `attack` = `on_attack`, or `summoned` = `on_summoned`). `choice_options(ctx)` and
    `on_choice(ctx, id)` answer a decision the card offered and must come as a pair.
  - `on_heal(ctx, amount)` (v20, `EFX-045`, trigger `heal` = "Khi hồi máu"; monsters only): runs for each own non-token unit that lists the trigger, in slot order, after every heal of its owner that gained at least 1 HP (`effect` event `detail` `heal`, then the hook); a heal of 0 fires nothing, so no loop. `amount` is the HP actually gained. Only `ctx.damage` acts there; the read-only getters answer (`owner_hp`, `max_hp`, `max_field`, `hand_count`, `spell_cards`, `counter`, `free_slots`); everything else raises, `heal` included. Engine side: the optional interface `engine.HealEffects` (asserted like `CastGate`; absent = nothing fires). Guards: it stops at game over, and `on_heal` without a `heal` effect (or the reverse) is a load error. `TestHealTrigger*` (`internal/engine/heal_trigger_test.go`), `TestOnHealAllowList`, `TestOnHealLoadRules`, `TestSylvanSovereign*`, `TestTwoSovereignsAddUp`, `TestSovereignStopsAtGameOver`, `TestSovereignOpponentHealNothing` (`internal/effects/sylvan_sovereign_test.go`), `TestSovereignDamageInAgentView` (`internal/mcpserver`), `TestPromptHealers`.
  - `on_cast(ctx)` and `can_cast(ctx)` (v12, `RUL-011`, trigger `cast` = "Kích hoạt"; spells only, and `cast` is a load error on a monster): `on_cast` may `draw`, `offer`, `summon_token`, `heal` and (v16, `EFX-042`) `pay_hp`; `can_cast` is an optional read-only gate (`engine.CastGate`; `draw`, `summon_token` and `free_slots` raise, `own_field()` answers (v16), an error or non-boolean counts as false, no `can_cast` = castable); `can_cast` without a `cast` effect is a load error. `ctx.hand_count()` (any hook) is the owner's hand size, a spell still in hand included at gate time. `ctx.hand_cards{}` with no filter now lists the whole hand (`EffectAPI.AllHandCards`; `{except=...}` allowed and, as in the filtered form, holds card names; any other unknown key is a script error). `ctx.discard(id)` (one string; only `on_choice` with `ctx.trigger == "cast"`, a script error elsewhere) discards that hand card through `toGraveyard` and emits `discard`, so its Xuống mộ runs; Lucky Rummage (`lucky_rummage`, no 22) uses it. Guards: `TestCastLegalOnlyInMain`, `TestCastGate`, `TestCastResolves`, `TestDiscardOnlyInCastChoice`, `TestHandCountEveryHook` (`internal/engine/cast_test.go`), `internal/effects/cast_test.go`, `TestHandCardsExceptOnly`, `TestLuckyRummage*` (`internal/effects/lucky_rummage_test.go`), `TestLuckyRummagePrivateNoLeak` / `TestLuckyRummageAgentCastsThroughMCP` (`internal/mcpserver/spell_test.go`), `TestAPICardsSpellFields` (`internal/server`), `TestPromptSpells`, `TestPlayDescriptionMentionsCast`.
  - `on_summoned(ctx)` (v19, `EFX-039`, trigger `summoned` = "Khi được Triệu hồi thường"; monsters only, `summoned` is a load error on any other card type): runs only for a Triệu hồi thường (`summon:*`), never for Triệu hồi ĐB, a token or an effect placement. May `offer`, `draw`, `summon_token`, `heal` and `damage` (like `on_destroyed`); not `add_atk`, `add_counter`, `pay_hp`, `sacrifice*`, `summon_card` / `summon_self`. An offer from it carries no source unit, so `ctx.self_slot` is unavailable in its choice hooks. Engine side: the optional interface `engine.SummonEffects{OnSummoned}`, asserted like `CastGate`. Guards: `internal/effects/summoned_test.go`, the Baby Goblin tests below.
  - `can_trigger(ctx)` / `on_trigger(ctx)` / `ctx.event` (v17, `RUL-012`, trigger `attacked` = "Khi bị tấn công"; traps only, `attacked` is a load error on any other card type): `on_trigger` is required for an `attacked` effect and `can_trigger` is an optional gate (a load error without an `attacked` effect). Both are **read-only**: `draw`, `offer`, `summon_*`, `add_atk`, `heal`, `damage`, `pay_hp`, `sacrifice*` and `destroy_spell` raise; `owner_hp`, `max_hp`, `max_field`, `spell_cards` and `hand_count` answer. `ctx.event` exists only in these two hooks (nil elsewhere): `{attacker = {slot, id, name, faction, atk}, target = {slot, id, name, faction} or nil}`, `atk` the attacker's effective ATK, `faction` `""` for a token or a card without one, `target` nil for a direct attack, slots 0-based. `can_trigger` returns a boolean (an error or non-boolean counts as false, logged, rate-limited; no gate = true). `on_trigger` returns `{attacker_atk = n}`, `n` in -9..0 (missing = 0; any other shape or an error is logged, no mod, the trap is still spent). Engine side: the optional interface `engine.TrapEffects{CanTrigger, OnTrigger}`, asserted like `CastGate`, and `AttackMod.AttackerATK`. `ctx.spell_cards()` entries also carry `face_down`.
  - `ctx.spell_cards()` / `ctx.destroy_spell(player, zone)` (v13, `RUL-011`): `spell_cards()` is read-only and allowed in every hook; it returns a fresh Lua array of `{player, zone, id, name}` for every spell on either side's field (`zone` `"0"`..`"2"` or `"env"`; `EffectAPI.SpellCards`). `destroy_spell(player, zone)` destroys one of them through the single `destroySpellZone` path (the one `leaveField` and an environment replacement also use; an equip's bonus is gone on the next read) and is allowed only in `on_choice` with `ctx.trigger == "cast"`, and since v18 (`EFX-044`) also with `ctx.trigger == "per_turn"` (an environment's activation; Goblin Village; a script error elsewhere, for a bad zone or an empty zone; both the sandbox and `EffectAPI.DestroySpell` check it). Gust uses both. Guards: `TestSpellCardsEveryHook`, `TestDestroySpellInPerTurnChoice`, `TestDestroySpellStillRaisesElsewhere`, `TestDestroySpellArgsValidated` (`internal/effects/spell_api_test.go`), `TestDestroySpellOnlyInCastOrPerTurnChoice`, `TestDestroySpellRemovesBonus` (`internal/engine/field_spells_test.go`), `TestGustNeedsATarget`, `TestGustDestroysEquipAndEnv` (`internal/effects/field_spells_cards_test.go`).
  - `ctx.owner` (0/1), `ctx.card` (a fresh copy of `{id, name, atk, def}`, never read back) and `ctx.trigger`
    (string: the trigger this call runs for, in every hook including `on_field` and, for a choice hook, the trigger that offered).
    A shared `on_activate` branches on it (`per_turn` vs `from_graveyard`). **API permissions key on the trigger**, not the hook name.
  - `ctx.draw(player, n)`: player 0/1, integer `1 <= n <= 5`, anything else is a script error;
    returns the number drawn; an empty deck draws nothing and never loses.
  - `ctx.add_atk(n)`: only for the `kill` or `per_turn` trigger (a script error elsewhere); integer `1 <= n <= 9`; adds `n` to this unit's
    `Unit.ATKBonus` (shown as `atk_bonus` in the views, omitted when 0; the card's own `atk` stays the base). Effective
    ATK is `card.atk + ATKBonus`, capped at 99, and is what battle uses. The bonus belongs to the unit and goes when it leaves the field.
    Each gain emits a `buff` event (player = owner, card, slot, `amount` = ATK gained, `detail` = `atk`).
    `on_kill` may also `draw` and `summon_token`, but **not** `offer`. `add_atk` is also allowed in `on_activate` when it runs as `per_turn` (the source is on the field); as `from_graveyard` it is a script error.
  - `ctx.counter(kind)` / `ctx.add_counter(kind)` / `ctx.add_counter(kind, slot)` (adds 1; the two-argument form is v16, `EFX-042`) (`EFX-011`, spec `docs/superpowers/specs/2026-11-25-counters-design.md`, plan `docs/superpowers/plans/2026-11-25-counters.md`): `kind` is one of `engine.CounterKinds` (`growth` "Trưởng thành", `good` "Thiện", `evil` "Ác"); a counter sits on the unit (`Unit.Counters`, `counters: [{kind,label,count}]` in the views, a stable order, omitted when none), max `engine.MaxCounters` (2) per kind, and leaves with the unit. `counter` reads this unit's count (in a choice hook, the decision's source unit); the one-argument `add_counter` is only for the `kill` or `turn_end` trigger (a script error elsewhere, as for an unknown kind), and `add_counter(kind, slot)` is only for `on_choice` of a `cast` decision, on one of the owner's units in `slot` (tokens count; an empty or out-of-range slot, a non-integer slot or any other hook is a script error; at the cap nothing changes, via `EffectAPI.AddCounterAt`) and emits a `counter` event (`detail` = kind, `amount` = the new count; no event when already at the cap).
  - `on_turn_end(ctx)` (trigger `turn_end` = "Cuối lượt"): runs at End phase start, after both self-destruct passes, for the **current** player's field units in slot order, tokens skipped. `ctx.attacked` (boolean; also readable in `can_activate`, `EFX-028`) tells whether the unit attacked this turn. It may not `offer`.
  - `can_activate(ctx)`: optional gate on a `per_turn` effect (a script error for a card without one); returns a boolean, an error or a non-boolean counts as false (logged, rate-limited). While false the `activate:field` action is not legal. Read-only.
  - `ctx.self_slot` (choice hooks only): the source unit's slot; `ctx.sacrifice_self()` (`on_choice` only): sacrifices the source unit through the shared `sacrificeUnit` path (Xuống mộ fires, no Bị phá, no `destroy`), freeing its slot for a following `summon_card`. A script error when the unit has already left.
  - `ctx.sacrifice(slot)` (`EFX-026`, spec `docs/superpowers/specs/2026-11-26-healers-design.md`, plan `docs/superpowers/plans/2026-11-26-healers.md`): sacrifices another **own** unit through the shared `sacrificeUnit` path (Xuống mộ fires, no Bị phá, no `destroy`; a token vanishes; **Bất tử does not stop it**) and returns its printed DEF. `on_choice` of a `per_turn` decision only; the source itself, an empty or out-of-range slot are script errors. Since v18 (`EFX-044`) a decision with **no source unit** (an environment's `per_turn` decision) no longer refuses: every own unit is then a valid slot (`TestEnvChoiceSacrificesOwnUnit`; the unit-only calls, `sacrifice_self` and the like, still fail cleanly there, `TestEnvActivateUnitCallsFail`). Treant and Goblin Village use it.
  - `ctx.max_field()` (v15, `EFX-032`): read-only, allowed in every hook (`can_activate` and `on_field` included); the number of field slots per side, `Ruleset.MaxField` (read from the match's Ruleset, never hard-coded; `EffectAPI.MaxField`). `free_slots` stays unavailable in the gates: they run while `LegalActions` is listed with a read-only API of public counts only, and that restriction is deliberate (it is a narrowing, since free slots are public), so a gate that needs room compares `#ctx.own_field()` with `max_field()`. Dragon Matriarch's gate uses it. Guards: `TestMaxFieldEveryHook` (`internal/effects/max_field_test.go`), `TestMaxFieldUsesRuleset` (`internal/engine/max_field_test.go`), `TestDragonMatriarchNeedsAFreeSlot`.
  - `ctx.own_field()` (`EFX-026`): a read-only Lua array of `{slot, id, name, def, faction}` for the owner's own units, tokens included (it lists the caller too). `faction` (v14) is the unit's card faction id, `""` for a card without one and always for a token (`FieldUnit.Faction`; a token is forced to `""` in the engine). Only in `choice_options`, `on_choice`, `can_activate` and, since v16, `can_cast` (nil/raise elsewhere). Treant builds its options and gate from it; Goblin Elder filters it by `faction`.
  - `ctx.offer()` or `ctx.offer{ step = "<s>", private = <bool> }`: only for the `destroyed`, `graveyard`, `summoned`, `per_turn` or `from_graveyard` trigger (a script error for `kill`, `turn_end`, `on_field` and `attack`), **and in `on_choice`**;
    queues one pending decision for `ctx.owner` about this card. `step` is 0-32 chars of `[a-z0-9_:-]` (default empty), `private` defaults to false; any other key or type is a script error. **Calling it twice in one trigger
    hook queues two decisions.** The engine opens it after the action resolves and asks `choice_options`.
    An offer made in `on_choice` is the **next step** of the same effect: it opens before other queued offers.
    `ctx.step` (string) is the step of the decision, readable in `choice_options` / `on_choice`. Multi-step
    ids carry state in the id (`stance:<id>:<n>` fits the 32-char cap for card ids up to 23 chars).
  - `choice_options(ctx)` returns an array of `{id, label}`: unique ids of `[a-z0-9_:-]`, 1-32
    characters, labels 1-60 characters, at most 16 options (`engine.ValidateOptions`). An empty
    array drops the offer silently; an invalid list is a script error logged with the card id.
    It is read-only: `draw`, `offer` and `summon_token` raise there.
  - `on_choice(ctx, id)` gets one of the ids just returned (the decider played `choose:<id>`).
  - `ctx.free_slots(player)`: a Lua array of the empty 0-based slot numbers, ascending.
  - `ctx.summon_token(player, slot, stance, {id})`: an empty slot, stance `attack`/`defense`,
    and `id` naming a token declared in the card data (`tokens:`); an unknown id, any other
    argument, or an engine refusal is a script error. Only `id` is read: name and ATK/DEF come
    from the token data (any `name`/`atk`/`def` passed are ignored), and the token's printing
    follows the source card's (`manga`->`manga`, `colorless`->`colorless`, `fullart`->`fullart`,
    `foil`/`normal`->`normal`; `normal` when the token lacks it). It does not use the turn's
    summon, and the token may attack but cannot change stance in the turn it appears. A token has no
    effect and vanishes when destroyed (no discard).
  - `ctx.has_card(zone, id)` (`EFX-006`): `zone` `"hand"`, `"deck"` or `"grave"` (EFX-018: the owner's discard), the **owner's own** only;
    true when at least one card with that id is there (no order, no count). **Only in `choice_options` / `on_choice` of a private decision** (a script error elsewhere; the engine itself answers false).
  - `ctx.hand_cards{ name | contains | faction, except }` (`EFX-008`, `CRD-005`): the owner's own hand cards whose name equals `name`, contains `contains` or whose faction id is `faction` (exactly one of the three; name parts 1-40 chars, `faction` an id from `engine.Factions`, an unknown id is a script error), minus the card names in `except` (exact names, in the filtered and the no-filter form alike), as an array of `{id, name}` in hand order. Same restriction as `has_card` (private-decision hooks only; the engine answers nil elsewhere). Engine side: `EffectAPI.HandCards(match Presence, except []string) []Card`.
  - `ctx.summon_card(zone, id, slot, stance)` (`EFX-006`): only in `on_choice` (a script error
    elsewhere). Takes the **first** card with that id from the owner's own hand (lowest index), deck (nearest the top) or grave (`"grave"`, the oldest in `discard`, no shuffle) into the owner's empty slot; a deck take reshuffles that deck with the
    match RNG (`g.rng`), so a seed still replays. It ignores the card's cost (Hiến tế, HP, Hiện
    diện) and does not use the turn's summon; the unit may attack but cannot change stance in the
    turn it appears (same as a token). A bad argument, a token id, a missing card, a full or
    out-of-range slot or an engine refusal is a script error and moves nothing. Dragon Egg uses it.
    A deck take's `summon` event carries `from: "deck"` (`Event.From`, omitted otherwise), so the UI
    flies the card from the deck pile, and a `shuffle` event (player = owner, no card) follows the
    `summon`; the UI plays the shuffle on that deck pile. A grave take carries `from: "grave"` and no shuffle; `dropGraveMark` removes the taken index from the once-per-turn `Dưới mộ` marks so the rest stay aligned. Elite Swordsman uses it. Dragon Egg and Goblin Queen split the choice into steps (card or source, then slot, then stance) so every list fits the 16-option limit; `TestDragonEggStepOptions` guards it.
  - `ctx.summon_self(slot, stance)` (`EFX-023`, spec `docs/superpowers/specs/2026-11-26-elves-design.md`, plan `docs/superpowers/plans/2026-11-26-elves.md`): Triệu hồi ĐB of **exactly the activated graveyard card**. Allowed in `on_activate` as `from_graveyard` and in `on_choice` of a decision that activation offered; a script error elsewhere (any other trigger, the read-only hooks). It moves that very card, not "the first with this id": the engine tracks it across graveyard shifts (`dropGraveMark` keeps the activation's mark aligned), and it is refused (script error, nothing moves) when the card already left. Same placement as `summon_card`: an empty slot, `attack` / `defense`, no cost, no turn summon, no stance change that turn; `summon` event `from: "grave"`, no shuffle. Dark Elf uses it: one free slot summons directly, several open a public slot decision. Owner decision: both Dark Elf spams (copies; the sacrifice loop) are legal by design.
  - `on_field(ctx)` (`EFX-007`, trigger `on_field` = "Trên sân", spec
    `docs/superpowers/specs/2026-11-24-on-field-keyword-design.md`): a **continuous** effect. It
    returns the unit's ATK bonus: an integer 0-99, or a table `{self = n, others = m}` (EFX-018; **both keys required**, each 0-99; `self` is this unit's own bonus, `others` goes to every other unit on the owner's field); any other shape, a script error or the deadline is
    logged with the card id and counts as 0. The engine calls it (through the optional
    `engine.FieldEffects`) **whenever it reads that unit's ATK**: battle and every view. It is
    read-only: `draw`, `offer`, `summon_token`, `summon_card`, `add_atk` and `has_card` raise there
    (`has_card` because the aura is public on every view: it must never depend on a hidden hand or
    deck; `effectAPI.HasCard` also answers false there). Tokens never
    give an aura but do receive `others`; several sources add up. Views carry it as `atk_aura` (own `self` + `others` from every other own unit with Trên sân) (omitted when 0), capped to what fits under 99 so
    `card.atk + atk_bonus + atk_aura` in a view is always the ATK battle uses; no event when it
    changes. Its errors log at most once per card per minute (`fieldLogEvery`), since it runs on
    every view and battle.
  - `ctx.count_own_field({name|contains|faction, exclude_self})` (`EFX-007`, `CRD-005`): only in `on_field`. Exactly one
    of `name` (equality), `contains` (substring; 1-40 characters, case-sensitive, Hiện diện's
    matching) or `faction` (a faction id: same faction, tokens never match); counts monsters and tokens on the **owner's own** field, either stance. Optional
    boolean `exclude_self`, default **false**. **Owner convention:** an effect that counts cards
    counts the card itself unless its text says "khác" (other) or "ngoại trừ bản thân". Goblin King:
    `count_own_field({ faction = "goblin", exclude_self = true })`.
  - `on_attack(ctx)` (`EFX-019`, `EFX-022`, trigger `attack` = "Khi tấn công"; Dark Knight and Elf Archer use it): **read-only** (`draw`, `offer`, `summon_*`, `add_atk`, `pay_hp`, `grant_extra_attack` raise), returns `{target_atk = n, target_def = m}`, each -9..0 (missing = 0; any other shape or error = no change, logged at most once per card per minute). The engine applies it to the **target's effective ATK/DEF in that battle only** (floor 0, never stored); not on a direct attack, not when the target self-destructs on `targeted`. Order: `attack` event (carries `mod`) -> `effect` event (`detail` `attack`) -> battle.
  - `ctx.pay_hp(n)` (`on_activate` as `per_turn` or `from_graveyard`, and since v16 `on_cast`; never `on_choice`, even of a cast; own HP must be > n; emits a `cost` event), `ctx.grant_extra_attack()` (`per_turn` only; `Unit.ExtraAttacks`, `extra_attacks` in the views, omitted when 0, reset at the turn start; the unit may attack once more) and `ctx.owner_hp()` (read-only, any hook incl. `can_activate`). Dark Knight: HP paid first (`Mỗi lượt`), then one more attack.
  - `ctx.damage(n)` (`EFX-028`, spec `docs/superpowers/specs/2026-11-26-battle-mage-design.md`, plan `docs/superpowers/plans/2026-11-26-battle-mage.md`): damages the **opponent** only, `n` an integer 1-9, through the engine's damage path (`damage` / `hp_zero` / game over as in battle, so it can win the game); the `damage` event carries `card` (the effect's source); returns the HP removed, 0 after game over. Allowed in `on_activate`, `on_choice`, `on_destroyed`, `on_graveyard`, `on_summoned`, `on_kill` and `on_turn_end`; a script error in `on_field`, `on_attack`, `can_activate` and `choice_options`.
  - `ctx.end_attacks()` (`EFX-028`): `per_turn` `on_activate` only; sets `Unit.Attacked` and clears `ExtraAttacks`, so the unit has no attack left this turn.
  - `ctx.heal(n)` and `ctx.max_hp()` (`EFX-024`, spec `docs/superpowers/specs/2026-11-26-heal-design.md`, plan `docs/superpowers/plans/2026-11-26-heal.md`): `heal` raises the **owner's** HP only; `n` an integer 1-99 (anything else is a script error); the HP never goes above `Ruleset.StartHP` (30; read from the Ruleset, never hard-coded); returns the HP actually gained. A `heal` event (player = owner, card = the source, `amount` = HP gained) is emitted **only when the gain is > 0**: none at the cap, after game over or at 0 HP (it returns 0). Allowed in `on_destroyed`, `on_graveyard`, `on_summoned`, `on_kill`, `on_turn_end`, `on_activate`, `on_cast` and `on_choice`; a script error in the read-only hooks (`choice_options`, `can_activate`, `on_field`, `on_attack`). `max_hp()` is read-only, allowed in every hook, and returns the cap (so `can_activate` can refuse at full HP). ⚠️ **It is not negative damage:** it never touches `damage`, `hp_zero`, Bất tử or game over. **Order:** in a battle, the Bị phá and Xuống mộ effects of a monster destroyed in that battle (either side) run **after** that battle's HP damage (owner decision 2026-11-26, superseding the earlier effects-first ruling): `resolveAttack` calls `damage` before `battleDestroy`, so a heal there never saves a player from a lethal battle; if the damage ends the game the card still leaves the field and reaches the graveyard (`destroy` event) but its Bị phá / Xuống mộ do not run (`!g.over` gates). Guards: `TestBattleDamageBeforeBiPhaHeal*`, `TestBattleDamageBeforeAttacker*Heal*`, `TestBattleDamageBeforeDestroyEvents`; a heal in `on_choice` of a decision such an effect offered runs only after the battle has resolved.
  - Scripts get no engine state, hand list, deck order or RNG.
- **Only cards with an effect fire:** the engine emits the `effect` event and calls the hook only
  when `Effects.Handles(card.ID)` is true (a loaded script) and the card's trigger matches. `Detail`
  of the `effect` event is the trigger: `kill` when the attacking monster destroys a defender and survives (see **Tiêu diệt**); `destroyed` when a field monster with that trigger is destroyed
  (before the card reaches the graveyard); `graveyard` once the card is in the graveyard, by any route
  that is not a token (`toGraveyard`): destroyed on the field, or discarded from the hand in the End
  phase. A card with several effects fires each listed trigger on its own event (two on one event: Bị phá, then Xuống mộ; the attacker's Tiêu diệt after the defender's), each with its own `effect` event; two offering effects open two decisions in that order, and `view.decision.trigger` carries the one that offered. The gate is `Card.HasTrigger(t)` plus `Handles`. Goblin Scout is `graveyard` (it draws when
  destroyed *and* when discarded); Slime is `destroyed`. A nil `*Runner` handles nothing.
  `on_field` is the exception: it is continuous, never fires, and emits no `effect` (or any) event;
  the engine only reads it for ATK.
- **Load errors stop startup**, naming the file: missing, too large (64 KiB), does not compile,
  fails at its top level, defines no known hook, defines an unknown `on_*` function, lacks the hook
  of a listed trigger (`card trigger "graveyard" needs hook on_graveyard but the script defines
  on_destroyed`), defines a hook whose trigger the card does not list, or defines only one of `choice_options` / `on_choice`. Scripts are opened through `os.Root` with bare
  `.lua` names only (`cards.ValidScriptName`).

Widening the API or the triggers, or opening `os`/`io`/a loader, needs an owner decision. Guards:
`TestSandboxNoOS`, `TestSandboxGlobalsRemoved`, `TestInfiniteLoopCutByDeadline`, `TestBudgetStopPointDeterministic`, `TestBudgetUnderCompletes`, `TestLoadTopLevelBounded`,
`TestDrawArgsValidated`, `TestFreshStatePerCall`, `TestOfferOutsideOnDestroyedErrors`, `TestOfferAllowedInGraveyard`,
`TestSummonTokenArgsValidated`, `TestChoiceHooksMustPair`, `TestSummonCardArgsValidated`, `TestHasCardArgsValidated`,
`TestSummonCardErrors`, `TestHasCardOwnerOnly`, `TestOfferTableValidated`, `TestOfferAllowedInOnChoice`, `TestStepVisibleInChoiceHooks`, `TestHandCardsArgsValidated`, `TestHandCardsRaiseOutsidePrivateChoice`, `TestFollowUpOfferOpensFirst`, `TestHasCardOnlyInPrivateChoice`, `TestOnFieldReadOnly`, `TestOnFieldErrorCountsZero`, and for counters `TestCounterArgsValidated`, `TestCounterAndAddCounterWork`, `TestAddCounterRaisesOutsideKillAndTurnEnd`, `TestSacrificeSelfOnlyInOnChoice`, and for v16 (`EFX-042`) `TestPayHPInOnCast`, `TestPayHPRaisesInCastChoice`, `TestPayHPOnlyInActivateAndCast`, `TestAddCounterSlotInCastChoice`, `TestAddCounterSlotArgsValidated`, `TestAddCounterSlotRaisesOutsideCastChoice`, `TestOwnFieldInCanCast`, `TestPayHPRaisesInCanCast` (`internal/effects/cast_cost_test.go`), `TestPayHPInCast`, `TestPayHPRefusedInCastChoice`, `TestAddCounterAtInCastChoice`, `TestAddCounterAtRefused`, `TestOwnFieldInCastGate` (`internal/engine/cast_test.go`), `TestCanActivate`, `TestCanActivateNeedsPerTurn`, `TestAttackedOnlyInTurnEndAndGate`, `TestTurnEndCannotOffer`, `TestSelfSlotInChoiceHooks` (`internal/effects/counters_test.go`), `internal/engine/{counters,turnend,selfsac}_test.go`, `TestWhelp*` / `TestSquire*`, `TestCountersInAgentView` / `TestWhelpPrivateStepNoLeak` (`internal/mcpserver`) and `TestPromptCountersAndEvolutions` (`internal/agent`),
`TestCountOwnFieldArgsValidated`, `TestFieldHookReadOnly`, for Elite Swordsman / Dark Knight (`EFX-018`, `EFX-019`; spec `docs/superpowers/specs/2026-11-25-elite-knight-design.md`, plan `docs/superpowers/plans/2026-11-25-elite-knight.md`) `internal/engine/{grave_summon,aura,attack_mod,extra_attack}_test.go`, `internal/effects/{attack,elite,dark_knight}_test.go`, `TestDarkKnightExtraAttacksInAgentView` / `TestElitePrivateStepNoLeak` (`internal/mcpserver/elite_test.go`) and `TestPromptEliteAndDarkKnight` (`internal/agent`), for Elf Archer / Dark Elf (`EFX-022`, `EFX-023`) `TestSummonSelfMovesActivatedCopy`, `TestSummonSelfOnlyFromGraveyard`, `TestSummonSelfArgsValidated`, `TestSummonSelfCardGone` (`internal/effects/summon_self_test.go` and `internal/engine/summon_self_test.go`, the engine file also `TestSummonSelfFromChoiceAfterGraveShift`, `TestSummonSelfEventFromGrave`), `TestElfArcherTextMatchesData`, `TestElfArcherBreaksDefenseWall`, `TestElfArcherNoEffectOnAttackStance`, `TestDarkElfRevivesOneSlotDirect`, `TestDarkElfRevivesChoosesSlot`, `TestDarkElfNoSlotNoPay`, `TestDarkElfHP3Refused`, `TestDarkElfTwoCopiesEachOnce`, `TestDarkElfSacrificeLoop` (`internal/effects/elves_test.go`), `TestDarkElfReviveInAgentView` (`internal/mcpserver/elite_test.go`) and `TestPromptElves` (`internal/agent`), and for `add_atk` the tests in `internal/effects/effects_test.go` and `internal/engine/kill_test.go`, and for healing (`EFX-024`) `TestHealAllowedHooks`, `TestHealRaisesInReadOnlyHooks`, `TestHealArgsValidated`, `TestMaxHPEveryHook` (`internal/effects/heal_test.go`), `TestHealCapsAtStartHP`, `TestHealAtCapNoEvent`, `TestHealOwnerOnly`, `TestHealUsesRuleset`, `TestBattleDamageBeforeBiPhaHealLethal`, `TestBattleDamageBeforeBiPhaHealSurvives`, `TestHealAfterGameOverReturnsZero`, `TestHealEventInBothViews`, `TestHealReadOnlyHooksGainNothing` (`internal/engine/heal_test.go`), `TestHealEventInAgentView` (`internal/mcpserver`) and `TestPromptHeal` (`internal/agent`), and for Forest Guardian / Treant (`EFX-025`, `EFX-026`) `TestSacrificeSlotOnlyInPerTurnChoice`, `TestSacrificeSlotArgsValidated`, `TestOwnFieldOnlyInChoiceAndGate`, `TestOwnFieldArgsAndReadOnly`, `TestOwnFieldReadOnly`, `TestOwnFieldFaction` (`internal/effects`), `TestSacrificeSlotReturnsPrintedDEF`, `TestSacrificeSlotFiresGraveyardNotDestroyed`, `TestSacrificeSlotIgnoresUndying`, `TestSacrificeSlotTokenVanishes`, `TestSacrificeSlotRefusesSelfEmptyOutOfRange`, `TestOwnFieldListsOwnUnits`, `TestOwnFieldNilElsewhere`, `TestOwnFieldFaction` (`internal/engine`; the faction case of `TestOwnFieldListsOwnUnits` too), `TestForestGuardian*`, `TestTreant*`, `TestHealersTextMatchesData` (`internal/effects/healers_test.go`) and `TestPromptHealers` (`internal/agent`), and for Battle Mage (`EFX-028`) `internal/effects/{effect_damage,battle_mage}_test.go`, `internal/engine/effect_damage_test.go`, `TestBattleMageDamageInAgentView` (`internal/mcpserver`) and `TestPromptBattleMage` (`internal/agent`), and for Wolf Pup / Stone Golem (`EFX-030`, `EFX-031`) `internal/effects/wolf_golem_test.go` (`TestWolfGolemTextMatchesData`, `TestWolfPup*`, `TestStoneGolem*`, incl. `TestWolfPupDiscardDoesNothing`, `TestStoneGolemDiscardDoesNothing`, `TestWolfPupLethalBattleOpensNoDecision`, `TestStoneGolemLethalBattleNoTokens`), `TestWolfPupPrivateStepNoLeak` / `TestWolfPupAgentSeesOwnPrivateStep` (`internal/mcpserver/wolf_test.go`) and `TestPromptWolfGolem` (`internal/agent`). UI: the log line (`describeEvent`, token `log.heal`), a "+N" rising from the HP box (`boardEffects` -> `EffectsLayer`, `data-effect="heal-amount"`, token `stat.heal`; shown under reduced motion too, fading in) and the story `Pages/DuelPage` `OpponentHealReplay`.

**Effect keywords** (`EFX-003`). A card's `effects.list` is `[{trigger, text}, ...]` (`EFX-017`, any number, a trigger at most once; `effects.script` is required and the old `effect:` key is rejected at load): each `trigger` is a keyword id and each `text` the body only
(no "Khi bị phá:" prefix); the UI shows one " · "-separated part per effect. Keyword definitions (`id`, `label`, theme `color` token, `explain`) live in Go,
in `internal/cards/keywords.go`, each with a `live` flag; all twenty-one are live since `RUL-005`, `RUL-006`, `RUL-007`, `EFX-004`, `EFX-005`, `EFX-007`, `EFX-019`, `EFX-012`, `EFX-014`, `EFX-039` and `EFX-045` (`destroyed` = "Bị phá",
`graveyard` = "Xuống mộ", `presence` = "Hiện diện" (emerald), `sacrifice` = "Hiến tế", `blood` = "Trả máu", `self_destruct` = "Tự huỷ", `taunt` = "Khiêu khích", `kill` = "Tiêu diệt", `turn_end` = "Cuối lượt" (lime, `EFX-011`), `per_turn` = "Mỗi lượt" (teal), `from_graveyard` = "Dưới mộ" (indigo), `on_field` = "Trên sân" (amber), `special_summon` = "Triệu hồi ĐB" (fuchsia, `EFX-009`), `normal_summon` = "Triệu hồi thường" (steel blue, `EFX-043`), `attack` = "Khi tấn công" (cyan, `EFX-019`), `undying` = "Bất tử" (flame orange, `EFX-012`), `recall` = "Thu hồi" (tan, `EFX-014`); the last two are card-data rules like `taunt`, never a `trigger`; `heal` = "Khi hồi máu" (sea green, `EFX-045`), a trigger on monsters only; `cast` = "Kích hoạt" (azure, the spell tone, `RUL-011`), the trigger of a spell, and `attacked` = "Khi bị tấn công" (magenta-rose, the trap tone, `RUL-012`), the trigger of a trap; `summoned` = "Khi được Triệu hồi thường", the trigger of a monster's own Triệu hồi thường, `EFX-039`). The
`self_destruct` keyword also carries `conditions` (`[{id,label}]`: sau khi đánh, cuối lượt của mình, cuối lượt
đối phương, khi hết bài trên tay, khi bị nhắm đến), served by `GET /api/keywords` and listed by the rules guide.
**In-text terms** (`EFX-009`): a keyword with `InText` (`in_text: true` in JSON) is not a trigger but a term used inside an effect body; `EffectText` colours every exact (case-sensitive) occurrence of its label in the body, with the same tooltip (`effectTerms` in `ui/src/utils`). Two today. `normal_summon` (`EFX-043`): "Triệu hồi thường", a summon from the hand with the turn's summon, paying its cost; the `summon` event of `summon:*` carries `Event.Normal` (`normal: true`), effect summons (`from` set for deck/grave) and tokens never do. `special_summon`: "Triệu hồi ĐB" names the `placeEffectUnit` rules (free slot only, no turn summon, no cost, may attack but not change stance that turn), stated once in its explain; Slime, Dragon Egg, Dark Elf, Wolf Pup and Stone Golem use it.
`GET /api/keywords` returns the live
list `[{id,label,color,explain,in_text?}]`; the UI fetches it once per page and passes it down (`EffectText`, the
log's `effectLine`, the rules guide's "Từ khoá" tab), and the agent prompt is built from the same list. Add
a keyword by adding it here, never in the UI. `GET /api/cards` and the views carry `effects: [{trigger, text}]` (no top-level `trigger`/`text`).
**Khiêu khích** (`RUL-006`, spec `docs/superpowers/specs/2026-11-23-taunt-design.md`). Card YAML (cards only, never tokens): `taunt: true`; omitted in JSON when false. While the defender has a taunt monster on the field (either stance), only taunt monsters are legal attack targets (several: any of them); direct attacks are unchanged. The UI needs no targeting code (it reads `legal`); the keyword chip comes right after the summon cost in the rules line. Goblin Warrior and Ancient Guardian have it (`EFX-013`, `EFX-027`). An equip can grant it too (`EFX-047`, Knight's Shield no 34): the unit then counts as a taunt monster, the unit view carries `taunt_granted`, and the field detail chip reads `effectiveTaunt` while hand, catalog and deck builder keep the printed value. Guards: `TestEquipTauntLoaded`, `TestEquipNeedsAGrant`, `TestKnightsShieldShipped`, and the engine tests `TestEquipTauntRestrictsTargets`, `TestEquipTauntGoneWhenEquipDestroyed`, `TestEquipTauntGoneWhenUnitLeaves`, `TestEquipTauntOnPrintedTauntNoFlag`, `TestEquipTauntInBothViews`, `TestEquipTauntOnToken` (`internal/engine/field_spells_test.go`).
**Bất tử and Thu hồi** (`EFX-012`, `EFX-014`, spec `docs/superpowers/specs/2026-11-26-undying-recall-design.md`). Engine rules set in card data like Khiêu khích, no script (owner rule: same rule with another number = data; a per-card extra = an optional Lua hook at the engine-owned moment, added only when a card needs it). Card YAML (cards only): `undying: N` (1-9) and `recall: true`; omitted in JSON when 0/false. **Bất tử:** `resolveAttack` routes every battle destroy through `battleDestroy`: while `Unit.UndyingUsed` is below the effective Bất tử (`Card.Undying` + Bất tử granted by its equips, capped at 9; `EFX-041`) the unit stays, `UndyingUsed++`, event `protect` (player = owner, card, slot) and no `destroy` / Bị phá / Xuống mộ; HP damage still applies; once that battle damage has ended the game Bất tử no longer saves (the unit is destroyed, no `protect`; `TestUndyingNoProtectAfterLethalDamage`); orderings pinned by `TestUndyingSavedDefenderAttackerStillSelfDestructs`, `TestRecallNotAfterSelfDestruct`, `TestRecallNotAfterGameOverInBattle` and `TestUndyingResetsAcrossRealTurns` (real `end_turn`s, `EFX-020`); the attacker's Tiêu diệt does not fire on a saved defender. Only battle is stopped (never self-destruct, sacrifice or effect destroys). `undying_used` resets for **both** seats' units at every turn start (`drawPhase`). **Thu hồi:** `recall` runs last in `resolveAttack` (battle → defender's effects → Tiêu diệt → `after_attack` → Thu hồi), for a direct attack or a resolved battle, never in the `targeted` branch, never after game over, only if the same `*Unit` is in its slot: the slot empties, the card is inserted at a random position of the owner's hand, `g.rng.IntN(len(hand)+1)`, one draw per return (it may pass 5; the End-phase discard handles it), event `return` (public: the card was on the field) carrying `hand_idx`, the insert index, which `ViewEvents` keeps only in the owner's own view (the other seat's copy has it cleared; `log.jsonl` keeps it; `TestViewEventsHandIdxOwnerOnly`, `TestRecallHandIdxHiddenFromAgent`; also `TestRecallInsertsAtHandIdxKeepingOrder`, `TestRecallLandsBeforeTheEndForSomeSeed`, `TestRecallIdxDeterministicPerSeed`, `TestRecallEmptyHandIdxZero`; the extra `g.rng` draw means an old log stops replaying from its first return, no replay feature yet, `RPL-001`; spec `docs/superpowers/specs/2026-11-26-recall-random-position-design.md`, `EFX-021`, `WEB-017`); no destroy, bonuses and counters are lost. UI: chips `Bất tử (N)` / `Thu hồi` after Khiêu khích (`flagLines`); a slot whose unit still has a save shows the flame-orange shield (`data-shield`, `FieldZone`), gone once spent; `protect` flashes that shield (`shieldFlash`), or breaks and fades it on the last save (`shieldBreak`, `data-shield-breaking`; nothing under reduced motion), `return` flies the card to the hand, and every own-hand flight (draw, return) aims at its arrival index from `handArrivals` (draw = end, return = insert at `hand_idx`, earlier arrivals in the same step shift; `EffectsLayer` takes a `handLength` prop; a missing `hand_idx` counts as the end; `EFX-021`, `WEB-017`; vitest `handArrivals` cases, story `Duel/EffectsLayer` `KillDrawThenReturn`). Phoenix Warrior: Hiến tế 2 + `undying: 2` (`EFX-029`); Ancient Guardian: Hiến tế 1 + `taunt: true` + `undying: 1` (`EFX-027`); Shadow Assassin: `recall: true`.
**Phe (factions)** (`CRD-005`, spec `docs/superpowers/specs/2026-11-26-faction-design.md`). Ids and labels live in Go, `engine.Factions`: `dragon` Rồng, `goblin` Goblin, `forest` Rừng, `knight` Hiệp sĩ. Card YAML (cards only): `faction: <id>`, a single value; a card may have none, and then it simply has no faction: no `Phe:` line, no label, no filter option (owner decision 2026-11-26: there is no "Đánh thuê" concept) (omitted in JSON); tokens never have one; an unknown id is a load error naming the card (`TestFactionUnknownRejected`, `TestTokenFactionRejected`). `cards.LiveFactions()` adds the theme token (`faction.<id>`) and is served by `GET /api/factions` (`internal/server/factions.go`, session-gated like the rest of `/api/`); `GET /api/cards`, the views and MCP results carry `faction`. Effects read it through a `faction` key in Hiện diện, `sacrifice_match`, `count_own_field` and `hand_cards` (exactly one of name/contains/faction); `engine.Presence.Matches` is the one matcher. UI: the `Phe` filter in the catalog and the deck builder, and a `Phe:` line (`FactionLine`) in every card detail panel, **never on the card face** (owner decision: two face placements were built and reverted). The agent prompt lists the factions from `engine.Factions` (`TestPromptFactions`). Series display name is "Thế giới Huyền ảo" (code `BAS`). Guards: `TestFactionLoaded`, `TestLiveFactions`, `TestFactionsRoute`, `TestFactionsRouteGated`, `TestPresenceFactionMatches`, `TestSacrificeMatchFaction`, `TestCountOwnFieldFaction`, `TestHandCardsFaction`, `TestGoblinKingTextMatchesBehaviour`. Goblin King and Queen use it; the rest of the pool's membership is in `data/cards/basic.yaml`.
**Hiện diện** (`RUL-007`, spec `docs/superpowers/specs/2026-11-23-presence-design.md`). Card YAML (cards only): `cost: { presence: { name: "<text>" } }`, `{ contains: "<text>" }` or `{ faction: "<id>" }` (exactly one; text 1-40 chars trimmed, `faction` an id from `engine.Factions`; a `cost:` needs sacrifice, hp or presence). A summon is legal only while a monster that matches (case-sensitive on `Card.Name`: `name` = equality, `contains` = substring; `faction` = the same faction, tokens never match) is on the summoner's own field: monsters and tokens (by name), either stance. Nothing is paid and no event fires. With Hiến tế, a sacrifice set is legal only if at least one matching monster stays outside it. Shown as the first cost part: `Hiện diện ("Goblin Queen")` / `Hiện diện (tên có "Goblin")` / `Hiện diện (Phe Goblin)`. Colour token `keyword.presence` (emerald). Goblin King needs "Goblin Queen". The UI and MCP never evaluate it (they read `legal`).
**Activated effects** (`EFX-005`, spec `docs/superpowers/specs/2026-11-23-activated-effects-design.md`, plan `docs/superpowers/plans/2026-11-23-activated-effects.md`). A card whose effects list `per_turn` (a field monster) or `from_graveyard` (a card in its owner's graveyard) runs `on_activate` only when its owner picks the legal action `activate:field:<slot>` or `activate:grave:<idx>` (type `activate`; `grave_idx` is the index into that player's `discard`, oldest first). Legal only in the owner's own Main 1 / Main 2 while no decision is open or queued; tokens never activate; no summon is used and nothing is paid. **Once per turn:** `Unit.Activated` (`activated` in the views, omitted when false) for a field monster, a per-player graveyard set (`graveUsed`, by index) for the graveyard; both reset at the owner's turn start. A graveyard card stays in the graveyard unless its effect moves it (`ctx.summon_self`, Dark Elf). Events: `activate` (`slot` for a field monster, `detail` `grave:<idx>` for a graveyard card) then `effect` (`detail` = the trigger). `add_atk` only when `ctx.trigger` is `per_turn`; `offer` is allowed in `on_activate`. An optional `can_activate` hook gates `activate:field` (the action is listed only while it returns true; `ActivationGate`), and an activation may sacrifice its own unit (`ctx.sacrifice_self()`, see the API). Goblin Queen uses it (`Mỗi lượt`, `EFX-008`), Dragon Whelp (`EFX-011`) and Squire (`EFX-016`) use the gate and the self-sacrifice. The UI: the field menu lists "Kích hoạt" for `activate:field`; the graveyard viewer (`GraveyardDialog`, `G` or a click on a pile) lights a card whose `activate:grave:<idx>` is in `legal` and the opponent's graveyard is read-only. **Environments (`EFX-044`):** `activate:env` is the third form: your own environment with a `per_turn` effect is a cursor stop (even when it is the only legal action) whose menu reads "Kích hoạt" (`isEnvActivation`, `ui/src/utils/cursor.ts`), the zone is dimmed while `env_activated`, and the log line is the field one. Stories `Pages/DuelPage` `EnvironmentActivate` / `EnvironmentActivated`.
**Counters and Cuối lượt** (`EFX-011`, `EFX-016`; spec `docs/superpowers/specs/2026-11-25-counters-design.md`, plan `docs/superpowers/plans/2026-11-25-counters.md`). A unit carries up to 2 counters per kind (Trưởng thành, Thiện, Ác); the UI shows them as `CounterPills` on the board and in the detail, the log has a line for the `counter` event, and the rules dialog has a "Counter và Cuối lượt" section (`docs/HowToPlay.md` states the same). Dragon Whelp: Tiêu diệt +1 Trưởng thành; at 2, `Mỗi lượt` sacrifices it and summons Legendary Dragon from hand or deck. Squire: Cuối lượt +1 Thiện if it did not attack, Tiêu diệt +1 Ác; at 2 of either, `Mỗi lượt` sacrifices it and summons Elite Swordsman (Thiện) or Dark Knight (Ác).
**Elite Swordsman and Dark Knight** (`EFX-018`, `EFX-019`; spec `docs/superpowers/specs/2026-11-25-elite-knight-design.md`, plan `docs/superpowers/plans/2026-11-25-elite-knight.md`). Elite: Trên sân +1 ATK to the owner's other monsters (tokens included); Bị phá summons a Squire from hand, grave or deck (private source step, as Dragon Egg). Dark Knight: Khi tấn công, the attacked monster fights at -2 ATK / -2 DEF (that battle only, floor 0); Mỗi lượt, pay 2 HP (needs HP > 2) for one more attack (`Unit.ExtraAttacks`; the UI shows a `+N lượt đánh` pill). Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**Elf Archer and Dark Elf** (`EFX-022`, `EFX-023`; spec `docs/superpowers/specs/2026-11-26-elves-design.md`, plan `docs/superpowers/plans/2026-11-26-elves.md`). Elf Archer: Khi tấn công, the attacked monster fights at -3 DEF (that battle only, floor 0), the same `on_attack` as Dark Knight with `{ target_def = -3 }`; it only matters against a monster in defense, and a win over a defense-stance monster still deals ATK-DEF to its owner. Dark Elf: Dưới mộ, pay 3 HP (needs HP > 3) and Triệu hồi ĐB itself in defense through `ctx.summon_self`; one free slot summons at once, several open a public slot decision with no skip. Activating with a full field or HP <= 3 is legal and wastes the once-per-turn mark (the spec allowed it). Both spams (several copies each once; revive, use as Hiến tế, revive again) are owner-approved and pinned by `TestDarkElfTwoCopiesEachOnce` / `TestDarkElfSacrificeLoop`: do not "fix" them. Story: `Pages/DuelPage` `DarkElfFromGraveyard`. Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**Forest Guardian and Treant** (`EFX-025`, `EFX-026`; spec `docs/superpowers/specs/2026-11-26-healers-design.md`, plan `docs/superpowers/plans/2026-11-26-healers.md`). Both are `per_turn` and sacrifice to heal, and both are gated at full HP: `can_activate` needs `owner_hp() < max_hp()` (owner decision), so activating never wastes the once-per-turn use. Forest Guardian: a public decision `heal` / `skip`; `heal` is `sacrifice_self` then `heal(4)`, partial at the cap. Treant: needs another own unit too; a public decision `slot:<n>` ("<name> (DEF <def>)") per other own unit plus `skip`; `ctx.sacrifice(slot)` then `heal(def)` when the printed DEF is at least 1. A token can be sacrificed (it vanishes) and so can a Bất tử monster; the sacrificed card's Xuống mộ fires before the heal. Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**Spell cards** (`RUL-011`, done in 1a + 1b; spec `docs/superpowers/specs/2026-11-26-spell-cards-design.md`, plans `docs/superpowers/plans/2026-11-26-spells-1a.md` and `2026-11-26-spells-1b.md`). Card YAML: `type: spell` + `spell: instant | equip | environment` (no ATK/DEF, no monster keys; an instant needs effects, an equip or environment takes none and no script; a spell cannot be a token). An equip has `equip: {atk?, undying?, taunt?, faction?}` (at least one of `atk` / `undying` / `taunt`, `atk` / `undying` each 1-9, `taunt` a boolean that grants Khiêu khích while the equip is on the unit, `EFX-047`: a unit counts as a taunt monster when its card or an attached equip has it, the attack-target rule reads that, and unit views carry `taunt_granted` only when the equip grants it and the card does not print it; `faction` an id from `engine.Factions` limits it to that Phe: `cast:<hand>:<slot>` is listed only for own units of it, never a token; `EFX-041`), an environment `environment: {atk, faction?}` (ATK 1-9, `faction` an id from `engine.Factions`, none = every monster); their display text is `text:` (`Card.Text`, plain rules text on faces and in the detail), since they have no `effects.list`. **An environment may also carry `effects` with only the trigger `per_turn` (`EFX-044`)**: a script, an optional `can_activate` gate, and its own `text:` (still required; the UI draws the effect and skips `text` when an effect body exists, `hasEffectBody`). The owner activates it with `activate:env` (type `activate`, no `field_idx` / `grave_idx`), once per turn in their own Main 1 / Main 2 with no decision open; the mark (`SideView.env_activated`, omitted when false) resets at the owner's turn start, when a new environment is placed and when the zone is destroyed. Events: `activate` with `zone: "env"`, then `effect` (`detail` `per_turn`). A passive environment is unchanged. A unit's Bất tử saves are `card.undying` + the `undying` of its attached equips; the view's `undying_bonus` (omitted when 0) carries the equip part, the battle and the UI shield read the sum, and the saves used (`undying_used`) stay counted when the equip leaves. The legal action `cast:<hand>` (type `cast`) exists only in the owner's Main 1 / Main 2, with no decision open or queued, and only when the card's `can_cast` gate (if any) is open. It uses no summon and has no per-turn limit; a spell counts toward the 5-card hand. Events: `cast` (`detail` = spell kind), then `effect` (`detail` `cast`); then the card goes to the graveyard with **no** `discard` or `destroy` event. **Every monster path skips spells:** `summonActions`, `Presence.Matches` (so `hand_cards` filters, Hiện diện, `sacrifice_match`, `count_own_field`), `HasCard`, the `summon_card` pick and `SummonSelf`; `TestSpellNeverSummoned` guards it. A hand spell is hidden like any hand card; Lucky Rummage's discard choice is a private decision. UI: a frame per card type (owner-approved 2026-11-26, story `Card/CardTypeFrames`; monsters unchanged): a spell is azure (`card.spell*`), a trap magenta-rose (`card.trap*`; Ancient Oath is the first trap, `RUL-012`), on border, rim, bands and art window edge; **no type or kind word on any face at any size**. `TypeEmblem` leads the name row (circle with `LuSparkles` instant / `LuSword` equip / `LuMountain` environment; trap = square with `LuTriangleAlert`; its `aria-label` "Lá Phép" / "Lá Phép Trang bị" / "Lá Phép Môi trường" / "Lá Bẫy" = `typeName`, also what `cardLabel` reads), `TypeFooter` is a thin, empty `aria-hidden` strip where a monster has ATK/DEF, and `TypeWindow` shapes the art window (spell arched top, trap cut corners; on full art the whole art layer). The kind in words (`SPELL_KIND_LABEL`, `cardTypeLine` "PHÉP · Trang bị" / "BẪY") shows only beside a face: `CardTypeText` in the detail panels and the graveyard list. The "Dùng" entry in the hand menu, the `cast` log line, and rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both). **Zones and the field spells (1b).** Each side has `Ruleset.SpellSlots` Phép/Bẫy zones (default 3; 0 means the default) and one environment zone, public in both seats' views (`SideView.spells` `[{card, equip_to}]`, `SideView.env`). `cast:<hand>:<slot>` equips one own monster (tokens included, while a zone is free; `Action.FieldIdx` = the target), `cast:<hand>` places an environment (a new one replaces the old: `cast`, then `destroy` of the old with `zone: env`, then the new takes the zone). `Event.Zone` names a zone (`"0"`..`"2"` or `"env"`) on a `cast` and a `destroy`; the equip `cast` also carries `Target`, the equipped monster's card. The ATK bonus is computed from the zones on every read and added into `atk_aura` (capped at 99), so battle and views agree (`TestEquipATKInBattle`, `TestSpellBonusCapped`). **`leaveField` (`internal/engine/field_spells.go`) is the only writer of nil into a monster slot** (battle destroy, self-destruct, summon-cost sacrifice, `sacrifice_self`, `ctx.sacrifice`, Thu hồi): it detaches the unit's equips in ascending zone order, each a `destroy` event with its zone then the graveyard, and **the monster's own leave event comes first**; a Bất tử save keeps the equips (`TestEquipDetachesOnEveryLeave`, `TestSummonIntoFreedSlotHasNoEquip`). Cards: Iron Sword (no 23, equip +2 ATK), Ancient Forest (no 24, environment +1 ATK to Rừng, faction `forest`), Gust (no 25, instant: `can_cast` = a spell on the field, a public decision with no skip, ids `p<player>:<zone>`, `ctx.destroy_spell`). UI: the Phép/Bẫy row is 120x40 strips (emblem + name) under your monsters and above Claude's, the environment a 0.75-scale card beside each monster row; an equip's casts collapse into one "Dùng" entry then a target step; `cast` flies the card to its zone (Claude's face down until it lands) and a zoned `destroy` flies it to the graveyard. Guards: `internal/engine/field_spells_test.go`, `internal/cards` `TestEquipLoaded` / `TestEnvironmentLoaded` / `TestFieldSpellValidated`, `internal/effects/field_spells_cards_test.go`, `TestAgentCastsEquipThroughMCP` / `TestGustPublicDecision` (`internal/mcpserver/spell_test.go`), `TestPromptFieldSpells` (`internal/agent`); stories `Pages/DuelPage` `EquipSpell` / `EnvironmentSpell` / `GustDestroysEquip` / `FullSpellRow`, `Duel/DuelTable` `SpellsBothSides`, `Duel/EffectsLayer` `SpellCast` / `SpellDestroy`.
**Trap cards** (`RUL-012`, done 2026-11-27; spec `docs/superpowers/specs/2026-11-27-trap-cards-design.md`, plan `docs/superpowers/plans/2026-11-27-trap-cards.md`, record in `docs/decisions.md`). **Card data:** `type: trap` (no `spell:` kind, no ATK/DEF, no monster keys, never a token; it may carry `faction`) with `effects.script` and an `effects.list` of exactly one effect whose trigger is `attacked`; no effect, another trigger or two effects is a load error. **Set:** legal action `set:<hand>` (type `set`) in the owner's own Main 1 / Main 2, no decision open or queued, while a Phép/Bẫy zone is free; it takes the **lowest free zone** (owner-neutral ruling: no `set:<hand>:<zone>`, the zone has no rules meaning), uses no summon, has no per-turn limit; event `set` {player, card, zone}. Every monster path skips traps as it skips spells. **Hidden zones, and the exact redaction points:** the owner's view of the zone carries the card and `face_down: true`; the other seat gets a blank `{type: "trap"}` card (no id, name or printing) with `face_down: true`; `ViewEvents` blanks the `set` event's card the same way for the other seat; the window's decision card is the blank trap card; `ctx.spell_cards()` lists a face-down card with `id = ""`, `name = ""`, `face_down = true` for **both** sides (it feeds public decisions); Gust labels it "Lá úp (ô N)" and can destroy it, and the `destroy` event then reveals it (it goes to the public graveyard). Anti-goal: nothing may let the other seat (human or agent: view, event, MCP result, Lua) learn a face-down id or name before it fires or leaves the field. **The window:** when `attack:<i>:<j|direct>` is played, before anything of the attack (before `Attacked` is set), the engine lists the defender's **firable** traps: face down, set in an earlier turn (`SetTurn != turn`, so never in the set turn), trigger `attacked` handled by a loaded script, and `can_trigger` true. None: the attack resolves as before. Some: event `declare` {player = attacker, card, slot, target card + `Event.TargetSlot`, or `detail` `direct`}, then a **private** decision (decider = defender, `window: "trap"`, trigger `attacked`, options `trap:<zone>` labelled with the trap's name in zone order, plus `skip` "Bỏ qua", all built by the engine); the attacker has no legal action while it is open. One trap per attack, no chains. **Answer order:** `trap:<zone>` emits `trap` {player = owner, card revealed, zone}, then `effect` (`detail` `attacked`), then `on_trigger` runs (read-only); the zone empties and the card goes to the graveyard with **no** `destroy` / `discard` event; then the attack resolves as today with the attacker's effective ATK lowered by `attacker_atk` for that battle only (floor 0, never stored), for a battle and a direct attack alike; the `attack` event carries `attacker_mod` (omitted when 0). `skip` resolves the attack as today. **Resume guard:** the attack resolves only if the attacking unit is still the same `*Unit` in its slot, a targeted defender is still the same `*Unit` and the game is not over; otherwise it is dropped and the attacker keeps its attack. **Timeout (human seat only):** `internal/match` arms a timer when a trap window opens for seat 0 (`TrapWindowTimeout` = 45 s, `match.go`), keyed to that window; if the same window is still open when it fires the match plays `choose:skip` for seat 0 with reason `timeout` through the normal `Apply` path (logged, replayable); answering, game over, a new window or closing the match disarms it, and the timer waits for the match lock. The agent seat has no timeout (`AGT-006`); write errors of the timeout skip go to `slog`. The WS state carries `decision_deadline` (unix ms, `internal/server/ws.go`) while the human's window is open; the engine stays clock-free. **Owner decisions 2026-11-27:** the window opens only when a set trap can fire (the opponent can read the pause as "a set card fits this attack"; accepted); the 45 s human timeout; the proving card is Ancient Oath only; a trap never fires in the turn it was set; the name Ancient Oath / Lời Thề Cổ Xưa. **Ancient Oath** (`ancient_oath`, no 35, rare, Rồng): `can_trigger` is `ctx.event.target ~= nil and ctx.event.target.faction == "dragon"` (a direct attack or a non-Rồng target never opens the window), `on_trigger` returns `{ attacker_atk = -3 }`; the effect text is the builder's wording of the owner's sentence. **Agent:** the `play` description and the prompt (`claude.md.tmpl`) name `set:<hand>`, the window (`choose:trap:<ô>` / `choose:skip`, private, decided on the opponent's turn; `wait_for_my_turn` wakes for it) and forbid naming the agent's own face-down trap in a `reason` or any human-visible text before it fires. **UI:** the hand menu entry "Úp" for a legal `set`, face-down zone strips ("Lá úp"; the owner also sees the name), a `set` flight (face down for the opponent), log lines for `set`, `declare`, `trap` and the attacker mod, the `DecisionDialog` titled "Phản hồi đòn tấn công" naming attacker and target from the `declare` event with a countdown from `decision_deadline`, and the hint "Claude đang cân nhắc phản hồi…" (no card name) while Claude decides. Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both). **Left open:** other trigger events (phase start, `EFX-050`), chains, traps that cancel or redirect an attack, and the other faction traps (`EFX-033`..`EFX-035`). Guards: `internal/engine/trap_test.go`, `internal/cards/trap_test.go`, `internal/effects/trap_test.go`, `internal/effects/ancient_oath_test.go`, `internal/mcpserver/trap_test.go` (`TestTrapFaceDownNoLeakToAgent`, `TestAgentAnswersTrapWindowThroughMCP`, `TestPlayDescriptionMentionsSet`, `TestGustLabelsFaceDownTrapWithoutName`), `internal/match/trap_timeout_test.go`, `internal/server/trap_deadline_test.go` (`TestStateDecisionDeadline`), `TestPromptTraps` (`internal/agent`), stories `Board/SpellZone` `FaceDownOwn` / `FaceDownOpponent`, `Duel/DecisionDialog` `TrapWindow` / `TrapWindowNoDeadline`, `Duel/EffectsLayer` and `Pages/DuelPage` `TrapSet` / `TrapSetAndFire` / `OpponentTrapWindow`.
**Battle Mage** (`EFX-028`; spec `docs/superpowers/specs/2026-11-26-battle-mage-design.md`, plan `docs/superpowers/plans/2026-11-26-battle-mage.md`). `per_turn`: `can_activate` is `not ctx.attacked` (either stance, turn 1 allowed: owner decision), `on_activate` is `ctx.damage(2)` to the opponent (it can win the game) then `ctx.end_attacks()` (no attack that turn, extra attacks cleared). The log reads "<dealer> gây N sát thương (<card>)". Story: `Pages/DuelPage` `BattleMageDamage`. Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**Wolf Pup and Stone Golem** (`EFX-030`, `EFX-031`; spec `docs/superpowers/specs/2026-11-26-wolf-golem-design.md`, plan `docs/superpowers/plans/2026-11-26-wolf-golem.md`). Both are Bị phá and use existing API only. Wolf Pup: a **private** one-step decision (owner decision 2026-11-26): `attack:<slot>` / `defense:<slot>` for each free slot plus `skip`, summoning another Wolf Pup from the deck with `summon_card` (the deck reshuffles). The step opens whenever a slot is free, even with no pup left in the deck (then only `Bỏ qua`), so opening it tells the opponent nothing; the `has_card` check lives in `choice_options`, because it works only in private-decision hooks. Hiến tế and discard do not trigger it. Stone Golem: **compulsory**, no decision: two `rubble_token` (Rubble 0/2) in defense in the lowest free slots (the Golem's own slot counts; one free slot gives one token). The token has all four printings (art `rubble_token.webp`, manga `rubble_token_manga.webp`, record `data/cards/art/rubble_token.md`), and vanishes when destroyed. Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**The eight ready faction cards** (`EFX-032`..`EFX-035`, cards no 26-33, shipped 2026-11-27; spec `docs/superpowers/specs/2026-11-27-ready-faction-cards-design.md`, plan `docs/superpowers/plans/2026-11-27-ready-faction-cards.md`). The faction items stay open in `TODO.md`; only these cards (the "ready" ones) are done, and the one engine change is `faction` on `ctx.own_field()` (Lua API v14, owner chose option (a)). Their art was added 2026-11-27 (`<id>.webp` on both printings, `normal` and `foil`; records in `data/cards/art/`). Names are English with `name_vi` (`Rồng Mẹ`, `Hoả Long Nhân`, `Goblin Già Làng`, `Tu Sĩ Rừng`, `Bụi Gai`, `Mưa Rừng`, `Thị Đồng`, `Kỵ Binh`); Dragon Matriarch's name was chosen 2026-11-27.
- **Dragon Matriarch** (6/7 epic, dragon, Hiến tế 1; `per_turn`): a **private** one-step decision, `hand:<ô>` ("Từ tay, ô N") / `deck:<ô>` ("Từ deck, ô N") for each free slot while `has_card` says the zone holds a Dragon Egg, plus `skip`; `summon_card` puts the Egg in defense (a deck take reshuffles). The step opens whenever a slot is free, even with no Egg (then only `Bỏ qua`), so the opponent learns nothing. `can_activate` is `#ctx.own_field() < ctx.max_field()` (a free slot; `free_slots` is not available in a gate, and the Matriarch itself counts on the field), so with a full field `activate:field` is not in `legal` and no use is spent (owner decision 2026-11-27, replacing the first ruling that left it ungated).
- **Fire Dragonkin** (5/2 common, dragon; `kill`): `ctx.damage(2)`. **Thornbush** (0/5 common, forest; `destroyed`): `ctx.damage(2)`. Both are dropped when the battle damage already ended the game; Hiến tế and an End-phase discard do not trigger Thornbush.
- **Goblin Elder** (2/4 rare, goblin; `per_turn`): the gate and the public decision read `own_field()[i].faction == "goblin"`. The Elder lists itself, so the gate needs **more than one** own Goblin; a token (faction `""`) or a faction-less card never counts. One `slot:<n>` option per other Goblin (label = the card name) plus `skip`; `ctx.sacrifice(slot)` then `ctx.draw(ctx.owner, 1)`.
- **Forest Cleric** (2/3 common, forest; `per_turn`): `can_activate` is `owner_hp() < max_hp()` (as Forest Guardian), `ctx.heal(2)`, no decision. **Forest Rain** (common, forest instant spell, `cast`): `can_cast` is HP below the maximum (owner ruling, so a spell is never cast for nothing), `ctx.heal(4)`; a spell may carry a faction (Ancient Forest does too).
- **Knight's Page** (2/2 common, knight; `destroyed`): Wolf Pup's one private step with `squire` from the deck. **Cavalier** (5/3 rare, knight; `attack`): Elf Archer's `on_attack`, `{ target_def = -3 }`.
Guards: `TestReadyFactionTextMatchesData`, `TestDragonMatriarch*` (incl. `TestDragonMatriarchNeedsAFreeSlot`), `TestFireDragonkin*`, `TestGoblinElder*`, `TestForestCleric*`, `TestThornbush*`, `TestForestRain*`, `TestKnightsPage*`, `TestCavalier*` (`internal/effects/ready_faction_test.go`), `TestKnightsPagePrivateStepNoLeak` / `TestDragonMatriarchPrivateStepNoLeak` (`internal/mcpserver/ready_faction_test.go`), `TestPromptReadyFactionCards` (`internal/agent`), Knight's Shield (no 34, `EFX-047`, a Trang bị that grants Khiêu khích to a Phe Hiệp sĩ unit; art `knights_shield.webp` added 2026-11-27, record in `data/cards/art/`), Sylvan Sovereign (no 38, `EFX-045`, legendary Rừng monster, Hiến tế 2; `heal`: the opponent loses the HP you just healed, no cap, two add up; art `sylvan_sovereign.webp` added 2026-11-27, record in `data/cards/art/`; guards above), Goblin Village (no 36, `EFX-044`, epic Môi trường, Phe Goblin, `per_turn`; art `goblin_village.webp` added 2026-11-27: `activate:env` opens a public `pick` of `summon` / `destroy` / `skip`; `summon` is Goblin Queen's private steps minus King and Queen; `destroy` picks an own Goblin (`sac:<slot>`, labelled "<name> (ô N)") then an opponent spell, and the sacrifice happens only when the spell is picked; guards `TestGoblinVillage*` in `internal/effects/goblin_village_test.go`, `TestGoblinVillagePrivateStepNoLeak` in `internal/mcpserver`), Dragon Scale Armor (no 39, `dragon_scale_armor`, Giáp Vảy Rồng, Trang bị Phe Rồng only: Bất tử 1), Dragon Heart (no 40, `dragon_heart`, Tim Rồng, instant: a **public** pick of an own Dragon Whelp, +1 Trưởng thành via `add_counter`; gate: a Whelp on the field; no skip, and the spell is spent even at the counter cap), Goblin Axe (no 41, `goblin_axe`, Rìu Goblin, Trang bị Phe Goblin only: +2 ATK), Goblin Rally (no 42, `goblin_rally`, Hiệu Triệu Khẩn Cấp, instant, castable only with no own monster on the field: up to two **private** steps, each picking a Goblin from the deck (not King/Queen) placed in defense in the lowest free slot; each step can be skipped and skipping the first ends the effect; the Goblin id list lives in the script and is pinned by a test; `TestGoblinRallyPrivateStepNoLeak` (`internal/mcpserver`) guards the steps), Knighting Ceremony (no 43, `knighting_ceremony`, Lễ Phong Tước, instant: a **public** pick of Thiện or Ác on an own Squire; gate: a Squire on the field; no skip, spent even at the cap) (all five: art added 2026-11-27, records in `data/cards/art/`; guards `TestFiveCardsTextMatchesData`, `TestDragonHeart*`, `TestGoblinRally*`, `TestKnightingCeremony*`, `TestFactionEquipsTarget` in `internal/effects/five_cards_test.go`, `TestDragonScaleArmorLoaded`, `TestGoblinAxeLoaded` in `internal/cards/faction_equips_test.go`, `TestPromptReadyFactionCards`; rules text in `docs/HowToPlay.md` + `HowToPlayDialog`, same wording in both), and the pool/faction pins `TestBasicPoolHasFortyThreeCardsNormalFirst`, `TestFactionLoaded`, `TestShippedCardPrices` (`internal/cards`). Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**Baby Goblin and the on-summon trigger** (`EFX-039`, shipped 2026-11-27; spec `docs/superpowers/specs/2026-11-27-summon-trigger-design.md`, plan `docs/superpowers/plans/2026-11-27-summon-trigger.md`, record in `docs/decisions.md`). Trigger `summoned` ("Khi được Triệu hồi thường"): only a Triệu hồi thường fires it, after the existing summon order (the `effect` event with `detail` `summoned`, then `on_summoned`); a Triệu hồi ĐB, a token or any effect placement never does. Baby Goblin (`baby_goblin`, no 37, 1/1 common Goblin, name_vi Goblin Con, normal + foil, art `baby_goblin.webp` on both): Dragon Egg's three private steps (source, slot, stance, optional `Bỏ qua`) summoning another Baby Goblin from hand or deck with `summon_card`. The step opens while a slot is free even with no other Baby Goblin anywhere (so the opponent learns nothing); the pup it places is a Triệu hồi ĐB, so it never chains (`TestBabyGoblinNoChain`; each Baby gives exactly 2 bodies, owner decision). The phase-start trigger is `EFX-050`, not built. Guards: `internal/effects/baby_goblin_test.go`, `TestBabyGoblinPrivateStepNoLeak` (`internal/mcpserver/baby_goblin_test.go`), `TestPromptBabyGoblin` (`internal/agent`). Rules text: `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
**Tiêu diệt** (`EFX-004`, spec `docs/superpowers/specs/2026-11-23-kill-trigger-design.md`). A card with a `kill` effect runs `on_kill` only when **the monster attacks and the battle destroys the defender while the attacker survives**: never on a direct attack, a tie (both destroyed), or while defending; a token victim counts. **Order:** battle -> the defender's Bị phá then Xuống mộ -> the attacker's Tiêu diệt (`effect` event with `detail` `kill`, then `buff`) -> `after_attack` self-destruct. Colour token `keyword.kill` (deep pink). Legendary Dragon: Hiến tế (2), "Tiêu diệt: +1 ATK." The UI shows `card.atk + atk_bonus + atk_aura` (`unitBonus`; display only; `atk_aura` is the Trên sân bonus, `EFX-007`): always the effective ATK: on the table with a separate "+N" pill (never read as a sum), in the detail as "ATK 11 (9+2)"; screen readers hear "11, cộng 2 ATK".
**Summon costs and self-destruct** (`RUL-005`, spec `docs/superpowers/specs/2026-11-22-summon-costs-design.md`).
Card YAML (cards only, never tokens): `cost: {sacrifice: 1-3, hp: 1-99}` and `self_destruct: [after_attack |
own_turn_end | opponent_turn_end | hand_empty | targeted]` (distinct, non-empty). Shipped prices (the owner sets them): Legendary Dragon Hiến tế 2,
Elite Swordsman and Dark Knight Hiến tế 1 (`EFX-015`), Dragon Whelp Hiến tế 1, Ancient Guardian Hiến tế 1 (`EFX-027`), Phoenix Warrior Hiến tế 2, Goblin Queen Hiến tế (1 Phe Goblin) (`RUL-009`, `CRD-005`). HP cost is legal only when HP > cost (never ends the game, not damage); sacrifice takes any
own monsters, tokens included, unless `cost.sacrifice_match: {name | contains | faction}` (`RUL-009`, spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`; exactly one key, text 1-40 chars trimmed or a faction id, needs `sacrifice`, same match as Hiện diện) limits the legal sets to matching monsters (tokens count for a name match, never for a faction). Shown `Hiến tế (1 "Goblin")` / `Hiến tế (1 đúng tên "X")` / `Hiến tế (1 Phe Goblin)`. Guards: `TestSacrificeMatch*` (`internal/engine/sacrifice_match_test.go`, `internal/cards/cards_test.go`); the new card may take a slot that is empty after the sacrifices; still one summon per
turn. Action ids: `summon:<hand>:<slot>:<stance>` or `summon:<hand>:<slot>:<stance>:<s1>,<s2>` (`Action.sacrifice`);
listing order is hand, sacrifice set, slot, stance. **Apply order:** hand -> HP paid (`cost` event) -> sacrificed
leave the field (`sacrifice` events, no `destroy`) -> new card placed (`summon`) -> sacrificed go to the graveyard,
firing Xuống mộ only. Self-destruct emits `self_destruct` (`Detail` = condition) then `destroy` (Bị phá then Xuống
mộ, no HP loss). Timing: `after_attack` after the attack, also when the target self-destructed on `targeted`;
`own_turn_end` / `opponent_turn_end` at End phase start, before the discard (the End phase waits for their
decisions); `hand_empty` once after each action, summoning the last card included; `targeted` destroys before the
battle, the attacker counts as attacked, no HP change. **Snapshot rule:** one snapshot of the field per check, walked
in field order, current player first; checked only while the game is not over.
**End phase pause:** the End phase stops while any decision is open or queued, then waits for discards,
and only then passes the turn; `end_turn` therefore does not always end in the opponent's `turn_start`
within one apply: the `turn_start` arrives with the answer to the decision. The UI replay is driven by
entry/state pairs, not by `end_turn`, so it needs no special case (story `Pages/DuelPage` `EndPhaseDecision`).

**File permissions.** Runtime files (`runs/`, lessons, agent workdir) are created `0o750` for
directories and `0o600` for files, `state/cardfight.db` included (chmod after open in `store.Open`; its
`-wal`/`-shm` side files are the driver's, inside the 0750 dir).

## UI serving and dev

- **SPA fallback** (`spaHandler`, `internal/server/server.go`): a path that is a file in the UI FS
  is served; any other path except `/api/`, `/ws/`, `/mcp/`, `/cards/` gets `index.html`. Those four
  prefixes answer a JSON 404 when unmatched, never the app shell. The whole thing sits inside
  `hostAllowList`. Server tests inject a fake UI through `Config.UI` (`fstest.MapFS`).
- **Card images**: `GET /api/cards` lists each card with `type` (always: `monster` for a monster or token, `spell` for a Lá Phép, with `spell` = its kind, `trap` for a Lá Bẫy), `effects` (`[{trigger, text}]`; only a card with an effect), `text` (an equip / environment spell's rules, its only ones; omitted when empty; `TestAPICardsSpellFields`) and `printings[{style, image?}]` (`image` is a URL);
  `GET /cards/img/{file}` serves from `data/cards/images/`. A printing's `image:` in the card YAML must be a **bare file name** (no `/`, `\`, `..`)
  with extension `.png/.jpg/.jpeg/.webp`; the file is opened through `os.Root`. A missing file only
  logs a warning at startup and the UI falls back to the art-less card.
  **Art focus:** a printing may set `focus_y: 0-100` (vertical %, from the top; out of range stops the load;
  `cards.Printing.FocusY`, `*int` so 0 is kept), served as `printings[].focus_y` (omitted when unset). `CardArt`
  crops with `object-fit: cover` at `object-position: 50% <focus_y>%`; unset = `DEFAULT_FOCUS_Y`: 20 for the framed
  windows (normal, foil, colorless, manga), which are wider than the portrait art, so a figure's head stays in;
  50 for full art. Set it only for an art the default still cuts (Squire: 10 on normal + foil). `cardArt()` and the
  catalog / deck builder pass it to `CardFace` as `focusY`. Guards: `TestPrintingFocusY`, `TestAPICardsShape`,
  `cardArt.test.ts`, story `Card/CardFace` `ArtFocus`.
  **Tokens** are declared in a card file's top-level `tokens:` list (`id` ending in `_token`, `name`, `atk`,
  `def`, `printings` with `normal` first; no `no`/`rarity`/`effect`, strict decoding). Token ids are unique
  across cards and tokens; a token is never in the pool, a deck or a pack (a deck line naming one is a load
  error). `GET /api/cards` lists tokens too as `{id, name, atk, def, type: "monster", token: true, printings}`, with no
  `series`, `no` or `rarity`.
  **Card names are English** (owner decision 2026-11-27): every card and token `name` is ASCII English, and its
  Vietnamese name is declared beside it as `name_vi`, every word capitalised (`Hiệp Sĩ Bóng Tối`; the shipped-data
  test checks it) (optional to the loader, 1-30 characters when present,
  `checkNameVI`). `name_vi` is **catalog display only**: it lives in `CardMeta` / `Token`, never in `engine.Card`,
  so no match view, MCP result or prompt carries it; `GET /api/cards` serves it as `name_vi` (omitted when
  empty) and only the `#cards` detail shows it, under the English name (`CatalogDetail`, `data-name-vi`, story
  `Components/Catalog` `DetailNameVI`). Name matching (Hiện diện, `sacrifice_match`, `count_own_field`,
  `hand_cards`) reads `name`. `TestShippedNamesEnglishWithVietnamese`, `TestNameVIValidated`
  (`internal/cards/names_test.go`) and `TestAPICardsNameVI` guard it.
  Every art file has its prompt recorded in `data/cards/art/<card_id>.md` (rules in
  `data/cards/art/README.md`): add or update that entry in the same commit as the image.
  `GET /api/cards` also carries `script` (the card's `effects.script` file name, only a card with an effect) and `art_record` (true when `data/cards/art/<id>.md` is a regular file, tokens included; `Config.ArtDir`).
  `GET /api/cards/{id}/script` and `GET /api/cards/{id}/art` (`WEB-014`) return that card's Lua file (`Config.EffectsDir`) and art record as `text/plain; charset=utf-8`: the file name comes from loaded card data, never from the request, opened through `os.Root`, 256 KiB cap, any miss (unknown id, no script, no record, a token's script) a JSON 404. They sit behind the session gate like every `/api/` route.
- **Vite dev** (`make web`) binds 127.0.0.1 and proxies only `/api`, `/ws` and `/cards` to
  127.0.0.1:8080 (port only overridable via `CARDFIGHT_PORT`, never the host) — never `/mcp`, which only the agent's per-match token guards and which relies on loopback. `/ws` must not set
  `changeOrigin` (the server checks Origin host == Host).
- **Keyboard model**: the duel table is playable without a mouse — arrows move a cursor over the
  hand, fields and HP box, Enter plays the highlighted legal action, Esc cancels. Fields are fixed
  slots (`null` = empty) and no cursor stop is an empty slot, except in the summon slot step: a
  hand card's menu has one entry per stance; with one empty slot the stance summons at once, with
  more the cursor jumps to the first empty slot, `←`/`→` walk only the empty slots (the
  `field_idx` of that card's legal summons), Enter summons there, Esc returns to the stance menu
  (the mouse clicks a lit empty slot). A card with a sacrifice cost adds a **sacrifice step** between stance and
  slot: choose N monsters with `←`/`→` + Enter to toggle (a click toggles a candidate); Esc there goes back to the
  stance menu, Esc in the slot step goes back to the sacrifice step with the choice kept; one legal slot sends at once. `V` view mode (the cursor reaches
  every visible card, yours and Claude's, on any turn; Enter does nothing, Esc/V go back), `B` enter battle,
  `E` end battle, `T` end turn, `L` open/close the log, **spell and environment zones** (`RUL-011`) are cursor stops only when nothing is legal and in `V` mode (the rule for Claude's monsters), except your own environment, which is also a stop while `activate:env` is legal (`isEnvActivation`, menu entry `Kích hoạt`); an equip's casts collapse into one `Dùng` entry in the hand menu, then an **equip target step** like the summon slot step (`←`/`→` over the monsters that are legal targets, Enter casts, Esc returns to the menu; one target casts at once), `G` the graveyard viewer (yours; a click on either pile opens that one, the opponent's read-only): arrows move, Enter activates a lit `Dưới mộ` card (once per `legal`, a held Enter never repeats), Esc closes and returns the keyboard to the table; `duelKeysEnabled` keeps the duel keys off while it is open, `H` the rules guide (`HowToPlayDialog`,
  also `Cách chơi` on the start screen and in the agent panel; it repeats `docs/HowToPlay.md`, so a rule
  change edits both), Space skips the replay of
  Claude's moves, `C` focuses the chat input (without typing a "c"; nothing while the chat is
  locked), where Enter sends and Esc returns focus to the table (`data-duel-root`). `useDuelKeys`
  ignores typing in form fields, so no duel key acts while you type in the chat, and is disabled
  during dialogs and in the log, so those keep Enter/Space. **Decision dialog** (`EFX-002`,
  `DecisionDialog`): opens when `view.decision.decider` is you **and** the replay is idle (so
  Claude's move that destroyed your card shows first); arrows move between its option buttons,
  Enter picks (sends that option's legal `choose:<id>`, once), Esc and a click outside do nothing
  (declining is the explicit `Bỏ qua` option); `duelKeysEnabled` keeps the duel keys off while it
  is open. When Claude decides, the table hint reads `Claude đang quyết định hiệu ứng <tên lá>…`.
  **Keyword tooltip** (`EFX-003`, `EffectText`): a keyword (`Bị phá:`, `Xuống mộ:`; coloured bold text, no fill, flowing inline in one " · "-separated `RulesText` paragraph; text tokens `keyword.<id>.text` on light faces, `.textOnDark` on dark)
  explains itself on hover only; it is never focusable and takes no focus, and any keydown closes it
  without handling the key, so `T`, `B`, `E` and the arrows still act while it is open.
  While the server's `chat_status` says off, busy (Claude typing) or no replies left, the send button is disabled and the chat input is
  `readOnly` + `aria-disabled`, never `disabled`: a disabled input drops its focus to `body`,
  and the table would then play the letters typed for the chat. The UI never evaluates rules: it
  only offers `legal` actions.
- **Card catalog keyboard** (`#cards`, `CardsPage` + `useCatalogKeys`): `Tra cứu bài` on the start
  screen. `/` focuses the search (nothing when focus is already in a form field), `←`/`→` move the
  cursor over the grid (`CATALOG_COLUMNS` = 6), `↑`/`↓` move by a row (clamped to the last card),
  Enter opens the detail of the highlighted card (a click does both), `S` / `P` (detail open, not in a form field) open that card's Lua script / art prompt record in `SourceDialog` (the script name and `Có ghi chép prompt` in the detail are the same buttons; a script is one Lua box highlighted by `highlight.js` core + Lua only (`highlightCode`, `ui/src/utils/highlight.ts`), a record is Markdown through `react-markdown` + `remark-gfm` with raw HTML not rendered, and an unclosed fence runs to the end as CommonMark says (`WEB-018`); every code box has a small copy icon (`LuCopy` → `LuCheck`, `aria-label` `Sao chép` / `Đã chép`), hidden without `navigator.clipboard`), and Esc steps back one level:
  in a form field it blurs, else an open detail closes, else it leaves to the start screen. While `SourceDialog` is open, Esc closes only it and every catalog key stands down (`sourceOpen`). A filter
  change re-clamps the cursor and the detail follows it (closed when nothing matches). The grid is
  `sortCatalog(filterCatalog(...))`; the count is shown over all cards, tokens included. The `Sở hữu` select (`Tất cả` / `Đã có` / `Chưa có`, left column) filters by `GET /api/collection`, tiles show `×N` and the detail `Đang có: N` / `Chưa có` per printing; when the collection fails to load the select is disabled with the note `Không tải được bộ sưu tập` and no counts show.
- **Shop keyboard** (`#shop`, `PackOpening` + `usePackKeys`): Tab moves between the pack tiles and `Mở gói`;
  Enter on a tile picks that pack and opens it at once (`PackTile` `onOpen`, a held Enter never repeats; a click only
  picks it, `WEB-015`), Enter on `Mở gói` opens the picked one, Esc leaves the shop. In the opening, Enter tears the pack (click or a 40px drag too),
  Space flips the next face-down card, `←`/`→` move the cursor and Enter flips it (or the next face-down card when the highlighted one is already face up), `A` (or `Lật
  hết`) flips the rest; in the overview (a grid of `OVERVIEW_COLUMNS` = 3) the detail panel always shows
  the highlighted card (hidden until the grid has settled and the last flip's reveal, legendary beat
  included, has played: `revealMs` in `motion.ts`, `LegendaryFlip`), `←`/`→` step through the cards, `↑`/`↓` change row (`moveRow`; down onto a
  shorter row lands on the last card), a click moves the cursor, Enter is `Mở tiếp` (ignored until that same moment, so Enter
  mashed through the last flips never skips the overview; `NextPackByEnter`), and Esc returns to the shop (Esc also leaves from the unopened pack and the error). The steps are a pure reducer
  (`utils/packOpening.ts`): an event that does not fit the step changes nothing, so a held Enter
  posts `POST /api/packs/{id}/open` once. Buttons sit in a `data-native-keys` bar and keep their
  own Enter/Space. Every animation is a theme keyframe; under reduced motion each becomes `fadeIn`.
- **Deck builder keyboard** (`#decks`, `DecksPage` + `DeckEditor` + `useDeckEditorKeys`): `Bộ deck` on the start screen. The
  list keeps native Tab/Enter on `Tạo deck` / `Sửa` / `Xoá` (confirm `Xoá deck "<tên>"?`); Esc leaves to the start screen. In the
  editor the keys act on one of two zones, the grid (`EDITOR_COLUMNS` = 4) or the deck column; **Tab / Shift+Tab switch zones**
  only on the page itself, a grid tile or a deck line; on a button, a link, a form field or a `data-native-keys` region (`keepsNativeKeys`)
  Tab moves focus natively, so every button stays reachable (`/` and `N` are ways into the tab order). Grid: arrows move, Enter (or a click
  on a tile) adds one copy of the highlighted card in the printing chosen in the detail, `[` / `]` change that printing (default:
  the first owned printing, else the card's first). Deck column: `↑`/`↓` select a line, Enter adds one copy of it,
  `Backspace`/`Delete` remove one. Anywhere: `/` search, `N` the name field, `Ctrl+S` / `⌘S` save (also from inside a field;
  the browser's save dialog never opens), Esc blurs a field, else leaves (`Bỏ thay đổi chưa lưu?` when dirty). A held key never
  repeats an add/remove. `+` and Enter are disabled at the copy limit or the owned count (`ui/src/utils/deckRules.ts`, which
  mirrors the server's rule order only for that and for the live message: **it uses 3 for every card**, since the server does
  not expose `data/limits.yaml`; the server stays the authority and its 400 shows on save). `Lưu` is enabled only when the
  deck is legal and the name is 1–40 characters. Unsaved changes live in `localStorage` under
  `cf:deck-draft:<username>:<id|new>` (every access in try/catch), restored on open with a notice and `Bỏ bản nháp`, and
  cleared on save, on a confirmed leave, and when that deck is deleted.

## Gotchas

- One match at a time. A second `POST /api/matches` gets 409 unless `force` is set, which stops
  the running agent (or a running review), closes the old match and drops it from the server map
  (`SRV-001`): a closed match answers `match.ErrClosed` to plays and chat. The old agent is
  stopped **outside** `s.mu` (`SRV-002`, `takeForced`; `createMu` serialises creates, taken before
  `s.mu`), and a stop error is only logged. Match ids are the
  creation second, de-duplicated against the map and existing `runs/<id>/` dirs.
- If the `claude` process dies mid-match the UI shows `stopped` with a restart button (resumes
  the session). Restart is refused once the match is over, on purpose.
- The CLI returns `thinking` blocks redacted, so the agent panel shows only visible text and the
  `reason` sent with each move.
- **The agent panel never shows a tool result's payload** (`WEB-004`): `ParseLine` (`internal/agent/stream.go`)
  forwards a `tool_result` with empty text (the UI shows "kết quả (ẩn: có thể chứa bài trên tay)"), because a
  result holds the agent's hand and its private decision options; an error keeps only its message before
  ". Legal:", with `choose:` ids masked (`errorSummary`, 200 runes). `runs/<id>/agent-stream.jsonl` keeps the full
  stream. The agent's own text and `reason`s are still shown; the prompt tells it never to name unplayed hand or deck
  cards (a request, not a guarantee). `TestParseLineToolResultHidesPayload` guards the filter.
- Killing `claude` kills its whole process tree (`AGT-004`, `internal/proctree`), and `WaitDelay` (2 s)
  stops `Wait` hanging on a stdout a survivor still holds. A wrapper install (`claude.cmd` -> node, a shell
  script) would otherwise orphan the real process and make `Stop` wait its full 10 s.
- `internal/agent/testdata/fakeclaude` is a stand-in `claude` binary used by the launcher tests. `FAKECLAUDE_GRANDCHILD=<file>`
  makes it start a `sleep 30` sharing its stdout (`TestStopKillsGrandchildHoldingStdout`).
