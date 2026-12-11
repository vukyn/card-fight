# Card effect Lua API (v73)

Version history: each `vNN` change is recorded in `docs/decisions.md` under its item code.

Widening the API or the triggers, or opening `os`/`io`/a loader, needs an owner decision.

Scripts live in `data/cards/effects/` and run in the sandbox described in `CLAUDE.md` (`internal/effects`).
Rule mechanics referenced here (Mực nước, Khắc nhập, ownership, chains, wards, attack lock, continuous spells,
placement, cancelled attacks, effect destroys) are described in `docs/mechanics.md`.

## Context

- Scripts get no engine state, hand list, deck order or RNG.
- `ctx.owner` (0/1).
- `ctx.card`: a fresh copy of `{id, name, atk, def}`, never read back.
- `ctx.trigger` (string): the trigger this call runs for, in every hook including `on_field`; in a choice hook, the
  trigger that offered. A shared `on_activate` branches on it (`per_turn` vs `from_graveyard`).
  **API permissions key on the trigger**, not the hook name.
- `ctx.step` (string): the step of the decision, readable in `choice_options` / `on_choice`.
- `ctx.self_slot`: choice hooks only; the source unit's slot. Unavailable when the decision has no source unit
  (offers from `on_summoned`, `on_equip_destroyed`, an environment or a zone).
- `ctx.zone`: the 0-based zone in a continuous spell's zone hooks; nil elsewhere.
- `ctx.attacked` (boolean): in `on_turn_end` and `can_activate` (`EFX-028`); whether the unit attacked this turn.
- `ctx.event`: only in trap hooks (`can_trigger` / `on_trigger`), the `from_hand` hooks and `on_opp_special_summon`, nil elsewhere. See **Traps** and **Hand traps**.
- `ctx.is_opp_turn()` (v64, `RUL-030`; kept by owner decision 2026-12-07): read-only, every hook; true when the turn in progress is not the owner's. Night Owl's gate.
- Optional engine interfaces (`CastGate`, `TrapEffects`, `SummonEffects`, `HealEffects`, `TurnStartEffects`,
  `OppTurnStartEffects`, `EquipEffects`, `LeaveEffects`, `FieldEffects`, `BattleDestroyTrapEffects`,
  `SummonTrapEffects`, `ZoneEffects`) are type-asserted; absent = nothing fires, no event.

## Hooks and triggers

A card lists any number of effects, one per trigger (`EFX-017`); its one script defines one hook per listed trigger.
`choice_options` / `on_choice` must come as a pair.

A **negated** field monster (`EFX-080`, Silencing Seal / Royal Edict) runs none of its hooks while it stands:
`on_field` is not called (no bonus), `on_attack`, `on_kill`, `on_turn_start`, `on_turn_end`, `on_heal`,
`on_summoned` and the controller's turn start are not raised, and its `per_turn` activation is not listed (so
`can_activate` is not asked). Its leave hooks (`on_destroyed`, `on_graveyard`, `on_leave`) still run, and a
`from_graveyard` activation works from the graveyard. Equip hooks belong to the equip and still run.

| Trigger | Label | Hook | Card types |
|---|---|---|---|
| `destroyed` | Bị phá | `on_destroyed` | monster |
| `graveyard` | Xuống mộ | `on_graveyard` | monster |
| `kill` | Tiêu diệt | `on_kill` | monster; equip (CRD-022: when the equipped monster slays) |
| `turn_end` | Cuối lượt | `on_turn_end` | monster; continuous spell zone |
| `turn_start` | Đầu lượt | `on_turn_start` | monster, environment; continuous spell zone |
| `opp_turn_start` | Đầu lượt của đối thủ | `on_opp_turn_start` | environment; continuous spell zone (v65, `EFX-084`) |
| `controller_turn_start` | Đầu lượt của người điều khiển | `on_controller_turn_start` | monster only (v59, `EFX-077`) |
| `per_turn` | Mỗi lượt | `on_activate` (+ `can_activate`) | monster, environment, continuous spell zone |
| `from_graveyard` | Dưới mộ | `on_activate` | monster |
| `on_field` | Trên sân | `on_field` | monster |
| `attack` | Khi tấn công | `on_attack` | monster |
| `summoned` | Khi được Triệu hồi thường | `on_summoned` | monster only |
| `heal` | Khi hồi máu | `on_heal(ctx, amount)` | monster only |
| `leave` | Rời sân | `on_leave` | monster only |
| `cast` | Kích hoạt | `on_cast` (+ `can_cast`) | spell only (load error on a monster) |
| `equip_attached` | Khi gắn | `on_attached` | equip only |
| `equip_destroyed` | Khi quái được gắn bị phá | `on_equip_destroyed` | equip only |
| `attacked` | Khi bị tấn công | `can_trigger` / `on_trigger` | trap only |
| `opp_summon` | Khi đối thủ Triệu hồi thường | `can_trigger` / `on_trigger` | trap only |
| `opp_effect` | Khi đối thủ kích hoạt hiệu ứng | `can_trigger` / `on_trigger` | trap only |
| `opp_draw_effect` | Khi đối thủ kích hoạt hiệu ứng rút bài hoặc tìm bài | `can_trigger` / `on_trigger` | trap only, answers only a link whose line carries `draws: true` (v70, `EFX-086`; load error on monster or spell) |
| `ally_battle_destroyed` | Khi quái của bạn bị phá trong chiến đấu | `can_trigger` / `on_trigger` | trap only (load error on monster or spell) |
| `from_hand` | Từ tay | `can_trigger` / `on_trigger` | monster only, runs from the hand (v64, `RUL-030`; load error on a spell or trap) |
| `opp_special_summon` | Khi đối thủ Triệu hồi ĐB | `on_opp_special_summon` | continuous spell only (v64, `EFX-082`) |
| `opp_third_summon` | Khi đối thủ Triệu hồi lá thứ 3 | `can_trigger` / `on_trigger` | trap only (v69, `EFX-078`) |

Xuống theo quân (`follow_summon`, `CRD-040`) is **not** a trigger and runs no hook: it is card data the engine applies
(`docs/mechanics.md`), so it left the API at v73. A script cannot read, open or answer its decision.

### on_destroyed, on_graveyard, on_kill

- `on_kill`: may `draw`, `summon_token`, `add_atk`, the one-argument `add_counter`, `add_def`, `heal`, `damage`;
  **not** `offer`. On an **equip** (v57, `CRD-022`) it runs for the equip's owner when the monster it is attached to
  destroys a monster in battle and survives (after that monster's own Tiêu diệt), with no source unit: `ctx.equipped()`
  names the killer, and `add_atk` / the one-argument `add_counter` / `add_def` fail (no unit). The `effect` event carries
  the equip's `zone`. Nine-Spur Rooster draws 1.
- `on_destroyed` / `on_graveyard`: may `offer`, `draw`, `summon_token`, `heal`, `damage`, placement short forms.
- Firing order and conditions: see **Firing rules**.

### on_turn_end (`turn_end`, Cuối lượt)

- Runs at End phase start, after both self-destruct passes, for the **current** player's field units in slot order;
  tokens skipped.
- May not `offer`. `ctx.attacked` readable.

### on_turn_start (`turn_start`, Đầu lượt; `EFX-050`)

- Monsters and environments; a load error on any other spell or a trap.
- Runs at the owner's turn start, **after the draw and before Main 1**, for each of the current player's field units
  that lists it, in slot order. Tokens never. A unit an earlier hook removed is skipped. A deck-out loss comes first.
  Game over stops the rest and Main 1 never opens.
- Order: `draw`, then per unit `effect` (`detail` `turn_start`) and the hook, then `phase_start` `main1`.
- Foreign units (`RUL-021`): a unit's Đầu lượt also fires at its **owner's** turn start; owner's own field first,
  then the opponent's.
- Owner decisions: the owner's own turn start only. Powers = Cuối lượt's: `draw`, `summon_token`, the one-argument
  `add_counter`, `heal`, `damage`, `add_atk`, `add_def`, and the read-only getters. `offer` and every other acting
  call raise. No `ctx.attacked`. `take_random_opp_hand` is allowed here only.
- Engine: `engine.TurnStartEffects{OnTurnStart}`, `hookTurnStart`.
- Card: Goblin Drummer (`goblin_drummer`) `ctx.damage(1)`; also in Goblin Rally's id list.

### Environment turn starts (`EFX-071`)

- An environment's `effects` may list `per_turn`, `turn_start` and `opp_turn_start`. `opp_turn_start` on any
  other card is a load error. Colour `keyword.opp_turn_start`.
- After the current player's monster Đầu lượt links, `turnStart` raises the current player's environment's
  `turn_start`, then the opponent's environment's `opp_turn_start` (`raiseEnvTurnStart`).
- Each resolves only while that zone still holds the same card and the game is not over. Emits `effect`
  (`detail` = the trigger, `zone` `env`). Runs with no unit (slot -1).
- Đầu lượt's powers. With no unit, `add_atk`, `add_def` and the one-argument `add_counter` raise (engine and
  sandbox); `offer` raises.
- `owner` is the environment's owner: in `opp_turn_start`, `ctx.damage` hits the player whose turn starts (damage
  path: a damage ward stops it; it can end the game).
- Lua `on_opp_turn_start(ctx)`, `ctx.trigger == "opp_turn_start"`, ctx built as `on_turn_start`'s. Engine
  `engine.OppTurnStartEffects{OnOppTurnStart}`.
- Card: Flaming Mountains (`flaming_mountains`, environment, `environment: {atk: 1, faction: tay_du}`,
  `opp_turn_start` `ctx.damage(1)`).

### on_controller_turn_start (`controller_turn_start`, Đầu lượt của người điều khiển; `EFX-077`, v59)

- A monster's `effects` may list `controller_turn_start`; on any other card kind it is a load error (an
  environment, continuous spell, equip or trap lists its own triggers). Colour `keyword.controller_turn_start`.
- At each turn start, after the current player's monster `turn_start` links and before the environments'
  (`raiseControllerTurnStart`), every non-token unit **on the current player's field** that lists it fires, in slot
  order, **whoever owns it**: a foreign unit (`RUL-021`) fires at its controller's turn start, never its owner's.
  The link's controller is the field's player; the hook's `owner` (and `ctx.owner`) is the card's owner. A foreign
  unit runs with no unit (slot -1), like a foreign `turn_start`.
- Đầu lượt's powers, plus **`ctx.lose_hp(n)`** (only here; integer 1-9): the unit's **controller** loses n HP
  through the damage path (`damage` event with the source card, `hp_zero`, game over; a damage ward stops it). Not a
  cost. Returns the HP lost in total (v68, `EFX-089`: any Nightmare Room extra included). Anywhere else `lose_hp` is a script error. Engine
  `engine.ControllerTurnStartEffects{OnControllerTurnStart}`, `EffectAPI.LoseHP`.
- Card: Molten Giant (`molten_giant`, BAS 71): `ctx.lose_hp(2)`.

### on_activate and can_activate (`per_turn`, `from_graveyard`)

- Run only when the owner plays `activate:field:<slot>`, `activate:grave:<idx>`, `activate:env` or
  `activate:zone:<n>` (see `docs/mechanics.md`).
- `can_activate(ctx)`: optional gate on a `per_turn` effect (a script error on a card without one). Returns a
  boolean; an error or non-boolean counts as false (logged, rate-limited). While false the action is not legal.
  Read-only.
- `offer` allowed. `own_field()` / `opp_field()` readable in **every** `on_activate`, units and zones alike
  (owner decision).

### on_summoned (`summoned`; `EFX-039`)

- Monsters only; a load error on any other card type.
- Runs only for a Triệu hồi thường (`summon:*`), never for Triệu hồi ĐB, a token or an effect placement.
  Order: the existing summon order, then `effect` (`detail` `summoned`), then the hook.
- May `offer`, `draw`, `summon_token`, `heal`, `damage`, `create_card`, placement short forms. Not `add_atk`,
  `add_counter`, `pay_hp`, `sacrifice*`, long-form `summon_card` / `summon_self`.
- An offer from it carries no source unit, so `ctx.self_slot` is unavailable in its choice hooks.
- Engine: `engine.SummonEffects{OnSummoned}`.

### on_heal (`heal`; `EFX-045`)

- Monsters only. `on_heal` without a `heal` effect, or the reverse, is a load error.
- Runs for each own non-token unit that lists it, in slot order, after every heal of its owner that gained at
  least 1 HP: `effect` event (`detail` `heal`), then the hook. A heal of 0 fires nothing (no loop). Stops at game over.
  A heal turned into damage by the opponent's Bitter Fruit (`EFX-090`) gained nothing, so it fires nothing.
- `amount` = HP actually gained.
- Only `ctx.damage` acts. Read-only getters answer (`owner_hp`, `max_hp`, `max_field`, `hand_count`,
  `spell_cards`, `counter`, `free_slots`). Everything else raises, `heal` included.
- Engine: `engine.HealEffects`. Card: Sylvan Sovereign (the opponent loses the HP you healed; two add up).

### on_leave (`leave`, Rời sân; `RUL-021`)

- Monsters only. A load error without the hook, or the reverse. `TriggerLeave`, `engine.LeaveEffects{OnLeave}`.
- Runs after the unit left the field by **any** path, for the card's **owner**.
- Powers of `on_destroyed` except `offer`: `draw`, `summon_token`, `heal`, `damage`, getters.
- A Bất tử save is not a leave. A token never fires it.

### on_field (`on_field`, Trên sân; `EFX-007`)

- A **continuous** effect. Never fires, emits no event. The engine calls it (`engine.FieldEffects`) **whenever it
  reads that unit's ATK** (battle and every view).
- Returns one of:
  - an integer 0-99 (the unit's ATK bonus);
  - `{self = n, others = m}`, **both keys required**, each 0-99; `others` goes to every other unit on the owner's
    field;
  - with `grants` (1-4 entries) beside `self` / `others`, each of those optional. Without `grants`, `{self}` or
    `{others}` alone is invalid;
  - `{ self_def = n }` (0..99): DEF for the source unit only, read live and added to `def_aura`. Alone, or beside
    `{self, others}` (both or neither) or `grants`.
- `grants` entry: `{ to, atk?, undying? }`. `to` is one of `{ faction = id }`, `{ token = true }`,
  `{ names = {..} }` (1-6 exact names) or `{ name = "..." }`. `atk` 1-99 and/or `undying` 1-9, at least one.
  Reaches **only other own units**, never the source. Granted ATK lands in `atk_aura`, granted Bất tử in
  `undying_bonus`, read live (a granted Bất tử follows its source). Engine: `engine.AuraTarget{Presence; Token;
  Names}`, `AuraGrant{To, ATK, Undying}`, `FieldBonus.Grants`, `grantsFor`, read in `atkAura` and
  `effectiveUndying` (`EFX-056`).
- Any other shape, any invalid entry, a script error or the deadline: logged with the card id, counts as 0.
  Errors log at most once per card per minute (`fieldLogEvery`).
- Read-only: `draw`, `offer`, `summon_token`, `summon_card`, `add_atk` and `has_card` raise. `has_card` because the
  aura is public on every view and must never depend on a hidden hand or deck (`effectAPI.HasCard` also answers false).
- Tokens never give an aura but do receive `others`. Several sources add up.
- Views: `atk_aura` (own `self` + `others` of every other own Trên sân unit; omitted when 0), capped so
  `card.atk + atk_bonus + atk_aura` is always the ATK battle uses. No event when it changes.

### on_attack (`attack`, Khi tấn công; `EFX-019`, `EFX-022`)

- **Read-only**: `draw`, `offer`, `summon_*`, `add_atk`, `pay_hp`, `grant_extra_attack` raise.
- Returns `{target_atk = n, target_def = m}`, each -9..0; missing = 0. Any other shape or error: no change,
  logged at most once per card per minute.
- Applied to the **target's effective ATK/DEF in that battle only** (floor 0, never stored). Not on a direct
  attack, not when the target self-destructs on `targeted`.
- Order (`RUL-018` Order change 4): `attack` event, then `effect` (`detail` `attack`, carries `mod`), then battle.
  A negated Khi tấn công gives no modifier.
- Cards: Dark Knight (-1/-1), Elf Archer (`target_def = -3`), Cavalier, Knight Commander.

### Spells: on_cast and can_cast (`cast`; `RUL-011`)

- `on_cast` may `draw`, `offer`, `summon_token`, `heal`, `pay_hp`, placement short forms, `own_field()` /
  `opp_field()`, `create_card`, `destroy_all_monsters`, `skip_battle`, `reveal_top`, and `damage` (v60, `EFX-088`:
  Fireball, Volcanic Burst; not in `can_cast` or `cost`).
- `can_cast`: optional read-only gate (`engine.CastGate`). `draw`, `summon_token` and `free_slots` raise;
  `own_field()`, `deck_cards` and (v71) `has_card` answer. An error or non-boolean counts as false. No `can_cast` = castable. `can_cast` without a
  `cast` effect is a load error.

### Equips: on_attached and on_equip_destroyed

- An equip may list `equip_attached` and/or `equip_destroyed`. Any other trigger on an equip is a load error.
- `on_attached(ctx)` (`equip_attached`, Khi gắn; `EFX-061`): fires once when the equip's cast has resolved onto
  its monster; never on a negated cast, never after game over. Runs like `on_equip_destroyed`: `offer`, `draw`,
  `summon_token`, `heal`, `damage`, short-form `summon_card`; the rest raise naming `on_attached`.
  `own_field()` is not allowed there.
- `ctx.equipped()`: `{id, name, faction, slot}` of the equipped unit (`faction` `""` for a token). In
  `on_attached` and the choice hooks of a decision it opened; nil elsewhere, and nil once the unit left or another
  unit took the slot (the engine carries an `equipSource` through offers and the open decision).
- `on_equip_destroyed(ctx)` (`equip_destroyed`; `EFX-048`): runs when the equipped monster is destroyed through
  `g.destroy` (battle, Tự huỷ, Goblin Trap's destroy). Never on a Bất tử save, Hiến tế, Thu hồi / return to hand,
  the equip leaving alone, or after game over. Its ctx is built as for `on_destroyed` (hook name `on_destroyed`,
  `ctx.trigger == "equip_destroyed"`): may `offer` (no source unit), `draw`, `summon_token`, `heal`, `damage`;
  everything else raises. Engine: `engine.EquipEffects{OnEquipDestroyed}`, `leaveField`'s `onEquip` callback.
- Wedding gifts (Nine-Tusk Elephant, Nine-Spur Rooster, Nine-Mane Horse, `offering` tag): `on_attached` only checks
  `ctx.equipped().id` (Son Tinh / Thuy Tinh) and offers a private step. The public gates (Mi Nuong already on the
  field, no free slot) run in `choice_options`, where an empty list drops the offer silently. The step lists
  `hand` / `deck` only while that zone holds Mi Nuong, plus `skip`, and always opens otherwise, so it reveals nothing.

### Traps: can_trigger, on_trigger, ctx.event

- `on_trigger` is required for a trap effect. `can_trigger` is an optional gate (a load error without the trap
  effect). Both are **read-only**: `draw`, `offer`, `summon_*`, `add_atk`, `heal`, `damage`, `pay_hp`,
  `sacrifice*` and `destroy_spell` raise. `owner_hp`, `max_hp`, `max_field`, `spell_cards`, `hand_count`,
  `own_field()`, `opp_field()` answer. `ctx.has_card("hand" | "deck", id)` answers in `can_trigger` (owner's own
  zones).
- `can_trigger` returns a boolean; an error or non-boolean counts as false (logged, rate-limited); no gate = true.
- An invalid `on_trigger` result (bad shape, unknown key, invalid combination) or an error is logged and counts as
  `{}`; the trap is still spent. A negated trap applies none of its result.
- `ctx.event` per trigger (public data; slots 0-based; `faction` `""` for a token, a created card or a card without one):
  - `attacked`: `{attacker = {slot, id, name, faction, atk, flying}, target = {slot, id, name, faction} or nil}`.
    `atk` = effective ATK; `target` nil for a direct attack; `flying` (boolean) only on the attacker side.
  - `opp_summon`: `{ summoned = {slot, id, name, faction, atk} }`.
  - `opp_effect`: `{ link = {kind, trigger, controller, card = {id, name, type, faction}} }`, `type`
    `monster` / `spell` / `trap`.
  - `opp_third_summon` (v69, `EFX-078`): `{ kind = "third_summon", count }`, `count` = the turn player's summon count; see **The third-summon window**.
  - `opp_draw_effect` (v70, `EFX-086`): the same `{ link = ... }` as `opp_effect`. The engine asks the gate only
    for a link whose effect line is labelled `draws: true` (see **Card-data rules**), so the hooks never see any other
    link; the label itself is not in `ctx.event`.
  - `ally_battle_destroyed`: `{destroyed = {slot, id, name, faction}, killer = {slot, id, name, faction, atk}}`
    (`atk` = the killer's effective ATK; no `attacker` / `target`). Hooks `hookTrapGate` / `hookTrap`.
- Two-trigger traps: a trap may list **both** `attacked` and `opp_effect` (the one allowed pair; any other pair or
  three effects is a load error, so `opp_draw_effect` is always alone). One script; `ctx.trigger` says which window fired.
  The engine, handed a card with both `opp_effect` and `opp_draw_effect` (no data can load one), lists it once in a
  chain window and fires it as `opp_effect` when that gate is open, else as `opp_draw_effect`.
- Engine: `engine.TrapEffects{CanTrigger, OnTrigger}`, `engine.DrawChainTrapEffects{CanTriggerDrawChain,
  OnTriggerDrawChain}` (v70; absent = no `opp_draw_effect` trap is offered), `AttackMod.AttackerATK`,
  `engine.BattleDestroyTrapEffects{CanTriggerBattleDestroyed, OnTriggerBattleDestroyed}` (absent = no window).
- Result keys: see **Trap results**.

### cost(ctx) (`RUL-018`)

- Optional, for `per_turn`, `from_graveyard` or `cast` effects; `cost` without one of them is a load error.
- Pays before the link enters the chain, so a negated link has already paid.
- Allowed: `pay_hp`, `sacrifice_self`, `end_attacks`, `skip_battle`, `free_slots`, `use_counter` (zones; a counter
  spent there stays spent when the activation is negated: owner decision), getters.
- `return false` stops the link without an error log. Details in `docs/mechanics.md` (Chains).

### Continuous spell zone hooks (`EFX-062`)

- `on_turn_start` / `on_turn_end` / `on_activate` (`per_turn`, `activate:zone:<n>`) run with **no source unit**;
  `ctx.zone` names the zone.
- Counter calls act on the zone (see **Counters**). `ctx.damage` from a zone hook takes up to 99 (`maxZoneDamage`).
  `ctx.boost` works in `on_choice` of a `per_turn` decision.
- Cards: Divine Crossbow, Golden Turtle, An Duong Vuong, Alchemy Furnace.

### Hand traps: from_hand (`RUL-030`, v64)

- A monster card may list `from_hand` with `can_trigger` (optional gate) and `on_trigger`. The hooks run for the card
  **in the hand** when the opponent's link opens a chain window (`hookTrapGate` / `hookTrap`, so read-only like a trap's;
  `ctx.trigger == "from_hand"`). A copy on the field never answers.
- `ctx.event = { link = {kind, trigger, controller, card = {id, name, type, faction}} }`, as `opp_effect`'s.
- The result is a chain result (see **Trap results**): `negate`, `ward`, `opp_draw`, plus the two hand-only keys.
  The hand card goes to the graveyard before the hook runs; the window is once per turn per seat.
- Engine: `engine.HandTrapEffects{CanTriggerHand, OnTriggerHand}`; without it no hand window ever opens.

### The third-summon window: `opp_third_summon` and `from_hand` (`EFX-078`, `EFX-079`, v69)

- The window `third_summon` opens for the non-turn player when the turn player lands their third unit of a turn (every
  unit counts 1: a Triệu hồi thường and every Special Summon, tokens included; `docs/mechanics.md` § third-summon
  window). Two kinds answer it, each with its own hooks: a set trap listing `opp_third_summon` (`ctx.trigger ==
  "opp_third_summon"`, `can_trigger` optional) and a `from_hand` monster (`ctx.trigger == "from_hand"`). Hooks are
  read-only (`hookTrapGate` / `hookTrap`); the engine applies the result keys.
- `ctx.event` in this window is `{ kind = "third_summon", count = n }` (no `link`). The RUL-030 chain-window event of a
  `from_hand` card gains `kind = "chain"` beside its `link`; nothing else in it changes.
- ⚠️ **Opt-in gate for the hand.** A `from_hand` card is offered in the third-summon window only if it has a
  `can_trigger` that returns true there; a hand card with no gate is closed there (a trap with no gate is open). A
  `from_hand` script that must stay out of it gates on `ctx.event.kind == "chain"`: Moth Spirit, Hush Crow (which gained
  a `can_trigger`) and Night Owl do; Omen Comet gates on `ctx.event.kind == "third_summon"`.
- Result keys (any other key, a key of the other kind, a wrong type or an unknown token id refuses the **whole**
  result as a script error for that effect, logged with the card id: nothing applies; in a chain-window result all four
  are errors). Applied in this order:
  - `sacrifice_board = true` (both kinds): every unit on both fields is sacrificed, the owner's field first, slot
    order (Xuống mộ fires, no Bị phá, Bất tử does not save, tokens and created cards vanish, attached equips go to their
    owners' graveyards, no `equip_destroyed`); face-down Phép/Bẫy and environments stay.
  - `summon_self = true` (hand only): the answering card itself returns from its owner's graveyard (tracked by graveyard
    index) to its owner's first free slot in attack stance. Nothing happens when the copy left the graveyard, the field
    is full or the card's own Special Summon limits refuse it (`specialSummonRefusal`: `tag_limit`, `one_per_field`...).
  - `opp_token = "<token id>"` (hand only): one token of that id on the opponent's first free slot, attack stance
    (skipped when full). It is a Special Summon by the card's owner: it fires the turn player's `opp_special_summon`
    reactions and does not add to the turn player's summon count.
  - `destroy_summoned = true` (trap only): every unit the turn player controls that was summoned this turn is destroyed
    through the ordinary effect-destroy path (Bị phá fires; wards and equip immunity apply; **Bất tử does not save**).
    A unit summoned this turn that left the field or passed to the other player is not hit; one the other player
    summoned this turn that the turn player then took control of is hit.
- Engine: `engine.ThirdSummonEffects{CanTriggerThirdSummon, OnTriggerThirdSummon}`, `engine.ThirdSummonResult`; absent =
  the window never opens. Cards: Omen Comet (`{ sacrifice_board = true, summon_self = true, opp_token =
  "star_shard_token" }`), Falling Stars (`{ destroy_summoned = true }`, no gate).

### on_opp_special_summon (`opp_special_summon`, Khi đối thủ Triệu hồi ĐB; `EFX-082`, v64)

- Continuous spells only (load error elsewhere). Runs once per Special Summon the opponent makes, per firing zone,
  as a queued trigger (zone `on_turn_start` powers: `draw`, `summon_token`, `add_counter` on the zone; the same
  refusals as `on_turn_start`).
- `ctx.event = {count, card = {id, name, faction}, opp_turn}`: `count` = the opponent's Special Summons this turn so
  far (tokens included), `opp_turn` = the turn in progress is the opponent's.
- Engine: `engine.OppSpecialSummonEffects{OnOppSpecialSummon}`.

### on_ally_destroyed (`ally_destroyed`, Khi quái của bạn bị phá; `EFX-069`)

- Continuous spells only (a load error on any other card). Runs when a unit standing on the spell owner's field leaves
  through `Game.destroy` (battle, effect, Tự huỷ); never for Hiến tế, Thu hồi, a Mực nước recall, a Bất tử save or a
  ward. Raised after that card's Bị phá / Xuống mộ; one link per firing spell, zone order; resolves only while the same
  spell is in its zone.
- `ctx.event.destroyed = {slot, id, name, faction, owner}` (`faction` `""` for a token or a created card; `owner` 0/1, v72 `EFX-092`, the player whose unit was destroyed).
- Powers: `on_turn_end`'s on the zone (`draw`, `summon_token`, `add_counter` on the zone, `heal`, `damage` up to 99,
  getters); no `offer`.
- `ctx.retire()` (no argument; only here and, since v73 `EFX-094`, in a continuous spell's zone `on_turn_start`; a script error elsewhere or a second time): the spell leaves its zone for its
  owner's graveyard (`toGraveyard`) with the public event `retire` {player, card, zone}; **no `destroy` event**.
- Engine side: optional `engine.AllyDestroyedEffects{OnAllyDestroyed(api, owner, card, zone, destroyed AttackSide)}`,
  `EffectAPI.Retire()`.
- Card: Eighty-One Tribulations (counter `tribulation`, max 9).

## Decisions: offer, choice_options, on_choice

- `ctx.offer()` or `ctx.offer{ step = "<s>", private = <bool>, decider = "owner" | "opponent" }`:
  - Allowed for `destroyed`, `graveyard`, `summoned`, `per_turn`, `from_graveyard`, `cast`, `equip_attached`,
    `equip_destroyed`, and in `on_choice`. A script error for `kill`, `turn_end`, `turn_start`, `on_field`,
    `attack`, `heal`, `leave`.
  - Queues one pending decision for `ctx.owner` about this card. Calling it twice in one hook queues two.
  - `step`: 0-32 chars of `[a-z0-9_:-]` (default empty). `private` defaults to false. Any other key or type is a
    script error.
  - `decider` (v67, `EFX-081`): `"owner"` (default) or `"opponent"`, anything else a script error. With
    `"opponent"` the opponent of `ctx.owner` answers a **public** step (`Decision.ByOpponent`, `by_opponent`;
    `decider` = that seat); `choice_options` and `on_choice` still run with `ctx.owner` = the card's owner, so
    `own_field()` is the owner's and `opp_field()` the deciding seat's. `private = true` with it is a script error.
    Card: Scales of Fate.
  - The engine opens it after the action resolves and asks `choice_options`.
  - An offer made in `on_choice` is the **next step** of the same effect: it opens before other queued offers.
  - Multi-step ids carry state in the id (step and option ids capped at 32 chars).
- `choice_options(ctx)` returns an array of `{id, label, label_en, card?}`:
  - unique ids of `[a-z0-9_:-]`, 1-32 chars; `label` and `label_en` (required, `AGT-016`) 1-60 chars; at most 16
    options (`engine.ValidateOptions`);
  - an empty array drops the offer silently; an invalid list is a script error logged with the card id;
  - read-only: `draw`, `offer` and `summon_token` raise.
- Option `card` (`WEB-024`): optional card id, checked with the option-id rules (`[a-z0-9_:-]`, at most 32) and
  against the pool (`Runner.known`: pool meta and token ids). An unknown card drops the offer (logged). Set it only
  for a card the decider may see (hand, deck, grave, revealed, a board unit, a face-up spell), never a face-down
  card (Gust, Goblin Village check `not spell.face_down`). It rides with the options, so a private decision hides it
  from the other seat. `engine.ChoiceOption.Card` (`json:"card,omitempty"`).
- English labels (`AGT-016`): engine-built options and the answer event carry both labels
  (`ChoiceOption.LabelEN`, `Event.LabelEN`). The human gets both. The agent seam `engine.StripPrinting` /
  `StripPrintingEvents` swaps `label` to the English one and drops `label_en`. Engine card copy is English; view
  counter labels are English, mapped back by id from `/api/counters`.
- `on_choice(ctx, id)` gets one of the ids just returned (the decider played `choose:<id>`).
- **Private-step rule** used by every hidden-zone pick: the step opens whenever it can (a slot free), even with
  nothing to pick (only `skip`), so opening it reveals nothing about hand or deck.

## Read-only getters

Allowed in every hook unless noted.

- `ctx.owner_hp()`, `ctx.max_hp()` (the cap, `Ruleset.StartHP`), `ctx.max_field()` (`Ruleset.MaxField`, never
  hard-coded; `EffectAPI.MaxField`).
- `ctx.hand_count()`: owner's hand size; a spell still in hand counts at gate time.
- `ctx.deck_count()`: owner's deck size.
- `ctx.phase()`: current phase id (`main1`, `battle`, `main2`, ...).
- `ctx.water_level()`: shared level 0..5.
- `ctx.spell_counter(name, kind)`: counter on the own continuous spell with that exact English name; 0 when absent.
- `ctx.bonus()`: no arguments; `{atk, def}` = the unit's stored gains, timed mods excluded. A script error with no
  source unit.
- `ctx.spell_cards()`: fresh array of `{player, zone, id, name, face_down}` for every spell/trap on either field
  (`zone` `"0"`..`"2"` or `"env"`; `EffectAPI.SpellCards`). A face-down card lists `id = ""`, `name = ""` for both
  sides unless exposed (then named, `face_down` still true).
- `ctx.grave_cards{ kind?, <one filter>? }` (`EFX-049`, `kind` v72 `EFX-092`): cards in the **owner's own** graveyard
  that match, one `{id, name, count, no_special_summon, summon_by_tag}` per distinct id, oldest first; `count` is the
  copies of that id in the graveyard (public zone). `kind` is `"monster"` (default; monsters only, `Presence.Matches`),
  `"spell"`, `"trap"` or `"card"` (any); an unknown or non-string kind is a script error. One filter key (`name`,
  `contains`, `faction`), or none for every card of that kind; with a non-monster kind the filter matches spells and
  traps by name, contains or faction too. Any other key, two filters or an unknown faction is a script error. Allowed in every hook because the graveyard is public. Owner decision: a new call rather than widening
  `has_card` / `hand_cards`.
- `ctx.free_slots(player)`: array of empty 0-based slots, ascending. **Not** in the gates (`can_cast`,
  `can_activate`): gates run while `LegalActions` is listed with public counts only; this narrowing is deliberate.
  A gate that needs room compares `#ctx.own_field()` with `max_field()`.

## Field reads

- `ctx.own_field()` (`EFX-026`): array of `{slot, id, name, def, faction, attack_locked, effect_immune, equipped,
  merged}` for the owner's own units, tokens and the caller included. `faction` `""` for a card without one and
  always for a token (`FieldUnit.Faction`). Allowed in `choice_options`, `on_choice`, `can_activate`, `can_cast`,
  `on_cast`, every `on_activate`, and the trap hooks; nil/raise elsewhere. `equipped` and `attack_locked` count an
  opponent's equip on the unit too (`EFX-068`: Golden Headband and its lock).
- `ctx.opp_field()`: the same for the opponent's units, same hooks; public (`EffectAPI.OppField`).
- `ctx.count_own_field{ name | contains | faction | token, exclude_self }` (`EFX-007`): only in `on_field`.
  Exactly one of `name` (equality), `contains` (substring, 1-40 chars, case-sensitive), `faction` (tokens never
  match) or `token = true` (own tokens only, `CountOwnTokens`). Counts the owner's own monsters and tokens, either
  stance. `exclude_self` boolean, default **false**. Owner convention: an effect counts the card itself unless its
  text says "khác" or "ngoại trừ bản thân". Goblin King:
  `count_own_field({ faction = "goblin", exclude_self = true })`.

## Hand, deck and graveyard

- `ctx.draw(player, n)`: player 0/1, integer 1-5, anything else is a script error. Returns the number drawn. A draw from
  an empty deck loses that player the game (`deck_out`, `RUL-032`); a partial draw keeps the cards drawn first. Allowed in `on_destroyed`, `on_graveyard`, `on_kill`, `on_summoned`,
  `on_turn_end`, `on_turn_start`, `on_activate`, `on_cast`, every `on_choice`, `on_leave`, equip hooks.
- `ctx.has_card(zone, id)` (`EFX-006`): `zone` `"hand"`, `"deck"` or `"grave"`, the **owner's own** only; true when
  at least one card with that id is there. Only in `choice_options` / `on_choice` of a private decision and in a
  trap's `can_trigger` (hand/deck) and, since **v71** (`EFX-093`), in `can_cast` (the owner's own hand and deck, as
  `deck_cards`: only the owner sees its `legal`); a script error elsewhere, and the engine answers false. Sees monsters only:
  check a spell or trap with `deck_cards{ name }`.
- `ctx.hand_cards{ name | contains | faction, except }` (`EFX-008`): owner's hand cards whose name equals `name`,
  contains `contains` (1-40 chars) or whose faction is `faction` (an unknown id is a script error), minus the
  exact names in `except`, as `{id, name}` in hand order. `ctx.hand_cards{}` (or `{except = ...}`) lists the whole
  hand (`EffectAPI.AllHandCards`); any other key is a script error. Same restriction as `has_card` (nil elsewhere).
  Engine: `EffectAPI.HandCards(match Presence, except []string) []Card`.
- `ctx.deck_cards{ kind?, name | contains | faction | tag }` (`EFX-058`): `kind`
  `monster | environment | spell | trap | card`; at most one filter; an unknown key, unknown tag or two filters is
  a script error. Lists the owner's own deck, one `{id, name}` per distinct id, sorted by name then id (never deck
  order); `monster` excludes spells, traps, tokens. Answers in `can_cast`, `can_activate` and the choice hooks of a
  private decision; nil elsewhere. Owner decision: a cast gate may read its own deck, since only its owner sees its
  `legal`.
- `ctx.search(id)`: takes any non-token card. `on_choice` with `ctx.trigger` `cast`, `destroyed`, `graveyard`,
  `summoned` or `per_turn`. Every search is a **private step that always opens** (card option plus `skip`). Takes
  the first matching card (nearest the top), shuffles the deck (`g.rng`, event `shuffle`), inserts the card at
  `g.rng.IntN(len(hand)+1)`, emits `search` {player, card, hand_idx}. Both seats see the card (owner decision);
  `hand_idx` only the owner (`ViewEvents`).
- `ctx.mill_opp(n)` (v65, `EFX-084`): n 1-5; the acting hooks (`on_destroyed`, `on_graveyard`, `on_kill`, `on_summoned`,
  `on_turn_start` / `on_opp_turn_start`, `on_turn_end`, `on_activate`, `on_cast`, `on_choice`; a script error in a
  read-only hook). The top n cards of the **opponent's** deck go to their graveyard in order, one public `mill`
  {player = the opponent, card} each, Xuống mộ fires; a short deck mills what it holds and never loses. Returns the
  number milled. A continuous spell's `opp_turn_start` (Whirlpool) runs after the opponent's draw and after that
  player's own turn-start effects. Cards: Bookworm, Hungry Ghost, Whirlpool.
- `ctx.mill(id)`: only `on_choice` with `ctx.trigger == "cast"`. Takes the first card of that id and kind (nearest
  the top), shuffles, emits the public `mill` {player, card}, then sends it through `toGraveyard` (Xuống mộ fires).
- `search` / `mill`: a missing card, wrong kind, bad argument or other hook is a script error and moves nothing
  (`ErrBadDeckMove`).
- `ctx.grave_to_deck(id)` (`EFX-066`): one non-empty string. **Only** in `on_choice` with
  `ctx.trigger == "per_turn"` (and, since v72, `"cast"`); a script error elsewhere, `on_activate` included. Takes the **oldest** monster with
  that id from the owner's graveyard (never spell, trap, token or created card), keeps the Dưới mộ marks aligned
  (`dropGraveMark`), adds it to the deck, shuffles (`g.rng`), emits public `grave_to_deck` {player, card} and
  `shuffle`. Missing card or wrong kind: script error, nothing moves (`ErrBadDeckMove`). After game over: nothing.
- `ctx.grave_to_hand(id)` (v72, `EFX-092`): one non-empty string. Takes a card with that id from the owner's own
  graveyard into the hand: any non-token, non-created card (monster, spell or trap; the oldest copy, the **newest**
  copy in `on_ally_destroyed`, where the card just destroyed is the one wanted), keeps the Dưới mộ marks aligned,
  inserts it at a random hand position (`g.rng.IntN(len(hand)+1)`). Emits public `grave_to_hand` {player, card,
  hand_idx}: both seats see the card, `hand_idx` only the owner (`ViewEvents`). Allowed in `on_cast` of an instant
  spell (its own resolution), in `on_choice` with `ctx.trigger` `cast`, `destroyed`, `graveyard`, `summoned` or
  `per_turn`, and in a continuous spell's `on_ally_destroyed`; a script error elsewhere. A missing card, or a token or
  created card (there is no kind restriction otherwise), is a script error and nothing moves (`ErrBadDeckMove`). **Not a draw**: no `draws` label, and Hush Crow's `deck_lock`
  does not block it (it is not a deck move). Cards: Hatchery Keeper, Acorn Keeper, Scavenge, Turtle Claw and Book of Life and Death
  (`CRD-034`; Gleaning uses `grave_to_deck` in a cast, not this); Book of Life and Death is a continuous spell and has no cast gate.
- `ctx.discard(id)`: one string; only `on_choice` with `ctx.trigger == "cast"`. Discards that hand card through
  `toGraveyard`, emits `discard`; its Xuống mộ runs.
- `ctx.discard_hand(player)` (v62, `EFX-087`): player 0/1; only an instant spell's `on_cast` (a script error elsewhere).
  Every card of that seat's hand goes to its owner's graveyard in hand order, one public `discard` event each (a
  created card vanishes), Xuống mộ effects run; returns the number that left the hand. Card: Clean Slate.
- `ctx.negate_opponent_monsters()` (v63, `EFX-080`): no arguments; only an instant spell's `on_cast` (a script error
  elsewhere, with an argument, or after game over; nothing changes). Until the end of the current turn every monster on
  the caster's opponent's field is negated, arrivals included (read live, not a snapshot; see "Negated monsters" in
  `docs/mechanics.md`), and that opponent takes no battle damage this turn (effect damage still hits). Emits the public
  `negate_monsters` event {player = caster, card = the spell}. Card: Royal Edict (its `can_cast` needs a monster in
  `opp_field()`).
- `ctx.create_card(id)` (`EFX-065`): wherever `draw` is allowed. Copies pool card `id` (never a token; pool from
  `Runner.SetCards`) with `Card.Created = true` to a random hand position (`EffectAPI.CreateInHand`,
  `insertInHand`), emits `create` {player, card, hand_idx}; card public, `hand_idx` owner only. A created card never
  reaches the graveyard or a deck: `toGraveyard`, `destroy` and a Thu hồi to the deck drop it (no Bị phá, no Xuống
  mộ). Views carry `created`.
- Reveal (`EFX-055` card 11):
  - `ctx.reveal_top(n)`: only `on_cast` (not its `on_choice`). Integer 1..`engine.MaxReveal` (5), at most the deck
    size, one active reveal per game. Marks the top `n` cards, emits one public `reveal` per card, top first
    (`detail` = position, 0 = top).
  - `ctx.revealed()`: only in `choice_options` / `on_choice` of the revealing card's decision; `{pos, id, name}`
    (a taken card is gone); nil elsewhere.
  - `ctx.take_revealed(pos)`: only `on_choice` with `ctx.trigger == "cast"`, once per reveal. Moves that card to a
    random hand position (`search` event, `hand_idx` owner only; index drawn before the end shuffle). After game
    over: nothing.
  - The reveal ends after any `Apply` once the revealing card has no open decision or queued offer: the engine
    shuffles the owner's deck once (`g.rng`, `shuffle`) and clears it. Game over clears it with no shuffle.
    `SideView.revealed` (`[{pos, card}]`) shows it to both seats; a deck changed behind the reveal drops it
    (`revealEntries`). A refusal is a script error and moves nothing (`ErrBadReveal`).
- `ctx.take_random_opp_hand()` (`RUL-021`): **only** in `on_turn_start`; a script error elsewhere and with any
  argument. Moves one uniformly random card (`g.rng`) from the opponent's hand to the owner's, emits public
  `steal`, returns `{id, name}` or nil for an empty hand. `EffectAPI.TakeRandomOppHand`.

## Summons and placement

- `ctx.summon_token(player, slot, stance, {id})`: empty slot, stance `attack`/`defense`, `id` a token declared in
  the card data (`tokens:`). An unknown id, any other argument or an engine refusal is a script error. Only `id` is
  read (`name`/`atk`/`def` ignored). Printing follows the source card's (`manga`, `colorless`, `fullart` keep;
  `foil`/`normal` -> `normal`; `normal` when the token lacks it). No turn summon; may attack but cannot change
  stance that turn. A token has no effect and vanishes when destroyed (no discard).
- `ctx.summon_card(zone, id, slot, stance)` (`EFX-006`): only in `on_choice` (long form). Takes the **first** card
  with that id from the owner's hand (lowest index), deck (nearest the top) or `"grave"` (oldest in `discard`) into
  an empty slot. Ignores the cost (Hiến tế, HP, Hiện diện); no turn summon; may attack but not change stance that
  turn. A bad argument, token id, missing card, full or out-of-range slot or engine refusal is a script error and
  moves nothing.
  - Deck take: reshuffles with `g.rng`; `summon` event `from: "deck"` (`Event.From`), then `shuffle` (player =
    owner, no card).
  - Grave take: `from: "grave"`, no shuffle; `dropGraveMark` keeps the Dưới mộ marks aligned.
  - Split long choices into steps (card or source, then slot, then stance) so every list fits 16 options (Dragon
    Egg, Goblin Queen).
- `ctx.summon_self(slot, stance)` (`EFX-023`): Triệu hồi ĐB of **exactly the activated graveyard card**. Allowed in
  `on_activate` as `from_graveyard` and in `on_choice` of a decision that activation offered; a script error
  elsewhere. Tracks that card across graveyard shifts; refused (script error, nothing moves) when it already left.
  Same placement rules as `summon_card`; `summon` event `from: "grave"`, no shuffle. Owner decision: both Dark Elf
  spams (copies; the sacrifice loop) are legal by design.
- Short forms and engine placement (`WEB-023`): `ctx.summon_card(zone, id [, {stance = s}])`,
  `ctx.summon_self([{stance = s}])`, `ctx.summon_token(player, {id} [, {stance = s}])` name only what to place;
  the engine asks the owner for slot and stance (`internal/engine/placement.go`: `PlaceCard` / `PlaceSelf` /
  `PlaceToken`).
  - Allowed where an offer may open (`placeHookOK`: `on_destroyed`, `on_graveyard`, `on_activate`, `on_choice`,
    `on_cast`, `on_summoned`; plus short-form `summon_card` in `on_attached`). A token only on the owner's own field.
  - The options table takes only `stance` (`attack` / `defense`); anything else is a script error.
  - Steps (window `place`, card = the card placed, decider = owner, **public, no skip**; owner decision):
    `slot:<n>` "Ô n+1" (skipped with one free slot), then `attack` "Tấn công" / `defense` "Phòng thủ" (skipped when
    the stance is given). No free slot when it opens: dropped silently.
  - The card stays in its zone until it lands (`landPlacement`, via `placeEffectUnit`; deck take shuffles, grave
    take keeps `dropGraveMark`); a card gone meanwhile moves nothing. The next step opens before other queued offers.
    A script's own Bỏ qua comes before the placement. Long forms still work.
- Summon refusals: `no_special_summon` and `summon_by_tag` cards are refused by `summon_card` / `summon_self`
  (`ErrBadSummon`, `specialSummonRefusal`) except a `summon_card` run by a card with the matching tag (`summon_by_tag`,
  or `special_by_tag` beside `no_special_summon`, `EFX-093`); a
  `one_per_field` monster is refused while the owner's field holds the same id (rechecked at `landPlacement`).
- `ctx.sacrifice_self()`: `on_choice`, and `on_activate` as `per_turn` (the activating unit, no decision), and
  `cost`. Sacrifices the source unit through `sacrificeUnit` (Xuống mộ fires, no Bị phá, no `destroy`), freeing its
  slot. A script error when the unit already left. Card: Wandering Scholar (`sacrifice_self()` then
  `draw(owner, 2)`; owner decision: no confirm step).
- `ctx.sacrifice(slot)` (`EFX-026`): another **own** unit, through `sacrificeUnit` (Xuống mộ fires, no Bị phá, no
  `destroy`; a token vanishes; **Bất tử does not stop it**). Returns its printed DEF. `on_choice` of a `per_turn`
  decision only. The source itself, an empty or out-of-range slot are script errors. With no source unit (an
  environment's decision) every own unit is valid; unit-only calls (`sacrifice_self` and the like) still fail
  cleanly there. Treant, Goblin Village. **v71** (`EFX-093`): also `on_choice` with `ctx.trigger == "cast"` (a cast
  has no source unit, so every own unit is valid); still a script error in `on_cast`, `can_cast`, `cost`,
  `choice_options` and every other trigger's `on_choice`. Oath of Two Blades.
- `ctx.merge(top_slot, material_slot)` (`RUL-022`): own field, 0-based, both occupied, different, neither already
  merged. Only `on_choice` with `ctx.trigger == "cast"`. A bad argument, refused merge or other hook is a script
  error, nothing moves. After game over: nothing. `EffectAPI.Merge`. Card: Hundred-Knot Bamboo.
- `ctx.recall(player, slot, to)` (`EFX-060`, `EFX-073`): `player` 0/1 (either side), `slot` a 0-based occupied slot,
  `to` `"hand"` or `"deck"`. Only `on_choice` with `ctx.trigger` `per_turn` or `cast`. A bad argument or empty slot
  is a script error, nothing moves. `EffectAPI.Recall`. Cards: Princess Iron Fan, Purple-Gold Gourd.

## Stats, counters and mods

- `ctx.add_atk(n)`: integer 1-9; only for `kill`, `per_turn` (in `on_activate` as `per_turn`; a script error as
  `from_graveyard`) or `turn_start` (with a unit). Adds to `Unit.ATKBonus` (`atk_bonus` in views, omitted when 0).
  Effective ATK = `card.atk + ATKBonus`, capped at 99. Belongs to the unit; goes when it leaves. Emits `buff`
  (player = owner, card, slot, `amount`, `detail` `atk`).
- `ctx.add_def(n)` (`EFX-059`): `n` 1-9; only `kill`, `per_turn`, `turn_start`. Adds to `Unit.DEFBonus`
  (`def_bonus` in views), capped at 99 total. Event `buff` `detail` `def`.
- `ctx.boost(slot, {atk = a, def = d, lasts = "turn" | "opp_turn"})`: `on_choice` of a cast, and of a `per_turn`
  decision. An own unit, tokens included. `atk` / `def` 0-9, not both 0. `lasts` required: `turn` ends
  with this turn, `opp_turn` with the opponent's next turn. ⚠️ The key is `lasts`, because `until` is a Lua keyword
  (a syntax error as a table key). Any unknown key or value is a script error. Timed mods live on the `*Unit`
  (`Unit.Mods`, view `mods`), active while `g.turn <= UntilTurn`, no reset; they go when the unit leaves and survive
  a Bất tử save.
- `ctx.set_stance(slot, "defense")`: `on_choice` of a cast only. Does not set `StanceChanged`. No event when already
  in defense; otherwise `change_stance` `detail` `effect`.
- Engine: `EffectAPI.AddDEF` / `Bonus` / `Turn` / `Boost` / `SetStanceDefense`.
- `ctx.grant_extra_attack()`: `per_turn` only, or (v57, `CRD-022`) in an equip's `on_attached`, where it goes to the
  equipped unit (Nine-Mane Horse); `Unit.ExtraAttacks` (`extra_attacks` in views, reset at turn start); one more attack. `ctx.grant_extra_attack(slot)`: own unit in slot, only `on_choice` of a `cast` decision
  (`EffectAPI.GrantExtraAttackAt`; Declaration of War).
- `ctx.end_attacks()`: `per_turn` `on_activate` (and `cost`) only; sets `Unit.Attacked`, clears `ExtraAttacks`.
- `ctx.lock_attack(slot)` (`EFX-038`): locks the opponent's unit in `slot` until the end of its owner's next turn.
  Only `on_choice` with `ctx.trigger == "cast"`. Script error, nothing changed, for: any other hook or trigger; a
  missing, non-integer or negative slot, or an extra argument; an empty or out-of-range slot (`ErrBadLock`). After
  game over: nothing. Card: Binding Roots.

### Counters

- Unit kinds `growth` "Trưởng thành", `good` "Thiện", `evil` "Ác" (`engine.CounterKinds`); max
  `engine.MaxCounters` (2) per kind on a unit (`Unit.Counters`, view `counters: [{kind,label,count}]`, omitted when
  none). Zone kinds `bolt` (max 5) and `elixir` (max 3) go only on a continuous spell zone. A kind on the wrong
  holder, or an unknown kind, is a script error.
- `ctx.counter(kind)`: reads this unit's count (in a choice hook, the decision's source unit); in zone hooks, the
  zone's (every zone hook, gates included).
- `ctx.add_counter(kind)`: adds 1. On a unit: only `kill` or `turn_end` (and `turn_start` with a unit); a script error
  elsewhere. In zone hooks: on the zone, not in the gates or `cost`.
- `ctx.add_counter(kind, slot)`: only `on_choice` of a `cast` decision, on an own unit (tokens count). An empty,
  out-of-range or non-integer slot, or any other hook, is a script error. `EffectAPI.AddCounterAt`.
- Each add emits `counter` (`detail` = kind, `amount` = new count; zone events carry `zone`). At the cap nothing
  changes and no event.
- `ctx.use_counter(kind)`: spends 1 from the zone, returns false at 0. `on_activate`, `on_choice` and `cost` of
  `per_turn` only.
- `ctx.set_counter(kind, n)`: `on_activate` and `on_choice` of `per_turn` only (zones).
- `ctx.add_spell_counter(name, kind)`: a monster's `per_turn` `on_activate` only; adds 1 to the own continuous spell
  with that exact English name; returns whether it did.

## Damage, heal and HP

- `ctx.damage(n)` (`EFX-028`): the **opponent** only; integer 1-9 (up to 99 from a zone hook). Goes through the
  damage path (`damage` / `hp_zero` / game over; it can win the game). The `damage` event carries `card` (the
  source). Returns the HP the opponent lost in total (v68, `EFX-089`: any Nightmare Room extra that followed
  included), 0 when a damage ward stopped it and after game over. Allowed in `on_activate`, `on_choice`, `on_destroyed`,
  `on_graveyard`, `on_summoned`, `on_kill`, `on_turn_end`, `on_turn_start`, env turn starts, `on_heal`, `on_leave`,
  equip hooks, zone hooks, an instant spell's `on_cast` (v60, `EFX-088`). A script error in `on_field`, `on_attack`, `can_activate`, `choice_options`.
  - **Effect-damage bonus** (v68, `EFX-089`, Nightmare Room): while the victim's opponent has a continuous spell
    with `opp_effect_damage_bonus` in a zone, damage from `ctx.damage` / `ctx.lose_hp` that lands is followed by that
    much more, a `damage` event of its own with the spell as `card`. **v68:** both calls return the total HP the
    victim lost, every extra included (`ctx.damage(2)` under one Room returns 3, under two 4; capped by the HP the
    victim had); still 0 when a ward stopped the base, since then no extra follows. Up to v67 they returned the base
    only. Details in `docs/mechanics.md` (Continuous spells).
- `ctx.heal_opponent(n)` (v61, `EFX-075`): the same as `ctx.heal` for the owner's **opponent**: the same hooks, cap and
  checks; the opponent's own environment `heal_bonus` adds to it, their Khi hồi máu monsters trigger, and the `heal`
  event's player is the opponent. Card: Borrowed Luck.
- `ctx.heal(n)` (`EFX-024`): the **owner's** HP only; integer 1-99, anything else is a script error. Never above
  `Ruleset.StartHP` (30, read from the Ruleset). Returns HP gained. A `heal` event (player = owner, card = source,
  `amount`) only when the gain is > 0: none at the cap, after game over or at 0 HP (returns 0). Allowed in
  `on_destroyed`, `on_graveyard`, `on_summoned`, `on_kill`, `on_turn_end`, `on_turn_start`, `on_activate`,
  `on_cast`, `on_choice`, `on_leave`, equip hooks. A script error in the read-only hooks (`choice_options`,
  `can_activate`, `on_field`, `on_attack`) and in `on_heal`.
  - ⚠️ It is not negative damage: it never touches `damage`, `hp_zero`, Bất tử or game over.
  - **Heal curse** (`EFX-090`, Bitter Fruit; no API change, no version bump): while the healed seat's opponent has a
    continuous spell with `opp_heal_to_damage` in a zone, `ctx.heal` and `ctx.heal_opponent` turn what the heal would
    gain (after `heal_bonus` and the cap) into damage to the healed seat through the damage path (`damage` event,
    `card` = the spell; a damage ward stops it; it can end the game). They then return **0**: no `heal` event, no
    `on_heal`. At full HP nothing happens. Details in `docs/mechanics.md` (Continuous spells).
  - Order (owner decision): in a battle, Bị phá / Xuống mộ of a monster destroyed in it (either side) run **after**
    that battle's HP damage (`resolveAttack` calls `damage` before `battleDestroy`), so a heal there never saves a
    lethal battle. If the damage ends the game the card still reaches the graveyard (`destroy` event) but its Bị phá
    / Xuống mộ do not run (`!g.over`). A heal in `on_choice` of a decision such an effect offered runs only after the
    battle resolved.
  - UI: log line (`describeEvent`, token `log.heal`), a "+N" rising from the HP box (`boardEffects` ->
    `EffectsLayer`, `data-effect="heal-amount"`, token `stat.heal`; shown under reduced motion too, fading in).
- `ctx.pay_hp(n)`: `on_activate` as `per_turn` or `from_graveyard`, `on_cast`, `on_choice` with
  `ctx.trigger == "cast"`, and `cost`. Never `choice_options`, `can_cast`, or `on_choice` of another trigger. Own HP
  must be > n. Emits `cost`.

## Spells, zones and battle flags

- `ctx.destroy_spell(player, zone)`: destroys one spell/trap through the single `destroySpellZone` path (an equip's
  bonus is gone on the next read). Only `on_cast` (v58, `CRD-029`: Typhoon, no confirm step) and `on_choice` with
  `ctx.trigger` `cast` or `per_turn` (an environment's activation, Goblin Village). A script error elsewhere, for a bad zone or an empty zone (sandbox and
  `EffectAPI.DestroySpell` both check). Gust uses `spell_cards` + `destroy_spell`.
- `ctx.destroy_all_monsters()` (`EFX-055`): only `on_cast` (a script error elsewhere, its `on_choice` included,
  and with any argument). Destroys every unit on both fields **by effect**, returns the number destroyed. Card:
  Cataclysm.
- `ctx.skip_battle()`: only `on_cast` (and `cost`; a script error in its `on_choice`). Sets the per-turn flag
  `noBattle`: `to_battle` leaves `LegalActions` until the next turn start (stance changes, activations, `end_turn`
  stay legal). Emits public `battle_skip` {player, card}. Card: Blood Resurrection.

## Water

- `ctx.raise_water(n)` / `ctx.lower_water(n)` (`RUL-020`): `n` integer 1..5 (a bad argument is a script error).
  Return the new level, clamped to 0..5. Allowed exactly where `ctx.draw` is (`on_destroyed`, `on_graveyard`,
  `on_kill`, `on_summoned`, `on_turn_end`, `on_turn_start`, `on_activate`, `on_cast`, every `on_choice`). A script
  error in `can_activate`, `can_cast`, `choice_options`, `on_field`, `on_attack`, `on_heal`, the trap hooks and
  `cost`. Rules in `docs/mechanics.md` (Mực nước). Cards: Thủy Tinh, Sơn Tinh, Sóng Thần, Văn Lang, Lạc Hầu.

## Trap results

What `on_trigger` may return. Any value or combination not listed is invalid: logged, counted as `{}`, trap still
spent. A negated trap applies nothing.

- `attacked`:
  - `attacker_atk = n`, -9..0: the attacker's effective ATK for that battle (floor 0, never stored).
  - `target_def = n`, 1..9, alone or with `attacker_atk`: the attacked monster's DEF for that battle only; ignored
    for a direct attack; invalid with `cancel` or a non-empty `redirect`.
  - `cancel = true`, optional `attacker_stance = "defense"` (see Cancelled attacks in `docs/mechanics.md`).
  - `redirect = {slots}` (`EFX-035`): non-integer slots invalid.
  - `destroy = "attacker"` (`EFX-064`): alone or with `cancel` (`attacker_stance` then moot); invalid with a non-empty
    `redirect`, non-zero `attacker_atk` or `target_def`. `TrapResult.DestroyAttacker`.
  - `ward = "destroy" | "damage"`: invalid with `cancel`, `redirect`, `target_def` or `destroy`; fine with
    `attacker_atk`. `TrapResult.Ward`.
  - `attacker = "hand" | "deck"` (`TrapResult.AttackerTo`): Thu hồi the attacker if still the same unit in its slot;
    the attack is not resumed. Invalid with `cancel`, a non-empty `redirect`, non-zero `attacker_atk`, `target_def`,
    `destroy` or `ward`.
  - `draw = 1..2` (`TrapResult.Draw`): the trap's owner draws after the result; a draw from an empty deck loses (`RUL-032`).
  - Answer order with `attacker`/`draw`: `trap`, `effect`, `on_trigger`, the trap leaves its zone, the `attacker`
    recall, `draw`, then the attack resumes only if the attacker is still there.
  - `token = "<token id>"` (`TrapResult.Token`, `EFX-070`): a declared token the owner places through the placement
    steps after the attack's own steps; no free slot drops it.
  - `lock_attacker = true` (`LockAttacker`): the attacker, if still the same unit, is locked through its owner's next
    turn (`AttackLockTurn = turn + 2`, event `lock`; `lockUnit` keeps the longer lock). Invalid with `attacker` or
    `destroy`. Without `cancel` the attack resolves.
  - `summon = { id }` (`Summon`): the owner Triệu hồi ĐB that monster from hand or deck, then the attack moves onto
    it as a one-slot redirect; the trap's `target_def` is dropped. Invalid with `cancel`, a non-empty `redirect`,
    `attacker`, `destroy`, `ward`. Source step: window `summon_source`, private, options `hand` / `deck`, card = the
    trap; it **always opens when a copy exists**, even with one option.
- `opp_summon`: `summoned = "return"` (random hand position, like Thu hồi), `"destroy"`, `"sleep"`
  (`SummonTrapSleep`: Phòng thủ via `change_stance` `detail` `effect`, locked through its owner's next turn), or `{}`.
  `reveal_sets = true` (`SummonTrapRevealSets`, alone): every face-down card of the summoner becomes `Shown`.
- `opp_effect`: `negate = true` (marks the link below; no other call can negate), `ward` (alone or with `negate`;
  `ChainTrapResult.Ward`), `opp_draw = 1..2` (`ChainTrapResult.OppDraw`; alone or with `negate` / `ward`; 0, 3, a
  non-integer or non-number invalidates the whole result). The opponent of the trap's owner draws: with `negate`,
  right after the `negate` event (via the link's `onNegate`); without, when the trap resolves (normal draw path,
  a draw from an empty deck loses, `RUL-032`). `opp_draw` is not a key of other trap results. Card: Nullify
  (`{ negate = true, opp_draw = 1 }`, no gate).
  - `opp_mill = 1..5` (v70, `EFX-086`, `ChainTrapResult.OppMill`; alone or with any other key; 0, 6, a non-integer or
    a non-number invalidates the whole result): when the trap's link resolves, the top n cards of the deck of the
    trap owner's **opponent** go to their graveyard in order, one public `mill` {player, card} each, Xuống mộ fires
    (the `ctx.mill_opp` path, `Game.millTop`); a short deck mills what it holds and never loses. It lands before the
    answered link resolves, so a draw below reads the new top. Order inside one result: ward, `deck_lock`,
    `summon_draw`, `opp_mill`, then `opp_draw`.
- `opp_draw_effect` (v70): the `opp_effect` keys (`negate`, `ward`, `opp_draw`, `opp_mill`). Card: Bottomless Well
  (`{ opp_mill = 3 }`, no gate).
- `from_hand` (v64): the `opp_effect` keys (`opp_mill` included, v70), plus two **hand-only** keys (invalid on a set trap, the whole result then
  counts as `{}`):
  - `deck_lock = true` (`ChainTrapResult.DeckLock`): until the end of the turn in progress the **answered** side
    (the opponent of the hand trap's owner) cannot take a card from its deck into its hand by an effect (every `draw`, `opp_draw`, search, `take_revealed`, a
    trap's `draw`, the summon draw). The Draw phase and the opening deal are not blocked, and a locked draw from an
    empty deck does not lose. Public `deck_lock` event.
  - `summon_draw = 1 | 2` (`ChainTrapResult.SummonDraw`): until the end of the turn, each Special Summon by the owner's
    opponent draws 1 for the owner, at most that many times (a draw blocked by `deck_lock` still uses one). Other values invalidate the result.
  - Order inside one result: ward, `deck_lock`, `summon_draw`, `opp_mill`, then `opp_draw`. Cards: Moth Spirit
    (`{ negate = true }` against a spell), Hush Crow (`{ deck_lock = true }`), Night Owl (`{ summon_draw = 2 }`).
- `ally_battle_destroyed`: `destroy = "killer"` (`BattleDestroyResult.DestroyKiller`), `damage = 1..9` (v66, `EFX-091`,
  `BattleDestroyResult.Damage`: effect damage to the trap owner's opponent through `damageFrom`, after the killer's
  destroy when both are set), both, or `{}`. Cards: Promise (`destroy`), Backfire (`damage = 3`).

## Card-data rules read by the engine (no script)

- `draws: true` on an `effects.list` line (v70, `EFX-086`; `engine.Effect.Draws`): by the line the **activator** (its
  controller) draws or searches a card from their deck to their hand (`ctx.draw(ctx.owner, …)`, alone or beside a draw
  for the opponent, `ctx.search`, `ctx.take_revealed`, or a trap / hand-trap result `draw`, `summon_draw`), so an
  `opp_draw_effect` trap may answer its link (owner decision 2026-12-08). A line by which only the opponent draws
  (`ctx.draw(1 - ctx.owner, …)` alone, a result `opp_draw`: Heaven's Bounty, Nullify) is not labelled; neither are
  graveyard to hand, a steal from a hand (`take_random_opp_hand`), `create_card` and the Draw phase. A label on an `on_field`
  line is a load error (it is never a link). Engine-only: never serialised (no view, `/api/cards`, MCP result or
  prompt carries it). `TestShippedDrawsLabelsMatchScripts` (`internal/cards`) fails when a script calls a draw or
  search (outside comments) and no line of its card is labelled, or the reverse, unless `drawsLabelExceptions` names the
  card with its reason (today `heavens_bounty` and `nullify`: they draw only for the opponent); the check is per card,
  so with several lines the author labels the right one (29 cards labelled at `EFX-086`).

- `summon_by_tag: <tag>` (monster; `Card.SummonByTag`): never Normal Summoned or Set; enters only through a
  `summon_card` run by a card with that tag. `summon_self`, summon traps and every other special summon refuse it.
  Card: Mi Nuong (`summon_by_tag: offering`, `one_per_field`).
- `tags` on cards (`engine.Tags`, `offering` = Lễ vật, `kaiju` = Cự Thú; `GET /api/tags`).
- `tag_limit: <tag>` on a monster (`EFX-076`; must be one of its `tags`): a field that holds a unit with that tag
  refuses the card, in every placement that checks `one_per_field` (`fieldRefuses`); a foreign unit counts for its
  controller's field; a `summon_opp` checks after its sacrifices. `summon_free: {opp_tag}` on a monster: the
  `summon_free` action (`docs/mechanics.md`). Card: River Serpent (`river_serpent`, MYT 97).
- `one_per_field: true` on a monster: a summon or placement is refused while the owner's field holds the same id;
  rechecked at `landPlacement`; trap summons check it in `trapSummonZones` and `placeTrapSummon`.
- Equip data: `def`, `flying`, and `bonus: { name, atk }` (`EquipStats.Bonus`, read in `spellBonus`: extra ATK on
  the unit named `name`). Iron Horse is an equip with no faction limit.
- Environment `def` (1-9) beside `atk` (`EnvStats.DEF`): read live into `defAura` (`envDEF`, matched by
  `envReaches`), so battle, the view's `def_aura` (capped at `MaxDEF`) and the Mực nước recall agree. Hung Temple
  (`den_hung`, `environment: {def: 1, faction: lac_hong}`): `can_activate` needs a Phe Lạc Hồng monster in the own
  graveyard; `on_activate` opens one public step `card`, no skip (one option per distinct id, `card` set, at most
  16); `on_choice` is `grave_to_deck(id)` then `heal(2)`. UI: log "<ai> xáo <lá> từ mộ vào deck",
  `boardEffects` kind `graveToDeck`, then the shuffle; `envBonusLine` prints "+N DEF".
- `summon_to: opponent` (monsters only; `Card.SummonTo`; sets `no_special_summon`): its Triệu hồi thường lands on
  an empty slot of the opponent's field. A load error with a Hiến tế, `sacrifice_match`, `sacrifice_all` or Hiện
  diện cost, with a `summoned` effect, or on a spell or trap; an `hp` cost is allowed.
- `attack_needs: {name | contains | faction}` (`EFX-072`; Hiện diện's parser and matcher; `Card.AttackNeeds`):
  while no **other** own unit matches (a token counts by name), `attackActions` lists no attack for it
  (`attackAsleep`); stance changes and activations stay legal; read live. Views carry `attack_asleep`. UI: "Đang
  ngủ" pill (`CounterPills` `asleep`, `counter.asleep`), chip "Chỉ tấn công khi có X trên sân của bạn". Card:
  Sleeping Beauty (MYT 85, `attack_needs: { name: "Prince Charming" }`, `CRD-017`).
- Exposed face-down cards (`EFX-063`): visible to the opponent when its zone is `Shown` (`SpellSlot.Shown`, kept
  until the card leaves its zone) or while its side's field holds a unit with `exposes_sets: true`
  (`Card.ExposesSets`, read live; the controller's side). `Game.setVisible(p, z)` is the one check: `Game.side` gives
  the opponent the full card and marks `exposed: true` for both seats, `SpellCards` names it (`face_down` stays
  true), `MaskHidden` treats it as public. Still face down and **still fires** (owner decision). `logExposures` at
  the end of every `Apply` emits public `expose` {player = owner, card, zone} once per stretch
  (`SpellSlot.ExposeLogged`, reset when hidden); `ViewEvents` still blanks `set`. Cards: My Chau (`exposes_sets`,
  only while on the field; `on_field` returns 0; Bị phá one `pearl_token`; Divine Crossbow reads her name for +2),
  Fiery Golden Eyes (`opp_summon`, gate = an opponent face-down card in `spell_cards()`, `reveal_sets`). UI: "Lộ"
  pill (`SpellZone`, `data-face-down="exposed"`), log "<lá> của <ai> bị lộ".
- `hatch: { at, into, count }` on a token (`EFX-057`; `cards.Token.Hatch` -> `engine.Hatch{At, Count, Into Card}`,
  copied by `tokenCard`, `PlaceToken`, `SummonToken`): at its owner's turn start, after the draw and before the
  monster Đầu lượt links (`hatchUnits`), it gains an `egg` counter ("Trứng", unit kind, max 2); at `At` it leaves the
  field (event `hatch` {player, card, slot}) and `Count` placements of `Into` are queued for its owner (engine slot and
  stance steps; owner decision).
- `deflect: true` on a monster (`EFX-067`; `Card.Deflect`): when an attack on it is about to resolve
  (`resumeAttack`, after the defender's trap window), once per turn per unit (`Unit.DeflectTurn`, used by any answer)
  and while its owner has another unit, a **public** decision for its owner (window `deflect`, card = the unit,
  `slot:<n>` per other own unit + `skip`; `openDeflect` / `answerDeflect`) moves the attack (`retarget`, Khiêu khích
  ignored). The human timeout picks `skip`. Never on a direct attack. UI title "Chuyển đòn tấn công (<card>)".
- Cards: Au Co (Khi được Triệu hồi thường one `egg_sac_token`; Xuống mộ a private step over the deck's Lạc Hồng
  spells and traps, then `search`), Cuoi (`recall`, `deflect`).

## Card notes

One line per card the API sections name for rules.

- Lucky Rummage: `discard` in a cast choice (private).
- Oath of Two Blades (v71, `EFX-093`): `can_cast` reads `has_card` (hand, deck) and `own_field()`; `cost` =
  `pay_hp(5)` + `skip_battle()`; private steps `es`, `dk` / `dk:e`, `kc` / `kc:d` / `kc:ed` (the suffix names the
  hand materials still owed); `sacrifice(slot)` / `discard(id)` in the cast `on_choice`, then the short-form
  `summon_card(zone, "knight_commander")`, allowed because the spell carries tag `oath` (Knight Commander's
  `special_by_tag`). Details in `docs/mechanics.md`.
- Dragon Tomb: `can_cast` = HP > 3, a free slot (`#own_field() < max_field()`), a Phe Rồng monster in the graveyard;
  `on_cast` pays 3 HP, two public steps with no skip (`card`), then `summon_card("grave", id)` with placement steps.
- Grave Calling / Wayfinding: gate needs a deck card of the kind; one private step `card:<id>` (at most 15 by name)
  plus `skip` "Bỏ qua"; `mill` / `search`. UI log "<who> đưa <card> từ deck xuống mộ" / "<who> lấy <card> từ deck
  lên tay"; a `search` flies into the hand face up for both, landing at `hand_idx` (`handArrivals`).
- Deck-search monsters: Kinh Duong Vuong, Cao Lo, Golden & Silver Horn Kings, Hung King XVIII, Taishang Laojun
  (prompts on every Normal Summon); Heavenly Soldier (Xuống mộ, any Tây Du card but a Soldier, `CRD-041`).
- Trap aftermath: Spider Web; Brick House Pig (Taunt); Brick Wall (gate = a free slot + a Pig in hand or deck);
  Cursed Spindle; 72 Transformations adds the Monkey Clone token on a Sun Wukong target. UI: `DecisionDialog` titles
  the source window "Triệu hồi từ <trap>"; the waiting hint names no card.
- Lang Lieu: Khi được Triệu hồi thường `create_card("square_rice_cake")`. UI: "Tạo ra" badge (`Hand`,
  `data-created`), log "<ai> tạo 1 lá <lá> trên tay".
- Dark Elf: `summon_self({stance = "defense"})`; one free slot summons directly, several open the slot step.
- Dragon Matriarch: gate `#ctx.own_field() < ctx.max_field()`.

## Firing rules

- The engine emits the `effect` event and calls the hook only when `Effects.Handles(card.ID)` is true (a loaded
  script) and the card's trigger matches (`Card.HasTrigger(t)` plus `Handles`). A nil `*Runner` handles nothing.
- `effect` `Detail` is the trigger:
  - `kill`: the attacking monster destroys a defender and survives;
  - `destroyed`: a field monster with that trigger is destroyed (before the card reaches the graveyard);
  - `graveyard`: once the card is in the graveyard by any non-token route (`toGraveyard`): destroyed on the field, or
    discarded from the hand in the End phase.
- Several effects: each listed trigger fires on its own event with its own `effect` event. Two on one event: Bị phá,
  then Xuống mộ; the attacker's Tiêu diệt after the defender's. Two offering effects open two decisions in that
  order; `view.decision.trigger` carries the one that offered.
- Goblin Scout is `graveyard` (draws when destroyed *and* when discarded); Slime is `destroyed`.
- `on_field` never fires and emits no event; the engine only reads it for ATK/DEF.

## Load errors

Load errors stop startup, naming the file:

- script missing, too large (64 KiB), does not compile, fails at its top level;
- defines no known hook, or an unknown `on_*` function;
- lacks the hook of a listed trigger (`card trigger "graveyard" needs hook on_graveyard but the script defines
  on_destroyed`);
- defines a hook whose trigger the card does not list;
- defines only one of `choice_options` / `on_choice`;
- trigger on the wrong card type (see the trigger table); `can_cast` without `cast`; `can_activate` without
  `per_turn`; `can_trigger` without a trap effect; `on_heal` / `on_leave` without its trigger or the reverse; `cost`
  without `per_turn` / `from_graveyard` / `cast`; a trap with any trigger pair other than `attacked` + `opp_effect`,
  or three effects; `draws: true` on an `on_field` line (card loader).

Scripts are opened through `os.Root` with bare `.lua` names only (`cards.ValidScriptName`).
