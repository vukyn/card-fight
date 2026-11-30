# Factions

One file per faction id in `engine.Factions`, named `docs/factions/<id>.md`, plus `shared.md` for cards with no faction.

Each file has two parts:

- **Generated** — the block between `<!-- cards:begin -->` and `<!-- cards:end -->`: every shipped card of the faction, per series, written by `make faction-docs` (`cmd/factiondoc`, `internal/cards/factiondoc.go`) from `data/cards/*.yaml`. Never edit it by hand. `TestFactionDocsUpToDate` fails with "docs/factions/<file> is stale: run make faction-docs" when it drifts. Tokens are not listed (card data does not link a token to the card that summons it).
- **Hand-written** — everything outside the markers (the `## Planned cards (fixed, not built yet)` list with its "needs" column, owner decisions). The generator never touches it.

Flow: design cards -> write the planned list in `<id>.md` outside the markers (`card-design` skill) -> ship cards in `data/cards/*.yaml` -> run `make faction-docs` -> delete the shipped cards' rows from the planned list.

| faction | series | file | status |
| --- | --- | --- | --- |
| Rồng (`dragon`) | `BAS` | [dragon.md](dragon.md) | shipped |
| Goblin (`goblin`) | `BAS` | [goblin.md](goblin.md) | shipped |
| Rừng (`forest`) | `BAS` | [forest.md](forest.md) | shipped |
| Hiệp sĩ (`knight`) | `BAS` | [knight.md](knight.md) | shipped |
| Lạc Hồng (`lac_hong`) | `MYT` | [lac_hong.md](lac_hong.md) | partly shipped, rest planned (`CRD-010`) |
| Cổ Tích (`fairytale`, not in `engine.Factions` yet) | `MYT` | [fairytale.md](fairytale.md) | planned only (`CRD-011`) |
| Tây Du (`tay_du`, not in `engine.Factions` yet) | `MYT` | [tay_du.md](tay_du.md) | planned only (`CRD-013`) |
| Dùng chung (no faction) | all | [shared.md](shared.md) | shipped |

`fairytale.md` and `tay_du.md` have no generated block: the generator only writes the factions in `engine.Factions`. When a faction id is added there, the next `make faction-docs` inserts the block right after the file's `# ` title.
