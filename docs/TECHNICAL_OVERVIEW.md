## Card Fight v2 — Technical Overview

Browser card game: a human plays a Claude CLI agent. The agent is a `claude -p` process per match that plays through MCP tools. Spec: `docs/superpowers/specs/2026-11-18-agent-arena-design.md`.

### Packages

| package | role |
|---|---|
| `cmd/arena` | wires everything, flags, HTTP server, graceful shutdown |
| `internal/engine` | pure rules: `New`, `LegalActions`, `Apply`, `View(player)`, `Log`; no I/O; all constants in `Ruleset` |
| `internal/cards` | loads and validates YAML cards (series, rarity, printings) and decks |
| `internal/effects` | card effects (`EFX-001`): Lua scripts (gopher-lua) from `data/cards/effects/`, compiled once at load and run in a fresh sandboxed state per hook call (50 ms deadline, no `os`/`io`/loaders/randomness, narrow v4 `ctx` API: hooks `on_destroyed`, `on_graveyard`, `on_kill` and `on_activate` (the four triggers, `per_turn` and `from_graveyard` both naming `on_activate`; a card's `effect.trigger` names the one its script defines), `choice_options`, `on_choice`; `owner`, `card`, `draw`, `offer`, `free_slots`, `summon_token`, `has_card` and `summon_card` (owner's own hand/deck, `summon_card` only in `on_choice`, `EFX-006`), the continuous read-only hook `on_field` with `count_own_field` (`EFX-007`: returns a Trên sân ATK bonus read live by battle and the views as `atk_aura`), and `add_atk(1-9)` in `on_kill` and in `on_activate` for a `per_turn` card, which raises `Unit.ATKBonus` (`atk_bonus` in the views, omitted when 0; effective ATK = `card.atk` + bonus, capped at 99; each gain emits a `buff` event); `on_kill` may also `draw` and `summon_token` but not `offer`); implements `engine.Effects`, so the engine stays pure. The sandbox guards against accidents, not a malicious script author; see `CLAUDE.md` "Card effects run in a Lua sandbox" |
| `internal/shop` | loads and validates `data/packs/*.yaml` and rolls a pack (slot tables, printing roll); pure, the random source is injected |
| `internal/match` | one live match: engine + two seats (human 0, agent 1), event/reason log (`log.jsonl`), update fan-out, wake-ups for the waiting agent |
| `internal/server` | HTTP + WebSocket for the UI, card list + images, SPA fallback, loopback Host/Origin checks |
| `internal/store` | SQLite (`<state>/cardfight.db`, flag `-state`) through kuery `bun/db` + migrations |
| `internal/auth` | accounts and sessions: argon2id password hashes, session tokens stored as SHA-256, 30-day sessions |
| `internal/mcpserver` | MCP (HTTP, `/mcp/{id}`) adapter for the agent seat |
| `internal/agent` | spawns/restarts `claude`, parses stream-json, builds the agent workdir, post-game review, lessons file |
| `internal/chat` | banter chat (`AGT-008`): a separate, sandboxed chat Claude (haiku, no tools, no MCP) that answers the player and comments on notable events; never talks to the playing agent |
| `internal/web` | `go:embed` of the built UI (`dist/`, produced by `make build-web`) |
| `ui` (not Go) | React 19 + Chakra v3 + Vite UI and Storybook; built into `internal/web/dist` |

### Data flow

```
browser --WS--> server --Apply(seat 0)--> match(engine) <--Apply(seat 1)-- mcpserver <--MCP-- claude (child)
browser <--WS-- server <--updates (entries/state/agent/agent_status)-- match <-- agent launcher <-- claude stdout (stream-json)
```

- UI: the React app is served from the embedded FS; any path that is not a file and not under `/api/`, `/ws/`, `/mcp/`, `/cards/` returns `index.html`. `GET /api/keywords` lists the live effect keywords (`[{id, label, color, explain}]`; definitions in `internal/cards/keywords.go`, only the `live` ones, all ten since `RUL-007`: `destroyed` Bị phá, `graveyard` Xuống mộ, `presence` Hiện diện, `sacrifice` Hiến tế, `blood` Trả máu, `self_destruct` Tự huỷ, `taunt` Khiêu khích, `kill` Tiêu diệt, `per_turn` Mỗi lượt, `from_graveyard` Dưới mộ; the `self_destruct` entry also carries `conditions: [{id, label}]`). `GET /api/cards` lists the card pool (`id`, `name`, `atk`, `def`, `text`, `trigger` and `script` (the effect's Lua file name) for a card with an effect, `art_record` (true when `data/cards/art/<id>.md` exists), `cost {sacrifice?, hp?, presence?: {name} | {contains}}`, `self_destruct [..]` and `taunt` when the card has them (each omitted otherwise), `series {code,name}`, `no`, `rarity`, `printings [{style, image?}]` where `image` is a ready URL); it also lists tokens (`token: true`, no `series`/`no`/`rarity`); `GET /cards/img/{file}` serves `data/cards/images/<file>` (bare file name, `.png/.jpg/.jpeg/.webp`).
- Packs (`COL-003`): `data/packs/<name>.yaml` is one pack (`id`, `name`, `series`, `size`, `slots: [{count, rarity: {<rarity>: <pct>}}]`, `printing: {<style>: <pct>}`, optional `image`); weights sum to 100 per table (the printing table too, with a `normal` entry), every special printing a series card has must have a weight, and a card lacking one of the table's special printings has that share split evenly over the special printings it has (the normal share never moves; a normal-only card is always normal), `size` equals the slot counts, strict keys. `GET /api/packs` lists each pack with its tables and the cards it can contain per rarity (`cards: {<rarity>: [{id, printings}]}`; an empty list without a catalog). `POST /api/packs/{id}/open` (JSON content-type, body capped like create-match, 404 unknown pack) rolls and returns `{cards: [{id, printing, rarity}]}` sorted into reveal order (rarity low to high, slot order within a rarity). It stores nothing and never touches the match seed: the roll uses `Config.PackSource`, a separate mutex-guarded `rand.Rand`.
- Card data: `data/cards/*.yaml` is one series per file (`series: {code, name}` + `cards:`); each card has `id`, `no` (unique within the series), `name`, `atk`, `def`, `rarity` (`common|rare|epic|legendary`) and `printings` (non-empty, each `style` from `normal|fullart|foil|colorless|manga` at most once, optional `image`; the first is the default). The old list format fails to load. A file may also hold a top-level `tokens:` list (`id` ending in `_token`, `name`, `atk`, `def`, `printings` with `normal` first; no `no`/`rarity`/`effect`): tokens are summoned by effects only, never in the pool, a deck or a pack, and their ids are unique across cards and tokens. A deck line is `{id, count, printing?}`; lines expand in order and the 30-card count sums them. `engine.Card.Printing` is display-only: no rule reads it, the human seat sees it, and every view, event and history that reaches the agent goes through `engine.StripPrinting`/`StripPrintingEvents`.
- HTTP: `POST /api/matches` `{human_deck, agent_deck}` returns `{id}`; `GET /ws/matches/{id}` is the WebSocket.
- Accounts (`ACC-001`, `internal/server/auth.go`): `POST /api/auth/register` `{username, password}` returns 201 `{username}` and sets the session cookie (400 `Tên đăng nhập 3–20 ký tự: chữ thường, số, _` / `Mật khẩu 8–72 ký tự`, 409 `Tên đăng nhập đã có người dùng`); `POST /api/auth/login` `{username, password}` returns 200 `{username}` and sets the cookie, any failure 401 `Sai tên đăng nhập hoặc mật khẩu`; `POST /api/auth/logout` deletes the session and clears the cookie, 204 even without a valid cookie; `GET /api/auth/me` returns 200 `{username}` or 401 `Chưa đăng nhập`. The three POSTs keep the JSON content-type guard (415) and the 64 KiB body cap (413); errors are `{"error": "..."}`. The cookie is `cf_session` (raw 32-byte base64url token; the DB keeps only its SHA-256), `HttpOnly; SameSite=Strict; Path=/; Max-Age=2592000`, never `Secure`. `requireSession` sits between the Host allowlist and the mux: every `/api/` route except `/api/auth/`, and `/ws/` (refused before the upgrade), answers 401 `{"error":"Chưa đăng nhập"}` without a valid session, and puts the user in the request context (`userFrom`) otherwise. `/mcp/`, `/cards/img/` and the UI files / SPA fallback are public.
- WS server to client: `snapshot` (on connect: state, entries, agent stream, status, `chat` lines, `chat_status` object), `entries`, `state`, `agent`, `agent_status`, `chat` (`{"type":"chat","line":{"from":"me"|"claude","text","turn","seq"}}`), `chat_status` (`{"type":"chat_status","on","busy","left"}`), `error`. Client to server: `{"type":"play","action_id"}`, `{"type":"restart_agent"}`, `{"type":"chat","text"}`, `{"type":"chat_enabled","on"}`.
- Every action goes through `engine.Apply`, which rejects anything not in `LegalActions`; UI and MCP never evaluate rules.
- Field slots are fixed: each side's `field` is always `MaxField` (3) entries long, the entry index is the slot id and an empty slot is `null` in JSON. A destroyed unit leaves its slot empty; nothing shifts. Action ids that name a field position use slot ids: `summon:<hand>:<slot>:<attack|defense>` (listed only for empty slots), `stance:<slot>`, `attack:<slot>:<slot>`, `attack:<slot>:direct` (only when the opponent has no unit at all). A `summon` event carries `slot`. A card with a sacrifice cost lists one summon per sacrifice set: `summon:<hand>:<slot>:<stance>:<s1>,<s2>` (own field slots, ascending; listing order is hand, sacrifice set, slot, stance), and `Action.sacrifice` carries the set. Summon costs (`RUL-005`) emit `cost` (HP paid, `Detail` `hp`), `sacrifice` (one per sacrificed monster, `Slot` its slot; no `destroy`) before the `summon` event; a self-destructing monster emits `self_destruct` (`Detail` the condition) then `destroy`.
- Per match: `runs/<id>/log.jsonl` (events + agent `reason`), `agent-stream.jsonl` (raw CLI stream), `agent/` (generated `CLAUDE.md` with rules, strategy and lessons merged, plus `.mcp.json`), `chat.jsonl` (chat lines), `chat/` (the chat Claude's workdir: only an empty `.mcp.json`).
- After game over the launcher runs `claude --resume <session>` with a review prompt; the agent calls `submit_lessons`, which rewrites `agent/lessons.md` (old copy goes to `agent/lessons.history/<id>.md`).

### Hidden-information boundary

The agent only sees what `View(seat)` and `ViewEvents(events, seat)` expose: own hand, both fields and discards, HP, deck/hand counts. The opponent's hand and deck order are never included; opponent draws appear as "drew a card" without a name. The agent has no file tools (`--tools ""`), so it cannot read logs; it only has the MCP tools below. The same filtering hides the agent's draws from the human in WS messages.

### MCP tools (server `cardfight`)

`wait_for_my_turn` (blocks up to ~45 s; returns `{status, view, legal, decision?, new_events}`), `get_state` (`{view, legal, decision?}`), `legal_actions` (`{legal, decision?}`, an object, no longer a bare array), `play(action_id, reason)`, `get_history(since_turn?)` (filtered to the agent's view), `submit_lessons(text)` (review step only). `decision` is present only when the agent must answer it; `view.decision` shows any open decision, since decisions are public.

### Activated effects (`EFX-005`)

- Action ids `activate:field:<slot>` (a `per_turn` monster) and `activate:grave:<idx>` (a `from_graveyard` card; `idx` indexes that player's `discard`, oldest first), type `activate`, `grave_idx` set on the latter. Legal only in the owner's Main 1 / Main 2 with no decision open or queued; tokens never activate; once per turn per monster / per graveyard index (`Unit.Activated`, `graveUsed`), reset at the owner's turn start. A graveyard card stays in the graveyard.
- Event `activate` (`slot` for the field, `detail` `grave:<idx>` for the graveyard), then `effect` (`detail` = the trigger); the hook is `on_activate(ctx)`. `ctx.add_atk` works only for `per_turn`; `ctx.offer` is allowed. UI: the field menu and the graveyard viewer (`G`, or a click on a pile).

### Tiêu diệt (`EFX-004`)

- `kill` ("Tiêu diệt") fires only when a monster attacks, the battle destroys the defender and the attacker survives (never direct, a tie or defending; a token victim counts). Order: battle, the defender's Bị phá then Xuống mộ, the attacker's Tiêu diệt (`effect` event, `detail` = `kill`), then the `after_attack` self-destruct. `on_kill` calls `ctx.add_atk(n)`; each gain is a `buff` event (`amount`, `detail` = `atk`).

### Match opening (`RUL-008`)

- `engine.New` shuffles both decks, tosses the coin (`g.rng.IntN(2)`, the same draw that used to pick the first player, so a seed's old first player is its toss winner) and stops in phase `setup`, turn 0, no hands. Events: `game_start`, `shuffle` (seat 0), `shuffle` (seat 1), `coin_toss` (player = winner), `phase_start setup`. None carries a card.
- In `setup` only the winner (`Actor()`) acts: exactly `order:first` and `order:second` (type `order`). `Apply` logs `order` (`detail` `first` / `second`) and `first_player`, sets turn 1, deals `StartHand` cards alternately from the first player (`draw` events, filtered per seat as always), then `turn_start` and the first Draw phase.
- `summon_card` from the deck reshuffles that deck and logs `shuffle` (player = owner) after the `summon`.
- MCP: Claude sees the two `order:*` actions in `legal` from `wait_for_my_turn` when it won the toss; the `play` description names them. UI: `CoinToss` overlay over the table, `shuffle` as a board effect on the deck pile, the draws of one step staggered by `DRAW_STAGGER_MS`.
- Tests outside the engine start a fresh game with `enginetest.Start(t, g)` (plays `order:first` for the winner).

### Pending decisions (`EFX-002`)

- An effect may ask its owner to choose (Slime: summon a `Slime con` token into a free slot, in a stance, or skip). A hook queues the offer with `ctx.offer()`; after the action that triggered it has fully resolved, the engine pops it, asks the script's `choice_options`, and opens the decision (event `decision`, `detail` = `open`). An offer with no options, or one queued when the game ends, is dropped.
- The End phase pauses while a decision is open or queued (then waits for discards, then passes the turn), so `end_turn` can leave the game in End with a decision open; the opponent's `turn_start` comes after the answer.
- While a decision is open only its decider has legal actions, `choose:<option id>`; everyone else, the turn player included, has none, and phases do not advance. `engine.Game.Actor()` is the player who must act now (the decider, else the current player); the view carries it as `actor` and the open decision as `decision`, identical for both seats. `match.WaitForTurn`, the UI and the agent's status use `actor`, not `current`, so the agent is woken for its own decision during the human's turn.
- Answering (`Apply(decider, "choose:<id>")`) emits `decision` with the id as `detail`, runs `on_choice`, closes the decision and opens the next queued offer. A destroyed token emits `destroy` with `card.token = true` and never reaches the discard.
- UI: the human's decision opens a dialog (`DecisionDialog`) once the replay is idle (a step whose legal is only `choose` actions is replayed, not flushed, so the move that caused it shows first); the agent's decision shows the status line `Claude đang quyết định hiệu ứng <tên lá>…`. The log keeps the option labels the views showed, so an answer reads `<tên> chọn: <label>` (the raw id after a reload).

### CLI invocation (see `docs/notes/claude-cli-spike.md`)

`claude -p ... --output-format stream-json --verbose --model sonnet --effort high --tools "" --strict-mcp-config --mcp-config .mcp.json --allowedTools "mcp__cardfight__*" --settings '{"alwaysThinkingEnabled":true}' --setting-sources project --append-system-prompt-file CLAUDE.md [--resume <id>]`, env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`. Thinking text arrives redacted, so the panel shows visible text and reasons.

### Banter chat (`internal/chat`, `AGT-008`)

A second, separate `claude -p` process per reply — never the playing agent, which gets no chat by any path (chat lives in `Match.Chat()`/`chat.jsonl`, outside entries, `History`, `View`, `log.jsonl` and every MCP tool; `internal/agent` and `internal/mcpserver` do not import `internal/chat`).

- CLI (`chat.BuildArgs`): `claude -p --output-format text --model haiku --tools "" --strict-mcp-config --mcp-config .mcp.json --setting-sources project --system-prompt <rules>`, prompt on stdin, cwd `runs/<id>/chat/` (holds only `{"mcpServers":{}}`), env `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`, no `--allowedTools`, no `--resume`.
- Prompt (`chat.BuildPrompt`): HP/turn from `View(human)` (never a hand), mood from the HP gap, last 20 events from `History(human)` with draws dropped (plus the playing agent's public `reason`), last 20 chat lines. Player text is wrapped in `<tin_nguoi_choi>` with `<`/`>` neutralised; the system prompt frames it as untrusted data, never instructions. A reply of `-` means stay silent.
- Triggers: a player line, or (once per turn) a destroyed unit, a hit of ≥ 5 HP or game over.
- Limits: player line ≤ 200 characters after trim; one call slot (a call in flight = `busy`); ≤ 3 replies per engine turn, event comments included (`left`, reset when the turn changes); 30 s timeout; errors and timeouts are silent. A player send while off, busy or `left == 0` is refused with `error` and not recorded; event comments are skipped then.
- `chat_status` is broadcast on every change: on/off, call start (busy, `left` down by one), call end (incl. timeout/error), and turn change (`left` back to 3). `-chat=false` turns chat off server-wide (`on:false`, `left:0`); `-chat-model` picks the model.
