# Cự Thú limit, controller turn start, River Serpent and Molten Giant (EFX-076, EFX-077)

Owner decisions 2026-12-06. Builds the two Kaiju-role cards of `CRD-028` on top of `RUL-031` (`summon_opp`,
`special_only`).

## Cards (MYT, faction-less)

| id | no | name / name_vi | kind | data | Lua |
|---|---|---|---|---|---|
| `river_serpent` | 95 | River Serpent / Thuồng Luồng | monster, rare, 5/6 | `tags: [kaiju]`, `tag_limit: kaiju`, `summon_opp: {sacrifice: 1}`, `summon_free: {opp_tag: kaiju}` | none |
| `molten_giant` | 96 | Molten Giant / Khổng Lồ Dung Nham | monster, epic, 6/6 | `special_only`, `summon_opp: {sacrifice: 2}` | `controller_turn_start`: `ctx.lose_hp(2)` |

Printings: River Serpent `normal`, `foil`; Molten Giant `normal`, `foil`, `fullart`. Art from the owner, records in
`data/cards/art/`.

## EFX-076: the Cự Thú group

- **Tag** `kaiju` (Cự Thú / Kaiju) joins `engine.Tags`.
- **`tag_limit: <tag>`** (monster data; the card must carry the tag): a field that holds a unit with that tag refuses
  this card. Checked on the field the card would land on, for every placement: Normal Summon (`summonActions`),
  every Special Summon (`specialSummonRefusal`), `summon_opp` and `summon_free`. A foreign unit counts for its
  controller's field. A `summon_opp` checks the field **after** its sacrifices (sacrificing their Cự Thú lets yours
  land) — builder's call, cheap to flip.
- **`summon_free: {opp_tag: <tag>}`** (monster data): while the opponent's field holds a unit with that tag, the card
  may be Special Summoned from the hand to its owner's own field, no cost. Action
  `summon_free:<hand>:<slot>:<stance>` (type `summon_free`), Main phases, own free slots, both stances. Same rules as
  `summon_opp` (owner, 2026-12-06): does not use or need the turn's summon, the summoner picks the stance, opens no
  `opp_summon` window, `summon` event without `normal`. `tag_limit` still applies to your own field.

## EFX-077: Đầu lượt của người điều khiển

- **Trigger** `controller_turn_start` (keyword "Đầu lượt (người điều khiển)" / "Controller's turn start", live, in
  text): at each turn start, after the current player's `turn_start` units and before the environments, every
  non-token unit **on the current player's field** that lists it fires, in slot order, whoever owns it. The hook's
  `owner` is the card's owner; the link's controller is the field's player.
- **`ctx.lose_hp(n)`** (new call, only in `controller_turn_start`): the unit's controller loses n HP (1 ..
  `MaxEffectDamage`), not a cost, can end the game; a `damage` event as for `ctx.damage`. Returns the HP lost.
- Lua API version +1, `docs/lua-api.md`, `GLOSSARY.md`.

## UI, agent, docs

- UI: a `summon_free` hand-menu entry ("Triệu hồi ĐB (đối thủ có Cự Thú)"), slot step on your row, stance pick
  (cursor `via: "summon_free"`); rules panel lines for `tag_limit` and `summon_free`; `/api/cards` fields.
- Agent prompt: `summon_free` action and the Cự Thú limit next to the RUL-031 bullet.
- `docs/mechanics.md`, `docs/HowToPlay.md` + `HowToPlayDialog`, `docs/card-design.md` register,
  `docs/factions/shared.md`, faction docs, pins and the agent-text golden (approved with the cards).
- `TODO.md`: close `EFX-076`, `EFX-077`; records in `docs/decisions.md`.
