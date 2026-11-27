# Eight engine-ready faction cards (EFX-032..035)

Date: 2026-11-27. The owner approved the names and decisions below in chat on 2026-11-27.

## Intent

The faction plans in `TODO.md` mark eight cards "ready", meaning the existing Lua API can run
them. This change ships those eight. The one engine change is a `faction` field on
`ctx.own_field()`, which takes the Lua API from v13 to v14 (owner chose (a)). The cards ship
without art; the owner adds art later.

Naming rule (owner decision 2026-11-27): `name` is ASCII English, and `name_vi` is Vietnamese with
every word capitalised. The rules `text` stays Vietnamese, and a card named inside it uses its
English name ("Dragon Egg", "Squire").

## API v14: `ctx.own_field()` carries `faction`

- Each entry gains `faction`, the unit's faction id, or `""` for a card with no faction. A token
  is always `""`.
- Nothing else changes: the same hooks, read-only, and the entries still list the caller.
- Lua API v15 (added 2026-11-27 for the Matriarch's gate): the read-only `ctx.max_field()`, the field size from the Ruleset, allowed in every hook.
- Tests:
  - a faction card, a card with no faction and a token each report the right value;
  - the field is present in `choice_options`, `on_choice` and `can_activate`.

## Cards

Card numbers 26–33 run in the order below. Every card has printings `normal` and `foil`, with no
`image`.

| no | id | name | name_vi | type | stats / rarity | faction | text (trigger: body) |
|---|---|---|---|---|---|---|---|
| 26 | `dragon_matriarch` | Dragon Matriarch | Rồng Mẹ | monster, `cost: { sacrifice: 1 }` | 6/7 epic | dragon | Mỗi lượt: Triệu hồi ĐB 1 Dragon Egg từ tay hoặc deck ở thế Phòng thủ. |
| 27 | `fire_dragonkin` | Fire Dragonkin | Hoả Long Nhân | monster | 5/2 common | dragon | Tiêu diệt: gây 2 sát thương cho đối thủ. |
| 28 | `goblin_elder` | Goblin Elder | Goblin Già Làng | monster | 2/4 rare | goblin | Mỗi lượt: hiến tế 1 quái Phe Goblin khác của bạn, rút 1 lá. |
| 29 | `forest_cleric` | Forest Cleric | Tu Sĩ Rừng | monster | 2/3 common | forest | Mỗi lượt: hồi 2 HP. |
| 30 | `thornbush` | Thornbush | Bụi Gai | monster | 0/5 common | forest | Bị phá: đối thủ mất 2 HP. |
| 31 | `forest_rain` | Forest Rain | Mưa Rừng | spell, instant | common | forest | Kích hoạt: Hồi 4 HP. |
| 32 | `knights_page` | Knight's Page | Thị Đồng | monster | 2/2 common | knight | Bị phá: Triệu hồi ĐB 1 Squire từ deck. |
| 33 | `cavalier` | Cavalier | Kỵ Binh | monster | 5/3 rare | knight | Khi tấn công: quái bị tấn công −3 DEF trong trận đó. |

## Behaviour of each card

- **Dragon Matriarch** (`per_turn`):
  - `can_activate`: the owner has a free slot, written `#ctx.own_field() < ctx.max_field()`. `free_slots` is not available in a gate, so the API gained `ctx.max_field()` (Lua API v15, owner decision 2026-11-27); with a full field `activate:field` is not legal.
  - `on_activate`: offers one **private** step.
  - `choice_options`:
    - re-checks `free_slots`;
    - lists `hand:<slot>` "Từ tay, ô N" when `has_card("hand","dragon_egg")`;
    - lists `deck:<slot>` "Từ deck, ô N" when `has_card("deck","dragon_egg")`;
    - always ends with `skip` "Bỏ qua".
  - `on_choice`: `summon_card(zone, "dragon_egg", slot, "defense")`.
  - The step opens even when no Egg is available, so the opponent learns nothing about the hand or deck.
- **Fire Dragonkin** (`kill`): `ctx.damage(2)`.
- **Goblin Elder** (`per_turn`):
  - `can_activate`: `own_field()` holds another unit whose `faction == "goblin"`. Tokens never
    match, since their faction is `""`.
  - The decision is **public**:
    - one option per such unit, `slot:<n>` "<name>";
    - `skip` "Bỏ qua".
  - `on_choice`: `ctx.sacrifice(slot)`, then `ctx.draw(ctx.owner, 1)`.
- **Forest Cleric** (`per_turn`):
  - `can_activate`: `owner_hp() < max_hp()`. This matches Forest Guardian: the activation is never wasted.
  - `on_activate`: `ctx.heal(2)`, with no decision.
- **Thornbush** (`destroyed`): `ctx.damage(2)`.
- **Forest Rain** (spell, `cast`):
  - `can_cast`: `owner_hp() < max_hp()`. This is my ruling, by analogy with the healers: a spell
    should not be castable for nothing.
  - `on_cast`: `ctx.heal(4)`.
- **Knight's Page** (`destroyed`):
  - Wolf Pup's one private step: `attack:<slot>` / `defense:<slot>` while `has_card("deck","squire")`,
    plus `skip`.
  - `summon_card("deck","squire",slot,stance)`.
- **Cavalier** (`attack`): `on_attack` returns `{ target_def = -3 }`, Elf Archer's script.

## Docs

- `CLAUDE.md`:
  - the API (v14, the `own_field` faction);
  - one paragraph for the eight cards;
  - the guard tests.
- `docs/TECHNICAL_OVERVIEW.md`: the version.
- Agent prompt: one line per card, with each private step and its decision ids.
- `docs/HowToPlay.md` and `HowToPlayDialog`: one line per card. Edit both.
- `TODO.md`: in each faction entry, the "engine" column of these cards reads "shipped". The items
  stay open.
- `docs/decisions.md`: a dated note under each of `EFX-032`..`EFX-035`, or a new section that names
  all four, following how the file records partial progress.

## Left to the builder

- Test names.
- The exact Vietnamese option labels, beyond those given above.
