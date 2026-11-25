# TODO

The index of open work for card-fight v2 (a browser card game where a human plays a Claude CLI agent over MCP). It lists what is open and what has been settled. It deliberately does not explain the design: that lives in `docs/superpowers/specs/2026-11-18-agent-arena-design.md` (spec), `docs/superpowers/plans/2026-11-18-agent-arena.md` (plan) and `docs/TECHNICAL_OVERVIEW.md`.

⚠️ This file goes stale silently. Tick or move an entry here in the same commit as the work.

⚠️ Refer to items by CODE (`EFX-001`), never by line number.

## The codes

| area | short for | what it covers |
|---|---|---|
| `EFX` | **ef**fe**x** | card effects: the script language, Spell/Trap behaviour |
| `RUL` | **rul**es | the engine's rules: hand limit, rule growth over time |
| `CRD` | **c**a**rd**s | card data and the tooling that produces it |
| `WEB` | **web** | the browser UI |
| `RPL` | **repl**ay | replaying a match from its log |
| `AGT` | **ag**en**t** | the Claude agent: prompt template, launcher, review |
| `SRV` | **s**e**rv**er | HTTP/WS/MCP server, match lifecycle, localhost security |
| `ACC` | **acc**ounts | users, login, sessions |
| `COL` | **col**lection | series, rarity, printings, the player's collection, deck builder, card shop/packs |

Codes are permanent and never reused. Take the next free number from the index below, never by counting entries.

Status words: `open` (in *Not done*), `done` (in *Done*), `refused` (in *Decided against*).

| code | status | what it is |
|---|---|---|
| `EFX-001` | done | Choose the effect scripting language (Lua) and ship the first card effect |
| `EFX-003` | done | Effect keywords (Bị phá, Xuống mộ): a trigger on each effect, chips and tooltips in the UI, `on_graveyard` |
| `EFX-004` | done | Tiêu diệt (kill) trigger: a monster that destroys a defender in battle fires an effect; `ctx.add_atk` and the ATK bonus; Legendary Dragon |
| `EFX-005` | done | Activated effects: "Dưới mộ" (activate from the graveyard) and "Mỗi lượt" (once per turn, only while on the field); `on_activate`, `activate:field/grave` actions, the graveyard viewer |
| `EFX-006` | done | Dragon Egg: summon a card from hand or deck (`ctx.has_card` / `ctx.summon_card`); effect-summoned units may attack the turn they appear |
| `EFX-007` | done | "Trên sân" continuous effects (`on_field`, `ctx.count_own_field`, `atk_aura`); Goblin King +1 ATK per other Goblin on your field |
| `EFX-008` | done | Goblin Queen: "Mỗi lượt: triệu hồi 1 Goblin từ tay" (card, slot, stance in three steps; the card step private to the decider) |
| `EFX-009` | done | "Triệu hồi đặc biệt" keyword for effect summons, coloured mid-sentence; Slime and Dragon Egg texts reworded |
| `EFX-010` | done | Dragon Egg's hand/deck choice becomes private to the decider (no "Whelp in hand: yes/no" for the opponent) |
| `EFX-011` | open | Dragon Whelp: Tiêu diệt adds a counter (max 2); sacrifice it with 2 counters to special-summon Legendary Dragon from hand or deck |
| `EFX-012` | open | Phoenix Warrior: Hiến tế 2; survives being destroyed in battle once per turn (reset at every turn end) |
| `EFX-013` | done | Goblin Warrior gets Khiêu khích (data only) |
| `EFX-014` | open | Shadow Assassin: after a battle or direct attack resolves and it survives, it must return to its owner's hand (not after a `targeted` self-destruct) |
| `EFX-015` | done | Elite Swordsman and Dark Knight cost Hiến tế 1 (data only) |
| `EFX-016` | open | Squire evolves: Thiện counters (turn ended without attacking) and Ác counters (Tiêu diệt) coexist; sacrifice with 2 of one kind to special-summon Elite Swordsman or Dark Knight |
| `EFX-017` | done | More than one effect per card: `effects: {script, list: [{trigger, text}]}`, one hook per listed trigger, `ctx.trigger` |
| `EFX-018` | open | Elite Swordsman: Bị phá: special-summon a Squire from hand, graveyard or deck; Trên sân: +1 ATK to your other monsters |
| `EFX-019` | open | Dark Knight: the monster it attacks fights at −2 ATK / −2 DEF (that battle only); Mỗi lượt: pay 2 HP first to attack once more |
| `EFX-002` | open | More card effects and Spell/Trap cards (the first effect shipped with `EFX-001`; choices shipped with Slime) |
| `RUL-001` | done | Enforce the 5-card hand limit |
| `RUL-002` | open | Grow the rule set incrementally |
| `CRD-001` | open | Tool converting `cards.cdb` to YAML |
| `WEB-001` | done | React UI |
| `RPL-001` | open | Replay a match from `log.jsonl` |
| `AGT-001` | done | Agent called a non-existent `end_turn` tool — DONE: template now says action ids are not tools (unverified against a real run) |
| `WEB-002` | done | `reason` was stamped on every event of an apply (log.jsonl, WS, get_history), not only over WS — DONE: only the action's own event carries it |
| `WEB-003` | done | UI checked end to end in a real browser by the owner (2026-11-25) |
| `AGT-002` | open | `AGT-001` fix not yet measured in a real match |
| `AGT-003` | open | Launcher depends on `--append-system-prompt-file`, absent from `claude --help` |
| `AGT-004` | open | Killing the agent does not reach grandchild processes |
| `AGT-005` | open | A crashed post-game review cannot be restarted |
| `AGT-006` | open | Per-turn agent timeout (spec §9) is not configurable |
| `AGT-007` | open | Rules in the agent prompt are hard-coded, not generated from `Ruleset` |
| `CRD-002` | done | YAML loader rejects unknown fields (since COL-001) and card names outside 1-30 characters |
| `CRD-003` | done | Bat Swarm, Shield Bearer and Iron Fortress replaced by Elf Archer, Dark Elf and Treant (same numbers, stats, rarity) |
| `SRV-001` | done | A force-replaced match leaves the server map and refuses plays and chat (`match.ErrClosed`) |
| `SRV-002` | done | A forced create stops the old agent outside the server lock; a stop error no longer blocks the new match |
| `SRV-003` | done | `/mcp/{id}` takes a per-match bearer token from the agent's `.mcp.json` |
| `SRV-004` | open | `wait_for_my_turn` can return `still_waiting` on the agent's own turn |
| `SRV-005` | open | `TestNoLeakAcrossTools` is vacuous for card names (escaped markers never match) |
| `WEB-004` | open | The human can read the agent's hand in the panel's tool results |
| `WEB-005` | done | Match id from the URL hash went into the WS URL unescaped — DONE: the React UI encodes it |
| `WEB-006` | done | Every card has art (Stone Golem last, 2026-11-25) |
| `RUL-003` | done | Player cannot choose which empty field slot a summon goes to |
| `WEB-007` | done | Agent panel: persistent model badge + basic/advanced view modes |
| `AGT-008` | done | Banter chat between agent and player, no effect on strategy |
| `WEB-008` | done | Game log highlights card names, players and damage |
| `WEB-009` | done | Animate board changes (hits, destroy → graveyard, draw) and arrow the player's attacks too |
| `RUL-004` | done | Summoned monsters attack the same turn (from turn 2); `SummonedCanAttack` defaults to true |
| `WEB-010` | done | Animate a summon: the card flies from the hand to its field slot |
| `WEB-011` | done | Keyboard view mode (`V`): the cursor can inspect every visible card, including the opponent's field |
| `WEB-013` | open | A WebSocket refused with 401 mid-match (logged out elsewhere, session expired) shows the duel's socket error, not the login screen |
| `WEB-012` | done | In-app "Cách chơi" rules guide with illustrations, from the start screen and during a match (`H`) |
| `WEB-014` | done | Catalog detail: read a card's Lua script and art prompt record in a viewer dialog with copy buttons (`S` / `P`) |
| `WEB-015` | done | Shop: Enter on a pack tile picks the pack and opens it at once |
| `WEB-016` | done | Detail card faces: the rules text box is capped and shrinks its font, so long rules no longer shrink the art |
| `COL-001` | done | Card series, per-series id, rarity and per-card printings |
| `COL-002` | done | Deck builder (`#decks`): named 30-card decks per account, built only from owned cards, played from the start screen (your seat only) |
| `COL-003` | done | Card shop (narrowed): free packs per series with published odds, opened with animations, nothing kept |
| `COL-004` | done | Part A of the collection: kept per account in SQLite, a wallet, priced packs (0 for now), ownership in the catalog |
| `COL-006` | open | Part B of the collection: earning currency, pack prices, pity and duplicate rules |
| `ACC-001` | done | Accounts: register / login, SQLite via kuery, a session gate on every API and WebSocket |
| `COL-005` | done | Card catalog page (`#cards`): every card and token in a filterable grid, with the missing-art and missing-effect gaps flagged |
| `RUL-005` | done | Summon costs (Hiến tế, Trả máu) and self-destruct |
| `RUL-006` | done | Khiêu khích (taunt): only taunt monsters can be attacked while one is on the field |
| `RUL-007` | done | Hiện diện (presence): a card can be summoned only while a monster with the named text is on your own field |
| `RUL-010` | done | A deck holds at most 3 copies of a card (printings counted together); `data/limits.yaml` lowers a card to 2, 1 or bans it |
| `RUL-009` | done | Hiến tế with a name filter: "Hiến tế (1 "Goblin")" sacrifices only monsters whose name matches (Goblin Queen's cost) |
| `RUL-008` | done | Match opening: coin toss, the winner chooses first or second, opening hands dealt card by card, deck shuffles animated |

## Done

v2 shipped on branch `v2-agent-arena` (PR #1): rules engine with per-player hidden views, YAML cards/decks, match coordinator with `log.jsonl`, HTTP/WebSocket server with a plain HTML UI, MCP tools for the agent, a launcher that spawns one `claude` CLI session per match and streams it to the panel, and a post-game review that rewrites `agent/lessons.md`. Verified by `go test ./... -race` and one real match against Claude (E2E 1 in `docs/notes/claude-cli-spike.md`). The capabilities themselves predate the code scheme and carry no codes.

- [x] `WEB-001` **The UI is now React (`ui/`), embedded in the binary via `internal/web`; the vanilla `web/` is gone.**
      Raised 2026-11-19 out of spec section 10; closed 2026-11-20 with phase 2 of the UI rebuild (spec `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md`). `WEB-003` (never exercised in a real browser) stayed open until checked against the new UI; closed 2026-11-25.

- [x] `WEB-003` **The browser UI has been played end to end in a real browser.**
      Raised 2026-11-19: E2E 1 ran with a WebSocket driver because nobody could click, so panel rendering, button enabling and reload behaviour were unchecked, and the final-review UI fixes ("Ván mới", WS give-up after 3 failures, agent_status exit code/stderr, error message kept) were checked only with a fake-DOM Node script (15/15). Closed 2026-11-25: the owner played a full match against Claude in Chrome on the React UI at `8de4653` (`make build`, accounts and deck builder included) and reported it working. ⚠️ Owner-reported, not instrumented: no automated browser test exists, and the agent's own attempt that day was blocked by a Chrome extension (`Cannot access a chrome-extension:// URL of different extension`), so nothing here is a recorded per-feature checklist.

- [x] `WEB-006` **Every card now has art: all 21 cards and `slime_token` declare `image:` on every printing.**
      Raised 2026-11-20 with the React UI (`WEB-001`). The full-art printing and the card image route work, but no printing declares `image:`, so every card renders art-less. Draw or pick one image per card into `data/cards/images/` and add `image: <file>` under one of its `printings:` in the card YAML (never at card level: the loader rejects unknown keys). Owner-made or freely licensed (CC) only — never artwork from existing games. Closed 2026-11-25 when Stone Golem, the last card without art, got its image (`stone_golem.webp` for `normal`, `foil`, `fullart`). Each image has its prompt in `data/cards/art/<card_id>.md`; manga images not yet used by a printing are kept there too.

- [x] `CRD-002` **The YAML loader is strict: an unknown field (typo `atck: 5`) is a load error, and a card name must be 1-30 characters after trimming.**
      Raised 2026-11-19 in the Task 6 review, as "an unknown field silently loads as ATK 0, and an empty `name` is accepted". ⚠️ The first half was already fixed and the entry was never updated: `decodeStrict` (`KnownFields(true)`) came with the card printings change (`6efb354`, `COL-001`) and covers card, deck and `limits.yaml` files. The second half was still true on 2026-11-25: tokens checked 1-30 characters, cards checked nothing. Closed 2026-11-25: cards now trim the name and require 1-30 characters, the same rule as tokens (longest shipped name: 16). Tests: `TestCardNameRequired` (empty, blank, 31 characters), `TestCardNameTrimmedAndThirtyAccepted`, `TestUnknownCardFieldRejected` (pins the `atck` case).
      → `internal/cards/cards.go`.

- [x] `SRV-001` **A match replaced by a forced "Ván mới" now leaves the server map, and a closed match refuses plays and chat.**
      Raised 2026-11-19 in the final fix wave: the old match stayed in `s.matches` with its log closed, so a stale tab could still apply human plays (the engine changed, then the log write failed) and the match was never freed. Closed 2026-11-25: `Match.Close` sets `closed` (a second `Close` is a no-op), `Play` and `AddChat` then return `match.ErrClosed` before touching the game or the chat, and `handleCreate`'s forced path deletes the old match from `s.matches`. ⚠️ Removing it exposed a second defect the map had been hiding: match ids are the creation second (`20060102-150405`) de-duplicated only against the map, so a forced replacement in the same second reused the old id and its `runs/<id>/` directory. The id loop now also skips any id whose run dir exists. Tests: `TestClosedMatchRejectsPlayAndChat` (no entry or chat line added, double `Close` returns nil), `TestCreateMatchForceReplacesUnfinished` (old match gone from the map, a new id, `Play` on the old one is `ErrClosed`). Mutation: dropping the `Play` guard fails the first; dropping the run-dir check fails the second with the same id. A finished, idle match replaced without force still stays in the map on purpose (viewable).
      → `internal/match/match.go`, `internal/server/server.go` (`handleCreate`, `runDirExists`).

- [x] `SRV-002` **A forced "Ván mới" stops the old agent outside the server lock, and a stop that times out no longer blocks the new match.**
      Raised 2026-11-19 in the final re-review: `handleCreate` held `s.mu` across `launcher.Stop`, which kills the agent and waits up to 10 s for it to exit, so every match lookup (`s.Match`, used by WS and MCP) waited too; when `Stop` timed out the server answered 500 and the old match stayed current but unrestartable. Closed 2026-11-25: `takeForced` decides under `s.mu` (409s, or takes the old match out of the map and `current`, detaching its chat), then `handleCreate` calls `Stop` and `Close` without `s.mu`. A new `createMu`, taken before `s.mu`, serialises creates, so a second POST during the stop waits and then gets 409 for the new match instead of starting a third. A `Stop` error is only logged: the old match is already closed and out of the map (`SRV-001`), so a stuck agent can no longer play it. Tests: `TestForceStopDoesNotBlockLookups` (a `Stop` held open; `s.Match` answers within 1 s; a second create stays pending, then 409; 2 starts), `TestForceStopErrorStillCreates` (200, old match gone and `ErrClosed`). Both failed before the change: the lookup blocked, and the error case answered 500.
      → `internal/server/server.go` (`handleCreate`, `takeForced`).

- [x] `SRV-003` **`/mcp/{id}` now requires the match's own bearer token, which only that match's agent `.mcp.json` holds.**
      Raised 2026-11-19 in the final review: the spec §7 `.mcp.json` token was never built, so any local process that guessed the match id (the creation second) could play the agent's seat and, after game over, rewrite `agent/lessons.md` through `submit_lessons`. Closed 2026-11-25: `match.New` draws 32 bytes from `crypto/rand` (`MCPToken`, 64 hex chars); the workdir writes it into `.mcp.json` (0600) as `"headers": {"Authorization": "Bearer <token>"}`; the handler answers 404 for an unknown id and 401 (`WWW-Authenticate: Bearer`) unless the header is exactly that token (`CheckMCPToken`, `subtle.ConstantTimeCompare`). The token is never logged. The header format was checked against the CLI itself (`claude` 2.1.332): `claude mcp add --scope project --transport http … --header "Authorization: Bearer …"` writes exactly that `headers` object. ⚠️ Not yet seen in a real match: a match against Claude is the first end-to-end proof that the CLI sends it (the agent would fail every tool call with 401 otherwise). Tests: `TestMCPTokenPerMatch` (format, two matches differ, wrong/short/long/upper-case rejected), `TestHandlerHTTP` (no header, wrong token, no `Bearer `, `Basic` all 401; the right token works), the workdir test (exactly the `Authorization` header). Mutation: disabling the check fails `TestHandlerHTTP`. Loopback + the Host allowlist stay the boundary; the token travels in clear over plain HTTP, so going off loopback still needs real auth and TLS.
      → `internal/match/match.go`, `internal/mcpserver/tools.go`, `internal/agent/workdir.go`.

- [x] `WEB-005` **The match id from `location.hash` reached the WS URL unescaped in the old `app.js`; the React UI builds it with `encodeURIComponent` (`ui/src/consts/endpoints.ts`).**
      Raised 2026-11-19; closed 2026-11-20 by the UI rewrite (`app.js` is deleted).

- [x] `RUL-001` **The 5-card hand limit is now enforced: in the End phase a hand above `Ruleset.MaxHand` (5) must `discard:<hand>` down to 5 before the turn passes.**
      Raised 2026-11-19 out of spec section 10; closed 2026-11-19 with the turn-phase state machine (`draw → main1 → battle → main2 → end`) in `internal/engine/phase.go`; spec `docs/superpowers/specs/2026-11-19-turn-phases-design.md`. The same change added the stance rule: a unit that attacked this turn cannot change stance (like one just summoned or already changed); a unit that was attacked and survived still can, in Main 2.

- [x] `WEB-002` **`match.Play` stamped the acting seat's `reason` on every event of one apply; it now stamps only the first (the action's own event).**
      Raised 2026-11-19 from E2E 1 as a WebSocket-only defect, with the claim that `log.jsonl` was correct. ⚠️ That claim was wrong: the stamping happened in `match.Play` itself, so `log.jsonl`, the WS `entries` and `get_history` all showed the agent's `end_turn` reason on the human's following `turn_start`/`draw`. Fixed 2026-11-19 in `internal/match/match.go`; `TestPlayReasonOnlyOnActionEntry` checks the returned entries, `History` and `log.jsonl` (exactly 1 `reason` field after one `end_turn` that produced 3 events).

- [x] `AGT-001` **The agent tried `mcp__cardfight__end_turn`, which is not a tool; `internal/agent/claude.md.tmpl` now says outright that `end_turn` / `end_battle` / `summon:…` / `stance:…` / `attack:…` are `action_id`s, not tools, and to always call `play(action_id="end_turn", reason="…")`.**
      Raised 2026-11-19 from E2E 1 (`docs/notes/claude-cli-spike.md`): 5 such calls in one 8-turn match, each answered with an error before the agent fell back to `play(action_id="end_turn")`. Fixed 2026-11-19 by template wording only; the opponent is also now named "đối thủ (người chơi N)". ⚠️ Unmeasured: no real match has been run since the change, so the 5-call count is not yet re-measured.

- [x] `RUL-004` **A monster summoned this turn may now attack the same turn (turn 1 still has no battle).**
      Raised 2026-11-20 by the owner; closed 2026-11-20 by flipping the `Ruleset.SummonedCanAttack` default to `true` in `internal/engine/types.go`. Tests: `TestSummonedCanAttackSameTurnByDefault`, `TestTurn1StillNoBattle`, `TestRulesetCanDisableSameTurnAttack`; the UI fixtures' `legalFor` mirrors it, and `claude.md.tmpl`, `agent/strategy.md` and `docs/HowToPlay.md` state the new rule. The stance rule is unchanged: a just-summoned unit still cannot change stance.

- [x] `WEB-008` **The game log now highlights card names, the two players and damage.**
      Raised 2026-11-20 by the owner; closed 2026-11-20. `describeEvent` returns `segments` (`plain` / `card` / `me` / `opponent` / `damage`) beside the unchanged `text`, and `GameLog` renders each as a bold span with `data-kind`, coloured by the `log.*` tokens (all clear 4.5:1 on `panel.bg`). Move verbs are left plain. Tests: segments join back to `text` for every event; story `Highlighted` checks card spans are weight >= 600.

- [x] `WEB-007` **The agent panel now shows a persistent model badge and has a basic / advanced view toggle.**
      Raised 2026-11-20 by the owner; closed 2026-11-20. The header badge shows the latest `init` item's model; the `role="switch"` toggle (default basic, remembered under `cardfight.agentView`) shows only the agent's `text` plus each `play` call's `reason` (bold) with its raw `action_id`, hiding `thinking`, `tool_result`, `init`, `result` and other tool calls. `WEB-004` stays open because advanced still shows `tool_result`.

- [x] `WEB-009` **The board now animates hits, destroys and draws, and the player's own attacks get the replay arrow too.**
      Raised 2026-11-20 by the owner; closed 2026-11-20. `boardEffects(step, you)` (`ui/src/utils/boardEffects.ts`) reads a step's `attack` / `damage` / `destroy` / `draw` entries and its `before` view (slots by card id, a duplicate id takes the first slot not used yet) into effects; `ReplayState.lastApplied` is the step just put on screen by any path (a flush animates only its last step; a snapshot animates nothing). `EffectsLayer` plays them over `DuelTable` for 350 ms (`EFFECT_MS`) with theme keyframes `boardShake` / `boardRise` / `boardFly`: a hit shakes the slot or HP box and HP damage rises as "-N" (a monster slot shakes without a number: monsters take no HP damage), a destroyed card flies to its owner's graveyard, a drawn card flies from the deck to the hand (face down for Claude). The player's arrow reuses `ReplayArrow` and leaves after 1.5 s (`ARROW_MS`) like Claude's, whose arrow keeps the `replayMarks` path. The layer is `pointer-events: none`, takes no focus and never delays a key; `prefers-reduced-motion` keeps only the arrows. Stories `Duel/EffectsLayer` (`Hit`, `Destroy`, `Draw`, `PlayerAttackArrow`, `ReducedMotion`) assert each keyframe really runs, then the element leaves; `DuelPage/Interactive` sends `end_turn` while the player's arrow is still up; `OnlyLastAppliedStepAnimates` checks a skipped draw never plays.

- [x] `WEB-012` **The UI now has a "Cách chơi" rules guide with illustrations, opened from the start screen and during a match.**
      Raised 2026-11-22 by the owner; closed 2026-11-22. `HowToPlayDialog` (`ui/src/components/help/`) is a Chakra dialog with six tabs (Cơ bản, Một lượt, Summon & thế, Battle, Hiệu ứng, Phím tắt) whose illustrations are the real `CardFace` and `PhaseBar`: a table sketch, both stances, a field with an empty slot, the Goblin Scout effect at detail size, and one worked example per row of the battle table (`examples.ts`, numbers fixed by hand so the arithmetic stays true; the catalogue only lends art). The UI still evaluates no rules. Entries: `Cách chơi` on the start screen (the catalogue is fetched the first time it opens), `Cách chơi` in the agent panel and the `H` key on the duel table; the duel keys are off while it is open and Esc returns focus to the table. Stories `Help/HowToPlayDialog/*`, `Pages/DuelPage/HowToPlay`, `Pages/StartPage/HowToPlay`. ⚠️ The guide repeats `docs/HowToPlay.md`: change both when a rule changes.

- [x] `WEB-011` **`V` is a keyboard view mode: the cursor can inspect every visible card (your hand, your field, Claude's field) on any turn.**
      Raised 2026-11-20 by the owner; closed 2026-11-20. `CursorMode` gains `{ kind: "view"; back }`; its stops are `cursorStops(view, [])`, arrows move as in browse, `Enter` does nothing (no `send`), `Esc` or `V` return to `back` (the browse position, the menu's card, or the attacker of a target pick), and `legalChanged` keeps the mode. `toTableProps` returns `viewing`, which makes `DuelTable` show "Đang xem bài · V/Esc để quay lại" (otherwise a small "V: xem bài" reminder); the detail panel already follows the card under the cursor. A click in view mode only moves the cursor. The opponent's hand is never a stop, so nothing hidden is revealed. Stories `DuelPage/ViewModeInspectsOpponent` and `Duel/DuelTable/Viewing`.

- [x] `WEB-010` **A summon now animates: the card flies from the hand to its field slot.**
      ⚠️ Superseded in part by `RUL-003`: the field no longer compacts and the summon event carries `slot`, so `to` now comes from `entry.slot`; the view-diffing below is history.
      Raised 2026-11-20 by the owner; closed 2026-11-20. `boardEffects` turns a `summon` entry into `{ kind: "summon", owner, to, card, handIdx?, handCount? }`: `to` is the slot of the owner's new view that holds the card and held something else before (the field compacts, so never the end by assumption), else the last slot holding it; none found, no effect. `handIdx` / `handCount` (your summon only) place it in your hand before the summon. `EffectsLayer` flies your card face up from that point of the hand row, Claude's face down from its hand counter, turning face up only for the second half as it lands (the card is public once on the field), with theme keyframes `boardSummon`; the destination slot fades in under it (`boardLand`, `FieldZone` `arriving`, driven by the same `effects`). 350 ms, never locks keys; `prefers-reduced-motion` flies nothing and fades nothing. Stories `Duel/EffectsLayer` `Summon`, `OpponentSummon`, `ReducedMotionSummon`.

- [x] `RUL-003` **Each field slot has a fixed id and the player picks the empty slot a summon goes to.**
      Raised 2026-11-20 by the owner (slot position will matter for `EFX-002`); closed 2026-11-20. Spec `docs/superpowers/specs/2026-11-20-summon-slots-design.md`. Engine: a side's field is always `MaxField` slots, the index is the slot id, an empty slot is `null` in the view JSON and a destroyed unit leaves its slot empty (nothing shifts); summons are `summon:<hand>:<slot>:<stance>` (`hand_idx` + `field_idx`), listed only for empty slots, and the `summon` event carries `slot`. Agent prompt, `play` tool description, `strategy.md` and the docs name the new ids. UI ("stance, then slot"): the hand card's menu has one entry per stance (plus `discard`); with one empty slot the stance sends at once, with more the cursor enters `CursorMode` `slot` on the first empty slot, `←`/`→` walk only the empty slots (`field_idx` of that card's legal summons, never inferred), `Enter` summons there, `Esc` goes back to the stance menu; the mouse clicks a lit empty slot. Every cursor stop skips empty slots, view mode included. `boardEffects` / `replayMarks` take a summon's slot from the event (this replaces `WEB-010`'s view diffing); the log says "vào ô N" (1-based). Stories `Pages/DuelPage` `SummonPicksSlot`, `SummonSingleSlot`, `Duel/DuelTable/SlotPicking`, `Board/FieldRow/FieldWithGap`. Not yet measured with the real agent in a match (`AGT-002`-style).

- [x] `AGT-008` **The player can banter with Claude in a chat box beside the table, and the chat never reaches the agent that plays.**
      Raised 2026-11-20 by the owner; closed 2026-11-21. Spec `docs/superpowers/specs/2026-11-21-banter-chat-design.md`, plan `docs/superpowers/plans/2026-11-21-banter-chat.md`. A separate "chat Claude" replies (`internal/chat`): one `claude -p` per reply with `--model haiku --tools "" --strict-mcp-config` and an empty MCP config, `CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`, cwd `runs/<id>/chat/`, no `--resume`; its prompt holds only the human seat's `History`, the agent's public `reason`s and the chat (player text framed as untrusted), never the agent's `View` or hand. It replies to the player and comments at most once per turn on a notable event, with 3 replies per turn, one call at a time, a 30 s timeout and silence on error. The playing agent's args, prompt and MCP tools are unchanged and it never receives chat (`TestChatNeverReachesPlayingAgent`). WS: `{type:"chat",text}` (≤ 200 characters) and `{type:"chat_enabled",on}` in; `chat` lines and `chat_status {on,busy,left}` out, both in the snapshot; `runs/<id>/chat.jsonl` (0o600). UI: `ChatPanel` in the side panel under the agent (your lines and Claude's in different colours, plain text only, a `role="switch"` on/off that a click never focuses); `C` focuses the input, Enter sends, Esc returns to the table, and no duel key acts while typing. The input and send button are disabled with a reason ("Claude đang gõ…", "Hết lượt chat, chờ lượt sau", "Chat đang tắt") while the chat is busy, capped or off, and the server refuses sends then. Flags `-chat` (default on) and `-chat-model` (default `haiku`). Stories `Panel/ChatPanel` (`Empty`, `Conversation`, `Disabled`, `Busy`, `Capped`, `LongMessage`) and `Pages/DuelPage` `ChatTypingKeepsTableKeysOff`, `ChatSend`. ⚠️ The real `claude` CLI has not yet produced a chat reply: `--system-prompt`, the prompt on stdin with `--output-format text` and `--setting-sources project` are unverified, and a wrong flag only means silence; the owner should play one match and send one line.

- [x] `COL-001` **Cards have a series, a collector number, a rarity and per-card printings; the global `K` skin toggle is gone.**
      Raised 2026-11-20 by the owner; closed 2026-11-21 (spec `docs/superpowers/specs/2026-11-21-card-printings-design.md`). A card file names its series, `no`, `rarity` and `printings` (`normal`, `fullart`, `foil`, `colorless`, `manga`, each with an optional image); a deck line may name a printing. The engine carries `printing` on each card for the human seat only: the agent never sees it. The UI draws each card in its own printing's face and takes art only from that exact printing; the detail panel shows `BAS-001`, the rarity and the printing. The 20 cards still have only `normal` and no art (`WEB-006`); the shop and the collection are `COL-003`, the deck builder `COL-002`.

- [x] `COL-003` **There is a card shop: one free pack per series, with published odds, opened with a keyboard-playable animation; nothing is kept.**
      Raised 2026-11-20 by the owner; narrowed and closed 2026-11-22 (spec `docs/superpowers/specs/2026-11-22-pack-opening-design.md`, plan `docs/superpowers/plans/2026-11-22-pack-opening.md`). `data/packs/*.yaml` + `internal/shop` roll on the server from the same table the shop shows (a 20,000-pack distribution test holds it to the published weights); `GET /api/packs`, `POST /api/packs/{id}/open` (reveal order: rarity low to high). The UI at `#shop` zooms, tears (Enter, click or a drag), deals, flips one by one or all at once (`A` / `Lật hết`), gives legendaries and special printings their own beat, and settles into an overview with the card detail; every animation is a theme keyframe and becomes a fade under reduced motion. No collection, currency, pity or duplicate rule: that is `COL-004`.

- [x] `COL-005` **There is a card catalog page: every card and token in one filterable grid, with the gaps (no art, no effect) flagged.**
      Raised 2026-11-23 by the owner; closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-card-catalog-design.md`, plan `docs/superpowers/plans/2026-11-23-card-catalog.md`). `GET /api/cards` now also carries `script` and `art_record`; the UI at `#cards` (`Tra cứu bài` on the start screen, beside `Cửa hàng`) filters by name/id, rarity, art, effect and token, orders by series and collector number, and opens the highlighted card in a detail panel (every printing, effect, script file, art record). Keyboard: `/` search, arrows, Enter, Esc. Read-only: it never writes card data.

- [x] `EFX-001` **Effects are Lua (gopher-lua) scripts; the first effect, Goblin Scout's "Khi bị phá: rút 1 lá.", is live.**
      Raised 2026-11-19 out of spec section 10; closed 2026-11-22 (spec `docs/superpowers/specs/2026-11-22-first-card-effect-design.md`). Lua won over YAML and Starlark because it can express any later effect without a new schema. `internal/effects` runs a script per hook in a fresh sandboxed state behind `engine.Effects`; a card names `effect.script` and `effect.text`, the view and `/api/cards` carry `text`, an `effect` event (`detail: "destroyed"`) precedes the actions, and the UI shows the text at detail size plus a log line. Owner decision: the sandbox guards against accidents, not a malicious script author (scripts are owner-written repo files), so long-running builtins are not capped; see `CLAUDE.md`. Still open here: `EFX-002`.

- [x] `EFX-007` **"Trên sân" (`on_field`) continuous effects; Goblin King: "+1 ATK cho mỗi "Goblin" trên field của bạn (ngoại trừ bản thân)."**
      Raised and closed 2026-11-24 by the owner (spec `docs/superpowers/specs/2026-11-24-on-field-keyword-design.md`, plan `docs/superpowers/plans/2026-11-24-on-field-keyword.md`). Lua API v4: read-only hook `on_field(ctx)` returns an ATK bonus 0-99 (anything else counts 0 and is logged), read live by battle and the views (`atk_aura`) through the optional `engine.FieldEffects`; `ctx.count_own_field({name|contains, exclude_self})` counts the owner's own field only. Effective ATK = `card.atk + ATKBonus + aura`, max 99. Owner convention: an effect that counts cards counts the card itself unless its text says "ngoại trừ bản thân". The UI shows both bonuses as one "+N". Review follow-ups done 2026-11-24: views cap `atk_aura` so the shown sum never exceeds 99; on_field errors log at most once per card per minute; `TestMCPViewCarriesAura` checks both seats.
- [x] `EFX-006` **Dragon Egg hatches: "Bị phá: Triệu hồi Dragon Whelp từ tay hoặc deck."**
      Raised and closed 2026-11-24 by the owner (spec `docs/superpowers/specs/2026-11-24-dragon-egg-hatch-design.md`, plan `docs/superpowers/plans/2026-11-24-dragon-egg-hatch.md`). Lua API v3: `ctx.has_card(zone, id)` and `ctx.summon_card(zone, id, slot, stance)` act only on the owner's own hand/deck; `summon_card` only in `on_choice`, takes the first match, reshuffles the deck with the match RNG after a deck take, ignores cost and the turn's summon. Rule change in the same item: anything an effect summons (cards and tokens, Slime con included) may attack in the turn it appears but cannot change stance in it. The decision's `Từ tay` option reveals a Whelp in hand (accepted by the owner). Decks `aggro`/`balanced` unchanged: the owner rebuilds them later. Review follow-ups done 2026-11-24: a deck take's `summon` event carries `from: "deck"` and the UI flies it from the deck pile; engine tests for a card summoned in its owner's Battle, a lone free slot and a refused summon; story fixtures updated; the agent prompt explains Dragon Egg and effect-summoned cards; `TestDragonEggOptionsFitTheLimit` guards the 16-option limit.
- [x] `EFX-005` **Activated effects are built: "Mỗi lượt" (a field monster) and "Dưới mộ" (a card in the graveyard) run when their owner chooses to activate them.**
      Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-activated-effects-design.md`, plan `docs/superpowers/plans/2026-11-23-activated-effects.md`). Hook `on_activate`, legal actions `activate:field:<slot>` and `activate:grave:<idx>` (own Main 1 / Main 2, no decision open, once per turn), event `activate`, `Unit.Activated` and a per-player graveyard set; `add_atk` only for `per_turn`, `offer` allowed. The UI has "Kích hoạt" in the field menu and a graveyard viewer (`G` or a click on a pile; the opponent's is read-only); the guide and the keyword list (nine) are updated. No shipped card uses it yet.

- [x] `EFX-004` **Tiêu diệt (`kill`) is built and live: an attacking monster that destroys a defender and survives fires its effect; Legendary Dragon gains +1 ATK.**
      Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-kill-trigger-design.md`, plan `docs/superpowers/plans/2026-11-23-kill-trigger.md`). Hook `on_kill`, `ctx.add_atk(1-9)` (only in `on_kill`), `Unit.ATKBonus` / `atk_bonus` in the views (effective ATK = `card.atk` + bonus, capped at 99), event `buff`. Order: battle, the defender's Bị phá then Xuống mộ, the attacker's Tiêu diệt, `after_attack` self-destruct. The UI shows the effective ATK with a "+N" mark, a `buff` log line, the keyword chip (`keyword.kill`) and the rules guide.

- [x] `ACC-001` **There are accounts: register and log in, with every API and WebSocket gated by a session.**
      Closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-accounts-design.md`, plan `docs/superpowers/plans/2026-11-25-accounts.md`). Users and sessions live in SQLite (`state/cardfight.db`, flag `-state`, opened through kuery `bun/db`); passwords are argon2id and session tokens are stored only as their SHA-256. Login sets the cookie `cf_session` (`HttpOnly`, `SameSite=Strict`, 30 days, never `Secure` on loopback). `requireSession` answers 401 `{"error":"Chưa đăng nhập"}` on every `/api/` route except `/api/auth/*`, and refuses a `/ws/` upgrade; `/mcp/` stays ungated on purpose (loopback + Host allowlist). UI: `LoginPage` (Đăng nhập / Đăng ký), the app loads `GET /api/auth/me` once and shows the login screen without a session, any later 401 drops back to it, and the start screen shows the name with `Đăng xuất`. Nothing is owned per account yet: that is `COL-004`.
- [x] `COL-004` **Opened cards are kept per account, packs have a price and the account a balance, and the catalog shows what you own (part A).**
      Raised 2026-11-20 by the owner; split from `COL-003` 2026-11-22; narrowed to part A and closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-collection-design.md`, plan `docs/superpowers/plans/2026-11-25-collection.md`). `internal/collection` stores each account's printings and wallet in SQLite; opening a pack is one transaction (`Buy`): balance >= price else 402 `Không đủ tiền để mở gói` with nothing saved, then the price is charged and every pull adds 1. `GET /api/packs` carries `price`, the open answer `balance`, `GET /api/collection` `{balance, cards}`. UI: the shop shows `Giá` and `Số dư`; the catalog has a `Sở hữu` filter, `×N` on tiles and `Đang có: N` per printing. Earning and pricing stay open in `COL-006`; the deck builder (`COL-002`) builds from this collection.
      → `internal/collection`, `internal/server/packs.go`, `ui/src/pages/ShopPage.tsx`, `ui/src/pages/CardsPage.tsx`.
- [x] `COL-002` **Each account builds named decks from the cards it owns and plays them; before, decks were two hand-written YAML files (`data/decks/aggro.yaml`, `balanced.yaml`).**
      Raised 2026-11-20 by the owner; closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-deck-builder-design.md`, plan `docs/superpowers/plans/2026-11-25-deck-builder.md`). Owner decision A: a deck may only use owned cards. One rule set, `cards.BuildDeck`, serves the YAML decks and the account decks: ids in the pool (never tokens), a printing the card has, exactly 30 cards, at most 3 copies of a card with printings added together (or the `data/limits.yaml` limit), banned cards refused; Vietnamese messages naming the card (`Deck cần đúng 30 lá (đang có N)`, `<Tên>: tối đa N bản`, `<Tên> bị cấm`). `internal/decks` stores decks in SQLite (migration `0003_decks`) and checks ownership per card and printing (`<Tên> (<bản in>): bạn chỉ có N bản`) on save and again at match start. API `/api/my-decks*` (409 `Tên deck đã có`, 404 for another account's deck); `GET /api/decks` lists them as `my:<id>` and `POST /api/matches` takes one for the human seat only (Claude keeps the shipped decks). UI: `Bộ deck` on the start screen opens `#decks` (list, `Tạo deck`, `Sửa`, `Xoá` with a confirm) and the editor (catalog grid with `Sở hữu` = `Đã có`, printing picker, deck column with `−`/`+`, `N / 30`, the first broken rule live, `Lưu` only when legal, Ctrl+S, unsaved-leave confirm, a draft per account and deck in `localStorage`); your picker on the start screen lists your decks marked `của tôi`. ⚠️ The UI mirror of the rules (`ui/src/utils/deckRules.ts`) uses 3 copies for every card because the server does not expose `data/limits.yaml`; a lower limit is still enforced by the server, whose message shows on save. Tests: `internal/cards/deck_test.go`, `internal/decks/decks_test.go`, `internal/server/decks_test.go`, `ui/src/utils/deckRules.test.ts`, stories `Decks/Editor`, `Pages/DecksPage`, `Pages/StartPage` `MyDecks`.
      → `internal/cards/deck.go`, `internal/decks`, `internal/server/decks.go`, `ui/src/pages/DecksPage.tsx`, `ui/src/components/decks`.

- [x] `EFX-013` **Goblin Warrior (3/3, common) has Khiêu khích.**
      Raised 2026-11-25 by the owner, out of three proposals (Bị phá: special-summon a Goblin Scout from deck; Khiêu khích; Trên sân: +1 DEF per other Goblin). **Data only:** `taunt: true` in `data/cards/basic.yaml` (`RUL-006`, shipped, no card had it yet). It shields Goblin King and Queen. Check the keyword chip on its rules line and the agent seeing `taunt` (`TestPromptExplainsDecisions`-style); no engine change.
      Closed 2026-11-25: `taunt: true` in `data/cards/basic.yaml`; `TestShippedTaunt` pins that it is the only shipped taunt card. No engine or UI change (the rules line and the agent read `taunt`).

- [x] `EFX-015` **Elite Swordsman (6/4, epic) and Dark Knight (8/4, epic) cost Hiến tế 1.**
      Raised 2026-11-25 by the owner. **Data only:** `cost: { sacrifice: 1 }` on both cards (`RUL-005`, shipped). A Squire evolution path to them (Thiện → Elite Swordsman, Ác → Dark Knight) is `EFX-016`.
      Closed 2026-11-25: `cost: { sacrifice: 1 }` on both; `TestShippedCardPrices` (was `TestShippedCardsHaveNoCost`) pins every shipped price.

- [x] `CRD-003` **Bat Swarm, Shield Bearer and Iron Fortress are replaced by forest-themed monsters: Elf Archer, Dark Elf and Treant.**
      Raised 2026-11-25 by the owner. The new cards (names, stats, rarity, effects, art) are not designed yet: owner decision. Read from the repo at `c34a640`, not measured.

      | card | no | stats | rarity | used by |
      | --- | ---: | --- | --- | --- |
      | `bat_swarm` | 4 | 3/1 | common | decks `aggro`, `balanced` |
      | `shield_bearer` | 6 | 2/5 | common | deck `balanced` |
      | `iron_fortress` | 14 | 3/7 | rare | deck `balanced` |

      None is in `data/packs/bas_booster.yaml` or has an art file. ⚠️ **Removing them touches more than the YAML:** both decks (a deck line naming a missing card is a load error, and the decks are 30 cards; the owner rebuilds them anyway, `EFX-006`), `internal/cards/cards_test.go`, and UI fixtures and stories that use them by id (`ui/src/fixtures/cards.ts`, `fixtures/scenarios.ts`, `help/examples.ts`, `utils/boardEffects.test.ts`, the `FieldRow`, `CardFace`, `Catalog`, `DuelTable`, `EffectsLayer`, `ReplayArrow` and `DuelPage` stories). The fixtures are standalone data, so they may keep the old ids or switch to the new cards. **Owner decision (2026-11-25): the new cards take the freed collection numbers 4, 6 and 14.** Every new card needs its art prompt in `data/cards/art/<id>.md` when art lands.
      Closed 2026-11-25. Owner chose the proposal: each new card keeps the old one's number, stats and rarity, with no effect yet: `elf_archer` (#4, 3/1, common), `dark_elf` (#6, 2/5, common), `treant` (#14, 3/7, rare). Decks `aggro` and `balanced` swap the ids one for one (still 30 cards). UI fixtures and stories keep the old ids (standalone data). No art yet; each card gets `data/cards/art/<id>.md` when its image lands.

- [x] `RUL-010` **A deck holds at most 3 copies of a card, and a limit list can lower a card to 2, 1 or ban it.**
      Raised 2026-11-25 by the owner; closed 2026-11-25. `cards.MaxCopies` = 3, counted per card id across a deck's lines (a foil line and a normal line of the same card add up). `data/limits.yaml` (`limits: {<id>: 1 | 2 | ban}`, strict, unknown ids and other values refused, missing file = no limits) is read by `LoadLimits` and passed to `LoadDecks`, which refuses a deck over the cap or holding a banned card, so startup stops with the deck file named. The shipped list is empty; both shipped decks already hold at most 3. Not shown in the UI yet: the deck builder (`COL-002`) will need it. Tests `internal/cards/limits_test.go`.
- [x] `RUL-008` **Match opening is a real choice: a coin toss picks a winner who plays `order:first` or `order:second`; the opening hands are then dealt card by card, and every deck shuffle is animated.**
      Closed 2026-11-24 (spec `docs/superpowers/specs/2026-11-24-coin-toss-setup-design.md`, plan `docs/superpowers/plans/2026-11-24-coin-toss-setup.md`). `engine.New` stops in `PhaseSetup` (turn 0, no hands) after `game_start`, `shuffle` ×2, `coin_toss`; the toss winner (a seed's old first player) is the only actor, with exactly `order:first` / `order:second` (type `order`); the answer logs `order` and `first_player`, deals alternately from the first player, then turn 1. `summon_card` from the deck logs `shuffle` after `summon`. Claude chooses through `play` (no new tool). UI: `CoinToss` overlay (flip, then `Đi trước` / `Đi sau` or `Claude đang chọn…`), a `shuffle` board effect on the deck pile, draws staggered by `DRAW_STAGGER_MS`. Tests start games with `enginetest.Start`.

- [x] `RUL-007` **Hiện diện (presence) is built and live: a card whose cost has presence can be summoned only while a monster with the named text is on its owner's own field.**
      Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-presence-design.md`, plan `docs/superpowers/plans/2026-11-23-presence.md`). Card YAML `cost: { presence: { name | contains: "<text>" } }` (cards only); monsters and tokens in either stance count, nothing is consumed, and with Hiến tế at least one matching monster must stay outside the sacrifice set. `GET /api/keywords` serves a tenth keyword `presence` (emerald); the cost line shows `Hiện diện ("Goblin Queen")` or `Hiện diện (tên có "Goblin")` first, and the rules guide states the rule. Goblin King needs "Goblin Queen".

- [x] `RUL-006` **Khiêu khích (taunt) is built and live: while a defender has a taunt monster on the field, only taunt monsters can be attack targets.**
      Closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-taunt-design.md`, plan `docs/superpowers/plans/2026-11-23-taunt.md`). Card YAML `taunt: true` (cards only, never tokens); either stance counts, several taunt monsters leave any of them targetable, direct attacks are unchanged. `GET /api/keywords` serves a sixth keyword `taunt`; the UI draws a blue chip on the first rules line and the rules guide states the rule. No card has Khiêu khích yet (the owner sets them).

- [x] `RUL-005` **Summon costs (Hiến tế, Trả máu) and self-destruct (Tự huỷ) are built and live.**
      Raised 2026-11-22 (spec `docs/superpowers/specs/2026-11-22-summon-costs-design.md`); closed 2026-11-23 (plan `docs/superpowers/plans/2026-11-23-summon-costs.md`). A card (never a token) may carry `cost: {sacrifice: 1-3, hp: 1-99}` and `self_destruct: [after_attack | own_turn_end | opponent_turn_end | hand_empty | targeted]`. HP is paid only when HP is above the cost (it never ends the game and is not damage); sacrifice takes any own monsters, tokens included, and the new card may use a slot freed by them. Summon ids gain a sacrifice set: `summon:<hand>:<slot>:<stance>:<s1>,<s2>`. Events `cost`, `sacrifice` (sacrificed monsters trigger Xuống mộ only) and `self_destruct` (then `destroy`). All five keywords are live and `self_destruct` carries `conditions` labels in `GET /api/keywords`. UI: cost / self-destruct lines on the card face, a sacrifice step in the summon flow, log lines, and the rules guide. **No shipped card has a price yet** (the owner sets them), so nothing in a real match uses this until a card does.

- [x] `EFX-003` **Effects carry a keyword trigger: Bị phá (`destroyed`) and Xuống mộ (`graveyard`), shown as chips with a hover explanation.**
      Raised 2026-11-23 by the owner; closed 2026-11-23 (spec `docs/superpowers/specs/2026-11-23-effect-keywords-design.md`, plan `docs/superpowers/plans/2026-11-23-effect-keywords.md`). A card's `effect.trigger` names the keyword and `effect.text` is the body only; the new Lua hook `on_graveyard` fires when a non-token card reaches the graveyard, by destruction or by an End-phase discard. Goblin Scout is now Xuống mộ (it also draws when discarded); Slime stays Bị phá. Keyword definitions live in Go (`internal/cards/keywords.go`, a `live` flag kept Hiến tế, Trả máu and Tự huỷ out of sight until `RUL-005`); `GET /api/keywords` feeds the UI and the agent prompt. The End phase now pauses until every open decision is answered. UI: `EffectText` chip + tooltip in the detail panel, the log line `Hiệu ứng <tên>: <Từ khoá>: <nội dung>`, a "Từ khoá" tab and trigger table in the rules guide.

- [x] `EFX-017` **A card can carry several effects: `effects: {script, list: [{trigger, text}, ...]}`, one script defining one hook per listed trigger.**
      Raised 2026-11-25 as the shared prerequisite of `EFX-011`, `EFX-016`, `EFX-018` and `EFX-019`; closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-multi-effects-design.md`, plan `docs/superpowers/plans/2026-11-25-multi-effects.md`). Card YAML `effects:` replaces `effect:` (the old key fails at load); `engine.Card.Effects` + `HasTrigger`, JSON `effects: [{trigger, text}]` on `/api/cards` and in the views. Every hook gets `ctx.trigger`; API permissions key on the trigger (`add_atk` only for `kill` / `per_turn`, so a shared `on_activate` for `per_turn` + `from_graveyard` can branch); `view.decision.trigger` says which effect offered. Load rules: every listed trigger's hook defined, no hook of an unlisted trigger, a trigger at most once per card. The UI shows each effect as its own " · " part. Guards: `internal/effects/multi_test.go`, `internal/cards/cards_test.go`.

- [x] `EFX-009` **Summons made by an effect follow their own rules but had no name; now the keyword "Triệu hồi ĐB".**
      Raised 2026-11-25 with `EFX-008`; closed 2026-11-25. Owner decisions: a keyword of its own, coloured mid-sentence, the label abbreviated to **Triệu hồi ĐB** so effect texts stay short (the explain spells out "Triệu hồi đặc biệt"). `special_summon` in `internal/cards/keywords.go` with `InText` (`in_text` in `/api/keywords`): not a trigger; its explain carries the `placeEffectUnit` rules once (free slot only, no turn summon, no cost, may attack but not change stance that turn, owner picks the stance when none is written). Colour token `keyword.special_summon` (fuchsia). `EffectText` colours every exact occurrence of an in-text label in an effect body with the same tooltip (`effectTerms`). Slime: `có thể Triệu hồi ĐB 1 Slime con (ATK 1 / DEF 1).`; Dragon Egg: `Triệu hồi ĐB Dragon Whelp từ tay hoặc deck.` The agent prompt, HowToPlay and the rules dialog state the rules once instead of per card. Engine unchanged. Stories `Card/EffectText/SpecialSummonInText`, `SpecialSummonOnDarkPanel`.

- [x] `WEB-016` **On a detail card face, long rules text squeezed the art (Goblin King: two rules parts, the art visibly smaller).**
      Raised and closed 2026-11-25 by the owner. Two parts: Goblin King's text is shorter (`+1 ATK cho mỗi "Goblin" khác trên sân của bạn.`; "khác" now means "ngoại trừ bản thân" in the counting convention: keyword explain, agent prompt, rules guide), and every detail face (normal, foil, full art, manga) draws its rules in `FitText` (`ui/src/components/card/FitText.tsx`): capped at `RULES_MAX_H` (45cqw, about a third of the card), the font steps down by 5% until the text fits, floor 70%; text still too tall at the floor lifts the cap rather than being cut or scrolled. Refits on resize. Stories `Components/Card/CardFace/LongRules`, `ShortRulesFullSize`.

- [x] `WEB-015` **In the shop, Enter on a pack tile only picked the pack; opening it needed a Tab to `Mở gói`.**
      Raised and closed 2026-11-25 by the owner. `PackTile` takes `onOpen`: Enter (not a repeat) picks the tile's pack and opens it; a click still only picks it, and `Mở gói` stays. Story `Pages/ShopPage/EnterOnTileOpens`.

- [x] `WEB-014` **The catalog detail panel opens a card's Lua script and art prompt record in a viewer dialog with copy buttons.**
      Raised 2026-11-25 by the owner; closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-catalog-source-viewer-design.md`, plan `docs/superpowers/plans/2026-11-25-catalog-source-viewer.md`). Server: read-only `GET /api/cards/{id}/script` and `GET /api/cards/{id}/art` (`text/plain; charset=utf-8`, file name from loaded card data, opened through `os.Root`, 256 KiB cap, JSON 404 on any miss, behind the session gate; a token has an art record but no script; `Config.EffectsDir`). UI: the script name and `Có ghi chép prompt` in the detail are buttons, and `S` / `P` open the same `SourceDialog` (`ui/src/components/catalog/`), which fetches on open, shows a script as one code box and a record as prose plus one code box per fenced block (`splitFences`, an unclosed fence stays text), each with `Sao chép` / `Đã chép`; no copy button where `navigator.clipboard` is missing (plain HTTP). Esc closes only the dialog and the catalog keys stand down while it is open. Stories `Components/Catalog/SourceDialog/*`, `Pages/CardsPage/SourceViewer`, `PromptKey`.

- [x] `EFX-008` **Goblin Queen has no effect; the owner wants "Mỗi lượt: triệu hồi 1 Goblin từ tay", a summon that does not use the turn's normal summon.**
      Raised 2026-11-25 by the owner, together with its cost `RUL-009` and the keyword question `EFX-009`. Nothing built; every point below is read from the code at `9ba4df8`, not measured.

      **What exists.** `per_turn` (`EFX-005`) runs `on_activate` once per turn in Main 1/2. `ctx.summon_card(zone, id, slot, stance)` (`EFX-006`) already summons from the hand without using the turn's summon, ignores costs, and the unit may attack but not change stance that turn. `ctx.offer()` is allowed in `on_activate`. So the shape is: `on_activate` offers, `choice_options` lists the choices, `on_choice` calls `summon_card("hand", …)`.

      ⚠️ **The option list does not fit the 16-option limit as Slime/Dragon Egg build it.** One option per (Goblin card id in hand) × free slot × stance, plus skip. Goblin ids today: `goblin_scout`, `goblin_warrior`, `goblin_queen`, `goblin_king`. With 3 distinct Goblins in hand and 3 free slots that is 3 × 3 × 2 + 1 = **19**; with 4 it is 25. `engine.ValidateOptions` drops the whole offer above 16 (`TestDragonEggOptionsFitTheLimit` guards the same limit for the Egg).
      **Owner decision (2026-11-25): three steps, one after the other: pick the card, then the slot, then the stance** (each step its own decision; skip offered at the first step). Each list stays small: at most 5 hand cards + skip, 3 slots, 2 stances. How a later step learns the earlier answers (the decision carries no state today, and scripts are stateless, `EFX-001`) is a design point: e.g. encode the answers so far in the next offer, or let the engine hold a pending multi-step choice.

      ⚠️ **Hidden information.** Decisions are public today (`EFX-002`): both seats see the options. Listing the Goblins in hand would show the opponent every Goblin the owner holds.
      **Owner decision (2026-11-25): the opponent may learn only the Goblin that is summoned, never the other Goblins in hand.** So the card-picking step's **options must be private to the decider**: the opponent's view (WS and MCP) shows that a decision is open and whose it is, but not its options; the answer then reveals only the chosen card, which the summon reveals anyway. This is a deliberate exception to "decisions are public": write it in CLAUDE.md's **Hidden information** and guard it with a test like `TestDecisionNoHandLeak` (no MCP result names a human hand card other than the one summoned). The slot and stance steps can stay public. ⚠️ Dragon Egg's options still reveal "Whelp in hand: yes/no" publicly (`EFX-006`); whether to move it to the private form too is a separate call.

      **Owner decision (2026-11-25): "Goblin" = the card's name contains "Goblin"** (case-sensitive substring, Hiện diện's `contains`). `has_card`/`summon_card` work by card id, so hard-coding the four ids is out (it would silently miss a new Goblin card); a new read-only call is needed, e.g. `ctx.hand_ids({contains = "Goblin"})`, listing the distinct matching ids in the owner's own hand. It reads the hand, so its result may only reach the decider (see above).

      **Interactions to settle.** The Queen may summon a Goblin King from hand: effect summons ignore Hiện diện, and the Queen is on the field anyway, so it is consistent. A second Goblin Queen in hand counts as a Goblin (summoning it ignores its own Hiến tế cost). Once per turn is per Queen unit (`Unit.Activated`), so two Queens give two summons.

      → `internal/effects/sandbox.go` (`summon_card`, `has_card`), `internal/engine/decision.go` (`ValidateOptions`), `data/cards/effects/dragon_egg.lua` (the nearest pattern), spec `docs/superpowers/specs/2026-11-24-dragon-egg-hatch-design.md`.
      Closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`, plan `docs/superpowers/plans/2026-11-25-goblin-queen.md`). Goblin Queen: `Mỗi lượt`, Triệu hồi ĐB 1 "Goblin" (not King, Queen) from hand, cost `Hiến tế (1 "Goblin")`; three steps (private card step + `Bỏ qua`, public slot, public stance). Shipped as Lua API v5: `ctx.offer{ step, private }` (also in `on_choice`, opens before other queued offers), `ctx.step`, `ctx.hand_cards{ name|contains, except }` (returns `{id, name}`, not `hand_ids`); `has_card` / `hand_cards` only in a private decision's hooks. Engine: `Decision.private`, the non-decider sees `options: []`, the answer `decision` event carries `label`. Guards: `TestGoblinQueenFlow`, `TestPrivateDecisionHiddenFromOpponent`, `TestPrivateDecisionNoHandLeak`.

- [x] `EFX-010` **Dragon Egg's options tell the opponent whether the owner's hand and deck hold a Dragon Whelp; the owner wants that choice private.**
      Raised 2026-11-25 by the owner. Today this is the documented exception in CLAUDE.md's **Hidden information** (`EFX-006`): `Từ tay` / `Từ deck` present or absent, and "no decision while a slot is free" means neither holds one.
      **Wanted:** the opponent learns only the Whelp that is summoned and where it came from (the `summon` event's `from: "deck"` and the hand/deck counts already show the source). Reuse the private-decision mechanism `EFX-008` needs (options visible to the decider only, in WS and MCP), so build `EFX-008`'s first. **Owner decision (2026-11-25): with no Whelp in hand or deck, the Egg still opens a (private) decision whose only option is `Bỏ qua`**, so "no decision" never tells the opponent the Whelp is missing. **Owner decision (2026-11-25): a full field also shows the lone `Bỏ qua`, and the decision opens only after the Egg has left the field**, so its slot counts as free for the Whelp. That order already holds today: the Egg is removed when destroyed and the offer opens after the action resolves (`openNextDecision`), so `free_slots` sees the Egg's slot empty. The field can then be full only if an earlier queued decision filled that slot; keep a test that pins "Egg's slot is offered". ⚠️ Today an empty option list drops the offer, so the lone-`Bỏ qua` case needs the script (or the engine) to return it explicitly. Remove the exception from CLAUDE.md when done; `TestDecisionNoHandLeak`-style test.
      → `data/cards/effects/dragon_egg.lua`, `internal/engine/decision.go`, `internal/engine/view.go` (`viewDecision`), CLAUDE.md § Hidden information.
      Closed 2026-11-25 with `EFX-008` (spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`, plan `docs/superpowers/plans/2026-11-25-goblin-queen.md`). Dragon Egg: Bị phá opens a private source step (`Từ tay` / `Từ deck` only when present, plus `Bỏ qua`) whenever a slot is free, even with no Whelp, then a public slot and stance step; the CLAUDE.md exception is replaced by the private-decision rule. `TestDragonEggOptionsFitTheLimit` is replaced by `TestDragonEggStepOptions`; also `TestDragonEggNoWhelpStillAsks`, `TestDragonEggSkip`.

- [x] `RUL-009` **Hiến tế takes any own monsters; Goblin Queen's cost "Hiến tế (1 "Goblin")" needs it to take only monsters whose name matches.**
      Raised 2026-11-25 with `EFX-008`. Nothing built; read from the code, not measured.

      **What exists.** `cost.sacrifice: 1-3` (`RUL-005`) is a bare count; the sacrifice sets are enumerated in `internal/engine/actions.go` and any own monster or token qualifies. Hiện diện (`RUL-007`) already has the name matcher (`Presence.Matches`, `name` = equality, `contains` = substring, case-sensitive).

      **Shape to decide.** For example `cost: { sacrifice: 1, sacrifice_match: { contains: "Goblin" } }`, reusing Hiện diện's YAML and matcher, and shown as `Hiến tế (1 "Goblin")`. Every legal sacrifice set then holds only matching monsters; `legal` lists only those, so the UI's sacrifice step and the agent need no new rule code. The rules text, the keyword explain, the agent prompt and HowToPlay change with it.

      ⚠️ **Not the same as Hiện diện.** Hiện diện requires a matching monster to *stay*; this one *spends* it. With both on one card (none today), the sacrificed Goblin must not be the one that meets the presence: the existing "at least one matching monster stays outside the set" rule covers it, but needs a test.

      → `internal/cards/cards.go` (`Cost`), `internal/engine/actions.go` (sacrifice sets), `internal/engine/types.go` (`Presence`), spec `docs/superpowers/specs/2026-11-22-summon-costs-design.md`.
      Closed 2026-11-25 with `EFX-008` (spec `docs/superpowers/specs/2026-11-25-goblin-queen-design.md`, plan `docs/superpowers/plans/2026-11-25-goblin-queen.md`). `cost.sacrifice_match: {name | contains}` (needs `sacrifice`, same matcher as Hiện diện); legal sacrifice sets hold only matching monsters, tokens count; shown `Hiến tế (1 "Goblin")` / `Hiến tế (1 đúng tên "X")`. Guards: `TestSacrificeMatchOnlyMatchingSets`, `TestSacrificeMatchTokens`, `TestSacrificeMatchWithPresence`.

## Not done

- [ ] `EFX-002` **Only one card has an effect, and Spell/Trap card types do not exist.**
      Raised 2026-11-19 out of spec section 10. `EFX-001` shipped the first effect: Goblin Scout's "when destroyed: draw 1" (`on_destroyed`, `ctx.draw`).
      **Choices shipped 2026-11-22** (spec `docs/superpowers/specs/2026-11-22-slime-choice-effect-design.md`, plan `docs/superpowers/plans/2026-11-22-slime-choice-effect.md`): Slime's "when destroyed: may summon a Slime con token" runs through engine-owned pending decisions (`ctx.offer`, `choice_options`, `on_choice`, `ctx.free_slots`, `ctx.summon_token`; Lua API v2). While one is open only its decider acts (`choose:<id>`, `view.actor`), on either seat's turn; decisions are public. The human answers in a dialog that waits for the replay, the agent through `play`. Tokens vanish when destroyed.
      Token cards (data, art, frame) shipped 2026-11-22.
      Remaining: Spell/Trap card types, chains and response windows, costs, effects that target (the opponent's cards or a picked card), more triggers (summon, phase start/end, attack), and decision timeouts.

      **Design note for Spell/Trap.** Reference: YGOPro's model (ocgcore embeds Lua; each card script registers Effect objects in `initial_effect` with type, trigger code such as `EVENT_DESTROYED`, condition, cost, target and operation, and the core runs a chain with forced/optional triggers and response windows). Today's model is simpler: one hook function per trigger (`on_destroyed(ctx)`), called directly, no chain. Moving to registered effect objects plus an engine-side chain queue is the expected path once effects need choices, responses or costs. Learn from the structure only; never copy YGOPro scripts or code.
      **Owner decision (2026-11-22): keep a fresh Lua state per effect call**, not one per match (YGOPro's way). Scripts stay stateless; any effect state that must last across calls (once-per-turn flags, counters) is stored by the engine and exposed through the host API. This keeps calls isolated (nothing leaks between them), replay from the seed exact and hidden information out of script memory.

      Raised 2026-11-25 by the owner: "Mỗi lần tiêu diệt quái được cộng dồn 1 token (max 2). Hy sinh lá này với 2 token có thể triệu hồi Legendary Dragon từ tay hoặc deck." Nothing built; read from the code at `c34a640`, not measured.

      **Owner decision (2026-11-25): it is a counter ("counter" in the card text), not a token monster** ("token" in the request was a slip; tokens are summoned monsters like Slime con). **The counter gain is passive** (Tiêu diệt), **the sacrifice is the activated effect** (the owner chooses it).

      **What is missing.**
      - **Counters do not exist.** A unit needs a public counter (`Unit.Counters`, in the views, lost when it leaves the field), a Lua call to add one with a cap (`ctx.add_counter(1)`, max 2), and a way to read it.
      - **Two effects on one card** (Tiêu diệt gains a counter, an activation sacrifices itself): `EFX-017` is built (2026-11-25), so the card lists both in `effects.list` with one script.
      - **"Hy sinh lá này" as an activation cost.** Activation today (`per_turn`, `EFX-005`) pays nothing. Here the Whelp leaves the field to the graveyard as the price (a sacrifice: no Bị phá, Xuống mộ only, as in `RUL-005`), legal only with 2 counters, in Main 1/2, while a Legendary Dragon is in hand or deck.
      - **The summon** is a Triệu hồi đặc biệt (`EFX-009`) of `legendary_dragon` from hand or deck: it ignores the Dragon's Hiến tế 2 and does not use the turn's summon; a deck take reshuffles. The source choice should be private like `EFX-010`. The Dragon can take the Whelp's freed slot.
      - Tiêu diệt fires only when the Whelp attacks and survives (`EFX-004`), so the counter needs two winning attacks.
      → `internal/engine/battle.go` (`kill`), `internal/engine/actions.go` (activate), `internal/effects/sandbox.go`, `internal/cards/cards.go` (effects list, `EFX-017`), `data/cards/effects/legendary_dragon.lua`.

- [ ] `EFX-012` **Phoenix Warrior (7/6, legendary) has no cost and no effect; the owner wants "Hiến tế 1. Mỗi lượt, không thể bị phá huỷ 1 lần."**
      Raised 2026-11-25 by the owner. Nothing built; read from the code, not measured.

      **The cost is data only:** **owner decision (2026-11-25): Hiến tế 2**, i.e. `cost: { sacrifice: 2 }`, which already works (`RUL-005`); the original request said 1.

      ⚠️ **"Mỗi lượt" already names an activated effect** (`per_turn`, `EFX-005`: the owner presses Kích hoạt). This one is passive: it saves the Phoenix automatically. Using the same keyword for both would mislead players and the agent; it needs its own keyword (e.g. "Bất tử 1 lần mỗi lượt") or different wording. Owner decision.

      **Owner decisions (2026-11-25):**
      - **It stops only destruction in battle** (attacking or attacked). Self-destruct (`RUL-005`), future destroy effects and sacrifice are never stopped.
      - **The use resets at the end of every turn** (whoever's turn), so it can save the Phoenix once in the opponent's turn and once in its owner's.
      - In a battle it survives: the battle damage to HP still applies as the table says (only the destruction is cancelled), the attacker's Tiêu diệt does not fire (the defender was not destroyed), and Bị phá / Xuống mộ do not fire. An event is needed (e.g. `protect`) so the UI and the log show why it stayed.
      - It needs per-unit state "used this turn", like `Unit.Activated`, shown in the views.
      → `internal/engine/battle.go` (`destroy`), `internal/engine/selfdestruct.go`, `internal/engine/phase.go` (turn-start resets), `internal/cards/keywords.go`.

- [ ] `EFX-014` **Shadow Assassin (5/2, common) has no effect; the owner wants "sau khi tấn công, thu hồi lên tay".**
      Raised 2026-11-25 by the owner. Nothing built; read from the code, not measured.
      **What is new:** returning a field unit to its owner's hand. The timing exists: `after_attack` (`RUL-005` self-destruct) runs after the attack has resolved; this is the same moment with "to hand" instead of "destroyed".
      **Owner decisions (2026-11-25):** **compulsory** (no decision). **The rule: once a battle or a direct attack has actually resolved (damage applied) and the Assassin is still on the field, it returns to its owner's hand.** The battle's outcome does not matter.

      | case | returns? |
      | --- | --- |
      | direct attack, the opponent takes damage | yes |
      | destroys its target and survives | yes |
      | target in defense with higher DEF survives, the Assassin's owner takes the difference, the Assassin survives | yes |
      | tie, both destroyed | no (it is gone) |
      | it loses and is destroyed | no |
      | its target self-destructs on `targeted` | **no**: no battle took place, so no damage was computed |

      ⚠️ This differs from `after_attack`, which also fires after a `targeted` self-destruct: do not reuse that check as-is. An earlier reading ("only after a kill") was replaced by this rule on 2026-11-25. Returning is not a destruction and not a sacrifice: no Bị phá, no Xuống mộ, and `ATKBonus` / `atk_aura` / counters are lost. The card in hand counts toward the 5-card limit (End-phase discard). It frees the slot and can be summoned again only with a normal summon. An event is needed (e.g. `return`), and the hand card is public at that moment (it came from the field). Keyword: likely a new one (e.g. "Thu hồi") with its own condition, or a new `self_destruct`-like condition list; decide in the design.
      → `internal/engine/selfdestruct.go` (`afterAttack`), `internal/engine/battle.go`, `internal/cards/keywords.go`.

- [ ] `EFX-016` **Squire (3/2, common) has no effect; the owner chose an evolution path: Thiện → Elite Swordsman, Ác → Dark Knight.**
      Raised 2026-11-25; the owner picked "evolve by how you play" (option A) over "evolve by a price" (option B: sacrifice, or sacrifice + 3 HP for the Ác path). Nothing built; read from the code, not measured.
      **The effect (wording settles in the design):**
      - *Thiện:* at the end of its owner's turn, if the Squire did not attack this turn, it gains 1 Thiện counter (passive).
      - *Ác:* when it destroys a monster in battle and survives (Tiêu diệt, `EFX-004`), it gains 1 Ác counter (passive).
      - *Activated (Mỗi lượt, `EFX-005`):* sacrifice the Squire with 2 counters of one kind to Triệu hồi đặc biệt (`EFX-009`) Elite Swordsman (2 Thiện) or Dark Knight (2 Ác) from hand or deck; the choice private like `EFX-010`. It ignores their Hiến tế 1 (`EFX-015`) and does not use the turn's summon: that is why the path beats sacrificing the Squire for a normal summon.
      **Shares its machinery with Dragon Whelp (`EFX-011`)**: counters on a unit, more than one effect on one card (`EFX-017`, built), a self-sacrifice activation, a private hand/deck summon. Build `EFX-011` first. ⚠️ New here: **two counter kinds** on one unit, and a **new trigger** "own turn end, if it did not attack" (`Unit.Attacked` is reset at turn start, so read it at End phase start, next to `own_turn_end` self-destruct). **Owner decision (2026-11-25): the two kinds coexist** (a Squire can hold Thiện and Ác counters at once; each kind capped at 2 is the natural reading, confirm in the design). With 2 of each, the owner picks which evolution in the private choice.
      → `internal/engine/phase.go` (End phase start), `internal/engine/battle.go` (`kill`), `EFX-011`, `EFX-017`.

- [ ] `EFX-018` **Elite Swordsman (6/4, epic, Thiện) has no effect; the owner chose two, to make up for its lower ATK than Dark Knight's.**
      Raised 2026-11-25 by the owner. Nothing built; read from the code, not measured. Needs `EFX-017` (two effects, built 2026-11-25), `EFX-009` (keyword) and the private choice of `EFX-008`/`EFX-010` (both built 2026-11-25).
      - **Bị phá: Triệu hồi đặc biệt 1 Squire from hand, graveyard or deck.** Like Dragon Egg, plus a **new zone: the owner's graveyard** (`summon_card` takes `hand`/`deck` only today; the graveyard is public, so that source needs no privacy, but hand vs deck does). Several Squires: the first match per zone, as `summon_card` does. A deck take reshuffles.
      - **Trên sân: +1 ATK to the owner's other monsters** (own field only, the Elite itself excluded, tokens included: confirmed by the owner 2026-11-25). ⚠️ `on_field` (`EFX-007`) can raise only the unit's own ATK; an aura **given to other units** is new: the engine must sum, for each unit, the bonuses granted by every aura source on its field (two Elites give +2), and the views must show it (`atk_aura` today means "this unit's own aura"). Decide whether one `atk_aura` field carries the sum from all sources.
      → `internal/engine/effects.go` (`atkAura`, `SummonCard` zones), `data/cards/effects/dragon_egg.lua` (pattern).

- [ ] `EFX-019` **Dark Knight (8/4, epic, Ác) has no effect; the owner chose two.**
      Raised 2026-11-25 by the owner: "khi đánh quái đối phương -2 ATK/-2 DEF; mỗi lượt, tiêu 2 máu để đánh thêm 1 lần nữa". Nothing built; read from the code, not measured. Needs `EFX-017` (two effects, built 2026-11-25).
      - **When it attacks a monster, that monster gets −2 ATK / −2 DEF for that battle only.** **Owner decision (2026-11-25):** the reduction applies only while the ATK/DEF difference of the battle is computed, then the target is back to its printed stats. Example: a 6/4 target attacked by the Knight fights as 4/2; after the damage is computed it is 6/4 again (if it survives). Stats floor at 0. Not on a direct attack; if the target self-destructs on `targeted`, there is no battle and nothing changes. It is a battle-time modifier, not a stored debuff: no new `Unit` field, no event needed beyond the battle (the log line should say the target fought at −2/−2). ⚠️ It must combine with the target's own `ATKBonus` / `atk_aura` (subtract from the effective value) and with the Knight's own aura if any.
      - **Mỗi lượt: pay 2 HP to attack one more time.** **Owner decision (2026-11-25): the HP is paid first**, as an activation in Main 1 (or Main 2, where it is useless) before the attack it buys; it grants this Knight one extra attack in this turn's Battle (an "extra attacks left" count on the unit, cleared at turn end; `Unit.Attacked` alone cannot express two attacks). The payment follows Trả máu: legal only while HP > 2, never ends the game, emits a `cost` event. Once per turn (`Unit.Activated`).
      → `internal/engine/battle.go`, `internal/engine/actions.go` (attack legality, activation phases), `internal/engine/types.go` (`Unit`).

      Raised 2026-11-19 out of spec section 10. Each added rule gets its own code when it is taken on.

- [ ] `CRD-001` **No tool turns `cards.cdb` into the YAML card format.**
      Raised 2026-11-19 out of spec section 10. Cards are hand-written YAML until it exists.

- [ ] `RPL-001` **A finished match cannot be replayed.**
      Raised 2026-11-19 out of spec section 10. The input would be the per-match `log.jsonl`; determinism of the engine given the log is unverified.

- [ ] `AGT-002` **The `AGT-001` template fix is unmeasured.**
      Raised 2026-11-19. Baseline: 5 calls to the non-existent `mcp__cardfight__end_turn` in E2E 1 (8 turns). Re-run one real match and count; target 0.

- [ ] `AGT-003` **The launcher passes the prompt with `--append-system-prompt-file`, which `claude --help` (2.1.327) does not list.**
      Raised 2026-11-19 in Task 10. It works (Task 10 smoke run and E2E 1 in `docs/notes/claude-cli-spike.md`), but a CLI upgrade could drop it silently. ⚠️ Fallback `--append-system-prompt <content>` hits the ~32K Windows command-line limit once lessons grow. Add a startup check or a fallback.
      → `internal/agent/workdir.go` (`BuildArgs`).

- [ ] `AGT-004` **`Process.Kill` on Windows ends only `claude.exe`; a grandchild that inherits stdout keeps the pipe open and `Close` falls back to its 10s timeout.**
      Raised 2026-11-19 in the Task 10 review. Unmeasured: on this machine `claude` resolves to `claude.exe` and no grandchild was seen. A `.cmd`/node install would orphan node. Fix: Job Object or `cmd.WaitDelay`.

- [ ] `AGT-005` **After game over `Restart` returns "game is over", so a post-game review that crashed cannot be re-run from the UI; that match's lessons are lost.**
      Raised 2026-11-19 (controller ruling R12, kept by R14 for the post-game case). Next match is unaffected.

- [ ] `AGT-006` **Spec §9 asks for a configurable per-turn agent timeout; only "unlimited" exists.**
      Raised 2026-11-19 in the final review. `wait_for_my_turn` already returns every 45s; the missing part is a limit on the agent's own thinking time.

- [ ] `AGT-007` **`claude.md.tmpl` states the rules as fixed text (HP 30, field 3, …) instead of rendering them from `engine.Ruleset`.**
      Raised 2026-11-19 in the final review. Correct today because `main` uses `DefaultRuleset`; diverges the moment a custom ruleset is wired.

- [ ] `SRV-004` **When the 45s timer and a state change fire together, `WaitForTurn` may return `still_waiting` although it is the agent's turn.**
      Raised 2026-11-19 in the Task 7 review. Harmless (the agent calls again). Fix: re-check over/current in the timer branch.
      → `internal/match/match.go`.

- [ ] `SRV-005` **`TestNoLeakAcrossTools` can never fail on a leaked card name: `json.Marshal` escapes the `<SECRET-…>` markers, so its name search never matches. CLAUDE.md cites it as the MCP hidden-information guard.**
      Raised 2026-11-22 in the EFX-001 final review. Fix: use plain secret names and assert the victim's own name does appear in its own view (as the effect leak tests do), so the search is proven able to match.
      → `internal/mcpserver`.

- [ ] `WEB-004` **The agent panel shows `tool_result` text (up to 500 chars of `wait_for_my_turn` JSON) and the agent's reasoning, so the human can read the agent's hand.**
      Raised 2026-11-19 in the final review. A design question, not a bug: the spec wants the agent's thinking visible and its anti-goal covers leaks toward the agent only. Decide whether to redact the agent's hand from the panel.

- [ ] `COL-006` **Part B of the collection: currency is never earned, every pack costs 0, and there is no pity or duplicate rule.**
      Split from `COL-004` on 2026-11-25. **Open design questions** (unmeasured, nothing built): how currency is earned once packs stop being free; whether a torn pack whose open call failed has been paid for; pity/duplicate rules; whether the agent has a collection. Needs the per-account collection of `COL-004` first.
      → `internal/shop`, `internal/server/packs.go`.

- [ ] `WEB-013` **A WebSocket refused with 401 mid-match shows the duel's socket error instead of the login screen.**
      Raised 2026-11-25 in the final review of `ACC-001`. The browser cannot read a refused upgrade's status, so `DuelPage` just sees the socket fail (logged out in another tab, or the 30-day session expired). Wanted: on a WS failure call `getMe()` and, on `null` (401), drop to the login screen (the same path as the REST 401 handler in `ui/src/apis/http.ts`).
      → `ui/src/pages/DuelPage.tsx`, `ui/src/App.tsx`, `ui/src/apis/auth.ts`.

## Decided against — do not re-raise

Nothing has been refused yet.
