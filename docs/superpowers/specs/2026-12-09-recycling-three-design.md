# Three recycling cards on today's engine (CRD-037)

2026-12-09. Small change: cards only, no engine or Lua API change. The texts, numbers and owner decisions were fixed
on 2026-12-08 (`CRD-034`, `docs/factions/shared.md` § Recycling, `docs/factions/{goblin,knight,fairy_tale}.md`).
Shipping these three closes `CRD-034` (10 of 10).

## Cards

| id | where | kind | text (vi / en) |
|---|---|---|---|
| `goblin_shaman` | BAS 25, Goblin | monster 1/3, rare | Mỗi lượt: hiến tế lá này, Triệu hồi ĐB tối đa 2 quái Phe Goblin (trừ {card:goblin_king}, {card:goblin_queen}, {card:goblin_shaman}) từ mộ của bạn ở thế Phòng thủ. / Once per turn: sacrifice this card, Special Summon up to 2 Goblin monsters (except …) from your graveyard in Defense. |
| `knight_chaplain` | BAS 53, Hiệp sĩ | monster 1/4, rare | Mỗi lượt: xáo 1 quái Phe Hiệp sĩ từ mộ của bạn vào deck. Nếu đó là {card:elite_swordsman}, {card:dark_knight} hoặc {card:knight_commander}: có thể Triệu hồi ĐB 1 {card:squire} từ deck. / Once per turn: shuffle 1 Knight monster from your graveyard into your deck. If it was …: you may Special Summon 1 {card:squire} from your deck. |
| `out_of_the_wolfs_belly` | MYT 92, Cổ Tích | instant spell, rare | Triệu hồi ĐB 1 {card:little_red_riding_hood} hoặc {card:grandmother} từ mộ của bạn. Nếu {card:huntsman} của bạn trên sân: Triệu hồi ĐB cả hai. / Special Summon 1 … or … from your graveyard. If your … is on the field: Special Summon both. |

**Numbers** (owner rule, `CRD-032` / `EFX-092`): each joins the end of its faction's block and every later card moves
up. BAS: Goblin Shaman 25 (after Scavenge 24), old 25-51 +1 (Oath of Two Blades 52), Knight Chaplain 53, old 52-75 +2;
BAS 77. MYT: Out of the Wolf's Belly 92 (after Enchanted Castle 91), old 92-116 +1; MYT 117. Pool 194. Records keep
their old numbers. Printings `normal`, `foil`; art from the owner, one record each.

## Scripts (builder's calls, on the documented API)

- **Goblin Shaman** (`per_turn`): `can_activate` needs a revivable Goblin in the graveyard (faction `goblin`, not the
  three excluded names, not `no_special_summon`). `on_activate`: `sacrifice_self()` (its slot frees), then a public
  `card` step with no skip (the graveyard is public). `on_choice`: `summon_card("grave", id, {stance = "defense"})`;
  after the first pick, a second public step **with** a Bỏ qua ("tối đa 2") while a revivable Goblin and a free slot
  remain. Two copies of one id may both come back.
- **Knight Chaplain** (`per_turn`): `can_activate` needs a Knight monster in the graveyard. `on_activate`: a public
  `card` step, no skip. `on_choice`: `grave_to_deck(id)`; when the id was one of the three, a **private** `squire` step
  (deck card) that always opens while a slot is free, with Bỏ qua, and offers the Squire only when the deck holds one
  (CLAUDE.md private-step rule); picking it: `summon_card("deck", "squire")` (engine asks slot and stance).
- **Out of the Wolf's Belly** (instant): `can_cast` needs a free slot and Little Red Riding Hood or Grandmother in the
  graveyard. `on_cast`: with The Huntsman on the caster's field, Special Summon each of the two in the graveyard (short
  forms; the engine asks slot and stance; a second with no free slot left is dropped by placement); otherwise, if both
  are in the graveyard, a public `card` step with no skip, else the one there directly.

## Moved

Pins (`TestShippedDataLoads` 194, BAS 77, `TestCatalogNumbering` new pins), faction docs regen, agent-text golden
(cards approved 2026-12-08), `docs/card-design.md` register (planned → shipped), `docs/factions/shared.md` §
Recycling, the planned rows in `goblin` / `knight` / `fairy_tale`, `TODO.md` close `CRD-037` and `CRD-034`,
`docs/decisions.md`. Tests: data identity, each script end to end on real data (Shaman's sacrifice + two revives in
Defense and the exclusions, Chaplain's shuffle + the Squire step opening private with a skip, Wolf's Belly one vs both).
Shipped decks are not changed (`CRD-035`).
