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
| `EFX-011` | done | Dragon Whelp: Tiêu diệt adds a counter (max 2); sacrifice it with 2 counters to special-summon Legendary Dragon from hand or deck |
| `EFX-012` | done | Phoenix Warrior: Hiến tế 2; Bất tử 1 (survives being destroyed in battle once per turn), with a field shield |
| `EFX-013` | done | Goblin Warrior gets Khiêu khích (data only) |
| `EFX-014` | done | Shadow Assassin: Thu hồi (after a battle or direct attack resolves and it survives, it returns to its owner's hand; not after a `targeted` self-destruct) |
| `EFX-015` | done | Elite Swordsman and Dark Knight cost Hiến tế 1 (data only) |
| `EFX-016` | done | Squire evolves: Thiện counters (turn ended without attacking) and Ác counters (Tiêu diệt) coexist; sacrifice with 2 of one kind to special-summon Elite Swordsman or Dark Knight |
| `EFX-017` | done | More than one effect per card: `effects: {script, list: [{trigger, text}]}`, one hook per listed trigger, `ctx.trigger` |
| `EFX-018` | done | Elite Swordsman: Bị phá: special-summon a Squire from hand, graveyard or deck; Trên sân: +1 ATK to your other monsters |
| `EFX-019` | done | Dark Knight: the monster it attacks fights at −2 ATK / −2 DEF (that battle only); Mỗi lượt: pay 2 HP first to attack once more |
| `EFX-020` | open | Bất tử / Thu hồi orderings that are right in code but pinned by no test |
| `EFX-021` | open | A card Thu hồi returned sits at a known hand index, so the opponent can track it afterwards (owner decision) |
| `EFX-022` | open | Elf Archer: Khi tấn công, the attacked monster −3 DEF for that battle (owner chose A; not built) |
| `EFX-023` | open | Dark Elf: Dưới mộ, pay 3 HP to special-summon itself in defense (owner chose A; repeated revivals by paying HP allowed on purpose) |
| `EFX-024` | open | Healing does not exist: a new `ctx.heal(n)` and a `heal` event, HP capped at `Ruleset.StartHP` (30) |
| `EFX-025` | open | Forest Guardian: Mỗi lượt, sacrifice itself to heal 4 HP (owner chose A; needs `EFX-024`) |
| `EFX-026` | open | Treant: Mỗi lượt, sacrifice another own monster to heal HP equal to its DEF (owner chose A; needs `EFX-024` and a new `ctx.sacrifice(slot)`) |
| `EFX-027` | open | Ancient Guardian: Hiến tế 1, Khiêu khích, Bất tử (1) (owner chose A; data only) |
| `EFX-028` | open | Battle Mage: Mỗi lượt, 2 damage to the opponent and it cannot attack that turn (owner chose A; needs `ctx.damage` and a way to mark it attacked) |
| `EFX-029` | open | Phoenix Warrior goes to Bất tử (2), so the legendary stays above Ancient Guardian (data only) |
| `EFX-030` | open | Wolf Pup: Bị phá, special-summon another Wolf Pup from the deck (owner chose B; Lua only) |
| `EFX-031` | open | Stone Golem: Bị phá, special-summon 2 "Đá vụn" 0/2 tokens in defense (owner chose A; Lua + token data) |
| `EFX-032` | open | Phe Rồng: grow the dragon line (Egg → Whelp → Legendary) with spells and cards |
| `EFX-033` | open | Phe Goblin: grow the swarm (Scout, Warrior, Queen, King) with spells and cards |
| `EFX-034` | open | Phe Rừng: grow the forest line (Elf, Treant, Guardian, Golem; sacrifice to heal) with spells and cards |
| `EFX-035` | open | Phe Hiệp sĩ: grow the knight line (Squire → Elite Swordsman / Dark Knight) with spells and cards |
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
| `AGT-003` | refused | No startup check or fallback for `--append-system-prompt-file`; reopen as a new item if a CLI upgrade drops it |
| `AGT-004` | done | Stopping `claude` kills its whole process tree (process group / Job Object) and `Wait` no longer hangs on an inherited stdout |
| `AGT-005` | open | A crashed post-game review cannot be restarted |
| `AGT-006` | open | Per-turn agent timeout (spec §9) is not configurable |
| `AGT-007` | open | Rules in the agent prompt are hard-coded, not generated from `Ruleset` |
| `CRD-002` | done | YAML loader rejects unknown fields (since COL-001) and card names outside 1-30 characters |
| `CRD-003` | done | Bat Swarm, Shield Bearer and Iron Fortress replaced by Elf Archer, Dark Elf and Treant (same numbers, stats, rarity) |
| `CRD-004` | open | The `undying` load error says "out of range 1-9" for a negative value, though 0 is valid |
| `CRD-005` | open | Cards carry one faction (Phe) (Rồng, Goblin, Rừng, Hiệp sĩ; none = Đánh thuê) that effects and deck building can read; membership and the name "Phe" approved; series renamed "Thế giới Huyền ảo" |
| `SRV-001` | done | A force-replaced match leaves the server map and refuses plays and chat (`match.ErrClosed`) |
| `SRV-002` | done | A forced create stops the old agent outside the server lock; a stop error no longer blocks the new match |
| `SRV-003` | done | `/mcp/{id}` takes a per-match bearer token from the agent's `.mcp.json` |
| `SRV-004` | done | `WaitForTurn` re-checks game over / the actor after its timeout fires |
| `SRV-005` | done | `TestNoLeakAcrossTools` uses escape-free names and a control, and now catches a real leak |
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
| `WEB-017` | open | Draw and Thu hồi flights aim at the newest hand copy by card id; `drawDelays`' comment states a false invariant |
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
| `RUL-011` | open | Spell cards (phase 1): cast from the hand in Main 1 / Main 2, resolve at once, go to the graveyard |
| `RUL-012` | open | Trap cards (phase 2): set face down, fire on an event through a response window |
| `RUL-009` | done | Hiến tế with a name filter: "Hiến tế (1 "Goblin")" sacrifices only monsters whose name matches (Goblin Queen's cost) |
| `RUL-008` | done | Match opening: coin toss, the winner chooses first or second, opening hands dealt card by card, deck shuffles animated |

## Done

v2 shipped on branch `v2-agent-arena` (PR #1): rules engine with per-player hidden views, YAML cards/decks, match coordinator with `log.jsonl`, HTTP/WebSocket server with a plain HTML UI, MCP tools for the agent, a launcher that spawns one `claude` CLI session per match and streams it to the panel, and a post-game review that rewrites `agent/lessons.md`. Verified by `go test ./... -race` and one real match against Claude (E2E 1 in `docs/notes/claude-cli-spike.md`). The capabilities themselves predate the code scheme and carry no codes.

- [x] `EFX-012` **Phoenix Warrior (7/6, legendary) had no cost and no effect; the owner wanted "Hiến tế 1. Mỗi lượt, không thể bị phá huỷ 1 lần."**
      Raised 2026-11-25 by the owner. Owner decisions (2026-11-25): Hiến tế 2; only battle destruction is stopped (attacking or attacked; never self-destruct, sacrifice or effects); the use resets at every turn (either seat's); HP damage still applies, the attacker's Tiêu diệt and the Phoenix's Bị phá / Xuống mộ do not fire; an event and per-unit "used" state are needed. "Mỗi lượt" already named an activated effect, so the owner named a new keyword **Bất tử** (2026-11-26).
      Closed 2026-11-26 with `EFX-014` (spec `docs/superpowers/specs/2026-11-26-undying-recall-design.md`, plan `docs/superpowers/plans/2026-11-26-undying-recall.md`). Shipped: card data `undying: N` (1-9, engine rule, no script), `battleDestroy` + event `protect`, `Unit.UndyingUsed` (`undying_used`, reset for both seats at every turn start), keyword `undying` Bất tử, chip `Bất tử (N)`, and the field shield the owner asked for (shown while a save is left, gone once spent). Phoenix Warrior: `cost: { sacrifice: 2 }`, `undying: 1`.

- [x] `EFX-014` **Shadow Assassin (5/2, common) had no effect; the owner wanted "sau khi tấn công, thu hồi lên tay".**
      Raised 2026-11-25 by the owner. Owner decisions (2026-11-25): compulsory; it returns once a battle or a direct attack has resolved (damage applied) and it is still on the field, whatever the outcome; not after a `targeted` self-destruct (no battle), not on a tie or a loss (it is gone). Returning is not a destroy; bonuses and counters are lost; the card counts toward the hand limit (it may pass 5; the End-phase discard handles it). Keyword **Thu hồi** named by the owner (2026-11-26).
      Closed 2026-11-26 with `EFX-012` (same spec and plan). Shipped: card data `recall: true`, `recall` at the end of `resolveAttack` (after Tiêu diệt and `after_attack`), event `return` (public), keyword `recall` Thu hồi; the UI flies the card from its slot to the hand and keeps it hidden there until it lands. Shadow Assassin: `recall: true`.

- [x] `EFX-018` **Elite Swordsman (6/4, epic, Thiện) has no effect; the owner chose two, to make up for its lower ATK than Dark Knight's.**
      Raised 2026-11-25 by the owner. Nothing built; read from the code, not measured. Needs `EFX-017` (two effects, built 2026-11-25), `EFX-009` (keyword) and the private choice of `EFX-008`/`EFX-010` (both built 2026-11-25).
      - **Bị phá: Triệu hồi đặc biệt 1 Squire from hand, graveyard or deck.** Like Dragon Egg, plus a **new zone: the owner's graveyard** (`summon_card` takes `hand`/`deck` only today; the graveyard is public, so that source needs no privacy, but hand vs deck does). Several Squires: the first match per zone, as `summon_card` does. A deck take reshuffles.
      - **Trên sân: +1 ATK to the owner's other monsters** (own field only, the Elite itself excluded, tokens included: confirmed by the owner 2026-11-25). ⚠️ `on_field` (`EFX-007`) can raise only the unit's own ATK; an aura **given to other units** is new: the engine must sum, for each unit, the bonuses granted by every aura source on its field (two Elites give +2), and the views must show it (`atk_aura` today means "this unit's own aura"). Decide whether one `atk_aura` field carries the sum from all sources.
      → `internal/engine/effects.go` (`atkAura`, `SummonCard` zones), `data/cards/effects/dragon_egg.lua` (pattern).
      Closed 2026-11-25 with `EFX-019` (spec `docs/superpowers/specs/2026-11-25-elite-knight-design.md`, plan `docs/superpowers/plans/2026-11-25-elite-knight.md`). Shipped: `summon_card` / `has_card` accept `"grave"` (oldest match, no shuffle, `from: "grave"`, `dropGraveMark`); `on_field` may return `{self, others}` (aura to other own units, tokens receive); `elite_swordsman.lua`.

- [x] `EFX-019` **Dark Knight (8/4, epic, Ác) has no effect; the owner chose two.**
      Raised 2026-11-25 by the owner: "khi đánh quái đối phương -2 ATK/-2 DEF; mỗi lượt, tiêu 2 máu để đánh thêm 1 lần nữa". Nothing built; read from the code, not measured. Needs `EFX-017` (two effects, built 2026-11-25).
      - **When it attacks a monster, that monster gets −2 ATK / −2 DEF for that battle only.** **Owner decision (2026-11-25):** the reduction applies only while the ATK/DEF difference of the battle is computed, then the target is back to its printed stats. Example: a 6/4 target attacked by the Knight fights as 4/2; after the damage is computed it is 6/4 again (if it survives). Stats floor at 0. Not on a direct attack; if the target self-destructs on `targeted`, there is no battle and nothing changes. It is a battle-time modifier, not a stored debuff: no new `Unit` field, no event needed beyond the battle (the log line should say the target fought at −2/−2). ⚠️ It must combine with the target's own `ATKBonus` / `atk_aura` (subtract from the effective value) and with the Knight's own aura if any.
      - **Mỗi lượt: pay 2 HP to attack one more time.** **Owner decision (2026-11-25): the HP is paid first**, as an activation in Main 1 (or Main 2, where it is useless) before the attack it buys; it grants this Knight one extra attack in this turn's Battle (an "extra attacks left" count on the unit, cleared at turn end; `Unit.Attacked` alone cannot express two attacks). The payment follows Trả máu: legal only while HP > 2, never ends the game, emits a `cost` event. Once per turn (`Unit.Activated`).
      → `internal/engine/battle.go`, `internal/engine/actions.go` (attack legality, activation phases), `internal/engine/types.go` (`Unit`).
      Closed 2026-11-25 with `EFX-018` (spec and plan as above). Shipped: keyword `attack` "Khi tấn công" with the read-only `on_attack` hook (`{target_atk, target_def}`, battle-only, floor 0, `mod` on the `attack` event); `Unit.ExtraAttacks`, `ctx.pay_hp`, `ctx.grant_extra_attack`, `ctx.owner_hp`; Lua API v7; `dark_knight.lua`.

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

- [x] `SRV-004` **`WaitForTurn` no longer answers `still_waiting` when the state changed as its timer fired.**
      Raised 2026-11-19 in the Task 7 review: when `m.changed` and the 45 s timer were both ready, `select` could take the timer, which returned `still_waiting` without looking at the game, although it was the agent's turn (or the game was over). Harmless (the agent calls again), one extra tool call. Closed 2026-11-25: the timer branch only sets `timedOut` and goes back through the loop, which checks game over and `Actor()` first and returns `still_waiting` only when neither holds. Test: `TestWaitForTurnTimerRechecksState` uses the test hook `beforeWaitSelect` to make the human end the turn and let a 1 ms timer fire before the `select`, so both channels are ready; over 40 runs it failed on the first run before the fix (`still_waiting`) and passes after. `TestWaitForTurnTimeout` still gets `still_waiting` when nothing changes.
      → `internal/match/match.go` (`WaitForTurn`).

- [x] `SRV-005` **`TestNoLeakAcrossTools` now fails on a leaked hand card; before, it could not.**
      Raised 2026-11-22 in the EFX-001 final review: the fixture decks were named `<SECRET-%03d>` / `<AGENT-%03d>`, and the tool results go through `json.Marshal`, which escapes `<` and `>` to `\u003c` / `\u003e`, so `strings.Contains(txt, "<SECRET-001>")` could never match. Measured 2026-11-25: with `get_state` mutated to return the human seat's view (`m.View(1 - me)`), the old test still passed. Closed 2026-11-25: the fixture names are `SECRETx%03d` / `AGENTx%03d` (nothing to escape), and the test now checks a control: every card in the agent's own hand must appear in its `get_state` result, so the search is proven able to match (with the old `<AGENT-…>` names that control fails at once). With the same mutation the test now fails with `get_state leaks human hand card SECRETx003`. `TestNoLeakDuringSetup` was never affected (it searches the bare substring `SECRET`).
      → `internal/mcpserver/tools_test.go` (`setupRules`, `setupToss`, `TestNoLeakAcrossTools`).

- [x] `AGT-004` **Stopping the agent now kills `claude`'s whole process tree, and `Wait` no longer hangs on a stdout a grandchild still holds.**
      Raised 2026-11-19 in the Task 10 review: `Process.Kill` ended only the direct child, so a wrapper install (Windows `claude.cmd` -> `node.exe`, or any script wrapper) orphaned the real process, whose inherited stdout kept the pipe open; `cmd.Wait` never returned and `Stop` waited its full 10 s, then failed. Unmeasured at the time (no grandchild seen on the owner's machine). Closed 2026-11-25 with all three layers, owner's choice: (1) `cmd.WaitDelay` = 2 s on the agent (the chat already had it); (2) a new package `internal/proctree`: on unix the child gets its own process group (`Setpgid`) and Kill sends `SIGKILL` to the group; (3) on Windows the started child is assigned to a Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, Kill calls `TerminateJobObject`, and a failed job setup falls back to killing the child alone (logged). The launcher (Stop, Restart, Close, the review timeout) and the chat runner's timeout (`cmd.Cancel`) kill through it. Measured with a new `FAKECLAUDE_GRANDCHILD` mode (fakeclaude starts `sleep 30` sharing its stdout): `TestStopKillsGrandchildHoldingStdout` failed on the old launcher with `agent process did not exit after kill (after 10.0s)` and passes in 0.5 s now, grandchild gone; `TestKillEndsGrandchild` (`internal/proctree`) fails when `Setpgid` is turned off. ⚠️ The Windows path is compiled and vetted (`GOOS=windows go vet`) but never run: no Windows machine, and a grandchild created in the instant between `Start` and the job assignment is not covered.
      → `internal/proctree/`, `internal/agent/launcher.go`, `internal/chat/runner.go`.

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

- [x] `EFX-016` **Squire (3/2, common) evolves: Thiện → Elite Swordsman, Ác → Dark Knight.**
      Raised 2026-11-25 by the owner; closed 2026-11-25 with `EFX-011` (spec `docs/superpowers/specs/2026-11-25-counters-design.md`, plan `docs/superpowers/plans/2026-11-25-counters.md`). Squire lists `turn_end` (+1 Thiện counter when it did not attack, `ctx.attacked`), `kill` (+1 Ác counter) and `per_turn` (with 2 of either kind, sacrifice itself and Triệu hồi ĐB Elite Swordsman or Dark Knight from hand or deck; the activation is gated by `can_activate` and the choice is private). The two kinds coexist, each capped at 2. Guards: `TestSquire*` (`internal/effects/squire_test.go`).

- [x] `EFX-011` **Dragon Whelp (7/5, epic) grows toward a Legendary Dragon: Tiêu diệt adds a counter (max 2); with 2, sacrifice it to special-summon one.**
      Raised 2026-11-25 by the owner: "Mỗi lần tiêu diệt quái được cộng dồn 1 token (max 2). Hy sinh lá này với 2 token có thể triệu hồi Legendary Dragon từ tay hoặc deck." **Owner decision (2026-11-25): a counter** ("token" in the request was a slip; tokens are summoned monsters); the gain is passive (Tiêu diệt), the sacrifice is the activated effect.
      Closed 2026-11-25 (spec `docs/superpowers/specs/2026-11-25-counters-design.md`, plan `docs/superpowers/plans/2026-11-25-counters.md`). Shipped: per-unit counters (`Unit.Counters`, `engine.CounterKinds` Trưởng thành / Thiện / Ác, `engine.MaxCounters` 2, `counters` in the views, a `counter` event, lost when the unit leaves the field); the trigger `turn_end` "Cuối lượt" (End phase start, after both self-destruct passes, the current player's field in slot order, tokens skipped); Lua API v6 (`ctx.counter`, `ctx.add_counter`, `ctx.attacked`, `ctx.self_slot`, `ctx.sacrifice_self()`, hooks `on_turn_end` and `can_activate`); self-sacrifice through the shared `sacrificeUnit` path (Xuống mộ, no Bị phá). The Whelp lists `kill` and `per_turn` and Triệu hồi ĐB Legendary Dragon from hand or deck through a private choice. UI: `CounterPills` on the board and in the detail, a log line, keyword colour lime, a "Counter và Cuối lượt" section in the rules dialog and `docs/HowToPlay.md`. Guards: `TestWhelp*`, `internal/engine/{counters,turnend,selfsac}_test.go`, `internal/effects/counters_test.go`, `internal/mcpserver/counters_test.go`, `TestPromptCountersAndEvolutions`.

## Not done

- [ ] `EFX-002` **Only one card has an effect, and Spell/Trap card types do not exist.**
      Raised 2026-11-19 out of spec section 10. `EFX-001` shipped the first effect: Goblin Scout's "when destroyed: draw 1" (`on_destroyed`, `ctx.draw`).
      **Choices shipped 2026-11-22** (spec `docs/superpowers/specs/2026-11-22-slime-choice-effect-design.md`, plan `docs/superpowers/plans/2026-11-22-slime-choice-effect.md`): Slime's "when destroyed: may summon a Slime con token" runs through engine-owned pending decisions (`ctx.offer`, `choice_options`, `on_choice`, `ctx.free_slots`, `ctx.summon_token`; Lua API v2). While one is open only its decider acts (`choose:<id>`, `view.actor`), on either seat's turn; decisions are public. The human answers in a dialog that waits for the replay, the agent through `play`. Tokens vanish when destroyed.
      Token cards (data, art, frame) shipped 2026-11-22.
      Remaining: Spell/Trap card types, chains and response windows, costs, effects that target (the opponent's cards or a picked card), more triggers (summon, phase start/end, attack), and decision timeouts.
      **Split 2026-11-26 (owner):** Spell is now `RUL-011` (phase 1) and Trap is `RUL-012` (phase 2, with the response window). The faction (Phe) tag is `CRD-005`. The per-faction plans are `EFX-032` (Rồng), `EFX-033` (Goblin), `EFX-034` (Rừng) and `EFX-035` (Hiệp sĩ). This entry keeps only the leftovers: effects that target an opponent's card, more triggers, and decision timeouts.

      **Design note for Spell/Trap.** Reference: YGOPro's model (ocgcore embeds Lua; each card script registers Effect objects in `initial_effect` with type, trigger code such as `EVENT_DESTROYED`, condition, cost, target and operation, and the core runs a chain with forced/optional triggers and response windows). Today's model is simpler: one hook function per trigger (`on_destroyed(ctx)`), called directly, no chain. Moving to registered effect objects plus an engine-side chain queue is the expected path once effects need choices, responses or costs. Learn from the structure only; never copy YGOPro scripts or code.
      **Owner decision (2026-11-22): keep a fresh Lua state per effect call**, not one per match (YGOPro's way). Scripts stay stateless; any effect state that must last across calls (once-per-turn flags, counters) is stored by the engine and exposed through the host API. This keeps calls isolated (nothing leaks between them), replay from the seed exact and hidden information out of script memory.

- [ ] `RUL-002` **The rule set starts minimal and is to be extended gradually.**
      Raised 2026-11-19 out of spec section 10. Each added rule gets its own code when it is taken on.

- [ ] `EFX-020` **Three Bất tử / Thu hồi orderings are right in the code today but no test pins them.**
      Raised 2026-11-26 in the final review of `EFX-012`/`EFX-014`. Unmeasured beyond reading `internal/engine/battle.go`.
      - **A saved defender:** the attacker's `after_attack` self-destruct still runs.
      - **A recaller that self-destructs `after_attack`:** it does not return. `recall` checks the same `*Unit` is still in its slot.
      - **A battle (not a direct attack) that ends the game:** the recaller stays, because of the `g.over` guard. Only the direct-attack case is tested (`TestRecallNotAfterGameOver`).

      The Bất tử reset test calls `drawPhase()` directly instead of passing a real `end_turn`. That was a ruling: same code path.
      → `internal/engine/undying_test.go`, `internal/engine/recall_test.go`.

- [ ] `EFX-021` **A card Thu hồi returned goes to the end of its owner's hand, so the opponent knows its hand index and can follow it.**
      Raised 2026-11-26 in the final review of `EFX-014`. Read from the code, not measured.

      The card's identity is public anyway: it was on the field and the `return` event names it. After that it should be hidden like any hand card. Knowing its index lets the opponent tell whether a later summon or discard is that card. The spec only says "hidden like any hand card"; the owner has not decided whether a known index matters.

      If it does, the fix is to put the returned card at a random hand position with `g.rng` (deterministic, so a seed still replays) and change the UI's hidden-until-it-lands logic, which assumes the card is last.
      → `internal/engine/battle.go` (`recall`), `ui/src/utils/boardEffects.ts` (`drawDelays`, `handArrivals`).

- [ ] `EFX-022` **Elf Archer (3/1, common) has no effect.** **Owner chose A (2026-11-26):** "Khi tấn công: quái bị tấn công −3 DEF trong trận này."
      Raised 2026-11-26 by the owner, who asked for proposals and no code. The card came in with `CRD-003` with no effect. Nothing built; feasibility is read from the code, not measured. The card is fragile: DEF 1 dies to almost anything, so the effect should reward attacking.

      | option | text on the card | built with | cost |
      | --- | --- | --- | --- |
      | **A (proposed)** | Khi tấn công: quái bị tấn công −3 DEF trong trận này. | `on_attack` returns `{ target_def = -3 }`, the same as Dark Knight | Lua only. The value fits `MinAttackMod` (−9) |
      | B | Trên sân: +1 ATK cho mỗi quái "Elf" khác của bạn. | `on_field` + `count_own_field({ contains = "Elf", exclude_self = true })` | Lua only |
      | C | Tầm xa: khi quái này tấn công, nó không bị phá trong trận đó. | A new card-data rule, like `undying` | Engine + keyword. An owner decision |

      **Why A:**
      - It breaks defense walls like Dark Elf 2/5 and Stone Golem. Against Dark Elf in defense: 3 vs 5−3 = 2, so the Archer wins.
      - It stays weak against an attack-stance monster: −DEF does not help there, and DEF 1 still dies.
      - It costs one small Lua file.

      **B** fits only if the owner wants an "Elf" package with `EFX-023` option C.
      **C** is the strongest and needs engine work (the battle table, the UI). Too much for a common card.
      → `data/cards/effects/dark_knight.lua` (pattern for A), `data/cards/effects/goblin_king.lua` (pattern for B).

- [ ] `EFX-023` **Dark Elf (2/5, common) has no effect.** **Owner chose A (2026-11-26):** "Dưới mộ: trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ." Reviving it again by paying HP is allowed (owner, 2026-11-26).

      ⚠️ **Today "Dưới mộ, once per turn" is per graveyard *index*, not per card.**
      - `graveUsed[p][idx]` is set by `activate:grave:<idx>`; `dropGraveMark` drops the mark when that card leaves the graveyard.
      - The owner asked whether the 3 HP payment really limits it to once per turn. It does not.
        - **Spam 1: copies.** Every Dark Elf in the graveyard activates once: 3 copies = 3 times a turn, 9 HP.
        - **Spam 2: the sacrifice loop.** Revive it in Main 1, use it as the Hiến tế for the turn's normal summon (it returns to the graveyard at a new, unmarked index), then revive it again in Main 2. One extra loop per turn, because there is only one summon per turn.
      - The revived Dark Elf is in defense and cannot change stance that turn, so it cannot attack.
      - `pay_hp` refuses when HP ≤ the cost, so the payments can never kill the owner.
      - Lua keeps no state between calls (`EFX-001`), so a real limit needs the engine.

      **Owner decision (2026-11-26): allow paying HP repeatedly to revive it ("cho đốt máu để kéo lên").** The engine keeps today's per-index rule, so both spams are legal by design. HP is the only limit: each revival costs 3 HP and is refused at HP ≤ 3.

      Rejected alternatives, kept so they are not raised again:
      - Once per turn per card name (an engine change).
      - No sacrificing a revived Dark Elf.

      ⚠️ **Do not "fix" the copies spam or the sacrifice loop when building this:** the owner chose it. Pin it with a test (two revivals in one turn through a Hiến tế, two copies each revived once) so a later change to `graveUsed` does not remove it silently.
      Raised 2026-11-26 by the owner, who asked for proposals and no code. The card came in with `CRD-003` with no effect. Nothing built; feasibility is read from the code, not measured. It is a defensive body (DEF 5), so the effect should fit a wall with a dark theme.

      | option | text on the card | built with | cost |
      | --- | --- | --- | --- |
      | **A (proposed)** | Dưới mộ: trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ. | `from_graveyard` + `on_activate` (`ctx.pay_hp(3)`, `ctx.offer()`) + `on_choice` (`ctx.summon_card("grave", "dark_elf", slot, "defense")`) | Lua only. ⚠️ Verify the activated card itself can leave the graveyard through `summon_card` (`dropGraveMark`, `EFX-018`) |
      | B | Bị phá: đối phương mất 2 HP. | Needs a new `ctx.damage(player, n)` | Widens the Lua API: an owner decision under `EFX-001` |
      | C | Trên sân: các quái "Elf" khác của bạn +1 ATK. | `on_field` returning `{ others = 1 }`, filtered to Elf | ⚠️ Today `others` gives every other own unit the bonus, not only those named "Elf". A name filter needs a small engine or API change |

      **Why A:**
      - The wall comes back: you pay HP and get the 5-DEF body again, once per turn, in Main 1 or Main 2.
      - It gives graveyard play a dark-themed card, and it uses only APIs that already exist.
      - **Balance:** 3 HP for a 2/5 is a fair price. The cost caps how often it can repeat (HP 30).

      **B** is the simplest to read, but it widens the sandbox.
      **C** pairs with `EFX-022` option B for an "Elf" package.
      → `data/cards/effects/dark_knight.lua` (`pay_hp`), `data/cards/effects/elite_swordsman.lua` (`summon_card` from `"grave"`).

- [ ] `EFX-024` **No effect can restore HP: the Lua API has `pay_hp` but nothing that heals.**
      Raised 2026-11-26 by the owner, who wanted effects that heal at a cost (`EFX-025`, `EFX-026`). Read from the code: `internal/effects/sandbox.go` exposes no heal; the engine has `damage` and `PayHP` only.

      **Owner decision (2026-11-26):**
      - **HP is capped at 30.** That is `Ruleset.StartHP`; read the value from the Ruleset, never hard-code it.
      - Healing never goes above the cap, so it cannot drag a match on forever.

      **Wanted:**
      - `ctx.heal(n)`: heals the owner only; `n` is an integer 1-99. It returns the HP actually gained (0 at 30).
      - Event `heal`: player = owner, `amount` = HP gained, the card. The UI log line and a "+N" rise on the HP box, mirroring `damage`.
      - Which hooks may call it: at least `on_activate` and `on_choice`. It is a widening of the sandbox API: add it to the narrow-API list in `CLAUDE.md` with its guard tests.

      ⚠️ **It is not a damage that is negative.** Bất tử, `hp_zero` and game over must not see it.
      → `internal/effects/sandbox.go`, `internal/engine/effects.go` (`effectAPI`), `ui/src/utils/describeEvent.ts`, `ui/src/utils/boardEffects.ts`.

- [ ] `EFX-025` **Forest Guardian (3/4, rare) has no effect.** **Owner chose A (2026-11-26):** "Mỗi lượt: hiến tế lá này, hồi 4 HP."
      Raised 2026-11-26 by the owner, who asked for effects that heal at a cost. Nothing built.

      **How:**
      - The card is a `per_turn` monster. `on_activate` calls `ctx.sacrifice_self()` (it exists; Dragon Whelp uses it), then `ctx.heal(4)` from `EFX-024`.
      - The sacrifice sends the card to the graveyard like Hiến tế: a `sacrifice` event and Xuống mộ, no Bị phá.
      - It does not use the turn's summon. It is legal only in its owner's Main 1 / Main 2.

      **My proposal, not yet the owner's:** `can_activate` refuses at full HP (30), so the card is never thrown away for 0 HP. That needs the cap visible to the script, for example `ctx.max_hp()` beside `ctx.owner_hp()`.
      ⚠️ Check that `sacrifice_self` is allowed in `on_activate`. Dragon Whelp calls it from its own hook; read the guard in `internal/effects/sandbox.go`.
      → `data/cards/effects/dragon_whelp.lua` (pattern), `data/cards/effects/dark_knight.lua` (`can_activate`).

- [ ] `EFX-026` **Treant (3/7, rare) has no effect.** **Owner chose A (2026-11-26):** "Mỗi lượt: hiến tế 1 quái khác của bạn, hồi HP bằng DEF của quái đó."
      Raised 2026-11-26 by the owner, who asked for effects that heal at a cost. Nothing built.

      **How:**
      - The card is a `per_turn` monster. `on_activate` offers a decision: one option per other own monster (a token included, either stance), plus `Bỏ qua`.
      - `on_choice` sacrifices the chosen one, then calls `ctx.heal(<its DEF>)` from `EFX-024`.
      - `can_activate` is true only while at least one other own monster is on the field.

      **What is new:** `ctx.sacrifice(slot)`. It sacrifices one of the owner's **own** units, never the source itself and never an opponent's unit. It behaves exactly like a Hiến tế: a `sacrifice` event; the card goes to the graveyard and fires Xuống mộ; a token vanishes.
      - Its DEF is the printed `card.def`; no DEF bonus exists.
      - It is a widening of the sandbox API, which needs guard tests.

      ⚠️ **Bất tử does not stop it**, because it is a sacrifice (`EFX-012`): sacrificing a Phoenix Warrior heals 6.
      **Examples:** Treant sacrificing Stone Golem (DEF 6) heals 6; sacrificing a Slime con token heals that token's DEF.
      → `internal/effects/sandbox.go`, `internal/engine/effects.go`, `data/cards/effects/dragon_egg.lua` (decision pattern).

- [ ] `EFX-027` **Ancient Guardian (5/8, epic) has no cost and no effect.** **Owner chose A (2026-11-26):** Hiến tế 1, Khiêu khích, Bất tử (1).
      Raised 2026-11-26 by the owner. Nothing built.

      **Data only:** `cost: { sacrifice: 1 }`, `taunt: true`, `undying: 1` in `data/cards/basic.yaml`. Every rule already ships (`RUL-005`, `RUL-006`, `EFX-012`).
      ⚠️ **Shipped-card tests pin today's values and must move with the data:**
      - `TestShippedTaunt`: only `goblin_warrior` today.
      - `TestShippedUndyingRecall`: only `phoenix_warrior` today.
      - `TestShippedCardPrices`: Ancient Guardian is free today.

      **Balance note (owner, 2026-11-26):**
      - As written it out-defends the legendary Phoenix Warrior: one sacrifice cheaper, DEF 8 against 6, the same Bất tử, plus Khiêu khích.
      - The owner fixed this on Phoenix's side (`EFX-029`), not here.
      - Ship both together.

- [ ] `EFX-028` **Battle Mage (4/5, rare) has no effect.** **Owner chose A (2026-11-26):** "Mỗi lượt: gây 2 sát thương cho đối phương; lượt đó quái này không được tấn công."
      Raised 2026-11-26 by the owner. Nothing built.

      **Design intent:** a choice each turn.
      - A normal 4-ATK attack, which walls and Khiêu khích can stop.
      - Or a "spell": 2 damage that always reaches HP.

      **What is new (a widening of the sandbox API: guard tests and the narrow-API list in `CLAUDE.md`):**
      - **`ctx.damage(n)`:** damages the **opponent** only, `n` an integer 1-9. It goes through `g.damage`, so `damage` / `hp_zero` / game over work as in battle. It can win the game. Build it beside `ctx.heal` (`EFX-024`).
      - **A way to mark the source as having attacked this turn,** for example `ctx.end_attacks()` setting `Unit.Attacked`.
        - Activation is legal only while the Mage has **not** attacked this turn (`can_activate` reads `ctx.attacked()`, which exists).
        - Once it has activated, `legal` offers no attack for it.
        - ⚠️ Mind `ExtraAttacks` (`EFX-019`): marking it attacked must not leave extra attacks usable.

      → `data/cards/effects/dark_knight.lua` (`per_turn` pattern), `internal/effects/sandbox.go`, `internal/engine/effects.go`.

- [ ] `EFX-029` **Phoenix Warrior goes from Bất tử (1) to Bất tử (2).** Owner decision, 2026-11-26.
      Raised 2026-11-26 by the owner, as the balance answer to `EFX-027`.
      - Ancient Guardian (epic, Hiến tế 1) with Khiêu khích + Bất tử (1) would out-defend the legendary Phoenix (Hiến tế 2, Bất tử (1)).
      - With two saves per turn, Phoenix becomes the hardest card in the game to kill, and Guardian stays the cheap wall.

      **Data only:** `undying: 2`. Update `TestShippedUndyingRecall`, which pins 1, and the `EFX-012` description in `CLAUDE.md` ("Phoenix Warrior: Hiến tế 2 + `undying: 1`").
      Ship with `EFX-027`.

- [ ] `EFX-030` **Wolf Pup (2/2, common) has no effect.** **Owner chose B, as Bị phá (2026-11-26):** "Bị phá: Triệu hồi ĐB 1 Wolf Pup khác từ deck."
      Raised 2026-11-26 by the owner. Nothing built.

      **How (existing API only):**
      - Trigger `destroyed`. `on_destroyed` calls `ctx.offer()` when `ctx.has_card("deck", "wolf_pup")` and a slot is free; the dead pup's slot counts as free.
      - `choice_options` lists stance × free slot, plus `Bỏ qua`.
      - `on_choice` calls `ctx.summon_card("deck", "wolf_pup", slot, stance)`.
      - The pattern is `data/cards/effects/dragon_egg.lua`. A deck take reshuffles the deck and logs `shuffle`.

      **The owner first chose "Xuống mộ", then switched to Bị phá (2026-11-26).** Xuống mộ also fires on an End-phase discard and on a Hiến tế sacrifice, which would have made the pup a self-replacing free sacrifice. Bị phá fires only when it is destroyed on the field: in battle, by self-destruct or by an effect. Sacrifice and discard do not trigger it.
      Chains are bounded: a deck holds at most 3 copies (`cards.MaxCopies`).
      ⚠️ **Option leak:** like Dragon Egg (`EFX-006`), whether the decision opens tells the opponent if a Wolf Pup is still in the deck. Accept it, or make the decision private as `EFX-010` did.

- [ ] `EFX-031` **Stone Golem (2/6, rare) has no effect.** **Owner chose A (2026-11-26):** "Bị phá: Triệu hồi ĐB 2 token "Đá vụn" 0/2 ở thế Phòng thủ (nếu còn ô trống)."
      Raised 2026-11-26 by the owner. Nothing built.

      **How:**
      - Trigger `destroyed`. `on_destroyed` calls `ctx.summon_token(ctx.owner, slot, "defense", { id = "rubble_token" })` for up to 2 of `ctx.free_slots(ctx.owner)`, lowest first.
      - It is **compulsory, with no decision**, because the text names the stance.
      - The Golem's own slot is already empty when Bị phá runs, so it counts as free.
      - **Token data:** `rubble_token`, name "Đá vụn", 0/2, `printings` with `normal` first, declared in the card file's `tokens:` list. The art needs its prompt record in `data/cards/art/rubble_token.md`.

      ⚠️ **Check that `summon_token` is allowed in `on_destroyed` itself;** Slime calls it from `on_choice`. If it is not, use offer → choice with a single "summon" option.
      **Notes:**
      - The tokens are free Hiến tế fodder (Treant `EFX-026` heals 2 per Đá vụn).
      - Tokens vanish when destroyed and never fire effects.
      → `data/cards/effects/slime.lua` (token pattern), `data/cards/basic.yaml` (`tokens:`).

- [ ] `CRD-005` **Cards have no faction (Phe), so a deck theme exists only through name matching ("Goblin" in the name).**
      Raised 2026-11-26 by the owner, after counting how many distinct decks the pool allows. The owner first called a deck theme an **archetype** (the Yu-Gi-Oh! term), then named it **Phe** (see below).
      **Series theme (owner, 2026-11-26):** the first series, `BAS` (the owner's "bas1"; `series: { code: BAS, name: Cơ bản }` in `data/cards/basic.yaml`), is set in a **Fantasy World**. Every faction, new card and spell in it must fit that world.
      Every card in the pool is classic high fantasy (goblins, dragons, elves, treants, knights, slime, golem, phoenix), so the theme fits as it stands.
      **Series name (owner, 2026-11-26):** the series' display name changes from "Cơ bản" to **"Thế giới Huyền ảo"**. Code `BAS` stays.
      - It is data only (`series.name` in `data/cards/basic.yaml`).
      - Check tests and UI copy that quote "Cơ bản" (catalog filter, card face, server cards tests).

      **Naming (owner, 2026-11-26): the concept is "Phe" (faction).** It is `faction` in code and data, never "archetype".
      - "Tộc" fits races only (Hiệp sĩ is a calling, not a race). "Phe" fits all four.
      - A card with no faction is **Đánh thuê** (mercenary).
      - It keeps the game's wording clear of Yu-Gi-Oh!'s.
      ⚠️ Only the idea of a deck theme was borrowed from Yu-Gi-Oh!; never copy that game's card names, texts or art (same rule as the YGOPro note in `EFX-002`).
      **Measured:**
      - The pool has 21 cards, not counting tokens.
      - A deck holds 30 cards with at most 3 copies of each, so it needs at least 10 distinct cards.
      - Each theme's core is 3-4 cards (9-12 copies), so the 4 themed decks would share about half their cards.

      **Wanted:**
      - A card-data field `faction` with ids `dragon`, `goblin`, `forest` and `knight`. Labels: Rồng, Goblin, Rừng, Hiệp sĩ.
      - It is served in `GET /api/cards` and the views, and shown on the card face and in the catalog filter.
      - Effects read it instead of name substrings: an `faction` key in `count_own_field`, `has_card` and `sacrifice_match` / presence. Today Rừng cannot be matched by name at all: Elf Archer, Dark Elf, Treant.

      **Membership (owner approved, 2026-11-26):**
      - Rồng: Dragon Egg, Dragon Whelp, Legendary Dragon.
      - Goblin: Goblin Scout, Goblin Warrior, Goblin Queen, Goblin King.
      - Rừng: Elf Archer, Dark Elf, Treant, Forest Guardian, Stone Golem, Wolf Pup.
      - Hiệp sĩ: Squire, Elite Swordsman, Dark Knight.
      - **No faction = mercenaries (Đánh thuê):** Slime, Shadow Assassin, Battle Mage, Ancient Guardian, Phoenix Warrior. They fit any deck.
        - The field is omitted for them. The UI may show "Đánh thuê".
        - A later faction may take some of them in (Slime was named as a possible future group).
      - **One faction per card (owner, 2026-11-26):** the field is a single value, never a list.
      → `internal/cards/cards.go`, `internal/effects/sandbox.go`, `ui/src/components/catalog`.

- [ ] `RUL-011` **There are no Spell cards (phase 1 of `EFX-002`'s Spell/Trap).**
      Raised 2026-11-26 by the owner: spells are how each faction gets thicker without more monsters. Nothing built.

      **Shape (my proposal):**
      - A card-data `type: spell`, which has no ATK/DEF and never takes a field slot.
      - A legal action `cast:<hand>`, only in its owner's Main 1 / Main 2 while no decision is open. It uses no summon.
      - The script's hook runs at once (`on_cast`, which may `offer`). The card then goes to the graveyard, which fires nothing because it is a spell.
      - It may have a cost through the existing `cost:` keys (`hp`, `sacrifice`).
      - The views, MCP and UI show it as a hand card with a spell frame. The agent prompt explains it.

      **Why first:** no response window and no hidden zone, so it reuses today's hook, decision and hidden-hand machinery.
      **To decide in its design:**
      - The frame and colours.
      - Whether a spell can be cast in the opponent's turn (proposed: no; that is a trap's job).
      - Whether the hand limit counts spells (proposed: yes).
      → `internal/engine/actions.go`, `internal/cards/cards.go`, `internal/effects/sandbox.go`, `ui/src/components/card`.

- [ ] `RUL-012` **There are no Trap cards (phase 2 of `EFX-002`'s Spell/Trap).**
      Raised 2026-11-26 by the owner. Nothing built. **Build after `RUL-011`.**

      **What is new and hard:**
      - **A set zone:** traps are set face down, from the hand in your Main phases. The opponent sees only that a card is set. A new view field, with hidden information guarded like the hand.
      - **A response window:** when an event the trap names happens (an attack declared on you, a summon, a spell cast), the engine pauses and asks the trap's owner whether to fire it. This happens **in the opponent's turn**, so both the agent and the human must answer mid-turn.
        - The agent sits in `wait_for_my_turn`, so it needs a wake-up for the question.
        - The UI needs a prompt over the opponent's replay.
      - **A timeout** (the leftover from `EFX-002`), so a slow seat cannot freeze the match.

      Builds on the decision machinery (`EFX-002`, `view.actor`).
      ⚠️ **Chains (a response to a response) are out of scope for the first cut:** one trap per event, no counter-traps.
      → `internal/engine/decision.go`, `internal/mcpserver/tools.go` (`wait_for_my_turn`), `ui/src/pages/DuelPage.tsx`.

- [ ] `EFX-032` **Phe Rồng is thin: Dragon Egg → Dragon Whelp → Legendary Dragon, 3 cards (9 copies).**
      Raised 2026-11-26 by the owner, first among the four factions to grow (Rồng, Goblin, Rừng, Hiệp sĩ). Nothing built.
      **Its identity:** slow ramp. Hatch the Egg, grow the Whelp's counters, sacrifice it into Legendary Dragon.
      **Proposed spells (`RUL-011`):**
      - **Lửa ấp:** search a Dragon Egg from the deck to the hand.
      - **Hơi thở rồng:** +1 counter on a Dragon Whelp.
      - **Tổ rồng:** special-summon a Rồng monster from the graveyard; the HP cost is to be decided.
      **Gaps:** an early defensive body, and a second payoff besides Legendary Dragon.
      Needs `CRD-005` for "a Rồng monster".

- [ ] `EFX-033` **Phe Goblin: Scout, Warrior, Queen, King, 4 cards (12 copies).**
      Raised 2026-11-26 by the owner. Nothing built.
      **Its identity:** a wide board. Queen sacrifices Goblins, King's aura grows with the swarm, Warrior's Khiêu khích shields.
      **Proposed spells:**
      - **Hiệu triệu Goblin:** special-summon a Goblin from the deck.
      - **Tiệc Goblin:** every Goblin gets +1 ATK this turn.
      **Gaps:** a cheap 1-drop that makes 2 bodies, to feed Queen and King's aura.
      Needs `CRD-005`; today it works through "Goblin" in the name.

- [ ] `EFX-034` **Phe Rừng: Elf Archer, Dark Elf, Treant, Forest Guardian, Stone Golem, Wolf Pup (from `EFX-022`..`EFX-031`).**
      Raised 2026-11-26 by the owner. Nothing built.
      **Its identity:** sacrifice to heal and outlast. Tokens (Slime con, Đá vụn) and Wolf Pup feed Treant / Forest Guardian; Dark Elf revives itself.
      **Proposed spells:**
      - **Mưa rừng:** heal 4 HP.
      - **Rễ cây:** a Rừng monster gets +2 DEF until your next turn. A DEF bonus does not exist yet.
      **Gaps:** a finisher; today the faction heals but closes slowly.
      Needs `CRD-005` (Rừng cannot be matched by name) and `EFX-024` (heal).

- [ ] `EFX-035` **Phe Hiệp sĩ: Squire → Elite Swordsman (Thiện) / Dark Knight (Ác), 3 cards (9 copies).**
      Raised 2026-11-26 by the owner. Nothing built.
      **Its identity:** grow a Squire's Thiện/Ác counters and evolve it.
      **Proposed spells:**
      - **Lời thề:** +1 Thiện or Ác counter on a Squire.
      - **Hiệp sĩ đoàn:** search a Squire from the deck.
      **Gaps:** more Squire-like starters, and a reason to mix Thiện and Ác.
      Needs `CRD-005`.

- [ ] `CRD-004` **`undying: -1` fails to load with "undying -1 out of range 1-9", but 0 is valid (it means no Bất tử).**
      Raised 2026-11-26 in the final review of `EFX-012`. Cosmetic: the value is refused correctly; only the message is misleading.
      Wanted: "out of range 0-9 (0 = none)", or "must be 1-9 when set".
      → `internal/cards/cards.go` (the `maxUndying` check), `TestUndyingParsed`.

- [ ] `WEB-017` **Draw and Thu hồi flights land on the newest hand copy of the card id, so two copies of one card arriving in the same step land on the same card.**
      Raised 2026-11-26 in the final review of `EFX-014`. Read from the code, not reproduced.
      Example: an `on_kill` draw brings a second Shadow Assassin, then the Assassin returns in the same step. Both flights land on the last copy, and the drawn card's own place gets no flight. Display only, and rare.
      Wanted: aim each flight at its hand index from `handArrivals` instead of searching by id.
      ⚠️ **The `drawDelays` comment is false.** It says draws and returns never share a step. They can: a kill draw, or a defender's Bị phá / Xuống mộ draw, comes before the `return` in the same `attack` step. The code is still right, because those draws always come before the return, matching the order cards are appended to the hand. Fix the comment with this item, and add a test where a kill draw and your own return share a step.
      → `ui/src/components/duel/EffectsLayer.tsx` (`place`), `ui/src/utils/boardEffects.ts` (`drawDelays`).

- [ ] `CRD-001` **No tool turns `cards.cdb` into the YAML card format.**
      Raised 2026-11-19 out of spec section 10. Cards are hand-written YAML until it exists.

- [ ] `RPL-001` **A finished match cannot be replayed.**
      Raised 2026-11-19 out of spec section 10. The input would be the per-match `log.jsonl`; determinism of the engine given the log is unverified.

- [ ] `AGT-002` **The `AGT-001` template fix is unmeasured.**
      Raised 2026-11-19. Baseline: 5 calls to the non-existent `mcp__cardfight__end_turn` in E2E 1 (8 turns). Re-run one real match and count; target 0.

- [ ] `AGT-005` **After game over `Restart` returns "game is over", so a post-game review that crashed cannot be re-run from the UI; that match's lessons are lost.**
      Raised 2026-11-19 (controller ruling R12, kept by R14 for the post-game case). Next match is unaffected.

- [ ] `AGT-006` **Spec §9 asks for a configurable per-turn agent timeout; only "unlimited" exists.**
      Raised 2026-11-19 in the final review. `wait_for_my_turn` already returns every 45s; the missing part is a limit on the agent's own thinking time.

- [ ] `AGT-007` **`claude.md.tmpl` states the rules as fixed text (HP 30, field 3, …) instead of rendering them from `engine.Ruleset`.**
      Raised 2026-11-19 in the final review. Correct today because `main` uses `DefaultRuleset`; diverges the moment a custom ruleset is wired.

- [ ] `WEB-004` **The agent panel shows `tool_result` text (up to 500 chars of `wait_for_my_turn` JSON) and the agent's reasoning, so the human can read the agent's hand.**
      Raised 2026-11-19 in the final review. A design question, not a bug: the spec wants the agent's thinking visible and its anti-goal covers leaks toward the agent only. Decide whether to redact the agent's hand from the panel.

- [ ] `COL-006` **Part B of the collection: currency is never earned, every pack costs 0, and there is no pity or duplicate rule.**
      Split from `COL-004` on 2026-11-25. **Open design questions** (unmeasured, nothing built): how currency is earned once packs stop being free; whether a torn pack whose open call failed has been paid for; pity/duplicate rules; whether the agent has a collection. Needs the per-account collection of `COL-004` first.
      → `internal/shop`, `internal/server/packs.go`.

- [ ] `WEB-013` **A WebSocket refused with 401 mid-match shows the duel's socket error instead of the login screen.**
      Raised 2026-11-25 in the final review of `ACC-001`. The browser cannot read a refused upgrade's status, so `DuelPage` just sees the socket fail (logged out in another tab, or the 30-day session expired). Wanted: on a WS failure call `getMe()` and, on `null` (401), drop to the login screen (the same path as the REST 401 handler in `ui/src/apis/http.ts`).
      → `ui/src/pages/DuelPage.tsx`, `ui/src/App.tsx`, `ui/src/apis/auth.ts`.

## Decided against — do not re-raise

- `AGT-003` **No startup check or fallback for `--append-system-prompt-file`. Refused 2026-11-25 by the owner.**
      Raised 2026-11-19 in Task 10. It works (Task 10 smoke run and E2E 1 in `docs/notes/claude-cli-spike.md`, and every match since), but a CLI upgrade could drop it. ~~silently~~ — corrected 2026-11-25: a dropped flag would most likely make the CLI refuse to start (`unknown option`), which the UI shows as `stopped` with the stderr, so the failure would be loud, not silent (inferred, not tried with a fake flag).
      **Re-checked 2026-11-25 on `claude` 2.1.332:** still no option line of its own, but the `--bare` description now names `--system-prompt[-file]` and `--append-system-prompt[-file]` among the ways to give context, so the `-file` form is acknowledged by the CLI's own help. Risk lowered; after a CLI upgrade, `claude --help | grep -n "append-system-prompt"` is the check. ⚠️ Fallback `--append-system-prompt <content>` hits the ~32K Windows command-line limit once lessons grow (lessons alone may reach 16 KiB). No startup check added (owner decision 2026-11-25, see below).
      → `internal/agent/workdir.go` (`BuildArgs`).
      **Why refused:** the flag works in every match so far, `claude` 2.1.332's own help names it (`--append-system-prompt[-file]` under `--bare`), and losing it would fail loudly (agent `stopped` with stderr), so a check or a fallback buys little; the fallback would also hit the ~32K Windows command-line limit.
      **Reopen as a new item (a new code, not this one) when:** a CLI upgrade makes the agent fail to start with an unknown-option error, or `claude --help | grep -n "append-system-prompt"` no longer finds the `[-file]` form.
