# Turn-wide wards: Guardian Veil and Warding Charm (EFX-055 cards 3 and 4) — design

Owner approval 2026-11-30 (answers in chat). Lua API v39.

## Why

Two of the eleven faction-less cards (`EFX-055`, approved 2026-11-28) are traps that protect for the rest of
the turn: card 3 "ngăn quái bị huỷ trong lượt", card 4 "ngăn mọi thiệt hại vào bản thân trong lượt". The
owner wants them to answer both an attack (before the damage, like Yu-Gi-Oh!'s Waboku) and an effect.

## Goals

- A trap may list **two** triggers, `attacked` and `opp_effect` (one effect per trigger), sharing one
  script; either window can fire it.
- Two per-side, turn-long protections in the engine: no destroy, no damage.
- Cards Guardian Veil (BAS no 64) and Warding Charm (BAS no 65), with art.

## Non-goals

- Other trap trigger pairs (only `attacked` + `opp_effect` are allowed together).
- Protecting from Tự huỷ, Hiến tế, Thu hồi or HP costs.
- A gate that reads whether the answered link would destroy or deal damage (owner: it may fire for nothing).

## Approaches

1. **Chosen: side flags read at the two choke points.** `noDestroyTurn[p]` / `noDamageTurn[p]` hold the
   last turn the ward lasts (active while `g.turn <= flag`, no reset, like `AttackLockTurn`); `battleDestroy`
   / `destroyByEffect` check the first, `damage` checks the second. One place each, every source covered.
2. Per-unit flags (like a Bất tử grant): misses units placed after the trap fired this turn, and card 4 is
   about the player, not a unit.
3. Event-time cancellation (rewrite each destroy/damage as it is announced): more paths to patch, easier to
   miss one.

## Engine (`internal/engine`)

- `Game.wardDestroy[2]`, `Game.wardDamage[2]` (turn numbers; 0 = none). Active while `g.turn <= value`.
- **No destroy (card 3):** while active for side p, a battle destroy of p's unit and `destroyByEffect` of
  p's unit do nothing to the unit; a public event `ward` with `detail` `"turn"` (player = p, card, slot) is
  emitted instead (so the log and UI can say why). Battle HP damage still applies. Tự huỷ, sacrifice,
  return to hand are untouched. A unit protected this way is not "destroyed", so its Bị phá / Xuống mộ do
  not run, Tiêu diệt does not fire, and the battle-destroy trap window (`EFX-064`) does not open for it.
- **No damage (card 4):** while active for side p, every `damage` to p (battle and `ctx.damage`) is 0: no HP
  change, no `hp_zero`; a public event `ward` with `detail` `"damage"` (player = p, `amount` = what was
  prevented) is emitted. HP costs (`pay_hp`, summon HP cost, upkeep) are not damage and still apply.
- **Setting a ward:** trap hooks are read-only, so the ward comes in the trap result (below), never through
  a Lua call; the engine sets the trap owner's flag to `g.turn` (the current turn) when the link resolves.
- **Trap result:** `TrapResult.Ward` (`"destroy"` | `"damage"` | `""`) for `attacked`, and the same key on
  the `opp_effect` result (beside `negate`). Applied when the trap's link resolves, before the attack or the
  answered link continues, so a ward fired in the `attacked` window covers that battle.
- **Views:** `SideView.wards` `["destroy"|"damage"]` (omitted when none) while active.
- A trap with both triggers: firable in either window under the usual rules (face down, set in an earlier
  turn, `can_trigger` true for that trigger). It fires once (it leaves the zone).

## Lua (`internal/effects`, v39)

- Load: a trap may list `attacked` and `opp_effect` together (exactly these two, each once); every other
  combination of two or more trap effects stays a load error. One `on_trigger` / optional `can_trigger`
  serves both; `ctx.trigger` tells which.
- `on_trigger` result: `ward = "destroy" | "damage"` allowed for `attacked` (alone, or with
  `attacker_atk`; not with `cancel`, `redirect`, `target_def`, `destroy`) and for `opp_effect` (alone or with
  `negate`). Anything else invalid: logged, `{}`.

## Cards (`data/cards/basic.yaml`, faction-less, rare, no limit; normal + foil + fullart with art)

| no | id | name / name_vi | effects (both triggers) |
|---|---|---|---|
| 64 | `guardian_veil` | Guardian Veil / Màn Chắn Thiêng | "Lượt này, quái của bạn không bị phá huỷ." → `{ward = "destroy"}` |
| 65 | `warding_charm` | Warding Charm / Bùa Hộ Thân | "Lượt này, bạn không nhận sát thương." → `{ward = "damage"}` |

No `can_trigger`: either window opens whenever the trap is set from an earlier turn (owner Q1: it may be
fired against an effect that neither destroys nor damages). The effect text is the same on both trigger
entries.

## UI and agent

- A "Hộ thân" style pill on the side while a ward is active (`SideView.wards`), text "Lượt này quái không bị
  phá" / "Lượt này không nhận sát thương"; log lines for `ward` `turn` ("<card> không bị phá (Màn Chắn
  Thiêng)" or similar) and `ward` `damage` ("<who> không nhận N sát thương").
- Agent prompt and `play` description: the two cards, that they fire from either window.
- Rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).

## Owner decisions 2026-11-30

Q1 two triggers (`attacked` + `opp_effect`), firing on any opponent link; Q2 the scope above (card 3: battle
and effect destroys, damage still applies; card 4: battle and `ctx.damage`, not HP costs); Q3 lasts until
the end of the turn it fired in; Q4 card 3 during an attack: the attack happens, damage applies, the monster
stays; both together stop both; Q5 names Guardian Veil / Màn Chắn Thiêng and Warding Charm / Bùa Hộ Thân,
rare, no limit.

## Left to the builder

Helper names; where exactly `ward` is checked inside `battleDestroy` / `destroyByEffect` / `damage`; test
names; the exact pill and log wording within the lines above.
