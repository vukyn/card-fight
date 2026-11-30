# Factions

One file per faction: its card list with type, rarity, stats, cost and effect.

| faction | series | file | status |
| --- | --- | --- | --- |
| Rồng (`dragon`) | `BAS` | [rong.md](rong.md) | shipped |
| Goblin (`goblin`) | `BAS` | [goblin.md](goblin.md) | shipped |
| Rừng (`forest`) | `BAS` | [rung.md](rung.md) | shipped |
| Hiệp sĩ (`knight`) | `BAS` | [hiep-si.md](hiep-si.md) | shipped |
| Lạc Hồng (`lac_hong`) | `MYT` | [lac-hong.md](lac-hong.md) | fixed, partly shipped (`CRD-010`) |
| Cổ Tích | `MYT` | [co-tich.md](co-tich.md) | fixed, not built (`CRD-011`) |
| Tây Du | `MYT` | [tay-du.md](tay-du.md) | fixed, not built (`CRD-013`) |

The `BAS` files list shipped cards and follow `data/cards/basic.yaml`; update them in the same commit as a card change. The `MYT` files hold the fixed lists the owner approved, with what each card still waits on; `TODO.md` keeps only each faction item's status. Faction-less cards are not listed here (`EFX-055` in `TODO.md` tracks the current wave). New lists are written here by the `card-design` skill (`docs/card-design.md`).
