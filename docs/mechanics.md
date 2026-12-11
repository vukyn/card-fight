# Game mechanics reference

The engine's rules, one section per mechanic, as built. Item codes (`EFX-061`) point to `TODO.md` and the full record in
`docs/decisions.md`; the Lua calls named here are in `docs/lua-api.md`; UI, card data rules and keyboard in
`docs/ui-keys.md`.

- **Rules text for players** lives in `docs/HowToPlay.md` and `HowToPlayDialog`: a rule change edits both.
- The UI never evaluates rules: it offers only `legal` actions and reads views and events.

## Effect keywords

`EFX-003`, `EFX-017`.

- A card's `effects.list` is `[{trigger, text}, ...]`: any number of effects, each trigger at most once. `effects.script` is required. The old `effect:` key is rejected at load.
- `trigger` is a keyword id. `text` is the body only (no "Khi bị phá:" prefix). The UI shows one " · "-separated part per effect.
- Keyword definitions live in Go, `internal/cards/keywords.go`: `id`, `label`, `label_en`, theme `color` token, `explain`, `explain_en`, a `live` flag. `label` / `explain` are for the UI; `LabelEN` / `ExplainEN` are what the agent prompt reads (`AGT-016`).
- All thirty keywords are live:
  - `destroyed` = "Bị phá", `graveyard` = "Xuống mộ", `presence` = "Hiện diện", `sacrifice` = "Hiến tế", `blood` = "Trả máu", `self_destruct` = "Tự huỷ", `taunt` = "Khiêu khích", `flying` = "Bay" (card-data rule), `kill` = "Tiêu diệt".
  - `turn_start` = "Đầu lượt" (`EFX-050`), `turn_end` = "Cuối lượt" (`EFX-011`), `per_turn` = "Mỗi lượt", `from_graveyard` = "Dưới mộ", `on_field` = "Trên sân".
  - `special_summon` = "Triệu hồi ĐB" (`EFX-009`), `normal_summon` = "Triệu hồi thường" (`EFX-043`), `attack` = "Khi tấn công" (`EFX-019`).
  - `undying` = "Bất tử" (`EFX-012`) and `recall` = "Thu hồi" (`EFX-014`): card-data rules like `taunt`, never a `trigger`.
  - `heal` = "Khi hồi máu" (`EFX-045`): a trigger on monsters only.
  - `equip_destroyed` = "Khi quái được gắn bị phá" (`EFX-048`): equip trigger, when its monster is destroyed. `equip_attached` = "Khi gắn" (`EFX-061`).
  - `cast` = "Kích hoạt" (`RUL-011`): trigger of a spell. `attacked` = "Khi bị tấn công" (`RUL-012`): trigger of a trap.
  - `opp_effect` = "Khi đối thủ kích hoạt hiệu ứng" (`RUL-018`): trap that answers a chain link. `opp_draw_effect` = "Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài" (`EFX-086`): trap that answers only a link whose line draws or searches (`draws: true`). `ally_battle_destroyed` = "Khi quái của bạn bị phá trong chiến đấu" (`EFX-064`): trap that answers an own monster's battle destroy. `opp_third_summon` = "Khi đối thủ Triệu hồi lá thứ 3" (`EFX-078`): trap that answers the third-summon window.
  - `summoned` = "Khi được Triệu hồi thường" (`EFX-039`): a monster's own Triệu hồi thường.
  - Also live: `opp_turn_start` (`EFX-071`), `leave` (`RUL-021`).
- `self_destruct` also carries `conditions` (`[{id,label,label_en}]`: sau khi đánh, cuối lượt của mình, cuối lượt đối phương, khi hết bài trên tay, khi bị nhắm đến), served by `GET /api/keywords` and listed by the rules guide.
- `GET /api/keywords` returns the live list `[{id,label,label_en,color,explain,explain_en,in_text?}]`. The UI fetches it once per page and passes it down (`EffectText`, the log's `effectLine`, the rules guide's "Từ khoá" tab). The agent prompt is built from the same list.
- Add a keyword in `keywords.go` AND its EN twin (`label_en`, `explain_en`, each condition's `label_en`) in `data/cards/GLOSSARY.md`; `internal/cards/english_test.go` fails without them. Never add one in the UI.
- `GET /api/cards` and the views carry `effects: [{trigger, text}]` (no top-level `trigger`/`text`).

## In-text terms

`EFX-009`.

- A keyword with `InText` (`in_text: true` in JSON) is not a trigger but a term used inside an effect body. `EffectText` colours every exact (case-sensitive) occurrence of its label, with the same tooltip (`effectTerms` in `ui/src/utils`). Three today:
  - `normal_summon` "Triệu hồi thường" (`EFX-043`): a summon from the hand with the turn's summon, paying its cost. The `summon` event of `summon:*` carries `Event.Normal` (`normal: true`); effect summons (`from` set for deck/grave) and tokens never do.
  - `special_summon` "Triệu hồi ĐB": names the `placeEffectUnit` rules (free slot only, no turn summon, no cost, may attack but not change stance that turn), stated once in its explain. Slime, Dragon Egg, Dark Elf, Wolf Pup and Stone Golem use it.
  - `recall` "Thu hồi" (`EFX-060`): a monster leaves the field to its owner's hand (random position) or, when the text says "về deck", into its owner's deck (shuffled). Not a destroy. Also card data (`recall: true`, Shadow Assassin, chip "Sau khi tấn công: Thu hồi").

## Settings and localization

`WEB-025`, `CRD-018`; see `docs/TECHNICAL_OVERVIEW.md`.

- `GET /api/counters` (session-gated) returns `[{id,label,label_en}]`. `GET /api/factions` carries `label_en`. `GET /api/cards` carries `loc` (raw bilingual templates) and `name_vi`.
- The UI localizes only at the page boundary (`ui/src/utils/localize.ts`, `ui/src/hooks/useLocale.ts`).
- `name_vi` and `loc` never enter `engine.Card`, any match view or MCP result. The agent reads and writes English only (`AGT-016`): card names and texts, option labels, counter and keyword labels, its `reason`s, panel text and lessons. Vietnamese stays for the human. The `[lá ẩn]` mark and the banter chat stay Vietnamese.
- Settings live in `localStorage` key `cardfight.settings` (client only, no server route), edited on the `#settings` start-screen page or the in-match dialog (`S`).

## Khiêu khích

`RUL-006`.

- Card YAML (cards only, never tokens): `taunt: true`; omitted in JSON when false.
- While the defender has a taunt monster on the field (either stance), only taunt monsters are legal attack targets (several: any of them). Direct attacks are unchanged.
- The UI reads `legal`, no targeting code. The chip comes right after the summon cost in the rules line.
- Cards: Goblin Warrior, Ancient Guardian (`EFX-013`, `EFX-027`).
- An equip can grant it (`EFX-047`, Knight's Shield no 34): the unit counts as a taunt monster; the unit view carries `taunt_granted`; the field detail chip reads `effectiveTaunt`; hand, catalog and deck builder keep the printed value.

## Bay

`RUL-013`.

- Card YAML (monster cards only; a token, spell or trap with it is a load error): `flying: true`; omitted in JSON when false. Engine rule, no script, not a trigger.
- In `attackActions`, an attack-stance unit with Bay gets `attack:<i>:direct` **in addition to** its monster targets (listed after them) when the defender has monsters and **no** effective taunt monster. An equip-granted taunt (`EFX-047`) caps it too; while a taunt monster stands, a Bay unit may only pick taunt monsters. An empty field is unchanged (direct only).
- The direct attack uses the normal direct-attack path: damage = effective ATK, Thu hồi as usual, Tiêu diệt never fires. A trap window opens as for any declared attack; Ancient Oath's gate needs a target, so it does not fire.
- Equip grant (`EFX-061`, equip data `flying: true`, Iron Horse MYT 32): `effectiveFlying(p, slot)` is true when the card prints Bay or an attached equip grants it. `attackActions`, the `AttackSide.Flying` a trap reads and the killer's Flying in a battle-destroy trap all use it. Unit views carry `flying_granted` only when the equip grants it and the card does not print it. The field detail chip reads `effectiveFlying` (`ui/src/utils/effectiveFlying.ts`); hand, catalog and deck builder keep the printed value. The grant goes with the equip.
- UI: the `Bay` chip after Khiêu khích in `flagLines`; it reads `legal`.
- Cards: Celestial Dragonkin (no 44, 3/3, Hiện diện Phe Rồng, `EFX-032`), Sun Wukong (MYT 38), Nezha (MYT 44).

## Attack lock and Binding Roots

`EFX-038` (the per-unit half of `EFX-046`).

- **The lock.** `Unit.AttackLockTurn` (never serialised) is the last turn the unit cannot attack. `lock_attack` sets it to `g.turn + 1`: a cast happens only in the caster's own turn, so this is the opponent's next turn. Active while `AttackLockTurn > 0 && g.turn <= AttackLockTurn` (0 = never locked, so nothing reads locked in turn 0; `EFX-052`). Needs no reset.
- **Attack listing.** `attackActions` skips a locked unit: no monster target, direct, Bay direct or `ExtraAttacks`. Stance changes and activations stay legal. Owner decision: a locked Dark Knight may still pay 3 HP for an extra attack it cannot use; the prompt warns the agent.
- **Lifetime.** The lock belongs to the `*Unit`: any leave drops it, a Bất tử save keeps it.
- **Event and views.** Public event `lock`: `player` = locked unit's owner, `card`, `slot`, `detail` `"attack"`. Views carry `attack_locked` (omitted when false) on view copies only, like `atk_aura`.
- **Effect targeting** never counts as "bị nhắm đến" (`self_destruct: targeted` stays attack-only).
- **Binding Roots** (`binding_roots`, no 47, rare instant, Phe Rừng): `can_cast` needs one unlocked opponent unit; a **public** pick, no skip, `slot:<n>` "<name> (ô n+1)" per unlocked opponent unit (tokens and defence stance included; Khiêu khích does not limit it); then `lock_attack`.
- **UI:** a "Bị trói" pill on the slot, detail note "Bị trói: …", log "<card> bị trói: không tấn công được lượt tới".

## Continuous spells and Forest Labyrinth

`RUL-015` (the side half of `EFX-046`); zone counters and hooks `EFX-062`; the heal curse `EFX-090`; the effect-damage bonus `EFX-089`; negation and the cast cost `EFX-080`; faction limits `EFX-085`.

- **Card data.** `type: spell`, `spell: continuous`, `continuous: { turns: 1-9, upkeep_hp?: 1-99, cast_hp?: 1-99, lock_opponent_attacks?: true, opp_heal_to_damage?: true, opp_effect_damage_bonus?: 1-9, negate_monsters?: true, faction_limit?: one_each | one_faction }` with at least one of the five lasting effects, plus `text:` as for an equip. A card with no effects (Forest Labyrinth, Bitter Fruit, Nightmare Room) has no script (owner rule: same rule with another number = data).
  - A continuous spell may carry `effects` (a script; triggers `turn_start`, `turn_end`, `per_turn`, `ally_destroyed` only, each at most once). Then `turns` may be omitted: it never expires. Without an effect `turns` is required.
  - `one_per_field: true`: a second cast is not legal while one with that id is in a zone of the owner (`Card.OnePerField`).
  - `counters_start: { <zone kind>: n }`: counters the zone gets at cast (`Card.CountersStart`).
  - `cast_hp` (`EFX-080`): the HP its caster pays to cast it. `cast:<h>` is listed only while the caster's HP is above it; it is paid right after the `cast` event and before the link (`cost` event, `detail` `"hp"`, `card`, `zone`), so a negated cast has still paid, as with a `cost` hook.
  - Load errors: missing `continuous`; out-of-range values; a `faction_limit` other than `one_each` / `one_faction`; no lasting effect (no lock, no heal curse, no effect-damage bonus, no negation, no faction limit, no effects; a key set to `false` counts as absent); effects with any other trigger; `one_per_field` / `counters_start` off a continuous spell; an unknown kind; `continuous:` on any other card.
  - Engine: `Card.Continuous` (`ContinuousStats`), `SpellContinuous`.
- **Cast.** `cast:<h>` in Main 1 / Main 2 while a Phép/Bẫy zone is free. Takes the lowest free zone as `SpellSlot{EquipTo: -1, TurnsLeft: turns}`. Event `cast`: `detail` `continuous`, `zone`. Views carry `turns_left` (omitted when 0).
- **Side lock.** `attacksLocked(p)` is true while the other side has a continuous spell with `lock_opponent_attacks` in a zone. `attackActions` then returns nothing (no monster, direct, Bay or extra attack). Stance changes, activations and `to_battle` stay legal. `SideView.attacks_locked` sits on the locked side in both views. A second source (`EFX-083`): an environment with `environment.lock: larger_side`, in **either** side's zone, locks the side holding strictly more units (`unitCount`: every non-empty slot, tokens and any stance; the engine has no face-down monsters); it binds the environment's owner too. Same effect on `attackActions` and `attacks_locked`; the continuous spell is named first by the UI (`sideLockName`). Read live: destroying the spell, or equal counts, lifts it at once.
- **Heal curse** (`EFX-090`, `opp_heal_to_damage`). `healCurse(p)` returns the first continuous spell of the other side with the flag in a zone, not `Pending`, not face-down; read live, so destroying it or its expiry lifts it at once. Every effect heal goes through `healSeat` (`Heal`, `HealOpponent`), which checks it after the cap:
  - The amount is what the heal would really gain: `min(n + heal_bonus, max_hp - hp)`, the healed seat's own `heal_bonus` included. At full HP that is 0: nothing happens, no event.
  - Otherwise the healed seat takes that amount through `damageFrom` with the spell as source: a `damage` event (`player` the damaged seat, `card` the spell), a damage ward stops it (`ward` event instead), 0 HP ends the game (`hp_zero`). The spell's owner is the dealer.
  - No HP is gained: no `heal` event, no Khi hồi máu trigger, and `Heal` / `HealOpponent` return 0 (so `ctx.heal` / `ctx.heal_opponent` too).
  - One conversion per heal however many copies stand. A player's own curse never touches their own heals. Borrowed Luck cast by the curse's owner costs the opponent 2.
- **Effect-damage bonus** (`EFX-089`, `opp_effect_damage_bonus: n`, `ContinuousStats.OppEffectDamageBonus`). `damageFrom` (`battle.go`) applies the base through `takeDamage`; when the base carried a source card (effect damage), removed HP and did not end the game, `effectDamageBonus(victim)` (`field_spells.go`) walks the **other** side's zones in order and, for each continuous spell with the key, resolved (not `Pending`), face up, deals n more through `takeDamage` with the spell as source. Read live, so destroying it or its expiry lifts it at once.
  - **Counts:** every effect damage the victim takes, whoever dealt it: `ctx.damage`, `ctx.lose_hp` (the opponent's own Molten Giant too), trap result damage (Backfire), Bitter Fruit's converted heal. **Not counted:** battle damage (`Game.damage` passes no source: direct attacks and battle excess), HP costs (`pay_hp`, summon HP costs, `cast_hp`, upkeep subtract `g.hp` directly and never reach `damageFrom`), a base a damage ward stopped (nothing taken, no extra).
  - **Each copy adds its own:** one `damage` event per spell (`player` the victim, `card` the spell, `amount` n), after the base event. Game over stops the rest. The extra goes through `takeDamage`, not `damageFrom`, so it never raises another extra (no loop with a Room on each side); a damage ward would stop it too (one never comes up between the base and the extra).
  - A player's own Room never raises damage they take. `damageFrom` returns the HP the victim lost in total, every extra included, so `ctx.damage` / `ctx.lose_hp` return it too (Lua API v68, owner decision 2026-12-08; 0 when a ward stopped the base).
- **Faction limits** (`EFX-085`, `faction_limit`, `faction_limit.go`). `standingFactionLimits()` lists the limit of every continuous spell resolved, face up, in **either** player's zone; several stack. A monster counts for the field it stands on, under `limitFaction` (its `faction`; `""` for a faction-less card or a token).
  - `one_each`: at most 1 monster of each faction per field; `""` is free. `one_faction`: one faction per field; `""` is a faction of its own.
  - **Summons.** `fieldRefuses` (the one check behind `fieldHoldsOnePer`) refuses a monster that would break a standing limit on the field it lands on, slots freed by its sacrifices excluded: Normal Summon, Special Summon, effect and trap summons, placements, tokens, `summon_opp` / `summon_free`. A refused summon is not in `legal`; an effect summon it forbids does nothing (skipped like a one-per-field copy). A control change (`RUL-021`) is not blocked.
  - **Purge.** When the cast resolves (`queuePurge`, after `startZoneCounters`; a negated cast purges nothing), the caster's side then the opponent's each get engine-built steps: a public decision `window: "purge"`, decider = that side, `card` = the spell, options `slot:<n>` (label `Ô n: <name>`, `card` = the monster's id) = that side's monsters breaking the limit (`purgeSlots`: `one_each` every monster of a faction with 2+, `one_faction` every monster while 2+ factions), no skip (the human timeout picks the first). The answer goes through `sacrificeToGraveyard` (Xuống mộ fires, no Bị phá, Bất tử and wards do not stop it, a token vanishes, a foreign unit goes to its owner's graveyard), then the side's next step is queued first; counts are re-read each step, and the steps stop once the side is within the limit or no spell with that limit stands. Purge steps open with `effects == nil` too (`openNextDecision` handles them before that drop).
- **Zone counters, hooks, activation.**
  - `SpellSlot.Counters` (by kind, `json:"-"`, in the view as `counters: [{kind,label,count}]` on the zone) and `SpellSlot.Activated`; both clear when the spell leaves. A zone `counter` event carries `zone` (a unit one carries `slot`).
  - Turn start: a zone `turn_start` runs after the monsters' Đầu lượt and after the environment turn starts (`EFX-071`), before Main 1.
  - Turn end: a zone `turn_end` runs after the monsters' Cuối lượt and before the upkeep tick.
  - `activate:zone:<n>` (type `activate`): owner's Main 1 / Main 2, no decision open, once per turn per zone (`SpellSlot.Activated`, reset at the owner's turn start), only with a `per_turn` effect and a passing `can_activate`. It is a chain link: a negated activation keeps the mark and any counter spent in `cost` (owner decision).
  - Hooks run through `engine.ZoneEffects` with no source unit; `ctx.zone` names the zone.
- **End-phase order.** `continuousUpkeep`, checkpoint, `envLockCheck`, `waterRecede`, `endPhase`. `envLockCheck` (`EFX-083`) runs once on entering End, after every Cuối lượt link resolved: when both sides hold the same number of units (0-0 included) every lock environment is destroyed, the current player's first (`destroy`, zone `env`, `detail` `"even"`). It is a rule check, not a chain link: no window, no effect event; stops at game over.
- **Upkeep and lifetime.** Each of the owner's End phases runs `continuousUpkeep` once, after `turnEnd()` and before `endPhase()`, in ascending zone order; stops at game over:
  1. If `hp > upkeep_hp`, pay it: `cost` event with `detail` `"upkeep"`, `card`, `zone` (a summon cost and `pay_hp` carry `detail` `"hp"`, `RUL-017`). Else destroy the spell (`destroy`, `detail` `"upkeep"`): no HP lost, no tick.
  2. Tick down. At 0 the spell goes to the graveyard (`destroy`, `detail` `"expired"`).
  - A spell with no `turns` never expires and does not tick.
  - Example: cast in turn T with 3 turns, it pays at the End of T, T+2, T+4 and locks T+1 and T+3.
  - `destroySpellZoneDetail` is `destroySpellZone` with that detail, so Gust and Goblin Village remove it through the one path.
- **Forest Labyrinth** (`forest_labyrinth`, no 50, epic, Phe Rừng): `continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true }`; limited to 1 copy in `data/limits.yaml`.
- **Bitter Fruit** (`bitter_fruit`, MYT 101, rare, faction-less, `EFX-090`): `continuous: { turns: 5, opp_heal_to_damage: true }`, no upkeep, no script. The log reads the converted heal as the existing effect-damage line ("… gây N sát thương (Trái Đắng)").
- **Nightmare Room** (`nightmare_room`, MYT 113, epic, faction-less, `EFX-089`): `continuous: { turns: 5, opp_effect_damage_bonus: 1 }`, no upkeep, no script. The extra reads as the existing effect-damage line ("… gây 1 sát thương (Phòng Ác Mộng)").
- **Silencing Seal** (`silencing_seal`, MYT 103, epic, faction-less, `EFX-080`): `continuous: { turns: 3, cast_hp: 4, negate_monsters: true }`, no script; see **Negated monsters**.
- **Law of One** (`law_of_one`, BAS 73, epic, faction-less, `EFX-085`): `continuous: { turns: 5, faction_limit: one_each }`, no script. **Single Banner** (`single_banner`, BAS 74, rare, faction-less): `continuous: { turns: 5, faction_limit: one_faction }`, no script. See **Faction limits**.
- **UI.** Kind "Liên tục" (`SPELL_KIND_LABEL.continuous`, `typeName` "Lá Phép Liên tục", hourglass emblem); a "N lượt" countdown on the strip and detail note "Liên tục · còn N lượt" (`continuousNote`, `WEB-020`); every unit of a locked side shows "Bị trói: không tấn công được khi <tên lá> còn trên sân" (`sideLockName`, `ui/src/utils/spell.ts`, fallback "lá Liên tục"). The purge step's `DecisionDialog` title is "Đưa quái vào mộ (<spell>)". Logs: a `cost` with a card appends "(<card>)"; `expired` reads "<card> hết hạn"; `upkeep` reads "<card> bị phá: không đủ HP trả phí duy trì".


## Negated monsters

`EFX-080`; Lua API v63; record in `docs/decisions.md` under `EFX-080`.

- **What it means.** A negated monster has its effects **and** its keywords off while it stands on a field (owner decisions 2026-12-05 and 2026-12-07). One predicate, `Game.negated(p, slot)` (`internal/engine/negate.go`; `unitNegated` for a unit known by pointer, `sideNegated` for a whole field), read live; every reader of a field monster's effects or keywords asks it:
  - **Trên sân off** (`fieldBonus` returns nothing): no `self` / `self_def` for itself, no `others` / `grants` for anyone else. A unit keeps auras from monsters that are not negated (under both sources a whole field is negated, so in practice none).
  - **Triggers not raised:** Khi tấn công (`raiseAttack`), its own Tiêu diệt (`kill`; an equip's Tiêu diệt still fires), Đầu lượt, Đầu lượt của người điều khiển, Cuối lượt, Khi hồi máu, Khi được Triệu hồi thường. Its `per_turn` is not listed in `LegalActions`.
  - **Keywords off:** Khiêu khích (`effectiveTaunt`), Bay (`effectiveFlying`), Bất tử (`effectiveUndying`: the printed part is 0), Thu hồi after attack, every Tự huỷ condition (`hasSD`), `attack_needs` (a negated unit has no condition, so it may attack), `water_immune`, `exposes_sets` (Mị Châu), `deflect` (Chú Cuội), a token's `hatch` (no egg counter while negated).
  - **Stays:** printed ATK/DEF; what it gained on the field (`atk_bonus` / `def_bonus`, timed mods, counters, Bất tử saves used); environments; a Khắc nhập material's printed stats; **everything its equips grant** (ATK, DEF, Bất tử, Khiêu khích, Bay, water immunity, effect immunity: those come from the equip, not the monster). Summon rules of the card being placed (`tag_limit`, `one_per_field`, `summon_free`, sacrifice weights, Hiện diện) and ownership (`foreign`) are not effects of a field monster and stay.
  - **Leave effects still run** (owner, 2026-12-07): a negated monster that is destroyed, sacrificed or returned fires its Bị phá, Xuống mộ and Rời sân as usual (negation covers it only on the field); a Dưới mộ activation works from the graveyard later.
- **Silencing Seal** (continuous data `negate_monsters`): while a resolved, face-up continuous spell with it stands in **either** player's zone, every monster on **both** fields is negated. A `Pending` cast negates nothing; destroying it or its expiry lifts it at once.
- **Royal Edict** (`ctx.negate_opponent_monsters()`, on_cast only): sets a side flag on the caster's opponent until the end of the turn (`Game.edict`, active while `turn <= until`, no reset, like the wards). Every monster on that field is negated, **including monsters that arrive after the cast** (owner, 2026-12-07); the field decides, so a unit the caster owns standing there is negated too. The drawback: that side takes **no battle damage** this turn (owner, 2026-12-07: battle only). `Game.damage` (the battle-damage path: direct attacks and battle excess) prevents a positive amount and emits `ward` {player = victim, amount, `detail` `"battle"`, card = the spell}. Effect damage (`ctx.damage`) still hits, and the caster's own battle damage applies.
- **Events and views.** Public event `negate_monsters` {player = caster, card = Royal Edict}. Unit views carry `negated: true` (omitted when false) on view copies; a negated unit's `undying_bonus`, `taunt_granted`, `flying_granted` and `water_immune_granted` count what its equips give, so the UI's sum reads right. `SideView.no_battle_damage` sits on the covered side in both views.
- **Cards.** Royal Edict / Chiếu Chỉ (`royal_edict`, MYT 102, epic instant, faction-less; `can_cast` needs an opponent monster). Silencing Seal / Ấn Phong Ấn (`silencing_seal`, MYT 103, epic continuous, faction-less, 4 HP, 3 turns, card data only).
- **UI.** A "Bị vô hiệu" pill on the slot (`counter.negated`), the slot's hidden text and a detail note; the field detail hides printed keyword chips of a negated unit (equip-granted ones stay); a "Không nhận sát thương chiến đấu" pill on the covered side's strip; log lines for `negate_monsters` and the battle ward. Rules text in `docs/HowToPlay.md` + `HowToPlayDialog`.

`EFX-069` (Lua API v56; hook details in `docs/lua-api.md`).

- **Trigger** `ally_destroyed` = "Khi quái của bạn bị phá": a continuous spell's effect, run each time a unit on its
  owner's field is destroyed (battle, effect, Tự huỷ). The **field** decides (owner decision): a foreign unit standing on
  your field counts for you, not for its owner. Hiến tế, Thu hồi, Mực nước recalls, Bất tử saves and wards never count.
  Tokens count with no faction; a merged unit counts once.
- **Order**: after the destroyed card's Bị phá / Xuống mộ (and its material's), as a trigger link of its own.
- **Retire**: `ctx.retire()` (in `on_ally_destroyed`, and since v73 `EFX-094` in a zone's `on_turn_start`) sends the spell to the graveyard with the event `retire`, not a destroy (owner decision):
  no `destroy` event, nothing that answers a destroy. UI log "<lá> của <ai> vào mộ"; the card flies from its zone to the
  graveyard.
- **Counter** `tribulation` = "Nạn" / Tribulation (zone kind, max 9).
- **Eighty-One Tribulations** / 81 Kiếp Nạn (`eighty_one_tribulations`, MYT 69, epic continuous spell, Phe Tây Du, never
  expires; reworked `CRD-039`): +1 Nạn at its owner's Đầu lượt and +1 for each own Tây Du monster destroyed; at 3 and at 6
  its owner draws 1, at 9 draws 2, then it retires.
## Bất tử and Thu hồi

`EFX-012`, `EFX-014`.

- Engine rules set in card data like Khiêu khích, no script. Owner rule: same rule with another number = data; a per-card extra = an optional Lua hook at the engine-owned moment, added only when a card needs it.
- Card YAML (cards only): `undying: N` (1-9), `recall: true`; omitted in JSON when 0/false.
- **Bất tử.**
  - `resolveAttack` routes every battle destroy through `battleDestroy`. While `Unit.UndyingUsed` is below the effective Bất tử (`Card.Undying` + Bất tử granted by its equips, capped at 9; `EFX-041`), the unit stays: `UndyingUsed++`, event `protect` (player = owner, card, slot), no `destroy` / Bị phá / Xuống mộ.
  - HP damage still applies, except when the saved defender is in Defense (`RUL-026`).
  - Once that battle's damage ended the game, Bất tử no longer saves: the unit is destroyed, no `protect`.
  - The attacker's Tiêu diệt does not fire on a saved defender.
  - Only battle is stopped: never self-destruct, sacrifice or effect destroys.
  - `undying_used` resets for **both** seats' units at every turn start (`drawPhase`).
- **Thu hồi.** Both the after-attack rule and Thu hồi by effect (`EFX-060`) go through `Game.recall(p, slot, to)` and `leaveField`: not a destroy, equips detach, a token vanishes, a deck return shuffles. Bonuses and counters are lost.
  - `recallAfterAttack` (Shadow Assassin) runs last in `resolveAttack`: battle, defender's effects, Tiêu diệt, `after_attack`, Thu hồi. Runs for a direct attack or a resolved battle; never in the `targeted` branch, never after game over, only if the same `*Unit` is in its slot.
  - The card goes to a random hand position, `g.rng.IntN(len(hand)+1)`, one draw per return (`EFX-021`). The hand may pass 5; the End-phase discard handles it.
  - Event `return` (public: the card was on the field) carries `hand_idx` (the insert index). `ViewEvents` keeps it only in the owner's view; `log.jsonl` keeps it.
  - The extra `g.rng` draw means an old log stops replaying from its first return (no replay feature yet, `RPL-001`).
- **A step the opponent decides** (`EFX-081`): `ctx.offer{ decider = "opponent" }` opens a public decision whose
  `decider` is the other seat and `by_opponent` is true; the card's hooks run for its owner. Scales of Fate (MYT 112,
  instant, only while the opponent has more monsters): the opponent picks one of their own monsters per step (no
  skip; the human's 45 s timeout picks the first) to Thu hồi về deck, counts re-read each step, until they have no
  more than the caster. The decision dialog says "Lá của Claude: bạn chọn." (`data-by-opponent`).
- **UI.** Chips `Bất tử (N)` / `Thu hồi` after Khiêu khích (`flagLines`); a shield on a slot while a save remains, flashed on `protect`, broken on the last save; `return` flies the card to its `hand_idx` (`handArrivals`: draw = end, return = insert at `hand_idx`, earlier arrivals in the same step shift, a missing `hand_idx` counts as the end; `WEB-017`).
- **Cards.** Phoenix Warrior: Hiến tế 2 + `undying: 2` (`EFX-029`). Ancient Guardian: Hiến tế 1 + `taunt: true` + `undying: 1` (`EFX-027`). Shadow Assassin: `recall: true`.

## Mực nước

`RUL-020`.

- One integer 0..`engine.MaxWater` (5), shared by both players, public, starts at 0 (`Game.water`). Views carry top-level `water_level` (`omitempty`; the UI reads missing as 0); the agent's `get_state` carries it too.
- Effects change it through `raiseWater` / `lowerWater` (`internal/engine/water.go`). They emit `water` {player = effect's owner, card = source, amount = new level, detail `raise` / `lower`}. A change that clamps to the same level does nothing and emits nothing.
- **Rule.** After every real rise (any source), `waterRecalls` sends every monster on **both** fields with effective DEF below the new level home through `Game.recall(p, slot, RecallHand)` (random hand position, a token vanishes, equips detach).
  - A rise of 2 checks once, at the final level.
  - Current player's side first, then the opponent's, each in slot order. A unit that already left is skipped. Stops at game over.
  - `water_immune: true` (monster YAML; load error on a spell, trap or token): never recalled by it (Thủy Tinh).
  - Lowering moves nothing.
- **The water recedes** (owner decision): at the End phase, after the continuous upkeep, of a turn with no raise call (a clamped raise counts as a call; `Game.waterRaised`, reset at the turn pass), `waterRecede` drops the level by 1 and emits `water` detail `recede` with no card. It moves nothing.
- **Effective DEF** (`Game.effectiveDEF`) is the one number battle uses: printed DEF + `def_bonus` + active timed mods + the unit's own on_field `self_def` (`defAura`; Sơn Tinh's DEF = the level) + every matching environment's `def` (`EFX-066`) + its attached equips' DEF (`EFX-061`), capped at `MaxDEF`, either stance. The view's `def_aura` carries the mods and the Trên sân part.
- UI: `Mực nước N/5` pill in the table's hint row; logs "nâng Mực nước lên N (<lá>)" / "hạ Mực nước xuống N (<lá>)". Agent prompt: the **Water Level** bullet.
- Cards: `thuy_tinh` (MYT 18), `son_tinh` (19; the id Rising Mountain checks), `tsunami` (20), `van_lang` (21), `lac_hau` (22).

## Khắc nhập

`RUL-022`.

- A slot may hold two cards. `Unit.Material` (`material` in views, public) is the second card of a merge. The top keeps its card, effects, stance, counters, bonuses, Bất tử, equips and attack state.
- The material adds its **printed** ATK and DEF, folded into `atkAura` / `defAura` (battle, views and the Mực nước check read one number; view `atk_aura` / `def_aura` carry its part). Its effects and keywords are **off**: Khiêu khích, Bay, water immunity and the like come only from the top.
- At most 2 cards per slot: a merged unit is never top or material of another merge.
- The material enters without a destroy: its equips detach as on any leave, its counters, bonuses and mods are lost, no Bị phá / Xuống mộ. Public event `merge` {card = top, slot, target = material, target_slot = its old slot}.
- **Both cards leave together** through the one leave paths:
  - `destroy`: a `destroy` event with `detail` `material`, then the top's Bị phá, the top's Xuống mộ, the material's Xuống mộ.
  - `recall` / `returnToHand`: one `return` per card, one shuffle for a deck.
  - `sacrificeUnitWithMaterial` / `sacrificeToGraveyard` and the summon cost: one Hiến tế at the top's weight; both go to the graveyard.
  - A token or created material vanishes.
- A Bất tử save keeps the material.
- **Hundred-Knot Bamboo** (`hundred_knot_bamboo`, MYT 23, epic instant, Phe Lạc Hồng): `can_cast` needs two unmerged own units; public steps `top` then `material:<top slot>`, no skip; then `ctx.merge`.
- UI: a second card edge behind the top, a "Khắc nhập" pill, detail note "Nguyên liệu: <card> (ATK a / DEF d)", log "<who> khắc nhập <material> vào <top>".

## Ownership and control

`RUL-021`.

- A unit may stand on one player's field (its **controller**) while the other player **owns** it. `Unit.Foreign` (`foreign` in views, public) is true exactly then; the owner is the other seat.
- Two ways make one: a card with `summon_to: opponent` (Trọng Thủy, MYT 27), and a `summon_opp` (`RUL-031`, below).
- The controller treats it as their own monster: attacks once summoning sickness allows, changes stance, pays it as a Hiến tế cost; that field's auras and equips apply; it counts for that field's faction counts. The owner's effects read it as an enemy unit.
- **Every leave goes home to the owner** through `Game.homeOf`: `destroy` (battle, effect, Tự huỷ), `sacrificeToGraveyard` and the summon cost, `returnToHand` and `recall` (`recallForeign`: owner's hand at a random position, or owner's deck, shuffled; the `return` event's `player` is the owner, so `hand_idx` reaches only them), Mực nước recalls. Bị phá / Xuống mộ links belong to the owner.
- Collection and decks are never touched. A token or created card keeps its own rule.
- `leaveField` raises Rời sân (`raiseLeave`) for the owner, who draws through the normal path (from an empty deck that draw loses, `RUL-032`).
- A foreign unit cannot be merged (top or material).
- **Summon.** `summonActions` lists `summon:<h>:<slot>:<stance>` over the opponent's free slots only: no legal summon with a full field, never the own field, nothing sacrificed. The `summon` event's `player` is the controller, with `foreign: true`. The controller answers `opp_summon` traps (`pendingSummon.field`).
- **Steal.** At the owner's turn start, after the draw, `take_random_opp_hand` takes a random card of the controller's hand. The `steal` event (`player` = owner, `card` = taken card, `target` = source unit's card, `hand_idx` owner-only) shows the card to **both** seats (owner decision).
- UI: "Của đối thủ" / "Của bạn" pill and detail note; logs "<ai> lấy <lá> từ tay <ai> (<nguồn>)" and "<ai> summon <lá> lên sân …". Agent prompt: the **Ownership and control** bullet.
- **Summon onto the opponent's field by sacrificing theirs** (`RUL-031`, Kaiju role). Card data `summon_opp: {sacrifice: N}` (1..`engine.MaxSummonOppSacrifice` = 3; not with `summon_to`, `summon_by_tag` or `no_special_summon`; monsters only).
  - `summonOppActions` lists, in the Main phases of the card's owner, `summon_opp:<hand>:<slot>:<stance>:<sacrificed slots>` (type `summon_opp`, `sacrifice` = the opponent's slots): every set of exactly N occupied opponent slots (any unit, Bất tử, foreign and token included, each counts 1, no weight), every slot free after them, both stances (the summoner picks).
  - It is a Special Summon: it does **not** read or set the turn's summon (owner, 2026-12-06), pays no other cost, opens **no** `opp_summon` window; its controller first acts with it on their own next turn.
  - `summonOpp` sacrifices the units first (no destroy, so Bất tử does not save them; each goes to its owner's graveyard through `homeOf`, a token vanishes, merge material follows), places the card with `Foreign: true`, emits `summon` (`player` = controller, `foreign: true`, no `normal`), then raises each sacrificed card's Xuống mộ (owner, 2026-12-06). A sacrificed foreign unit of the summoner goes home and its On Leave draw runs.
  - `special_only` (card data, monsters only): never in `summonActions`, so never Normal Summoned (Molten Giant).
  - UI: the hand menu gets one "Triệu hồi lên sân đối thủ" entry; the sacrifice step and the slot step walk the opponent's row (`oppField`), then the stance pick. Agent prompt: the RUL-031 bullet. Faction docs and the rules panel print "Chỉ Triệu hồi ĐB" and the summon line.
- **The Cự Thú group** (`EFX-076`, Kaiju role). Tag `kaiju` (Cự Thú). `tag_limit: kaiju` (the card must carry the tag): a field that holds a unit with that tag refuses the card, every placement (Normal Summon, every Special Summon, trap summons, `summon_opp`, `summon_free`; `fieldRefuses`, the same check as `one_per_field`). A foreign unit counts for its controller's field. A `summon_opp` checks the field after its sacrifices (sacrificing their Cự Thú lets yours land; builder's call 2026-12-06).
  - `summon_free: {opp_tag: kaiju}`: while the opponent's field holds a unit with that tag, `summonFreeActions` lists `summon_free:<hand>:<slot>:<stance>` (type `summon_free`) over the owner's own free slots, both stances, Main phases. Same rules as `summon_opp` (owner, 2026-12-06): no use or need of the turn's summon, no cost, the summoner picks the stance, no `opp_summon` window, a `summon` event without `normal`; the card's own limits (`tag_limit`, `one_per_field`, `specialSummonRefusal`) still hold.
  - UI: a "Triệu hồi ĐB miễn phí" hand-menu entry, slot step on your row, then the stance pick (cursor `via: "summon_free"`). Card: River Serpent (MYT 97).
- **Đầu lượt của người điều khiển** (`EFX-077`): the monster trigger `controller_turn_start` fires at the turn start of the player whose field holds the unit, whoever owns it, and `ctx.lose_hp(n)` makes that controller lose n HP (`docs/lua-api.md`). Card: Molten Giant (BAS 71), `special_only`, `summon_opp: {sacrifice: 2}`: it burns its controller 2 HP each of their turns.

## Phe (factions)

`CRD-005`.

- Ids and labels live in Go, `engine.Factions`: `dragon` Rồng, `goblin` Goblin, `forest` Rừng, `knight` Hiệp sĩ, `lac_hong` Lạc Hồng (`CRD-015`), `tay_du` Tây Du (`CRD-016`), `fairy_tale` Cổ Tích (`EFX-070`).
- Card YAML (cards only): `faction: <id>`, a single value; omitted in JSON when none. A card may have none: no `Phe:` line, no label, no filter option (owner decision: no "Đánh thuê" concept). Tokens never have one. An unknown id is a load error naming the card.
- **Tags** (`EFX-058`): a card may carry `tags`, ids from `engine.Tags` (today `offering` = Lễ vật / Offering, `kaiju` = Cự Thú / Kaiju, `oath` = Lời thề / Oath), served by `GET /api/tags`. `CardDetail` prints a "Nhóm:" line, never a raw id. Hung King XVIII and Hung King's Offering search by it.
- `cards.LiveFactions()` adds the theme token, served by `GET /api/factions` (`internal/server/factions.go`, session-gated). `GET /api/cards`, the views and MCP results carry `faction`.
- Effects read it through a `faction` key in Hiện diện, `sacrifice_match`, `count_own_field` and `hand_cards` (exactly one of name/contains/faction). `engine.Presence.Matches` is the one matcher.
- UI: a `Phe` filter in catalog and deck builder; a `Phe:` line (`FactionLine`) in every card detail panel, **never on the card face** (owner decision).
- The agent prompt lists the factions from `engine.Factions`.
- Series display name "Thế giới Huyền ảo" (code `BAS`). Goblin King and Queen use factions; pool membership is in `data/cards/basic.yaml`.

## Hiện diện

`RUL-007`.

- Card YAML (cards only): `cost: { presence: { name: "<text>" } }`, `{ contains: "<text>" }` or `{ faction: "<id>" }`. Exactly one; text 1-40 chars trimmed; `faction` an id from `engine.Factions`. A `cost:` needs sacrifice, hp or presence.
- A summon is legal only while a matching monster is on the summoner's own field (monsters and tokens, either stance). Match is case-sensitive on `Card.Name`: `name` = equality, `contains` = substring; `faction` = same faction, tokens never match.
- Nothing is paid, no event fires.
- With Hiến tế, a sacrifice set is legal only if at least one matching monster stays outside it.
- Shown as the first cost part: `Hiện diện ("Goblin Queen")` / `Hiện diện (tên có "Goblin")` / `Hiện diện (Phe Goblin)`.
- Goblin King needs "Goblin Queen". The UI and MCP never evaluate it (they read `legal`).

## Activated effects

`EFX-005`; environments `EFX-044`.

- A card whose effects list `per_turn` (a field monster) or `from_graveyard` (a card in its owner's graveyard) runs `on_activate` only when its owner picks `activate:field:<slot>` or `activate:grave:<idx>` (type `activate`; `grave_idx` indexes that player's `discard`, oldest first).
- Legal only in the owner's own Main 1 / Main 2 with no decision open or queued. Tokens never activate. No summon used, nothing paid.
- **Once per turn:** `Unit.Activated` (`activated` in views, omitted when false) for a field monster; a per-player graveyard set (`graveUsed`, by index) for the graveyard. Both reset at the owner's turn start.
- A graveyard card stays there unless its effect moves it (`ctx.summon_self`, Dark Elf).
- Events: `activate` (`slot` for a field monster, `detail` `grave:<idx>` for a graveyard card), then `effect` (`detail` = trigger).
- `add_atk` only when `ctx.trigger` is `per_turn`. `offer` is allowed in `on_activate`.
- Optional `can_activate` gates `activate:field`: listed only while it returns true (`ActivationGate`). An activation may sacrifice its own unit (`ctx.sacrifice_self()`).
- Cards: Goblin Queen (`Mỗi lượt`, `EFX-008`); Dragon Whelp (`EFX-011`) and Squire (`EFX-016`) use the gate and self-sacrifice.
- **Environments:** `activate:env` is the third form, for your own environment with a `per_turn` effect.
- UI: field menu "Kích hoạt" for `activate:field`; the graveyard viewer (`G` or a click on a pile) lights a card whose `activate:grave:<idx>` is in `legal`, the opponent's is read-only; your own activatable environment is a cursor stop (even as the only legal action) with menu "Kích hoạt" (`isEnvActivation`), dimmed while `env_activated`; its log line is the field one.

## Counters and Cuối lượt

`EFX-011`, `EFX-016`; zone kinds `EFX-062`.

- A unit carries up to 2 counters per kind: Trưởng thành, Thiện, Ác. The max is per kind (`engine.CounterMax(kind)`).
- Two **zone** kinds live only on a continuous spell's zone (`CounterKind.Zone`): `bolt` "Lẫy" / Bolt (max 5), `elixir` "Kim Đan" / Elixir (max 3).
- Unit kinds go only on units, zone kinds only on zones; a mismatch is a script error.
- UI: counter pills on the board and in the detail; a log line for the `counter` event; a "Counter và Cuối lượt" rules section.
- Dragon Whelp: Tiêu diệt +1 Trưởng thành; at 2, `Mỗi lượt` sacrifices it and summons Legendary Dragon from hand or deck.
- Squire: Cuối lượt +1 Thiện if it did not attack; Tiêu diệt +1 Ác. At 2 of either, `Mỗi lượt` sacrifices it and summons Elite Swordsman (Thiện) or Dark Knight (Ác).

## Elite Swordsman and Dark Knight

`EFX-018`, `EFX-019`.

- Elite Swordsman: Trên sân +1 ATK to the owner's other monsters (tokens included). Bị phá summons a Squire from hand, grave or deck (private source step, as Dragon Egg).
- Dark Knight (7/4): Khi tấn công, the attacked monster fights at -1 ATK / -1 DEF (that battle only, floor 0). Mỗi lượt, pay 3 HP (needs HP > 3) for one more attack (`Unit.ExtraAttacks`; UI pill `+N lượt đánh`).

## Elf Archer and Dark Elf

`EFX-022`, `EFX-023`.

- Elf Archer: Khi tấn công, the attacked monster fights at -3 DEF (that battle only, floor 0): an `on_attack` returning `{ target_def = -3 }`. Matters only against a defense-stance monster. A win over a defense-stance monster destroys it but deals **no** HP damage to its owner (`RUL-026`; only a higher DEF still costs the attacker `DEF − ATK`), so the −DEF only helps kill.
- Dark Elf: Dưới mộ, pay 3 HP (needs HP > 3) and Triệu hồi ĐB itself in defense through `ctx.summon_self`. One free slot summons at once; several open the engine's public slot step (`WEB-023`).
- Activating with a full field or HP <= 3 is legal and wastes the once-per-turn mark.
- ⚠️ Both spams are owner-approved, do not "fix" them: several copies each activating once; revive, use as Hiến tế, revive again.

## Forest Guardian and Treant

`EFX-025`, `EFX-026`.

- Both are `per_turn`, sacrifice to heal, and are gated at full HP: `can_activate` needs `owner_hp() < max_hp()` (owner decision), so activating never wastes the once-per-turn use.
- Forest Guardian: public decision `heal` / `skip`; `heal` = `sacrifice_self` then `heal(4)`, partial at the cap.
- Treant: also needs another own unit. Public decision `slot:<n>` ("<name> (DEF <def>)") per other own unit, plus `skip`. `ctx.sacrifice(slot)` then `heal(def)` when the printed DEF is at least 1.
- A token can be sacrificed (it vanishes), and so can a Bất tử monster. The sacrificed card's Xuống mộ fires before the heal.

## Equip trigger and Seed of Life

`EFX-048`, widened by `EFX-061` and `CRD-022`.

- **Equip Tiêu diệt and the wedding gifts' own effects** (`CRD-022`, Lua API v57). An equip may also list `kill`: `equipKills` (`internal/engine/battle.go`) raises it for the equip's owner, after the killer's own Tiêu diệt, whenever the monster it is attached to destroys a monster in battle and survives (never a tie, a direct attack or a Bất tử save); it resolves only while the killer and the equip are both still in place. Equip data `water_immune: true` (`EquipStats.WaterImmune`, read by `effectiveWaterImmune`, unit view `water_immune_granted`) keeps a rising Mực nước from recalling the unit. `ctx.grant_extra_attack()` in `on_attached` gives the equipped unit one more attack. The gifts: **Nine-Tusk Elephant** `water_immune`; **Nine-Spur Rooster** `immune_effect_destroy` + Tiêu diệt draw 1 (`nine_spur_rooster.lua`); **Nine-Mane Horse** one more attack on attach (`nine_mane_horse.lua`); all keep +2 ATK / +2 DEF and the Mị Nương clause. UI: `equipGrantLine` prints an effect equip's stats and protections, which its hidden `text` named; the detail note "Không bị Mực nước Thu hồi (trang bị)". Guards: `internal/engine/wedding_gift_grants_test.go`, `internal/cards/gift_grants_test.go`, `TestWeddingCardsData`, `TestNineManeHorseGrantsExtraAttack`, `TestNineSpurRoosterDrawsOnKill` (`internal/effects`), `TestPromptEquipAttach`, the vitest `equipGrantLine` cases.

- **Card data.** An equip may carry `effects` with one effect per trigger, `equip_attached` (Khi gắn: once its cast resolved onto the monster) and/or `equip_destroyed`, plus one script.
  - With an effect it may grant no stat. Without one it needs `atk`, `def`, `undying`, `taunt: true`, `flying: true` or `immune_effect_destroy: true`.
  - `equip_attached` / `equip_destroyed` on any other card is a load error, and so is any other trigger on an equip.
  - The Nine-* gifts list `equip_attached` only (see the Lua API for `ctx.equipped()` and the gift step).
  - `text:` stays required. The UI draws the effect body (`hasEffectBody`); since that hides the text's faction limit, `equipLimitLine` (`ui/src/utils/rulesLines.ts`) prints "Chỉ gắn cho quái Phe X." from `equip.faction` before the effect. `GET /api/cards` serves the equip's `equip` data for that; the catalog's `cardOf` keeps it.
- **Engine.** `leaveField(p, slot, announce, onEquip)` detaches every attached equip (`EquipTo = -1`) before the first hook runs (`EFX-053`), so a unit a hook places into the emptied slot never wears a later equip. `onEquip`, when set, then runs per equip in ascending zone order, just before its `destroySpellZone`. Only `destroy` passes it (`fireEquipDestroyed`); every other leave (sacrifice, return) fires nothing.
- An offer from the hook opens a decision with the equip as card and no source unit. Refusals name `on_equip_destroyed`.
- **Order of a destroy:**
  1. the monster's `destroy` event;
  2. per firing equip: `effect` (`zone`, `detail` `equip_destroyed`), the hook, then the equip's own `destroy` and the graveyard;
  3. the monster's Bị phá, then Xuống mộ.
  - Nothing runs after game over. Battle damage comes first.
  - Not fired on a Bất tử save, sacrifice or return; fired on self-destruct and a direct destroy.
- **Seed of Life** (`seed_of_life`, no 53, rare equip, Phe Rừng, `equip: { faction: forest }`): `ctx.heal(4)`. Sylvan Sovereign answers that heal like any other.

## Effect destroys, Cataclysm and Arcane Ward

`EFX-055` cards 7 and 8.

- **One effect-destroy path.** `g.destroyByEffect(p, slot)` (`internal/engine/field_spells.go`): a unit an attached equip makes immune stays, with public event `ward` (player = owner, card, slot); any other goes through `g.destroy` (equips detach, Bị phá, Xuống mộ). Cataclysm and Goblin Trap's `destroy` result use it. Battle, Tự huỷ and sacrifice never read the ward.
- **Immunity.** Equip data `immune_effect_destroy: true` (`EquipStats.ImmuneEffectDestroy`), a grant on its own like `taunt`. `g.effectImmune(p, slot)` reads the zones. Unit views carry `effect_immune` (omitted when false), as do `own_field()` / `opp_field()` entries.
- **`DestroyAllMonsters`** snapshots every unit, caster's side first, then the opponent's, each in slot order, and destroys each one still in its slot. Stops at game over. Bất tử never saves. A unit placed during the loop (Stone Golem's tokens) is not in the snapshot.
- **Cataclysm** (`cataclysm`, no 57, epic instant, no faction; `data/limits.yaml` `cataclysm: 1`): `can_cast` needs a unit on either field without `effect_immune`; `on_cast` = `ctx.destroy_all_monsters()`.
- **Arcane Ward** (`arcane_ward`, no 58, rare equip, no faction, no ATK): `equip: { immune_effect_destroy: true }`. Owner decision: the ward covers every effect destroy, whoever plays it.
- UI: a ward shield beside the Bất tử one while the equip is attached, flashed by a `ward` event; a "Miễn phá" pill; hidden text "Miễn phá: không bị phá huỷ bởi hiệu ứng"; log "<card> miễn phá huỷ bởi hiệu ứng: không bị phá".

## Blood Resurrection

`EFX-055` card 6, Lua API v32.

- `blood_resurrection`, no 61, epic instant, no faction; `data/limits.yaml` `blood_resurrection: 1`; script `data/cards/effects/blood_resurrection.lua`.
- **Gate.** `can_cast` needs `ctx.phase() == "main1"`, HP above 5, a free slot (`#own_field() < max_field()`) and a graveyard monster without `no_special_summon`, so it is never cast for nothing.
- **Steps.** `on_cast` calls `skip_battle()`, then opens public steps:
  - `card1`, no skip: at the pick 5 HP is paid (`pay_hp` in the cast choice), then the short-form `summon_card("grave", id)` and its placement steps (`WEB-023`).
  - `card2` (+ `skip`), only while HP stays above 5, a slot is free and a monster remains; same payment and summon.
- **Owner decisions:** Main 1 only; any monster, up to 2; 5 HP each at placement; the first revive has no skip; epic, limit 1; the Battle phase is lost for the turn.
- UI log: "<who> bỏ Battle phase lượt này (<card>)".

## Graveyard to hand

`EFX-092`, Lua API v72 (`Game.graveToHand`, `internal/engine/deck_spells.go`; hook details in `docs/lua-api.md`). `ctx.grave_to_hand(id)` moves a card from its owner's graveyard into their hand at a random position. It is public like a search: the `grave_to_hand` event names the card to both seats, `hand_idx` reaches the owner only. It is **not a draw** (no `draws` label, so Hush Crow's `deck_lock` does not block it); the deck is untouched and nothing shuffles. Any non-token, non-created card may come back; the oldest copy, except in `on_ally_destroyed`, which takes the newest. Five cards use it: Hatchery Keeper, Acorn Keeper, Scavenge, Turtle Claw and Book of Life and Death (`CRD-034`); Gleaning uses `grave_to_deck` in a cast.

## Fortune Reading

`EFX-055` card 11, Lua API v33.

- `fortune_reading`, no 62, common instant, no faction; script `data/cards/effects/fortune_reading.lua`.
- **Gate and steps.** `can_cast` is `ctx.deck_count() >= 3`. `on_cast` calls `reveal_top(3)` and opens one **public** step: `top:<pos>` per revealed card (label = its name, position order) plus `skip` "Bỏ qua". `on_choice` calls `take_revealed(pos)`: the card lands at a random hand position (`EFX-021`; the `search` event's `hand_idx` reaches the owner only). The engine shuffles the deck once afterwards.
- **Owner decisions:** both players see the three; the pick is public; it can be skipped; the human's decision timeout picks skip; fewer than 3 deck cards cannot cast; the UI is an overlay, not a dialog.
- UI: `RevealOverlay` (`ui/src/components/duel/`), fixed top-center, below the decision dialog, no focus or buttons, drawn from the displayed view's `revealed`; title "<who> lật lá đầu deck" (no count) over the cards in their own printing. A taken card flies to its `hand_idx`. Log "<who> lật lá đầu deck: <card>"; the banter chat has a verb for it.

## Spell cards and zones

`RUL-011`.

- **Card data.** `type: spell` + `spell: instant | equip | environment | continuous` (continuous: `RUL-015`, see **Continuous spells**). No ATK/DEF, no monster keys; a spell cannot be a token.
  - An instant needs effects. An equip or environment takes none and no script, except an environment's `per_turn` (`EFX-044`) and an equip's `equip_attached` / `equip_destroyed` (`EFX-061`, `EFX-048`). An environment with an `effects` block may have no aura (no `environment:`, or an empty one: Dark Forest, `CRD-011`), and one with `lock` needs neither aura nor effects (Barren Waste, `EFX-083`); without effects or lock it still needs atk and/or def (`TestEnvironmentWithoutAuraLoads`, `TestEnvironmentWithoutAuraOrEffectsFails`).
  - Equip and environment display text is `text:` (`Card.Text`, plain rules text on faces and in the detail), since they have no `effects.list`.
- **Equip data** `equip: {atk?, def?, undying?, taunt?, flying?, faction?, bonus?}`:
  - At least one of `atk` / `def` / `undying` / `taunt` / `flying`, unless it carries an `equip_attached` or `equip_destroyed` effect.
  - `atk` / `undying` each 1-9. `def` 1-9 is added to the unit's effective DEF while attached (`equipDEF`, read live from the zones, capped at `MaxDEF`; `EFX-061`).
  - `flying: true` grants Bay (see **Bay**).
  - `taunt` (boolean, `EFX-047`) grants Khiêu khích while attached: a unit counts as a taunt monster when its card or an attached equip has it, and the attack-target rule reads that. Unit views carry `taunt_granted` only when the equip grants it and the card does not print it.
  - `faction` (an id from `engine.Factions`, `EFX-041`) limits it to that Phe: `cast:<hand>:<slot>` is listed only for own units of it, never a token.
  - `bonus: { name, atk }` (`EFX-056`): `atk` 1-9 extra ATK while the attached unit is named `name`; read in `spellBonus`, so it lands in `atk_aura`; needs a base `atk`.
- **Environment data** `environment: {atk?, def?, faction?, stance?, own_only?, lock?, heal_bonus?, sacrifice_weight?}`: ATK and DEF each 1-9; at least one is required (a load error otherwise), except an environment with an `effects` block, which may have no aura (Khu Rừng Tối), or one with `lock: larger_side` (Barren Waste, `EFX-083`; the only value). `heal_bonus` and `sacrifice_weight` are documented with their own rules. DEF is added like the ATK, into `def_aura` (`EFX-066`). `faction` is an id from `engine.Factions`; none = every monster. `stance: attack | defense` limits the ATK and DEF to units in that stance, read on every use (a stance change switches it at once); `own_only: true` limits them to the environment owner's field (`CRD-011`, Lâu Đài Phép; `envReaches`). Both need an atk or def in the block.
- **Activated environment** (`EFX-044`): `effects` with only the trigger `per_turn`, a script, an optional `can_activate` gate, and its own `text:` (still required; the UI draws the effect and skips `text` when an effect body exists, `hasEffectBody`).
  - The owner activates it with `activate:env` (type `activate`, no `field_idx` / `grave_idx`), once per turn in their own Main 1 / Main 2 with no decision open.
  - The mark (`SideView.env_activated`, omitted when false) resets at the owner's turn start, when a new environment is placed and when the zone is destroyed.
  - Events: `activate` with `zone: "env"`, then `effect` (`detail` `per_turn`). A passive environment is unchanged.
- **Bất tử from equips.** A unit's saves are `card.undying` + the `undying` of its attached equips. The view's `undying_bonus` (omitted when 0) carries the equip part; battle and the UI shield read the sum. Saves used (`undying_used`) stay counted when the equip leaves.
- **Cast.** Legal action `cast:<hand>` (type `cast`) only in the owner's Main 1 / Main 2, with no decision open or queued, and only when the card's `can_cast` gate (if any) is open. It uses no summon and has no per-turn limit. A spell counts toward the 5-card hand.
  - Events: `cast` (`detail` = spell kind), then `effect` (`detail` `cast`); then the card goes to the graveyard with **no** `discard` or `destroy` event.
- **Every monster path skips spells:** `summonActions`, `Presence.Matches` (so `hand_cards` filters, Hiện diện, `sacrifice_match`, `count_own_field`), `HasCard`, the `summon_card` pick and `SummonSelf`.
- A hand spell is hidden like any hand card. Lucky Rummage's discard choice is a private decision.
- **Zones.** Each side has `Ruleset.SpellSlots` Phép/Bẫy zones (default 3; 0 means the default) and one environment zone, public in both seats' views (`SideView.spells` `[{card, equip_to}]`, `SideView.env`).
  - `cast:<hand>:<slot>` equips one own monster (tokens included, while a zone is free; `Action.FieldIdx` = the target).
  - `cast:<hand>` places an environment. A new one replaces the old: `cast`, then `destroy` of the old with `zone: env`, then the new takes the zone.
  - `Event.Zone` names a zone (`"0"`..`"2"` or `"env"`) on a `cast` and a `destroy`; the equip `cast` also carries `Target`, the equipped monster's card.
  - The ATK bonus is computed from the zones on every read and added into `atk_aura` (capped at 99), so battle and views agree.
- **`leaveField` (`internal/engine/field_spells.go`) is the only writer of nil into a monster slot** (battle destroy, self-destruct, summon-cost sacrifice, `sacrifice_self`, `ctx.sacrifice`, Thu hồi). It detaches the unit's equips in ascending zone order, each a `destroy` event with its zone then the graveyard. **The monster's own leave event comes first.** A Bất tử save keeps the equips.
- **Cards.** Iron Sword (no 23): equip +2 ATK. Ancient Forest (BAS 31 since `CRD-032`): environment, faction `forest`; since `CRD-033` +1 ATK / +2 DEF to its owner's Rừng monsters only (`own_only`) and `heal_bonus: 1` (`EnvStats.HealBonus`: every effect heal of the environment's owner heals 1 more, read in `effectAPI.Heal`, still capped at the starting HP; the `heal` event and Khi hồi máu triggers see the larger amount). Barren Waste (MYT 118, `EFX-083`): environment data `environment: {lock: larger_side}` with no aura (`EnvStats.Lock`; `/api/cards` and views carry `environment.lock`); see the side lock and the End-phase order under Continuous spells. Gust (no 25): instant, `can_cast` = a spell on the field, a public decision with no skip, ids `p<player>:<zone>`, `ctx.destroy_spell`.
- **UI.** A frame per card type (monsters unchanged): spell azure, trap magenta-rose; **no type or kind word on any face at any size**. A type emblem leads the name row; its `aria-label` "Lá Phép" / "Lá Phép Trang bị" / "Lá Phép Môi trường" / "Lá Phép Liên tục" / "Lá Bẫy" = `typeName`, also what `cardLabel` reads. The kind in words (`SPELL_KIND_LABEL`, `cardTypeLine` "PHÉP · Trang bị" / "BẪY") shows only beside a face (`CardTypeText` in detail panels and the graveyard list). Hand menu entry "Dùng"; an equip's casts collapse into one "Dùng" then a target step. The Phép/Bẫy row is strips under your monsters and above Claude's, the environment a small card beside each monster row. `cast` flies the card to its zone (Claude's face down until it lands); a zoned `destroy` flies it to the graveyard; `cast` has a log line.

## Equips on an opponent's monster and Golden Headband

`EFX-068`; record in `docs/decisions.md` under `EFX-068`.

- **Card data.** Equip YAML `target: opponent` (`EquipStats.Opponent`). Then `atk` is -9..-1 and `lock_attack_while: {name | contains | faction}` (`EquipStats.LockAttackWhile`, Hiện diện's parser and matcher) may be set, at least one of the two; `faction` still limits the targets. `def`, `undying`, `taunt`, `flying`, `immune_effect_destroy`, `bonus` and `effects` are load errors on it; `lock_attack_while` without `target: opponent` is a load error.
- **Cast.** `cast:<hand>:<slot>` names a slot of the **opponent's** field (`fieldCastActions`). The equip reserves the caster's lowest free Phép/Bẫy zone; on resolution it attaches to that unit if it is still there (else `destroy` `no_target`). The zone carries `EquipOpp` (view `equip_opp: true`) with `EquipTo` = the opponent's slot. The `cast` event has `foreign: true`. No `equip_attached` fires.
- **One reader.** `attachedEquips(p, slot)` lists every equip on a unit: its own side's (no `EquipOpp`), then the other side's with `EquipOpp`, each in zone order. `spellBonus`, `effectiveUndying`, `effectiveTaunt`, `equipDEF`, `effectiveFlying`, `effectImmune`, `equipped` and `leaveField` read it. A unit wearing an opponent's equip counts as **equipped** (owner decision 2026-12-03).
- **ATK floor.** `effectiveATK` is clamped to 0..`MaxATK` (owner decision 2026-11-30: no ATK reads below 0). The view's `atk_aura` is clamped the same way, so `card.atk + atk_bonus + atk_aura` is the battle ATK and never negative.
- **Lock.** `equipLock(p, slot)`: the unit cannot attack while the owner of an attached equip with `LockAttackWhile` has a matching monster on **their own** field. Read live (it lifts when that monster or the equip leaves). `attackActions` skips the unit; unit views carry `attack_locked` and `attack_lock_while` (the match); Lua `attack_locked` includes it.
- **Leaving.** `leaveField` detaches the equips of both sides before any hook and sends each to **its owner's** graveyard (`destroy` event with the owner and zone).
- **Golden Headband / Vòng Kim Cô** (`golden_headband`, MYT 68, rare equip, Phe Tây Du): `equip: {target: opponent, atk: -2, lock_attack_while: {name: "Tang Sanzang"}}`. Art `golden_headband.webp` on `normal` + `foil` + `fullart` (record `data/cards/art/golden_headband.md`).
- **UI.** `ui/src/utils/equips.ts` (`equipsOn`, `equippedUnit`, `attackLockNote`); `FieldRow` `otherSpells`, `SpellRow` `otherUnits`; the equip target step walks the opponent's row; a negative bonus is a red "−N" pill (`stat.malus`), "ATK 2 (4−2)", "trừ 2 ATK"; the log line adds "của đối phương". Rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).
- **Guards:** `internal/engine/opp_equip_test.go`, `internal/cards/opp_equip_test.go`, `TestGoldenHeadbandInGame` (`internal/effects`), `TestPromptOpponentEquip` (`internal/agent`), vitest `equips.test.ts`, the `cursor` and `describeEvent` cases, story `Board/FieldRow` `OpponentEquip`.

## Trap cards and the attack window

`RUL-012`.

- **Card data.** `type: trap`: no `spell:` kind, no ATK/DEF, no monster keys, never a token; it may carry `faction`. It has `effects.script` and an `effects.list` of exactly one effect whose trigger is `attacked`, `opp_summon`, `opp_effect`, `opp_draw_effect` (`EFX-086`), `ally_battle_destroyed` or `opp_third_summon` (`EFX-078`), or the pair `attacked` + `opp_effect` (a ward trap).
  - One pair is allowed (`EFX-055` cards 3 and 4): `attacked` + `opp_effect` together, one script for both.
  - No effect, another trigger or any other two effects is a load error.
- **Set.** Legal action `set:<hand>` (type `set`) in the owner's own Main 1 / Main 2, no decision open or queued, while a Phép/Bẫy zone is free.
  - It takes the **lowest free zone**. Owner-neutral ruling: no `set:<hand>:<zone>`; the zone has no rules meaning.
  - Uses no summon, no per-turn limit. Event `set` {player, card, zone}.
  - Every monster path skips traps as it skips spells.
- **Hidden zones: the exact redaction points.**
  - The owner's view of the zone carries the card and `face_down: true`.
  - The other seat gets a blank `{type: "trap"}` card (no id, name or printing) with `face_down: true`.
  - `ViewEvents` blanks the `set` event's card the same way for the other seat.
  - The window's decision card is the blank trap card.
  - `ctx.spell_cards()` lists a face-down card with `id = ""`, `name = ""`, `face_down = true` for **both** sides (it feeds public decisions).
  - Gust labels it "Lá úp (ô N)" and can destroy it; the `destroy` event then reveals it (it goes to the public graveyard).
  - **Anti-goal:** nothing may let the other seat (human or agent: view, event, MCP result, Lua) learn a face-down id or name before it fires or leaves the field. The only exception is an explicit, logged exposure (`EFX-063`: Mị Châu, Hoả Nhãn Kim Tinh), see "Exposed face-down cards" in `docs/lua-api.md`.
- **The window.** When `attack:<i>:<j|direct>` is played, before anything of the attack (before `Attacked` is set), the engine lists the defender's **firable** traps: face down, set in an earlier turn (`SetTurn != turn`, so never in the set turn), trigger `attacked` handled by a loaded script, and `can_trigger` true.
  - None: the attack resolves as before.
  - Some: event `declare` {player = attacker, card, slot, target card + `Event.TargetSlot`, or `detail` `direct`}, then a **private** decision: decider = defender, `window: "trap"`, trigger `attacked`, options `trap:<zone>` labelled with the trap's name in zone order, plus `skip` "Bỏ qua", all built by the engine. The attacker has no legal action while it is open.
  - A fired trap becomes link 1 of a chain, which the attacker may answer (see **Chains and negation**).
- **Answer order.** `trap:<zone>` emits `trap` {player = owner, card revealed, zone}, then `effect` (`detail` `attacked`), then `on_trigger` runs (read-only). The zone empties and the card goes to the graveyard with **no** `destroy` / `discard` event. Then the attack resolves with the attacker's effective ATK lowered by `attacker_atk` for that battle only (floor 0, never stored), for a battle and a direct attack alike. The `attack` event carries `attacker_mod` (omitted when 0). `skip` resolves the attack as normal.
- **Resume guard.** The attack resolves only if the attacking unit is still the same `*Unit` in its slot, a targeted defender is still the same `*Unit` and the game is not over. Otherwise it is dropped and the attacker keeps its attack.
- **Human timeout.** `internal/match` arms a timer when any decision opens for the human seat (`DecisionTimeout` = 45 s, alias `TrapWindowTimeout`, `match.go`; `EFX-040`), keyed to that decision's `open` event.
  - If the same decision is still open when it fires, the match plays `choose:skip` for the human, or, when the decision has no `skip`, its **first option** (`timeoutAnswer`, owner decision). Reason `timeout`, through the normal `Apply` path (logged, replayable).
  - Answering, game over, a new window or closing the match disarms it. The timer waits for the match lock. Write errors of the timeout skip go to `slog`.
  - The WS state carries `decision_deadline` (unix ms, `internal/server/ws.go`) while the human's decision is open. `DecisionDialog` shows the countdown for every decision ("Tự bỏ qua sau Ns", or "Tự chọn \"<first option>\" sau Ns" without `skip`). The engine stays clock-free.
- **Agent timeout** (`AGT-006`): only when asked. Flag `-agent-turn-timeout` (default `0` = unlimited; a negative or sub-second value exits 2).
  - It counts the whole agent turn from its start, never resetting on plays. It also times the coin-toss order choice (expiry plays `order:first`) and an agent decision opened in the human turn.
  - On expiry the server plays for the agent, in order: its open decision (`timeoutAnswer`), else `end_turn`, in the End phase with only discards legal the first `discard:*`, else the first `order:*`. Else the turn is marked expired and the match plays for it right after the next play that leaves it to act.
  - A late agent play is refused with `engine.ErrNotYourTurn` and records nothing. Auto-plays are separate plays with reason `timeout`. The UI shows no agent countdown.
- **Owner decisions:** the window opens only when a set trap can fire (the opponent can read the pause as "a set card fits this attack"; accepted); 45 s human timeout; a trap never fires in the turn it was set.
- **Ancient Oath** (`ancient_oath`, no 35, rare, Rồng): `can_trigger` is `ctx.event.target ~= nil and ctx.event.target.faction == "dragon"` (a direct attack or a non-Rồng target never opens the window); `on_trigger` returns `{ attacker_atk = -3 }`.
- **Agent.** The `play` description and the prompt (`claude.md.tmpl`) name `set:<hand>` and the window (`choose:trap:<slot>` / `choose:skip`, private, decided on the opponent's turn; `wait_for_my_turn` wakes for it). They forbid naming the agent's own face-down trap in a `reason` or any human-visible text before it fires.
- **UI.** Hand menu "Úp"; face-down strips "Lá úp" (the owner also sees the name); a `set` flight (face down for the opponent); log lines for `set`, `declare`, `trap` and the attacker mod; `DecisionDialog` "Phản hồi đòn tấn công" naming attacker and target from `declare`, with the countdown; hint "Claude đang cân nhắc phản hồi…" (no card name) while Claude decides.

## Summon traps

`EFX-033`.

- Trigger `opp_summon` = "Khi đối thủ Triệu hồi thường" (`cards.TriggerOppSummon`).
- **The window.** Right after a **Triệu hồi thường** (`summon:*`: cost paid, sacrificed cards in the graveyard, `summon` event with `normal`), `openSummonWindow` lists the opponent's firable `opp_summon` traps (same rules as an attack trap: face down, an earlier turn, a loaded script, `can_trigger` true; optional engine interface `SummonTrapEffects`).
  - None: nothing changes.
  - Some: the summon pauses (`pendingSummon`) on the same **private** decision as an attack trap (`window: "trap"`, trigger `opp_summon`, `trap:<zone>` + `skip`), so the 45 s human timeout, the WS deadline and `wait_for_my_turn` work unchanged. No `declare` event.
  - Triệu hồi ĐB, tokens and any effect placement never open it.
- **Order** (owner decision): the window comes **before** the summoned monster's own Khi được Triệu hồi thường. The sacrificed cards' Xuống mộ run first, at a checkpoint; the fired trap is link 1 of a chain.
  - The answer (`answerSummonTrap`) emits `trap`, `effect` (`detail` `opp_summon`), runs `on_trigger` (read-only), sends the trap to the graveyard.
  - Then it applies the result if the same unit is still in its slot and the game is not over:
    - `{ summoned = "return" }`: to a **random position of its owner's hand, like Thu hồi** (owner decision; `returnToHand`, shared with `recall`; `return` event with `hand_idx` for the owner only);
    - `{ summoned = "destroy" }`: destroys it (`destroy`, Bị phá, graveyard, Xuống mộ; Bất tử does not stop it);
    - `{}` does nothing; any other result is logged and does nothing.
  - Then, if the unit is still there, its Khi được Triệu hồi thường runs. The turn's summon stays used.
- **Lua.** `can_trigger` / `on_trigger` as for `attacked`, with `ctx.trigger == "opp_summon"` and `ctx.event = { summoned = {slot, id, name, faction, atk} }` (no `attacker`). `ctx.own_field()` / `ctx.opp_field()` answer in **both trap hooks** (public, read-only).
- **Goblin Trap** (`goblin_trap`, no 49, rare, Phe Goblin; owner decisions: any monster, any ATK, any deck may run it): `on_trigger` returns `destroy` when the owner has a Phe Goblin monster on the field (a token never counts), else `return`.
- **UI.** `DecisionDialog` "Phản hồi Triệu hồi thường" naming "<card> được Triệu hồi thường" from the last `summon` event; the table hint follows.

## Redirecting traps and Declaration of War

`EFX-035`.

- An attack trap's `on_trigger` may return `redirect = {slots}` beside `attacker_atk` (`engine.TrapResult{AttackerATK, Redirect}`). Any other key or a non-integer slot is logged and does nothing.
- The engine keeps, ascending and once each, the trap owner's slots that hold a unit and are **not the original target**.
  - One: the paused attack moves to it at once.
  - Several: the attack stays paused on a **public** decision for the trap's owner (`window: "redirect"`, card = the revealed trap, options `slot:<n>` "<name> (ô n+1)", **no skip**). It times out like every human decision: `timeoutAnswer` picks the first `slot:` option.
  - None: the attack resolves as before.
- A redirected attack becomes a battle with the new target (even a direct attack). Khiêu khích is ignored, the trap's `attacker_atk` still applies, and the `attack` event names the new target. The resume guard checks the attacker and the **picked** unit (`answerRedirect`, `retarget`, `resumeAttack`).
- **Knight's Challenge** (`knights_challenge`, no 51, rare trap, Phe Hiệp sĩ; owner decisions: direct attacks open it too, the new target must be another monster): `can_trigger` needs an own Phe Hiệp sĩ unit other than the target (a token never counts); `on_trigger` returns every such slot.
- **Declaration of War** (`declaration_of_war`, no 52, rare instant, Phe Hiệp sĩ) uses `ctx.grant_extra_attack(slot)`. The one-arg form is allowed only in `on_choice` of a `cast` decision, on an own unit, tokens included (`EffectAPI.GrantExtraAttackAt`); the zero-arg form stays `per_turn` on the source. `can_cast` needs an own Phe Hiệp sĩ unit; a public pick `slot:<n>` with no skip; that unit may attack once more this turn (`Unit.ExtraAttacks`).

## Cancelled attacks and Vine Trap

`EFX-034`.

- **The result.** An `attacked` trap's `on_trigger` may return `{ cancel = true }` or `{ cancel = true, attacker_stance = "defense" }` (`engine.TrapResult.Cancel`, `.AttackerStance`).
  - Invalid, logged and counted as `{}` (the trap is still spent): `cancel` not `true`; `attacker_stance` not `"defense"` or without `cancel`; `cancel` with a non-zero `attacker_atk` or a non-empty `redirect` (an empty one is no redirect, `EFX-054`).
  - The engine also ignores `AttackerStance` without `Cancel`, and `AttackerATK` / `Redirect` with it.
- **The cancel** (`cancelAttack`, `internal/engine/trap.go`), after `trap` → `effect` → `on_trigger` → the graveyard, if the game is not over and the same `*Unit` is in the attacker's slot:
  1. The attack is spent through `spendAttack`, the helper `resolveAttack` uses (`Attacked = true`, or one `ExtraAttacks` when it had attacked). **Owner option A: a cancelled attack counts as made**, so `ctx.attacked` is true (Squire gets no Thiện, Battle Mage cannot activate) and a cancelled extra attack is lost.
  2. With `attacker_stance`, the unit goes to `StanceDefense`. `StanceChanged` is **not** set: `Attacked` blocks a change this turn, and the owner may switch back on their next turn.
  3. Event `attack_cancel` (public): `player` = the attacker's owner, `card`, `slot`, `detail` `"defense"` when the stance changed.
- The attack is never resumed: no `attack` event, no Khi tấn công, no battle or damage, no Tiêu diệt, no `after_attack`, no Thu hồi, no redirect decision.
- **Vine Trap** (`vine_trap`, no 54, rare trap, Phe Rừng): no `can_trigger`, so every attack opens the window once it was set in an earlier turn (monster target, direct, Bay direct). `on_trigger` returns `{ cancel = true, attacker_stance = "defense" }`.
- **UI.** Log line "Đòn tấn công của <card> bị huỷ; <card> chuyển sang thế Phòng thủ" (`describeEvent`); the board reads the stance from the next snapshot.

## Chains and negation

`RUL-018` (it overturned `RUL-012`'s "no chains").

- **Model.** A link (`internal/engine/steps.go`, `chain.go`) records its controller, card, kind (`activate`, `cast`, `trap`, `trigger`), trigger id and what to run on resolve. `Game.chain` is the stack; `Game.triggers` the queue of triggered effects; `Game.pending` the resumable step list of the rest of an action or phase.
  - `push` appends a link and lists the **other** side's firable `opp_effect` traps (face down, set in an earlier turn, a loaded script, `can_trigger` true with `ctx.event.link`), and its firable `opp_draw_effect` traps when the link's line is labelled `draws: true` (`EFX-086`, `chainTrapTrigger`).
  - With none, it resolves the chain at once. With some, it opens a **private** decision (`window: "chain"`, `trap:<zone>` + `skip`, decider = the answering side, card = the answered link's card, which is public).
  - A trap picked becomes the next link and the right to answer passes back. `skip` (or the 45 s human timeout; `timeoutAnswer` prefers `skip`) resolves the chain **last in first out**. A side never answers its own link.
  - Everything is a link: `activate:*`, every `cast:*`, a fired trap (the `attacked` and `opp_summon` windows keep their place and the trap they fire is link 1) and every triggered effect. `on_field` and decision steps are not links.
  - The engine has no clock or goroutine: steps and links are closures over game state, so a seed plus a log still replays.
- **Events and views.**
  - `chain` {player = controller, card, `Detail` = kind, `Trigger`, `Link` = depth} is emitted for link 2 and up, and for link 1 **only when a window opens on it** (ruling 1: a link that resolves unanswered emits nothing, so games without counter traps are unchanged).
  - `negate` {player, card, `Link`} is emitted when a negated link is skipped.
  - `effect` events come at resolution time, right before each hook.
  - `PlayerView.Chain` lists the open chain bottom first (`[{player, card, kind, trigger}]`, omitted when empty).
  - A fired trap stays in its zone face up until its link resolves, then goes to the graveyard with no `destroy` event.
- **Negation.** `on_trigger` of an `opp_effect` trap may return `{ negate = true }`, which marks the link directly below it; any other shape is logged and counts as `{}`.
  - **A negated link keeps its cost:** a negated `Mỗi lượt` / `Dưới mộ` / environment activation keeps its once-per-turn mark; a negated spell or trap reaches the graveyard; a negated triggered effect does nothing; a negated window trap leaves the attack or summon to go on as if skipped.
  - A negated environment cast keeps the old environment (`destroy` with `zone: env`, `detail` `negated`). An equip or continuous cast reserves its zone with `SpellSlot.Pending` and grants nothing until it resolves (`negated` / `no_target` destroy details).
- **Hand traps** (`RUL-030`, keyword `Từ tay`; owner answers 2026-12-07).
  - **The window rule uses public facts only.** After any link, the side that did not control the top link gets a chain window when it has a **non-empty hand** and has not used its hand trap this turn (the mark), whether or not any card can answer (`handWindow`, needs `HandTrapEffects`). Options: `trap:<zone>`, then `hand:<idx>` for each hand card that is a non-token monster with `from_hand`, a loaded script and an open `can_trigger`, then `skip`. The window is private: the opponent sees it open with `options: []`, so nothing about the hand leaks.
  - **A skip-only window is auto-skipped by the server, for both seats** (`autoSkipLocked` in `internal/match/follow_up.go`, run by `followUpLocked` under the match lock after every play, timeout plays included; owner decision 2026-12-07). The window still opens and is logged; no state message, MCP result or wait ever shows it open, and the human's 45 s timer armed by its open is stopped by the skip. The auto-skip entries are returned in the `play` result. The UI's `isSkipOnlyChainWindow` stays only as a fallback (once per window, keyed on the `decision open` seq), and the log hides a reasonless skipped chain window (`skippedChainWindowSeqs`: the open, the `Bỏ qua` and the `mắt 1` line). Test helpers do the same through `enginetest.SkipEmptyChainWindows`.
  - **Answering** (`answerHand`): the card leaves the hand for the graveyard (its Xuống mộ is raised, resolving after the chain), the public `hand_trap` event {player, card} is emitted (no hand index; the public `decision` answer reads `hand`), the mark is set (**one hand trap per seat per turn**, cleared in the Draw phase), and the card becomes the next link (kind `hand`, trigger `from_hand`, slot and zone -1). The other side may answer it in turn. A negated hand link does nothing, but the card and the mark stay spent.
  - **Deck lock** (`deck_lock`, hand result only): it locks the **opponent** of the hand trap's owner (the answered side). `Game.deckLock[p]` holds the turn it is active; every effect move deck-to-hand is blocked (see `docs/lua-api.md` Trap results). Not blocked: the Draw phase, the opening. An empty deck never loses under the lock. Public `deck_lock` event.
  - **Summon draw** (`summon_draw` n, hand result only): each Special Summon by the owner's opponent draws 1 for the owner (inside that opponent's Special Summon note, `noteSpecialSummon`), at most n times that turn; a blocked draw still spends one of n; the log reads `summon` then `draw`.
  - **The Special Summon count** (`Game.specialSummons`, reset in the Draw phase) counts every unit that lands by an effect: tokens, `summon_card` from hand / deck / graveyard, `summon_self`, every queued placement, a summon trap's landing, `summon_opp` (RUL-031), `summon_free` (EFX-076) and a Xuống theo quân landing (`CRD-040`). The summoner is the effect's owner (the player who plays it for `summon_opp` / `summon_free`). Not counted: a Triệu hồi thường, control changes, merges, recalls. Nothing counts after game over. `opp_special_summon` zones fire on each count (`EFX-082`), as a queued trigger.
  - **EFX-080 interaction:** negation is field-only (`negated` is true only for an occupied field slot), so a negated side still answers from the hand; hand traps, `deck_lock`, `summon_draw` and Lookout Tower are unaffected (`TestHandTrapUnderMonsterNegation`). Moth Spirit can answer Royal Edict and Silencing Seal, which are spell links.
- **The third-summon window** (`EFX-078`, `EFX-079`, Lua API v69; owner answers 2026-12-08; `internal/engine/third_summon.go`).
  - **The count:** `Game.summons[p]` counts every unit the **turn player** lands this turn: a Triệu hồi thường and every Special Summon `noteSpecialSummon` sees (tokens, `summon_card`, `summon_self`, placements, a summon trap's landing, `summon_opp`, `summon_free`), each unit 1 (Snow White's four Dwarf tokens count 4). The non-turn player's summons never count. Reset in the Draw phase with `specialSummons` and the hand-trap mark. The first time the count reaches 3 in a turn the window is **due**, once per turn: a batch crossing 3 (2 to 5) makes it due once and later summons that turn never do.
  - **When it opens:** for the non-turn player at the first checkpoint where the chain is empty and no decision, trigger or step is open (`settle`): after the summon's own `opp_summon` window and Khi được Triệu hồi thường / Xuống mộ triggers have settled, after a chain or a token batch has resolved, after every Xuống theo quân question (`CRD-040`, which asks first), and at the next checkpoint when the 3rd summon came during an attack step (routed by its own `Window` value, never the attack-trap path). Never after game over.
  - **Public facts only** (as RUL-030): it opens when the answerer has a firable `opp_third_summon` trap (set in an earlier turn, script loaded, gate open) or a non-empty hand and an unused hand-trap mark. Options: `trap:<zone>`, `hand:<idx>` (one per card id, the lowest index), `skip`. The window is private (`window: "third_summon"`, `trigger` `opp_third_summon`): the turn player sees it open with `options: []`, and a hand answer is published as `hand`, never the index. A skip-only window is auto-skipped by the server for both seats (`autoSkipLocked`, `internal/match/follow_up.go`); the 45 s human timer is a skip like any decision.
  - **Opt-in gate:** a `from_hand` card is offered here only if its `can_trigger` returns true for `ctx.event.kind == "third_summon"` (a hand card with no gate is closed here; a trap with no gate is open). So the RUL-030 cards (Moth Spirit, Hush Crow, Night Owl) gate on `kind == "chain"` and never show in this window.
  - **Answering:** a hand card spends the same once-per-turn mark as RUL-030 and goes to the graveyard first (Xuống mộ raised, `hand_trap` event), a trap is revealed; the card's effect becomes the first link of a new chain, which the turn player may answer through the ordinary chain window. One answer per window, then it closes and the turn goes on.
  - **Result keys** (engine-applied, hooks stay read-only; precedent `EFX-070`; full rules in `docs/lua-api.md`), order `sacrifice_board`, `summon_self`, `opp_token`; a key of the wrong kind, an unknown token or unknown key refuses the whole result as a script error for that effect. `sacrifice_board` (`sacrificeToGraveyard`: every unit on both fields, the owner's first, Xuống mộ, no Bị phá, Bất tử does not save). `summon_self` revives the answering card from its owner's graveyard to its owner's field, and is also refused by the card's own special-summon limits (`specialSummonRefusal`). `opp_token` is a Special Summon by the owner (fires the turn player's `opp_special_summon` reactions, does not count for the turn player). `destroy_summoned` uses the ordinary effect-destroy path: Bị phá fires, wards apply, **Bất tử does not save**. It hits any unit the turn player controls whose `summoned_turn` is the current turn, including one the other player summoned this turn that the turn player then took control of.
  - **Trap trigger `opp_third_summon`** (keyword "Khi đối thủ Triệu hồi lá thứ 3"; trap only). Cards: Omen Comet (MYT 114, `special_only`, hand) and Falling Stars (MYT 115, trap). Guards: `internal/engine/third_summon_test.go`, `internal/effects/{v69_api,third_summon_cards}_test.go`, `internal/cards/opp_third_summon_test.go`, `internal/match/third_summon_autoskip_test.go`.
- **Xuống theo quân** (`CRD-040`, keyword `follow_summon`, "Follow the Army"; owner decisions 2026-12-10; `internal/engine/follow_summon.go`). Engine rule in the card data, no Lua hook (engine design rule: the same rule with another faction is data): a monster with `follow_summon: {faction: <id>}` (monster only; refused beside `summon_by_tag` or `no_special_summon`).
  - **Landings** (`noteFollow`): every unit that lands on its **summoner's own** field and is not foreign: a Triệu hồi thường (`summon`), every effect landing (`placeEffectUnit`: `summon_card`, `summon_self`, placements, a trap's summon, the third-summon results) and `summon_free`. Never `summon_opp` (it lands on the opponent's field), a token or a card without a faction. Each landing is queued once (`Game.follows`), oldest first; nothing is queued after game over, and game over drops the queue.
  - **When it asks:** in `settle`, once nothing else is left (no chain, decision, offer, trigger or step: the landing's own `opp_summon` window, Khi được Triệu hồi thường and Xuống mộ triggers have resolved) and **before the third-summon window**, one landing at a time; a paused End phase waits for the queue (`endPhase`). For each landing it looks at the lander's hand: the first monster whose `follow_summon.faction` is the landed card's faction, whose id differs from the landed card's (a Soldier never pulls a Soldier) and that may be Special Summoned (`specialSummonRefusal`). Without such a card or a free slot the landing is dropped.
  - **The decision** is private (`window: "follow"`, `trigger: "follow_summon"`, card = the follower): options `follow:<slot>:<stance>` (every free slot, attack then defense) and `skip`. The opponent sees it open with `options: []`, then the public `decision` answer (`follow:<slot>:<stance>` or `skip`) and the `summon`. No hand index is ever published. The 45 s human timer plays `skip`.
  - ⚠️ **Owner-approved information leak (2026-12-10), for this rule only.** It opens **only** while the owner holds a card that may follow and has a free slot, so its opening tells the opponent such a card is in that hand. This is a deliberate exception to "a private step always opens while a slot is free" (`CLAUDE.md` Hidden information); no other decision may copy it (`TestFollowOpensOnlyWithASoldierInHand`).
  - **Yes** (`answerFollow`): the first copy of that card leaves the hand and lands through the effect-summon path in the picked slot and stance (`placeEffectUnit`, summoner = its owner): a Special Summon, counted in `specialSummons` and the third-summon count, no cost (Hiện diện is not paid again), the turn's Triệu hồi thường untouched, may attack this turn, no stance change. A slot filled or the card gone meanwhile moves nothing. **No per-turn limit**: each landing may pull one card.
  - Card: Heavenly Soldier (MYT 47, `follow_summon: {faction: tay_du}`; its Xuống mộ searches any Tây Du card but a Soldier, `heavenly_soldier.lua`, `CRD-041`). Guards: `internal/engine/follow_summon_test.go`, `internal/effects/heavenly_soldier_test.go`.
- **Triggered effects are queued** (`raise`) and drained at **checkpoints** (`stepCheckpoint`). Each queued trigger becomes link 1 of its own chain, resolved in full before the next. Triggers raised while a chain resolves go right after it, ahead of older queued ones (depth first). A hook always finishes before the triggers it caused (a Lua hook cannot pause).
  - Checkpoints: the end of every action (before and after the `hand_empty` check); after a placement lands (a token or card placed through the slot / stance decision: `settle` keeps draining while no decision is open, `RUL-030`; without it an `opp_special_summon` trigger raised by that landing waited until the next action); after Khi tấn công; after the battle step; after `afterAttack`; after a Triệu hồi thường's sacrifices (before the `opp_summon` window) and before Khi được Triệu hồi thường after a trap answer; in the End phase after the self-destructs and Cuối lượt and again after the upkeep; in the Draw phase before Main 1; after each self-destruct, after an answer hook and after an End-phase discard.
- **`cost(ctx)`** (optional, `per_turn` / `from_graveyard` / `cast`; `Runner.Cost`, `payCost`): runs after the `activate` / `cast` event and before the link enters the chain, so a negated link has already paid.
  - Allowed: `pay_hp`, `sacrifice_self`, `end_attacks`, `skip_battle`, `free_slots` and the read-only getters (`draw` and `summon_token` raise).
  - Returning `false` stops the link without an error log (no link, the mark stays used, a spell still goes to the graveyard); a script error does the same.
  - Scripts using it: `dark_elf`, `dark_knight`, `dragon_tomb`, `wandering_scholar`, `battle_mage`, `blood_resurrection`. `pay_hp` and the like stay legal in `on_activate` / `on_cast`.
  - ⚠️ A cost chosen through a decision (Goblin Elder, Treant, Forest Guardian, Dragon Whelp, Squire, Goblin Village, Lucky Rummage's discard, Blood Resurrection's per-pick HP) is part of the effect, so a negated activation of those pays nothing: a known deviation, not a bug.
- **Order changes 1-6** (the only reasons an existing order test may change):
  1. A hook finishes before the triggers it caused, so Khi hồi máu runs after the effect that healed, and Xuống mộ of a sacrificed or discarded unit runs after the rest of that hook. Cataclysm destroys every monster before any Bị phá runs, so Stone Golem finds the field empty and places 2 Rubble (owner choice A).
  2. Triggers raised while a link resolves run right after its chain.
  3. A tie in battle: both monsters leave before either's Bị phá / Xuống mộ.
  4. Khi tấn công's `effect` event comes after the `attack` event and before the battle values are read, and carries the modifier (`mod`; the `attack` event does not).
  5. A destroyed card is in the graveyard before its effects run, and an equip's `destroy` event comes before its `equip_destroyed` `effect`.
  6. `hand_empty` runs once the action's own windows have been answered.
- **Sealing Rune** (`sealing_rune`, no 63, rare trap, no faction): trigger `opp_effect` ("Khi đối thủ kích hoạt hiệu ứng"); `can_trigger` is `ctx.event.link.card.type == "monster"`; `on_trigger` returns `{ negate = true }`. It answers `Mỗi lượt`, `Dưới mộ`, Bị phá, Tiêu diệt and every other triggered effect of an opponent's monster; never a spell, a trap or its owner's own monster.
- **Owner decisions:** full LIFO chain; everything starts a chain; negation keeps the cost; triggered effects queued at checkpoints; Cataclysm / Stone Golem 2 Rubble accepted.
- **Draw-effect traps** (`EFX-086`, trigger `opp_draw_effect`, "Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài").
  - **The label.** A card's `effects.list` line by which the **activator** (the line's controller) draws or searches a card from their deck to their hand carries `draws: true` (card data, `engine.Effect.Draws`, never serialised; owner decision 2026-12-08). A link is a draw link when the line of its card whose trigger is the link's trigger carries it (`link.draws`). 29 shipped cards carry it (`TestShippedDrawsLabelsMatchScripts` keeps scripts and labels in step); see `docs/lua-api.md` Card-data rules for what counts.
  - **Counted:** the activator drawing, alone or together with the opponent (Shared Fortune, Clean Slate), searching a chosen card from the deck, taking a revealed card (Fortune Reading), a trap or hand-trap result by which its owner draws (Purple Gold Gourd's `draw`, Night Owl's `summon_draw`). **Not counted:** a line by which only the activator's opponent draws (Heaven's Bounty, Nullify's `opp_draw`; listed with the reason in `drawsLabelExceptions`), the Draw phase (no link), taking from the graveyard (`grave_to_hand` is not a draw), stealing from a hand (Trong Thuy's Đầu lượt), `create_card`.
  - **Window.** The same chain window as `opp_effect`, raised from the same place (`push` -> `firableChainTraps`): every link, triggered ones included (Bị phá, Xuống mộ, Đầu lượt, Cuối lượt, Rời sân, Tiêu diệt...), opens it when labelled, not only activations, as `opp_effect` already does. A side never answers its own link; set this turn never fires.
  - **One card, both triggers.** No data can load one (a trap lists one effect; the only pair is `attacked` + `opp_effect`). The engine still handles it: one `trap:<zone>` option, fired as `opp_effect` when that gate is open, else as `opp_draw_effect`; the trap's link carries the trigger it fired with.
  - **Result.** The `opp_effect` keys plus `opp_mill = 1..5` (Lua API v70, also valid for `opp_effect` and `from_hand`): the trap owner's opponent mills that many from the top (`Game.millTop`, the `mill_opp` path: public `mill` events, Xuống mộ fires, a short deck mills what it holds, milling never loses). The trap's link resolves before the link it answered, so a draw below reads the new top; if the mill emptied the deck, that draw then loses by `RUL-032`.
  - **Bottomless Well** (`bottomless_well`, MYT 116, rare trap, no faction): no gate; `on_trigger` returns `{ opp_mill = 3 }`. UI: the existing lines read "<ai> kích hoạt bẫy Giếng Không Đáy", "Hiệu ứng Giếng Không Đáy …", then one "<ai> đưa <lá> từ deck xuống mộ" line per milled card; the trigger chip is the keyword (colour `keyword.opp_draw_effect`).
- **Nullify** (`EFX-055` card 9): the other shared `opp_effect` trap. No gate, so any link opens its window; it negates, then the answered link's controller draws 1 (`opp_draw`). See the v50 bullet in the Lua API.
- **UI and agent.** `DecisionDialog` "Phản hồi hiệu ứng" names the answered link from `view.chain`; `ChainStrip` shows the open chain, newest marked (only the newest link is a live region, `WEB-027`); an answering trap stays face up in its zone and flies to the graveyard when its link resolves or is negated; log lines "<card> vào chuỗi (mắt N)" and "Mắt N (<card>) bị vô hiệu"; the waiting hint names no card. The prompt (`claude.md.tmpl`) and the `play` description cover `choose:trap:<slot>` / `choose:skip` and still forbid naming the agent's own face-down trap.

## DEF changes and the four Lạc Hồng cards

`EFX-059`.

- **Engine.** A defending value is `max(effectiveDEF + Khi tấn công TargetDEF + trap TargetDEF, 0)` with `effectiveDEF = card.def + DEFBonus + active mods`, capped at 99. ATK mods add into `effectiveATK`.
  - Views carry `def_bonus`, `def_aura` (active mods' DEF, capped so card + bonus + aura <= 99) and `mods` (`[{atk?, def?, until_turn}]`); `atk_aura` includes active mods' ATK.
  - A timed mod belongs to the unit (see the Lua API).
  - The effect stance change emits `change_stance` with `detail` `effect`.
- **Cards** (`data/cards/myt.yaml`, MYT nos 6-9, faction `lac_hong`, no limits entry):
  - **Saint Giong** (`saint_giong`, legendary 1/1): Đầu lượt, `+2 ATK +2 DEF`, at most +8 in total per stat (`min(2, 8 - bonus)` through `ctx.bonus()`). **Every legendary carries a `fullart` printing** (same image as `normal`; owner rule, checklist line in `docs/card-design.md`).
  - **Golden Bamboo** (`golden_bamboo`, common instant): a public pick over own Phe Lạc Hồng units; `boost` +3 ATK, +5 when the unit has no attached equip (`equipped`), `lasts = "turn"`. Its gate needs a Phe Lạc Hồng unit.
  - **Fifty Up, Fifty Down** (`fifty_mountains_fifty_sea`, epic instant): one public step per own unit in slot order, tokens included (step id `u:<slot>`, options `up` / `sea`), no skip. `up` is `set_stance(defense)` + `boost` +3 DEF `lasts = "opp_turn"`; `sea` is +2 ATK `lasts = "turn"`. The next occupied slot is offered from `on_choice`.
  - **Rising Mountain** (`rising_mountain`, rare trap): `attacked`; `can_trigger` needs a target; `on_trigger` returns `target_def = 3`, or `cancel = true` when the target is Sơn Tinh.
- **Owner decisions:** buffs fold into the "+N" pill with the duration in the detail; Thánh Gióng has no limit.
- ⚠️ Builder calls awaiting the owner: the English name of no 8 is "Fifty Up, Fifty Down" (the loader caps `name` at 30 chars); `names_test.go` accepts a digit-led `name_vi` word.
- **UI.** The "+N" pill carries ATK and DEF gains separately; the detail reads "DEF 7 (4+3)" and, from `view.turn`, notes each timed mod (`modNotes`: "lượt này" / "đến hết lượt đối thủ"; detail panel only). Log lines add "(lượt này)" / "(đến hết lượt đối thủ)" on a timed buff, and "<card> chuyển sang thế Phòng thủ (hiệu ứng)" (the event has no source card).
- DEF from an environment is `EFX-066` (Hung Temple), DEF from an equip `EFX-061` (see the Lua API v53 / v54 bullets).

## Battle-destroy traps and Promise

`EFX-064`.

- **The window** (`openBattleDestroyWindow`, `internal/engine/battle_destroy_trap.go`; modelled on the summon window). It opens at the end of a battle's `values` step, for the owner of a monster that battle **really destroyed**, when the monster that destroyed it is still the same `*Unit` in its slot and the game is not over.
  - Either seat: a defender's owner in the opponent's turn, and an attacker's owner **in its own turn** when its attack loses (owner decision Q2).
  - It lists the owner's firable traps (face down, set in an earlier turn, trigger `ally_battle_destroyed`, a loaded script, `can_trigger` true). None: nothing changes.
  - Some: a **private** `window: "trap"` decision (decider = the destroyed monster's owner, trigger `ally_battle_destroyed`, card = the blank trap card, options `trap:<zone>` + `skip`), so the 45 s human timeout, the WS deadline and `wait_for_my_turn` work unchanged. No `declare` event.
  - A fired trap is link 1 of a chain (an `opp_effect` trap may negate it).
- **Order** (owner decision Q3): after the battle damage and after the destroyed monster reached the graveyard, **before** the victim's Bị phá / Xuống mộ and before the attacker's Tiêu diệt, `after_attack` and Thu hồi.
  - The decision stops the advance: those queued triggers and the rest of the attack (`pending`) wait untouched and run after the answer.
  - If the trap destroys the killer, its Bị phá / Xuống mộ run first (depth first), then the victim's. The killer's queued Tiêu diệt finds its unit gone and does nothing.
- **When it opens nothing** (owner decisions): a **tie** (both destroyed) (Q1); a **Bất tử save**, for the saved side (Q4); after lethal battle damage; in the set turn; a destroy that is not a battle one (effect, Tự huỷ, Hiến tế, an equip's own destroy).
  - ⚠️ **Builder call, awaiting the owner:** a tie where Bất tử saved one side opens the window for the side that died, since it was really destroyed by a surviving monster. Revert to "any tie opens nothing" if Q1 meant that.
- **Results.**
  - `destroy = "killer"` runs `destroyByEffect` on the killer if it is still the same unit and the game goes on: **Arcane Ward keeps it** with a `ward` event, and Bất tử never saves it. `{}` does nothing.
  - `destroy = "attacker"` in an `attacked` trap: with `cancel`, the cancel comes first, then the attacker is destroyed if still in its slot. Alone, the attacker is destroyed and the attack is not resumed once it is gone. The attacker's Bị phá drains at the next checkpoint.
  - ⚠️ `destroy = "attacker"` alone against a warded attacker leaves it in place, and **the attack then resolves normally** (builder call).
- **Promise** (`promise`, no 10, rare trap, Phe Lạc Hồng, no limit; script `data/cards/effects/promise.lua`): `on_trigger` returns `{destroy = "killer"}`, no gate. Owner decision Q5: only Promise ships; Táo Độc (`CRD-017`) and Thiên La Địa Võng (`CRD-016`) ship with their factions.
- **UI.** `DecisionDialog` "Phản hồi quái bị phá" names "<victim> bị <killer> phá" (`battleDestroyLine`, `ui/src/utils/battleDestroy.ts`, from the last `attack` event and the last own `destroy` event, skipping a destroy with a zone, which is an equip's). The table hint names no card. No new event.
- **Agent.** The prompt (`claude.md.tmpl`) and the `play` description cover the window (`choose:trap:<slot>` / `choose:skip`, private; it can open in the agent's own turn) and still forbid naming the agent's own face-down trap, Promise included.

## Turn wards: Guardian Veil and Warding Charm

`EFX-055` cards 3 and 4.

- **Engine flags.** `Game.wardDestroy [2]int` and `Game.wardDamage [2]int` hold the turn a ward fired in, per owner (0 = none; `internal/engine/wards.go`: `WardDestroy`, `WardDamage`, `setWard`, `destroyWarded`, `damageWarded`).
  - A ward is active while `g.turn <= flag`: it lasts through the turn it fired in and needs no reset (a ward fired in the opponent's turn is gone at the owner's next turn).
  - `trapWard(res)` returns "" for an unknown kind or a result that also cancels, redirects, changes `target_def` or destroys.
- **No destroy.** `battleDestroy` (`battle.go`) checks it **before** Bất tử, so a kept unit spends no save. `destroyByEffect` (`field_spells.go`) checks it **after** the equip immunity (when both apply, only the equip's `ward` event goes out). That covers Cataclysm, the summon-trap and attacked-trap destroy results and Promise's killer destroy.
- **No damage.** `takeDamage` (`battle.go`, behind `damageFrom`), the one function behind battle damage, `ctx.damage` and a Nightmare Room's extra (`EFX-089`). An amount of 0 is not warded (the usual `damage` 0 event, no `ward` event). A warded effect hit gets no Nightmare Room extra.
- **Untouched.** HP costs (`pay_hp`, the summon HP cost, continuous upkeep subtract `g.hp` directly). Tự huỷ, Hiến tế, Thu hồi and any return to hand still remove the unit.
- **A kept unit is not destroyed:** no `destroy` event, no Bị phá, Xuống mộ or Tiêu diệt, no battle-destroy window, no Bất tử save spent; `battleDestroy` reports it like a save. Nothing is kept once the game is over.
- **When set.** In the trap's link `resolve`: `answerTrap` (`trap.go`) calls `g.setWard(owner, trapWard(res))` before the attack resumes, so the ward covers that battle; `answerChain` (`chain.go`) sets it beside `Negate`, before the answered link resolves. A negated ward trap sets nothing. `BattleDestroyResult` and `SummonTrapResult` carry no ward.
- **Events and views.** Event `ward` is reused:
  - destroy ward `{player = owner, card, slot, detail "turn"}` when a unit is kept;
  - damage ward `{player = victim, amount = prevented, detail "damage"}` with **no card and no slot**;
  - Arcane Ward's equip immunity keeps its `ward` without detail.
  - `SideView.wards` (`["destroy", "damage"]`, omitted when none) is the same for both seats.
- **Cards** (`data/cards/basic.yaml`, no faction, rare, no limit; each lists `attacked` and `opp_effect` with the same text):
  - **Guardian Veil** (`guardian_veil`, no 64): "Lượt này, quái của bạn không bị phá huỷ." Returns `{ward = "destroy"}`.
  - **Warding Charm** (`warding_charm`, no 65): "Lượt này, bạn không nhận sát thương." Returns `{ward = "damage"}`.
- **Owner decisions:** the card fires on any opponent link (`opp_effect`) as well as on an attack; Guardian Veil covers battle and effect destroys, Warding Charm battle and effect damage, HP costs excluded; until the end of that turn; with Guardian Veil the attack still happens (the unit stays, damage applies), both cards together stop both.
- **UI.** `PlayerStrip` shows one pill per active ward (`DuelTable` passes `me.wards` / `opponent.wards`); `describeEvent` has a destroy line (detail `turn`) and a damage line (`amount`); `boardEffects` is unchanged (a damage ward has no slot).
- **Agent.** The prompt (`claude.md.tmpl`) says Guardian Veil keeps monsters from being destroyed this turn but Hiến tế, Tự huỷ or Thu hồi (trả về tay) still take a monster off the field. The `play` description names two-trigger traps.

## Battle Mage

`EFX-028`.

- `per_turn`. `can_activate` is `not ctx.attacked` (either stance, turn 1 allowed: owner decision).
- `on_activate` is `ctx.damage(2)` to the opponent (it can win the game), then `ctx.end_attacks()` (no attack that turn, extra attacks cleared).
- Log: "<dealer> gây N sát thương (<card>)".

## Wolf Pup and Stone Golem

`EFX-030`, `EFX-031`. Both are Bị phá and use existing API only.

- **Wolf Pup:** a **private** one-step decision (owner decision): `summon` / `skip`; the engine's public slot and stance steps follow (`WEB-023`). It summons another Wolf Pup from the deck with `summon_card` (the deck reshuffles).
  - The step opens whenever a slot is free, even with no pup left in the deck (then only `Bỏ qua`), so opening it tells the opponent nothing. The `has_card` check lives in `choice_options`, because it works only in private-decision hooks.
  - Hiến tế and discard do not trigger it.
- **Stone Golem:** **compulsory**, no decision. Two `rubble_token` (Rubble 0/2) in defense; the owner picks each slot in the engine's slot step (owner decision, `WEB-023`). The Golem's own slot counts; one free slot gives one token. The token vanishes when destroyed.

## The eight ready faction cards and related cards

`EFX-032`..`EFX-035`, cards no 26-33. The faction items stay open in `TODO.md`; only these cards are done. The one engine change is `faction` on `ctx.own_field()` (owner chose option (a)).

- **Dragon Matriarch** (6/7 epic, dragon, Hiến tế 1; `per_turn`): a **private** one-step decision, `hand` ("Từ tay") / `deck` ("Từ deck") while `has_card` says the zone holds a Dragon Egg, plus `skip`; the engine's slot step follows (`WEB-023`), the stance is fixed. `summon_card` puts the Egg in defense (a deck take reshuffles).
  - The step opens whenever a slot is free, even with no Egg (then only `Bỏ qua`), so the opponent learns nothing.
  - `can_activate` is `#ctx.own_field() < ctx.max_field()` (a free slot; `free_slots` is not available in a gate, and the Matriarch itself counts). With a full field `activate:field` is not in `legal` and no use is spent (owner decision).
- **Fire Dragonkin** (5/2 common, dragon; `kill`): `ctx.damage(2)`.
- **Thornbush** (0/5 common, forest; `destroyed`): `ctx.damage(2)`. Hiến tế and an End-phase discard do not trigger it.
  - Both damage effects are dropped when the battle damage already ended the game.
- **Goblin Elder** (2/4 rare, goblin; `per_turn`): the gate and the public decision read `own_field()[i].faction == "goblin"`. The Elder lists itself, so the gate needs **more than one** own Goblin; a token (faction `""`) or a faction-less card never counts. One `slot:<n>` option per other Goblin (label = the card name) plus `skip`; `ctx.sacrifice(slot)` then `ctx.draw(ctx.owner, 1)`.
- **Forest Cleric** (2/3 common, forest; `per_turn`): `can_activate` is `owner_hp() < max_hp()` (as Forest Guardian); `ctx.heal(2)`, no decision.
- **Forest Rain** (common, forest instant, `cast`): `can_cast` is HP below the maximum (owner ruling: a spell is never cast for nothing); `ctx.heal(4)`. A spell may carry a faction (Ancient Forest does too).
- **Knight's Page** (2/2 common, knight; `destroyed`): Wolf Pup's one private step, with `squire` from the deck.
- **Cavalier** (5/3 rare, knight; `attack`): Elf Archer's `on_attack`, `{ target_def = -3 }`.
- **Knight's Shield** (no 34, `EFX-047`): Trang bị that grants Khiêu khích to a Phe Hiệp sĩ unit.
- **Sylvan Sovereign** (no 38, `EFX-045`, legendary Rừng monster, Hiến tế 2; `heal`): the opponent loses the HP you just healed, no cap; two add up. A heal turned into damage by the opponent's Bitter Fruit (`EFX-090`) is not a heal: it never fires.
- **Goblin Village** (no 36, `EFX-044`, epic Môi trường, Phe Goblin, `per_turn`): `activate:env` opens a public `pick` of `summon` / `destroy` / `skip`.
  - `summon` is Goblin Queen's private steps minus King and Queen.
  - `destroy` picks an own Goblin (`sac:<slot>`, labelled "<name> (ô N)"), then an opponent spell; the sacrifice happens only when the spell is picked.
- **Dragon Scale Armor** (no 39, `dragon_scale_armor`): Trang bị, Phe Rồng only, Bất tử 1.
- **Dragon Heart** (no 40, `dragon_heart`, instant): a **public** pick of an own Dragon Whelp, +1 Trưởng thành via `add_counter`. Gate: a Whelp on the field. No skip; the spell is spent even at the counter cap.
- **Goblin Axe** (BAS 20, `goblin_axe`): Trang bị, Phe Goblin only; +2 ATK for each other Goblin monster on the equipped unit's side, at most +4 (`CRD-031`: equip data `per_ally: {atk, max, faction?}`, `EquipStats.PerAlly`, read live in `spellBonus`; a token has no faction, so it never counts). Before `CRD-031` it was a flat +2, a Goblin-only Iron Sword.
- **Goblin Rally** (no 42, `goblin_rally`, instant): castable only with no own monster on the field. Up to two **private** steps, each picking a Goblin from the deck (not King/Queen), placed in defense in the slot its owner picks (`WEB-023`). Each step can be skipped; skipping the first ends the effect. The Goblin id list lives in the script and is pinned by a test.
- **Knighting Ceremony** (no 43, `knighting_ceremony`, instant): a **public** pick of Thiện or Ác on an own Squire. Gate: a Squire on the field. No skip; spent even at the cap.

## Baby Goblin and the on-summon trigger

`EFX-039`.

- Trigger `summoned` ("Khi được Triệu hồi thường"): only a Triệu hồi thường fires it, after the existing summon order (the `effect` event with `detail` `summoned`, then `on_summoned`). A Triệu hồi ĐB, a token or any effect placement never does.
- **Baby Goblin** (`baby_goblin`, no 37, 1/1 common Goblin): Dragon Egg's three private steps (source, slot, stance, optional `Bỏ qua`) summoning another Baby Goblin from hand or deck with `summon_card`.
  - The step opens while a slot is free even with no other Baby Goblin anywhere, so the opponent learns nothing.
  - The pup it places is a Triệu hồi ĐB, so it never chains: each Baby gives exactly 2 bodies (owner decision).
- The turn-start trigger is `turn_start` (`EFX-050`, Goblin Drummer).

## Tiêu diệt

`EFX-004`.

- A card with a `kill` effect runs `on_kill` only when **the monster attacks and the battle destroys the defender while the attacker survives**. Never on a direct attack, a tie (both destroyed), or while defending. A token victim counts.
- **Order:** battle -> the defender's Bị phá then Xuống mộ -> the attacker's Tiêu diệt (`effect` event with `detail` `kill`, then `buff`) -> `after_attack` self-destruct.
- Legendary Dragon: Hiến tế (2), "Tiêu diệt: +1 ATK."
- **UI** shows the effective ATK `card.atk + atk_bonus + atk_aura` (`unitBonus`; display only; `atk_aura` is the Trên sân bonus, `EFX-007`): on the table with a separate "+N" pill (never read as a sum), in the detail as "ATK 11 (9+2)"; screen readers hear "11, cộng 2 ATK".

## Summon costs and self-destruct

`RUL-005`.

- **Card YAML** (cards only, never tokens): `cost: {sacrifice: 1-3, hp: 1-99}` and `self_destruct: [after_attack | own_turn_end | opponent_turn_end | hand_empty | targeted]` (distinct, non-empty).
- **Shipped prices** (the owner sets them): Legendary Dragon Hiến tế 2; Elite Swordsman and Dark Knight Hiến tế 1 (`EFX-015`); Dragon Whelp Hiến tế 1; Ancient Guardian Hiến tế 1 (`EFX-027`); Phoenix Warrior Hiến tế 2; Goblin Queen Hiến tế (1 Phe Goblin) (`RUL-009`, `CRD-005`).
- **HP cost** is legal only when HP > cost. It never ends the game and is not damage.
- **Sacrifice** takes any own monsters, tokens included, unless `cost.sacrifice_match: {name | contains | faction}` (`RUL-009`) limits the legal sets to matching monsters.
  - Exactly one key; text 1-40 chars trimmed, or a faction id; needs `sacrifice`; same match as Hiện diện.
  - Tokens count for a name match, never for a faction.
  - Shown `Hiến tế (1 tên có "Goblin")` / `Hiến tế (1 "X")` / `Hiến tế (1 Phe Goblin)` (a name reads bare, a name part as `tên có`, as Hiện diện).
- **Environment sacrifice weight** (`RUL-014`): `environment: {sacrifice_weight: {id, weight}}` (`engine.SacrificeWeight`; weight 2-`MaxSacrificeWeight` (3); `id` must name a monster card of the pool, a load error otherwise).
  - While it is **its owner's** environment, each of the owner's field monsters with that card id (never a token) counts `weight` toward a Hiến tế cost (`sacrificeWeight`). The opponent's environment never weighs your units.
  - `sacrificeSets` lists only **minimal** sets: total weight >= the cost and dropping any one unit falls short (so a weight-2 unit pays Hiến tế 1 alone, the extra point lost). Ordered by size then lexicographic, which with every weight 1 is the plain `combinations` order. `sacrifice_match` and Hiện diện still filter first.
  - Dragon Sanctuary (no 45, `dragon_sanctuary`, epic Môi trường Phe Rồng): +1 ATK to Phe Rồng; Dragon Egg weighs 2.
  - UI: the menu label shows the printed Hiến tế (`costSuffix`); the hint reads `Chọn quái để hiến tế (cần N vật hiến tế)` when a set can be smaller than the cost; a choice completes when it equals a legal set.
- **Card-level sacrifice weight** (`RUL-019`): a monster's `cost: {sacrifice: N, sacrifice_weight: {name | contains | faction, weight}}` (match parsed like `sacrifice_match`; `weight` 2-`MaxSacrificeWeight`).
  - Load error without `sacrifice` >= 2, with `sacrifice_match` or `sacrifice_all`, or for a weight out of range.
  - Sets `Cost.SacrificeWeight` (`*engine.MatchWeight{Match, Weight}`, JSON `sacrifice_weight: {match, weight}`): each own monster it matches (never a token, whatever its name) counts `weight` toward **this card's** cost only.
  - `sacrificeWeight(p, slot, card)` takes the larger of the environment weight and the card weight (never the product). `sacrificeSets` stays the one listing path.
  - Lac Long Quan (MYT 17, legendary 8/7 Phe Lạc Hồng, Hiến tế 2 with Phe Lạc Hồng counting 2; Trên sân grants every other own Phe Lạc Hồng monster +1 ATK): one Lạc Hồng monster pays alone, any two others pay, and a Lạc Hồng + another pair is never listed.
  - Shown `Hiến tế (2; quái Phe Lạc Hồng tính 2)` / `Sacrifice (2; a Lac Hong faction monster counts 2)` (`costSuffix`; factiondoc `factionDocCost`).
- **Named sacrifice** (`RUL-016`): `cost: {sacrifice_all: [{name|contains|faction}, ...]}` (1-3 entries, each parsed like `sacrifice_match`). It replaces `sacrifice` and `sacrifice_match`; a load error with either.
  - Sets `Cost.SacrificeAll` (a `*[]Presence`, so `Cost` stays comparable; read it with `Cost.Requirements()`) and `Cost.Sacrifice` = its length.
  - A set is legal only when each requirement takes a **distinct** unit it matches (`fillsRequirements`, every assignment tried). Sacrifice weights do not apply to it.
  - UI: the cost reads `Hiến tế (1 "A" + 1 "B")`; the sacrifice step hint spells out the requirements.
- **Chỉ Triệu hồi thường** (`RUL-016`): `no_special_summon: true` (monsters only; `engine.Card.NoSpecialSummon`, served as `no_special_summon`) makes `summon_card` and `summon_self` refuse the card (`ErrBadSummon`, a script error), so it reaches the field only by a Triệu hồi thường. UI flag chip `Chỉ Triệu hồi thường`, explained by the `normal_summon` term (no keyword of its own).
- **A named way in** (`EFX-093`): `special_by_tag: <tag>` (monsters only; a load error unless beside `no_special_summon`, with `summon_to` or `summon_by_tag`, or with an unknown tag; `engine.Card.SpecialByTag`, served as `special_by_tag`) lets a `summon_card` (long or short form) **run by a card carrying that tag** Special Summon the monster (`specialSummonRefusal` reads the source card's tags). Every other Special Summon still refuses it: `summon_card` of any other card, `summon_self`, trap and hand-trap summons, revives (Blood Resurrection's gate still skips it: `grave_cards` keeps `no_special_summon`). Its Normal Summon is unchanged. UI chip and faction doc line `Chỉ Triệu hồi thường, hoặc Triệu hồi ĐB bằng lá <tag label>`. Card: Knight Commander (`special_by_tag: oath`).
- **Oath of Two Blades** (`oath_of_two_blades`, BAS 51, epic instant, Phe Hiệp sĩ, tag `oath`): gate HP above 5, an Elite Swordsman and a Dark Knight each in the hand or on the field, a Knight Commander in the hand or deck, and a slot (free now, or a field material). `cost` pays 5 HP and calls `skip_battle` (both before the link, so a negated cast still paid them). The resolution sends the materials to the graveyard (a field copy by `ctx.sacrifice`: Xuống mộ fires, no Bị phá; a hand copy by `ctx.discard`), then the Commander comes by the short-form `summon_card` (public slot and stance steps) as a Special Summon: no Khi được Triệu hồi thường, its Trên sân aura as usual. Steps, all private: a material step opens only while the **field** holds that material (options `slot:<n>` per field copy, plus `hand` when the hand holds one; with a full field the hand copy is offered only while the other material is on the field to free a slot); without a field copy the hand copy goes without a step, discarded in the next step's answer. The Commander step (`hand` / `deck`) **always** opens, even with one option, like the trap `summon` source step, so whether it opens never tells the opponent what the hand or deck holds. With nothing to take a step lists only `skip`.
- **Knight Commander** (no 46, `knight_commander`, legendary 9/8 Phe Hiệp sĩ): `sacrifice_all` Elite Swordsman + Dark Knight, `no_special_summon`, Khi tấn công −2 ATK / −2 DEF (Dark Knight's before `CRD-021`) and Trên sân +1 ATK to the others (Elite's).
- The new card may take a slot that is empty after the sacrifices. Still one summon per turn.
- **Action ids:** `summon:<hand>:<slot>:<stance>` or `summon:<hand>:<slot>:<stance>:<s1>,<s2>` (`Action.sacrifice`). Listing order: hand, sacrifice set, slot, stance.
- **Apply order:** hand -> HP paid (`cost` event) -> sacrificed leave the field (`sacrifice` events, no `destroy`) -> new card placed (`summon`) -> sacrificed go to the graveyard, firing Xuống mộ only.
- **Self-destruct** emits `self_destruct` (`Detail` = condition), then `destroy` (Bị phá then Xuống mộ, no HP loss). Timing:
  - `after_attack`: after the attack, also when the target self-destructed on `targeted`;
  - `own_turn_end` / `opponent_turn_end`: at End phase start, before the discard (the End phase waits for their decisions);
  - `hand_empty`: once after each action, summoning the last card included;
  - `targeted`: destroys before the battle; the attacker counts as attacked; no HP change.
- **Snapshot rule:** one snapshot of the field per check, walked in field order, current player first; checked only while the game is not over.

## End phase pause

- The End phase stops while any decision is open or queued, then waits for discards, and only then passes the turn.
- So `end_turn` does not always end in the opponent's `turn_start` within one apply: the `turn_start` arrives with the answer to the decision.
- The UI replay is driven by entry/state pairs, not by `end_turn`, so it needs no special case.

## Conceding

`RUL-023`; record in `docs/decisions.md` under `RUL-023`.

- **The action.** Id `concede` (`engine.ActionConcede`, type `concede`). `Apply` accepts it from either seat whenever `Game.CanConcede(p)`: the game is not over and it is past the coin toss's order choice (any phase, either seat's turn, while a decision, a chain or the opening step is open). It is **never in `LegalActions`**, so the UI menus and every timeout auto-play skip it; the agent's MCP `legal` appends it (`engine.ConcedeAction()`) while that list is not empty and `view.can_concede` is set.
- **Effect.** Event `concede` {player}, then `game_over` with `detail` `concede` and the other seat as winner, through the one `gameOver` path (decisions, chains, pending steps cleared; the opening step closed), so masking, the timers, the post-game review and `submit_lessons` behave as after any loss. Seed + log still replay a match.
- **Views.** `PlayerView.can_concede` (omitted when false).
- **UI.** `Đầu hàng` in the side panel's action row and the `Q` key open a confirm (`ConfirmDialog`, focus on Huỷ); log lines "<ai> đầu hàng" and "Hết ván: đầu hàng" (`game_over` details read "hết HP" / "hết bài" / "đầu hàng").
- **Agent.** The prompt's **Conceding** bullet: concede only when the loss is certain (lethal on board next turn with no answer, or a deck-out before any possible win); the `play` description names it. The banter chat reads "<ai> đầu hàng".
- **Guards:** `internal/engine/concede_test.go`, `internal/mcpserver/concede_test.go`, `TestPromptConcede` (`internal/agent`), `TestDescribeConcedeEvent` (`internal/chat`), the vitest `describeEvent` concede cases, stories `Pages/DuelPage` `ConcedeConfirm` / `ConcedeUnavailable`.
