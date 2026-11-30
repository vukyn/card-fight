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
| `EFX-055` | open | Eleven faction-less (dùng chung) cards approved 2026-11-28; cards 10, 7, 8, 1, 2, 6, 11 and 5 shipped 2026-11-29 (Wandering Scholar no 56, Cataclysm no 57, Arcane Ward no 58, Grave Calling no 59, Wayfinding no 60, Blood Resurrection no 61, Fortune Reading no 62, Sealing Rune no 63), cards 3 and 4 need turn-wide protections and card 9 negation of any card (chains exist since `RUL-018`) |
| `EFX-056` | open | Trên sân auras and granted keywords that pick their targets by faction, token or name; `count_own_field` counting tokens (Lạc Long Quân, Mị Nương, Lạc Tướng, Bồ Chính; Đường Tăng, Như Ý Kim Cô Bổng, Ngưu Ma Vương; Giày Thuỷ Tinh) |
| `EFX-057` | open | A token with its own Đầu lượt effect that turns into other cards (Bọc Trăm Trứng hatching) |
| `EFX-058` | open | Widen the v31 deck search (`deck_cards` / `search`, `EFX-055`) to filters by name, faction and spell/trap, and to monster triggers (Âu Cơ, Kinh Dương Vương, Vua Hùng Thứ 18, Cao Lỗ) |
| `EFX-059` | open | DEF changes, and ATK/DEF changes that last until a set end of turn (50 Lên Non 50 Xuống Biển, Núi Dâng, Thánh Gióng, Tre Đằng Ngà, Đền Hùng; Lò Luyện Đan; Lâu Đài Phép) |
| `EFX-060` | open | Return a monster to its owner's hand by effect, and Thu hồi as an in-text term (Sóng Thần, the water level) |
| `EFX-061` | open | Equip triggers on attach, and an equip that grants Bay (Voi Chín Ngà..., Ngựa Sắt) |
| `EFX-062` | open | A continuous spell with counters, its own per-turn activation and direct damage; one copy per field (Nỏ Thần, Thần Kim Quy, Mị Châu, An Dương Vương) |
| `EFX-063` | open | Show a player's face-down cards to the opponent (Mị Châu; Hoả Nhãn Kim Tinh) |
| `EFX-064` | open | A trap that destroys one monster by effect (Lời Hẹn Ước; Táo Độc; Thiên La Địa Võng against Bay, which also needs `flying` on `ctx.event.attacker`); the effect-destroy path exists since `EFX-055` (v30) |
| `EFX-065` | open | Put a card that is not in the deck into the hand (Lang Liêu makes a Bánh Chưng) |
| `EFX-066` | open | Shuffle a graveyard card back into the deck (Đền Hùng) |
| `EFX-067` | open | A monster's own Khi bị tấn công: redirect the attack to another own monster (Chú Cuội) |
| `EFX-068` | open | An equip cast on an opponent's monster, with a negative ATK grant floored at 0 and a lock while a named card is on the caster's field (Vòng Kim Cô) |
| `EFX-069` | open | A continuous spell that counts its owner's own monsters destroyed and acts at a threshold (81 Kiếp Nạn) |
| `EFX-070` | open | A trap that acts after it fires: place a token, lock the attacker, summon then redirect, put a summoned monster to sleep (72 Phép Thần Thông, Tơ Nhện; Bức Tường Gạch, Con Thoi Nguyền Rủa) |
| `EFX-071` | open | An environment with a Đầu lượt effect, including at the opponent's turn start (Hoả Diệm Sơn) |
| `EFX-072` | open | A monster that cannot attack unless a named card is on its owner's field (Sleeping Beauty) |
| `EFX-073` | open | Thu hồi a monster to its owner's deck by effect, then shuffle (Bình Hồ Lô) |
| `EFX-074` | open | Decision options and titles follow the language: Lua labels become ids the client resolves (needs an owner decision on the Lua API) |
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
| `AGT-006` | open | Per-turn agent timeout (spec §9) is not configurable |
| `AGT-007` | done | The agent prompt renders its rule numbers (deck, hand, field, spell slots, turn-1 rules) from the match's `Ruleset` |
| `CRD-002` | done | YAML loader rejects unknown fields (since COL-001) and card names outside 1-30 characters |
| `CRD-003` | done | Bat Swarm, Shield Bearer and Iron Fortress replaced by Elf Archer, Dark Elf and Treant (same numbers, stats, rarity) |
| `CRD-004` | done | The `undying` load error said "out of range 1-9" for a negative value, though 0 is valid; it now says "out of range 0-9 (0 = none)" |
| `CRD-005` | done | Cards carry one faction (Phe) (Rồng, Goblin, Rừng, Hiệp sĩ; a card may have none) that effects, the catalog and deck building read; series renamed "Thế giới Huyền ảo" |
| `CRD-006` | done | Series `MYT` "Miền Cổ Tích" declared with no card yet; its pack `myt_booster` is on the shelf as "Sắp ra mắt" and cannot be bought; factions and cards split into `CRD-010`..`CRD-014`, closed 2026-11-29 |
| `CRD-007` | done | The BAS pack shows its own art in the shop (`pack_bas_booster.webp`), closed 2026-11-28 |
| `CRD-008` | open | A monster may belong to several factions (overturns `CRD-005`'s one-faction rule); the MYT factions themselves moved to `CRD-010`..`CRD-013` |
| `CRD-009` | done | Aggro and Balanced replaced by one deck per faction, Rồng, Goblin, Rừng and Hiệp sĩ (30 cards each, mercenaries fill), closed 2026-11-28 |
| `CRD-010` | open | MYT faction Lạc Hồng: 34 cards in four play styles, effects fixed 2026-11-29; 5 shipped (`CRD-015`), the other 29 wait on `EFX-056`..`EFX-067`, `RUL-019`..`RUL-022` (`WEB-023` done 2026-11-30) |
| `CRD-011` | open | MYT faction Cổ Tích (Fairy Tale): 21 cards in two play styles, list and effects fixed 2026-11-30; 16 buildable today, 1 of them partly (`CRD-017`), the rest wait on `EFX-059`, `EFX-064`, `EFX-070`, `EFX-072` |
| `CRD-012` | open | MYT faction Nghìn Lẻ Một Đêm (Arabian Nights) and its cards |
| `CRD-013` | open | MYT faction Tây Du: 32 cards in three play styles, list and effects fixed 2026-11-30 (traps reworked the same day); 20 buildable today, 3 of them partly (`CRD-016`), the rest wait on `EFX-056`, `EFX-058`..`EFX-060`, `EFX-062`..`EFX-064`, `EFX-068`..`EFX-071`, `EFX-073` |
| `CRD-014` | open | Launch the MYT pack: its art, drop `coming_soon`, a series pin, faction-less cards to reach about 55 |
| `CRD-015` | done | First Lạc Hồng wave shipped: Lac Viet Warrior, Coconut Boy, Mai An Tiem, Square Rice Cake, Hung King's Offering (MYT 1-5, with art), the `lac_hong` faction and `own_field()` in `on_cast` (Lua API v34), closed 2026-11-29 |
| `CRD-016` | open | First Tây Du wave, the 20 cards today's engine can build (3 partly) and the `tay_du` faction |
| `CRD-017` | open | First Cổ Tích wave, the 16 cards today's engine can build (1 partly) and the `fairytale` faction |
| `CRD-018` | done | Bilingual card data: every card keeps `name_vi` and a `text_en` beside each `text`; keyword, faction and counter labels carry `label_en`; `GET /api/counters`; `data/cards/GLOSSARY.md`, closed 2026-11-30 |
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
| `AGT-015` | open | Re-masking compiles regexps for every masked panel item after every play (unmeasured) |
| `AGT-016` | open | The agent's card names and texts stay English and Vietnamese-structured as today; the player's card language setting does not reach the agent |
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
| `WEB-024` | open | A decision option that names a card shows only its name; the owner wants the card's face beside it |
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
| `RUL-024` | open | Chain test gaps left by `RUL-018`: no test for a negated `opp_summon` window trap or a negated / targetless equip, and two tests that cannot fail |
| `RUL-025` | open | Small engine follow-ups of `RUL-018`: a reveal shuffle one answer late under a chain window, a double hand_empty check, a third script run at load, a test-writable `maxWait`, `free_slots` in `cost` beyond the spec list |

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

## Not done

- [ ] `RUL-024` **The chain work left four test gaps; the code behind them was read and judged right, but no test would catch a regression.**
      Raised 2026-11-30 out of the `RUL-018` reviews (task reviews and the final whole-branch review, by reading; nothing measured, no run failed).

      - **A negated `opp_summon` window trap has no test.** The path (`answerSummonTrap` with an empty result, then `resumeSummon`) leaves the summoned monster and still runs its Khi được Triệu hồi thường; only the attack case is pinned (`TestNegatedWindowTrapAttackAsSkipped`). No shipped card reaches it: only card 9 (`EFX-055`) can negate a trap.
      - **No test flies a negated or targetless equip / continuous spell** (`destroy` with `detail` `negated` / `no_target`) through `boardEffects`; only the negated environment case exists.
      - **`TestChainTrapHooksReadOnly` passes even without the raising stubs**: it checks that the calls raise, but would also pass if the functions were missing from `ctx`.
      - **`TestOppEffectTrapOnly`'s "two effects" case asserts only the substring "trap"** in the load error, not which rule refused it.

      ⚠️ Add them with card 9 at the latest: it is the first card that negates a spell or a trap, so the two untested paths become live then.
      → `internal/engine/chain_test.go`, `internal/engine/summon_trap.go`, `ui/src/utils/boardEffects.test.ts`, `internal/effects/chain_trap_test.go`, `internal/cards/trap_test.go`.

- [ ] `RUL-025` **Five small engine and test-harness leftovers of `RUL-018`; none changes a game today.**
      Raised 2026-11-30 out of the `RUL-018` reviews (read, not measured).

      - **A Fortune Reading reveal can shuffle one answer late.** When a chain window opens as the last step of the action that ended the reveal's decision, `endRevealIfDone` (now inside `settle`) runs only on the next answer, so the revealed cards stay on screen through the window. Deterministic, still before any new action. From the merge of main into the branch (`219f5fe`); untested.
      - **The end-of-action `hand_empty` check runs twice after a window answer**; the second finds nothing (Order change 6 kept the timing).
      - **`definesCost` re-runs a script's top level a third time at load** (`internal/effects/effects.go`): load time only.
      - **`maxWait` in `internal/mcpserver/tools.go` became a `var`** so a test can shorten it; a future `t.Parallel` test writing it would race.
      - **`cost(ctx)` may also call `free_slots`**, which the spec's list (`pay_hp`, `sacrifice_self`, `end_attacks`, `skip_battle`, getters) does not name. It is read-only and public, and CLAUDE.md documents it: a widening, not a leak. Decide whether the spec or the code moves.
      → `internal/engine/steps.go` (`settle`), `internal/effects/effects.go`, `internal/mcpserver/tools.go`, `docs/superpowers/specs/2026-11-29-chains-design.md` § Costs.

- [ ] `WEB-027` **Four chain UI details from `RUL-018` are slightly off; none hides or leaks information.**
      Raised 2026-11-30 out of the `RUL-018` final review and the Task 7 review (read, not measured).

      - **A fired trap flies to the graveyard on its `trap` event** (`ui/src/utils/boardEffects.ts`), while the engine keeps it face up in its zone until its link resolves (plan Ruling 7). Today the two moments are the same unless the trap is answered, which only card 9 can do.
      - **A negated environment flies from the environment zone to the graveyard** (`destroy{zone: env, detail: negated}`) while the old environment stays shown: the log line is right, the flight looks like the old one leaving.
      - **The chain strip's `role="status"` live region** re-announces the whole chain on every change; screen readers hear it often.
      - **The `negated` / `no_target` log lines omit the owner** ("<card> bị vô hiệu"), unlike the neighbouring lines.
      → `ui/src/utils/boardEffects.ts`, `ui/src/utils/describeEvent.ts`, `ui/src/components/duel/ChainStrip.tsx`.

- [ ] `WEB-024` **A decision option that names a card (a hand, deck or graveyard pick) shows only the name, so the player cannot picture the card.**
      Raised 2026-11-29 by the owner: "khi chọn bài trong danh sách thì hiện cả ảnh bài luôn, hiện tại chỉ có tên nên hơi khó hình dung". `engine.ChoiceOption` is `{id, label}`: the card is only inside the script's id and label (Goblin Queen's `card:<id>`, Dragon Tomb's card step, Chiêu Hồn / Wayfinding picks).
      **To design:** an optional `card` (card id) on an option, set by the script (`{id, label, card}`) and validated against the pool, so `DecisionDialog` draws the face (the catalog's `CardFace`, a hover or a thumbnail per row) and the detail on focus. ⚠️ A private option's card is hidden information: the field must follow the same rule as the options (only the decider's view carries it), and `TestPrivateDecisionNoHandLeak` must cover it.
      → `internal/engine` (`ChoiceOption`, `ValidateOptions`), `internal/effects` (option tables), `ui/src/components/duel/DecisionDialog.tsx`.

- [ ] `EFX-055` **Eleven faction-less cards the owner wants; cards 10, 7, 8, 1, 2, 6, 11 and 5 shipped, the other three need engine work.**
      Raised 2026-11-28 by the owner ("thêm vào todo các lá dùng chung sau đây"). "Dùng chung" = no `faction:` (owner decision 2026-11-26: a card may have none; there is no "Đánh thuê"). **Card 10 shipped 2026-11-29** as Wandering Scholar (`wandering_scholar`, no 56, Học Giả Lang Thang, 1/1 common): the owner chose no confirm step, which took one API widening, `sacrifice_self()` in `on_activate` as `per_turn` (Lua API v29); record in `docs/decisions.md` under `EFX-055`. **Card 6 shipped 2026-11-29** as Blood Resurrection (`blood_resurrection`, no 61, Huyết Tế Hồi Sinh, epic, limit 1; Lua API v32); record in `docs/decisions.md` under `EFX-055`. **Card 11 shipped 2026-11-29** as Fortune Reading (`fortune_reading`, no 62, Bói Vận Mệnh, common instant; Lua API v33); record in `docs/decisions.md` under `EFX-055`. **Card 5 shipped 2026-11-29** as Sealing Rune (`sealing_rune`, no 63, Bùa Phong Ấn, rare trap) with chains (`RUL-018`; Lua API v36); record in `docs/decisions.md` under `RUL-018`. Names, stats and rarities of the other three are not given yet. Checked against the Lua API on 2026-11-28: `ctx` has no deck read or deck move other than `has_card` / `summon_card`, no monster destroy, no negation, no damage or destroy prevention and no phase control. Traps fire only on `attacked` and `opp_summon`.

      | # | type | owner's text | engine today |
      | --- | --- | --- | --- |
      | 1 | spell | bỏ 1 quái trong deck xuống mộ | **shipped 2026-11-29:** Grave Calling (no 59), `ctx.deck_cards` + `ctx.mill` (Lua API v31) |
      | 2 | spell | lấy 1 lá môi trường trong deck lên tay | **shipped 2026-11-29:** Wayfinding (no 60), `ctx.deck_cards` + `ctx.search` (Lua API v31) |
      | 3 | trap | ngăn quái bị huỷ trong lượt | needs a turn-wide "cannot be destroyed" flag on the owner's side, battle and effects |
      | 4 | trap | ngăn mọi thiệt hại vào bản thân trong lượt | needs a turn-wide "takes no damage" flag, battle and `ctx.damage` |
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
      - **Cards 3 and 4:** they cover effects as well as battle. During a battle they must fire before the damage is computed (the owner cites Yu-Gi-Oh!'s Waboku); the `attacked` window already opens before anything of the attack. Against an effect the chain window exists since `RUL-018` (an `opp_effect` trap), so only the turn-wide flags are missing.
      - **Card 7:** destroys every monster on both sides. Bất tử does not save: it stops battle destroys only ("Only battle is stopped (never self-destruct, sacrifice or effect destroys)", `EFX-012`).
      - **Card 8:** an equip; the equipped monster is not destroyed by **destroy** effects, whoever plays them: card 7 spares it even when its own controller casts card 7 ("bảo vệ dc lá 7 dù ai dùng").
      - **Card 11:** not castable with fewer than 3 cards in the deck.

      **Proposed build order (mine):** 10, 7, 8, 1, 2, 6, 11 and 5 (shipped); then 3 and 4 in the attack window and against effects; last 9.
      Each card needs a name (English, with `name_vi`), stats or rarity, art and its prompt record.
      → `internal/effects/sandbox.go` (the `ctx` API), `internal/engine` (`trap.go`, `phase.go`, `battle.go`), `data/cards/basic.yaml`, `data/cards/effects/`.

- [ ] `EFX-056` **A Trên sân aura gives `others` to every other own unit; it cannot pick a faction, tokens or a name, cannot grant a keyword, and `count_own_field` cannot count tokens.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Needs a target filter on the aura (faction / tokens / name), a granted Bất tử from an aura (Mị Nương gives Sơn Tinh / Thủy Tinh +3 ATK and Bất tử (1)), and a token filter for `count_own_field` (Lạc Tướng: +1 ATK per own token). Bồ Chính: own tokens +1 ATK. Unmeasured; nothing designed beyond this line.
      → `internal/effects` (`on_field`, `count_own_field`), `internal/engine` (`atk_aura`, Bất tử sum).

- [ ] `EFX-057` **A token has no effect: it cannot fire Đầu lượt or turn into other cards.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Bọc Trăm Trứng (0/3, from Âu Cơ): at its owner's turn start +1 Trứng counter; at 2 it leaves and 2 Con Lạc Việt tokens (1/1) take free slots (its own slot counts). Needs token scripts (a token-level `turn_start`) and a counter on a token, or an engine "hatch" rule in data. Unmeasured; nothing designed beyond this line.
      → `internal/cards` (tokens), `internal/engine` (`hookTurnStart` skips tokens today).

- [ ] `EFX-058` **The deck search filters only by `monster` / `environment` and runs only from a spell; the Lạc Hồng searches need more.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Since Lua API v31 (`EFX-055` cards 1 and 2, shipped while this was written) `ctx.deck_cards{ kind = "monster" | "environment" }` lists the owner's deck in a private step or a cast gate and `ctx.search(id)` moves one card to the hand. Missing: filters `name` / `contains` / `faction` and the kinds `spell` / `trap` (or a named set, the "Lễ vật" cards), and the private steps offered from monster triggers (Xuống mộ, Bị phá, Khi được Triệu hồi thường, Mỗi lượt). Users: Âu Cơ (Xuống mộ: a Phe Lạc Hồng spell or trap), Kinh Dương Vương (Bị phá: Lạc Long Quân), Vua Hùng Thứ 18 (Mỗi lượt, pay 2 HP: a Lễ vật card), Cao Lỗ (Khi được Triệu hồi thường: Nỏ Thần). Unmeasured; nothing designed beyond this line.
      → `internal/effects` (a new call), `internal/engine` (deck moves, `shuffle` event), the private-decision guards.

- [ ] `EFX-059` **DEF never changes, and no ATK change ends at a set turn.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Needs DEF bonuses (permanent and temporary) read by battle and the views, and ATK/DEF changes that end "this turn" or "at the end of the opponent's next turn". Users: 50 Lên Non 50 Xuống Biển (split own monsters in two groups: one to defence +3 DEF until the end of the opponent's turn, one +2 ATK this turn), Núi Dâng (the attacked monster +3 DEF in that battle), Thánh Gióng (Đầu lượt: +2 ATK +2 DEF, at most +8), Tre Đằng Ngà, Đền Hùng (+1 DEF to Phe Lạc Hồng). Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`Unit`, battle, views), `internal/effects`.

- [ ] `EFX-060` **Only Thu hồi (after attacking) and Goblin Trap return a monster to the hand; no effect can, and Thu hồi cannot be written in an effect body.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). A `return_to_hand(player, slot)` through `returnToHand` (random hand position, `return` event), and Thu hồi as an in-text term meaning "to its owner's hand at a random position", so Sóng Thần reads "Nâng Mực nước 2, rồi Thu hồi mọi quái có DEF thấp hơn Mực nước (trừ Thủy Tinh)." ⚠️ Shadow Assassin's chip `Thu hồi` means "after it attacks" today: generalising the term means its rule reads "Sau khi tấn công: Thu hồi.". Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`returnToHand`), `internal/cards/keywords.go` (in-text term), `ui/src/utils` (`effectTerms`).

- [ ] `EFX-061` **An equip only adds stats and taunt; it has no trigger when attached and cannot grant Bay.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao: +2 ATK +2 DEF to a Phe Lạc Hồng monster; nếu là Sơn Tinh hoặc Thủy Tinh, Triệu hồi ĐB Mị Nương từ tay hoặc deck (an on-attach trigger, a private step for the hand/deck source). Ngựa Sắt: +2 ATK and Bay (an equip grant, read by `attackActions` as Khiêu khích grants are). Unmeasured; nothing designed beyond this line.
      → `internal/cards` (`equip:`), `internal/engine` (`cast:<h>:<slot>`, `attackActions`), `internal/effects`.

- [ ] `EFX-062` **A continuous spell cannot hold counters, be activated or deal damage, and nothing limits a card to one copy on a field.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Nỏ Thần (phép Liên tục, no expiry): Đầu lượt của bạn +1 Lẫy (max 5); Mỗi lượt: gây sát thương bằng số Lẫy cho đối thủ, rồi Lẫy về 1. Only one Nỏ Thần on a player's field (owner asked 2026-11-29; so Thần Kim Quy's "+1 Lẫy" has one target). Thần Kim Quy (Mỗi lượt +1 Lẫy), Mị Châu and An Dương Vương (Trên sân: Nỏ Thần +2 damage) read it. Needs counters on a spell zone, `activate:zone:<n>`, `damage` from a spell, a per-field uniqueness rule. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`SpellSlot`, `activate`), `internal/effects`, `ui` (spell strip counters).

- [ ] `EFX-063` **A face-down card is never shown to the opponent before it fires or leaves.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Mị Châu (Trên sân): the opponent sees her owner's face-down cards. ⚠️ It touches the hidden-information invariant (`RUL-012` redaction points, `TestTrapFaceDownNoLeakToAgent`): the reveal must be an explicit, logged, public state of that card, never a side door. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`View`, `ViewEvents`), `internal/mcpserver`, CLAUDE.md **Hidden information**.

- [ ] `EFX-064` **A trap cannot destroy a monster.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Lời Hẹn Ước: khi quái của bạn bị phá trong chiến đấu, quái đã phá nó cũng bị phá. Needs a trap trigger on an own monster's battle destroy and a single-target effect destroy; the effect-destroy path (`destroyByEffect`, Arcane Ward's immunity) exists since `EFX-055` (Lua API v30). Unmeasured; nothing designed beyond this line.
      → `internal/engine` (trap windows, `resolveAttack`), `internal/effects`.

- [ ] `EFX-065` **No effect puts a card that is not in a deck into a hand.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Lang Liêu (Khi được Triệu hồi thường): thêm 1 lá Bánh Chưng vào tay. A created card is not owned in the collection; it must vanish (not reach the graveyard?) or go to the graveyard like any card: to decide. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (hand), `internal/effects`.

- [ ] `EFX-066` **No effect moves a graveyard card back into the deck.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Đền Hùng – Cội Nguồn Đất Việt (môi trường, Mỗi lượt): xáo 1 quái Phe Lạc Hồng trong mộ của bạn vào deck, rồi hồi 2 HP. Needs a grave → deck move, a shuffle and the `Dưới mộ` marks kept aligned (`dropGraveMark`). Unmeasured; nothing designed beyond this line.
      → `internal/engine`, `internal/effects`.

- [ ] `EFX-067` **A monster has no Khi bị tấn công of its own; only traps redirect an attack.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Chú Cuội (thường, 4/2, Thu hồi; reworked 2026-11-29 because 2/2 Thu hồi was weaker than Shadow Assassin, 5/2 Thu hồi): Khi bị tấn công lần đầu mỗi lượt: chuyển đòn tấn công sang 1 quái khác của bạn. Reuses the redirect machinery (`EFX-035`, `retarget`), from a monster trigger instead of a trap. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`retarget`, attack declaration), `internal/effects`.


- [ ] `EFX-068` **An equip goes only on its caster's own monsters, and grants only bonuses.**
      Raised 2026-11-30 out of `CRD-013` (Vòng Kim Cô). Needs an equip cast onto an opponent's monster (it stays in its caster's zone), a negative ATK grant, and a lock that holds while a named card is on the caster's field. ⚠️ Owner decision 2026-11-30: no ATK or DEF ever reads below 0; the effective ATK must floor at 0 like the existing battle-only mods, and a test must pin it. Unmeasured.
      → `internal/engine` (`fieldCastActions`, `EffectiveATK`, `attackActions`), `internal/cards` (equip data).

- [ ] `EFX-069` **Nothing counts a player's own monsters as they are destroyed.**
      Raised 2026-11-30 out of `CRD-013` (81 Kiếp Nạn: +1 Nạn per Phe Tây Du monster of yours destroyed; at 9, draw 3 and the spell goes to the graveyard). Needs a trigger on a continuous spell when its owner's monster is destroyed (after Bị phá / Xuống mộ, any destroy route), on top of `EFX-062`'s counters on a spell. Unmeasured.
      → `internal/engine` (`destroy`, continuous spells), `internal/effects`.

- [ ] `EFX-070` **A trap's `on_trigger` is read-only: it can change the attack but cannot act.**
      Raised 2026-11-30 out of `CRD-013` (72 Phép Thần Thông places a Khỉ Phân Thân token; Tơ Nhện locks the attacker until the end of its owner's next turn). Needs a step after the trap resolves where its script may place a token or lock the attacker (today `lock_attack` is only `on_choice` of a cast). Unmeasured.
      → `internal/engine/trap.go`, `internal/effects/sandbox.go`.

- [ ] `EFX-071` **Only monsters have Đầu lượt.**
      Raised 2026-11-30 out of `CRD-013` (Hoả Diệm Sơn: at the opponent's turn start, the opponent loses 1 HP). Needs an environment trigger at a turn start, its owner's or the opponent's, with `damage`. Unmeasured.
      → `internal/engine` (`hookTurnStart`), `internal/effects`.

- [ ] `EFX-072` **A monster cannot make its own attack depend on another card being on the field.**
      Raised 2026-11-30 out of `CRD-011` (Sleeping Beauty: "không tấn công được khi chưa có Hoàng Tử của bạn trên sân"). Needs a card-data rule or a read-only gate on the unit's attacks (like `can_activate` for activations), read by `attackActions`. Unmeasured.
      → `internal/engine` (`attackActions`), `internal/cards` or `internal/effects`.

- [ ] `EFX-073` **No effect sends a monster back into a deck.**
      Raised 2026-11-30 out of `CRD-013` (Bình Hồ Lô: "Thu hồi quái tấn công về deck của chủ nó"; owner: the text says Thu hồi về deck, never "hút"). Needs a move of a field monster (either side) into its owner's deck, then a shuffle with the match RNG; not a destroy (no Bị phá, no Xuống mộ, the graveyard is untouched), equips detach through `leaveField`. Ties in with `EFX-060` (Thu hồi as an in-text term) for the wording. Unmeasured.
      → `internal/engine` (`leaveField`, deck shuffle), `internal/effects`.
- [ ] `RUL-019` **A Hiến tế cost is fixed; it cannot drop when the sacrificed monster matches.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Lạc Long Quân: Hiến tế 2, or Hiến tế 1 when the sacrificed monster is Phe Lạc Hồng. Close to sacrifice weight (`RUL-014`), which today comes only from an environment and a card id. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`sacrificeSets`, `sacrificeWeight`), `internal/cards` (`cost:`), the UI cost line.

- [ ] `RUL-020` **The table has no shared state such as a water level.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Mực nước, 0-5, shared by both players and public. Thủy Tinh (Đầu lượt của bạn: nâng Mực nước 1; never returned by it), Sơn Tinh (Khiêu khích; Mỗi lượt: hạ Mực nước 1; +1 DEF per level), Sóng Thần (nâng Mực nước 2, rồi Thu hồi mọi quái có DEF thấp hơn Mực nước, trừ Thủy Tinh), Văn Lang (môi trường: +1 ATK Phe Lạc Hồng; Mỗi lượt: nâng hoặc hạ Mực nước 1), Lạc Hầu (Khi được Triệu hồi thường: nâng hoặc hạ Mực nước 1). To design: whether a level on its own ever returns monsters (or only Sóng Thần), its view, its log line, the agent prompt. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`Game`, views), `internal/effects`, `ui` (a table marker), `internal/agent/claude.md.tmpl`.

- [ ] `RUL-021` **A player only ever summons onto their own field and never takes the opponent's hand cards.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Trọng Thủy (sử thi, 4/3): Chỉ Triệu hồi thường lên sân đối thủ; đối thủ điều khiển. Đầu lượt của bạn: lấy ngẫu nhiên 1 lá trên tay đối thủ về tay bạn. Rời sân: bạn rút 1 lá. The opponent controls him, so they can attack with him or pay a Hiến tế with him to be rid of him; both make him leave, and his owner draws. ⚠️ Ownership vs control (graveyard, collection, decks) and hidden information (the taken card) need a spec. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (summon, `Unit` owner), `internal/match` (hidden info), CLAUDE.md **Hidden information**.

- [ ] `RUL-022` **Two monsters can never share a slot.**
      Raised 2026-11-29 out of `CRD-010` (the Lạc Hồng card list, effects fixed that day). Cây Tre Trăm Đốt (phép tức thời, sử thi, "khắc nhập"): gộp 2 quái của bạn thành 1 trong ô của quái thứ nhất, ATK và DEF cộng lại; the other slot empties. Proposed rules, for the owner: the merged unit keeps both cards' effects and keywords and the first one's stance; it counts as one monster (one Hiến tế, one attack); destroyed, both cards go to the graveyard and each runs its own Bị phá / Xuống mộ; Thu hồi returns both; its equips stay on it. Unmeasured; nothing designed beyond this line.
      → `internal/engine` (`Unit`, `leaveField`), views, `ui` (a stacked slot).

- [ ] `RUL-023` **A match can only end by HP or an empty deck; the human cannot concede when the game is lost.**
      Raised 2026-11-29 by the owner: "cơ chế đầu hàng sớm, khi bị bất lợi ko thể lật kèo". Nothing designed.
      **To design:** a legal action (`concede`, any phase, either seat, never during the coin toss?) that goes through `Apply` so the log and a seed still replay the match; a `game_over` with a reason (`concede`) the UI, the log and the agent prompt read; a confirm step in the UI ("Đầu hàng?") with a key; the post-game review still runs. **Owner decision 2026-11-29: the agent may concede too** when it cannot play on ("agent có thể đầu hàng sớm nếu ko chơi tiếp dc"): the action is in its `legal`, and the prompt says when (no way back, e.g. lethal on board and no answer), so it never concedes a game it can still turn. ⚠️ A conceded match must still reach game over through the one engine path, so `MaskHidden`, the review and `submit_lessons` behave as after any loss.
      → `internal/engine` (actions, game over), `internal/match`, `ui` (agent panel or table menu), `internal/agent/claude.md.tmpl`.

- [ ] `CRD-010` **MYT has no Lạc Hồng faction or cards yet; the 34 cards and their effects are fixed.**
      Raised 2026-11-29 out of `CRD-006`. Owner decisions 2026-11-29: the names below, then every effect, stat and cost below (approved the same day); effects designed for the legend first, beyond today's engine where it fits, with the missing engine work filed as its own items; four play styles so one faction builds several decks; more cards than other factions; a rarity skew is fine; four legendaries; MYT may grow past 55 and split into MYT-1 and MYT-2. Faction id `lac_hong`, label "Lạc Hồng". The cards today's engine can build ship first as `CRD-015`, in parallel with the engine items.

      **1. Con Rồng Cháu Tiên** (eggs that hatch into a swarm, then split onto the mountain or into the sea)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Lac Long Quan / Lạc Long Quân | monster · legendary · 8/7 · Hiến tế 2 (1 if the sacrifice is Phe Lạc Hồng) | Trên sân: mọi quái Phe Lạc Hồng khác +1 ATK. | `RUL-019`, `EFX-056` |
      | Au Co / Âu Cơ | monster · epic · 2/5 · Hiến tế 1 | Khi được Triệu hồi thường: đặt token Bọc Trăm Trứng (0/3) vào một ô trống. Xuống mộ: lấy 1 lá Phép/Bẫy Phe Lạc Hồng từ deck lên tay. | `EFX-057`, `EFX-058` |
      | Hundred-Egg Sac / Bọc Trăm Trứng | token 0/3 | Đầu lượt của bạn: +1 Trứng; đủ 2 Trứng thì nở thành 2 token Con Lạc Việt (Lac Viet Child, 1/1). | `EFX-057` |
      | Kinh Duong Vuong / Kinh Dương Vương | monster · rare · 3/4 | Bị phá: lấy Lạc Long Quân từ deck lên tay. | `EFX-058` |
      | Lac Lord / Lạc Tướng | monster · common · 2/3 | Trên sân: +1 ATK cho mỗi token trên sân của bạn. | `EFX-056` |
      | Fifty Up the Mountains, Fifty Down to the Sea / 50 Lên Non, 50 Xuống Biển | instant · epic | Chia quái của bạn làm 2 nhóm: nhóm lên non chuyển thế Phòng thủ, +3 DEF đến hết lượt đối thủ; nhóm xuống biển +2 ATK lượt này. | `EFX-059` |
      | Lac Viet Warrior / Chiến Binh Lạc Việt | monster · common · 4/2 · Hiện diện (Phe Lạc Hồng) | — | `CRD-015` |
      | Bo Chinh / Bồ Chính | monster · common · 1/2 | Trên sân: token của bạn +1 ATK. (support) | `EFX-056` |

      **2. Kén Rể** (Sơn Tinh against Thủy Tinh: the water level and the wedding gifts)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Hung King XVIII / Vua Hùng Thứ 18 | monster · legendary · 4/6 · Hiến tế 1 | Mỗi lượt: trả 2 HP, lấy 1 lá "Lễ vật" từ deck lên tay. | `EFX-058` |
      | Mi Nuong / Mị Nương | monster · epic · 2/2 · Chỉ Triệu hồi ĐB | Chỉ lên sân bằng sính lễ. Trên sân: Sơn Tinh / Thủy Tinh của bạn +3 ATK và Bất tử (1). | `EFX-056`, `EFX-061` |
      | Son Tinh / Sơn Tinh | monster · epic · 3/7 | Khiêu khích. Mỗi lượt: hạ Mực nước 1. +1 DEF cho mỗi mức Mực nước. | `RUL-020`, `EFX-059` |
      | Thuy Tinh / Thủy Tinh | monster · epic · 6/3 · Hiến tế 1 | Đầu lượt của bạn: nâng Mực nước 1. Không bị Mực nước Thu hồi. | `RUL-020` |
      | Nine-Tusk Elephant, Nine-Spur Rooster, Nine-Mane Horse / Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao | equip · epic | +2 ATK / +2 DEF cho quái Phe Lạc Hồng. Nếu là Sơn Tinh hoặc Thủy Tinh: Triệu hồi ĐB Mị Nương từ tay hoặc deck. (a Lễ vật) | `EFX-059`, `EFX-061` |
      | Hung King's Offering / Lễ Vật Vua Hùng | instant · rare | Rút 1 lá. Có Vua Hùng trên sân: hồi 3 HP và rút thêm 1. (a Lễ vật) | `CRD-015` |
      | Tsunami / Sóng Thần | instant · epic | Nâng Mực nước 2, rồi Thu hồi mọi quái có DEF thấp hơn Mực nước (trừ Thủy Tinh). | `RUL-020`, `EFX-060` |
      | Rising Mountain / Núi Dâng | trap · rare | Khi quái của bạn bị tấn công: quái đó +3 DEF trong trận. Nếu là Sơn Tinh: huỷ đòn tấn công. | `EFX-059` |
      | Van Lang / Văn Lang | environment · epic | Nền văn minh Lạc Việt. +1 ATK cho quái Phe Lạc Hồng. Mỗi lượt: nâng hoặc hạ Mực nước 1. | `RUL-020` |
      | Hung Temple, Root of the Viet Land / Đền Hùng – Cội Nguồn Đất Việt | environment · epic | +1 DEF cho quái Phe Lạc Hồng. Mỗi lượt: xáo 1 quái Phe Lạc Hồng trong mộ của bạn vào deck, rồi hồi 2 HP. | `EFX-059`, `EFX-066` |
      | Lac Hau / Lạc Hầu | monster · common · 1/2 | Khi được Triệu hồi thường: nâng hoặc hạ Mực nước 1. (support) | `RUL-020` |

      **3. Cổ Loa** (Nỏ Thần's direct damage grows each turn; Mị Châu and Trọng Thủy bring the betrayal)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Divine Crossbow / Nỏ Thần | continuous spell · epic | Không hết hạn; chỉ 1 Nỏ Thần trên sân của bạn. Đầu lượt của bạn: +1 Lẫy (tối đa 5). Mỗi lượt: gây sát thương bằng số Lẫy cho đối thủ, rồi Lẫy về 1. | `EFX-062` |
      | An Duong Vuong / An Dương Vương | monster · legendary · 6/6 · Hiến tế 2 | Trên sân: Nỏ Thần gây thêm 2 sát thương. Bị phá: Triệu hồi ĐB Thần Kim Quy từ deck. | `EFX-062` |
      | Golden Turtle / Thần Kim Quy | monster · rare · 2/5 | Khiêu khích. Mỗi lượt: +1 Lẫy cho Nỏ Thần của bạn. | `EFX-062` |
      | Cao Lo / Cao Lỗ | monster · rare · 3/3 | Khi được Triệu hồi thường: lấy Nỏ Thần từ deck lên tay. | `EFX-058` |
      | My Chau / Mị Châu | monster · rare · 1/4 | Trên sân: Nỏ Thần gây thêm 2 sát thương, nhưng đối thủ được xem các lá úp của bạn. Bị phá: để lại token Ngọc Trai (Pearl, 0/2). | `EFX-062`, `EFX-063` |
      | Trong Thuy / Trọng Thủy | monster · epic · 4/3 | Chỉ Triệu hồi thường lên sân đối thủ; đối thủ điều khiển. Đầu lượt của bạn: lấy ngẫu nhiên 1 lá trên tay đối thủ về tay bạn. Rời sân: bạn rút 1 lá. | `RUL-021` |
      | Promise / Lời Hẹn Ước | trap · rare | Khi quái của bạn bị phá trong chiến đấu: quái đã phá nó cũng bị phá. | `EFX-064` |

      **4. Phù Đổng** (monsters that grow turn by turn)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Saint Giong / Thánh Gióng | monster · legendary · 1/1 | Đầu lượt của bạn: +2 ATK, +2 DEF (tối đa +8). | `EFX-059` |
      | Iron Horse / Ngựa Sắt | equip · rare | +2 ATK và Bay. | `EFX-061` |
      | Golden Bamboo / Tre Đằng Ngà | instant · common | Một quái Phe Lạc Hồng của bạn +3 ATK lượt này; +5 thay vì +3 nếu quái đó không có trang bị (Gióng's iron staff broke; he pulled up bamboo). | `EFX-059` |
      | Hundred-Knot Bamboo / Cây Tre Trăm Đốt | instant · epic | Khắc nhập: gộp 2 quái của bạn thành 1 trong một ô, ATK và DEF cộng lại. | `RUL-022` |
      | Lang Lieu / Lang Liêu | monster · common · 2/3 | Khi được Triệu hồi thường: thêm 1 lá Bánh Chưng vào tay. | `EFX-065` |
      | Square Rice Cake / Bánh Chưng | instant · common | Hồi 3 HP, rút 1 lá; chỉ dùng khi chưa đầy máu. | `CRD-015` |
      | Coconut Boy / Sọ Dừa | monster · common · 0/4 | Bị phá: rút 1 lá. | `CRD-015` |
      | Cuoi / Chú Cuội | monster · common · 4/2 | Thu hồi. Khi bị tấn công lần đầu mỗi lượt: chuyển đòn tấn công sang 1 quái khác của bạn. | `EFX-067` |
      | Mai An Tiem / Mai An Tiêm | monster · common · 1/3 | Cuối lượt: nếu không tấn công lượt này, rút 1 lá. (support) | `CRD-015` |

      Counts: 34 collectable cards (3 tokens not counted): 10 common, 8 rare, 12 epic, 4 legendary; 21 monsters, 13 spells and traps. Thạch Sanh dropped (owner 2026-11-29). The three tokens (Bọc Trăm Trứng `egg_sac_token`, Con Lạc Việt `lac_viet_child_token`, Ngọc Trai `pearl_token`) are declared in `myt.yaml` with art since 2026-11-30, ahead of the cards that summon them. "Lễ vật" cards: Lễ Vật Vua Hùng and Voi Chín Ngà... (Vua Hùng's search reads that list).
      **Approved by the owner 2026-11-29**, the whole list including these calls of mine: Mị Nương grants Bất tử (1), not "never destroyed in battle" (unlimited, it would lock the opponent's battles behind Sơn Tinh's Khiêu khích: Sơn Tinh could not die in battle and Mị Nương, 2/2, could not be attacked; Bất tử (N) saves N times a turn and resets every turn); Nỏ Thần is one per field; Đền Hùng's +1 DEF; Chú Cuội's redirect; Trọng Thủy's "Rời sân: bạn rút 1".
      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`, `internal/engine` (`Factions`), `ui/src/theme` (`faction.lac_hong`).

- [ ] `CRD-011` **MYT has no Cổ Tích (Fairy Tale) faction or cards yet; the 21 cards and their effects are fixed.**
      Raised 2026-11-29 out of `CRD-006`. Owner decisions 2026-11-30: effects designed for the story first, as Tây Du (`CRD-013`), with the missing engine work filed as its own items; **two play styles only** (a third, Phù thuỷ và phép lạ, was proposed and dropped); environments each with their own mechanic, not one shared shape; no trap may repeat another trap's mechanic, in this faction or in the game, and the traps lean on the faction. Faction id `fairytale`, label "Cổ Tích" (so it never reads as BAS's Rừng). The cards today's engine can build ship first as `CRD-017`.

      **1. Rừng sâu** (Cô Bé Quàng Khăn Đỏ and Ba Chú Heo Con: chains of summons, a hard wall)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Big Bad Wolf / Sói Già | monster · legendary · 7/4 · Hiến tế 2 | Khi tấn công: quái bị tấn công −4 DEF (thổi bay nhà). Tiêu diệt: hồi 2 HP (nuốt chửng). | `CRD-017` |
      | Little Red Riding Hood / Cô Bé Quàng Khăn Đỏ | monster · rare · 1/3 | Bị phá: có thể Triệu hồi ĐB Người Thợ Săn từ tay hoặc deck. | `CRD-017` |
      | The Huntsman / Người Thợ Săn | monster · rare · 4/3 | Khi tấn công: quái bị tấn công −2 ATK, −2 DEF. | `CRD-017` |
      | Grandmother / Bà Ngoại | monster · common · 0/3 | Bị phá: hồi 3 HP. | `CRD-017` |
      | Straw House Pig / Heo Nhà Rơm | monster · common · 1/1 | Bị phá: có thể Triệu hồi ĐB Heo Nhà Gỗ từ deck. | `CRD-017` |
      | Wood House Pig / Heo Nhà Gỗ | monster · common · 1/3 | Bị phá: có thể Triệu hồi ĐB Heo Nhà Gạch từ deck. | `CRD-017` |
      | Brick House Pig / Heo Nhà Gạch | monster · common · 1/6 | Khiêu khích. | `CRD-017` |
      | Brick Wall / Bức Tường Gạch | trap · rare | Khi bị tấn công: Triệu hồi ĐB Heo Nhà Gạch từ tay hoặc deck, rồi chuyển đòn sang nó. | `EFX-070` |
      | Dark Forest / Khu Rừng Tối | environment · epic | Bầy sói rình rập: Mỗi lượt, đặt 1 token Sói Con (Wolf Cub, 2/1) vào ô trống. | `CRD-017` |

      **2. Cung điện và lời nguyền** (the princesses call the Prince, the Prince wakes them; the Evil Queen and her mirror)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Fairy Godmother / Bà Tiên Đỡ Đầu | monster · legendary · 2/6 · Hiến tế 1 | Phép màu: Mỗi lượt, Triệu hồi ĐB 1 nàng công chúa (Lọ Lem, Bạch Tuyết hoặc Người Đẹp Ngủ Trong Rừng) từ tay. | `CRD-017` |
      | Evil Queen / Hoàng Hậu Độc Ác | monster · legendary · 5/6 · Hiến tế 2 | Gương thần: Mỗi lượt, trả 2 HP, đối thủ mất 3 HP. | `CRD-017` |
      | Cinderella / Lọ Lem | monster · epic · 3/4 | Khi được Triệu hồi thường: Triệu hồi ĐB Hoàng Tử từ tay hoặc deck. | `CRD-017` |
      | Prince Charming / Hoàng Tử | monster · rare · 4/4 | Nụ hôn: Mỗi lượt, Triệu hồi ĐB Người Đẹp Ngủ Trong Rừng hoặc Bạch Tuyết từ mộ của bạn. | `CRD-017` |
      | Sleeping Beauty / Người Đẹp Ngủ Trong Rừng | monster · epic · 6/6 · Hiến tế 1 | Ngủ: không tấn công được khi chưa có Hoàng Tử của bạn trên sân. | `EFX-072` |
      | Snow White / Bạch Tuyết | monster · rare · 2/4 | Khi được Triệu hồi thường: đặt token Chú Lùn (Dwarf, 1/1) vào mọi ô trống. | `CRD-017` |
      | Frog Prince / Hoàng Tử Ếch | monster · common · 1/1 | Nụ hôn: Mỗi lượt, hiến tế nó, Triệu hồi ĐB Hoàng Tử từ tay hoặc deck. | `CRD-017` |
      | Glass Slipper / Giày Thuỷ Tinh | equip · rare | Chỉ gắn cho quái Phe Cổ Tích: Bất tử (1); gắn cho Lọ Lem thì thêm +3 ATK. | `CRD-017` (the Bất tử), `EFX-056` (the +3 by name) |
      | Poisoned Apple / Táo Độc | trap · rare | Khi bị tấn công: nếu Hoàng Hậu Độc Ác của bạn trên sân, phá huỷ quái tấn công. | `EFX-064` |
      | Cursed Spindle / Con Thoi Nguyền Rủa | trap · epic | Khi đối thủ Triệu hồi thường: quái đó ngủ, chuyển sang thế Phòng thủ và bị trói đến hết lượt sau. | `EFX-070` (a summon trap that acts) |
      | Magic Mirror / Gương Thần | trap · rare | Khi bị tấn công: quái tấn công −1 ATK cho mỗi quái Phe Cổ Tích của bạn trên sân. | `CRD-017` |
      | Enchanted Castle / Lâu Đài Phép | environment · epic | Tường gai hoa hồng: quái Phòng thủ của bạn +2 DEF. | `EFX-059` |

      Counts: 21 collectable cards (2 tokens not counted: Sói Con, whose English name Wolf Cub stays distinct from BAS's Wolf Pup, and Chú Lùn): 5 common, 8 rare, 5 epic, 3 legendary; 13 monsters, 8 spells and traps (4 traps, 2 environments, 1 equip).
      **Approved by the owner 2026-11-30**, including: Fairy Godmother summons only the three princesses (a Triệu hồi ĐB ignores every cost, so an open "any Phe Cổ Tích from hand" would put the Evil Queen, Hiến tế 2, on the field for nothing; the costliest princess, Sleeping Beauty, is Hiến tế 1 and cannot attack without the Prince); the environments differ in kind (Dark Forest makes bodies, Enchanted Castle walls, no shared +1 ATK); the four traps each own a mechanic no other trap has: Brick Wall summons then redirects, Magic Mirror scales with the faction, Poisoned Apple destroys only with the Evil Queen, Cursed Spindle is the summon trap that puts to sleep (neither destroy nor return). The dropped style held Gingerbread Witch, Hansel & Gretel, Rapunzel, Jack, the Giant, the Pied Piper, Magic Beans, Breadcrumbs and Gingerbread House; Magic Mirror moved to the palace.
      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`, `internal/engine` (`Factions`), `ui/src/theme` (`faction.fairytale`).
- [ ] `CRD-012` **MYT has no Nghìn Lẻ Một Đêm faction or cards yet.**
      Raised 2026-11-29 out of `CRD-006`. Theme: Arabian Nights, e.g. the lamp djinn, the flying carpet (Bay), the forty thieves, the roc (proposals). About 12-13 cards.
      Its cards go in `data/cards/myt.yaml` (series `MYT`, numbered from 1), with art and an art record each (`data/cards/art/`), names in English with `name_vi`. The faction id and label join `engine.Factions` with this wave's first card, with a theme token `faction.<id>` (`ui/src/theme`); the agent prompt lists it from the same slice (`TestPromptFactions`). Each card needing an engine capability the Lua API lacks gets its own item rather than blocking the wave. Owner decisions 2026-11-29: series `MYT` "Miền Cổ Tích", four factions (this one among them), one faction per wave, about 55 cards over the series, its own pack at 100 vàng. ⚠️ **Still the owner's to decide:** the card list (names, stats, rarities, effects), proposed and approved per wave before anything is built.

- [ ] `CRD-013` **MYT has no Tây Du faction or cards yet; the 32 cards and their effects are fixed.**
      Raised 2026-11-29 out of `CRD-006`. Owner decisions 2026-11-30: effects designed for the story first ("muốn hiệu ứng theo truyện hơn"), beyond today's engine where it fits, with the missing engine work filed as its own items; added at the owner's request the gourd, the 72 transformations, the alchemy furnace, environments such as the Heavenly Palace, and more traps. Faction id `tay_du`, label "Tây Du". The cards today's engine can build ship first as `CRD-016`.

      **1. Thầy trò thỉnh kinh** (Đường Tăng draws the attacks, the disciples each have a role)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Sun Wukong / Tôn Ngộ Không | monster · legendary · 7/5 · Hiến tế 2 | Bay (Cân Đẩu Vân). Bất tử (2) (72 phép biến hoá). Mỗi lượt: đặt token Khỉ Phân Thân (Monkey Clone, 2/1) vào 1 ô trống. | `CRD-016` |
      | Tang Sanzang / Đường Tăng | monster · rare · 0/4 | Khiêu khích. Trên sân: Tôn Ngộ Không, Trư Bát Giới, Sa Tăng của bạn +2 ATK. | `EFX-056` |
      | Zhu Bajie / Trư Bát Giới | monster · epic · 5/6 · Hiến tế 1 | Cuối lượt: nếu không tấn công, hồi 2 HP. | `CRD-016` |
      | Sha Wujing / Sa Tăng | monster · common · 2/5 | Bị phá: rút 1 lá. | `CRD-016` |
      | White Dragon Horse / Bạch Long Mã | monster · rare · 3/2 · Hiện diện ("Tang Sanzang") | Bay. | `CRD-016` |
      | Ruyi Jingu Bang / Như Ý Kim Cô Bổng | equip · epic | Chỉ gắn cho quái Phe Tây Du: +2 ATK; gắn cho Tôn Ngộ Không thì +4. | `EFX-056` |
      | Golden Headband / Vòng Kim Cô | equip · rare | Gắn lên 1 quái đối thủ: −2 ATK (không dưới 0). Khi bạn có Đường Tăng trên sân, quái đó không tấn công được. | `EFX-068` |
      | Eighty-One Tribulations / 81 Kiếp Nạn | continuous spell · epic | Mỗi khi 1 quái Phe Tây Du của bạn bị phá: +1 Nạn. Đủ 9 Nạn: rút 3 lá, rồi phép này vào mộ. | `EFX-062`, `EFX-069` |
      | Flowing Sand River / Lưu Sa Hà | trap · common | Khi bị tấn công: chuyển đòn sang Sa Tăng của bạn. | `CRD-016` |

      **2. Thiên Đình** (strong monsters, costly, lock the opponent)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Jade Emperor / Ngọc Hoàng | monster · legendary · 4/8 · Hiến tế 2 | Khi được Triệu hồi thường: Triệu hồi ĐB Nhị Lang Thần hoặc Na Tra từ tay hoặc deck. | `CRD-016` |
      | Erlang Shen / Nhị Lang Thần | monster · epic · 6/4 · Hiến tế 1 | Khi được Triệu hồi thường: đặt token Hao Thiên Khuyển (Celestial Hound, 2/1). Khi tấn công: quái bị tấn công −3 DEF. | `CRD-016` |
      | Nezha / Na Tra | monster · rare · 4/2 | Bay. Mỗi lượt: trả 2 HP, đánh thêm 1 lần. | `CRD-016` |
      | Taishang Laojun / Thái Thượng Lão Quân | monster · rare · 1/4 | Khi được Triệu hồi thường: lấy Lò Luyện Đan từ deck lên tay. Mỗi lượt: hiến tế 1 quái khác của bạn, rút 2 lá. | `EFX-058` (the search; the rest `CRD-016`) |
      | Guanyin / Quan Âm Bồ Tát | monster · epic · 2/6 · Hiến tế 1 | Mỗi lượt: Triệu hồi ĐB 1 quái Phe Tây Du từ mộ của bạn. | `CRD-016` |
      | Heavenly Soldier / Thiên Binh | monster · common · 4/2 · Hiện diện (Phe Tây Du) | — | `CRD-016` |
      | Five Elements Mountain / Ngũ Hành Sơn | instant · rare | Trói 1 quái đối thủ: không tấn công được đến hết lượt sau. | `CRD-016` |
      | Peach of Immortality / Bàn Đào | instant · rare | Hồi 4 HP; có Tôn Ngộ Không trên sân thì rút thêm 2 lá. | `CRD-016` (`own_field()` in `on_cast` since `CRD-015`) |
      | Alchemy Furnace / Lò Luyện Đan | continuous spell · epic · 3 turns | Cuối lượt của bạn: +1 Kim Đan (tối đa 3). Mỗi lượt: dùng 1 Kim Đan, hồi 3 HP hoặc +2 ATK cho 1 quái đến hết lượt. | `EFX-062`, `EFX-059` |
      | Heavenly Palace / Thiên Đình | environment · epic | +1 ATK cho quái Phe Tây Du. Mỗi lượt: đặt 1 token Thiên Binh Thủ Vệ (Heavenly Guard, 1/2) vào ô trống. | `CRD-016` |
      | Heaven's Net / Thiên La Địa Võng | trap · rare | Khi đối thủ đánh thẳng vào bạn: huỷ đòn. Nếu quái tấn công có Bay, phá huỷ nó. | `CRD-016` (the cancel), `EFX-064` + `flying` on `ctx.event.attacker` (the destroy) |
      | Fiery Golden Eyes / Hoả Nhãn Kim Tinh | trap · rare | Khi đối thủ Triệu hồi thường: lật ngửa mọi lá úp của đối thủ (nhìn thấu yêu quái). | `EFX-063` |
      | 72 Transformations / 72 Phép Thần Thông | trap · rare | Khi quái Phe Tây Du của bạn bị tấn công: huỷ đòn. Nếu là Tôn Ngộ Không: đặt thêm 1 token Khỉ Phân Thân. | `CRD-016` (the cancel), `EFX-070` (the token) |

      **3. Yêu quái động** (fast hitters, direct damage, disruption)
      | card | type · rarity · ATK/DEF · cost | effect | needs |
      | --- | --- | --- | --- |
      | Bull Demon King / Ngưu Ma Vương | monster · legendary · 7/6 · Hiến tế 2 | Tiêu diệt: +1 ATK. Trên sân: Thiết Phiến Công Chúa và Hồng Hài Nhi của bạn +2 ATK. | `EFX-056` |
      | Princess Iron Fan / Thiết Phiến Công Chúa | monster · rare · 3/3 | Mỗi lượt: đưa 1 quái đối thủ về tay chủ nó (Quạt Ba Tiêu). | `EFX-060` |
      | Red Boy / Hồng Hài Nhi | monster · rare · 4/1 | Tiêu diệt: gây 2 sát thương cho đối thủ. | `CRD-016` |
      | Golden & Silver Horn Kings / Kim Giác Ngân Giác | monster · epic · 4/4 · Hiến tế 1 | Khi được Triệu hồi thường: lấy Bình Hồ Lô từ deck lên tay. | `EFX-058` |
      | White Bone Demon / Bạch Cốt Tinh | monster · common · 2/2 | Bị phá: có thể Triệu hồi ĐB 1 Bạch Cốt Tinh từ deck. | `CRD-016` |
      | Minor Demon / Tiểu Yêu | monster · common · 2/1 | Xuống mộ: rút 1 lá. | `CRD-016` |
      | Purple-Gold Gourd / Bình Hồ Lô | trap · epic | Khi bị tấn công: Thu hồi quái tấn công về deck của chủ nó. Có Kim Giác Ngân Giác trên sân: rút 1 lá. | `EFX-073` |
      | Spider Web / Tơ Nhện | trap · common | Khi bị tấn công: huỷ đòn, và quái tấn công bị trói đến hết lượt sau. | `EFX-070` |
      | Flower-Fruit Mountain / Hoa Quả Sơn | environment · rare | +1 ATK cho quái Phe Tây Du. Mỗi lượt: hồi 2 HP. | `CRD-016` |
      | Flaming Mountains / Hoả Diệm Sơn | environment · epic | +1 ATK cho quái Phe Tây Du. Đầu lượt của đối thủ: đối thủ mất 1 HP. | `EFX-071` |

      Counts: 32 collectable cards (3 tokens not counted: Khỉ Phân Thân, Hao Thiên Khuyển, Thiên Binh Thủ Vệ): 6 common, 13 rare, 10 epic, 3 legendary; 16 monsters, 16 spells and traps (7 traps, 3 environments).
      **Approved by the owner 2026-11-30**, including these rulings: Kim Đan caps at 3; the three environments share one shape, +1 ATK for Phe Tây Du plus one perk, and none costs its owner (Hoả Diệm Sơn burns only the opponent); Sa Tăng has no Khiêu khích, so Lưu Sa Hà is not dead (Đường Tăng's Khiêu khích pulls an attack, the trap moves it onto Sa Tăng); every ATK/DEF reduction floors at 0, never negative (`EFX-068` pins it for its negative equip); Heaven's Net and Hoả Nhãn Kim Tinh say "về tay chủ nó" until `EFX-060` makes Thu hồi an in-text term, then read "Thu hồi quái đó" (superseded the same day by the trap rework below).
      **Trap rework, owner-approved 2026-11-30** ("đảm bảo các bẫy mới đừng bị trùng lập tính năng"): every trap in the game now has its own mechanic. Heaven's Net was a summon trap that returned the monster (Goblin Trap's shape); it is now the only trap on a direct attack, with a Bay bonus (owner: a trap only against Bay would be dead against a deck without Bay; the cancel works against every deck). Hoả Nhãn Kim Tinh was Goblin Trap's destroy-or-return; it now reveals the opponent's face-down cards. Bình Hồ Lô destroyed the attacker like Cổ Tích's Táo Độc; it now Thu hồi the attacker to its owner's deck (owner: the text says "Thu hồi về deck", never "hút"). Tơ Nhện lost its −3 ATK (Ancient Oath's) and cancels the attack, then locks the attacker.
      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`, `internal/engine` (`Factions`), `ui/src/theme` (`faction.tay_du`).
- [ ] `CRD-016` **None of the Tây Du cards today's engine can build exists yet.**
      Raised 2026-11-30 out of `CRD-013`: the 20 cards marked `CRD-016` there, 3 of them with part of their effect (Tôn Ngộ Không, Trư Bát Giới, Sa Tăng, Bạch Long Mã, Lưu Sa Hà, Ngọc Hoàng, Nhị Lang Thần, Na Tra, Thái Thượng Lão Quân without its search, Quan Âm Bồ Tát, Thiên Binh, Ngũ Hành Sơn, Bàn Đào, Thiên Đình, Thiên La Địa Võng with the direct-attack cancel only, 72 Phép Thần Thông with the cancel only, Hồng Hài Nhi, Bạch Cốt Tinh, Tiểu Yêu, Hoa Quả Sơn; Hoả Nhãn Kim Tinh and Tơ Nhện left it with the trap rework), plus the `tay_du` faction (id, label "Tây Du", theme token `faction.tay_du`) and the three tokens. Each card needs art and an art record. ⚠️ A card shipped with part of its effect prints only the part it does; its text grows when its engine item lands.
      → `data/cards/myt.yaml`, `data/cards/effects/`, `data/cards/art/`.

- [ ] `CRD-017` **None of the Cổ Tích cards today's engine can build exists yet.**
      Raised 2026-11-30 out of `CRD-011`: the 16 cards marked `CRD-017` there, 1 of them with part of its effect (Sói Già, Cô Bé Quàng Khăn Đỏ, Người Thợ Săn, Bà Ngoại, Heo Nhà Rơm, Heo Nhà Gỗ, Heo Nhà Gạch, Khu Rừng Tối, Bà Tiên Đỡ Đầu, Hoàng Hậu Độc Ác, Lọ Lem, Hoàng Tử, Bạch Tuyết, Hoàng Tử Ếch, Gương Thần, Giày Thuỷ Tinh with the Bất tử only), plus the `fairytale` faction (id, label "Cổ Tích", theme token `faction.fairytale`) and the tokens Sói Con and Chú Lùn. Each card needs art and an art record. ⚠️ Bà Tiên Đỡ Đầu's pick is a private step over the hand (`hand_cards` by name); a card shipped with part of its effect prints only the part it does.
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

- [ ] `AGT-006` **Spec §9 asks for a configurable per-turn agent timeout; only "unlimited" exists.**
      Raised 2026-11-19 in the final review. `wait_for_my_turn` already returns every 45s; the missing part is a limit on the agent's own thinking time.

- [ ] `AGT-015` **Re-masking runs every panel item that still hides a name through `maskCards` after every play, compiling one regexp per name and word each time.** Raised 2026-11-29 in the `AGT-013` self-review. Unmeasured: no match has been timed; a long match may hold a few hundred such items. Measure `playLocked` on a recorded `agent-stream.jsonl` before optimising (cache the compiled patterns per view).
      → `internal/match/mask.go` `remaskLocked`, `wordPattern`.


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

- [ ] `AGT-016` **The agent's card language is not a setting: the agent reads English names and the Vietnamese-structured effect text it always read.**
      Raised 2026-11-30 out of `WEB-025`. `WEB-025` changes only what the player sees; `engine.Card.Name`, `Effect.Text`, `Card.Text` and every keyword label stay byte-identical for the agent (the `TestAgentTextUnchanged` golden). **To decide:** whether the agent should read the `text_en` of each card (placeholders already resolve to English names), and what that does to its prompt, `agent/strategy.md` and the lessons it wrote against the Vietnamese wording. A change moves the golden on purpose, so it needs an owner decision first.
      → `internal/cards` (engine copies), `internal/agent` (prompt template), `agent/strategy.md`.

- [ ] `WEB-026` **The UI is English only where `WEB-025` put it: card names and card text. Everything else stays Vietnamese.**
      Raised 2026-11-30 out of `WEB-025` (owner scope: cards first). Still Vietnamese by design: UI chrome, log sentences, the type/kind line, status pills, the "Chỉ Triệu hồi thường" chip, HowToPlay. Also Vietnamese-structured inside English card text: the cost-line connective words ("Phe", "tên có", "Hiến tế (1 Phe Goblin)") and the Sacrifice keyword's English explanation example.
      ⚠️ `DeckEditor`'s dirty snapshot sorts by display name, so a language switch with the editor open would mark it dirty. Unreachable today (the settings open from the start screen and the duel only), but a full EN UI that adds a switch inside the editor must sort the snapshot by card id first.
      → `ui/src` (every component with a Vietnamese literal, `describeEvent`, `rulesLines`, `HowToPlayDialog`), `internal/cards/keywords.go` (`explain_en`).

- [ ] `EFX-074` **A decision's options and title are Vietnamese text a Lua script wrote, so they cannot follow the language setting.**
      Raised 2026-11-30 out of `WEB-025`. `choice_options` returns `{id, label}` with a Vietnamese `label` (and `DecisionDialog` titles are Vietnamese strings), so the cards are bilingual but the picks are not. **Needs an owner decision on the Lua API:** scripts return only ids (plus the card id or slot an option names) and the client builds the label in the player's language; labels in `ValidateOptions` (1-60 chars) and the agent's `legal` text would be derived from the same ids. Related: `WEB-024` (an option that names a card).
      → `internal/engine` (`ChoiceOption`, `ValidateOptions`), `internal/effects` (option tables, every shipped script), `ui/src/components/duel/DecisionDialog.tsx`.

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
