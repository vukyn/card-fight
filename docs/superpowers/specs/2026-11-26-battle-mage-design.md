# Battle Mage — design (`EFX-028`)

Approved by the owner on 2026-11-26, option A. Card text:

> Mỗi lượt: gây 2 sát thương cho đối phương; lượt đó quái này không được tấn công.

## Intent

Each turn the Battle Mage gives its owner a choice:
- a normal 4-ATK attack, which walls and Khiêu khích can stop;
- or a 2-damage "spell" that always reaches the opponent's HP.

## Decisions

### Lua API, next version

`v10` is taken by `ctx.sacrifice` / `ctx.own_field`. The spell-cards branch (`RUL-011`) may also be adding a version, so whichever branch merges second takes the next number.

- **`ctx.damage(n)`**
  - Deals `n` damage to the **opponent** only. `n` is an integer 1-9; any other value is a script error.
  - It goes through the engine's `damage`, so the `damage` event, `hp_zero` and game over behave exactly as in battle. It can win the game.
  - The `damage` event gains an optional `card` field: the source card. Battle damage leaves it empty.
  - **Allowed in:** `on_activate`, `on_choice`, `on_destroyed`, `on_graveyard`, `on_kill`, `on_turn_end`.
  - **A script error in:** the read-only hooks `on_field`, `on_attack`, `can_activate`, `choice_options`.
  - After game over it does nothing and returns 0.
  - It returns the damage dealt.
- **`ctx.end_attacks()`**
  - Marks the source unit as having attacked this turn (`Unit.Attacked = true`) and clears `Unit.ExtraAttacks` (sets it to 0).
  - After it, `legal` offers no attack for that unit this turn.
  - **Allowed only** in `on_activate` with trigger `per_turn`, where the source is on the field. A script error anywhere else.
- **`ctx.attacked`** (boolean) is also set in `can_activate`, not only in `on_turn_end`. It is read-only and states whether the unit attacked this turn.

### Battle Mage script

- **Trigger:** `per_turn`.
- **`can_activate`:** `not ctx.attacked`. Either stance is fine (owner: yes), and turn 1 is fine too (owner: yes).
- **`on_activate`:** `ctx.damage(2)`, then `ctx.end_attacks()`. No decision.

### UI

- **Log:** `<player> gây N sát thương (<card>)` for a `damage` event that carries a `card`. The battle damage line is unchanged.
- **HP box:** the existing damage effect plays for it.
- **Story:** a replay of an effect-damage event.

### Agent and docs

- **Agent prompt:** the Battle Mage bullet:
  - activation needs it not to have attacked;
  - 2 damage always hits;
  - it cannot attack afterwards that turn;
  - either stance, any turn.
- **`CLAUDE.md`:** the API bullets and guard tests.
- **`docs/TECHNICAL_OVERVIEW.md`.**
- **`docs/HowToPlay.md` + `HowToPlayDialog`:** a per-card bullet in each.
- **Close `EFX-028`** in `TODO.md` and `docs/decisions.md`.

## Approaches

1. **`damage` + `end_attacks` as two calls (chosen).** Each is reusable: damage for later cards, end_attacks for any "instead of attacking" effect.
2. **One `ctx.spell_damage(n)` that also ends attacks.** Rejected: it couples two rules.
3. **An engine rule in card data.** Rejected: it is a one-card behaviour, so it belongs in Lua.
