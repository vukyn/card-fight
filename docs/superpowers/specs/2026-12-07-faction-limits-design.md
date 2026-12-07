# Summon limits by faction; Law of One and Single Banner (EFX-085)

Owner decisions 2026-12-07. Small-to-medium change.

## Why

Two faction locks from `CRD-028`: Law of One hits mono-faction swarms and spares mercenaries; Single Banner punishes
decks that splash. The owner ships both to BAS.

## Approaches

- **Chosen:** card data on the continuous spell, `continuous: { turns: 5, faction_limit: one_each | one_faction }`
  (engine design rule: an engine rule set by data). The engine checks it in the one place every summon already asks
  (`fieldRefuses`), and runs the purge when the spell lands as an engine-built decision window (`purge`), like the
  placement window. No Lua.
- Refused: a Lua script per card. It would need a new "send an opponent unit to the graveyard" call and a summon
  gate hook on every path; the rule is the same for both cards with another value.

## Rules (owner)

- **While the spell stands** (resolved, face-up, either side's zone; several stack): a summon onto a field that would
  break the limit is not in `legal`, for every summon kind (Normal, Special, effect, token, `summon_opp` /
  `summon_free`, trap summons); an effect summon it forbids does nothing (the card is skipped like a one-per-field
  copy). A control change (`RUL-021`) is not blocked. A monster counts for the field it stands on.
  - `one_each` (Law of One): at most 1 monster of each faction per field; faction-less monsters and tokens are free.
  - `one_faction` (Single Banner): one faction per field; faction-less monsters and tokens count as one faction of
    their own.
- **When it lands** (its cast resolved): each side over the limit sends monsters to its graveyard until it is not,
  caster's side first. Sent like a sacrifice by effect (`sacrificeUnit`): Xuống mộ fires, no Bị phá, Bất tử and
  wards do not stop it; a token vanishes. Each side picks its own, one per step, no skip: a public decision,
  `window: "purge"`, decider = that side, card = the spell, options `slot:<n>` = that side's monsters that break the
  limit (`one_each`: every monster of a faction with 2+; `one_faction`: every monster while 2+ factions). The human
  timeout picks the first option. Counts are re-read each step. A negated cast purges nothing.

## Cards (faction-less continuous spells, Lasts 5 turns)

| id | where | text (vi / en) |
|---|---|---|
| `law_of_one` / Law of One / Luật Độc Tôn | BAS 69, epic | Tồn tại 5 lượt. Khi lá này trên sân: mỗi bên chỉ được có 1 quái của mỗi phe; quái không phe không bị giới hạn. Khi lá vào sân, bên có 2+ quái cùng phe chọn quái đưa vào mộ cho đến khi còn 1. / Lasts 5 turns. While this card is on the field: each side may have only 1 monster of each faction; faction-less monsters are not limited. When this card lands, a side with 2+ monsters of one faction picks monsters to send to the graveyard until 1 is left. |
| `single_banner` / Single Banner / Cờ Đơn Phe | BAS 70, rare | Tồn tại 5 lượt. Khi lá này trên sân: mỗi bên chỉ được có quái của 1 phe (quái không phe tính là 1 phe riêng). Khi lá vào sân, bên có quái của 2+ phe chọn quái đưa vào mộ cho đến khi còn 1 phe. / Lasts 5 turns. While this card is on the field: each side may only have monsters of 1 faction (faction-less monsters count as a faction of their own). When this card lands, a side with monsters of 2+ factions picks monsters to send to the graveyard until 1 faction is left. |

Printings `normal`, `foil`; art from the owner.

## Surfaces

- Engine: `ContinuousStats.FactionLimit` (`json:"faction_limit,omitempty"`), the check in `fieldRefuses`, the purge
  window. Cards loader: `faction_limit` only on a continuous spell, one of the two values.
- UI: `DecisionDialog` title for `window: "purge"` ("Đưa quái vào mộ (<spell>)"); `Decision.window` type.
- Agent prompt: the purge window and the summon limit.
- Docs: `docs/mechanics.md` (continuous spells), `docs/card-design.md` register, `docs/factions/shared.md`, faction
  docs, `docs/HowToPlay.md` + `HowToPlayDialog` only if they list continuous-spell kinds (check), pins (pool +2, BAS
  70), agent-text golden (cards approved in `CRD-028`), `TODO.md` close `EFX-085`, `docs/decisions.md`.
