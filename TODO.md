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
| `EFX-002` | done | Umbrella for more effects and Spell/Trap, closed 2026-11-26: split into `RUL-011`, `RUL-012`, `CRD-005`, `EFX-032`..`EFX-035`, `EFX-036` |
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
| `EFX-032` | done | Phe Rồng: all 8 approved cards shipped with art (11 cards in the faction), closed 2026-11-27 |
| `EFX-033` | done | Phe Goblin: all 6 approved cards shipped with art, the last being Goblin Trap with a summon trap window (Lua API v23), closed 2026-11-27 |
| `EFX-034` | done | Phe Rừng: all 8 approved cards shipped with art, the last being Vine Trap, a trap that cancels an attack (Lua API v27), closed 2026-11-28 |
| `EFX-035` | done | Phe Hiệp sĩ: all 6 approved cards and the reserve shipped with art (Knight's Challenge redirects an attack, Declaration of War grants an extra attack; Lua API v24, v25), closed 2026-11-28 |
| `EFX-036` | done | Umbrella for the effect-API gaps left from `EFX-002`, closed 2026-11-26: split into `EFX-038`, `EFX-039`, `EFX-040` |
| `EFX-037` | done | Lua calls are bounded by a 1,000,000-instruction budget (deterministic) with a 1 s wall-clock backstop, not a 50 ms deadline that starved machines missed |
| `EFX-038` | done | Effects read the opponent's field and lock a picked opponent monster out of attacking (`ctx.opp_field`, `ctx.lock_attack`, Lua API v21), closed 2026-11-27; Binding Roots (no 47) ships |
| `EFX-039` | done | An on-summon trigger `summoned` ("Khi được Triệu hồi thường", hook `on_summoned`, Lua API v19), closed 2026-11-27; Baby Goblin (no 37) ships; the phase-start half moved to `EFX-050` |
| `EFX-040` | done | Every open decision of the human seat is timed (45 s): it answers `Bỏ qua`, or the first option when there is none; the dialog counts down, closed 2026-11-28 |
| `EFX-041` | done | An equip spell can be limited to one faction and grant Bất tử (`equip: {atk?, undying?, faction?}`), closed 2026-11-27; the Bất tử shield and detail read the effective value; Giáp vảy rồng and Rìu Goblin use it (shipped 2026-11-27, `EFX-032` / `EFX-033`) |
| `EFX-042` | done | A spell's cast may `pay_hp` (in `on_cast`) and `add_counter(kind, slot)` on a chosen own unit, and a cast gate may read `own_field()` (Lua API v16), closed 2026-11-27; Tim rồng and Lễ phong tước use `add_counter` (shipped 2026-11-27); Long mộ waits in `EFX-032` |
| `EFX-043` | done | In-text term "Triệu hồi thường" (steel blue) and a `normal: true` marker on the `summon` event of `summon:*`, closed 2026-11-27; Baby Goblin shipped with `EFX-039` (no 37); Bẫy goblin still waits on a summon window (`RUL-012`) |
| `EFX-044` | done | An environment spell can carry a once-per-turn `per_turn` ability (`activate:env`, `env_activated`), closed 2026-11-27; Lua API v18 widens `destroy_spell` and `sacrifice`; Goblin Village (no 36) ships |
| `EFX-045` | done | A trigger on healing (`heal`, "Khi hồi máu", hook `on_heal(ctx, amount)`, Lua API v20), closed 2026-11-27; Sylvan Sovereign (no 38) ships |
| `EFX-046` | done | A "cannot attack" lock: per unit with `EFX-038` (Binding Roots), for a whole side with `RUL-015` (Forest Labyrinth), closed 2026-11-27 |
| `EFX-047` | done | An equip spell can grant Khiêu khích (`equip: {atk?, undying?, taunt?, faction?}`), closed 2026-11-27; the attack-target rule and the field detail read the effective value; Knight's Shield (no 34) ships |
| `EFX-048` | done | An equip can carry the trigger Khi quái được gắn bị phá (`equip_destroyed`, Lua API v26), run when its monster is destroyed, closed 2026-11-28; Seed of Life (no 53) |
| `EFX-049` | done | `ctx.grave_cards{name / contains / faction}` reads the owner's public graveyard in every hook, `can_cast` included (Lua API v22), closed 2026-11-27; Dragon Tomb (no 48) |
| `EFX-050` | done | A turn-start trigger `turn_start` ("Đầu lượt", hook `on_turn_start`, Lua API v28) with Cuối lượt's powers, closed 2026-11-28; Goblin Drummer (no 55) ships |
| `EFX-051` | done | The three attack-lock cases have tests (Thu hồi then a real summon, a plain locked flyer, the Binding Roots gate end to end), closed 2026-11-28 |
| `EFX-052` | done | `attackLocked` no longer reads a never-locked unit as locked in turn 0, closed 2026-11-28 |
| `EFX-053` | done | Equip-trigger loose ends from the `EFX-048` review: the messages name the right hook and trigger, every equip is detached before the first hook, and the test gaps are filled, closed 2026-11-28 |
| `EFX-054` | done | Cancelled-attack loose ends from the `EFX-034` review: an empty redirect no longer voids a cancel, an agent-view test, and the banter chat now sees `declare`, `trap` and `attack_cancel`, closed 2026-11-28 |
| `EFX-055` | open | Eleven faction-less (dùng chung) cards approved 2026-11-28; cards 10, 7, 8, 1, 2, 6, 11 and 5 shipped 2026-11-29 (Wandering Scholar no 56, Cataclysm no 57, Arcane Ward no 58, Grave Calling no 59, Wayfinding no 60, Blood Resurrection no 61, Fortune Reading no 62, Sealing Rune no 63), cards 3 and 4 shipped 2026-11-30 (Guardian Veil no 64, Warding Charm no 65); only card 9 is left: negation of any card (chains exist since `RUL-018`) |
| `EFX-056` | done | Targeted Trên sân auras (`grants`: ATK and Bất tử to named cards, tokens or a faction), `count_own_field{ token = true }` and an equip name bonus (Lua API v40), closed 2026-11-30; Tang Sanzang, White Dragon Horse, Bull Demon King, Ruyi Jingu Bang (MYT 30-33), Lac Lord, Bo Chinh (MYT 34-35); every legendary now has a `fullart` printing; the grants and the token count are ready for Mị Nương (waits on `EFX-061`), Lạc Long Quân and Giày Thuỷ Tinh |
| `EFX-057` | open | A token with its own Đầu lượt effect that turns into other cards (Bọc Trăm Trứng hatching) |
| `EFX-058` | open | Widen the v31 deck search (`deck_cards` / `search`, `EFX-055`) to filters by name, faction and spell/trap, and to monster triggers (Âu Cơ, Kinh Dương Vương, Vua Hùng Thứ 18, Cao Lỗ) (Taishang Laojun ships without its search) |
| `EFX-059` | done | DEF bonuses and timed ATK/DEF mods (`ctx.add_def`, `bonus`, `boost` with `lasts`, `set_stance`, trap `target_def`; Lua API v37), closed 2026-11-30; Saint Giong, Golden Bamboo, Fifty Up Fifty Down, Rising Mountain (MYT 6-9); environment and equip DEF moved to `EFX-066`, `EFX-061`, `EFX-062`, `CRD-011` |
| `EFX-060` | done | Thu hồi by effect, to hand or deck: `ctx.recall(player, slot, to)` and the attacked-trap results `attacker` / `draw` (Lua API v42), Thu hồi a general in-text keyword, Shadow Assassin's chip reads "Sau khi tấn công: Thu hồi", closed 2026-11-30; Princess Iron Fan, Purple-Gold Gourd (MYT 36-37); ready for Sóng Thần (waits on `RUL-020`) |
| `EFX-061` | open | Equip triggers on attach, and an equip that grants Bay (Voi Chín Ngà..., Ngựa Sắt) |
| `EFX-062` | done | A continuous spell may carry a script, zone counters (Lẫy, Kim Đan), its own Mỗi lượt activation and a one-per-field rule, Lua API v45, closed 2026-12-01; Divine Crossbow, Golden Turtle, An Duong Vuong, Alchemy Furnace (MYT 39-42); Mị Châu still waits on `EFX-063` |
| `EFX-063` | open | Show a player's face-down cards to the opponent (Mị Châu; Hoả Nhãn Kim Tinh) |
| `EFX-064` | done | A trap window when an own monster is destroyed in battle (`ally_battle_destroyed`) and trap results that destroy a monster by effect (`destroy = "killer"` / `"attacker"`), `flying` on `ctx.event.attacker` (Lua API v38), closed 2026-11-30; Lời Hẹn Ước (MYT 10); Táo Độc and Thiên La Địa Võng ship with `CRD-017` / `CRD-016` |
| `EFX-065` | done | A card created into the hand by effect (`ctx.create_card`, Lua API v46), which vanishes instead of reaching the graveyard or a deck, closed 2026-12-01; Lang Lieu (MYT 43) |
| `EFX-066` | open | Shuffle a graveyard card back into the deck (Đền Hùng) |
| `EFX-067` | open | A monster's own Khi bị tấn công: redirect the attack to another own monster (Chú Cuội) |
| `EFX-068` | open | An equip cast on an opponent's monster, with a negative ATK grant floored at 0 and a lock while a named card is on the caster's field (Vòng Kim Cô) |
| `EFX-069` | open | A continuous spell that counts its owner's own monsters destroyed and acts at a threshold (81 Kiếp Nạn) |
| `EFX-070` | done | Traps that act after firing, closed 2026-12-01: `attacked` results gain `token`, `lock_attacker`, `summon`; `opp_summon` gains `summoned = "sleep"` (Lua API v47); Spider Web (MYT 44), Brick House Pig, Brick Wall, Cursed Spindle (MYT 45-47, faction `fairy_tale`) and 72 Transformations' Monkey Clone token |
| `EFX-071` | done | An environment may carry Đầu lượt (`turn_start`) and the new Đầu lượt của đối thủ (`opp_turn_start`), Lua API v44, closed 2026-11-30; Flaming Mountains (MYT 38) |
| `EFX-072` | done | `attack_needs` card data: a monster attacks only while another unit on its field matches ("Đang ngủ" otherwise), closed 2026-12-01; Sleeping Beauty ships with `CRD-017` |
| `EFX-073` | done | Thu hồi a monster to its owner's deck by effect, then shuffle (a token vanishes), shipped with `EFX-060`, closed 2026-11-30; Purple-Gold Gourd (its draw clause waits on Golden & Silver Horn Kings, `EFX-058`) |
| `EFX-074` | done | Decision options follow the language, superseded by `AGT-016` (a required `label_en` twin on every option, Lua API v43) rather than ids the client resolves; the dialog window titles and log sentences stay Vietnamese on purpose (UI chrome, `WEB-026`), only option labels follow the language; closed 2026-11-30 |
| `RUL-001` | done | Enforce the 5-card hand limit |
| `RUL-002` | done | Umbrella "grow the rule set", closed 2026-11-26: every rule got its own code (`RUL-003`..`RUL-012`) |
| `CRD-001` | refused | Tool converting `cards.cdb` (YGOPro's Yu-Gi-Oh database) to YAML — refused: the game has its own cards, rules and Lua effects |
| `WEB-001` | done | React UI |
| `RPL-001` | open | Replay a match from `log.jsonl` |
| `AGT-001` | done | Agent called a non-existent `end_turn` tool — DONE: template now says action ids are not tools (unverified against a real run) |
| `WEB-002` | done | `reason` was stamped on every event of an apply (log.jsonl, WS, get_history), not only over WS — DONE: only the action's own event carries it |
| `WEB-003` | done | UI checked end to end in a real browser by the owner (2026-11-25) |
| `AGT-002` | done | The `AGT-001` fix measured on two real matches (2026-11-28): 0 calls to the non-existent `end_turn` tool in 31 turns, against 5 in 8 before |
| `AGT-003` | refused | No startup check or fallback for `--append-system-prompt-file`; reopen as a new item if a CLI upgrade drops it |
| `AGT-004` | done | Stopping `claude` kills its whole process tree (process group / Job Object) and `Wait` no longer hangs on an inherited stdout |
| `AGT-005` | done | A post-game review that ends without saving lessons reports stopped and Restart re-runs it, closed 2026-11-29 |
| `AGT-006` | done | Per-turn agent time limit: flag `-agent-turn-timeout` (default 0 = unlimited); on expiry the server plays for the agent like for the human, closed 2026-11-30 |
| `AGT-007` | done | The agent prompt renders its rule numbers (deck, hand, field, spell slots, turn-1 rules) from the match's `Ruleset` |
| `CRD-002` | done | YAML loader rejects unknown fields (since COL-001) and card names outside 1-30 characters |
| `CRD-003` | done | Bat Swarm, Shield Bearer and Iron Fortress replaced by Elf Archer, Dark Elf and Treant (same numbers, stats, rarity) |
| `CRD-004` | done | The `undying` load error said "out of range 1-9" for a negative value, though 0 is valid; it now says "out of range 0-9 (0 = none)" |
| `CRD-005` | done | Cards carry one faction (Phe) (Rồng, Goblin, Rừng, Hiệp sĩ; a card may have none) that effects, the catalog and deck building read; series renamed "Thế giới Huyền ảo" |
| `CRD-006` | done | Series `MYT` "Miền Cổ Tích" declared with no card yet; its pack `myt_booster` is on the shelf as "Sắp ra mắt" and cannot be bought; factions and cards split into `CRD-010`..`CRD-014`, closed 2026-11-29 |
| `CRD-007` | done | The BAS pack shows its own art in the shop (`pack_bas_booster.webp`), closed 2026-11-28 |
| `CRD-008` | open | A monster may belong to several factions (overturns `CRD-005`'s one-faction rule); the MYT factions themselves moved to `CRD-010`..`CRD-013` |
| `CRD-009` | done | Aggro and Balanced replaced by one deck per faction, Rồng, Goblin, Rừng and Hiệp sĩ (30 cards each, mercenaries fill), closed 2026-11-28 |
| `CRD-010` | open | MYT faction Lạc Hồng: 34 cards in four play styles, effects fixed 2026-11-29; 16 shipped (`CRD-015`, `EFX-059`, `EFX-064`, `EFX-056`: Lac Lord, Bo Chinh; `EFX-062`: Divine Crossbow, Golden Turtle, An Duong Vuong; `EFX-065`: Lang Lieu), the other 18 wait on `EFX-057`, `EFX-058`, `EFX-061`, `EFX-063`, `EFX-066`, `EFX-067`, `RUL-019`..`RUL-022` (`WEB-023` done 2026-11-30, `EFX-060` done 2026-11-30: Sóng Thần now waits on `RUL-020` only) |
| `CRD-011` | open | MYT faction Cổ Tích (Fairy Tale): 21 cards in two play styles, list and effects fixed 2026-11-30; 18 buildable today, 1 of them partly (`CRD-017`; Sleeping Beauty since `EFX-072`); Brick House Pig, Brick Wall and Cursed Spindle shipped with `EFX-070` (MYT 45-47, the `fairy_tale` faction id exists); Lâu Đài Phép also needs an environment DEF aura (moved off `EFX-059`) |
| `CRD-012` | open | MYT faction Nghìn Lẻ Một Đêm (Arabian Nights) and its cards |
| `CRD-013` | open | MYT faction Tây Du: 32 cards in three play styles, list and effects fixed 2026-11-30 (traps reworked the same day); 28 shipped (`CRD-016`, `EFX-056`: Tang Sanzang, White Dragon Horse, Bull Demon King, Ruyi Jingu Bang; `EFX-060`, `EFX-073`: Princess Iron Fan, Purple-Gold Gourd; `EFX-071`: Flaming Mountains; `EFX-062`: Alchemy Furnace; `EFX-070`: Spider Web, and 72 Transformations is whole; 1 of the earlier ones partly), the other 4 wait on `EFX-058`, `EFX-063`, `EFX-068`, `EFX-069` |
| `CRD-014` | open | Launch the MYT pack: its art, drop `coming_soon`, a series pin, faction-less cards to reach about 55 |
| `CRD-015` | done | First Lạc Hồng wave shipped: Lac Viet Warrior, Coconut Boy, Mai An Tiem, Square Rice Cake, Hung King's Offering (MYT 1-5, with art), the `lac_hong` faction and `own_field()` in `on_cast` (Lua API v34), closed 2026-11-29 |
| `CRD-016` | done | First Tây Du wave shipped: 19 cards (MYT 11-29, Taishang Laojun partly, 72 Transformations without its token until `EFX-070`), 3 tokens and the `tay_du` faction, closed 2026-11-30 |
| `CRD-017` | open | First Cổ Tích wave, the 17 cards today's engine can build (1 partly) and the `fairy_tale` faction |
| `CRD-018` | done | Bilingual card data: every card keeps `name_vi` and a `text_en` beside each `text`; keyword, faction and counter labels carry `label_en`; `GET /api/counters`; `data/cards/GLOSSARY.md`, closed 2026-11-30 |
| `CRD-019` | done | The four shipped decks take the shared `EFX-055` cards for their play styles (Rồng: Grave Calling, Wayfinding, Arcane Ward; Rừng: Cataclysm, Warding Charm, Grave Calling; Goblin: Cataclysm, Sealing Rune; Hiệp sĩ: Blood Resurrection, Arcane Ward, Fortune Reading, Guardian Veil), closed 2026-12-01; unmeasured in play |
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
| `AGT-009` | done | The prompt's side-lock (`attacks_locked`) sentence now warns that activating Dark Knight there wastes 2 HP, closed 2026-11-28 |
| `AGT-010` | done | The agent's hidden card names (hand, face-down) are masked as `[lá ẩn]` in everything the human reads (reasons, the agent panel, the chat prompt), and the prompt rule is tightened, closed 2026-11-28 |
| `AGT-011` | done | The agent's `legal` names the hand card of every hand action, and `play` takes a `card` guard that refuses a stale hand index, closed 2026-11-28 |
| `AGT-012` | done | Hidden-card mask loose ends from the `AGT-010`/`AGT-011` review: the card guard runs under the match lock, public names stay readable, 3-letter words are masked, the agent reads its own reasons as written, closed 2026-11-28 |
| `AGT-013` | done | Panel items and reasons are re-masked against the current state: a hidden name the agent wrote shows once the card is public, and every name after game over, closed 2026-11-29 |
| `AGT-014` | done | The panel item of a `set:` tool_use masks the card being set even when a copy of its name is public, closed 2026-11-29 |
| `AGT-015` | done | Re-masking after every play measured at 33 ms for 300 masked items (> 2 ms), so `maskCards` became a `masker` built once per pass: 1.9 ms, output byte-identical, closed 2026-11-30 |
| `AGT-016` | done | The agent reads and writes English only (card copy, option labels via a required `label_en`, counter labels, prompt, strategy, review, its own words); Vietnamese stays for the player; closed 2026-11-30 |
| `AGT-017` | done | The hidden-card mask also hides a hidden card's whole `name_vi` (diacritic- and case-insensitive), wired from the server's meta, closed 2026-11-30 |
| `AGT-018` | open | The post-game review lost 10 games of merged lessons: its merge hit the 1500-word cap and the retry kept only the new game |
| `WEB-008` | done | Game log highlights card names, players and damage |
| `WEB-009` | done | Animate board changes (hits, destroy → graveyard, draw) and arrow the player's attacks too |
| `RUL-004` | done | Summoned monsters attack the same turn (from turn 2); `SummonedCanAttack` defaults to true |
| `WEB-010` | done | Animate a summon: the card flies from the hand to its field slot |
| `WEB-011` | done | Keyboard view mode (`V`): the cursor can inspect every visible card, including the opponent's field |
| `WEB-012` | done | In-app "Cách chơi" rules guide with illustrations, from the start screen and during a match (`H`) |
| `WEB-013` | done | A dropped match socket checks the session; a 401 drops to the login screen like a REST 401 |
| `WEB-014` | done | Catalog detail: read a card's Lua script and art prompt record in a viewer dialog with copy buttons (`S` / `P`) |
| `WEB-015` | done | Shop: Enter on a pack tile picks the pack and opens it at once |
| `WEB-016` | done | Detail card faces: the rules text box is capped and shrinks its font, so long rules no longer shrink the art |
| `WEB-017` | done | Draw and Thu hồi flights aim at the newest hand copy by card id; `drawDelays`' comment states a false invariant |
| `WEB-018` | done | Source viewer: Lua highlighted, prompt records rendered as Markdown, copy is a small icon |
| `WEB-019` | done | `CounterPills`' doc comment names all three pills it draws (counters, extra attacks, Bị trói), closed 2026-11-28 |
| `WEB-020` | done | Continuous-spell UI gaps: `sideLockName` vitest cases and a side-neutral fallback, the detail panel countdown, closed 2026-11-28 |
| `WEB-021` | done | Shop screen redesign: a pack shelf with a card showcase, the price up front, odds and card list in a details dialog, ←/→/Enter/I keys, closed 2026-11-28 |
| `WEB-022` | done | Story `Duel/EffectsLayer` `TrapSet` failed only when its play function started late: a wall-clock wait outlived the 350 ms flight. Nothing on main broke it; the story now reads the flight's own clock, closed 2026-11-29 |
| `WEB-023` | done | Slot first, then stance, everywhere: the engine owns the placement steps (Lua API v35 short forms, 16 scripts migrated), and the hand summon picks the slot, then the stance |
| `WEB-024` | done | A decision option may name a card (`card`, Lua API v41); the dialog shows its face on focus plus a thumbnail per row, closed 2026-11-30 |
| `WEB-025` | done | Settings: card name language (EN/VI), card text language (EN/VI), show or hide the reason bubble, agent panel, chat and log, agent view; one versioned `localStorage` store, a start-screen page and an in-match dialog (`S`), closed 2026-11-30 |
| `WEB-026` | open | A full English UI: chrome, log sentences, type line, pills, chips, cost-line connectives and the Sacrifice explanation follow the language |
| `WEB-027` | open | Chain UI follow-ups from `RUL-018`: a fired trap flies to the graveyard before its link resolves, a negated environment's flight reads like the old one leaving, a noisy live region, owner-less negate lines |
| `COL-001` | done | Card series, per-series id, rarity and per-card printings |
| `COL-002` | done | Deck builder (`#decks`): named 30-card decks per account, built only from owned cards, played from the start screen (your seat only) |
| `COL-003` | done | Card shop (narrowed): free packs per series with published odds, opened with animations, nothing kept |
| `COL-004` | done | Part A of the collection: kept per account in SQLite, a wallet, priced packs (0 for now), ownership in the catalog |
| `COL-005` | done | Card catalog page (`#cards`): every card and token in a filterable grid, with the missing-art and missing-effect gaps flagged |
| `COL-006` | open | Part B of the collection, rest: earning currency and pity (prices split to `COL-007`, the duplicate cap and trading to `COL-008`) |
| `ACC-001` | done | Accounts: register / login, SQLite via kuery, a session gate on every API and WebSocket |
| `COL-007` | done | BAS pack costs 100 vàng; a new account starts with 1000 vàng (ten packs) |
| `COL-008` | open | Cap each card at 3 copies per printing; no sale to the system, a player-to-player black market (trading) instead |
| `RUL-005` | done | Summon costs (Hiến tế, Trả máu) and self-destruct |
| `RUL-006` | done | Khiêu khích (taunt): only taunt monsters can be attacked while one is on the field |
| `RUL-007` | done | Hiện diện (presence): a card can be summoned only while a monster with the named text is on your own field |
| `RUL-008` | done | Match opening: coin toss, the winner chooses first or second, opening hands dealt card by card, deck shuffles animated |
| `RUL-009` | done | Hiến tế with a name filter: "Hiến tế (1 "Goblin")" sacrifices only monsters whose name matches (Goblin Queen's cost) |
| `RUL-010` | done | A deck holds at most 3 copies of a card (printings counted together); `data/limits.yaml` lowers a card to 2, 1 or bans it |
| `RUL-011` | done | Spell cards: instant, equip (+ATK on a monster) and environment (+ATK to the matching monsters on both fields) spells cast from the hand into a Phép/Bẫy row of 3 zones and one environment zone; Lục túi, Kiếm sắt, Rừng cổ thụ, Gió lốc |
| `RUL-012` | done | Trap cards: set face down from the hand, hidden from the opponent, fire on an attack declared on you through a private response window with a 45 s human timeout (Lua API v17); Lời Thề Cổ Xưa |
| `RUL-013` | done | Keyword Bay (`flying: true`): the monster may attack the opponent's HP directly even while they have monsters, never past Khiêu khích, closed 2026-11-27; Celestial Dragonkin (no 44) |
| `RUL-014` | done | An environment can make its owner's monsters of one card id count as 2 sacrifices (`sacrifice_weight`); only minimal sets are legal, closed 2026-11-27; Dragon Sanctuary (no 45) |
| `RUL-015` | done | Continuous spells (Liên tục): a Phép/Bẫy zone, a lifetime in the owner's turns, an HP upkeep and the side attack lock, closed 2026-11-27; Forest Labyrinth (no 50) |
| `RUL-016` | done | A Hiến tế cost naming each sacrificed monster (`sacrifice_all`, a distinct unit per requirement) and a `no_special_summon` flag ("Chỉ Triệu hồi thường"), closed 2026-11-27; Knight Commander (no 46) |
| `RUL-017` | done | Continuous-spell polish from the `RUL-015` review: upkeep `cost` `detail` `upkeep`, End-pause and Gust tests, wording, closed 2026-11-28 |
| `RUL-018` | done | Chains, closed 2026-11-29: every activation, cast, fired trap and triggered effect is a link that the other side may answer with a set trap (`opp_effect`), resolved last in first out; negation keeps the cost; triggered effects queue and run at checkpoints; Sealing Rune (no 63) is the first counter trap (overturns `RUL-012`'s "no chains") |
| `RUL-019` | open | A Hiến tế that costs less when the sacrificed monster matches a faction (Lạc Long Quân: Hiến tế 2, or 1 with a Phe Lạc Hồng monster) |
| `RUL-020` | open | Mực nước, a water level 0-5 shared by the whole table, that cards raise and lower and that returns low-DEF monsters to the hand (Thủy Tinh, Sơn Tinh, Sóng Thần, Văn Lang, Lạc Hầu) |
| `RUL-021` | open | Summon a monster onto the opponent's field under their control, and take a random card from the opponent's hand (Trọng Thủy) |
| `RUL-022` | open | Merge two monsters into one slot, ATK and DEF added (Cây Tre Trăm Đốt, "khắc nhập") |
| `RUL-023` | open | Neither seat can concede a lost match early; it has to be played out (owner: both the human and the agent may concede) |
| `RUL-024` | open | Chain test gaps left by `RUL-018`: no test for a negated `opp_summon` window trap or a negated / targetless equip (the two weak tests were tightened 2026-11-30) |
| `RUL-025` | done | Small engine follow-ups of `RUL-018`, all five settled 2026-11-30: the reveal ends before a chain window, one hand_empty check per action, two top-level runs at load, a const `maxWait`, and the spec (not the code) now lists `free_slots` in `cost` |
| `RUL-026` | open | Attacking a monster in Defense deals no HP damage to its owner (owner 2026-12-01); today the winner's excess ATK over DEF hits the owner |
| `RUL-027` | open | Redraw (mulligan) of the whole opening hand, once, free, at the start of the match only, the opponent told (owner 2026-12-01) |
| `RUL-028` | open | The opening hand grows from 3 to 4 cards (`Ruleset.StartHand`; owner 2026-12-01) |

## Done

What exists today, one paragraph per capability. The full record of every finished code (measurements, traps, rulings, the misreadings on the way) is in [`docs/decisions.md`](docs/decisions.md) under that code. A bug fix or a settled measurement gets no paragraph here: its index row is the summary and `docs/decisions.md` the record.

v2 shipped on branch `v2-agent-arena` (PR #1): rules engine with per-player hidden views, YAML cards/decks, match coordinator with `log.jsonl`, HTTP/WebSocket server with a plain HTML UI, MCP tools for the agent, a launcher that spawns one `claude` CLI session per match and streams it to the panel, and a post-game review that rewrites `agent/lessons.md`. Verified by `go test ./... -race` and one real match against Claude (E2E 1 in `docs/notes/claude-cli-spike.md`). The capabilities themselves predate the code scheme and carry no codes.

**The table and its keyboard.** The UI is React + Chakra in `ui/`, embedded in the binary, and a match is fully playable without a mouse; `V` inspects every visible card on any turn (`WEB-001`, `WEB-011`). Fields are fixed slots and the player picks the empty slot a summon goes to (`RUL-003`), always the slot first and then the stance, for a hand summon and for every effect that places a monster, whose slot and stance steps the engine opens itself (`WEB-023`). Summons, hits, destroys and draws animate, the player's own attacks get the replay arrow, and the game log highlights card names, players and damage (`WEB-008`, `WEB-009`, `WEB-010`). The agent panel shows a model badge and a basic / advanced view, and never the payload of the agent's tool results, which hold its hand (`WEB-007`, `WEB-004`); a "Cách chơi" rules guide opens from the start screen and in a match (`WEB-012`). A chat box lets the player banter with a separate, sandboxed Claude that never reaches the agent that plays (`AGT-008`). Played end to end in a real browser (`WEB-003`).

**The turn and its rules.** A turn runs `draw → main1 → battle → main2 → end`, with the 5-card hand limit enforced by an End-phase discard (`RUL-001`); a monster may attack the turn it is summoned, except on turn 1 (`RUL-004`). A match opens with a coin toss whose winner chooses to go first or second, then a dealt opening hand (`RUL-008`). Summons can cost Hiến tế (sacrifice), optionally only of monsters with a given name or faction, or Trả máu (HP), and cards can self-destruct on set conditions (`RUL-005`, `RUL-009`). Khiêu khích forces attacks onto taunt monsters (`RUL-006`); Hiện diện makes a summon legal only beside a named monster or one of a faction (`RUL-007`, `CRD-005`). A deck holds at most 3 copies of a card, and `data/limits.yaml` can lower a card to 2, 1 or ban it (`RUL-010`). A monster with Bay (`flying: true`) may also attack the opponent's HP directly while they have monsters, but never past a Khiêu khích monster (`RUL-013`, Celestial Dragonkin). An environment can make some of its owner's monsters count as 2 sacrifices: under Dragon Sanctuary a Dragon Egg pays Hiến tế 2 alone (`RUL-014`). A Hiến tế can name each monster it takes, and a card can refuse every Triệu hồi ĐB: Knight Commander needs one Elite Swordsman and one Dark Knight (`RUL-016`).

**Card effects.** Effects are Lua scripts run in a sandbox, fresh state per call, behind a narrow API (`EFX-001`). A card lists any number of effects, each under a keyword trigger shown as a coloured term with a hover explanation (`EFX-003`, `EFX-017`): Bị phá, Xuống mộ, Tiêu diệt (`EFX-004`), Mỗi lượt and Dưới mộ, activated by their owner (`EFX-005`), Trên sân continuous ATK auras (`EFX-007`), Cuối lượt with counters on a unit (`EFX-011`) and Khi tấn công battle modifiers with extra attacks (`EFX-019`). Effects can offer their owner a decision, kept private when its options would reveal a hand or deck (`EFX-010`); a decision the player leaves open answers itself after 45 s, `Bỏ qua` or else the first option (`EFX-040`), and summon by effect under the "Triệu hồi ĐB" rules (`EFX-009`). Bất tử (survive battle destruction N times a turn) and Thu hồi (return to hand after attacking) are card-data rules (`EFX-012`, `EFX-014`). Scripts can read their owner's public graveyard in any hook, cast gates included, so Dragon Tomb is castable only with a Phe Rồng monster to revive (`EFX-049`). Effects can heal their owner up to the starting HP, with a `heal` event, a log line and a "+N" over the HP box (`EFX-024`). A Thu hồi card goes back into a random position of its owner's hand, and only the owner's own `return` event says which (`hand_idx`); every own-hand flight lands on its real hand index, so two copies of one card in a step no longer share a flight (`EFX-021`, `WEB-017`). Three Bất tử / Thu hồi orderings and the turn-start reset through real `end_turn`s are pinned by tests (`EFX-020`). An effect can read the opponent's field and lock a chosen opponent monster out of attacking until the end of its owner's next turn, shown as a "Bị trói" pill; Binding Roots uses it (`EFX-038`, `EFX-046`).

**The card pool.** Twenty-five cards in one series, twenty-one monsters and four Lá Phép (see **Spell cards**), each with art for every printing it has (`WEB-006`; the Đá vụn token has none yet). Seventeen monsters carry scripts: Goblin Scout draws when it reaches the graveyard and Slime may leave a Slime con token (`EFX-001`); Goblin King grows with every other Goblin (`EFX-007`) and needs Goblin Queen, who summons Goblins from the hand (`EFX-008`); Dragon Egg hatches into Dragon Whelp (`EFX-006`), which grows into a Legendary Dragon that gains ATK on each kill (`EFX-011`, `EFX-004`); Squire evolves into Elite Swordsman or Dark Knight by how it fights (`EFX-016`), and both carry their own effects and a Hiến tế 1 price (`EFX-018`, `EFX-019`, `EFX-015`). Elf Archer shrinks the DEF of the monster it attacks by 3 for that battle (`EFX-022`), and Dark Elf pays 3 HP to bring itself back from the graveyard in defense, one free slot at once, several by choice, through `ctx.summon_self` (`EFX-023`). Four more carry a card-data rule and no script: Goblin Warrior has Khiêu khích (`EFX-013`), Phoenix Warrior Bất tử (2) (`EFX-012`, `EFX-029`), Ancient Guardian Hiến tế 1 with Khiêu khích and Bất tử (1) (`EFX-027`) and Shadow Assassin Thu hồi (`EFX-014`). Elf Archer, Dark Elf and Treant came in as replacements for three earlier cards (`CRD-003`); Treant sacrifices another own unit to heal its printed DEF, and Forest Guardian sacrifices itself to heal 4 HP (`EFX-025`, `EFX-026`); both activate only below full HP. Battle Mage deals 2 damage to the opponent instead of attacking, through `ctx.damage` and `ctx.end_attacks` (`EFX-028`). Wolf Pup calls another pup from the deck when destroyed, in a private step, and Stone Golem leaves two Đá vụn 0/2 tokens in defense (`EFX-030`, `EFX-031`). The series is "Thế giới Huyền ảo"; most cards belong to one faction (Phe: Rồng, Goblin, Rừng, Hiệp sĩ), shown in the detail panels and filterable in the catalog and the deck builder, and effects can match by faction (`CRD-005`).

**Spell cards (Lá Phép).** A spell is cast from the hand in Main 1 / Main 2 (`cast:<hand>`), uses no summon and has no per-turn limit, and each side has a row of 3 Phép/Bẫy zones plus one environment zone. An instant spell runs a Lua `on_cast` and goes to the graveyard (Lục túi discards then draws 2; Gió lốc destroys any spell on the field through a public choice); an equip (Kiếm sắt, +2 ATK) sits in a zone tied to one of your monsters and goes to the graveyard when that monster leaves the field; an environment (Rừng cổ thụ, +1 ATK to Rừng monsters) takes the side's environment zone and replaces the old one. The bonuses are part of every ATK the engine reads. The UI draws the zones as strips, the equip is cast through a target step, and the agent prompt and `play` description cover it all (`RUL-011`). A continuous spell (Liên tục) sits in a Phép/Bẫy zone for a number of its owner's turns, pays an HP upkeep at each own End phase and, while it stands, stops every attack of the other side; Forest Labyrinth is the first (`RUL-015`, `EFX-046`). An equip can also react when its monster is destroyed (Khi quái được gắn bị phá); Seed of Life heals its owner 4 HP that way (`EFX-048`).

**Trap cards (Lá Bẫy).** A trap is set face down from the hand in Main 1 / Main 2 (`set:<hand>`) into the lowest free Phép/Bẫy zone; the opponent sees only a blank face-down card, in the views, the `set` event and Gió lốc's choice. When the opponent declares an attack on you and a set trap (not set this turn) can answer it, the engine pauses before the battle and asks you privately whether to fire it (`choose:trap:<zone>` or `skip`); a human that does not answer in 45 s skips. A fired trap goes to the graveyard and the attack resumes with its effect (and see Chains below). Ancient Oath (Lời Thề Cổ Xưa) is the first: an attack on your Rồng monster loses 3 ATK for that battle. A trap can also answer the opponent's Triệu hồi thường, before that monster's own effect: Goblin Trap sends it back to the hand, or destroys it beside a Goblin (`EFX-033`). A trap can also move an attack to another of your monsters: Knight's Challenge hands it to another Hiệp sĩ, even a direct attack (`EFX-035`). A spell can grant a chosen unit one more attack this turn (Declaration of War, `EFX-035`). A trap can also cancel an attack: Vine Trap stops it and sends the attacker to Phòng thủ, and the cancelled attack still counts as made (`EFX-034`). The agent prompt and the `play` description cover it (`RUL-012`).

**Chains.** An activation, a cast, a fired trap and every triggered effect is a link; the other side may answer it with a set trap that says "Khi đối thủ kích hoạt hiệu ứng" (a private window, 45 s for a human), the answer is a new link, and the chain resolves last in first out. Negating a link keeps what it cost. Triggered effects wait in a queue and run at fixed checkpoints, so a few orders moved by design. Sealing Rune negates any effect of an opponent's monster (`RUL-018`).

**Accounts, collection and decks.** Players register and log in; every API and WebSocket is gated by a session, and a session lost mid-match (another tab logged out, the 30 days ran out) drops to the login screen (`ACC-001`, `WEB-013`). Cards have a series, a collector number, a rarity and per-card printings (`COL-001`). The shop opens packs with published odds in a keyboard-playable animation (`COL-003`); opened cards are kept per account against a balance; the BAS pack costs 100 vàng and a new account starts with 1000, ten packs for a first deck (`COL-004`, `COL-007`). The catalog shows every card and token, what the account owns, and each card's Lua script (highlighted) and art prompt (rendered Markdown) with a copy icon per code box (`COL-005`, `WEB-014`, `WEB-018`). Each account builds named decks from the cards it owns and plays them (`COL-002`).

**Targeted Trên sân auras.** A Trên sân script may return `grants` that give ATK and/or Bất tử to other own units picked by faction, tokens or name, read live by `atk_aura` / `undying_bonus`; `count_own_field{ token = true }` counts own tokens, and an equip's `bonus: { name, atk }` adds ATK on one named unit (Lua API v40, `EFX-056`).
**Option card faces.** A decision option that names a card carries an optional `card` id (`engine.ChoiceOption.Card`, Lua API v41): the script sets it, the engine validates it like an option id, the loader drops an offer whose card is not in the pool, and `DecisionDialog` shows the focused option's card in `CardDetail` plus a thumbnail per carded row; a face-down spell never carries one (`WEB-024`).

**Continuous spells with scripts and counters.** A continuous spell may carry a script with Đầu lượt (after the monsters' and the environment's), Cuối lượt (before the upkeep tick) and Mỗi lượt effects, may omit `turns` (it never expires), may be limited to one copy on a field (`one_per_field`), and its zone holds counters of its own, Lẫy (max 5) and Kim Đan (max 3). The owner activates a zone with `activate:zone:<n>`, once per turn, as a chain link; the UI shows the counters as pills and a "Kích hoạt" cursor stop (Lua API v45, `EFX-062`). Divine Crossbow, Golden Turtle, An Duong Vuong and Alchemy Furnace use it.

**The agent reads English.** The Claude agent reads and writes English only: the engine card copy and the counter labels in views are English, every `choice_options` entry carries a required `label_en` that the agent seam serves as its `label` (Lua API v43), and the prompt, strategy, tool descriptions and review prompt are English, so its reasons, panel text and lessons are too. The player keeps Vietnamese, the UI picks each option label by the text language, and `[lá ẩn]` and the banter chat stay Vietnamese (`AGT-016`, `EFX-074`).

## Not done

- [ ] `RUL-024` **The chain work left two test gaps; the code behind them was read and judged right, but no test would catch a regression.**
      Raised 2026-11-30 out of the `RUL-018` reviews (task reviews and the final whole-branch review, by reading; nothing measured, no run failed).

      - **A negated `opp_summon` window trap has no test.** The path (`answerSummonTrap` with an empty result, then `resumeSummon`) leaves the summoned monster and still runs its Khi được Triệu hồi thường; only the attack case is pinned (`TestNegatedWindowTrapAttackAsSkipped`). No shipped card reaches it: only card 9 (`EFX-055`) can negate a trap.
      - **No test flies a negated or targetless equip / continuous spell** (`destroy` with `detail` `negated` / `no_target`) through `boardEffects`; only the negated environment case exists.

      Two more were raised with these and fixed 2026-11-30, in the same commit as a test cleanup: `TestChainTrapHooksReadOnly` called each refused function with bad arguments, so an argument error passed it even if the call had been allowed (it now uses valid arguments and requires the refusal message; it fails when the `heal` refusal is removed), and `TestOppEffectTrapOnly`'s "two effects" case asserted only the substring "trap" (it now asserts "needs effects with exactly one").

      ⚠️ Add them with card 9 at the latest: it is the first card that negates a spell or a trap, so the two untested paths become live then.
      → `internal/engine/chain_test.go`, `internal/engine/summon_trap.go`, `ui/src/utils/boardEffects.test.ts`.

- [ ] `WEB-027` **Four chain UI details from `RUL-018` are slightly off; none hides or leaks information.**
      Raised 2026-11-30 out of the `RUL-018` final review and the Task 7 review (read, not measured).

      - **A fired trap flies to the graveyard on its `trap` event** (`ui/src/utils/boardEffects.ts`), while the engine keeps it face up in its zone until its link resolves (plan Ruling 7). Today the two moments are the same unless the trap is answered, which only card 9 can do.
      - **A negated environment flies from the environment zone to the graveyard** (`destroy{zone: env, detail: negated}`) while the old environment stays shown: the log line is right, the flight looks like the old one leaving.
      - **The chain strip's `role="status"` live region** re-announces the whole chain on every change; screen readers hear it often.
      - **The `negated` / `no_target` log lines omit the owner** ("<card> bị vô hiệu"), unlike the neighbouring lines.
      → `ui/src/utils/boardEffects.ts`, `ui/src/utils/describeEvent.ts`, `ui/src/components/duel/ChainStrip.tsx`.

- [ ] `EFX-055` **Eleven faction-less cards the owner wants; ten shipped, only card 9 (negate any card) is left.**
      Raised 2026-11-28 by the owner ("thêm vào todo các lá dùng chung sau đây"). "Dùng chung" = no `faction:` (owner decision 2026-11-26: a card may have none; there is no "Đánh thuê"). **Card 10 shipped 2026-11-29** as Wandering Scholar (`wandering_scholar`, no 56, Học Giả Lang Thang, 1/1 common): the owner chose no confirm step, which took one API widening, `sacrifice_self()` in `on_activate` as `per_turn` (Lua API v29); record in `docs/decisions.md` under `EFX-055`. **Card 6 shipped 2026-11-29** as Blood Resurrection (`blood_resurrection`, no 61, Huyết Tế Hồi Sinh, epic, limit 1; Lua API v32); record in `docs/decisions.md` under `EFX-055`. **Card 11 shipped 2026-11-29** as Fortune Reading (`fortune_reading`, no 62, Bói Vận Mệnh, common instant; Lua API v33); record in `docs/decisions.md` under `EFX-055`. **Card 5 shipped 2026-11-29** as Sealing Rune (`sealing_rune`, no 63, Bùa Phong Ấn, rare trap) with chains (`RUL-018`; Lua API v36); record in `docs/decisions.md` under `RUL-018`. **Cards 3 and 4 shipped 2026-11-30** as Guardian Veil (`guardian_veil`, no 64, Màn Chắn Thiêng) and Warding Charm (`warding_charm`, no 65, Bùa Hộ Thân), rare traps with no limit (turn-wide destroy and damage wards, a trap may list `attacked` + `opp_effect`; Lua API v39); record in `docs/decisions.md` under `EFX-055`. Card 9 has no name, stats or rarity yet. Checked against the Lua API on 2026-11-28: `ctx` has no deck read or deck move other than `has_card` / `summon_card`, no monster destroy, no negation, no damage or destroy prevention and no phase control. Traps fire only on `attacked` and `opp_summon`.

      | # | type | owner's text | engine today |
      | --- | --- | --- | --- |
      | 1 | spell | bỏ 1 quái trong deck xuống mộ | **shipped 2026-11-29:** Grave Calling (no 59), `ctx.deck_cards` + `ctx.mill` (Lua API v31) |
      | 2 | spell | lấy 1 lá môi trường trong deck lên tay | **shipped 2026-11-29:** Wayfinding (no 60), `ctx.deck_cards` + `ctx.search` (Lua API v31) |
      | 3 | trap | ngăn quái bị huỷ trong lượt | **shipped 2026-11-30:** Guardian Veil (no 64), a turn-wide destroy ward set by a trap result `{ward = "destroy"}`, read by `battleDestroy` and `destroyByEffect` (Lua API v39) |
      | 4 | trap | ngăn mọi thiệt hại vào bản thân trong lượt | **shipped 2026-11-30:** Warding Charm (no 65), a turn-wide damage ward `{ward = "damage"}`, read by `damageFrom` (Lua API v39) |
      | 5 | trap (counter) | khi quái đối phương kích hoạt hiệu ứng thì vô hiệu | **shipped 2026-11-29:** Sealing Rune (no 63), trigger `opp_effect` on a chain link, `{ negate = true }` (Lua API v36, `RUL-018`) |
      | 6 | spell | hiến 5 máu kéo 1 quái trong mộ lên sân (tối đa 2), nhưng sẽ mất battle phase trong lượt này | **shipped 2026-11-29:** Blood Resurrection (no 61), `ctx.phase()`, `ctx.skip_battle()`, `pay_hp` in a cast choice and `grave_cards{}` (Lua API v32) |
      | 7 | spell | phá huỷ toàn bộ quái trên sân | **shipped 2026-11-29:** Cataclysm (no 57), `ctx.destroy_all_monsters()` through the effect-destroy path (Lua API v30) |
      | 8 | spell (equip) | khiên phép vô hiệu hiệu ứng đối thủ lên quái | **shipped 2026-11-29:** Arcane Ward (no 58), equip `immune_effect_destroy: true`, read by `destroyByEffect` |
      | 9 | trap | vô hiệu eff của 1 lá bất kỳ, xong đối phương được rút 1 lá | unblocked by chains (`RUL-018`): an `opp_effect` trap may answer a spell or trap link too (Sealing Rune's gate is monster-only); the opponent's draw is a new effect |
      | 10 | monster | hy sinh bản thân, rút 2 lá | **shipped 2026-11-29:** Wandering Scholar, `per_turn` → `sacrifice_self()` + `draw(owner, 2)` with no decision (Lua API v29) |
      | 11 | spell | show 3 lá top deck cho bản thân và đối phương xem, chọn 1 (public), và bỏ 2 lá vào deck xào lại | **shipped 2026-11-29:** Fortune Reading (no 62), `ctx.reveal_top` / `revealed` / `take_revealed` (Lua API v33) |

      **Owner decisions (2026-11-28):**
      - **Chains are wanted** ("bổ sung chain"), filed as `RUL-018`. Cards 5 and 9 need them, and so do cards 3 and 4 against an effect.
      - **Card 6:** revive **up to 2** monsters from the graveyard, **any monster** (no faction or name filter), paying **5 HP as each one is picked** (at most 10); the battle phase is lost this turn. It cannot be cast in Main 2 once the turn has battled ("vào battle phase mà battle rồi thì ko dc kích nữa ở main 2"). (superseded 2026-11-29: Main 1 only, below)
      - **Card 6, Main 1 only (owner 2026-11-29):** it cannot be cast in Main 2 at all, so the open question of a battle phase entered with no attack is closed.
      - **Card 1:** the milled monster's Xuống mộ fires (it reaches the graveyard through `toGraveyard`).
      - **Card 2:** the searched environment is shown to the opponent.
      - **Cards 3 and 4:** they cover effects as well as battle. During a battle they must fire before the damage is computed (the owner cites Yu-Gi-Oh!'s Waboku); the `attacked` window already opens before anything of the attack. Against an effect the chain window exists since `RUL-018` (an `opp_effect` trap), so only the turn-wide flags were missing; they shipped 2026-11-30 (Q1-Q5 in `docs/decisions.md`).
      - **Card 7:** destroys every monster on both sides. Bất tử does not save: it stops battle destroys only ("Only battle is stopped (never self-destruct, sacrifice or effect destroys)", `EFX-012`).
      - **Card 8:** an equip; the equipped monster is not destroyed by **destroy** effects, whoever plays them: card 7 spares it even when its own controller casts card 7 ("bảo vệ dc lá 7 dù ai dùng").
      - **Card 11:** not castable with fewer than 3 cards in the deck.

      **Proposed build order (mine):** 10, 7, 8, 1, 2, 6, 11, 5, 3 and 4 (shipped); last 9.
      Each card needs a name (English, with `name_vi`), stats or rarity, art and its prompt record.
      → `internal/effects/sandbox.go` (the `ctx` API), `internal/engine` (`trap.go`, `phase.go`, `battle.go`), `data/cards/basic.yaml`, `data/cards/effects/`.

- [ ] `EFX-057` **A token has no effect: it cannot fire Đầu lượt or turn into other cards.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Bọc Trăm Trứng (0/3, from Âu Cơ): at its owner's turn start +1 Trứng counter; at 2 it leaves and 2 Con Lạc Việt tokens (1/1) take free slots (its own slot counts). Needs token scripts (a token-level `turn_start`) and a counter on a token, or an engine "hatch" rule in data. Unmeasured; nothing designed beyond this line.
      → `internal/cards` (tokens), `internal/engine` (`hookTurnStart` skips tokens today).

- [ ] `EFX-058` **The deck search filters only by `monster` / `environment` and runs only from a spell; the Lạc Hồng searches need more.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Since Lua API v31 (`EFX-055` cards 1 and 2, shipped while this was written) `ctx.deck_cards{ kind = "monster" | "environment" }` lists the owner's deck in a private step or a cast gate and `ctx.search(id)` moves one card to the hand. Missing: filters `name` / `contains` / `faction` and the kinds `spell` / `trap` (or a named set, the "Lễ vật" cards), and the private steps offered from monster triggers (Xuống mộ, Bị phá, Khi được Triệu hồi thường, Mỗi lượt). Users: Âu Cơ (Xuống mộ: a Phe Lạc Hồng spell or trap), Kinh Dương Vương (Bị phá: Lạc Long Quân), Vua Hùng Thứ 18 (Mỗi lượt, pay 2 HP: a Lễ vật card), Cao Lỗ (Khi được Triệu hồi thường: Nỏ Thần). Unmeasured; nothing designed beyond this line.
      ⚠️ A shipped Tây Du card waits on this: Taishang Laojun prints only its sacrifice and draw; the summon search for Lò Luyện Đan joins its text when this lands (`CRD-016`).
      ⚠️ Purple-Gold Gourd's "rút 1 lá" clause (`draw = 1` when Golden & Silver Horn Kings is on the field, `EFX-060`) is built and matches nothing until that card ships.
      → `internal/effects` (a new call), `internal/engine` (deck moves, `shuffle` event), the private-decision guards.



- [ ] `EFX-061` **An equip only adds stats and taunt; it has no trigger when attached and cannot grant Bay.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao: +2 ATK +2 DEF to a Phe Lạc Hồng monster; nếu là Sơn Tinh hoặc Thủy Tinh, Triệu hồi ĐB Mị Nương từ tay hoặc deck (an on-attach trigger, a private step for the hand/deck source). Ngựa Sắt: +2 ATK and Bay (an equip grant, read by `attackActions` as Khiêu khích grants are). Unmeasured; nothing designed beyond this line.
      Also owns the +2 DEF of the Nine-* equips: an equip's `equip:` data has no DEF grant (`EFX-059` built DEF bonuses on a unit, not from an equip).
      → `internal/cards` (`equip:`), `internal/engine` (`cast:<h>:<slot>`, `attackActions`), `internal/effects`.

- [ ] `EFX-063` **A face-down card is never shown to the opponent before it fires or leaves.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Mị Châu (Trên sân): the opponent sees her owner's face-down cards. ⚠️ It touches the hidden-information invariant (`RUL-012` redaction points, `TestTrapFaceDownNoLeakToAgent`): the reveal must be an explicit, logged, public state of that card, never a side door. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`View`, `ViewEvents`), `internal/mcpserver`, CLAUDE.md **Hidden information**.

- [ ] `EFX-066` **No effect moves a graveyard card back into the deck.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Đền Hùng – Cội Nguồn Đất Việt (môi trường, Mỗi lượt): xáo 1 quái Phe Lạc Hồng trong mộ của bạn vào deck, rồi hồi 2 HP. Needs a grave → deck move, a shuffle and the `Dưới mộ` marks kept aligned (`dropGraveMark`). Unmeasured; nothing designed beyond this line.
      Since `EFX-059` (closed 2026-11-30) the engine has DEF bonuses, but only on a unit and from an effect; this item also owns Đền Hùng's "+1 DEF to Phe Lạc Hồng" environment aura (the aura path reads `atk_aura` only).
      → `internal/engine`, `internal/effects`.

- [ ] `EFX-067` **A monster has no Khi bị tấn công of its own; only traps redirect an attack.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Chú Cuội (thường, 4/2, Thu hồi; reworked 2026-11-29 because 2/2 Thu hồi was weaker than Shadow Assassin, 5/2 Thu hồi): Khi bị tấn công lần đầu mỗi lượt: chuyển đòn tấn công sang 1 quái khác của bạn. Reuses the redirect machinery (`EFX-035`, `retarget`), from a monster trigger instead of a trap. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`retarget`, attack declaration), `internal/effects`.


- [ ] `EFX-068` **An equip goes only on its caster's own monsters, and grants only bonuses.**
      Raised 2026-11-30 out of `CRD-013` (Vòng Kim Cô). Needs an equip cast onto an opponent's monster (it stays in its caster's zone), a negative ATK grant, and a lock that holds while a named card is on the caster's field. ⚠️ Owner decision 2026-11-30: no ATK or DEF ever reads below 0; the effective ATK must floor at 0 like the existing battle-only mods, and a test must pin it. Unmeasured.
      → `internal/engine` (`fieldCastActions`, `EffectiveATK`, `attackActions`), `internal/cards` (equip data).

- [ ] `EFX-069` **Nothing counts a player's own monsters as they are destroyed.**
      Raised 2026-11-30 out of `CRD-013` (81 Kiếp Nạn: +1 Nạn per Phe Tây Du monster of yours destroyed; at 9, draw 3 and the spell goes to the graveyard). Needs a trigger on a continuous spell when its owner's monster is destroyed (after Bị phá / Xuống mộ, any destroy route), on top of the zone counters on a spell that `EFX-062` shipped. Unmeasured.
      → `internal/engine` (`destroy`, continuous spells), `internal/effects`.

- [ ] `RUL-019` **A Hiến tế cost is fixed; it cannot drop when the sacrificed monster matches.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Lạc Long Quân: Hiến tế 2, or Hiến tế 1 when the sacrificed monster is Phe Lạc Hồng. Close to sacrifice weight (`RUL-014`), which today comes only from an environment and a card id. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`sacrificeSets`, `sacrificeWeight`), `internal/cards` (`cost:`), the UI cost line.

- [ ] `RUL-020` **The table has no shared state such as a water level.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Mực nước, 0-5, shared by both players and public. Thủy Tinh (Đầu lượt của bạn: nâng Mực nước 1; never returned by it), Sơn Tinh (Khiêu khích; Mỗi lượt: hạ Mực nước 1; +1 DEF per level; ⚠️ it must ship with id `son_tinh`, which Núi Dâng checks), Sóng Thần (nâng Mực nước 2, rồi Thu hồi mọi quái có DEF thấp hơn Mực nước, trừ Thủy Tinh), Văn Lang (môi trường: +1 ATK Phe Lạc Hồng; Mỗi lượt: nâng hoặc hạ Mực nước 1), Lạc Hầu (Khi được Triệu hồi thường: nâng hoặc hạ Mực nước 1). To design: whether a level on its own ever returns monsters (or only Sóng Thần), its view, its log line, the agent prompt. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`Game`, views), `internal/effects`, `ui` (a table marker), `internal/agent/claude.md.tmpl`.

- [ ] `RUL-021` **A player only ever summons onto their own field and never takes the opponent's hand cards.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Trọng Thủy (sử thi, 4/3): Chỉ Triệu hồi thường lên sân đối thủ; đối thủ điều khiển. Đầu lượt của bạn: lấy ngẫu nhiên 1 lá trên tay đối thủ về tay bạn. Rời sân: bạn rút 1 lá. The opponent controls him, so they can attack with him or pay a Hiến tế with him to be rid of him; both make him leave, and his owner draws. ⚠️ Ownership vs control (graveyard, collection, decks) and hidden information (the taken card) need a spec. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (summon, `Unit` owner), `internal/match` (hidden info), CLAUDE.md **Hidden information**.

- [ ] `RUL-022` **Two monsters can never share a slot.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Cây Tre Trăm Đốt (phép tức thời, sử thi, "khắc nhập"): gộp 2 quái của bạn thành 1 trong ô của quái thứ nhất, ATK và DEF cộng lại; the other slot empties. Proposed rules, for the owner: the merged unit keeps both cards' effects and keywords and the first one's stance; it counts as one monster (one Hiến tế, one attack); destroyed, both cards go to the graveyard and each runs its own Bị phá / Xuống mộ; Thu hồi returns both; its equips stay on it. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`Unit`, `leaveField`), views, `ui` (a stacked slot).

- [ ] `RUL-026` **A battle against a monster in Defense still damages its owner: the winner's ATK above the DEF comes off the defender's HP.**
      Raised 2026-12-01 by the owner: "đổi luật là tấn công thế thủ ko trừ máu nữa". Today `resolveBattle` (`internal/engine/battle.go`) applies `diff = ATK − DEF` to the defender's owner for a Defense target exactly as for an Attack target (`case diff > 0: g.damage(opp, diff)`), and the rules text and the agent's lessons rely on it ("Losing a battle costs (ATK-DEF) HP even in Defense", lesson A4; "Excess ATK over a target's ATK/DEF is damage", A10).
      **To build:** no HP damage when the attacker beats a Defense monster; the monster is still destroyed (Bất tử, wards as today). **Owner decision 2026-12-01:** the attacker's owner still loses `DEF − ATK` when the attack bounces off a higher DEF (today's `case diff < 0: g.damage(p, -diff)` stays); only the defender's side changes.
      **What moves with it:** Elf Archer, Cavalier, Erlang Shen and Huntsman's −DEF on attack lose their damage value and keep only the kill (their texts say nothing about damage, so no text changes, but their worth drops); Defense becomes a real wall, so Stone Golem / Thornbush / Treant decks gain; the agent prompt, `docs/HowToPlay.md` + `HowToPlayDialog` (edit both), the battle tests that pin the damage, the card-design register's note on −DEF cards, and the merged lessons (A4, A10) need rewording. Unmeasured.
      → `internal/engine/battle.go` (`resolveBattle`), `internal/agent/claude.md.tmpl`, `docs/HowToPlay.md`, `ui/src/components/help/HowToPlayDialog.tsx`.

- [ ] `RUL-027` **There is no redraw: a player keeps whatever opening hand the deal gives, however bad.**
      Raised 2026-12-01 by the owner: "tính năng redraw đầu trận, trong trường hợp tay brick khá nặng đầu game". The lessons record it as a real loss cause: "Sacrifice-hand lock: a hand full of sacrifice cards with an empty field means death" (D32), "going first with an opening hand of only defensive / weak cards is very unfavourable" (game 5).
      **Owner decisions 2026-12-01:** the **whole hand** goes back and is redrawn, same size; **once per player, free, only at the start of the match** (before turn 1's first action); **the opponent learns that you redrew** (never which cards); no measurement needed (a bricked opening is the owner's own play experience).
      **To design:**
      - when exactly: after the coin toss and `order`, both seats, the first player first (each decision a legal action, `redraw` / `keep`, through `Apply`, so seed + log still replay; the shuffle uses `g.rng` after the deal, so a seed's RNG order changes from the first redraw on);
      - what is public: a `redraw` event {player} both seats see, no cards; the human's 45 s timeout keeps the hand; the agent's prompt says when a hand is a brick (no monster it can summon without a sacrifice, no ATK ≥ 4 in the first turns).
      → `internal/engine` (`PhaseSetup`, the deal in `New` / `order`), `internal/match` (timeout), `ui` (`CoinToss` or a new opening dialog), `internal/agent/claude.md.tmpl`.

- [ ] `RUL-028` **Each player opens with 3 cards; the owner wants 4.**
      Raised 2026-12-01 by the owner: "nâng số lá ban đầu là 4". `DefaultRuleset` (`internal/engine/types.go`) sets `StartHand: 3`; the deal alternates from the first player (`RUL-008`). Raising it changes every seed's draws, so the tests that pick a seed for a known hand (about 50 read `StartHand`) and the docs that say 3 (`docs/HowToPlay.md` + `HowToPlayDialog`, the agent prompt) move with it; the hand limit (`MaxHand` 5) leaves one free slot after the turn-1 draw. Builds with `RUL-027` (a redraw redraws 4). Unmeasured.
      → `internal/engine/types.go` (`DefaultRuleset`), the seeded tests, `docs/HowToPlay.md`, `ui/src/components/help/HowToPlayDialog.tsx`, `internal/agent/claude.md.tmpl`.

- [ ] `AGT-018` **The post-game review replaced ten games of merged lessons with one game's notes.**
      Raised 2026-12-01 in a lessons review. `agent/lessons.history/20261201-015830.md` holds the merged lessons of 10 games (1445 words, sections A-D, 37 points); the review of the next game (game 11, `runs/20261201-015830/agent-stream.jsonl`) first submitted a merge of 1537 words, which `submit_lessons` refused ("too long: 1537 words (max 1500)"), and the retry submitted only game 11's notes (338 words). The committed file then still held the 5-game merge.
      **The trap:** the review prompt (`reviewPrompt`, `internal/agent/launcher.go`) asks for one merged set within 1500 words, but says nothing about what to do when the merge is too long, so the shortest way to pass the cap was to drop the old lessons. Fix candidates: the refusal text and the prompt say to compress or drop the weakest old points, never all of them; or the server refuses a submission that loses most of the old text; the caps (`maxLessonsWords`, `maxLessonsBytes`) stay (CLAUDE.md invariant).
      **Repaired 2026-12-01:** the merged lessons of all 11 games (1436 words, 39 points) were rebuilt from the 10-game file and game 11's notes and committed with this entry; the prompt fix is still open.
      → `internal/agent/launcher.go` (`reviewPrompt`), `internal/mcpserver/tools.go` (`submit_lessons`), `agent/lessons.md`.

- [ ] `RUL-023` **A match can only end by HP or an empty deck; the human cannot concede when the game is lost.**
      Raised 2026-11-29 by the owner: "cơ chế đầu hàng sớm, khi bị bất lợi ko thể lật kèo". Nothing designed.
      **To design:** a legal action (`concede`, any phase, either seat, never during the coin toss?) that goes through `Apply` so the log and a seed still replay the match; a `game_over` with a reason (`concede`) the UI, the log and the agent prompt read; a confirm step in the UI ("Đầu hàng?") with a key; the post-game review still runs. **Owner decision 2026-11-29: the agent may concede too** when it cannot play on ("agent có thể đầu hàng sớm nếu ko chơi tiếp dc"): the action is in its `legal`, and the prompt says when (no way back, e.g. lethal on board and no answer), so it never concedes a game it can still turn. ⚠️ A conceded match must still reach game over through the one engine path, so `MaskHidden`, the review and `submit_lessons` behave as after any loss.
      → `internal/engine` (actions, game over), `internal/match`, `ui` (agent panel or table menu), `internal/agent/claude.md.tmpl`.

- [ ] `CRD-010` **MYT has no Lạc Hồng faction or cards yet; the 34 cards and their effects are fixed.**
      Raised 2026-11-29 out of `CRD-006`. Owner decisions 2026-11-29: the names below, then every effect, stat and cost below (approved the same day); effects designed for the legend first, beyond today's engine where it fits, with the missing engine work filed as its own items; four play styles so one faction builds several decks; more cards than other factions; a rarity skew is fine; four legendaries; MYT may grow past 55 and split into MYT-1 and MYT-2. Faction id `lac_hong`, label "Lạc Hồng". The cards today's engine can build ship first as `CRD-015`, in parallel with the engine items.

      **The card list** (sections, cards, effects, what each waits on, counts, the owner's approval) is in `docs/factions/lac_hong.md`.

      Mị Nương's +3 ATK and Bất tử (1) to Sơn Tinh / Thủy Tinh is buildable with the `EFX-056` grants; she waits only on `EFX-061` (the sính lễ summon).

      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`, `internal/engine` (`Factions`), `ui/src/theme` (`faction.lac_hong`).

- [ ] `CRD-011` **MYT has no Cổ Tích (Fairy Tale) faction or cards yet; the 21 cards and their effects are fixed.**
      Raised 2026-11-29 out of `CRD-006`. Owner decisions 2026-11-30: effects designed for the story first, as Tây Du (`CRD-013`), with the missing engine work filed as its own items; **two play styles only** (a third, Phù thuỷ và phép lạ, was proposed and dropped); environments each with their own mechanic, not one shared shape; no trap may repeat another trap's mechanic, in this faction or in the game, and the traps lean on the faction. Faction id `fairy_tale`, label "Cổ Tích" (so it never reads as BAS's Rừng). The cards today's engine can build ship first as `CRD-017`.

      **The card list** (sections, cards, effects, what each waits on, counts, the owner's approval) is in `docs/factions/fairy_tale.md`.

      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`, `internal/engine` (`Factions`), `ui/src/theme` (`faction.fairy_tale`).
- [ ] `CRD-012` **MYT has no Nghìn Lẻ Một Đêm faction or cards yet.**
      Raised 2026-11-29 out of `CRD-006`. Theme: Arabian Nights, e.g. the lamp djinn, the flying carpet (Bay), the forty thieves, the roc (proposals). About 12-13 cards.
      Its cards go in `data/cards/myt.yaml` (series `MYT`, numbered from 1), with art and an art record each (`data/cards/art/`), names in English with `name_vi`. The faction id and label join `engine.Factions` with this wave's first card, with a theme token `faction.<id>` (`ui/src/theme`); the agent prompt lists it from the same slice (`TestPromptFactions`). Each card needing an engine capability the Lua API lacks gets its own item rather than blocking the wave. Owner decisions 2026-11-29: series `MYT` "Miền Cổ Tích", four factions (this one among them), one faction per wave, about 55 cards over the series, its own pack at 100 vàng. ⚠️ **Still the owner's to decide:** the card list (names, stats, rarities, effects), proposed and approved per wave before anything is built.

- [ ] `CRD-013` **MYT has no Tây Du faction or cards yet; the 32 cards and their effects are fixed.**
      Raised 2026-11-29 out of `CRD-006`. Owner decisions 2026-11-30: effects designed for the story first ("muốn hiệu ứng theo truyện hơn"), beyond today's engine where it fits, with the missing engine work filed as its own items; added at the owner's request the gourd, the 72 transformations, the alchemy furnace, environments such as the Heavenly Palace, and more traps. Faction id `tay_du`, label "Tây Du". The cards today's engine can build shipped first as `CRD-016` (19 cards, 2026-11-30).

      **The card list** (sections, cards, effects, what each waits on, counts, the owner's approval) is in `docs/factions/tay_du.md`.

      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`, `internal/engine` (`Factions`), `ui/src/theme` (`faction.tay_du`).
- [ ] `CRD-017` **None of the Cổ Tích cards today's engine can build exists yet.**
      Raised 2026-11-30 out of `CRD-011`: the 17 cards marked `CRD-017` there, 1 of them with part of its effect (Sói Già, Cô Bé Quàng Khăn Đỏ, Người Thợ Săn, Bà Ngoại, Heo Nhà Rơm, Heo Nhà Gỗ, Heo Nhà Gạch, Khu Rừng Tối, Bà Tiên Đỡ Đầu, Hoàng Hậu Độc Ác, Lọ Lem, Hoàng Tử, Bạch Tuyết, Hoàng Tử Ếch, Gương Thần, Táo Độc (destroys the attacker while Hoàng Hậu Độc Ác is on the field, `destroy = "attacker"`, `EFX-064`), Giày Thuỷ Tinh with the Bất tử only), plus the `fairy_tale` faction (id, label "Cổ Tích", theme token `faction.fairy_tale`) and the tokens Sói Con and Chú Lùn. Each card needs art and an art record. ⚠️ Bà Tiên Đỡ Đầu's pick is a private step over the hand (`hand_cards` by name); a card shipped with part of its effect prints only the part it does.
      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`.

- [ ] `CRD-014` **The MYT pack is on the shelf but cannot be bought.**
      Raised 2026-11-29 out of `CRD-006`. `data/packs/myt_booster.yaml` carries `coming_soon: true`: the shop shows it with a "Sắp ra mắt" badge and a disabled `Mở gói`, and `POST /api/packs/myt_booster/open` answers 409. Launch, once `CRD-010`..`CRD-013` are done: pack art (`image:` plus an art record, as `pack_bas_booster`), delete `coming_soon`, a pin test for the MYT pool (count, numbering, normal printing first, as `TestBasicPoolHasFiftyFiveCardsNormalFirst` for BAS), and a few faction-less cards if the four factions fall short of about 55. ⚠️ The pack's loader checks that every rarity its slots weigh has a card only once `coming_soon` is gone: each rarity (common, rare, epic, legendary) needs at least one MYT card by then.
      → `data/packs/myt_booster.yaml`, `data/cards/myt.yaml`, `internal/shop` (`TestLoadBasBooster` pins the MYT pack as coming soon), `internal/cards`.

- [ ] `CRD-008` **A card can hold only one faction.**
      Raised 2026-11-28 by the owner: "các phe mới cho series mới", then "1 quái thuộc nhiều phe được". The new factions themselves moved to `CRD-010`..`CRD-013` on 2026-11-29 (`CRD-006`); what stays here is a monster in several factions.
      **Today.** The factions are Go data, `engine.Factions` (`dragon` Rồng, `goblin` Goblin, `forest` Rừng, `knight` Hiệp sĩ). A new one needs its id and label there, a theme token `faction.<id>` in `ui/src/theme`, and the agent prompt lists it from the same slice (`TestPromptFactions`).
      **Owner decision (2026-11-28): a monster may belong to several factions.** This overturns the `CRD-005` rule "one faction per card" (`faction: <id>`, a single value).
      ⚠️ **It is a sweep, not a data change.** `Card.Faction` is one string everywhere it is read: `Presence.Matches` (Hiện diện, `sacrifice_match`, `sacrifice_all`, `count_own_field`, `hand_cards`), the equip and environment limits (`equip.faction`, `environment.faction`), `own_field()` / `opp_field()` / `ctx.event` in Lua (scripts compare `.faction == "goblin"`, Goblin Trap and Knight's Challenge among them), the views and MCP results, `GET /api/cards`, the catalog and deck-builder filters, `FactionLine`, and the agent prompt. A list needs a rule for each ("matches if any of its factions matches" is the obvious one), a YAML shape (`faction: [a, b]` beside the single form), and a Lua shape that keeps the shipped scripts working.
      ⚠️ **Still the owner's to decide:** whether BAS cards may join the MYT factions. The factions were chosen 2026-11-29: Lạc Hồng, Fairy Tale (Cổ Tích), Nghìn Lẻ Một Đêm, Tây Du (`CRD-010`..`CRD-013`).
      → `internal/engine/types.go` (`Factions`, `Card.Faction`, `Presence`), `internal/cards`, `internal/effects` (ctx tables), `data/cards/effects/*.lua`, `ui/src` (filters, `FactionLine`), `internal/agent/claude.md.tmpl`.

- [ ] `RPL-001` **A finished match cannot be replayed.**
      Raised 2026-11-19 out of spec section 10. The input would be the per-match `log.jsonl`; determinism of the engine given the log is unverified.


- [ ] `COL-006` **Part B of the collection: currency is never earned, and there is no pity or duplicate rule.** Pack prices and the starter wallet were split off on 2026-11-26 and shipped as `COL-007`.
      Split from `COL-004` on 2026-11-25. **Open design questions** (unmeasured, nothing built): how currency is earned now that packs cost 100 (a match win, a daily grant); whether a torn pack whose open call failed has been paid for (`Buy` charges only on success today); pity rules (the duplicate cap and trading spare copies moved to `COL-008` on 2026-11-28); whether the agent has a collection. ⚠️ With a 1000 starter balance and no way to earn, an account that has spent it can no longer open packs: earning is the next piece.
      → `internal/shop`, `internal/server/packs.go`, `internal/collection`.

- [ ] `COL-008` **A collection keeps every pull without limit, and a spare copy cannot be traded.**
      Raised 2026-11-28 by the owner: "bộ sưu tập mỗi lá max 3 với mỗi bản in, khi trên 3 lá có option bán lấy tiền để xoay vòng mua pack, giá bản in sẽ cao hơn dần dựa vào tỉ lệ trúng được". Revised the same day: "bỏ tính năng bán này cho hệ thống, đổi lại bán black market, kiểu trading giống card game ngoài đời". Nothing built, nothing measured.

      **Today.** `collection.Buy` adds 1 to `(user, card_id, printing)` for each pull with no cap (`internal/collection/collection.go`). A deck may hold at most 3 copies of a card (`cards.MaxCopies`, printings counted together), so a 4th copy of a printing can never be used. Vàng only flows into the shop (`COL-007`); nothing moves cards or vàng between accounts.

      **What the owner asked for.**
      - At most 3 copies of each card **per printing** in a collection (first request; not withdrawn by the revision).
      - **No sale to the system.** The game never buys a card back for vàng.
      - **A black market instead: players trade with each other**, like a real card game. One account lists a printing, another pays vàng for it, and the card and the vàng change hands.
      - The first request's "a rarer printing is worth more" now comes from the market: players set the prices.

      **Proposals (mine, not decided).**
      - **A listing** is (seller, card, printing, price in vàng). Listing takes the copy out of the seller's collection (escrow), so it cannot also sit in a deck or be listed twice. Cancelling puts it back.
      - **Buying is one transaction:** check the buyer's balance and the cap, then move the vàng to the seller and the copy to the buyer, all or nothing, as `Buy` does today.
      - **A `#market` page** lists open listings with filters like the catalog (card, printing, rarity, faction, price), plus "Rao bán" from a printing you own in `#cards`. A price hint per printing (its pull odds from `bas_booster`: `normal 55, foil 33, fullart 11, manga 1`) can guide sellers without fixing a price.
      - Every route sits behind the session gate, with the JSON content-type guard (415) and `maxCreateBody` (413) on its POSTs.

      ⚠️ **Questions only the owner can answer:**
      - **Who trades.** Every account lives in one SQLite file on the owner's machine. A market there is between accounts on that machine (family, a second account), not strangers. Trading with other people means leaving loopback, which the invariants forbid without real auth and TLS first (CLAUDE.md, the `/mcp` bullet). Is a same-machine market what is wanted?
      - **The cap.** What happens to a 4th pull while every printing is capped at 3: kept until listed, or does the cap stop only buying?
      - **The trade shapes.** Vàng only, or card-for-card swaps too? A fee per sale (a vàng sink)? Does a listing expire?
      - **The agent.** Can Claude list or buy? The agent has no collection today (`COL-006`).
      - **Existing holdings.** An account that already holds more than 3 of a printing: does it keep the excess?

      ⚠️ **This is not `COL-006`.** `COL-006` keeps earning vàng from play (a match win, a daily grant), pity, and whether the agent has a collection. A market moves vàng between players but creates none, so the economy still needs `COL-006`.

      → `internal/collection` (`Buy`, new listing / purchase transactions), `internal/store` (migrations for listings), `internal/server` (gated routes), `ui/src` (`#market`, the `#cards` detail).

- [ ] `WEB-026` **The UI is English only where `WEB-025` put it: card names and card text. Everything else stays Vietnamese.**
      Raised 2026-11-30 out of `WEB-025` (owner scope: cards first). Still Vietnamese by design: UI chrome, log sentences, the type/kind line, status pills, the "Chỉ Triệu hồi thường" chip, HowToPlay. Also Vietnamese-structured inside English card text: the cost-line connective words ("Phe", "tên có", "Hiến tế (1 Phe Goblin)") and the Sacrifice keyword's English explanation example.
      ⚠️ `DeckEditor`'s dirty snapshot sorts by display name, so a language switch with the editor open would mark it dirty. Unreachable today (the settings open from the start screen and the duel only), but a full EN UI that adds a switch inside the editor must sort the snapshot by card id first.
      → `ui/src` (every component with a Vietnamese literal, `describeEvent`, `rulesLines`, `HowToPlayDialog`), `internal/cards/keywords.go` (`explain_en`).

## Decided against — do not re-raise

- `CRD-001` **No tool turns `cards.cdb` into the YAML card format. Refused 2026-11-29 by the owner.**
      Raised 2026-11-19 out of spec section 10 (`docs/superpowers/specs/2026-11-18-agent-arena-design.md`, which already listed the `cards.cdb` import as a non-goal). `cards.cdb` is YGOPro's SQLite database of about 10,000 Yu-Gi-Oh cards (count from the spec, not re-measured); the idea dates from when the game started from Yu-Gi-Oh's rules.
      **Why refused:** the game now has its own pool (series `BAS`, 55 cards in `data/cards/basic.yaml`), its own rules and its own Lua effect API (v28). YGOPro's effect scripts target a different engine and cannot run here, so an import would bring names and stats only. Importing another game's card set also runs against the owner's own series (`CRD-006`).
      **Reopen as a new item (a new code, not this one) when:** the owner wants a bulk import from a card database whose content the project may use, in a format this engine's rules can express.

- `AGT-003` **No startup check or fallback for `--append-system-prompt-file`. Refused 2026-11-25 by the owner.**
      Raised 2026-11-19 in Task 10. It works (Task 10 smoke run and E2E 1 in `docs/notes/claude-cli-spike.md`, and every match since), but a CLI upgrade could drop it. ~~silently~~ — corrected 2026-11-25: a dropped flag would most likely make the CLI refuse to start (`unknown option`), which the UI shows as `stopped` with the stderr, so the failure would be loud, not silent (inferred, not tried with a fake flag).
      **Re-checked 2026-11-25 on `claude` 2.1.332:** still no option line of its own, but the `--bare` description now names `--system-prompt[-file]` and `--append-system-prompt[-file]` among the ways to give context, so the `-file` form is acknowledged by the CLI's own help. Risk lowered; after a CLI upgrade, `claude --help | grep -n "append-system-prompt"` is the check. ⚠️ Fallback `--append-system-prompt <content>` hits the ~32K Windows command-line limit once lessons grow (lessons alone may reach 16 KiB). No startup check added (owner decision 2026-11-25, see below).
      → `internal/agent/workdir.go` (`BuildArgs`).
      **Why refused:** the flag works in every match so far, `claude` 2.1.332's own help names it (`--append-system-prompt[-file]` under `--bare`), and losing it would fail loudly (agent `stopped` with stderr), so a check or a fallback buys little; the fallback would also hit the ~32K Windows command-line limit.
      **Reopen as a new item (a new code, not this one) when:** a CLI upgrade makes the agent fail to start with an unknown-option error, or `claude --help | grep -n "append-system-prompt"` no longer finds the `[-file]` form.
