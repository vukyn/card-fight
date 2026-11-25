# Elite Swordsman and Dark Knight effects (EFX-018, EFX-019)

Owner request and approval, 2026-11-25 (rules settled in TODO `EFX-018`/`EFX-019`; mechanism and texts approved in
the conversation).

## Intent

- **Elite Swordsman** (6/4, epic, Thiện) makes up for its lower ATK: when destroyed it brings a Squire back, and
  while on the field it lifts the rest of its owner's field.
- **Dark Knight** (8/4, epic, Ác) weakens what it attacks and can buy a second attack with life.

## Card texts (exact)

- Elite Swordsman:
  - Bị phá (`destroyed`): `Triệu hồi ĐB 1 Squire từ tay, mộ hoặc deck.`
  - Trên sân (`on_field`): `+1 ATK cho mọi quái khác của bạn.`
- Dark Knight:
  - Khi tấn công (`attack`): `quái bị tấn công −2 ATK / −2 DEF trong trận đó.`
  - Mỗi lượt (`per_turn`): `trả 2 HP: được tấn công thêm 1 lần.`

## Owner decisions

1. Squire source: hand, graveyard or deck; several Squires: the first match per zone (`summon_card` rule; the
   graveyard's first = oldest). A deck take reshuffles.
2. The Elite aura covers the owner's **other** monsters, tokens included; several sources add up (two Elites +2).
3. Dark Knight's −2/−2 applies only while the battle difference is computed, then the target is back to its
   stats; floor 0; it subtracts from the target's effective ATK/DEF (bonuses and aura included); not on a direct
   attack; if the target self-destructs on `targeted` there is no battle and nothing changes.
4. The 2 HP is paid first, as an activation in Main 1 (or Main 2), legal only while HP > 2; it grants this Knight one
   extra attack this turn; once per turn.
5. New trigger keyword **"Khi tấn công"** (`attack`).

## Approaches considered

- **Extend existing hooks (chosen):** `on_field` may return `{self, others}`; a read-only `on_attack` hook returns
  the target modifier; `pay_hp` / `grant_extra_attack` in `on_activate`. Small API growth, generic for later cards.
- **Card-specific engine code** (hard-code Elite/Knight). Rejected: every new card would need engine work.
- **Stored debuff on the target** for −2/−2. Rejected by the owner: battle-time only.

## Design

### Engine

- **Graveyard source for `SummonCard`:** zone `ZoneGrave` (`"grave"`): takes the first card with the id from the
  owner's discard (oldest first), places it like hand/deck takes (no cost, no turn summon, may attack, no stance
  change that turn). `HasCard(ZoneGrave, id)` answers in private choice hooks like the other zones (the graveyard is
  public, but the Elite's source step mixes it with hand/deck, so it stays private there). Event `summon` gets
  `from: "grave"` so the UI flies it from the graveyard pile.
- **Aura to others:** `FieldEffects` result becomes `FieldBonus{Self, Others int}`. A unit's `atk_aura` = its own
  `Self` + the sum of `Others` from every **other** unit with an `on_field` effect on the same field (tokens get
  others' aura too; tokens never give one). Same 0-99 caps, still one `atk_aura` in views; battle uses it.
- **`attack` trigger** (`TriggerAttack`): when a monster with an `attack` effect attacks a monster (after a
  `targeted` self-destruct check, only if a battle happens), the engine calls `OnAttack` (read-only) which returns
  `AttackMod{TargetATK, TargetDEF int}` (each −9..0). Battle computes with the target's effective ATK/DEF plus the
  modifier, floored at 0. An `effect` event (detail `attack`) is emitted before the battle, and the battle event
  carries the modifier (`Event.Mod` e.g. `"-2/-2"`) so the log can say the target fought at −2/−2. Nothing stored.
- **Extra attacks:** `Unit.ExtraAttacks int` (`extra_attacks` in views, omitted when 0). An attack is legal for a
  unit that has not attacked, or that has attacked and has `ExtraAttacks > 0` (attacking again consumes one). Reset
  at the owner's turn start (with `Attacked`). Stance-change rules unchanged (a unit that attacked cannot change).
- **HP payment from an effect:** `EffectAPI.PayHP(n int) error` in OnActivate only: legal only when the owner's HP
  > n (else error, nothing paid); emits `cost` (amount n) like Trả máu; never ends the game.
- **`EffectAPI.GrantExtraAttack() error`** in OnActivate for a field source (`per_turn`): +1 `ExtraAttacks`.
- **Gate:** `can_activate` may read `OwnerHP()` (public) besides counters.

### Lua API v7

- `on_field(ctx)` may return a number (self, as today) or `{ self = n, others = m }` (each 0-99 integer; anything
  else counts 0 and is logged).
- Hook `on_attack(ctx)` for trigger `attack`: read-only; returns `{ target_atk = a, target_def = d }` with integers
  −9..0 (missing = 0; anything else = no modifier, logged).
- `ctx.pay_hp(n)` (1-99, `on_activate` only), `ctx.grant_extra_attack()` (`on_activate` as `per_turn` only),
  `ctx.owner_hp()` (in `can_activate` and every hook; public).
- `summon_card` / `has_card` accept zone `"grave"`.

### Cards

- **Elite Swordsman** (`elite_swordsman.lua`): `on_destroyed` -> `offer{ step = "source", private = true }` while a
  slot is free; `source` options `hand` / `Từ tay`, `grave` / `Từ mộ`, `deck` / `Từ deck` for zones holding
  `squire`, plus `skip` / `Bỏ qua` (always opens, `EFX-008` rule; first step drops when no slot is free); then
  `slot:<zone>` (free slots, `Ô <n+1>`), then `stance:<zone>:<n>` (`attack` / `Tấn công`, `defense` / `Phòng thủ`),
  `summon_card(zone, "squire", n, stance)`. `on_field` -> `{ self = 0, others = 1 }`.
- **Dark Knight** (`dark_knight.lua`): `on_attack` -> `{ target_atk = -2, target_def = -2 }`; `can_activate` ->
  `ctx.owner_hp() > 2`; `on_activate` -> `pay_hp(2)` then `grant_extra_attack()`.

### UI

`extra_attacks` shows as a small pill `+1 lượt đánh` on the board unit (same placement rules as counters: never
over ATK/DEF) and in the detail; the log reads the battle `mod` ("<mục tiêu> đánh với −2/−2") and `summon` from
`grave` ("từ mộ"); keyword "Khi tấn công" (`keyword.attack` colour); rules dialog + HowToPlay explain both cards,
aura to others, the attack trigger and extra attacks. The graveyard pile is the fly-from point for `from: "grave"`.

### Agent

Prompt: Khi tấn công, aura to other monsters (atk_aura is the sum), extra attacks (`extra_attacks`, attack again
while > 0), the Elite's three steps (graveyard as a source), Dark Knight's activation (HP > 2).

### Docs

CLAUDE.md (API v7, triggers, views, battle), HowToPlay, TECHNICAL_OVERVIEW, TODO (close EFX-018, EFX-019).

## Guards (tests)

- Engine: aura others sums from two sources, excludes self, includes tokens, cap; `attack` modifier floors at 0,
  subtracts from effective stats, none on direct attack / targeted self-destruct, nothing stored; extra attack lets
  a unit attack twice, consumed, reset at turn start; `PayHP` refuses when HP <= n; grave summon takes the oldest.
- Sandbox: argument / permission errors for every new call and return shape.
- Cards: Elite flows from hand, grave, deck; skip; private source; aura on own others only; Knight −2/−2 battle
  outcomes (a 6/4 defender fights as 4/2), extra attack flow and HP cost, gate at HP 2 vs 3.
- MCP: Elite source step leaks no hand/deck Squire to the agent; `extra_attacks` visible.

## Non-goals

Other cards; debuffs that persist; more than one extra attack per activation.
