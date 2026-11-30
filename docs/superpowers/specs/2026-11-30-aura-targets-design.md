# Aura targets, granted Bất tử and token counts (`EFX-056`)

Date: 2026-11-30. Status: approved approach (owner chose A); design awaiting approval.

## Intent

A Trên sân (`on_field`) aura today gives `self` to its own unit and `others` to **every** other
own unit. Several fixed MYT cards name who they buff: a faction (Lạc Long Quân), the owner's
tokens (Bồ Chính) or named cards (Đường Tăng, Ngưu Ma Vương, Mị Nương), and Mị Nương also grants
Bất tử. Lạc Tướng counts the owner's tokens. Two equips add more ATK on one named monster
(Như Ý Kim Cô Bổng, Giày Thuỷ Tinh). This item builds those engine pieces **and ships the six
cards they unblock today** (owner: "ship luôn").

## Goals

1. `on_field` may return `grants`: targeted ATK and/or Bất tử for other own units.
2. `count_own_field{ token = true }` counts the owner's tokens.
3. An equip may carry a name bonus: extra ATK when attached to a named monster.
4. Ship six cards (below), Lua API v40.

## Non-goals

- Lạc Long Quân (`RUL-019`), Mị Nương (`EFX-061`), Giày Thuỷ Tinh (`CRD-017`, no Cổ Tích faction
  yet), Princess Iron Fan (`EFX-060`). The engine supports their auras; the cards wait.
- Granting any keyword other than Bất tử (Khiêu khích, Bay) from an aura.
- A DEF aura (Lâu Đài Phép stays on `CRD-011`).
- Art: the owner makes it; the six ship without images, as earlier cards did.

## Anti-goals

- An aura must never read hidden information (no `has_card`, no hand or deck): it is public on
  every view, as `on_field` is today.
- No more Lua calls per ATK read than today: one `on_field` call per aura-bearing unit.
- The view and battle must agree: the ATK a view shows (`card.atk + atk_bonus + atk_aura`) and
  the Bất tử it shows (`card.undying + undying_bonus`) are what battle uses.

## Approaches considered

- **A (chosen): extend the `on_field` return with `grants`.** Matching happens in Go
  (`Presence.Matches` plus a token flag), so one Lua call per source, as today.
- B: declare auras in YAML (`aura:`), no script. Rejected: Lạc Tướng still needs Lua, so Trên sân
  would live in two mechanisms.
- C: call `on_field` per target with `ctx.target`. Rejected: Lua calls multiply by the number of
  units on every ATK read.

## Design

### `on_field` return (Lua API v40)

Accepted shapes:

- an integer `n` (unchanged: own bonus);
- `{ self = n, others = m }` (unchanged; both keys required, as today);
- **new:** a table with `grants` and optional `self` / `others` (missing = 0):

```lua
return {
  self = 0,                       -- optional when grants is present
  grants = {
    { to = { names = { "Sun Wukong", "Zhu Bajie", "Sha Wujing" } }, atk = 2 },
    { to = { token = true }, atk = 1 },
    { to = { faction = "lac_hong" }, atk = 1, undying = 1 },
  },
}
```

- `grants`: an array of 1..4 entries. Each entry has `to` (required) and at least one of `atk`
  (integer 1..`MaxATK`) and `undying` (integer 1..`MaxUndying`); no other key.
- `to`: exactly one of `faction` (a valid faction id; never matches a token), `token = true`
  (every own token), `names` (array of 1..6 exact card names, each 1-40 chars, compared with
  `Card.Name`, tokens included), `name` (one exact name). Any other key, an empty `names`, a
  non-`true` `token`, or an unknown faction makes the whole return invalid.
- An invalid return keeps today's rule: logged with the card id (rate-limited), counts as 0 —
  **no** self, others or grants from that source.
- A grant applies to **every other** own unit that matches (never the source itself; the source's
  own bonus is `self`). Grants from several sources and several entries add up.

Engine: `FieldBonus` gains `Grants []AuraGrant` with `AuraGrant{To AuraTarget, ATK, Undying int}`
and `AuraTarget{Presence; Token bool; Names []string}`, plus `AuraTarget.Matches(Card) bool`.

### Where grants are read

- **ATK:** `atkAura(p, slot)` adds, for each other aura source, `others` plus the ATK of every
  grant whose target matches the unit in `slot`. The 0..`MaxATK` clamp is unchanged.
- **Bất tử:** `effectiveUndying(p, slot)` adds the `undying` of every matching grant from other
  sources, capped at `MaxUndying`. That one function feeds battle (`battleDestroy`) and the view
  (`undying_bonus` = effective − printed), so the shield in the UI follows with no UI change.
  ⚠️ `effectiveUndying` now runs `on_field` hooks: it must keep its callers read-only (it already
  runs inside view building and battle; check no caller holds a state that a hook could see
  half-written).
- **When the source leaves**, its grants stop at the next read. Saves already spent stay spent
  (`UndyingUsed`), as with an equip that leaves. Grants are read live (builder call): a battle
  involves one unit per side and a grant reaches own units only, so a source and the ally it
  saves are never destroyed in the same battle; effect destroys ignore Bất tử anyway.
- **Shapes (builder call):** `{ self = n }` or `{ others = m }` without `grants` stays invalid,
  as today; only a table holding `grants` may omit `self` / `others` (missing = 0).

### `count_own_field{ token = true }`

A fourth filter key beside `name` / `contains` / `faction` (still exactly one). Counts the
owner's tokens on the field, either stance. `exclude_self` is accepted but moot (the caller is
never a token).

### Equip name bonus

Equip YAML gains `bonus: { name: "<exact card name>", atk: n }` (`n` 1..9; `name` 1-40 chars;
both required). `EquipStats.Bonus *EquipBonus`. `spellBonus` adds `Bonus.ATK` when the equipped
unit's `Card.Name` equals `Bonus.Name`. An equip with `bonus` still needs its base grant
(`atk`, `undying`, `taunt` or `immune_effect_destroy`). It is shown through the equip's `text:`.

### Cards (MYT 30–35, `data/cards/myt.yaml`)

| no | id | name / name_vi | type | data | effect |
|---|---|---|---|---|---|
| 30 | `tang_sanzang` | Tang Sanzang / Đường Tăng | monster, rare, 0/4, `tay_du` | `taunt: true` | Trên sân: Sun Wukong, Zhu Bajie, Sha Wujing +2 ATK (grant by `names`) |
| 31 | `white_dragon_horse` | White Dragon Horse / Bạch Long Mã | monster, rare, 3/2, `tay_du` | `flying: true`, `cost: { presence: { name: "Tang Sanzang" } }` | none (no script) |
| 32 | `bull_demon_king` | Bull Demon King / Ngưu Ma Vương | monster, legendary, 7/6, `tay_du` | `cost: { sacrifice: 2 }` | Tiêu diệt: `add_atk(1)`; Trên sân: Princess Iron Fan, Red Boy +2 ATK |
| 33 | `ruyi_jingu_bang` | Ruyi Jingu Bang / Như Ý Kim Cô Bổng | equip, epic | `equip: { atk: 2, faction: tay_du, bonus: { name: "Sun Wukong", atk: 2 } }` | text: "Chỉ gắn cho quái Phe Tây Du: +2 ATK; gắn cho Tôn Ngộ Không thì +4 ATK." |
| 34 | `lac_lord` | Lac Lord / Lạc Tướng | monster, common, 2/3, `lac_hong` | — | Trên sân: `count_own_field{ token = true }` → `self` |
| 35 | `bo_chinh` | Bo Chinh / Bồ Chính | monster, common, 1/2, `lac_hong` | — | Trên sân: own tokens +1 ATK (grant `token = true`) |

Card texts are the owner's from `docs/factions/*.md`, with the English names in the scripts.
Printings follow the Tây Du wave (`internal/cards/tay_du_test.go`): monsters `normal` + `foil`,
spells `normal` + `foil` + `fullart`, **except a legendary**, which also gets `fullart`
(owner 2026-11-30: "bổ sung thêm fullart cho các lá huyền thoại đã có và sắp làm"), so Bull Demon
King is `normal` + `foil` + `fullart`.

### Fullart for every legendary (owner request 2026-11-30)

Every legendary card carries a `fullart` printing (same image as `normal`). Shipped legendaries
missing it get one: `sylvan_sovereign`, `saint_giong`, `sun_wukong`, `jade_emperor`. The rule is
written into `docs/card-design.md` (checklist) and pinned by a test over the whole pool
(`TestLegendaryHasFullart`, `internal/cards`). No `data/limits.yaml` entry. Names in `name` match the shipped English
names (`Sun Wukong`, `Zhu Bajie`, `Sha Wujing`, `Red Boy`); `Princess Iron Fan` is not shipped
and simply matches nothing until it is.

### Agent, UI, docs

- Prompt (`claude.md.tmpl`): one paragraph on targeted auras and the equip name bonus; the
  golden `agent_text.golden.json` regenerates (diff limited to these cards and that paragraph).
- UI: no new component. ATK and Bất tử already come through `atk_aura` / `undying_bonus`. The
  detail panel lists an aura's targets through the card's effect text.
- `CLAUDE.md` Lua API bullet (v40), `docs/TECHNICAL_OVERVIEW.md`, `docs/card-design.md`
  register, `docs/factions/*.md` (regenerated by `make faction-docs`), TODO (`EFX-056` done,
  `CRD-010` / `CRD-013` counts, Bạch Long Mã note), `docs/decisions.md` record.

## Tests that pin it

- Engine: grant by faction / token / names / name reaches matching other units only, never the
  source; two sources add up; clamp at 99; undying grant counted in battle and in
  `undying_bonus`; grant stops when the source leaves; spent saves stay spent; view ATK equals
  battle ATK with grants.
- Effects: every invalid `grants` shape counts as 0 and logs; `count_own_field{token=true}`;
  the old two shapes unchanged.
- Cards: data loads (pool pins move by +6), each card's text matches behaviour, Bạch Long Mã's
  summon is legal only with Tang Sanzang on the field, Ruyi on Sun Wukong = +4, on another
  Tây Du monster = +2, Bull Demon King's Tiêu diệt.
- Agent view shows the granted ATK/undying (`internal/mcpserver`), prompt test.

## Left to the builder

Exact Go names beyond those above, log wording, test file layout.
