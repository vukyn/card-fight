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
| `EFX-036` | open | Effect-API gaps left from `EFX-002`: targeting a picked or opposing card, summon / phase-start triggers, decision timeouts |
| `EFX-002` | done | Umbrella for more effects and Spell/Trap, closed 2026-11-26: split into `RUL-011`, `RUL-012`, `CRD-005`, `EFX-032`..`EFX-035`, `EFX-036` |
| `RUL-001` | done | Enforce the 5-card hand limit |
| `RUL-002` | done | Umbrella "grow the rule set", closed 2026-11-26: every rule got its own code (`RUL-003`..`RUL-012`) |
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

Every finished item keeps one line here; its full record (measurements, traps, rulings, the misreadings on the way) is in [`docs/decisions.md`](docs/decisions.md) under the same code.

- [x] `EFX-002` **Closed 2026-11-26 as an umbrella: the effect work it tracked is split into its own codes.** ~~Only one card has an effect, and Spell/Trap card types do not exist.~~ By the close, ten cards carried a script.
- [x] `RUL-002` **Closed 2026-11-26 as an umbrella: each rule got its own code when taken on.** ~~The rule set starts minimal and is to be extended gradually.~~
- [x] `EFX-012` **Phoenix Warrior (7/6, legendary) had no cost and no effect; the owner wanted "Hiến tế 1. Mỗi lượt, không thể bị phá huỷ 1 lần."**
- [x] `EFX-014` **Shadow Assassin (5/2, common) had no effect; the owner wanted "sau khi tấn công, thu hồi lên tay".**
- [x] `EFX-018` **Elite Swordsman (6/4, epic, Thiện) has no effect; the owner chose two, to make up for its lower ATK than Dark Knight's.**
- [x] `EFX-019` **Dark Knight (8/4, epic, Ác) has no effect; the owner chose two.**
- [x] `WEB-001` **The UI is now React (`ui/`), embedded in the binary via `internal/web`; the vanilla `web/` is gone.**
- [x] `WEB-003` **The browser UI has been played end to end in a real browser.**
- [x] `WEB-006` **Every card now has art: all 21 cards and `slime_token` declare `image:` on every printing.**
- [x] `CRD-002` **The YAML loader is strict: an unknown field (typo `atck: 5`) is a load error, and a card name must be 1-30 characters after trimming.**
- [x] `SRV-001` **A match replaced by a forced "Ván mới" now leaves the server map, and a closed match refuses plays and chat.**
- [x] `SRV-002` **A forced "Ván mới" stops the old agent outside the server lock, and a stop that times out no longer blocks the new match.**
- [x] `SRV-003` **`/mcp/{id}` now requires the match's own bearer token, which only that match's agent `.mcp.json` holds.**
- [x] `SRV-004` **`WaitForTurn` no longer answers `still_waiting` when the state changed as its timer fired.**
- [x] `SRV-005` **`TestNoLeakAcrossTools` now fails on a leaked hand card; before, it could not.**
- [x] `AGT-004` **Stopping the agent now kills `claude`'s whole process tree, and `Wait` no longer hangs on a stdout a grandchild still holds.**
- [x] `WEB-005` **The match id from `location.hash` reached the WS URL unescaped in the old `app.js`; the React UI builds it with `encodeURIComponent` (`ui/src/consts/endpoints.ts`).**
- [x] `RUL-001` **The 5-card hand limit is now enforced: in the End phase a hand above `Ruleset.MaxHand` (5) must `discard:<hand>` down to 5 before the turn passes.**
- [x] `WEB-002` **`match.Play` stamped the acting seat's `reason` on every event of one apply; it now stamps only the first (the action's own event).**
- [x] `AGT-001` **The agent tried `mcp__cardfight__end_turn`, which is not a tool; `internal/agent/claude.md.tmpl` now says outright that `end_turn` / `end_battle` / `summon:…` / `stance:…` / `attack:…` are `action_id`s, not tools, and to always call `play(action_id="end_turn", reason="…")`.**
- [x] `RUL-004` **A monster summoned this turn may now attack the same turn (turn 1 still has no battle).**
- [x] `WEB-008` **The game log now highlights card names, the two players and damage.**
- [x] `WEB-007` **The agent panel now shows a persistent model badge and has a basic / advanced view toggle.**
- [x] `WEB-009` **The board now animates hits, destroys and draws, and the player's own attacks get the replay arrow too.**
- [x] `WEB-012` **The UI now has a "Cách chơi" rules guide with illustrations, opened from the start screen and during a match.**
- [x] `WEB-011` **`V` is a keyboard view mode: the cursor can inspect every visible card (your hand, your field, Claude's field) on any turn.**
- [x] `WEB-010` **A summon now animates: the card flies from the hand to its field slot.**
- [x] `RUL-003` **Each field slot has a fixed id and the player picks the empty slot a summon goes to.**
- [x] `AGT-008` **The player can banter with Claude in a chat box beside the table, and the chat never reaches the agent that plays.**
- [x] `COL-001` **Cards have a series, a collector number, a rarity and per-card printings; the global `K` skin toggle is gone.**
- [x] `COL-003` **There is a card shop: one free pack per series, with published odds, opened with a keyboard-playable animation; nothing is kept.**
- [x] `COL-005` **There is a card catalog page: every card and token in one filterable grid, with the gaps (no art, no effect) flagged.**
- [x] `EFX-001` **Effects are Lua (gopher-lua) scripts; the first effect, Goblin Scout's "Khi bị phá: rút 1 lá.", is live.**
- [x] `EFX-007` **"Trên sân" (`on_field`) continuous effects; Goblin King: "+1 ATK cho mỗi "Goblin" trên field của bạn (ngoại trừ bản thân)."**
- [x] `EFX-006` **Dragon Egg hatches: "Bị phá: Triệu hồi Dragon Whelp từ tay hoặc deck."**
- [x] `EFX-005` **Activated effects are built: "Mỗi lượt" (a field monster) and "Dưới mộ" (a card in the graveyard) run when their owner chooses to activate them.**
- [x] `EFX-004` **Tiêu diệt (`kill`) is built and live: an attacking monster that destroys a defender and survives fires its effect; Legendary Dragon gains +1 ATK.**
- [x] `ACC-001` **There are accounts: register and log in, with every API and WebSocket gated by a session.**
- [x] `COL-004` **Opened cards are kept per account, packs have a price and the account a balance, and the catalog shows what you own (part A).**
- [x] `COL-002` **Each account builds named decks from the cards it owns and plays them; before, decks were two hand-written YAML files (`data/decks/aggro.yaml`, `balanced.yaml`).**
- [x] `EFX-013` **Goblin Warrior (3/3, common) has Khiêu khích.**
- [x] `EFX-015` **Elite Swordsman (6/4, epic) and Dark Knight (8/4, epic) cost Hiến tế 1.**
- [x] `CRD-003` **Bat Swarm, Shield Bearer and Iron Fortress are replaced by forest-themed monsters: Elf Archer, Dark Elf and Treant.**
- [x] `RUL-010` **A deck holds at most 3 copies of a card, and a limit list can lower a card to 2, 1 or ban it.**
- [x] `RUL-008` **Match opening is a real choice: a coin toss picks a winner who plays `order:first` or `order:second`; the opening hands are then dealt card by card, and every deck shuffle is animated.**
- [x] `RUL-007` **Hiện diện (presence) is built and live: a card whose cost has presence can be summoned only while a monster with the named text is on its owner's own field.**
- [x] `RUL-006` **Khiêu khích (taunt) is built and live: while a defender has a taunt monster on the field, only taunt monsters can be attack targets.**
- [x] `RUL-005` **Summon costs (Hiến tế, Trả máu) and self-destruct (Tự huỷ) are built and live.**
- [x] `EFX-003` **Effects carry a keyword trigger: Bị phá (`destroyed`) and Xuống mộ (`graveyard`), shown as chips with a hover explanation.**
- [x] `EFX-017` **A card can carry several effects: `effects: {script, list: [{trigger, text}, ...]}`, one script defining one hook per listed trigger.**
- [x] `EFX-009` **Summons made by an effect follow their own rules but had no name; now the keyword "Triệu hồi ĐB".**
- [x] `WEB-016` **On a detail card face, long rules text squeezed the art (Goblin King: two rules parts, the art visibly smaller).**
- [x] `WEB-015` **In the shop, Enter on a pack tile only picked the pack; opening it needed a Tab to `Mở gói`.**
- [x] `WEB-014` **The catalog detail panel opens a card's Lua script and art prompt record in a viewer dialog with copy buttons.**
- [x] `EFX-008` **Goblin Queen has no effect; the owner wants "Mỗi lượt: triệu hồi 1 Goblin từ tay", a summon that does not use the turn's normal summon.**
- [x] `EFX-010` **Dragon Egg's options tell the opponent whether the owner's hand and deck hold a Dragon Whelp; the owner wants that choice private.**
- [x] `RUL-009` **Hiến tế takes any own monsters; Goblin Queen's cost "Hiến tế (1 "Goblin")" needs it to take only monsters whose name matches.**
- [x] `EFX-016` **Squire (3/2, common) evolves: Thiện → Elite Swordsman, Ác → Dark Knight.**
- [x] `EFX-011` **Dragon Whelp (7/5, epic) grows toward a Legendary Dragon: Tiêu diệt adds a counter (max 2); with 2, sacrifice it to special-summon one.**

## Not done

- [ ] `EFX-036` **Effects cannot target a picked or opposing card, cannot trigger on a summon or at a phase start, and a pending decision never times out.**
      Raised 2026-11-26 when `EFX-002` was closed as an umbrella: these were the parts of its "Remaining" list that no other code covers (chains and the response window are `RUL-012`). Nothing built, nothing measured; each part gets its own code when it is taken on.
      - **Targeting:** today an effect acts on its owner's side or its own unit (`free_slots`, `summon_card`, `sacrifice_self`); nothing lets the decider pick an opponent's card.
      - **Triggers:** summon and phase start (`turn_end` and `attack` exist).
      - **Decision timeouts:** an open decision waits for its decider forever.
      → `internal/effects/sandbox.go`, `internal/engine/effects.go`; the design note in `EFX-002` (`docs/decisions.md`).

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
      | **A (chosen)** | Khi tấn công: quái bị tấn công −3 DEF trong trận này. | `on_attack` returns `{ target_def = -3 }`, the same as Dark Knight | Lua only. The value fits `MinAttackMod` (−9) |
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
      Raised 2026-11-26 by the owner, who asked for proposals and no code. The card came in with `CRD-003` with no effect. Nothing built; feasibility is read from the code, not measured. It is a defensive body (DEF 5), so the effect should fit a wall with a dark theme.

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

      | option | text on the card | built with | cost |
      | --- | --- | --- | --- |
      | **A (chosen)** | Dưới mộ: trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ. | `from_graveyard` + `on_activate` (`ctx.pay_hp(3)`, `ctx.offer()`) + `on_choice` (`ctx.summon_card("grave", "dark_elf", slot, "defense")`) | Lua only. ⚠️ Verify the activated card itself can leave the graveyard through `summon_card` (`dropGraveMark`, `EFX-018`) |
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
      - The card is a `per_turn` monster. `on_activate` calls `ctx.offer()` (a single "Hiến tế, hồi 4 HP" option plus `Bỏ qua`); `on_choice` calls `ctx.sacrifice_self()`, then `ctx.heal(4)` from `EFX-024`. Checked 2026-11-26: `sacrifice_self` is allowed **only in `on_choice`** (`internal/effects/sandbox.go`, "sacrifice_self is only allowed in on_choice"), which is why Dragon Whelp calls it from `on_choice` too.
      - The sacrifice sends the card to the graveyard like Hiến tế: a `sacrifice` event and Xuống mộ, no Bị phá.
      - It does not use the turn's summon. It is legal only in its owner's Main 1 / Main 2.

      **My proposal, not yet the owner's:** `can_activate` refuses at full HP (30), so the card is never thrown away for 0 HP. That needs the cap visible to the script, for example `ctx.max_hp()` beside `ctx.owner_hp()`.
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

      **Checked 2026-11-26:** `summon_token` is allowed in `on_destroyed` itself; only `can_activate` and `on_attack` refuse it (`internal/effects/sandbox.go`). No decision is needed.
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
