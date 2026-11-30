# Traps that destroy a monster (EFX-064) — design

Owner approval 2026-11-30 (answers in chat). Lua API v38.

## Why

Three planned traps destroy a monster: Lời Hẹn Ước (Lạc Hồng), Táo Độc (Cổ Tích), Thiên La Địa Võng
(Tây Du). The effect-destroy path exists (`destroyByEffect`, Arcane Ward, `EFX-055`), but no trap can
use it, and no trap answers "your monster was destroyed in battle". This item adds both and ships the
one card whose faction exists: Lời Hẹn Ước.

## Goals

- A new trap trigger `ally_battle_destroyed` = "Khi quái của bạn bị phá trong chiến đấu".
- A trap result that destroys a monster by effect: `destroy = "killer"` (the new trigger) and
  `destroy = "attacker"` (attacked traps).
- `flying` on `ctx.event.attacker` in attacked-trap hooks (Thiên La later).
- Card Lời Hẹn Ước (Promise), MYT no 10.

## Non-goals

- Táo Độc and Thiên La Địa Võng themselves: they ship with `CRD-017` / `CRD-016` (their factions);
  this item only makes them buildable.
- Destroying any other target (a chosen monster, a spell).

## Approaches

1. **Chosen: a third trap window, modelled on the summon window.** After the battle step, a list of
   firable `ally_battle_destroyed` traps opens a private `window: "trap"` decision; the fired trap is
   link 1 of a chain, like the `attacked` and `opp_summon` windows. Reuses the timeout, WS deadline,
   `wait_for_my_turn`, chain answers and redaction.
2. A Bị phá-style triggered effect on the trap: traps are face down in zones, not units; the trigger
   queue only fires for cards that own an event. Would bend the trigger model.
3. A trap answering the `chain` window of the destroyed monster's Bị phá: misses monsters without a Bị
   phá and makes the trigger depend on another card's effect. Rejected.

## Engine (`internal/engine`)

- `TriggerAllyBattleDestroyed = "ally_battle_destroyed"`; a trap-only trigger like `opp_summon`.
- **When the window opens.** At the end of a battle's `values` step, for the side whose monster the
  battle destroyed (really destroyed: not saved by Bất tử), if the monster that destroyed it (the other
  unit of that battle) is still the same `*Unit` in its slot and the game is not over. A tie (both
  destroyed) opens nothing (owner, Q1). Either seat: the attacker's own monster dying in its own turn
  opens its owner's window too (owner, Q2: the first trap that can fire in its owner's turn).
- **Order (owner, Q3):** after the battle damage and after the destroyed monster reached the graveyard,
  **before** its Bị phá / Xuống mộ run. The trap's chain resolves first; then the queued Bị phá /
  Xuống mộ (and the attacker's Tiêu diệt, `after_attack`, Thu hồi) continue as today.
- **Firable:** face down, set in an earlier turn (`SetTurn != turn`), trigger `ally_battle_destroyed`,
  a loaded script, `can_trigger` true (optional gate, read-only, as for `attacked`).
- **Decision:** private, `window: "trap"`, trigger `ally_battle_destroyed`, decider = the destroyed
  monster's owner, options `trap:<zone>` (trap name) + `skip` "Bỏ qua"; the human 45 s timeout picks
  `skip`. No `declare` event.
- **Answer:** `trap` event, the trap becomes link 1 (`startChain`), the opponent may answer it with an
  `opp_effect` trap; on resolve: `effect` (`detail` `ally_battle_destroyed`), `on_trigger`, the trap
  to the graveyard, then the result.
- **`ctx.event`** for this trigger: `{destroyed = {slot, id, name, faction}, killer = {slot, id, name,
  faction, atk}}`, public data (both cards were on the field), `faction` `""` for a token.
- **Result `{destroy = "killer"}`:** if the killer is still the same `*Unit` in its slot and the game is
  not over, `destroyByEffect` (Arcane Ward keeps it with a `ward` event; Bất tử never saves). `{}`:
  nothing. Any other shape: logged, counts as `{}`.
- **Attacked traps, result `destroy = "attacker"`:** alone, or with `cancel = true` (and optionally
  `attacker_stance`, though a destroyed attacker has no stance); invalid with a non-empty `redirect`,
  non-zero `attacker_atk` or `target_def` (logged, whole result `{}`). Order: the cancel (if any) first, then
  the attacker is destroyed by effect if still in its slot; without `cancel` the attack is not resumed
  when the attacker is gone (existing resume guard).
- `ctx.event.attacker.flying` (boolean) in `attacked` hooks.

## Lua (`internal/effects`, v38)

- Load: a trap's one effect may use trigger `ally_battle_destroyed`; it needs `on_trigger`,
  optional `can_trigger`. Both read-only, like the other trap hooks.
- `on_trigger` result keys per trigger: `attacked` gains `destroy = "attacker"`; `ally_battle_destroyed`
  takes only `destroy = "killer"` (or `{}`).
- Keyword `ally_battle_destroyed` "Khi quái của bạn bị phá trong chiến đấu" / "When Your Monster Is
  Destroyed in Battle", a trap-tone colour token (`keyword.ally_battle_destroyed`), EN twins in
  `data/cards/GLOSSARY.md`.

## Card (`data/cards/myt.yaml`, no 10)

`promise`, Promise / Lời Hẹn Ước, trap, rare, faction `lac_hong`, no limit; effect `ally_battle_destroyed`
"quái đã phá nó cũng bị phá." / "the monster that destroyed it is destroyed too."; script
`on_trigger` returns `{destroy = "killer"}`, no gate. Printings normal + foil + fullart; art later.

## UI and agent

- `DecisionDialog` titles the window "Phản hồi quái bị phá" and names the destroyed monster and its
  killer from the last `destroy` / `attack` events; the waiting hint names no card.
- The agent prompt and `play` description cover the new window (`choose:trap:<ô>` / `choose:skip`,
  can come in the agent's own turn).
- Rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).

## Left to the builder

Helper names, how the window hooks into the battle steps (as long as the order above holds), test
names, the exact dialog wording within the title above.
