# ctx.damage in on_cast; Fireball and Volcanic Burst (EFX-088)

Owner decisions 2026-12-07. Small change.

## Mechanic

- `ctx.damage(n)` becomes legal in an instant spell's `on_cast` (engine `effectAPI.Damage` accepts `hookCast`; the
  sandbox's `damage` call accepts `on_cast`). Same rules as elsewhere: the opponent only, 1-9, damage path (`damage`
  event with the source card, damage ward, `hp_zero`, game over). Not in `can_cast` or `cost`. Lua API v60.
- Approaches considered: a card-data `damage: N` on spells (no Lua) — refused, the cards already use `on_cast` and
  Volcanic Burst needs the `cost` hook anyway.

## Cards (faction-less)

| id | where | kind | text | Lua |
|---|---|---|---|---|
| `fireball` | BAS 68 | instant spell, common | Gây 3 sát thương cho đối thủ. / Deal 3 damage to your opponent. | `on_cast`: `ctx.damage(3)` |
| `volcanic_burst` | MYT 96 | instant spell, rare | Trả 2 HP: gây 5 sát thương cho đối thủ. / Pay 2 HP: deal 5 damage to your opponent. | `can_cast`: HP > 2; `cost`: `pay_hp(2)`; `on_cast`: `ctx.damage(5)` |

The 2 HP of Volcanic Burst is a cost like Typhoon's (owner): paid before the link, so a negated cast still paid;
castable only above 2 HP, so it never kills its caster. Printings `normal`, `foil`; art from the owner.

## Docs and pins

`docs/lua-api.md` (v60, damage list), `docs/card-design.md` register, `docs/factions/shared.md`, faction docs, pool
pins (164; BAS 68, MYT 96), agent-text golden (approved with the cards), `TODO.md` close `EFX-088`,
`docs/decisions.md`.
