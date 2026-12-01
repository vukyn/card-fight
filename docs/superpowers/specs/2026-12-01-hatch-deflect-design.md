# Hatching tokens and deflecting monsters (`EFX-057`, `EFX-067`)

Approved by the owner 2026-12-01.

## EFX-057: a token that hatches (Bọc Trăm Trứng)

- **Data.** A token may carry `hatch: { at: 1-9, into: <token id>, count: 1-3 }` (`cards.Token.Hatch`, copied into
  `engine.Card.Hatch {At, Count, Into Card}` when the token is placed). An engine rule, no script (owner rule: same rule
  with another number = data).
- **Counter.** New unit counter kind `egg` "Trứng" / "Egg", max 2.
- **When.** At its owner's turn start, after the draw and before the monster Đầu lượt links, each own unit whose card
  has `Hatch` gets +1 `egg` (the `counter` event). At `At` it leaves the field (vanishes; event `hatch` {player, card,
  slot}) and `Count` placements of `Into` are queued for its owner: the engine asks slot and stance (owner decision
  2026-12-01; its own slot counts as free); no free slot drops the rest. Stops at game over.
- **Âu Cơ** (`au_co`, MYT 68, epic 2/5, Hiến tế 1, Phe Lạc Hồng): Khi được Triệu hồi thường, one `egg_sac_token`
  (short-form `summon_token`, engine placement); Xuống mộ, a private step listing the Lạc Hồng spells and traps of the
  deck (`deck_cards{kind = "spell" | "trap", faction = "lac_hong"}`, at most 15) plus `skip`, then `search`.
  Art on `normal` + `foil`.

## EFX-067: a monster that deflects an attack (Chú Cuội)

- **Data.** Monster YAML `deflect: true` (`engine.Card.Deflect`); an engine rule, no script.
- **When.** When an attack on that unit is about to resolve (after the defender's trap window, if the attack still
  targets it; owner decision: traps first), once per turn per unit (`Unit.DeflectTurn`), with at least one other own
  unit (tokens included): a **public** decision for its owner (window `deflect`, card = the unit's card, options
  `slot:<n>` "<name> (ô n+1)" per other own unit, plus `skip`; owner decision: optional). Answering or skipping uses the
  turn. A pick retargets the attack (Khiêu khích ignored, as a redirect); the attack then resolves (resume guard). Never
  on a direct attack. The human timeout picks `skip`.
- **Chú Cuội** (`cuoi`, MYT 69, common 4/2, Phe Lạc Hồng, `recall: true`, `deflect: true`). Art on `normal` + `foil`.

## Approaches

Data rules (chosen) over token scripts / a monster `attacked` trigger: no Lua API change, the shapes are fixed.

UI: the egg pill comes from the counter list; log lines for `hatch`; `DecisionDialog` title for `deflect`; a chip on a
`deflect` card. Prompt, HowToPlay (md + dialog), docs.
