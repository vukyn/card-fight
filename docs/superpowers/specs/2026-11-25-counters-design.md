# Counters, self-sacrifice activations: Dragon Whelp and Squire (EFX-011, EFX-016)

Owner request and approval, 2026-11-25. Both cards share one mechanism, built once.

## Intent

- **EFX-011 Dragon Whelp** grows toward Legendary Dragon: each Tiêu diệt gives it a counter (max 2); with
  2 counters its owner may sacrifice it to special-summon Legendary Dragon from hand or deck.
- **EFX-016 Squire** evolves by how it is played: not attacking in a turn gives a Thiện counter, Tiêu diệt
  gives an Ác counter (each max 2, both kinds coexist); with 2 of a kind its owner may sacrifice it to
  special-summon Elite Swordsman (Thiện) or Dark Knight (Ác) from hand or deck.

## Owner decisions

1. Counters are public, belong to the unit, and vanish when it leaves the field.
2. Counter kinds: `growth` "Trưởng thành" (Whelp), `good` "Thiện", `evil` "Ác" (Squire); max 2 each.
3. Counter gains are passive; the sacrifice is the activated effect (Mỗi lượt, `EFX-005`).
4. The activation is legal only when the counters are there (a public condition); it never depends on the
   hand or deck.
5. The sacrifice happens at the last step: `Bỏ qua` at the first step keeps the unit (the activation is spent).
   The sacrificed unit goes to the graveyard as a sacrifice (Xuống mộ fires, no Bị phá, `RUL-005`).
6. The summoned card may take the sacrificed unit's slot.
7. Steps as `EFX-008`/`EFX-010`: first step private with `Bỏ qua`, then slot, then stance (public).
8. New trigger keyword **"Cuối lượt"** (`turn_end`): runs at the owner's End phase start for each of the
   owner's field monsters that lists it; `ctx.attacked` says whether that unit attacked this turn.

## Approaches considered

- **Generic counters + `can_activate` + `sacrifice_self` (chosen).** One mechanism serves both cards and
  later ones (EFX-018/019 may reuse counters).
- **Card-specific engine code** (a "Whelp evolve" action). Rejected: every new card would need engine work.
- **Always-legal activation that does nothing without counters.** Rejected: the UI would offer a useless
  "Kích hoạt" and waste the turn's activation.

## Design

### Engine

- `Unit.Counters map[string]int` (internal), shown in views as `counters: [{kind, label, count}]` in the
  catalogue order, omitted when empty. Labels come from `engine.CounterKinds`
  (`growth` "Trưởng thành", `good` "Thiện", `evil` "Ác"); `engine.MaxCounters = 2` per kind.
- `EffectAPI.Counter(kind string) int` — the running unit's count (0 when there is no unit or kind unknown).
- `EffectAPI.AddCounter(kind string) error` — +1, stays at `MaxCounters`; unknown kind is an error; only in
  the `kill` and `turn_end` hooks for a unit still on the field. Emits a `counter` event
  (player = owner, card, slot, `detail` = kind, `amount` = new count) when the count changes.
- `EffectAPI.SelfSlot() int` — the field slot of the unit the decision came from, or −1. An offer made in
  OnActivate for a field unit records that unit (pointer + slot); follow-up steps inherit it.
- `EffectAPI.SacrificeSelf() error` — only in OnChoice; the recorded unit must still be on its slot (same
  unit); it leaves the field to the graveyard as a sacrifice: `sacrifice` event, Xuống mộ fires, no Bị phá.
- **Activation gate.** Optional `engine.ActivationGate` interface on the Effects:
  `CanActivate(api EffectAPI, owner PlayerID, card Card) bool`. `activateActions` lists
  `activate:field:<slot>` for a `per_turn` unit only when the gate (if the card's script defines
  `can_activate`) returns true. The hook is read-only: only `Counter` answers.
- **`turn_end` trigger** (`engine.TriggerTurnEnd`): at End phase start, after the `own_turn_end`
  self-destructs, each of the current player's field monsters with a `turn_end` effect, in field order,
  emits `effect` (detail `turn_end`) and runs `OnTurnEnd`; `EffectAPI.Attacked() bool` reports
  `Unit.Attacked` for that unit. Allowed there: `add_counter`, `counter`, `draw`, `summon_token`; not `offer`.
- Deterministic; no new RNG use beyond `summon_card`'s deck reshuffle.

### Lua API v6

- `ctx.counter(kind)`, `ctx.add_counter(kind)` (kind: one of the catalogue ids, else script error).
- `ctx.attacked` (boolean) in `on_turn_end`.
- `ctx.self_slot` (number or nil) in `choice_options` / `on_choice`.
- `ctx.sacrifice_self()` in `on_choice` only.
- Hooks: `on_turn_end(ctx)` for trigger `turn_end`; `can_activate(ctx)` (optional, only with a `per_turn`
  effect, must return a boolean; error or non-boolean = not activatable, logged).
- Load: `can_activate` without a `per_turn` effect is a load error.

### Cards

**Dragon Whelp** (`dragon_whelp.lua`):
- `kill`: `+1 counter Trưởng thành (tối đa 2).`
- `per_turn`: `Khi có 2 counter Trưởng thành: hiến tế lá này, Triệu hồi ĐB Legendary Dragon từ tay hoặc deck.`
- `can_activate`: `counter("growth") >= 2`.
- Steps: `source` (private; `hand` / `Từ tay` if the hand holds `legendary_dragon`, `deck` / `Từ deck`
  likewise, `skip` / `Bỏ qua`; always opens) -> `slot:<zone>` (free slots + `self_slot`, `Ô <n+1>`) ->
  `stance:<zone>:<n>` -> `sacrifice_self()` then `summon_card(zone, "legendary_dragon", n, stance)`.

**Squire** (`squire.lua`):
- `turn_end`: `Nếu lượt này không tấn công: +1 counter Thiện (tối đa 2).`
- `kill`: `+1 counter Ác (tối đa 2).`
- `per_turn`: `Khi có 2 counter Thiện hoặc Ác: hiến tế lá này, Triệu hồi ĐB Elite Swordsman (Thiện) hoặc Dark Knight (Ác) từ tay hoặc deck.`
- `can_activate`: `counter("good") >= 2 or counter("evil") >= 2`.
- Steps: `pick` (private): for each reachable target and zone holding it, `elite:hand` /
  `Elite Swordsman, từ tay`, `elite:deck` / `Elite Swordsman, từ deck` (2 Thiện), `knight:hand` /
  `Dark Knight, từ tay`, `knight:deck` / `Dark Knight, từ deck` (2 Ác), plus `skip` / `Bỏ qua`; always
  opens -> `slot:<target>:<zone>` -> `stance:<target>:<zone>:<n>` -> `sacrifice_self()` then
  `summon_card(zone, <elite_swordsman|dark_knight>, n, stance)`.

Effect summons ignore the target's Hiến tế 1 and use no turn summon (`EFX-009`).

### UI

`Unit.counters?: {kind, label, count}[]`. Board and detail show each kind as a small pill
`<label> <count>` (e.g. `Thiện 1`, `Ác 2`); colour per kind from theme tokens `counter.<kind>`. The log
reads the `counter` event (`<lá>: +1 counter <label> (<n>)`). Keyword "Cuối lượt" (teal-green distinct from
`per_turn`) comes from `/api/keywords` like the others. Rules dialog + HowToPlay explain counters, Cuối
lượt, and both cards.

### Agent

Prompt: counters (public, per unit, `counters` in views), Cuối lượt, the two cards, that `activate:field`
appears only when the counters are there, and the three steps.

### Docs

CLAUDE.md (sandbox API v6, triggers, counters), HowToPlay, TECHNICAL_OVERVIEW (views, API), TODO: restore
the EFX-011 entry lost in `310bf93` and close EFX-011 and EFX-016.

## Guards (tests)

- Engine: counters cap at 2, vanish when the unit leaves; `counter` event; views carry labels in catalogue
  order; gate hides/shows `activate:field`; `turn_end` order (after own_turn_end self-destructs) and
  `Attacked`; `SacrificeSelf` refuses when the unit is gone or outside OnChoice; follow-up steps keep
  `SelfSlot`.
- Sandbox: argument and permission errors for every new call; `can_activate` validation at load.
- Whelp: two kills -> 2 counters (third stays 2); activation hidden at 0/1; full flow into its own slot
  from deck (`from: "deck"`, shuffle) and from hand; `Bỏ qua` keeps the Whelp; no Dragon anywhere -> only
  `Bỏ qua`; Legendary Dragon cost ignored; turn summon still available.
- Squire: Thiện after a turn without attacking, none after attacking; Ác on kill; both kinds coexist; pick
  options by counters and zones; both evolutions summon the right card.
- MCP: counters appear in the agent's view; private first step leaks no hand card (reuse the no-leak style).

## Non-goals

EFX-018 / EFX-019 effects; counters on graveyard cards or players; removing counters by effect.
