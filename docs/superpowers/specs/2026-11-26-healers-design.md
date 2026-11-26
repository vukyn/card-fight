# Forest Guardian and Treant — design (`EFX-025`, `EFX-026`)

Approved by the owner on 2026-11-26. Both cards heal at a cost, using `ctx.heal` / `ctx.max_hp` from `EFX-024`.

## Forest Guardian (`EFX-025`, option A)

- **Text:** `Mỗi lượt: hiến tế lá này, hồi 4 HP.` It is a `per_turn` effect.
- **`can_activate`:** true only while `ctx.owner_hp() < ctx.max_hp()`. Owner: refuse at full HP. It reads no other state.
- **`on_activate`:** `ctx.offer()` opens a public decision with two options:
  - `heal` — `Hiến tế, hồi 4 HP`;
  - `skip` — `Bỏ qua`.
- **`on_choice`, on `heal`:**
  1. `ctx.sacrifice_self()`. This is the shared Hiến tế path: a `sacrifice` event, then Xuống mộ fires, and Bị phá does not.
  2. `ctx.heal(4)`. HP is capped at 30, and a partial heal is fine.
- It uses no summon. It is legal only in its owner's Main 1 / Main 2, like every `per_turn` effect.

## Treant (`EFX-026`, option A)

- **Text:** `Mỗi lượt: hiến tế 1 quái khác của bạn, hồi HP bằng DEF của quái đó.` It is a `per_turn` effect.
- **`can_activate`:** true only when both hold:
  - at least one other own unit is on the field (a token counts, either stance);
  - `owner_hp() < max_hp()` (owner: refuse at full HP).
- **`on_activate`:** `ctx.offer()` opens a public decision:
  - one option per other own unit: id `slot:<n>`, label `<name> (DEF <def>)`;
  - `skip` — `Bỏ qua`.
- **`on_choice`, on `slot:<n>`:**
  1. `local def = ctx.sacrifice(n)`.
  2. `ctx.heal(def)`, only if `def >= 1`, because `heal` refuses 0.

  A unit that left meanwhile makes `sacrifice` raise. That is a script error, logged, and nothing happens.

### New API: `ctx.sacrifice(slot)` (Lua API v10, owner: yes)

- **Where it is allowed:** only in `on_choice` of a decision offered by a `per_turn` effect. It is a script error in every other hook or trigger.
- **What it sacrifices:** one of the **owner's own** units in `slot`.
  - It is a script error for an empty slot, an out-of-range slot, or the source unit's own slot. `sacrifice_self` exists for that.
  - It never touches an opponent's unit.
- **How:** the shared `sacrificeUnit` path, exactly like a Hiến tế:
  - a `sacrifice` event;
  - the card goes to the graveyard and fires Xuống mộ;
  - a token vanishes;
  - no Bị phá and no `destroy`;
  - **Bất tử does not stop it.**
- **Returns:** the sacrificed card's **printed DEF** (`card.def`). No DEF bonus exists.
  - Phoenix Warrior returns 6.
  - Stone Golem returns 6.
  - A Slime con token returns its token DEF.

### New API: `ctx.own_field()` (Lua API v10 too, owner: yes, 2026-11-26)

Read-only. It returns the owner's own field units as an array of `{slot, id, name, def}` (0-based slot, printed DEF, tokens included, either stance), in slot order.
- **Where it is allowed:** `choice_options`, `on_choice` and `can_activate`. It is a script error elsewhere.
- **Why it exists:** Treant needs it for its option labels and its gate. No other read API gives the name or DEF of a unit in a slot.
- **Hidden information:** none. Only the owner's own field is read, and the field is public.

## Agent, UI, docs

- **Agent prompt:**
  - one bullet per card: the cost, the heal, the full-HP refusal, the slot decision;
  - Treant can sacrifice a token and a Bất tử unit.
- **UI:** no new event or component. `sacrifice`, `heal` and decisions already render. The card texts come from data.
- **Docs:**
  - `CLAUDE.md`: narrow API v10 (`sacrifice`), the guard tests, and the cards;
  - `docs/TECHNICAL_OVERVIEW.md`;
  - `docs/HowToPlay.md` + `HowToPlayDialog`, which list per-card effects;
  - close `EFX-025` and `EFX-026` in `TODO.md` and `docs/decisions.md`;
  - add a note to `EFX-034`.

## Approaches

1. **`ctx.sacrifice(slot)` beside `sacrifice_self` (chosen).** One narrow call, the same shared path, and it returns the DEF the heal needs.
2. **`ctx.sacrifice(slot)` that also heals.** Rejected: it mixes two effects into one API call. Scripts compose `sacrifice` + `heal`.
3. **Read the DEF before sacrificing, through a new field-read API.** Rejected: the return value is enough, and it keeps the API narrow.
