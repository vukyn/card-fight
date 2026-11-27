# Spell casts: HP cost, a counter on a chosen unit, own field in the gate (EFX-042)

Status: approved by the owner 2026-11-27 ("duyệt").

## Intent

An instant spell cannot pay HP or add a counter today. Two planned Phe Rồng spells need both
(`EFX-032`): Long mộ ("Trả 3 HP: Triệu hồi ĐB 1 quái Phe Rồng từ mộ của bạn") and Tim rồng ("Chọn 1
Dragon Whelp của bạn: +1 Trưởng thành"). This change widens the Lua API to **v16**. **No card ships
in this change.**

## Goals

1. **`ctx.pay_hp(n)` in `on_cast`.** Same rules as in `on_activate`: integer 1-99, the owner's HP
   must be above `n`, a `cost` event (`detail` `hp`). Allowed in `on_activate` (unchanged) and
   `on_cast` (trigger `cast`); a script error everywhere else, `on_choice` of a cast decision
   included: "Trả N HP:" is a cost, paid when the spell is cast. A card keeps the spell from being
   thrown away with its own gate, `can_cast` = `ctx.owner_hp() > n` (`owner_hp` is already readable
   in every hook).
2. **`ctx.add_counter(kind, slot)`**, only in `on_choice` with `ctx.trigger == "cast"`. `slot` must
   hold one of the owner's own units (tokens count). An empty, out-of-range or non-integer slot, an
   unknown kind, or any other hook/trigger is a script error. At the cap (`MaxCounters`, 2) nothing
   changes and no event is emitted, as today. The `counter` event is the existing one (player =
   owner, card = the unit, slot, `amount` = new count, `detail` = kind).
   The one-argument form `add_counter(kind)` stays exactly as it is (`kill` / `turn_end`, the
   source unit). The two-argument form is a script error in `kill` / `turn_end`; the one-argument
   form stays a script error in a cast choice (a spell has no unit of its own).
3. **`ctx.own_field()` in `can_cast`.** It is read-only and the field is public. Tim rồng's gate
   needs it (a Dragon Whelp on the owner's field).
4. API v16 comment in `sandbox.go`; `CLAUDE.md` narrow-API list and `docs/TECHNICAL_OVERVIEW.md`
   (the agent prompt lists cards, not the script API, and no card ships: no prompt change).
   `TODO.md`: `EFX-042` closed, the Long mộ / Tim rồng rows point at what is left, and the
   graveyard read (below) opens as `EFX-049`.

## Non-goals

- Shipping Tim rồng or Long mộ.
- **A public graveyard read in `can_cast`.** Long mộ needs "a Phe Rồng monster in your graveyard"
  in its gate, and `has_card` / `hand_cards` work only in a private decision. The graveyard is
  public, but opening a read is its own API decision: a new open code under `EFX-032`.
- Paying HP in `on_choice`, or a counter on an opponent's unit.

## Approaches

- **Chosen:** widen the existing calls (`pay_hp` gains a hook, `add_counter` gains an optional
  slot argument), so a card author has one name per action.
- A new call `add_counter_at(kind, slot)`: one more name for the same action; rejected.
- Paying HP in `on_choice` too: lets a script pay after the player already saw the options and
  could skip; a cost belongs to the cast. Rejected (owner kept `on_cast` only).

## Left to the builder

- Engine side: a separate `EffectAPI` method for the chosen-slot counter (e.g.
  `AddCounterAt(kind string, slot int) error`) or a widened `AddCounter`; either is fine if the
  engine itself enforces hook/trigger/own-slot (the sandbox guard alone is not enough, as for every
  other call).
- Guard tests in `internal/effects` (hook matrix for both calls, args) and `internal/engine`
  (HP/cost event from a cast, counter on a chosen unit, token, cap, empty slot, own-field read in
  the cast gate).
