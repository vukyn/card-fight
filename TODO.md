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
| `EFX-008` | open | Goblin Queen: "Mỗi lượt: triệu hồi 1 Goblin từ tay" (card, slot, stance in three steps; the card step private to the decider) |
| `EFX-009` | open | "Triệu hồi đặc biệt" keyword for effect summons, coloured mid-sentence; Slime and Dragon Egg texts reworded |
| `EFX-002` | open | More card effects and Spell/Trap cards (the first effect shipped with `EFX-001`; choices shipped with Slime) |
| `RUL-001` | done | Enforce the 5-card hand limit |
| `RUL-002` | open | Grow the rule set incrementally |
| `CRD-001` | open | Tool converting `cards.cdb` to YAML |
| `WEB-001` | done | React UI |
| `RPL-001` | open | Replay a match from `log.jsonl` |
| `AGT-001` | done | Agent called a non-existent `end_turn` tool — DONE: template now says action ids are not tools (unverified against a real run) |
| `WEB-002` | done | `reason` was stamped on every event of an apply (log.jsonl, WS, get_history), not only over WS — DONE: only the action's own event carries it |
| `WEB-003` | open | UI never checked in a real browser |
| `AGT-002` | open | `AGT-001` fix not yet measured in a real match |
| `AGT-003` | open | Launcher depends on `--append-system-prompt-file`, absent from `claude --help` |
| `AGT-004` | open | Killing the agent does not reach grandchild processes |
| `AGT-005` | open | A crashed post-game review cannot be restarted |
| `AGT-006` | open | Per-turn agent timeout (spec §9) is not configurable |
| `AGT-007` | open | Rules in the agent prompt are hard-coded, not generated from `Ruleset` |
| `CRD-002` | open | YAML loader accepts unknown fields and empty names |
| `SRV-001` | open | A force-replaced match stays in the server map and still accepts plays |
| `SRV-002` | open | `handleCreate` holds the server lock across `launcher.Stop` (up to 10s) |
| `SRV-003` | open | MCP endpoint has no token; any local process can act as the agent |
| `SRV-004` | open | `wait_for_my_turn` can return `still_waiting` on the agent's own turn |
| `SRV-005` | open | `TestNoLeakAcrossTools` is vacuous for card names (escaped markers never match) |
| `WEB-004` | open | The human can read the agent's hand in the panel's tool results |
| `WEB-005` | done | Match id from the URL hash went into the WS URL unescaped — DONE: the React UI encodes it |
| `WEB-006` | open | The 20 cards have no art |
| `RUL-003` | done | Player cannot choose which empty field slot a summon goes to |
| `WEB-007` | done | Agent panel: persistent model badge + basic/advanced view modes |
| `AGT-008` | done | Banter chat between agent and player, no effect on strategy |
| `WEB-008` | done | Game log highlights card names, players and damage |
| `WEB-009` | done | Animate board changes (hits, destroy → graveyard, draw) and arrow the player's attacks too |
| `RUL-004` | done | Summoned monsters attack the same turn (from turn 2); `SummonedCanAttack` defaults to true |
| `WEB-010` | done | Animate a summon: the card flies from the hand to its field slot |
| `WEB-011` | done | Keyboard view mode (`V`): the cursor can inspect every visible card, including the opponent's field |
| `WEB-012` | done | In-app "Cách chơi" rules guide with illustrations, from the start screen and during a match (`H`) |
| `COL-001` | done | Card series, per-series id, rarity and per-card printings |
| `COL-002` | open | Deck builder |
| `COL-003` | done | Card shop (narrowed): free packs per series with published odds, opened with animations, nothing kept |
| `COL-004` | open | Collection, currency, pity and duplicate rules on top of the shop |
| `COL-005` | done | Card catalog page (`#cards`): every card and token in a filterable grid, with the missing-art and missing-effect gaps flagged |
| `RUL-005` | done | Summon costs (Hiến tế, Trả máu) and self-destruct |
| `RUL-006` | done | Khiêu khích (taunt): only taunt monsters can be attacked while one is on the field |
| `RUL-007` | done | Hiện diện (presence): a card can be summoned only while a monster with the named text is on your own field |
| `RUL-009` | open | Hiến tế with a name filter: "Hiến tế (1 "Goblin")" sacrifices only monsters whose name matches (Goblin Queen's cost) |
| `RUL-008` | done | Match opening: coin toss, the winner chooses first or second, opening hands dealt card by card, deck shuffles animated |

## Done

v2 shipped on branch `v2-agent-arena` (PR #1): rules engine with per-player hidden views, YAML cards/decks, match coordinator with `log.jsonl`, HTTP/WebSocket server with a plain HTML UI, MCP tools for the agent, a launcher that spawns one `claude` CLI session per match and streams it to the panel, and a post-game review that rewrites `agent/lessons.md`. Verified by `go test ./... -race` and one real match against Claude (E2E 1 in `docs/notes/claude-cli-spike.md`). The capabilities themselves predate the code scheme and carry no codes.

- [x] `WEB-001` **The UI is now React (`ui/`), embedded in the binary via `internal/web`; the vanilla `web/` is gone.**
      Raised 2026-11-19 out of spec section 10; closed 2026-11-20 with phase 2 of the UI rebuild (spec `docs/superpowers/specs/2026-11-19-ui-rebuild-design.md`). `WEB-003` (never exercised in a real browser) stays open until checked against the new UI.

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

## Not done

- [ ] `EFX-002` **Only one card has an effect, and Spell/Trap card types do not exist.**
      Raised 2026-11-19 out of spec section 10. `EFX-001` shipped the first effect: Goblin Scout's "when destroyed: draw 1" (`on_destroyed`, `ctx.draw`).
      **Choices shipped 2026-11-22** (spec `docs/superpowers/specs/2026-11-22-slime-choice-effect-design.md`, plan `docs/superpowers/plans/2026-11-22-slime-choice-effect.md`): Slime's "when destroyed: may summon a Slime con token" runs through engine-owned pending decisions (`ctx.offer`, `choice_options`, `on_choice`, `ctx.free_slots`, `ctx.summon_token`; Lua API v2). While one is open only its decider acts (`choose:<id>`, `view.actor`), on either seat's turn; decisions are public. The human answers in a dialog that waits for the replay, the agent through `play`. Tokens vanish when destroyed.
      Token cards (data, art, frame) shipped 2026-11-22.
      Remaining: Spell/Trap card types, chains and response windows, costs, effects that target (the opponent's cards or a picked card), more triggers (summon, phase start/end, attack), and decision timeouts.

      **Design note for Spell/Trap.** Reference: YGOPro's model (ocgcore embeds Lua; each card script registers Effect objects in `initial_effect` with type, trigger code such as `EVENT_DESTROYED`, condition, cost, target and operation, and the core runs a chain with forced/optional triggers and response windows). Today's model is simpler: one hook function per trigger (`on_destroyed(ctx)`), called directly, no chain. Moving to registered effect objects plus an engine-side chain queue is the expected path once effects need choices, responses or costs. Learn from the structure only; never copy YGOPro scripts or code.
      **Owner decision (2026-11-22): keep a fresh Lua state per effect call**, not one per match (YGOPro's way). Scripts stay stateless; any effect state that must last across calls (once-per-turn flags, counters) is stored by the engine and exposed through the host API. This keeps calls isolated (nothing leaks between them), replay from the seed exact and hidden information out of script memory.

- [ ] `EFX-008` **Goblin Queen has no effect; the owner wants "Mỗi lượt: triệu hồi 1 Goblin từ tay", a summon that does not use the turn's normal summon.**
      Raised 2026-11-25 by the owner, together with its cost `RUL-009` and the keyword question `EFX-009`. Nothing built; every point below is read from the code at `9ba4df8`, not measured.

      **What exists.** `per_turn` (`EFX-005`) runs `on_activate` once per turn in Main 1/2. `ctx.summon_card(zone, id, slot, stance)` (`EFX-006`) already summons from the hand without using the turn's summon, ignores costs, and the unit may attack but not change stance that turn. `ctx.offer()` is allowed in `on_activate`. So the shape is: `on_activate` offers, `choice_options` lists the choices, `on_choice` calls `summon_card("hand", …)`.

      ⚠️ **The option list does not fit the 16-option limit as Slime/Dragon Egg build it.** One option per (Goblin card id in hand) × free slot × stance, plus skip. Goblin ids today: `goblin_scout`, `goblin_warrior`, `goblin_queen`, `goblin_king`. With 3 distinct Goblins in hand and 3 free slots that is 3 × 3 × 2 + 1 = **19**; with 4 it is 25. `engine.ValidateOptions` drops the whole offer above 16 (`TestDragonEggOptionsFitTheLimit` guards the same limit for the Egg).
      **Owner decision (2026-11-25): three steps, one after the other: pick the card, then the slot, then the stance** (each step its own decision; skip offered at the first step). Each list stays small: at most 5 hand cards + skip, 3 slots, 2 stances. How a later step learns the earlier answers (the decision carries no state today, and scripts are stateless, `EFX-001`) is a design point: e.g. encode the answers so far in the next offer, or let the engine hold a pending multi-step choice.

      ⚠️ **Hidden information.** Decisions are public today (`EFX-002`): both seats see the options. Listing the Goblins in hand would show the opponent every Goblin the owner holds.
      **Owner decision (2026-11-25): the opponent may learn only the Goblin that is summoned, never the other Goblins in hand.** So the card-picking step's **options must be private to the decider**: the opponent's view (WS and MCP) shows that a decision is open and whose it is, but not its options; the answer then reveals only the chosen card, which the summon reveals anyway. This is a deliberate exception to "decisions are public": write it in CLAUDE.md's **Hidden information** and guard it with a test like `TestDecisionNoHandLeak` (no MCP result names a human hand card other than the one summoned). The slot and stance steps can stay public. ⚠️ Dragon Egg's options still reveal "Whelp in hand: yes/no" publicly (`EFX-006`); whether to move it to the private form too is a separate call.

      **Owner decision (2026-11-25): "Goblin" = the card's name contains "Goblin"** (case-sensitive substring, Hiện diện's `contains`). `has_card`/`summon_card` work by card id, so hard-coding the four ids is out (it would silently miss a new Goblin card); a new read-only call is needed, e.g. `ctx.hand_ids({contains = "Goblin"})`, listing the distinct matching ids in the owner's own hand. It reads the hand, so its result may only reach the decider (see above).

      **Interactions to settle.** The Queen may summon a Goblin King from hand: effect summons ignore Hiện diện, and the Queen is on the field anyway, so it is consistent. A second Goblin Queen in hand counts as a Goblin (summoning it ignores its own Hiến tế cost). Once per turn is per Queen unit (`Unit.Activated`), so two Queens give two summons.

      → `internal/effects/sandbox.go` (`summon_card`, `has_card`), `internal/engine/decision.go` (`ValidateOptions`), `data/cards/effects/dragon_egg.lua` (the nearest pattern), spec `docs/superpowers/specs/2026-11-24-dragon-egg-hatch-design.md`.

- [ ] `RUL-009` **Hiến tế takes any own monsters; Goblin Queen's cost "Hiến tế (1 "Goblin")" needs it to take only monsters whose name matches.**
      Raised 2026-11-25 with `EFX-008`. Nothing built; read from the code, not measured.

      **What exists.** `cost.sacrifice: 1-3` (`RUL-005`) is a bare count; the sacrifice sets are enumerated in `internal/engine/actions.go` and any own monster or token qualifies. Hiện diện (`RUL-007`) already has the name matcher (`Presence.Matches`, `name` = equality, `contains` = substring, case-sensitive).

      **Shape to decide.** For example `cost: { sacrifice: 1, sacrifice_match: { contains: "Goblin" } }`, reusing Hiện diện's YAML and matcher, and shown as `Hiến tế (1 "Goblin")`. Every legal sacrifice set then holds only matching monsters; `legal` lists only those, so the UI's sacrifice step and the agent need no new rule code. The rules text, the keyword explain, the agent prompt and HowToPlay change with it.

      ⚠️ **Not the same as Hiện diện.** Hiện diện requires a matching monster to *stay*; this one *spends* it. With both on one card (none today), the sacrificed Goblin must not be the one that meets the presence: the existing "at least one matching monster stays outside the set" rule covers it, but needs a test.

      → `internal/cards/cards.go` (`Cost`), `internal/engine/actions.go` (sacrifice sets), `internal/engine/types.go` (`Presence`), spec `docs/superpowers/specs/2026-11-22-summon-costs-design.md`.

- [ ] `EFX-009` **Summons made by an effect follow their own rules but have no name; the owner asked whether they should be a keyword.**
      Raised 2026-11-25 with `EFX-008`. **Owner decision (2026-11-25): yes, a keyword of its own, coloured where it appears mid-sentence, and the existing card texts reworded to use it.**

      **What exists.** Slime (token), Dragon Egg (`summon_card`) and, next, Goblin Queen summon by effect. All three follow the same rules (`placeEffectUnit`): no turn summon used, no cost paid, may attack the turn it appears, may not change stance that turn. Today each card's text and HowToPlay repeat those rules in their own words.

      **Proposal (accepted in principle; id and wording settle in the design).** A keyword "Triệu hồi đặc biệt" (id e.g. `special_summon`) in `internal/cards/keywords.go`, not a trigger: a term used inside effect text, like a cost keyword, with one explain carrying the four rules above. Card text becomes e.g. "Mỗi lượt: Triệu hồi đặc biệt 1 "Goblin" từ tay." The UI colours it through `/api/keywords`; the agent prompt and HowToPlay explain it once instead of per card. Slime's and Dragon Egg's texts would be reworded to use it.

      ⚠️ **The keyword list today holds triggers and summon conditions only.** A term that appears in the *body* of an effect is new: `EffectText` colours only the leading trigger keyword (checked at `9ba4df8`), so the body needs a way to mark the term (e.g. matching the keyword's label in the text, or a marker in the YAML text) and the tooltip must work there too. Rewording Slime and Dragon Egg changes their text guards (`TestSlimeTextMatchesBehaviour`, `TestDragonEggTextMatchesBehaviour`), HowToPlay and the rules dialog.

      → `internal/cards/keywords.go`, `ui/src/components/card/EffectText.tsx`, `internal/engine/effects.go` (`placeEffectUnit`).

- [ ] `RUL-002` **The rule set starts minimal and is to be extended gradually.**
      Raised 2026-11-19 out of spec section 10. Each added rule gets its own code when it is taken on.

- [ ] `CRD-001` **No tool turns `cards.cdb` into the YAML card format.**
      Raised 2026-11-19 out of spec section 10. Cards are hand-written YAML until it exists.

- [ ] `RPL-001` **A finished match cannot be replayed.**
      Raised 2026-11-19 out of spec section 10. The input would be the per-match `log.jsonl`; determinism of the engine given the log is unverified.

- [ ] `WEB-003` **The browser UI was not exercised end to end.**
      Raised 2026-11-19: E2E 1 ran with a WebSocket driver because nobody could click. Panel rendering, button enabling and reload behaviour in a real browser are unchecked. The final-review UI fixes ("Ván mới", WS give-up after 3 failures, agent_status exit code/stderr, error message kept) were checked only with a fake-DOM Node script (15/15).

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

- [ ] `CRD-002` **The YAML loader is not strict: an unknown field (typo `atck: 5`) silently loads as ATK 0, and an empty `name` is accepted.**
      Raised 2026-11-19 in the Task 6 review. Matters for spec goal 2 (custom cards). Fix: `yaml.Decoder.KnownFields(true)` and a name check.
      → `internal/cards/cards.go`.

- [ ] `SRV-001` **After a forced "Ván mới", the old match stays in the server map with its log closed; a stale tab can still apply human plays (log write then fails) and the match is never freed.**
      Raised 2026-11-19 in the final fix wave. No integrity or security impact: the old agent is killed and cannot be restarted. Fix: remove the old match from the map and reject plays on closed matches.

- [ ] `SRV-002` **`handleCreate` holds `s.mu` across `launcher.Stop`, which waits up to 10s; every match lookup (WS, MCP) blocks meanwhile. If `Stop` times out the server returns 500 and the old match stays current but unrestartable.**
      Raised 2026-11-19 in the final re-review. No deadlock.

- [ ] `SRV-003` **`/mcp/{id}` has no token; the spec §7 `.mcp.json` token was never built.**
      Raised 2026-11-19 in the final review. Exposure is limited by the loopback-only listen address and Host allow-list, so only local processes can reach it; the match id is a predictable timestamp.

- [ ] `SRV-004` **When the 45s timer and a state change fire together, `WaitForTurn` may return `still_waiting` although it is the agent's turn.**
      Raised 2026-11-19 in the Task 7 review. Harmless (the agent calls again). Fix: re-check over/current in the timer branch.
      → `internal/match/match.go`.

- [ ] `SRV-005` **`TestNoLeakAcrossTools` can never fail on a leaked card name: `json.Marshal` escapes the `<SECRET-…>` markers, so its name search never matches. CLAUDE.md cites it as the MCP hidden-information guard.**
      Raised 2026-11-22 in the EFX-001 final review. Fix: use plain secret names and assert the victim's own name does appear in its own view (as the effect leak tests do), so the search is proven able to match.
      → `internal/mcpserver`.

- [ ] `WEB-004` **The agent panel shows `tool_result` text (up to 500 chars of `wait_for_my_turn` JSON) and the agent's reasoning, so the human can read the agent's hand.**
      Raised 2026-11-19 in the final review. A design question, not a bug: the spec wants the agent's thinking visible and its anti-goal covers leaks toward the agent only. Decide whether to redact the agent's hand from the panel.

- [ ] `WEB-006` **The 20 cards have no art.**
      Raised 2026-11-20 with the React UI (`WEB-001`). The full-art printing and the card image route work, but no printing declares `image:`, so every card renders art-less. Draw or pick one image per card into `data/cards/images/` and add `image: <file>` under one of its `printings:` in the card YAML (never at card level: the loader rejects unknown keys). Owner-made or freely licensed (CC) only — never artwork from existing games.

- [ ] `COL-002` **There is no deck builder; decks are two hand-written YAML files (`data/decks/aggro.yaml`, `balanced.yaml`).**
      Raised 2026-11-20 by the owner. Wanted: build and save decks in the UI from the cards the player owns (`COL-004`), under the 30-card deck rule (`Ruleset.DeckSize`). Undecided: copy limit per card, where saved decks live (the server has no database today — YAML files under `data/` vs a new store), and whether the agent's deck can be built too.
      → `internal/cards/cards.go` (`LoadDecks`), `internal/server/server.go` (`/api/decks`), a new UI page.

- [ ] `COL-004` **Opened cards are not kept: there is no collection, no currency, no pity counter and no duplicate rule.**
      Split from `COL-003` on 2026-11-22, when the owner narrowed that item to the free shop (done). **Owner decision (2026-11-20).** Packs are bought with an in-game currency; in the first phase every pack costs 0.
      **Proposed (controller's call, not yet approved):** the collection, currency balance and saved decks live server-side in one JSON file outside the repo data (e.g. `state/collection.json`, gitignored), written atomically like `agent/lessons.md` — the repo stays DB-free.
      **Open design questions** (unmeasured, nothing built): how currency is earned once packs stop being free; whether a torn pack whose open call failed has been paid for; pity/duplicate rules; whether the agent has a collection. The deck builder (`COL-002`) builds from this collection.
      → `internal/shop` (`Open` is the roll to persist), `internal/server/packs.go`, `ui/src/components/shop/PackOpening.tsx`.

## Decided against — do not re-raise

Nothing has been refused yet.
