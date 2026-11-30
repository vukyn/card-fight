# DEF changes and timed ATK/DEF changes (EFX-059) — design

Owner approval 2026-11-30 (answers to the proposal, in chat). Lua API v37.

## Why

The Lạc Hồng list (`CRD-010`) fixed cards that raise DEF, and cards whose ATK/DEF change ends at a set
turn. Today battle reads `Card.DEF` raw (only `on_attack` can lower it, for one battle) and every ATK
gain (`ATKBonus`) lasts until the unit leaves. This item adds the engine pieces and ships the four
cards that need nothing else.

## Goals

- A permanent DEF bonus per unit, read by battle and every view.
- ATK/DEF changes on a unit that end at the end of this turn or at the end of the opponent's next turn.
- An effect that switches an own unit to defence.
- An attack trap that raises the attacked monster's DEF for that battle.
- Four cards: Thánh Gióng, Tre Đằng Ngà, 50 Lên Non 50 Xuống Biển, Núi Dâng.

## Non-goals

- DEF from environments or equips (Đền Hùng waits on `EFX-066`, Lò Luyện Đan on `EFX-062`, Lâu Đài
  Phép on the Cổ Tích faction, Voi Chín Ngà on `EFX-061`). Build that with those cards.
- A DEF aura through `on_field` (no card needs it).
- Lowering DEF permanently.

## Approaches

1. **Chosen: stored per-unit pieces, read live.** `DEFBonus` beside `ATKBonus`; timed changes as a list
   on the unit, each with the last turn it counts in, active while `turn <= until`, like
   `AttackLockTurn`. No reset step, no clock, belongs to the unit (lost on any leave).
2. Timed changes as engine-wide records swept at End phase: needs a sweep step and identity tracking
   when a unit leaves; more moving parts for the same behaviour.
3. Timed changes as counters: counters cap at 2 and carry no value; wrong shape.

## Engine (`internal/engine`)

- `Unit.DEFBonus int` (`def_bonus`, omitted when 0): DEF gained on the field, lost on leave.
  `Unit.EffectiveDEF()` = `Card.DEF + DEFBonus`, capped at `MaxDEF` = 99.
- `Unit.Mods []StatMod` (never serialised): `StatMod{ATK, DEF, UntilTurn int}`; active while
  `g.turn <= UntilTurn`. Lost on any leave; a Bất tử save keeps them.
- `g.effectiveATK(p, slot)` adds the active mods' ATK (cap 99, as today).
  New `g.effectiveDEF(p, slot)` = `EffectiveDEF()` + active mods' DEF, capped at 99.
- **Battle.** A defending unit's value is `max(effectiveDEF + Khi tấn công's target_def + trap
  target_def, 0)`. An attack-stance target still fights with ATK, so a DEF change does nothing there.
- **Views** (view copies only, like `atk_aura`): `atk_aura` also holds the active mods' ATK, so
  `card.atk + atk_bonus + atk_aura` is still the battle ATK; new `def_aura` = the active mods' DEF,
  so `card.def + def_bonus + def_aura` is the battle DEF (both capped to fit under 99); new `mods`
  `[{atk?, def?, until_turn}]` lists the active mods (omitted when none).
- **Event `buff`** now also carries `detail` `"def"` for a DEF gain (`amount` = DEF gained). A timed
  change emits one `buff` per non-zero stat with `until_turn` set (`Event.UntilTurn`, omitted when 0).
- **Effect stance change.** Event `change_stance` (existing type) with `card`, `slot`, `detail`
  `"effect"`; `StanceChanged` is not set (the owner may still switch that turn if otherwise allowed).
  A unit already in defence: nothing, no event.
- **`FieldUnit.Equipped`**: true when an equip is attached to the unit.
- **`TrapResult.TargetDEF`** (1..9): added to the attacked monster's DEF in that battle only. Ignored
  for a direct attack; invalid with `cancel` or `redirect` (logged, the trap result counts as `{}`).

## Lua (`internal/effects`, v37)

- `ctx.add_def(n)`: as `add_atk` (integer 1..9, this unit, event `buff` `def`), allowed for the same
  triggers as `add_atk` (`kill`, `per_turn`) **and `turn_start`**. `add_atk` is now also allowed in
  `turn_start`.
- `ctx.bonus()`: read-only, `{atk = ATKBonus, def = DEFBonus}` of the source unit (stored gains only,
  timed changes excluded); a script error where the call has no source unit.
- `ctx.boost(slot, {atk = a, def = d, lasts = "turn" | "opp_turn"})`: only in `on_choice` with
  `ctx.trigger == "cast"`. An own unit in `slot` (tokens included); `a`, `d` integers 0..9, at least
  one above 0, `lasts` required (not `until`: a Lua keyword): `"turn"` lasts to the end of this turn, `"opp_turn"` to the end of
  the opponent's next turn. Any other key, value or an empty slot is a script error, nothing changes.
  After game over it does nothing.
- `ctx.set_stance(slot, "defense")`: same hook rule, an own unit; only `"defense"`.
- `own_field()` / `opp_field()` entries carry `equipped` (boolean).
- An `attacked` trap's `on_trigger` may return `target_def = 1..9`, alone or with `attacker_atk`.

## Cards (`data/cards/myt.yaml`, nos 6-9, faction `lac_hong`)

| id | name / name_vi | type · rarity | effect (vi) |
|---|---|---|---|
| `saint_giong` | Saint Giong / Thánh Gióng | monster · legendary · 1/1, no cost, no limit | Đầu lượt: +2 ATK, +2 DEF (tối đa +8). |
| `golden_bamboo` | Golden Bamboo / Tre Đằng Ngà | instant · common | Một quái Phe Lạc Hồng của bạn +3 ATK lượt này; +5 thay vì +3 nếu quái đó không có trang bị. |
| `fifty_mountains_fifty_sea` | Fifty Up the Mountains, Fifty Down to the Sea / 50 Lên Non, 50 Xuống Biển | instant · epic | Chia quái của bạn làm 2 nhóm: nhóm lên non chuyển thế Phòng thủ, +3 DEF đến hết lượt đối thủ; nhóm xuống biển +2 ATK lượt này. |
| `rising_mountain` | Rising Mountain / Núi Dâng | trap · rare | Khi quái của bạn bị tấn công: quái đó +3 DEF trong trận. Nếu là Sơn Tinh: huỷ đòn tấn công. |

Behaviour (owner answers 2026-11-30):

- **Thánh Gióng.** Trigger `turn_start` (its owner's turn start only; not the turn it is summoned).
  Each stat gains `min(2, 8 - bonus)`; nothing at +8. Permanent, lost on leave.
- **Tre Đằng Ngà.** Gate: an own Phe Lạc Hồng unit (a token never counts). One public step, no skip:
  `slot:<n>` "<name> (ô n+1)" per own Lạc Hồng unit. Then `boost(slot, {atk = equipped and 3 or 5,
  lasts = "turn"})`.
- **50 Lên Non.** Gate: at least one own unit. One public step per own unit in slot order (tokens
  included), no skip, options `up` "<name> (ô n+1): Lên non" / `sea` "<name> (ô n+1): Xuống biển".
  `up`: `set_stance(slot, "defense")` then `boost(slot, {def = 3, lasts = "opp_turn"})`; `sea`:
  `boost(slot, {atk = 2, lasts = "turn"})`. Each answer applies at once, then the next occupied slot
  is asked; a slot emptied meanwhile is skipped.
- **Núi Dâng.** Trigger `attacked`; `can_trigger` needs a target (a direct attack opens no window).
  `on_trigger`: target id `son_tinh` returns `{cancel = true}`, else `{target_def = 3}`. Sơn Tinh does
  not exist yet (`RUL-020`); the clause is built now (owner) and tested with a stand-in card.
- Printings: monsters `normal` + `foil`, spells and traps also `fullart`; art comes from the owner
  later (Gemini prompts on request).

## UI

- The DEF stat gets the same "+N" pill as ATK (`def_bonus + def_aura`), the detail "DEF 7 (4+3)".
- The detail lists each active mod: "+2 ATK (lượt này)" when `until_turn` is the current turn, "+3 DEF
  (đến hết lượt đối thủ)" when later.
- Log lines: a DEF `buff`, a timed `buff` (with its duration), the effect stance change.

## Left to the builder

Helper names, file split, test names beyond the guards listed in the plan, exact log wording within
the lines above, which story shows the pills.
