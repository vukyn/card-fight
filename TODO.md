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
| `EFX-055` | done | Eleven faction-less (dùng chung) cards approved 2026-11-28, all shipped: cards 10, 7, 8, 1, 2, 6, 11, 5 on 2026-11-29, 3 and 4 on 2026-11-30, and card 9 on 2026-12-01 as Nullify (no 66, Hư Không Hoá, epic trap, limit 2; Lua API v50 `opp_draw`) |
| `EFX-056` | done | Targeted Trên sân auras (`grants`: ATK and Bất tử to named cards, tokens or a faction), `count_own_field{ token = true }` and an equip name bonus (Lua API v40), closed 2026-11-30; Tang Sanzang, White Dragon Horse, Bull Demon King, Ruyi Jingu Bang (MYT 30-33), Lac Lord, Bo Chinh (MYT 34-35); every legendary now has a `fullart` printing; the grants and the token count are ready for Mị Nương (waits on `EFX-061`), Lạc Long Quân and Giày Thuỷ Tinh |
| `EFX-057` | done | A token that hatches: `hatch` token data, an egg counter at its owner's turn start, then placements of the child token; Au Co (MYT 68) and the Hundred-Egg Sac, closed 2026-12-01 |
| `EFX-058` | done | Deck search widened (Lua API v51): `deck_cards` filters by name, contains, faction and tag and lists spells and traps, `search` runs from monster triggers, cards carry tags (Lễ vật); shipped Kinh Duong Vuong, Cao Lo, Golden & Silver Horn Kings, Hung King XVIII and Taishang Laojun's search, closed 2026-12-01 |
| `EFX-059` | done | DEF bonuses and timed ATK/DEF mods (`ctx.add_def`, `bonus`, `boost` with `lasts`, `set_stance`, trap `target_def`; Lua API v37), closed 2026-11-30; Saint Giong, Golden Bamboo, Fifty Up Fifty Down, Rising Mountain (MYT 6-9); environment and equip DEF moved to `EFX-066`, `EFX-061`, `EFX-062`, `CRD-011` (environment DEF done with `EFX-066`, 2026-12-01) |
| `EFX-060` | done | Thu hồi by effect, to hand or deck: `ctx.recall(player, slot, to)` and the attacked-trap results `attacker` / `draw` (Lua API v42), Thu hồi a general in-text keyword, Shadow Assassin's chip reads "Sau khi tấn công: Thu hồi", closed 2026-11-30; Princess Iron Fan, Purple-Gold Gourd (MYT 36-37); Sóng Thần shipped with `RUL-020` |
| `EFX-061` | done | Equip DEF and Bay grants, the equip trigger Khi gắn (`equip_attached`, `ctx.equipped()`), monster `summon_by_tag` and `one_per_field` (Lua API v54), closed 2026-12-01; Nine-Tusk Elephant, Nine-Spur Rooster, Nine-Mane Horse, Iron Horse and Mi Nuong (MYT 59-63) |
| `EFX-062` | done | A continuous spell may carry a script, zone counters (Lẫy, Kim Đan), its own Mỗi lượt activation and a one-per-field rule, Lua API v45, closed 2026-12-01; Divine Crossbow, Golden Turtle, An Duong Vuong, Alchemy Furnace (MYT 39-42); Mị Châu still waits on `EFX-063` |
| `EFX-063` | done | A face-down card can be exposed to the opponent and still fire: live by a unit with `exposes_sets` (My Chau), or until it leaves by an `opp_summon` trap's `reveal_sets` (Fiery Golden Eyes), logged as `expose`, Lua API v55, closed 2026-12-01 |
| `EFX-064` | done | A trap window when an own monster is destroyed in battle (`ally_battle_destroyed`) and trap results that destroy a monster by effect (`destroy = "killer"` / `"attacker"`), `flying` on `ctx.event.attacker` (Lua API v38), closed 2026-11-30; Lời Hẹn Ước (MYT 10); Táo Độc and Thiên La Địa Võng ship with `CRD-017` / `CRD-016` |
| `EFX-065` | done | A card created into the hand by effect (`ctx.create_card`, Lua API v46), which vanishes instead of reaching the graveyard or a deck, closed 2026-12-01; Lang Lieu (MYT 43) |
| `EFX-066` | done | Hung Temple / Đền Hùng (MYT 60): environment `def` aura and `ctx.grave_to_deck` (Lua API v53; a public pick of a Lạc Hồng graveyard monster, shuffled into the deck, then heal 2), closed 2026-12-01 |
| `EFX-067` | done | A monster that deflects an attack once per turn (`deflect` card data, a public slot-or-skip decision after the trap window); Cuoi (MYT 69), closed 2026-12-01 |
| `EFX-068` | done | An equip cast on an opponent's monster (equip `target: opponent`, zone `equip_opp`), with a negative ATK grant floored at 0 and a lock while a named card is on the caster's field, closed 2026-12-03; Golden Headband / Vòng Kim Cô (MYT 70) |
| `EFX-069` | done | A continuous spell that counts its owner's own monsters destroyed and acts at a threshold: trigger `ally_destroyed`, `ctx.retire`, counter `tribulation`; Eighty-One Tribulations (MYT 71), closed 2026-12-03 |
| `EFX-070` | done | Traps that act after firing, closed 2026-12-01: `attacked` results gain `token`, `lock_attacker`, `summon`; `opp_summon` gains `summoned = "sleep"` (Lua API v47); Spider Web (MYT 44), Brick House Pig, Brick Wall, Cursed Spindle (MYT 45-47, faction `fairy_tale`) and 72 Transformations' Monkey Clone token |
| `EFX-071` | done | An environment may carry Đầu lượt (`turn_start`) and the new Đầu lượt của đối thủ (`opp_turn_start`), Lua API v44, closed 2026-11-30; Flaming Mountains (MYT 38) |
| `EFX-072` | done | `attack_needs` card data: a monster attacks only while another unit on its field matches ("Đang ngủ" otherwise), closed 2026-12-01; Sleeping Beauty ships with `CRD-017` |
| `EFX-073` | done | Thu hồi a monster to its owner's deck by effect, then shuffle (a token vanishes), shipped with `EFX-060`, closed 2026-11-30; Purple-Gold Gourd (its draw clause matches Golden & Silver Horn Kings since `EFX-058`) |
| `EFX-074` | done | Decision options follow the language, superseded by `AGT-016` (a required `label_en` twin on every option, Lua API v43) rather than ids the client resolves; the dialog window titles and log sentences stay Vietnamese on purpose (UI chrome, `WEB-026`), only option labels follow the language; closed 2026-11-30 |
| `EFX-075` | open | A Lua call that heals the opponent, for Borrowed Luck (draw 1, the opponent heals 2 HP) |
| `EFX-076` | open | The Cự Thú group: one per field across both fields by tag, and a free summon to your own field while the opponent has one (River Serpent) |
| `EFX-077` | open | A turn-start effect that runs for a foreign unit's controller (Molten Giant: its controller loses 2 HP) |
| `EFX-078` | open | A trigger on the opponent's third summon of a turn, any kind, tokens counted, with the monsters summoned that turn readable (Omen Comet, Falling Stars) |
| `EFX-079` | open | An effect that sacrifices every monster on both fields (Omen Comet) |
| `EFX-080` | open | Negate monsters' effects and keywords, until the end of a turn or while a card stands (Royal Edict, Silencing Seal) |
| `EFX-081` | open | A step the opponent decides, and Thu hồi về deck from a spell (Scales of Fate) |
| `EFX-082` | open | A trigger on each Special Summon of the opponent, for the rest of a turn or while a continuous spell stands (Night Owl, Lookout Tower) |
| `EFX-083` | open | An attack lock on a condition that is read all the time (Barren Waste: the side with more monsters cannot attack; it destroys itself at the end of a turn with equal counts) |
| `EFX-084` | open | Mill the top N cards of the opponent's deck (Bookworm, Hungry Ghost, Whirlpool, Bottomless Well) |
| `EFX-085` | open | Summon limits by faction while a continuous spell stands, with a purge when it lands (Law of One, Single Banner) |
| `EFX-086` | open | A trap trigger on the opponent's draw or search effect (Bottomless Well) |
| `EFX-087` | open | Discard the whole hand by an effect and draw that many, both players (Clean Slate) |
| `EFX-088` | open | `ctx.damage` in a spell's `on_cast` (Fireball, Volcanic Burst) |
| `EFX-089` | open | A trigger on the opponent taking effect damage (Nightmare Room: +1 more) |
| `EFX-090` | open | Turn the opponent's heals into HP loss while a card stands (Bitter Fruit) |
| `EFX-091` | open | A trap result that deals damage (Backfire) |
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
| `CRD-010` | done | MYT faction Lạc Hồng: the 34 approved cards in four play styles (36 shipped, the three wedding gifts counted apart), every one shipped, closed 2026-12-01 |
| `CRD-011` | done | MYT faction Cổ Tích (Fairy Tale): the 21 approved cards in two play styles, every one shipped with art (`EFX-070`, Rừng sâu MYT 72-78, the palace `CRD-017` MYT 79-88, Enchanted Castle MYT 89 with environment `stance` / `own_only`), closed 2026-12-04 |
| `CRD-012` | refused | MYT faction Nghìn Lẻ Một Đêm (Arabian Nights): dropped 2026-12-05 by the owner, MYT keeps three factions |
| `CRD-013` | done | MYT faction Tây Du: the 32 approved cards in three play styles, every one shipped with art (`CRD-016` and the engine items `EFX-056`, `EFX-058`, `EFX-060`, `EFX-062`, `EFX-063`, `EFX-068`, `EFX-069`, `EFX-070`, `EFX-071`, `EFX-073`), closed 2026-12-03; decks in `CRD-026` |
| `CRD-014` | open | Launch the MYT pack: its art, drop `coming_soon`, a series pin; its three factions are complete (89 cards) |
| `CRD-015` | done | First Lạc Hồng wave shipped: Lac Viet Warrior, Coconut Boy, Mai An Tiem, Square Rice Cake, Hung King's Offering (MYT 1-5, with art), the `lac_hong` faction and `own_field()` in `on_cast` (Lua API v34), closed 2026-11-29 |
| `CRD-016` | done | First Tây Du wave shipped: 19 cards (MYT 11-29, Taishang Laojun partly, 72 Transformations without its token until `EFX-070`), 3 tokens and the `tay_du` faction, closed 2026-11-30 |
| `CRD-017` | done | First Cổ Tích waves, the cards today's engine can build: Rừng sâu (MYT 72-78) and the palace (MYT 79-88, Dwarf token), with art; closed 2026-12-04 |
| `CRD-018` | done | Bilingual card data: every card keeps `name_vi` and a `text_en` beside each `text`; keyword, faction and counter labels carry `label_en`; `GET /api/counters`; `data/cards/GLOSSARY.md`, closed 2026-11-30 |
| `CRD-019` | done | The four shipped decks take the shared `EFX-055` cards for their play styles (Rồng: Grave Calling, Wayfinding, Arcane Ward; Rừng: Cataclysm, Warding Charm, Grave Calling; Goblin: Cataclysm, Sealing Rune; Hiệp sĩ: Blood Resurrection, Arcane Ward, Fortune Reading, Guardian Veil), closed 2026-12-01; unmeasured in play |
| `CRD-020` | done | Four shipped Lạc Hồng decks, one per play style, with faction-less BAS cards as mercenaries (`lac_hong_swarm`, `lac_hong_water`, `lac_hong_crossbow`, `lac_hong_growth`), closed 2026-12-01; unmeasured in play |
| `CRD-021` | done | Dark Knight rebalanced to 7/4, Khi tấn công −1 ATK / −1 DEF, the extra attack costs 3 HP (HP above 3); Knight Commander keeps −2/−2, closed 2026-12-04; unmeasured in play |
| `CRD-022` | done | Each wedding gift gained one effect of its own, closed 2026-12-03: Nine-Tusk Elephant never recalled by the water, Nine-Spur Rooster immune to effect destroys and draws 1 when its monster slays, Nine-Mane Horse one more attack on attach (Lua API v57); unmeasured in play |
| `CRD-023` | done | Ancient Guardian out of the Lạc Hồng decks: Kén Rể takes Hung Temple, Cổ Loa two Mai An Tiem; Hiến tế monsters 4 to 3 and 3 to 1, closed 2026-12-03; unmeasured in play |
| `CRD-024` | done | Kén Rể (`lac_hong_water`) runs a second environment, Hung Temple, beside Văn Lang, closed 2026-12-03; unmeasured in play |
| `CRD-025` | open | Battle Mage's 2-damage ping beats wall decks with no answer (17 pings, 34 damage in one game); review it |
| `CRD-026` | done | Three shipped Tây Du decks, one per play style, with faction-less BAS cards as mercenaries (`tay_du_pilgrims`, `tay_du_heaven`, `tay_du_demons`), closed 2026-12-03; unmeasured in play |
| `CRD-027` | done | Two shipped Cổ Tích decks, one per play style (`fairy_tale_forest` Rừng sâu, `fairy_tale_palace` Cung điện), with faction-less BAS cards as mercenaries, closed 2026-12-05; unmeasured in play |
| `CRD-028` | open | New faction-less (mercenary) cards modelled on the roles Yu-Gi-Oh staples play (hand traps, board breakers, draw, floodgates); card list not designed |
| `CRD-029` | open | Wave: Shared Fortune, Blood Price, Heaven's Bounty, Typhoon and Ember Imp, faction-less MYT cards buildable today (`CRD-028`); Heaven's Bounty after `RUL-032`, Ember Imp balanced with `CRD-025` |
| `CRD-030` | open | `tay_du_pilgrims` won 1 of 7 games; the deck list changed (3 no-cost bodies for Flowing Sand River x2 and a Golden Headband); measuring before any card change |
| `CRD-031` | open | Goblin Axe (BAS 41) is Iron Sword (BAS 23) limited to Goblins; it becomes +1 ATK per other own Goblin monster (max +4) |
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
| `AGT-018` | done | The post-game review lost 10 games of merged lessons when its merge hit the 1500-word cap; the review prompt and the refusal now say to compress, never drop the old set, and `submit_lessons` refuses a text under 60% of the old word count (old file ≥ 500 words); closed 2026-12-01 |
| `AGT-019` | done | The agent's lessons are split by scope: `general` (1200 words), `as-<deck>` and `vs-<faction>` (600 each); a match reads and rewrites only its three files, closed 2026-12-03 |
| `AGT-020` | done | The MCP tool `search_lessons(query)` reads every lesson file and the game log `agent/lessons/games.md` (one line per finished game), in play and in the review, closed 2026-12-03 |
| `AGT-021` | done | The banter chat's prompt now shows both fields by owner and says "Claude" is the model; an event trigger names the card, its owner and its turn, and a comment landing after the turn moved on is dropped, closed 2026-12-04; unmeasured in play |
| `AGT-022` | done | The agent knows its own decklist: a "Your deck" prompt section (counts sorted by name, never order) and the read-only MCP tool `my_decklist`; its deck cards are masked like hand cards, closed 2026-12-04 |
| `AGT-023` | done | The agent concedes a lost game: a certain loss, or a lost position that has lasted 2 of its turns (field emptied each opponent turn, HP at or below their damage, no card that changes it), checked at each turn start; prompt only, closed 2026-12-04 |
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
| `WEB-027` | done | Four chain UI details after `RUL-018`: an answering trap flies when its link is done, a negated environment no longer flies out of the old one's zone, the chain strip announces only its newest link, the negated / no-target log lines name the owner, closed 2026-12-05 |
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
| `RUL-019` | done | A monster's own Hiến tế can weigh matching monsters more (`cost.sacrifice_weight`, max with the environment weight, minimal sets only), closed 2026-12-01; Lac Long Quan (MYT 48) |
| `RUL-020` | done | Mực nước, a water level 0-5 shared by the whole table (public, starts at 0): every real rise recalls each monster whose effective DEF is below the level, `water_immune` cards stay; Lua API v48 (`ctx.water_level` / `raise_water` / `lower_water`, `on_field` `self_def`), closed 2026-12-01; Thuy Tinh, Son Tinh, Tsunami, Van Lang, Lac Hau (MYT 49-53) |
| `RUL-021` | done | Ownership vs control, closed 2026-12-01: `summon_to: opponent` lands a monster on the opponent's field under their control, every leave goes to the owner's zones and the owner draws (`leave` trigger, "Rời sân"), the owner steals a random hand card at their turn start (public `steal` event); Trọng Thủy (MYT 59) ships; Lua API v52 |
| `RUL-022` | done | Khắc nhập, merge two own monsters into one slot, closed 2026-12-01: the second card lies under the first as material (its printed ATK and DEF added, its effects off); both leave together; Lua API v49 `ctx.merge`; Hundred-Knot Bamboo (MYT 54) |
| `RUL-023` | done | Either seat may concede at any time after the order choice (`concede` through `Apply`, never in `LegalActions`; UI `Đầu hàng` / `Q` with a confirm; the agent only when the loss is certain), closed 2026-12-03 |
| `RUL-024` | done | Chain test gaps left by `RUL-018` closed: a negated `opp_summon` window trap (`TestNegatedWindowTrapSummonAsSkipped`) and a negated / targetless equip or continuous spell flight (`boardEffects` cases), closed 2026-12-03 |
| `RUL-025` | done | Small engine follow-ups of `RUL-018`, all five settled 2026-11-30: the reveal ends before a chain window, one hand_empty check per action, two top-level runs at load, a const `maxWait`, and the spec (not the code) now lists `free_slots` in `cost` |
| `RUL-026` | done | A battle won against a Defense monster destroys it but deals no HP damage to its owner; a higher DEF still costs the attacker `DEF − ATK` (owner 2026-12-01) |
| `RUL-027` | done | Opening redraw: after `order`, both players answer `redraw` / `keep` at the same time, once, free; the other side learns only that you decided, then that you redrew (owner 2026-12-01) |
| `RUL-028` | done | The opening hand is 4 cards (`DefaultRuleset.StartHand`; owner 2026-12-01) |
| `RUL-029` | done | Review leftovers of `RUL-026`/`RUL-027` settled 2026-12-01: a Bất tử-in-Defense test, the opening seal finds `opening_choice` by type, `redrawOpen` reads the action type, two test/comment nits |
| `RUL-030` | open | Hand traps: a card activated from the hand on the opponent's turn to answer a chain (Yu-Gi-Oh's Ash Blossom / Effect Veiler role); rule not decided |
| `RUL-031` | open | Special Summon a monster from the hand onto the opponent's field by sacrificing the opponent's monsters (River Serpent, Molten Giant) |
| `RUL-032` | open | Drawing from an empty deck by an effect loses too (owner, 2026-12-05); today only the Draw phase draw loses |

## Done

What exists today, one paragraph per capability. The full record of every finished code (measurements, traps, rulings, the misreadings on the way) is in [`docs/decisions.md`](docs/decisions.md) under that code. A bug fix or a settled measurement gets no paragraph here: its index row is the summary and `docs/decisions.md` the record.

v2 shipped on branch `v2-agent-arena` (PR #1): rules engine with per-player hidden views, YAML cards/decks, match coordinator with `log.jsonl`, HTTP/WebSocket server with a plain HTML UI, MCP tools for the agent, a launcher that spawns one `claude` CLI session per match and streams it to the panel, and a post-game review that rewrites `agent/lessons.md`. Verified by `go test ./... -race` and one real match against Claude (E2E 1 in `docs/notes/claude-cli-spike.md`). The capabilities themselves predate the code scheme and carry no codes.

**The table and its keyboard.** The UI is React + Chakra in `ui/`, embedded in the binary, and a match is fully playable without a mouse; `V` inspects every visible card on any turn (`WEB-001`, `WEB-011`). Fields are fixed slots and the player picks the empty slot a summon goes to (`RUL-003`), always the slot first and then the stance, for a hand summon and for every effect that places a monster, whose slot and stance steps the engine opens itself (`WEB-023`). Summons, hits, destroys and draws animate, the player's own attacks get the replay arrow, and the game log highlights card names, players and damage (`WEB-008`, `WEB-009`, `WEB-010`). The agent panel shows a model badge and a basic / advanced view, and never the payload of the agent's tool results, which hold its hand (`WEB-007`, `WEB-004`); a "Cách chơi" rules guide opens from the start screen and in a match (`WEB-012`). A chat box lets the player banter with a separate, sandboxed Claude that never reaches the agent that plays (`AGT-008`). Played end to end in a real browser (`WEB-003`).

**The turn and its rules.** A turn runs `draw → main1 → battle → main2 → end`, with the 5-card hand limit enforced by an End-phase discard (`RUL-001`); a monster may attack the turn it is summoned, except on turn 1 (`RUL-004`). A match opens with a coin toss whose winner chooses to go first or second, then a dealt opening hand (`RUL-008`). Summons can cost Hiến tế (sacrifice), optionally only of monsters with a given name or faction, or Trả máu (HP), and cards can self-destruct on set conditions (`RUL-005`, `RUL-009`). Khiêu khích forces attacks onto taunt monsters (`RUL-006`); Hiện diện makes a summon legal only beside a named monster or one of a faction (`RUL-007`, `CRD-005`). A deck holds at most 3 copies of a card, and `data/limits.yaml` can lower a card to 2, 1 or ban it (`RUL-010`). A monster with Bay (`flying: true`) may also attack the opponent's HP directly while they have monsters, but never past a Khiêu khích monster (`RUL-013`, Celestial Dragonkin). An environment can make some of its owner's monsters count as 2 sacrifices: under Dragon Sanctuary a Dragon Egg pays Hiến tế 2 alone (`RUL-014`). A Hiến tế can name each monster it takes, and a card can refuse every Triệu hồi ĐB: Knight Commander needs one Elite Swordsman and one Dark Knight (`RUL-016`). A monster's own cost can weigh matching monsters more: Lac Long Quan's Hiến tế 2 takes one Phe Lạc Hồng monster alone (`RUL-019`). Either seat may concede at any time after the order choice: `concede` goes through `Apply` and ends the game for the other seat; the human confirms it (`Đầu hàng` or `Q`), and the agent is told to concede only a certain loss (`RUL-023`).

**Card effects.** Effects are Lua scripts run in a sandbox, fresh state per call, behind a narrow API (`EFX-001`). A card lists any number of effects, each under a keyword trigger shown as a coloured term with a hover explanation (`EFX-003`, `EFX-017`): Bị phá, Xuống mộ, Tiêu diệt (`EFX-004`), Mỗi lượt and Dưới mộ, activated by their owner (`EFX-005`), Trên sân continuous ATK auras (`EFX-007`), Cuối lượt with counters on a unit (`EFX-011`) and Khi tấn công battle modifiers with extra attacks (`EFX-019`). Effects can offer their owner a decision, kept private when its options would reveal a hand or deck (`EFX-010`); a decision the player leaves open answers itself after 45 s, `Bỏ qua` or else the first option (`EFX-040`), and summon by effect under the "Triệu hồi ĐB" rules (`EFX-009`). Bất tử (survive battle destruction N times a turn) and Thu hồi (return to hand after attacking) are card-data rules (`EFX-012`, `EFX-014`). Scripts can read their owner's public graveyard in any hook, cast gates included, so Dragon Tomb is castable only with a Phe Rồng monster to revive (`EFX-049`). Effects can heal their owner up to the starting HP, with a `heal` event, a log line and a "+N" over the HP box (`EFX-024`). A Thu hồi card goes back into a random position of its owner's hand, and only the owner's own `return` event says which (`hand_idx`); every own-hand flight lands on its real hand index, so two copies of one card in a step no longer share a flight (`EFX-021`, `WEB-017`). Three Bất tử / Thu hồi orderings and the turn-start reset through real `end_turn`s are pinned by tests (`EFX-020`). An effect can read the opponent's field and lock a chosen opponent monster out of attacking until the end of its owner's next turn, shown as a "Bị trói" pill; Binding Roots uses it (`EFX-038`, `EFX-046`).

**The card pool.** 155 cards in two series (BAS 66, MYT 89; `TestShippedDataLoads`), monsters, Lá Phép (see **Spell cards**) and Lá Bẫy, each with art for every printing it has (`WEB-006`). The first BAS wave set the patterns the rest follow: Goblin Scout draws when it reaches the graveyard and Slime may leave a Slime con token (`EFX-001`); Goblin King grows with every other Goblin (`EFX-007`) and needs Goblin Queen, who summons Goblins from the hand (`EFX-008`); Dragon Egg hatches into Dragon Whelp (`EFX-006`), which grows into a Legendary Dragon that gains ATK on each kill (`EFX-011`, `EFX-004`); Squire evolves into Elite Swordsman or Dark Knight by how it fights (`EFX-016`), and both carry their own effects and a Hiến tế 1 price (`EFX-018`, `EFX-019`, `EFX-015`). Elf Archer shrinks the DEF of the monster it attacks by 3 for that battle (`EFX-022`), and Dark Elf pays 3 HP to bring itself back from the graveyard in defense, one free slot at once, several by choice, through `ctx.summon_self` (`EFX-023`). Four more carry a card-data rule and no script: Goblin Warrior has Khiêu khích (`EFX-013`), Phoenix Warrior Bất tử (2) (`EFX-012`, `EFX-029`), Ancient Guardian Hiến tế 1 with Khiêu khích and Bất tử (1) (`EFX-027`) and Shadow Assassin Thu hồi (`EFX-014`). Elf Archer, Dark Elf and Treant came in as replacements for three earlier cards (`CRD-003`); Treant sacrifices another own unit to heal its printed DEF, and Forest Guardian sacrifices itself to heal 4 HP (`EFX-025`, `EFX-026`); both activate only below full HP. Battle Mage deals 2 damage to the opponent instead of attacking, through `ctx.damage` and `ctx.end_attacks` (`EFX-028`). Wolf Pup calls another pup from the deck when destroyed, in a private step, and Stone Golem leaves two Đá vụn 0/2 tokens in defense (`EFX-030`, `EFX-031`). The series is "Thế giới Huyền ảo"; most cards belong to one faction (Phe: Rồng, Goblin, Rừng, Hiệp sĩ), shown in the detail panels and filterable in the catalog and the deck builder, and effects can match by faction (`CRD-005`). The second series, MYT "Miền Cổ Tích", has three complete factions: Lạc Hồng (34 approved cards, four shipped decks; `CRD-010`, `CRD-020`), Tây Du (32 cards, three shipped decks; `CRD-013`, `CRD-026`) and Cổ Tích (21 cards, two shipped decks; `CRD-011`, `CRD-017`, `CRD-027`).

**Spell cards (Lá Phép).** A spell is cast from the hand in Main 1 / Main 2 (`cast:<hand>`), uses no summon and has no per-turn limit, and each side has a row of 3 Phép/Bẫy zones plus one environment zone. An instant spell runs a Lua `on_cast` and goes to the graveyard (Lục túi discards then draws 2; Gió lốc destroys any spell on the field through a public choice); an equip (Kiếm sắt, +2 ATK) sits in a zone tied to one of your monsters and goes to the graveyard when that monster leaves the field; an environment (Rừng cổ thụ, +1 ATK to Rừng monsters) takes the side's environment zone and replaces the old one. The bonuses are part of every ATK the engine reads. The UI draws the zones as strips, the equip is cast through a target step, and the agent prompt and `play` description cover it all (`RUL-011`). A continuous spell (Liên tục) sits in a Phép/Bẫy zone for a number of its owner's turns, pays an HP upkeep at each own End phase and, while it stands, stops every attack of the other side; Forest Labyrinth is the first (`RUL-015`, `EFX-046`). An equip can also react when its monster is destroyed (Khi quái được gắn bị phá); Seed of Life heals its owner 4 HP that way (`EFX-048`). An equip can also fire when its monster slays one in battle, grant immunity to the Mực nước, and give an extra attack when attached; the three wedding gifts use one each (`CRD-022`). An equip can go on an opponent's monster instead, staying in its caster's zone: Golden Headband takes 2 ATK (no ATK reads below 0) and stops that monster attacking while Tang Sanzang stands on the caster's field (`EFX-068`).

**Trap cards (Lá Bẫy).** A trap is set face down from the hand in Main 1 / Main 2 (`set:<hand>`) into the lowest free Phép/Bẫy zone; the opponent sees only a blank face-down card, in the views, the `set` event and Gió lốc's choice. When the opponent declares an attack on you and a set trap (not set this turn) can answer it, the engine pauses before the battle and asks you privately whether to fire it (`choose:trap:<zone>` or `skip`); a human that does not answer in 45 s skips. A fired trap goes to the graveyard and the attack resumes with its effect (and see Chains below). Ancient Oath (Lời Thề Cổ Xưa) is the first: an attack on your Rồng monster loses 3 ATK for that battle. A trap can also answer the opponent's Triệu hồi thường, before that monster's own effect: Goblin Trap sends it back to the hand, or destroys it beside a Goblin (`EFX-033`). A trap can also move an attack to another of your monsters: Knight's Challenge hands it to another Hiệp sĩ, even a direct attack (`EFX-035`). A spell can grant a chosen unit one more attack this turn (Declaration of War, `EFX-035`). A trap can also cancel an attack: Vine Trap stops it and sends the attacker to Phòng thủ, and the cancelled attack still counts as made (`EFX-034`). The agent prompt and the `play` description cover it (`RUL-012`).

**Chains.** An activation, a cast, a fired trap and every triggered effect is a link; the other side may answer it with a set trap that says "Khi đối thủ kích hoạt hiệu ứng" (a private window, 45 s for a human), the answer is a new link, and the chain resolves last in first out. Negating a link keeps what it cost. Triggered effects wait in a queue and run at fixed checkpoints, so a few orders moved by design. Sealing Rune negates any effect of an opponent's monster (`RUL-018`).

**Accounts, collection and decks.** Players register and log in; every API and WebSocket is gated by a session, and a session lost mid-match (another tab logged out, the 30 days ran out) drops to the login screen (`ACC-001`, `WEB-013`). Cards have a series, a collector number, a rarity and per-card printings (`COL-001`). The shop opens packs with published odds in a keyboard-playable animation (`COL-003`); opened cards are kept per account against a balance; the BAS pack costs 100 vàng and a new account starts with 1000, ten packs for a first deck (`COL-004`, `COL-007`). The catalog shows every card and token, what the account owns, and each card's Lua script (highlighted) and art prompt (rendered Markdown) with a copy icon per code box (`COL-005`, `WEB-014`, `WEB-018`). Each account builds named decks from the cards it owns and plays them (`COL-002`).

**Targeted Trên sân auras.** A Trên sân script may return `grants` that give ATK and/or Bất tử to other own units picked by faction, tokens or name, read live by `atk_aura` / `undying_bonus`; `count_own_field{ token = true }` counts own tokens, and an equip's `bonus: { name, atk }` adds ATK on one named unit (Lua API v40, `EFX-056`).
**Option card faces.** A decision option that names a card carries an optional `card` id (`engine.ChoiceOption.Card`, Lua API v41): the script sets it, the engine validates it like an option id, the loader drops an offer whose card is not in the pool, and `DecisionDialog` shows the focused option's card in `CardDetail` plus a thumbnail per carded row; a face-down spell never carries one (`WEB-024`).

**Continuous spells with scripts and counters.** A continuous spell may carry a script with Đầu lượt (after the monsters' and the environment's), Cuối lượt (before the upkeep tick) and Mỗi lượt effects, may omit `turns` (it never expires), may be limited to one copy on a field (`one_per_field`), and its zone holds counters of its own, Lẫy (max 5) and Kim Đan (max 3). The owner activates a zone with `activate:zone:<n>`, once per turn, as a chain link; the UI shows the counters as pills and a "Kích hoạt" cursor stop (Lua API v45, `EFX-062`). Divine Crossbow, Golden Turtle, An Duong Vuong and Alchemy Furnace use it.

**The agent reads English.** The Claude agent reads and writes English only: the engine card copy and the counter labels in views are English, every `choice_options` entry carries a required `label_en` that the agent seam serves as its `label` (Lua API v43), and the prompt, strategy, tool descriptions and review prompt are English, so its reasons, panel text and lessons are too. The player keeps Vietnamese, the UI picks each option label by the text language, and `[lá ẩn]` and the banter chat stay Vietnamese (`AGT-016`, `EFX-074`).

## Not done

- [ ] `CRD-014` **The MYT pack is on the shelf but cannot be bought.**
      Raised 2026-11-29 out of `CRD-006`. `data/packs/myt_booster.yaml` carries `coming_soon: true`: the shop shows it with a "Sắp ra mắt" badge and a disabled `Mở gói`, and `POST /api/packs/myt_booster/open` answers 409. Launch: pack art (`image:` plus an art record, as `pack_bas_booster`), delete `coming_soon`, a pin test for the MYT pool (count, numbering, normal printing first, as `TestBasicPoolHasFiftyFiveCardsNormalFirst` for BAS). Nothing waits any more: the owner dropped the fourth faction (`CRD-012`, 2026-12-05), and Lạc Hồng, Tây Du and Cổ Tích are complete, 89 cards, past the planned 55, so no faction-less filler is needed. The planned faction-less cards (`CRD-029`, `EFX-075`) also go into MYT: if they ship before the launch, the pack roll table takes them. ⚠️ The pack's loader checks that every rarity its slots weigh has a card only once `coming_soon` is gone: each rarity (common, rare, epic, legendary) needs at least one MYT card by then.
      → `data/packs/myt_booster.yaml`, `data/cards/myt.yaml`, `internal/shop` (`TestLoadBasBooster` pins the MYT pack as coming soon), `internal/cards`.

- [ ] `CRD-008` **A card can hold only one faction.**
      Raised 2026-11-28 by the owner: "các phe mới cho series mới", then "1 quái thuộc nhiều phe được". The new factions themselves moved to `CRD-010`..`CRD-013` on 2026-11-29 (`CRD-006`); what stays here is a monster in several factions.
      **Today.** The factions are Go data, `engine.Factions` (`dragon` Rồng, `goblin` Goblin, `forest` Rừng, `knight` Hiệp sĩ). A new one needs its id and label there, a theme token `faction.<id>` in `ui/src/theme`, and the agent prompt lists it from the same slice (`TestPromptFactions`).
      **Owner decision (2026-11-28): a monster may belong to several factions.** This overturns the `CRD-005` rule "one faction per card" (`faction: <id>`, a single value).
      ⚠️ **It is a sweep, not a data change.** `Card.Faction` is one string everywhere it is read: `Presence.Matches` (Hiện diện, `sacrifice_match`, `sacrifice_all`, `count_own_field`, `hand_cards`), the equip and environment limits (`equip.faction`, `environment.faction`), `own_field()` / `opp_field()` / `ctx.event` in Lua (scripts compare `.faction == "goblin"`, Goblin Trap and Knight's Challenge among them), the views and MCP results, `GET /api/cards`, the catalog and deck-builder filters, `FactionLine`, and the agent prompt. A list needs a rule for each ("matches if any of its factions matches" is the obvious one), a YAML shape (`faction: [a, b]` beside the single form), and a Lua shape that keeps the shipped scripts working.
      ⚠️ **Still the owner's to decide:** whether BAS cards may join the MYT factions. The factions were chosen 2026-11-29: Lạc Hồng, Fairy Tale (Cổ Tích), Nghìn Lẻ Một Đêm, Tây Du (`CRD-010`..`CRD-013`); Nghìn Lẻ Một Đêm was dropped 2026-12-05 (`CRD-012`).
      → `internal/engine/types.go` (`Factions`, `Card.Faction`, `Presence`), `internal/cards`, `internal/effects` (ctx tables), `data/cards/effects/*.lua`, `ui/src` (filters, `FactionLine`), `internal/agent/claude.md.tmpl`.

- [ ] `CRD-025` **Battle Mage's ping wins against a wall deck that has no answer to it.**
      Raised 2026-12-01 from the review of the 2026-12-01 bo3, Lạc Hồng (human) against Hiệp sĩ (Claude), `runs/20261201-231918`, `-233157`, `-234556`. Battle Mage (rare 4/5, no cost): Mỗi lượt, if it did not attack, 2 damage to the opponent.
      **The evidence:** game 2, 26 turns: Claude never attacked past the Taunt walls and won on pings: 17 activations, 34 damage, the human dealt 0. At DEF 5 the Mage is also above the Mực nước until level 5. It sat in 5 of the 8 decks shipped on 2026-12-01 (Knight 2, Dragon 2, Goblin 2, Forest 1, Cổ Loa 2; 11 decks ship since). One game.
      **Owner (2026-12-05):** balance it together with the planned burn cards (`CRD-028`: Nightmare Room makes each ping 3, Ember Imp, Fireball, Volcanic Burst), which feed the same stall-and-burn plan.
      **Open:** whether to change the card (once per turn per player, a HP cost, a field requirement) or give stall decks an answer; the owner has not decided.
      → `data/cards/basic.yaml` (`battle_mage`), `data/cards/effects/battle_mage.lua`, `data/decks/*.yaml`.

- [ ] `CRD-030` **The Thầy trò thỉnh kinh deck (`tay_du_pilgrims`) loses most games.**
      Raised 2026-12-05 by the owner ("deck thỉnh kinh có đang ổn ko"), from `agent/lessons/games.md` and `agent/lessons/as-tay_du_pilgrims.md`.

      **The evidence** (`games.md` up to 2026-12-05, 7 games, mixed pilots and opponents):

      | pilot | games | result |
      | --- | ---: | --- |
      | Claude | 4 | won 1 (vs `lac_hong_crossbow`, t13); lost vs `lac_hong_water` (t27), `tay_du_heaven` (t10, conceded), `tay_du_demons` (t12, conceded) |
      | the owner | 3 | lost 3 (vs `lac_hong_swarm`, `tay_du_demons`, `lac_hong_growth`) |

      1 win in 7. At a true 50% that happens about 6% of the time: suggestive, not a measurement, and the pilots differ.

      **What the lessons say** (read, not measured): few no-cost bodies (6 of 15 monsters: Tang x3, Sha x3; Horse and Heavenly Soldier need Hiện diện, Bajie and Wukong Hiến tế), so opening hands are redrawn; the only win line is Wukong with Ruyi and the Mountain, which needs 2 sacrifice bodies; Flowing Sand River "is weak"; Golden Headband only takes 2 ATK and loses its lock when Tang leaves.

      **Step 1, done 2026-12-05 (owner):** the deck list, not the cards. −2 Flowing Sand River, −1 Golden Headband; +2 Slime (sacrifice fodder), +1 Battle Mage (a 5 DEF wall, no cost). 30 cards; no-cost bodies 6 → 9.
      **Step 2, open:** about 10 games with one pilot (Claude on `tay_du_pilgrims`, the owner rotating opponents, both other Tây Du decks included), read from `games.md`. At about 35% or more, keep; under about 30%, and with the lessons naming a card, rebalance that card (e.g. Wukong's Hiến tế 2, Tang's DEF 4). ⚠️ Battle Mage is under review (`CRD-025`); a change there moves this deck too.
      → `data/decks/tay_du_pilgrims.yaml`, `agent/lessons/as-tay_du_pilgrims.md`, `agent/lessons/games.md`.

- [ ] `CRD-031` **Goblin Axe is a worse Iron Sword.**
      Raised 2026-12-05 by the owner ("lá bas23 và bas41 hiện đang giống nhau"). Iron Sword / Kiếm Sắt (BAS 23, common equip): +2 ATK, any monster. Goblin Axe / Rìu Goblin (BAS 41, common equip, Phe Goblin): +2 ATK, Goblin monsters only (`data/cards/basic.yaml`). Same grant, one more restriction: the "one role per card" rule of `docs/card-design.md` fails.

      **Owner chose** (2026-12-05, option A of three; the others were a deck summon when the monster dies, or +3 ATK): keep Iron Sword; Goblin Axe becomes "Chỉ gắn cho quái Phe Goblin. Quái được gắn +1 ATK cho mỗi quái Phe Goblin khác của bạn trên sân (tối đa +4)." / "Equip only to a Goblin monster. The equipped monster gets +1 ATK for each other Goblin monster on your field (max +4)." The swarm theme of Goblin King, on an equip.

      **How:** card data, not a script (engine design rule in `CLAUDE.md`): `EquipStats` gains a per-ally grant (faction, ATK each, cap), read live in `spellBonus` (`internal/engine/field_spells.go`) like Goblin King's aura; the base `atk` goes to 0. Tokens: decide whether a Goblin token counts (Goblin King's rule is the reference).
      ⚠️ Moves: the Goblin deck (2 copies), the agent-text golden (owner approval), `make faction-docs`, `internal/cards` equip pins (`faction_equips_test.go`), `ui/src/utils/equips.ts` (the equip grant line) and the `StatValue` breakdown, `docs/mechanics.md`, the register row "+ATK | Iron Sword, Goblin Axe (faction)" in `docs/card-design.md`.
      → `data/cards/basic.yaml` (`goblin_axe`), `internal/engine/types.go` (`EquipStats`), `internal/engine/field_spells.go`, `internal/cards`.

- [ ] `CRD-028` **The mercenary pool is small and has no card for several roles a splash card plays in other games.**
      Raised 2026-12-05 by the owner ("dựa trên ý tưởng của yugioh tạo ra các lá bài mới"), after asking which cards today's Yu-Gi-Oh meta splashes into every deck. Nothing designed, nothing measured.

      **Today.** 19 faction-less non-token cards (read from `data/cards/*.yaml` on 2026-12-05): Ancient Guardian, Arcane Ward, Battle Mage, Blood Resurrection, Cataclysm, Fortune Reading, Grave Calling, Guardian Veil, Gust, Iron Sword, Lucky Rummage, Nullify, Phoenix Warrior, Sealing Rune, Shadow Assassin, Slime, Wandering Scholar, Warding Charm, Wayfinding. The catalog filters them as "Không phe (đánh thuê)".

      **The roles to borrow** (Yu-Gi-Oh staples as of mid-2026, from memory, not checked against a current ban list):

      | role | Yu-Gi-Oh examples | what it would be here |
      | --- | --- | --- |
      | hand trap | Ash Blossom, Infinite Impermanence, Effect Veiler, Droll & Lock Bird, Nibiru, Mulcharmy | a card answering from the hand on the opponent's turn |
      | protect / bait the answer | Called by the Grave, Crossout Designator, Triple Tactics Talent | answer an answer (a chain link against a trap) |
      | board breaker | Dark Ruler No More, Harpie's Feather Duster, Lightning Storm, Evenly Matched, Forbidden Droplet, Kaiju, Lava Golem | clear or swap out a built field |
      | draw / consistency | Pot of Prosperity, Pot of Extravagance, Upstart Goblin | draw or dig at a price |
      | floodgate (side) | Dimensional Barrier, Anti-Spell Fragrance, Skill Drain, Mystic Mine | a lasting lock against one play style |

      ⚠️ **A hand trap is an engine change, not a card.** Today only a set trap answers a chain (`answerChain` takes `trap:<zone>`, `internal/engine/chain.go`); nothing activates from the hand on the opponent's turn. The rule is `RUL-030`.
      ⚠️ Some roles already have a card: Nullify and Sealing Rune negate, Cataclysm clears, Fortune Reading / Lucky Rummage / Wandering Scholar draw. Check each new card against the register in `docs/card-design.md` so it does not repeat one.

      **Fixed so far** (2026-12-05): three Upstart-role draw spells, planned in `docs/factions/shared.md` (wave `CRD-029`, engine `EFX-075`).
      Also fixed (2026-12-05): two Kaiju-role monsters (River Serpent, Molten Giant) and two Nibiru-role cards (Omen Comet, Falling Stars), none buildable today (`RUL-030`, `RUL-031`, `EFX-076`..`EFX-079`).
      Also fixed (2026-12-05): six anti-meta cards (Night Owl, Lookout Tower, Scales of Fate, Royal Edict, Silencing Seal, Barren Waste), none buildable today (`EFX-080`..`EFX-083`).
      Also fixed (2026-12-05): two faction locks (Law of One, Single Banner), four mill cards (Bookworm, Hungry Ghost, Whirlpool, Bottomless Well), two forced-draw cards (Heaven's Bounty, Clean Slate); `RUL-032`, `EFX-084`..`EFX-087`; Heaven's Bounty joins the wave `CRD-029`.
      Also fixed (2026-12-05): Typhoon (Gust upgrade, 4 HP) and six burn cards (Fireball, Volcanic Burst, Nightmare Room, Bitter Fruit, Ember Imp, Backfire); `EFX-088`..`EFX-091`; Typhoon and Ember Imp join `CRD-029`.
      **Open:** the card list (design with the `card-design` skill: story first, buildable today or not, register check), and whether a hand-trap rule is wanted at all (`RUL-030`). New mercenaries ship in MYT (owner, 2026-12-05). Copies in shipped decks and the agent-text golden move with any shipped card.
      → `data/cards/basic.yaml`, `data/cards/effects/`, `docs/card-design.md`, `internal/engine/chain.go`.

- [ ] `RUL-030` **No card can answer from the hand: only a set trap answers on the opponent's turn.**
      Raised 2026-12-05 by the owner ("làm cơ chế hand trap"), out of `CRD-028`. Nothing built, nothing measured.

      **Today.** A chain window offers `trap:<zone>` / `skip` only (`answerChain`, `internal/engine/chain.go`), and it opens only when a **set** trap can fire (owner decision under `RUL-018`, `docs/mechanics.md` § chains: the pause tells the opponent "a set card fits"; accepted because the card is already on the table, face down).

      ⚠️ **That window rule leaks a hand card if reused as is.** A window that opens only when a hand trap can fire tells the opponent what is in the hand, which the hidden-information invariants in `CLAUDE.md` forbid (the private-step rule exists for exactly this). A hand-trap rule needs one of: a window that opens on every eligible event whatever the hand holds (slower: the human's 45 s timer, the agent's round trip), a cost that is public anyway (discard the card, reveal it), or a limit that makes the pause carry no information.

      **Open (owner):**
      - which events open a hand window (an effect activating, a search / draw by effect, a summon, an attack);
      - the price (discard itself, as in Yu-Gi-Oh) and a per-turn limit;
      - how the window stays hidden: always offered vs. only with a hand trap, and the timing cost of always;
      - the card type: a monster with a Lá Bẫy-like hand effect, or a new kind; how the agent's `legal`, the MCP `play` description and the prompt name it;
      - the first cards (`CRD-028`): a negate-on-search (Ash), a negate-a-monster-effect (Veiler), a limit-on-adding-cards (Droll).
      Waiting on it: Omen Comet / Sao Chổi Điềm Dữ (owner, 2026-12-05: wait for this rule rather than ship as a set card; `docs/factions/shared.md`).
      Also waiting: Night Owl / Cú Mèo Canh Đêm (draws on the opponent's Special Summons, `EFX-082`).
      → `internal/engine/chain.go`, `internal/engine/types.go`, `docs/mechanics.md` § chains, `docs/lua-api.md`, `internal/agent/claude.md.tmpl`, `ui/src/components/duel/` (the window dialog).

- [ ] `CRD-029` **Five approved faction-less cards buildable today are not built.**
      Raised 2026-12-05 out of `CRD-028`; the owner approved the list the same day. The list, texts and gates: `docs/factions/shared.md` § Planned cards.
      - Shared Fortune / Lộc Chia Đôi (instant, common): Rút 1 lá; đối thủ cũng rút 1 lá. `on_cast`: `ctx.draw(owner, 1)`, `ctx.draw(opp, 1)`.
      - Blood Price / Giá Máu (instant, common): Chọn 1: trả 3 HP, rút 1 lá; hoặc trả 5 HP, rút 2 lá (owner, 2026-12-05). `on_cast` offers a public choice; `on_choice` (trigger `cast`) does `pay_hp` + `draw`; `can_cast` needs HP above 3, the 5-HP option HP above 5.
      - Heaven's Bounty / Lộc Trời (instant, rare): Đối thủ rút 3 lá. `on_cast`: `ctx.draw(opp, 3)`. Build after `RUL-032`, without which it only hands the opponent cards.
      - Typhoon / Cuồng Phong (instant, epic): Trả 4 HP: phá mọi lá Phép/Bẫy trên sân đối thủ. Gust's calls plus `pay_hp(4)`; `can_cast`: HP above 4 and an opponent Phép/Bẫy.
      - Ember Imp / Tiểu Hoả Quỷ (monster, common, 2/2): Mỗi lượt: gây 1 sát thương cho mỗi quái trên sân đối thủ (tối đa 3). `on_activate`: `opp_field()`, `damage`; gate: an opponent monster. Balance it with Battle Mage (`CRD-025`).
      Series: MYT (owner, 2026-12-05), in `data/cards/myt.yaml`, the first faction-less MYT cards. **Open:** card numbers; art. Pins move: `TestShippedDataLoads`, the agent-text golden (owner approval), `make faction-docs`.
      → `data/cards/*.yaml`, `data/cards/effects/`, `docs/factions/shared.md`.

- [ ] `EFX-075` **No Lua call heals the opponent: `ctx.heal(n)` heals the owner only.**
      Raised 2026-12-05 out of `CRD-028` for Borrowed Luck / Vận May Vay Mượn (instant, common: Rút 1 lá. Đối thủ hồi 2 HP), approved by the owner the same day.
      **Open:** the call's shape (a new `ctx.heal_opponent(n)` or a player argument on `heal`), where it is allowed (at least `on_cast`), the `heal` event's player and the UI heal flight for the opponent's HP box, and whether `on_heal` hooks (`EFX-045`) fire for it. Widening the Lua API needs the owner (`CLAUDE.md`).
      → `internal/effects/`, `docs/lua-api.md`, `docs/factions/shared.md`.

- [ ] `RUL-031` **No monster can be summoned onto the opponent's field by sacrificing the opponent's monsters.**
      Raised 2026-12-05 out of `CRD-028` (Yu-Gi-Oh's Kaiju / Lava Golem). Hiến tế today takes only your own monsters; a foreign unit exists (`RUL-021`, Trong Thuy's `summon_to: opponent`), but only from a spell.
      Cards: River Serpent / Thuồng Luồng (sacrifice 1 of the opponent's), Molten Giant / Khổng Lồ Dung Nham (sacrifice 2, only Special Summoned). The unit stays the owner's card (it leaves to its owner's zones, `RUL-021`).
      **Open:** the action id and how `legal` lists it, whether the sacrificed monsters' Xuống mộ fire, the agent prompt.
      → `internal/engine/`, `docs/mechanics.md`, `docs/factions/shared.md`.

- [ ] `EFX-076` **There is no card group that limits itself to one per field across both fields.**
      Raised 2026-12-05 out of `CRD-028`. `one_per_field` (`EFX-061`) counts one card id on its owner's field. River Serpent / Thuồng Luồng needs a Cự Thú tag: at most one Cự Thú on each field, and while the opponent has one, a free Special Summon from the hand to your own field.
      → `internal/engine/`, `internal/cards`, `docs/factions/shared.md`.

- [ ] `EFX-077` **A foreign unit's turn-start effect cannot hit its controller.**
      Raised 2026-12-05 out of `CRD-028` for Molten Giant / Khổng Lồ Dung Nham (Đầu lượt of the player controlling it: that player loses 2 HP). Check what `turn_start` and `ctx.damage` do on a foreign unit today before building.
      → `internal/effects/`, `docs/lua-api.md`.

- [ ] `EFX-078` **No trigger counts the opponent's summons in a turn.**
      Raised 2026-12-05 out of `CRD-028`. The `opp_summon` trap trigger fires on a Normal Summon only. Omen Comet / Sao Chổi Điềm Dữ and Falling Stars / Mưa Sao Băng fire on the opponent's third summon of a turn, Special Summons and tokens counted; Falling Stars destroys every monster of the opponent's summoned that turn, so those must be readable.
      → `internal/engine/`, `docs/lua-api.md`, `docs/factions/shared.md`.

- [ ] `EFX-079` **No effect sacrifices every monster on both fields.**
      Raised 2026-12-05 out of `CRD-028` for Omen Comet / Sao Chổi Điềm Dữ (then it is Special Summoned to its owner's field, and the opponent gets a Mảnh Sao 6/2 token: `summon_token(player, …)` already does that part). `destroy_all_monsters` destroys; a sacrifice fires Xuống mộ and no Bị phá.
      → `internal/effects/`, `docs/lua-api.md`.

- [ ] `RUL-032` **Drawing from an empty deck by an effect does not lose; the owner wants it to.**
      Raised 2026-12-05 by the owner ("thêm luật cho thua"), with the deck-out cards of `CRD-028`. Today only the Draw phase draw loses (`drawPhase`, `internal/engine/phase.go`, "deck_out"); `Effects.Draw` and `ctx.draw` stop on an empty deck and never lose (`internal/engine/effects.go`, `docs/lua-api.md`).
      ⚠️ **It changes shipped cards.** Every effect that makes the opponent draw becomes a kill (Nullify's `opp_draw`, planned Shared Fortune, Heaven's Bounty, Clean Slate), and every own draw effect (Lucky Rummage, Goblin Scout, Wandering Scholar, Mai An Tiem …) can lose its own player the game. Leave-field draws (Rời sân, `RUL-021`) too.
      **Open:** both players emptied by one effect (Clean Slate) — who loses, or a draw; a partial draw (2 asked, 1 left); the agent prompt's deck-out and Conceding lines; `docs/HowToPlay.md` + `HowToPlayDialog` (both, per `CLAUDE.md`); `docs/mechanics.md`.
      → `internal/engine/effects.go`, `internal/engine/phase.go`, `docs/HowToPlay.md`, `internal/agent/claude.md.tmpl`.

- [ ] `EFX-080` **Nothing negates a monster's effects and keywords for a while.**
      Raised 2026-12-05 out of `CRD-028`. Sealing Rune negates one activation; no card turns a face-up monster's effects off. Royal Edict / Chiếu Chỉ: every face-up monster of the opponent until the end of the turn (and the opponent takes no damage this turn). Silencing Seal / Ấn Phong Ấn: every face-up monster on both fields while it stands (pay 4 HP, 3 turns).
      **Owner decision** (2026-12-05): the negation also turns off keywords (Khiêu khích, Bay, Bất tử, Thu hồi, Tự huỷ …), not only effect lines. **Open:** whether auras already granted to others stop, the view field and pill, the agent prompt.
      → `internal/engine/`, `internal/effects/`, `docs/mechanics.md`, `docs/factions/shared.md`.

- [ ] `EFX-081` **No step is decided by the opponent of the card's owner, and no spell sends a monster back to its deck.**
      Raised 2026-12-05 out of `CRD-028` for Scales of Fate / Cán Cân Định Mệnh (only while the opponent has more monsters: the opponent picks their own monsters to Thu hồi về deck until the counts match). Thu hồi về deck exists only as a trap result (`EFX-073`).
      → `internal/engine/`, `internal/effects/`, `docs/lua-api.md`.

- [ ] `EFX-082` **No card reacts to each Special Summon of the opponent.**
      Raised 2026-12-05 out of `CRD-028`. Night Owl / Cú Mèo Canh Đêm (from the hand, `RUL-030`: for the rest of the turn, draw 1 per opponent Special Summon, at most 2) and Lookout Tower / Chòi Canh (continuous, 3 turns: the first opponent Special Summon of each opponent turn draws 1). ⚠️ Close to `EFX-078` (count the opponent's summons in a turn): build both on one summon hook.
      → `internal/engine/`, `docs/lua-api.md`.

- [ ] `EFX-083` **An attack lock cannot depend on the board.**
      Raised 2026-12-05 out of `CRD-028` for Barren Waste / Đồng Hoang (environment, no aura: the side with more monsters cannot attack; at the end of a turn with equal counts it destroys itself). `attacks_locked` (Forest Labyrinth, `RUL-015`) is a fixed lock on the opponent.
      → `internal/engine/`, `docs/mechanics.md`.

- [ ] `EFX-084` **No effect mills the opponent's deck.**
      Raised 2026-12-05 out of `CRD-028`. `ctx.mill(id)` takes one named card from the owner's own deck, in a cast choice. Needed: the top N of the opponent's deck to their graveyard (public `mill` events; Xuống mộ fires), from `on_summoned` (Bookworm / Mọt Sách, 3), a Mỗi lượt activation (Hungry Ghost / Ma Đói, 2), the opponent's turn start on a continuous spell (Whirlpool / Xoáy Nước, 2; check whether `EFX-071`'s opponent-turn-start reaches continuous spells) and a trap result (Bottomless Well / Giếng Không Đáy, 3).
      → `internal/effects/`, `docs/lua-api.md`.

- [ ] `EFX-085` **No card limits summons by faction.**
      Raised 2026-12-05 out of `CRD-028`. While it stands (5 turns): Law of One / Luật Độc Tôn — at most 1 monster of each faction per side, faction-less free; when it lands a side over the limit picks monsters to send to the graveyard (an opponent-decided step, `EFX-081`). Single Banner / Cờ Đơn Phe — one faction per side, faction-less counted as their own faction. **Open:** what happens to summons the limit forbids (not in `legal`), tokens, a monster that changes control (`RUL-021`).
      → `internal/engine/`, `docs/mechanics.md`.

- [ ] `EFX-086` **No trap fires on the opponent drawing or searching by an effect.**
      Raised 2026-12-05 out of `CRD-028` for Bottomless Well / Giếng Không Đáy (the opponent mills 3). `opp_effect` fires on any activation, without its kind.
      → `internal/engine/`, `docs/lua-api.md`.

- [ ] `EFX-087` **No effect discards a whole hand.**
      Raised 2026-12-05 out of `CRD-028` for Clean Slate / Làm Lại Từ Đầu (both players discard their hands, then each draws as many). With `RUL-032` a player whose deck runs short loses.
      → `internal/effects/`, `docs/lua-api.md`.

- [ ] `EFX-088` **A spell cannot deal damage when cast.**
      Raised 2026-12-05 out of `CRD-028`. `ctx.damage` is refused in `on_cast` (allowed hooks: `internal/effects/sandbox.go`, the `damage` call). Fireball / Hoả Cầu (3), Volcanic Burst / Núi Lửa Phun (5, and the caster loses 2: `pay_hp`). A small widening of the Lua API, which needs the owner (`CLAUDE.md`); the owner approved the cards.
      → `internal/effects/sandbox.go`, `docs/lua-api.md`.

- [ ] `EFX-089` **No card reacts to the opponent taking effect damage.**
      Raised 2026-12-05 out of `CRD-028` for Nightmare Room / Phòng Ác Mộng (continuous, 5 turns: each time the opponent takes effect damage from another source, 1 more). **Open:** no loop on its own damage; battle damage excluded; one extra per damage event.
      → `internal/engine/`, `docs/lua-api.md`.

- [ ] `EFX-090` **Nothing turns a heal into HP loss.**
      Raised 2026-12-05 out of `CRD-028` for Bitter Fruit / Trái Đắng (continuous, 5 turns: the opponent's heals become HP loss). **Open:** how `on_heal` hooks (`EFX-045`) and the `heal` event read it; whether the loss is damage (Nightmare Room would add 1).
      → `internal/engine/`, `docs/mechanics.md`.

- [ ] `EFX-091` **A trap cannot deal damage.**
      Raised 2026-12-05 out of `CRD-028` for Backfire / Phản Hoả (Khi quái của bạn bị phá trong chiến đấu, `ally_battle_destroyed`: 3 damage to the opponent). Trap hooks return results; `damage` is not one, and `ctx.damage` is refused in trap hooks.
      → `internal/effects/sandbox.go`, `docs/lua-api.md`.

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

- `CRD-012` **MYT gets no Nghìn Lẻ Một Đêm (Arabian Nights) faction. Refused 2026-12-05 by the owner.**
      Raised 2026-11-29 out of `CRD-006` as the fourth MYT faction (theme proposals: the lamp djinn, the flying carpet, the forty thieves, the roc; about 12-13 cards). No card list was ever proposed, no card, art, faction id or engine work exists.
      **Why refused:** the owner does not want a fourth faction ("ko cần thêm phe này"). MYT already holds three complete factions, Lạc Hồng (`CRD-010`), Tây Du (`CRD-013`) and Cổ Tích (`CRD-011`), 89 cards against the planned 55, so the pack (`CRD-014`) no longer waits on it.
      **Reopen as a new item (a new code, not this one) when:** the owner asks for a new faction in MYT or a later series; its card list then goes through the card-design skill and the owner's approval first.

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
