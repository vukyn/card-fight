# Cổ Tích palace cards (CRD-017, last wave)

## Intent

Ship the rest of `CRD-017`: the "Cung điện và lời nguyền" cards of `docs/factions/fairy_tale.md` (approved by the owner
2026-11-30), with art. No engine change: every effect runs on today's Lua API.

## Cards (MYT 79-88, Phe `fairy_tale`)

| id | card | effect, as built |
| --- | --- | --- |
| `fairy_godmother` | legendary 2/6, Hiến tế 1 | Mỗi lượt: a private step over the hand lists Cinderella, Snow White, Sleeping Beauty (+ skip); the pick is Triệu hồi ĐB (engine slot and stance steps). Opens whenever a slot is free. |
| `evil_queen` | legendary 5/6, Hiến tế 2 | Mỗi lượt (gate HP > 2): `cost` pays 2 HP, then `damage(3)`. |
| `cinderella` | epic 3/4 | Khi được Triệu hồi thường: a private step `hand` / `deck` (where Prince Charming is) + skip; Triệu hồi ĐB. |
| `prince_charming` | rare 4/4 | Mỗi lượt (gate: a free slot and Sleeping Beauty or Snow White in the own graveyard): a public pick, then `summon_card("grave", id)`. |
| `sleeping_beauty` | epic 6/6, Hiến tế 1 | `attack_needs: { name: "Prince Charming" }` (`EFX-072`). Shipped here because two cards name it. |
| `snow_white` | rare 2/4 | Khi được Triệu hồi thường: one `dwarf_token` (Dwarf 1/1) in Phòng thủ on every empty own slot. |
| `frog_prince` | common 1/1 | Mỗi lượt: a private step `hand` / `deck` (where Prince Charming is) + skip; on a pick, `sacrifice_self` then Triệu hồi ĐB. |
| `glass_slipper` | rare equip | `equip: { faction: fairy_tale, undying: 1, bonus: { name: Cinderella, atk: 3 } }` (owner 2026-12-04: the +3 ships now; the loader already accepts a bonus without base ATK). |
| `poisoned_apple` | rare trap, `attacked` | Gate: Evil Queen on the own field; result `{ destroy = "attacker" }`. |
| `magic_mirror` | rare trap, `attacked` | Gate: at least one own Phe Cổ Tích monster; result `attacker_atk = -n` (n = those monsters, at most 9). |

Builder calls: the Dwarf tokens go in Phòng thủ with no slot step (every empty slot is filled, so a slot choice means
nothing); Sleeping Beauty joins the wave (the Godmother's and the Prince's texts name it).
