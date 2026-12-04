# Enchanted Castle (Lâu Đài Phép), the last Cổ Tích card (`CRD-011`)

## Intent

Ship the 21st and last Phe Cổ Tích card: Enchanted Castle / Lâu Đài Phép, an epic environment
whose fixed text (approved 2026-11-30) is "Tường gai hoa hồng: quái Phòng thủ của bạn +2 DEF."
It is the wall half of the faction (Dark Forest makes bodies, the Castle walls them). With it
`CRD-011` closes and `CRD-014` (selling the MYT pack) no longer waits on it.

## What the engine lacks

An environment aura (`envReaches`, `internal/engine/field_spells.go`) reaches **both sides'**
units and filters only by `faction`. The Castle needs two more filters: the unit's stance, and
the environment owner's side only.

## Approaches

- **(chosen) Two data keys on `environment:`**: `stance: defense | attack` and `own_only: true`.
  Same rule, another filter: card data, not a script (engine design rule). Both filters apply to
  the ATK and the DEF of that environment alike.
- A Lua hook computing an aura: refused; auras are read on every battle and view, and the API
  has no aura hook (needs an owner decision to widen).
- Hard-coding the Castle in Go: refused; a second card with the same shape would need code.

## Decisions

- Owner 2026-12-04: only **your own** monsters (as the text says); tokens included (Snow White's
  Dwarfs enter in Phòng thủ and get +2 DEF).
- No faction: every own monster in Phòng thủ, of any faction, tokens included.
- Computed on read (as every aura): changing stance switches the bonus on or off at once; the
  view's `def_aura` carries it; battle reads `effectiveDEF`.

## The card

```yaml
- id: enchanted_castle    # MYT 89, spell environment, epic, faction fairy_tale
  name: Enchanted Castle
  name_vi: Lâu Đài Phép
  text: "Tường gai hoa hồng: quái Phòng thủ của bạn +2 DEF."
  text_en: "Rose-thorn walls: your Defense monsters get +2 DEF."
  environment: { def: 2, stance: defense, own_only: true }
```

## Builder scope

- `engine.EnvStats`: `Stance Stance` (`json:"stance,omitempty"`), `OwnOnly bool`
  (`json:"own_only,omitempty"`); `envReaches` takes the environment's owner and the unit's owner.
- Loader: `stance` must be `attack` or `defense`; both keys need an atk or def in the block.
- Tests: engine (own defense unit +2, own attack unit 0, opponent's defense unit 0, stance change
  toggles, token gets it), loader (bad stance, stance without atk/def), shipped data.
- Art + record; pins (`TestShippedDataLoads`, faction map, price map), golden (approved with the
  card list), `make faction-docs`, `docs/mechanics.md`, register in `docs/card-design.md`,
  TODO (`CRD-011` done, `CRD-014` no longer needs it), `docs/decisions.md`.
