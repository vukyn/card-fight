# Elf Archer and Dark Elf — design (`EFX-022`, `EFX-023`)

Approved by the owner on 2026-11-26. Both cards came in with `CRD-003` without effects.

## Elf Archer (`EFX-022`, option A)

- Text: `Khi tấn công: quái bị tấn công −3 DEF trong trận này.`
- Built in Lua only:
  - an `attack` trigger;
  - `on_attack` returns `{ target_def = -3 }`, the same pattern as Dark Knight.
- The engine already applies it:
  - to that battle only, with a floor of 0;
  - not on a direct attack;
  - not when the target self-destructs on `targeted`.
- **It does nothing against an attack-stance target.** DEF only matters in defense. This is intended.

## Dark Elf (`EFX-023`, option A)

- Text: `Dưới mộ: trả 3 HP, Triệu hồi ĐB lá này từ mộ ở thế Phòng thủ.`
- **Owner decisions (2026-11-26):**
  - Paying HP to revive it again and again is allowed.
  - Both spams stay legal:
    - **copies:** every Dark Elf in the graveyard activates once per turn;
    - **sacrifice loop:** revive it, sacrifice it for the turn's summon, then revive it again at its new graveyard index.
  - HP is the only limit: `pay_hp(3)` is refused at HP ≤ 3.

### Problem found in the code

`summon_card("grave", "dark_elf", …)` takes the **oldest** Dark Elf in the graveyard, not the one that was activated.

With two copies, activating the second summons the first. The activated copy, which keeps its once-per-turn mark, then stays behind and can no longer activate. That breaks the copies case the owner allowed.

### New API: `ctx.summon_self(slot, stance)` (Lua API v9, owner: yes)

- **Where it is allowed:** only in a `from_graveyard` effect:
  - in `on_activate` itself (owner: summon directly when one slot is free);
  - in `on_choice` of a decision that a `from_graveyard` activation offered.
- It is a script error anywhere else.
- **What it moves:** the exact graveyard card that was activated, never another copy.
  - The engine remembers that card's graveyard index for the activation and for any decision it offers.
  - It keeps that index right when other graveyard cards move: the same bookkeeping as `dropGraveMark`.
- **Placement:** it places the card through the shared `placeEffectUnit` / Triệu hồi ĐB rules:
  - a free slot only;
  - no turn summon and no cost;
  - the unit may attack but cannot change stance that turn.
- **Events:** the `summon` event carries `from: "grave"`, and there is no shuffle.
- **Errors:** a full or out-of-range slot, a bad stance, or a card that already left the graveyard is a script error, and nothing moves.

### Script flow

1. `on_activate` (trigger `from_graveyard`):
   - **No free slot:** do nothing. No HP is paid, but the activation mark is spent, as for any activation.
   - **Otherwise:** `ctx.pay_hp(3)`.
     - One free slot: `ctx.summon_self(slot, "defense")` at once.
     - Several free slots: `ctx.offer()`, a **public** decision; the graveyard is public. Its options are one per free slot, with **no `Bỏ qua`**, because the HP is already paid.
2. `on_choice`: `ctx.summon_self(slot, "defense")`.

Open to the implementer: whether the card is listed as activatable while the field is full. It would cost nothing and do nothing. Prefer a simple `can_activate`-style gate if one exists for `from_graveyard`, or accept the wasted mark.

### Tests that pin the owner's decisions

- Two Dark Elf copies in the graveyard are each revived once in the same turn. The test must check that the *activated* copy is the one that leaves.
- Revive in Main 1, sacrifice it for the normal summon, revive again in Main 2: legal.
- HP 3: the activation is refused, or pays nothing.

## Agent, UI, docs

- **Agent prompt:**
  - Elf Archer's −3 DEF;
  - Dark Elf's revival: its cost, the defense stance, that it can repeat, and that it is a public decision when there are several slots.
- **UI:**
  - The card texts come from data.
  - Check that the summon-from-grave animation works for a self-summon.
  - Rules text needs no change unless it lists cards.
- **Docs:**
  - `CLAUDE.md` narrow API v9 (`summon_self`) and the guard tests;
  - `docs/TECHNICAL_OVERVIEW.md`;
  - close `EFX-022` and `EFX-023` in `TODO.md` and `docs/decisions.md`.

## Approaches

1. **`summon_self` with the engine tracking the activated index (chosen).** The exact copy, no new card-id arguments, no hand or deck access.
2. **Pass the graveyard index to Lua.** Rejected: it leaks engine positions into scripts and has to be validated anyway.
3. **Keep `summon_card` taking the oldest copy.** Rejected: it breaks the copies case the owner allowed.
