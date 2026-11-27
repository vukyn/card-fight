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
| `EFX-020` | done | Bất tử / Thu hồi orderings that are right in code but pinned by no test |
| `EFX-021` | done | A card Thu hồi returned sits at a known hand index, so the opponent can track it afterwards (owner decision) |
| `EFX-022` | done | Elf Archer: Khi tấn công, the attacked monster fights at −3 DEF (that battle only) |
| `EFX-023` | done | Dark Elf: Dưới mộ, pay 3 HP to special-summon itself in defense through the new `ctx.summon_self` (Lua API v9) |
| `EFX-024` | done | Healing: `ctx.heal(n)` and `ctx.max_hp()`, a `heal` event, HP capped at `Ruleset.StartHP` (30) |
| `EFX-025` | done | Forest Guardian: Mỗi lượt, sacrifice itself to heal 4 HP, gated at less than full HP |
| `EFX-026` | done | Treant: Mỗi lượt, sacrifice another own unit to heal its printed DEF, through the new `ctx.sacrifice(slot)` and `ctx.own_field()` (Lua API v10) |
| `EFX-027` | done | Ancient Guardian: Hiến tế 1, Khiêu khích, Bất tử (1) (owner chose A; data only) |
| `EFX-028` | done | Battle Mage: Mỗi lượt, 2 damage to the opponent and it cannot attack that turn, through the new `ctx.damage(n)` and `ctx.end_attacks()` (Lua API v11) |
| `EFX-029` | done | Phoenix Warrior goes to Bất tử (2), so the legendary stays above Ancient Guardian (data only) |
| `EFX-030` | done | Wolf Pup: Bị phá, special-summon another Wolf Pup from the deck in one private step (Lua only) |
| `EFX-031` | done | Stone Golem: Bị phá, special-summon 2 "Đá vụn" 0/2 tokens in defense (Lua + token data; no token art yet) |
| `EFX-032` | open | Phe Rồng: 8 cards approved (Rồng mẹ, Thiên long nhân, Hoả long nhân; Giáp vảy rồng, Tim rồng, Thánh địa loài rồng, Long mộ; trap Lời thề cổ xưa) |
| `EFX-033` | open | Phe Goblin: 6 cards approved (Baby Goblin, Goblin già làng; Làng goblin, Rìu Goblin, Hiệu triệu khẩn cấp; trap Bẫy goblin) |
| `EFX-034` | open | Phe Rừng: 8 cards approved (Thần rừng, Tu sĩ rừng, Bụi gai; Mưa rừng, Rễ quấn, Mê cung rừng rậm, Hạt giống sự sống; trap Bẫy dây leo) |
| `EFX-035` | open | Phe Hiệp sĩ: 6 cards approved (Thị đồng, Kỵ binh, Thống Lĩnh Hiệp sĩ; Lễ phong tước, Khiên hiệp sĩ; trap Lời thách đấu) |
| `EFX-038` | open | Effects that target: let the decider pick an opponent's or a chosen card (nothing needs it yet) |
| `EFX-039` | open | More effect triggers: on summon and at phase start (nothing needs them yet) |
| `EFX-040` | open | Decision timeout: after 45 s an open decision of the human seat answers `Bỏ qua`; open question for decisions with no skip |
| `EFX-041` | done | An equip spell can be limited to one faction and grant Bất tử (`equip: {atk?, undying?, faction?}`), closed 2026-11-27; the Bất tử shield and detail read the effective value; no card uses it yet (Giáp vảy rồng and Rìu Goblin wait in `EFX-032` / the Goblin plan) |
| `EFX-042` | done | A spell's cast may `pay_hp` (in `on_cast`) and `add_counter(kind, slot)` on a chosen own unit, and a cast gate may read `own_field()` (Lua API v16), closed 2026-11-27; no card uses it yet (Tim rồng and Long mộ wait in `EFX-032`) |
| `EFX-043` | open | In-text term "Triệu hồi thường" (normal summon), the counterpart of "Triệu hồi ĐB" |
| `EFX-044` | open | An environment spell can carry a once-per-turn activated ability (`activate:env`) (Làng goblin) |
| `EFX-045` | open | A trigger on healing: a card reacts when its owner heals (Thần rừng) |
| `EFX-047` | open | An equip spell can grant a keyword: Khiêu khích (`taunt`) (Khiên hiệp sĩ) |
| `EFX-049` | open | A cast gate cannot read the owner's public graveyard (Long mộ needs a Phe Rồng monster there) |
| `EFX-048` | open | A trigger on an equip: it reacts when its equipped monster is destroyed (Hạt giống sự sống) |
| `EFX-046` | open | A "cannot attack" lock on monsters, per unit or for a whole side (Rễ quấn, Mê cung rừng rậm) |
| `EFX-002` | done | Umbrella for more effects and Spell/Trap, closed 2026-11-26: split into `RUL-011`, `RUL-012`, `CRD-005`, `EFX-032`..`EFX-035`, `EFX-036` |
| `EFX-036` | done | Umbrella for the effect-API gaps left from `EFX-002`, closed 2026-11-26: split into `EFX-038`, `EFX-039`, `EFX-040` |
| `EFX-037` | done | Lua calls are bounded by a 1,000,000-instruction budget (deterministic) with a 1 s wall-clock backstop, not a 50 ms deadline that starved machines missed |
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
| `AGT-007` | done | The agent prompt renders its rule numbers (deck, hand, field, spell slots, turn-1 rules) from the match's `Ruleset` |
| `CRD-002` | done | YAML loader rejects unknown fields (since COL-001) and card names outside 1-30 characters |
| `CRD-003` | done | Bat Swarm, Shield Bearer and Iron Fortress replaced by Elf Archer, Dark Elf and Treant (same numbers, stats, rarity) |
| `CRD-004` | done | The `undying` load error said "out of range 1-9" for a negative value, though 0 is valid; it now says "out of range 0-9 (0 = none)" |
| `CRD-005` | done | Cards carry one faction (Phe) (Rồng, Goblin, Rừng, Hiệp sĩ; a card may have none) that effects, the catalog and deck building read; series renamed "Thế giới Huyền ảo" |
| `SRV-001` | done | A force-replaced match leaves the server map and refuses plays and chat (`match.ErrClosed`) |
| `SRV-002` | done | A forced create stops the old agent outside the server lock; a stop error no longer blocks the new match |
| `SRV-003` | done | `/mcp/{id}` takes a per-match bearer token from the agent's `.mcp.json` |
| `SRV-004` | done | `WaitForTurn` re-checks game over / the actor after its timeout fires |
| `SRV-005` | done | `TestNoLeakAcrossTools` uses escape-free names and a control, and now catches a real leak |
| `WEB-004` | done | The agent panel no longer shows tool-result payloads (the agent's hand); the prompt asks the agent not to name unplayed cards |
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
| `WEB-013` | done | A dropped match socket checks the session; a 401 drops to the login screen like a REST 401 |
| `WEB-012` | done | In-app "Cách chơi" rules guide with illustrations, from the start screen and during a match (`H`) |
| `WEB-014` | done | Catalog detail: read a card's Lua script and art prompt record in a viewer dialog with copy buttons (`S` / `P`) |
| `WEB-015` | done | Shop: Enter on a pack tile picks the pack and opens it at once |
| `WEB-016` | done | Detail card faces: the rules text box is capped and shrinks its font, so long rules no longer shrink the art |
| `WEB-017` | done | Draw and Thu hồi flights aim at the newest hand copy by card id; `drawDelays`' comment states a false invariant |
| `WEB-018` | done | Source viewer: Lua highlighted, prompt records rendered as Markdown, copy is a small icon |
| `COL-001` | done | Card series, per-series id, rarity and per-card printings |
| `COL-002` | done | Deck builder (`#decks`): named 30-card decks per account, built only from owned cards, played from the start screen (your seat only) |
| `COL-003` | done | Card shop (narrowed): free packs per series with published odds, opened with animations, nothing kept |
| `COL-004` | done | Part A of the collection: kept per account in SQLite, a wallet, priced packs (0 for now), ownership in the catalog |
| `COL-006` | open | Part B of the collection, rest: earning currency, pity and duplicate rules (prices split to `COL-007`) |
| `COL-007` | done | BAS pack costs 100 vàng; a new account starts with 1000 vàng (ten packs) |
| `ACC-001` | done | Accounts: register / login, SQLite via kuery, a session gate on every API and WebSocket |
| `COL-005` | done | Card catalog page (`#cards`): every card and token in a filterable grid, with the missing-art and missing-effect gaps flagged |
| `RUL-005` | done | Summon costs (Hiến tế, Trả máu) and self-destruct |
| `RUL-006` | done | Khiêu khích (taunt): only taunt monsters can be attacked while one is on the field |
| `RUL-007` | done | Hiện diện (presence): a card can be summoned only while a monster with the named text is on your own field |
| `RUL-010` | done | A deck holds at most 3 copies of a card (printings counted together); `data/limits.yaml` lowers a card to 2, 1 or bans it |
| `RUL-011` | done | Spell cards: instant, equip (+ATK on a monster) and environment (+ATK to the matching monsters on both fields) spells cast from the hand into a Phép/Bẫy row of 3 zones and one environment zone; Lục túi, Kiếm sắt, Rừng cổ thụ, Gió lốc |
| `RUL-012` | open | Trap cards (phase 2): set face down, fire on an event through a response window |
| `RUL-013` | open | Keyword Bay: the monster may attack the opponent's HP directly even while they have monsters (not past Khiêu khích) |
| `RUL-014` | open | A field effect can make a monster count as 2 sacrifices (Dragon Egg under Thánh địa loài rồng) |
| `RUL-015` | open | Continuous spells (Liên tục): stay on the field for a set number of turns, with a lasting effect and an upkeep (Mê cung rừng rậm) |
| `RUL-016` | open | A Hiến tế cost that requires specific named monsters, and a card that cannot be special-summoned (Thống Lĩnh Hiệp sĩ) |
| `RUL-009` | done | Hiến tế with a name filter: "Hiến tế (1 "Goblin")" sacrifices only monsters whose name matches (Goblin Queen's cost) |
| `RUL-008` | done | Match opening: coin toss, the winner chooses first or second, opening hands dealt card by card, deck shuffles animated |

## Done

What exists today, one paragraph per capability. The full record of every finished code (measurements, traps, rulings, the misreadings on the way) is in [`docs/decisions.md`](docs/decisions.md) under that code. A bug fix or a settled measurement gets no paragraph here: its index row is the summary and `docs/decisions.md` the record.

v2 shipped on branch `v2-agent-arena` (PR #1): rules engine with per-player hidden views, YAML cards/decks, match coordinator with `log.jsonl`, HTTP/WebSocket server with a plain HTML UI, MCP tools for the agent, a launcher that spawns one `claude` CLI session per match and streams it to the panel, and a post-game review that rewrites `agent/lessons.md`. Verified by `go test ./... -race` and one real match against Claude (E2E 1 in `docs/notes/claude-cli-spike.md`). The capabilities themselves predate the code scheme and carry no codes.

**The table and its keyboard.** The UI is React + Chakra in `ui/`, embedded in the binary, and a match is fully playable without a mouse; `V` inspects every visible card on any turn (`WEB-001`, `WEB-011`). Fields are fixed slots and the player picks the empty slot a summon goes to (`RUL-003`). Summons, hits, destroys and draws animate, the player's own attacks get the replay arrow, and the game log highlights card names, players and damage (`WEB-008`, `WEB-009`, `WEB-010`). The agent panel shows a model badge and a basic / advanced view, and never the payload of the agent's tool results, which hold its hand (`WEB-007`, `WEB-004`); a "Cách chơi" rules guide opens from the start screen and in a match (`WEB-012`). A chat box lets the player banter with a separate, sandboxed Claude that never reaches the agent that plays (`AGT-008`). Played end to end in a real browser (`WEB-003`).

**The turn and its rules.** A turn runs `draw → main1 → battle → main2 → end`, with the 5-card hand limit enforced by an End-phase discard (`RUL-001`); a monster may attack the turn it is summoned, except on turn 1 (`RUL-004`). A match opens with a coin toss whose winner chooses to go first or second, then a dealt opening hand (`RUL-008`). Summons can cost Hiến tế (sacrifice), optionally only of monsters with a given name or faction, or Trả máu (HP), and cards can self-destruct on set conditions (`RUL-005`, `RUL-009`). Khiêu khích forces attacks onto taunt monsters (`RUL-006`); Hiện diện makes a summon legal only beside a named monster or one of a faction (`RUL-007`, `CRD-005`). A deck holds at most 3 copies of a card, and `data/limits.yaml` can lower a card to 2, 1 or ban it (`RUL-010`).

**Card effects.** Effects are Lua scripts run in a sandbox, fresh state per call, behind a narrow API (`EFX-001`). A card lists any number of effects, each under a keyword trigger shown as a coloured term with a hover explanation (`EFX-003`, `EFX-017`): Bị phá, Xuống mộ, Tiêu diệt (`EFX-004`), Mỗi lượt and Dưới mộ, activated by their owner (`EFX-005`), Trên sân continuous ATK auras (`EFX-007`), Cuối lượt with counters on a unit (`EFX-011`) and Khi tấn công battle modifiers with extra attacks (`EFX-019`). Effects can offer their owner a decision, kept private when its options would reveal a hand or deck (`EFX-010`), and summon by effect under the "Triệu hồi ĐB" rules (`EFX-009`). Bất tử (survive battle destruction N times a turn) and Thu hồi (return to hand after attacking) are card-data rules (`EFX-012`, `EFX-014`). Effects can heal their owner up to the starting HP, with a `heal` event, a log line and a "+N" over the HP box (`EFX-024`). A Thu hồi card goes back into a random position of its owner's hand, and only the owner's own `return` event says which (`hand_idx`); every own-hand flight lands on its real hand index, so two copies of one card in a step no longer share a flight (`EFX-021`, `WEB-017`). Three Bất tử / Thu hồi orderings and the turn-start reset through real `end_turn`s are pinned by tests (`EFX-020`).

**The card pool.** Twenty-five cards in one series, twenty-one monsters and four Lá Phép (see **Spell cards**), each with art for every printing it has (`WEB-006`; the Đá vụn token has none yet). Seventeen monsters carry scripts: Goblin Scout draws when it reaches the graveyard and Slime may leave a Slime con token (`EFX-001`); Goblin King grows with every other Goblin (`EFX-007`) and needs Goblin Queen, who summons Goblins from the hand (`EFX-008`); Dragon Egg hatches into Dragon Whelp (`EFX-006`), which grows into a Legendary Dragon that gains ATK on each kill (`EFX-011`, `EFX-004`); Squire evolves into Elite Swordsman or Dark Knight by how it fights (`EFX-016`), and both carry their own effects and a Hiến tế 1 price (`EFX-018`, `EFX-019`, `EFX-015`). Elf Archer shrinks the DEF of the monster it attacks by 3 for that battle (`EFX-022`), and Dark Elf pays 3 HP to bring itself back from the graveyard in defense, one free slot at once, several by choice, through `ctx.summon_self` (`EFX-023`). Four more carry a card-data rule and no script: Goblin Warrior has Khiêu khích (`EFX-013`), Phoenix Warrior Bất tử (2) (`EFX-012`, `EFX-029`), Ancient Guardian Hiến tế 1 with Khiêu khích and Bất tử (1) (`EFX-027`) and Shadow Assassin Thu hồi (`EFX-014`). Elf Archer, Dark Elf and Treant came in as replacements for three earlier cards (`CRD-003`); Treant sacrifices another own unit to heal its printed DEF, and Forest Guardian sacrifices itself to heal 4 HP (`EFX-025`, `EFX-026`); both activate only below full HP. Battle Mage deals 2 damage to the opponent instead of attacking, through `ctx.damage` and `ctx.end_attacks` (`EFX-028`). Wolf Pup calls another pup from the deck when destroyed, in a private step, and Stone Golem leaves two Đá vụn 0/2 tokens in defense (`EFX-030`, `EFX-031`). The series is "Thế giới Huyền ảo"; most cards belong to one faction (Phe: Rồng, Goblin, Rừng, Hiệp sĩ), shown in the detail panels and filterable in the catalog and the deck builder, and effects can match by faction (`CRD-005`).

**Spell cards (Lá Phép).** A spell is cast from the hand in Main 1 / Main 2 (`cast:<hand>`), uses no summon and has no per-turn limit, and each side has a row of 3 Phép/Bẫy zones plus one environment zone. An instant spell runs a Lua `on_cast` and goes to the graveyard (Lục túi discards then draws 2; Gió lốc destroys any spell on the field through a public choice); an equip (Kiếm sắt, +2 ATK) sits in a zone tied to one of your monsters and goes to the graveyard when that monster leaves the field; an environment (Rừng cổ thụ, +1 ATK to Rừng monsters) takes the side's environment zone and replaces the old one. The bonuses are part of every ATK the engine reads. The UI draws the zones as strips, the equip is cast through a target step, and the agent prompt and `play` description cover it all (`RUL-011`).

**Accounts, collection and decks.** Players register and log in; every API and WebSocket is gated by a session, and a session lost mid-match (another tab logged out, the 30 days ran out) drops to the login screen (`ACC-001`, `WEB-013`). Cards have a series, a collector number, a rarity and per-card printings (`COL-001`). The shop opens packs with published odds in a keyboard-playable animation (`COL-003`); opened cards are kept per account against a balance; the BAS pack costs 100 vàng and a new account starts with 1000, ten packs for a first deck (`COL-004`, `COL-007`). The catalog shows every card and token, what the account owns, and each card's Lua script (highlighted) and art prompt (rendered Markdown) with a copy icon per code box (`COL-005`, `WEB-014`, `WEB-018`). Each account builds named decks from the cards it owns and plays them (`COL-002`).

## Not done

- [ ] `EFX-038` **Effects cannot target a picked or opposing card.**
      Split from `EFX-036` on 2026-11-26 (owner: split first, build each part only when taken on). Nothing built, nothing measured, and no card needs it yet.
      Today an effect acts on its owner's side or its own unit (`free_slots`, `summon_card`, `sacrifice_self`); nothing lets the decider pick an opponent's card.
      → `internal/effects/effects.go`, `internal/engine/effects.go`; the design note in `EFX-002` (`docs/decisions.md`).

- [ ] `EFX-039` **Effects cannot trigger on a summon or at a phase start.**
      Split from `EFX-036` on 2026-11-26. Nothing built, and no card needs it yet. `turn_end` and `attack` exist; summon and phase start do not.
      → `internal/effects/effects.go`, `internal/engine/effects.go`.

- [ ] `EFX-040` **A pending decision never times out.**
      Split from `EFX-036` on 2026-11-26. An open decision waits for its decider forever.
      **Owner decisions (2026-11-26):** after **45 s** an open decision auto-answers **`Bỏ qua`** (`skip`); it applies to the **human** seat only, since the agent has its own per-turn timeout (`AGT-006`).
      **Open question:** a decision with no `Bỏ qua` option (Dark Elf's slot step, the stance steps). Pick its first option, or never time it out? Needs an owner answer before it is built.
      → `internal/engine/effects.go`, `internal/match`, `ui/src/components/DecisionDialog`.

- [ ] `RUL-012` **There are no Trap cards (phase 2 of `EFX-002`'s Spell/Trap).**
      Raised 2026-11-26 by the owner. Nothing built. `RUL-011` shipped (the Phép/Bẫy row and the cast action exist).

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
      `CRD-005` shipped: `faction = "dragon"` matches a Rồng monster.

      **The card list (owner, 2026-11-27).**
      - The owner named eight cards. I split them into 3 monsters, 4 spells and 1 trap and proposed each effect; the owner approved them all.
      - Stats and rarities are my proposal, sized against Egg 0/6, Whelp 7/5 and Legendary 9/7.
      - All are `faction: dragon`.
      - This replaces the earlier spell ideas (Lửa ấp, Hơi thở rồng, Tổ rồng).

      | card | type | stats / rarity | text | engine |
      | --- | --- | --- | --- | --- |
      | **Rồng mẹ** | monster | 6/7, epic, Hiến tế 1 | Mỗi lượt: Triệu hồi ĐB 1 Dragon Egg từ tay hoặc deck ở thế Phòng thủ. | shipped (2026-11-27) |
      | **Thiên long nhân** | monster | 3/3, rare, Hiện diện (Phe Rồng) | Bay. | needs `RUL-013` (Bay); the presence by faction exists |
      | **Hoả long nhân** | monster | 5/2, common | Tiêu diệt: gây 2 sát thương cho đối thủ. | shipped (2026-11-27) |
      | **Giáp vảy rồng** | spell, Trang bị | rare | Chỉ gắn cho quái Phe Rồng. Quái được gắn có Bất tử (1). | `EFX-041` shipped (faction limit + granted Bất tử); not yet added |
      | **Tim rồng** | spell, Tức thì | rare | Chọn 1 Dragon Whelp của bạn: +1 Trưởng thành. | `EFX-042` shipped (`add_counter(kind, slot)` in a cast choice; gate on `own_field()`); not yet added |
      | **Thánh địa loài rồng** | spell, Môi trường | epic | Quái Phe Rồng +1 ATK. Dragon Egg của bạn tính là 2 vật hiến tế. | the ATK is data only (like Rừng cổ thụ); the double sacrifice needs `RUL-014` |
      | **Long mộ** | spell, Tức thì | rare | Trả 3 HP: Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn. | `EFX-042` shipped (`pay_hp` in `on_cast`); gate needs `EFX-049`; `summon_card` from `"grave"` exists |
      | **Lời thề cổ xưa** | trap | rare | Khi quái Phe Rồng của bạn bị tấn công: quái tấn công −3 ATK trong trận đó. | needs `RUL-012` (traps); the −ATK reuses the `on_attack` modifier |

      **Thiên long nhân balance (owner, 2026-11-27).**
      - First proposed as 4/4 with no cost. The owner flagged it as too strong: 4 unblockable damage a turn from turn 2, 12 with three copies, double Battle Mage's 2 with no trade-off.
      - **Fixed at 3/3 with Hiện diện (Phe Rồng):** it is summoned only beside another Rồng, so it never plays outside the faction.
      - Rejected alternatives: 2/4 with no cost; 4/3 with Trả máu 4.

      **Thánh địa loài rồng also makes a Dragon Egg count as 2 sacrifices (owner, 2026-11-27).** That is a new Hiến tế rule: `RUL-014`.

      **Build order:**
      1. The ready cards first: Rồng mẹ and Hoả long nhân. Shipped 2026-11-27 (`EFX-032`).
      2. Then Tim rồng (`EFX-042` shipped), Long mộ (`EFX-042` shipped; gate needs `EFX-049`), `RUL-013` (Thiên long nhân), Giáp vảy rồng (`EFX-041` shipped) and `RUL-014` (Thánh địa loài rồng).
      3. Lời thề cổ xưa comes with `RUL-012`.

      Each new card needs art and its prompt record (`data/cards/art/<id>.md`).

- [ ] `RUL-013` **No monster can attack past the opponent's field: there is no "Bay" (flying) keyword.**
      Raised 2026-11-27 for Thiên long nhân (`EFX-032`). Nothing built.

      **Wanted:**
      - A card-data rule `flying: true` (cards only), engine-owned like `taunt` and `undying`.
      - A live keyword `flying`, label **Bay**, with its own colour token.
      - A Bay monster may pick `attack:<slot>:direct` even while the opponent has monsters.
      - ⚠️ **Not past Khiêu khích:** while the defender has a taunt monster, Bay may attack only taunt monsters, the same as any attacker (`RUL-006`). Write that rule down in the design; it is the cap that keeps Bay from being an unblockable win condition.

      **Balance (owner, 2026-11-27):** the only Bay card is Thiên long nhân, 3/3 with Hiện diện (Phe Rồng). See `EFX-032` for why not 4/4 free.
      → `internal/engine/actions.go` (attack listing), `internal/cards/keywords.go`, the agent prompt, `docs/HowToPlay.md` + `HowToPlayDialog`.

- [ ] `RUL-014` **Every sacrificed monster counts as exactly 1 toward a Hiến tế cost; nothing can make one count as 2.**
      Raised 2026-11-27 for Thánh địa loài rồng (`EFX-032`): while it is your environment, **a Dragon Egg of yours counts as 2 sacrifices** (owner decision 2026-11-27).

      **Wanted:**
      - The sacrifice-set listing (`summon:<hand>:<slot>:<stance>:<s1>,<s2>`, `RUL-005`) weighs each unit: weight 2 for an own `dragon_egg` while your env holds `ancient_dragon_sanctuary` (or whatever id the card takes), 1 otherwise.
      - A set is legal when its total weight ≥ the cost.
      - Legendary Dragon (Hiến tế 2) can then be summoned by sacrificing one Egg.

      **To decide in the design:**
      - **Over-pay:** may a weight-2 Egg pay a Hiến tế 1 alone? Proposed: yes; the extra point is lost.
      - **Minimal sets:** keep the listing to sets with no spare unit, so it does not grow.
      - **`sacrifice_match` (`RUL-009`):** an Egg still counts only if it matches the filter.
      - **UI sacrifice step:** it counts weight, not units ("chọn đủ 2" may mean one Egg).

      **Data shape:** a field on the environment, for example `environment: { sacrifice_weight: { id: dragon_egg, weight: 2 } }`. Engine-owned, no script.
      → `internal/engine/actions.go` (sacrifice sets), `internal/engine/field_spells.go`, the UI sacrifice step (`DuelTable`), the agent prompt.

- [ ] `EFX-043` **Card text has no term for a normal summon, so "Triệu hồi ĐB" has no named counterpart.**
      Raised 2026-11-27 by the owner, for Baby Goblin ("Khi được Triệu hồi thường") and Bẫy goblin ("Khi đối thủ Triệu hồi thường") (`EFX-033`).

      **Wanted:**
      - An in-text keyword like `special_summon` (`EFX-009`, `InText: true`): id `normal_summon`, label **Triệu hồi thường**, its own colour token.
      - Explain: summoning a monster from the hand with the turn's one summon (`summon:*`), paying its cost (Hiến tế, Trả máu, Hiện diện).
      - **Triệu hồi ĐB, a token appearing, and a summon by an effect are never Triệu hồi thường.**
      - `EffectText` colours it in bodies automatically, as it does Triệu hồi ĐB.
      - The rules guide and the agent prompt get it from `/api/keywords`.

      **Engine side:**
      - The `summon` event must tell a normal summon from an effect's. Today an effect summon carries `from` (`deck` / `grave`) only when it is not from the hand, so a hand take by an effect looks like a normal one.
      - Add an explicit marker, for example `Event.Detail = "normal"` on `summon:*`. `EFX-039`'s on-summon trigger and the summon window of `RUL-012` both read it.
      → `internal/cards/keywords.go`, `internal/engine/actions.go` (summon event).

- [ ] `EFX-044` **An environment spell cannot be activated: environments are passive data (`environment: { atk, faction }`).**
      Raised 2026-11-27 for Làng goblin (`EFX-033`): "Mỗi lượt, chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ."

      **Wanted:**
      - A legal action `activate:env`, once per turn, in the owner's Main 1 / Main 2, while no decision is open. Like `activate:field` (`EFX-005`): an optional `can_activate` gate, a per-turn mark reset at the owner's turn start.
      - The environment's script runs `on_activate` with `ctx.trigger` = `per_turn`, or a new id for an environment's ability.
      - Làng goblin offers the two branches as one decision. The summon branch reuses Goblin Queen's private hand step. The destroy branch sacrifices through `ctx.sacrifice` and picks the opponent's Phép/Bẫy as Gió lốc does.

      **To decide in the design:** the UI entry (a menu on the environment slot), and the agent's action list.
      → `internal/engine/actions.go`, `internal/engine/field_spells.go`, `ui/src/components/duel`.

- [ ] `EFX-033` **Phe Goblin: Scout, Warrior, Queen, King, 4 cards (12 copies).**
      Raised 2026-11-26 by the owner. Nothing built.
      **Its identity:** a wide board. Queen sacrifices Goblins, King's aura grows with the swarm, Warrior's Khiêu khích shields.
      `CRD-005` shipped: Goblin King and Queen already match `faction = "goblin"`.

      **The card list (owner, 2026-11-27).**
      - The owner named six cards and set their main lines. I proposed the rest; the owner approved after the changes below.
      - Stats and rarities are my proposal. All are `faction: goblin`.
      - This replaces the earlier spell ideas (Hiệu triệu Goblin, Tiệc Goblin).

      | card | type | stats / rarity | text | engine |
      | --- | --- | --- | --- | --- |
      | **Baby Goblin** | monster | 1/1, common | Khi được Triệu hồi thường: Triệu hồi ĐB 1 Baby Goblin khác từ tay hoặc deck. | needs `EFX-039` (an on-summon trigger) and `EFX-043` (the term) |
      | **Goblin già làng** | monster | 2/4, rare | Mỗi lượt: hiến tế 1 quái Phe Goblin khác của bạn, rút 1 lá. | shipped (2026-11-27) |
      | **Làng goblin** | spell, Môi trường | epic | Mỗi lượt, chọn 1: Triệu hồi ĐB 1 quái Phe Goblin (trừ King, Queen) từ tay; hoặc hiến tế 1 quái Phe Goblin của bạn, phá 1 lá Phép/Bẫy của đối thủ. | needs `EFX-044` (activating an environment); destroying a spell reuses Gió lốc |
      | **Rìu Goblin** | spell, Trang bị | common | Chỉ gắn cho quái Phe Goblin. +2 ATK. | `EFX-041` shipped (equip limited to a faction); not yet added |
      | **Hiệu triệu khẩn cấp** | spell, Tức thì | rare | Chỉ dùng khi bạn không có quái nào trên sân: Triệu hồi ĐB 2 quái Phe Goblin (trừ King, Queen) từ deck ở thế Phòng thủ. | nearly ready: `can_cast` gate + a multi-step decision; check two `summon_card` in one cast |
      | **Bẫy goblin** | trap | rare | Khi đối thủ Triệu hồi thường một quái: quái đó trở về tay. Nếu bạn có quái Phe Goblin trên sân, phá huỷ nó thay vì trả về tay. | needs `RUL-012` **plus a response window at summon** (the trap plan so far names attacks) and `EFX-043` |

      **Owner decisions (2026-11-27):**
      - **Baby Goblin does not chain.**
        - It fires only on a Triệu hồi thường. The sibling arrives by Triệu hồi ĐB, so it never calls a third.
        - Each Baby gives exactly 2 bodies.
        - A token "Goblin con" was proposed first and dropped (odd flavour and extra data/art), as was a chaining version (up to 3 Babies, filling the field).
      - **Bẫy goblin blocks any monster, with no ATK limit.**
        - It is tagged Phe Goblin, but **any deck may run it**: a faction never limits deck building.
        - Only a deck with a Phe Goblin monster on the field gets "destroyed" instead of "back to hand".
        - "The summon is still used up" is not written on the card: a Triệu hồi thường always uses it.
      - **Làng goblin:** one of its two abilities per turn, not each once. Its summon overlaps Goblin Queen's.

      **Build order:**
      1. Goblin già làng (ready). Shipped 2026-11-27 (`EFX-033`).
      2. Hiệu triệu khẩn cấp (nearly ready).
      3. Rìu Goblin (`EFX-041` shipped), `EFX-044` (Làng goblin), `EFX-039` + `EFX-043` (Baby Goblin).
      4. Bẫy goblin comes with `RUL-012`.

      Each new card needs art and its prompt record.

- [ ] `EFX-034` **Phe Rừng: Elf Archer, Dark Elf, Treant, Forest Guardian, Stone Golem, Wolf Pup (from `EFX-022`..`EFX-031`).**
      Raised 2026-11-26 by the owner. Nothing built.
      **Its identity:** sacrifice to heal and outlast. Tokens (Slime con, Đá vụn) and Wolf Pup feed Treant; Dark Elf revives itself.
      **The gap was a finisher:** the faction healed but closed slowly. Thần rừng below turns healing into damage.

      **The card list (owner, 2026-11-27).**
      - I proposed five cards and two reserves; the owner kept all seven and added Mê cung rừng rậm.
      - Stats and rarities are my proposal. All are `faction: forest`.
      - With today's 7 Rừng cards (Rừng cổ thụ included) the faction reaches 15.
      - This replaces the earlier spell ideas (Mưa rừng as written there, Rễ cây).

      | card | type | stats / rarity | text | engine |
      | --- | --- | --- | --- | --- |
      | **Thần rừng** | monster | 7/7, legendary, Hiến tế 2 | Trên sân: mỗi khi bạn hồi máu, đối thủ mất số HP bằng số HP bạn vừa hồi. | needs `EFX-045` (a trigger on heal) |
      | **Tu sĩ rừng** | monster | 2/3, common | Mỗi lượt: hồi 2 HP. | shipped (2026-11-27) |
      | **Bụi gai** | monster | 0/5, common | Bị phá: đối thủ mất 2 HP. | shipped (2026-11-27) |
      | **Mưa rừng** | spell, Tức thì | common | Hồi 4 HP. | shipped (2026-11-27) |
      | **Rễ quấn** | spell, Tức thì | rare | Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ. | needs `EFX-038` (target an opponent's card) and `EFX-046` (cannot attack) |
      | **Mê cung rừng rậm** | spell, **Liên tục** | epic | Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công. Mỗi End phase của bạn: mất 3 HP. **Giới hạn 1 bản mỗi deck.** | needs `RUL-015` (continuous spells) and `EFX-046`; the limit is `data/limits.yaml` |
      | **Hạt giống sự sống** | spell, Trang bị | rare | Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP. | `EFX-041` shipped (faction limit); needs `EFX-048` (a trigger on an equip) |
      | **Bẫy dây leo** | trap | rare | Khi quái đối thủ tấn công: huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ. | needs `RUL-012`, and changing an opponent's stance |

      **Owner decisions (2026-11-27):**
      - **Thần rừng deals damage equal to the HP healed, with no cap.**
        - Treant sacrificing Stone Golem (DEF 6) is then a 6-HP hit.
        - The owner accepts it and will nerf later if needed (a cap of 3 per heal was proposed and not taken).
        - A heal at full HP heals 0, so it deals 0: no loop.
      - **Mê cung rừng rậm is the stronger form of Rễ quấn:** a lock on every enemy attack.
        - **"3 lượt" counts the owner's own turns, the turn it is cast included.** Cast in turn T, it pays and ticks at the End of T, T+2 and T+4, then leaves. It locks the opponent's turns T+1 and T+3: two enemy turns.
        - **Upkeep 3 HP per own End phase** (9 HP over its life). **When it cannot be paid (HP ≤ 3), the card is destroyed** instead.
        - **At most 1 copy per deck** (`data/limits.yaml`: `<its id>: 1`).
        - Why: at 2 HP and not counting the cast turn it locked 3 enemy turns for 6 HP, which healing (Mưa rừng, Tu sĩ rừng) refunds almost at once while Thần rừng turns the heals into damage. The owner chose 3 HP and the copy limit together.
        - Only Gió lốc and Làng goblin's destroy branch can remove it early.

      **Build order:**
      1. Tu sĩ rừng, Bụi gai, Mưa rừng (ready). Shipped 2026-11-27 (`EFX-034`).
      2. `EFX-045` (Thần rừng).
      3. `EFX-046` + `EFX-038` (Rễ quấn).
      4. `RUL-015` (Mê cung rừng rậm).
      5. `EFX-048` (Hạt giống sự sống; `EFX-041` shipped).
      6. Bẫy dây leo comes with `RUL-012`.

      Each new card needs art and its prompt record.
      `CRD-005` shipped (`faction = "forest"`). `EFX-024` shipped (`ctx.heal`, `ctx.max_hp`). `EFX-022` (Elf Archer) and `EFX-023` (Dark Elf) shipped: the Rừng line had two scripted cards. `EFX-025` (Forest Guardian) and `EFX-026` (Treant) shipped: four scripted Rừng cards; Treant can now sacrifice tokens through `ctx.sacrifice(slot)`. `EFX-030` (Wolf Pup) and `EFX-031` (Stone Golem) shipped: all six Rừng cards are scripted.

- [ ] `EFX-045` **No card can react to healing: `ctx.heal` emits a `heal` event, but no trigger fires on it.**
      Raised 2026-11-27 for Thần rừng (`EFX-034`): "Trên sân: mỗi khi bạn hồi máu, đối thủ mất số HP bằng số HP bạn vừa hồi."

      **Wanted:**
      - A trigger (for example `heal`, label "Khi hồi máu") whose hook `on_heal(ctx, amount)` runs for each **own** field unit that lists it, after every heal of its owner with `amount > 0`.
      - It may call `ctx.damage` (the opponent).
      - A heal of 0 (full HP) fires nothing, so the effect never loops.

      **Owner decision (2026-11-27):** damage equal to the HP healed, no cap; nerf later if it proves too strong.
      ⚠️ Two Thần rừng add up, and the damage can end the game in the middle of a cast or activation: check the game-over guards.
      → `internal/engine/effects.go` (`Heal`), `internal/effects/sandbox.go`, `internal/cards/keywords.go`.

- [ ] `EFX-047` **An equip cannot grant a keyword: `equip: {atk?, undying?, faction?}` has no Khiêu khích.**
      Raised 2026-11-27 for Khiên hiệp sĩ (`EFX-035`): "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích."

      **Wanted:**
      - An equip may grant `taunt`, so the equipped monster counts as a taunt monster while the equip is on it and stops when the equip leaves.
      - The taunt attack-target rule and the keyword chip read the effective value, as the Bất tử shield does.
      → `internal/engine/field_spells.go` (the equip grants); extends `EFX-041` in `docs/decisions.md`.

- [ ] `EFX-048` **An equip cannot carry a trigger: nothing fires when the equipped monster is destroyed.**
      Raised 2026-11-27 for Hạt giống sự sống (`EFX-034`): "Khi quái được gắn bị phá: hồi 4 HP."

      **Wanted:**
      - An equip spell can run a hook when its equipped monster is destroyed (for example heal its owner 4 HP), before the equip goes to the graveyard.
      - It must not fire when the equip itself is removed with the monster still alive.
      → `internal/engine/field_spells.go` (equip lifecycle); extends `EFX-041` in `docs/decisions.md`.

- [ ] `EFX-049` **A cast gate cannot read the owner's graveyard: `has_card` and `hand_cards` work only in a private decision's hooks.**
      Raised 2026-11-27 out of `EFX-042`, for Long mộ ("Trả 3 HP: Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn") (`EFX-032`).
      Long mộ needs "a Phe Rồng monster in your graveyard" in its `can_cast` gate, so the spell is never cast for nothing. `can_cast` has no way to read the graveyard, though it is public.

      **Wanted:**
      - A read-only graveyard read allowed in `can_cast` (and, since it is public, safe in every hook).
      - ⚠️ **Owner decision needed on its shape:** a new call such as `ctx.grave_cards{ faction = ... }`, or widening `has_card("grave", ...)` / `hand_cards` beyond private decisions.
      → `internal/effects/sandbox.go` (the `has_card` guard), `internal/engine/effects.go`.

- [ ] `EFX-046` **Nothing can stop a monster from attacking: attack legality reads only stance, `Attacked` and `ExtraAttacks`.**
      Raised 2026-11-27 for Rễ quấn and Mê cung rừng rậm (`EFX-034`).

      **Wanted:**
      - **Per unit (Rễ quấn):** a mark "cannot attack until the end of its owner's next turn". It is set on an opponent's unit (needs `EFX-038` to pick it) and shown in the views. It leaves with the unit.
      - **Per side (Mê cung rừng rậm):** while a continuous spell (`RUL-015`) says so, no unit of the other side has an `attack:*` action.
      - Both work only through `LegalActions`: the UI and MCP read `legal` as always. The agent prompt explains the mark.
      → `internal/engine/actions.go` (attack listing), `internal/engine/types.go` (`Unit`), `internal/engine/view.go`.

- [ ] `RUL-015` **There are no continuous spells: a spell is instant, equip or environment.**
      Raised 2026-11-27 by the owner, who borrows Yu-Gi-Oh!'s "continuous" kind of spell (concept only; never copy its cards or texts). First card: **Mê cung rừng rậm** (`EFX-034`): "Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công. Mỗi End phase của bạn: mất 3 HP."

      **Wanted:**
      - A spell kind `continuous`, label **Liên tục**, that sits in a Phép/Bẫy slot like an equip but is attached to no unit.
      - **A lasting effect** read by the engine while it is on the field (here: the side lock of `EFX-046`).
      - **A lifetime in turns.** `continuous: { turns: 3 }` with a countdown shown in the views. It is removed (to the graveyard) when it reaches 0.
      - **An upkeep:** `continuous: { upkeep_hp: 3 }`, paid at the owner's End phase start.

      **Owner decisions (2026-11-27):**
      - **The owner's own turns count, the turn it is cast included.** At each own End phase: pay the upkeep, then tick down. At 0 it goes to the graveyard. Cast in turn T with `turns: 3`, it ends at the End of T+4.
      - **When the upkeep cannot be paid (HP ≤ cost), the card is destroyed** (to the graveyard), with no HP lost.
      - Upkeep 3 HP and a 1-copy limit for Mê cung (see `EFX-034`).

      **Still to decide in the design:** the frame, the countdown pill, and the agent prompt's description.

      Destroyable like any Phép/Bẫy (Gió lốc, Làng goblin's destroy branch).
      → `internal/engine/field_spells.go`, `internal/engine/phase.go` (End phase), `internal/cards/cards.go`, `ui/src/components/card`.

- [ ] `EFX-035` **Phe Hiệp sĩ: Squire → Elite Swordsman (Thiện) / Dark Knight (Ác), 3 cards (9 copies).**
      Raised 2026-11-26 by the owner. Nothing built.
      **Its identity:** grow a Squire's Thiện/Ác counters and evolve it.
      **The gaps were** more Squire-like starters, and a reason to mix Thiện and Ác. Thị đồng and Thống Lĩnh Hiệp sĩ below answer them.
      `CRD-005` shipped: `faction = "knight"` matches a Hiệp sĩ.

      **The card list (owner, 2026-11-27).**
      - The owner asked for about 9 cards in all: today's 3 plus 6. I proposed them and the owner approved.
      - Stats and rarities are my proposal. All are `faction: knight`.
      - This replaces the earlier spell ideas (Lời thề, Hiệp sĩ đoàn).
      - Kiếm sắt fits the theme but stays Đánh thuê (no faction).

      | card | type | stats / rarity | text | engine |
      | --- | --- | --- | --- | --- |
      | **Thị đồng** | monster | 2/2, common | Bị phá: Triệu hồi ĐB 1 Squire từ deck. | shipped (2026-11-27) |
      | **Kỵ binh** | monster | 5/3, rare | Khi tấn công: quái bị tấn công −3 DEF trong trận đó. | shipped (2026-11-27) |
      | **Thống Lĩnh Hiệp sĩ** | monster | 9/8, legendary | Chỉ Triệu hồi thường bằng cách hiến tế 1 Elite Swordsman và 1 Dark Knight. Khi tấn công: quái bị tấn công −2 ATK / −2 DEF. Trên sân: các quái khác của bạn +1 ATK. | needs `RUL-016` (a sacrifice of named cards); both effects exist (Dark Knight's `on_attack`, Elite's `on_field` `others`) |
      | **Lễ phong tước** | spell, Tức thì | common | Chọn 1 Squire của bạn: +1 counter Thiện hoặc Ác (bạn chọn). | `EFX-042` shipped (`add_counter(kind, slot)` in a cast choice); not yet added |
      | **Khiên hiệp sĩ** | spell, Trang bị | rare | Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích. | `EFX-041` shipped (faction limit + granted Bất tử); needs `EFX-047` (a granted `taunt`) |
      | **Lời thách đấu** | trap | rare | Khi đối thủ tấn công: bạn chọn 1 quái Phe Hiệp sĩ của mình làm mục tiêu mới của đòn đánh đó. | needs `RUL-012`, plus redirecting an attack |

      **Reserve, not in the 9:** **Lời tuyên chiến** (Tức thì): "Chọn 1 quái Phe Hiệp sĩ của bạn: được tấn công thêm 1 lần lượt này." It needs `grant_extra_attack` when cast, on a chosen unit (today `per_turn` on the source only).

      **Owner decisions (2026-11-27):**
      - **The legendary is named "Thống Lĩnh Hiệp sĩ"** (first proposed as "Hiệp sĩ Cân bằng"; the owner wanted a more heroic name).
        - It merges both branches (Elite's aura, Dark Knight's attack modifier), so a Squire deck has a reason to grow both Thiện and Ác.
        - 9/8 with both effects is the strongest card of the faction. The owner judged it fair because it costs two epics.

      **Build order:**
      1. Thị đồng, Kỵ binh (ready). Shipped 2026-11-27 (`EFX-035`).
      2. Lễ phong tước (`EFX-042` shipped), `EFX-047` (Khiên hiệp sĩ; `EFX-041` shipped), `RUL-016` (Thống Lĩnh Hiệp sĩ).
      3. Lời thách đấu comes with `RUL-012`.

      Each new card needs art and its prompt record.

- [ ] `RUL-016` **A Hiến tế cost can name at most one filter (`sacrifice_match`: one name, substring or faction), so no card can require two different named monsters.**
      Raised 2026-11-27 for Thống Lĩnh Hiệp sĩ (`EFX-035`): "Chỉ Triệu hồi thường bằng cách hiến tế 1 Elite Swordsman và 1 Dark Knight."

      **Wanted:**
      - A cost form that lists exact requirements, for example `cost: { sacrifice_all: [{ name: "Elite Swordsman" }, { name: "Dark Knight" }] }`.
      - The sacrifice-set listing (`RUL-005`) keeps only sets that match each requirement with a distinct unit. A token never matches a name it does not carry.
      - "Chỉ Triệu hồi thường" means it cannot be special-summoned either. Decide whether that is a separate card-data flag (`no_special_summon`) or implied by this cost. Proposed: a flag, since Triệu hồi ĐB ignores costs (`EFX-009`).
      - The UI sacrifice step shows the named requirements.
      - Combine with `RUL-014`'s weights only if a card ever needs both.
      → `internal/engine/actions.go` (sacrifice sets), `internal/cards/cards.go` (cost parsing), `internal/engine/effects.go` (`summon_card` refusing a no-special card), the UI sacrifice step.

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


- [ ] `COL-006` **Part B of the collection: currency is never earned, and there is no pity or duplicate rule.** Pack prices and the starter wallet were split off on 2026-11-26 and shipped as `COL-007`.
      Split from `COL-004` on 2026-11-25. **Open design questions** (unmeasured, nothing built): how currency is earned now that packs cost 100 (a match win, a daily grant); whether a torn pack whose open call failed has been paid for (`Buy` charges only on success today); pity/duplicate rules; whether the agent has a collection. ⚠️ With a 1000 starter balance and no way to earn, an account that has spent it can no longer open packs: earning is the next piece.
      → `internal/shop`, `internal/server/packs.go`, `internal/collection`.

## Decided against — do not re-raise

- `AGT-003` **No startup check or fallback for `--append-system-prompt-file`. Refused 2026-11-25 by the owner.**
      Raised 2026-11-19 in Task 10. It works (Task 10 smoke run and E2E 1 in `docs/notes/claude-cli-spike.md`, and every match since), but a CLI upgrade could drop it. ~~silently~~ — corrected 2026-11-25: a dropped flag would most likely make the CLI refuse to start (`unknown option`), which the UI shows as `stopped` with the stderr, so the failure would be loud, not silent (inferred, not tried with a fake flag).
      **Re-checked 2026-11-25 on `claude` 2.1.332:** still no option line of its own, but the `--bare` description now names `--system-prompt[-file]` and `--append-system-prompt[-file]` among the ways to give context, so the `-file` form is acknowledged by the CLI's own help. Risk lowered; after a CLI upgrade, `claude --help | grep -n "append-system-prompt"` is the check. ⚠️ Fallback `--append-system-prompt <content>` hits the ~32K Windows command-line limit once lessons grow (lessons alone may reach 16 KiB). No startup check added (owner decision 2026-11-25, see below).
      → `internal/agent/workdir.go` (`BuildArgs`).
      **Why refused:** the flag works in every match so far, `claude` 2.1.332's own help names it (`--append-system-prompt[-file]` under `--bare`), and losing it would fail loudly (agent `stopped` with stderr), so a check or a fallback buys little; the fallback would also hit the ~32K Windows command-line limit.
      **Reopen as a new item (a new code, not this one) when:** a CLI upgrade makes the agent fail to start with an unknown-option error, or `claude --help | grep -n "append-system-prompt"` no longer finds the `[-file]` form.
