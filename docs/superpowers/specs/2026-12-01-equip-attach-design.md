# Equip DEF, Bay, on-attach triggers and the wedding gifts (`EFX-061`)

Date 2026-12-01. Lua API v52. Owner answers 2026-12-01:
- Scope: the engine plus all five cards (Voi Chín Ngà, Gà Chín Cựa, Ngựa Chín Hồng Mao, Ngựa Sắt,
  Mị Nương).
- The gift's summon is "có thể": the player may skip it.
- The player picks Mị Nương's stance.
- "Chỉ lên sân bằng sính lễ" blocks every other summon, special summons included.
- Mị Nương is one per field.
- Ngựa Sắt has no faction limit.
- Art: the owner draws it from the prompts given 2026-12-01.

## Intent

Today an equip gives ATK, Bất tử, Khiêu khích and effect immunity. Its only trigger is
`equip_destroyed`. The Lạc Hồng list needs three more things from an equip:
- a DEF grant;
- a Bay grant;
- a trigger when it attaches, which special-summons Mị Nương from the hand or the deck.

## Engine

### Equip grants
`equip:` gains `def` (1..`maxEffect`) and `flying: true`, carried as `EquipStats.DEF` and
`EquipStats.Flying`.
- **DEF.** `effectiveDEF` adds the DEF of every attached equip, capped at `MaxDEF`. Battle, views and
  the Mực nước checks read it from the zones, as they read equip ATK; nothing is stored on the unit.
- **Bay.** `effectiveFlying(p, slot)` is true when the card is printed with Bay or an attached equip
  grants it. Three places read it:
  - `attackActions`, which offers the direct attack over monsters;
  - the `AttackSide.Flying` a trap reads;
  - the view, through `FlyingGranted` on view copies, like `TauntGranted`.

  The UI shows a granted Bay the way it shows a granted Khiêu khích.

### Trigger `equip_attached` (Khi gắn)
A trigger for equips only. It fires once an equip's cast resolves onto its monster (where
`Pending`/`EquipTo` are set). It is raised as a link, like `equip_destroyed`. The Lua hook is
`on_attached(ctx)`.

`ctx.equipped()` returns the equipped unit as `{ id, name, faction, slot }`:
- it answers in `on_attached` and in the choice hooks of a decision that hook opened;
- it returns nil elsewhere, and nil once the unit has left the field.

`ctx.offer{ private = true }` and `ctx.summon_card(zone, id)` (no stance, so the player picks it)
are allowed in its `on_choice`.

The equip loader accepts `equip_attached` beside `equip_destroyed`; any other trigger on an equip
stays a load error.

### Summon restrictions (Mị Nương)
A monster card gains `summon_by_tag: <tag id>`, carried as `Card.SummonByTag`. Such a card:
- is never normal summoned or set;
- reaches the field only through a `summon_card` run by a card that carries that tag;
- is refused by every other special summon (summon traps, `summon_self`, merges, other
  `summon_card` callers), with the same `ErrBadSummon` path that `NoSpecialSummon` uses.

`one_per_field` now also applies to monsters: a placement or summon of a card with that flag is
refused while its owner's field holds a unit with the same id.

The two flags load only on monsters; `summon_by_tag` must name a known tag. Card detail lines:
- "Chỉ lên sân bằng hiệu ứng của lá Lễ vật" / "Only enters the field through an Offering card's
  effect";
- "Mỗi sân 1 lá" (the existing one-per-field line).

## Cards (MYT 59-63, Phe Lạc Hồng)

| card | data | script |
| --- | --- | --- |
| Nine-Tusk Elephant / Voi Chín Ngà (`nine_tusk_elephant`, 59, epic, equip) | `equip: { atk: 2, def: 2, faction: lac_hong }`, `tags: [offering]` | `nine_gifts.lua`, shared: `on_attached` runs only when `ctx.equipped().id` is `son_tinh` or `thuy_tinh` and Mị Nương is not on the owner's field (public facts only). It offers a private step that always opens: `hand` "Từ tay" if the hand holds Mị Nương, `deck` "Từ deck" if the deck does, `skip` always. A pick calls `summon_card(zone, "mi_nuong")`. |
| Nine-Spur Rooster / Gà Chín Cựa (`nine_spur_rooster`, 60) | same | same script |
| Nine-Mane Horse / Ngựa Chín Hồng Mao (`nine_mane_horse`, 61) | same | same script |
| Iron Horse / Ngựa Sắt (`iron_horse`, 62, rare, equip) | `equip: { atk: 2, flying: true }` | none |
| Mi Nuong / Mị Nương (`mi_nuong`, 63, epic, 2/2) | `summon_by_tag: offering`, `one_per_field: true` | `on_field`: `grants = { { to = { names = { "Son Tinh", "Thuy Tinh" } }, atk = 3, undying = 1 } }` |

All three gifts read "+2 ATK / +2 DEF cho quái Phe Lạc Hồng. Nếu là Sơn Tinh hoặc Thủy Tinh: Triệu hồi
ĐB Mị Nương từ tay hoặc deck."

The private step:
- shows the opponent only that it opened, so opening it tells nothing about the hand or the deck;
- times out to `skip`;
- leads into placement (slot when several are free, then stance), which is public as for every
  summon.
- It opens only while the owner has a free slot. That is public, the same rule as every private
  step, so whether it opens never depends on hidden information.

The deck is shuffled after a deck pick, as `summon_card` already does.

## Agent, UI, docs

- **Prompt:** equip DEF and Bay grants, Khi gắn, Mị Nương's restriction. The agent golden changes,
  so regenerate it with owner approval.
- **UI:** the granted Bay badge, and the new rules lines.
- **Docs and records:**
  - CLAUDE.md v52 bullet, and the decisions record;
  - TODO closes `EFX-061` and updates `CRD-010`;
  - `make faction-docs`;
  - the card-design register;
  - art records in `data/cards/art/`.

## Review focus

1. A gift on a monster other than Sơn Tinh / Thủy Tinh, or while Mị Nương is already on the field,
   opens nothing.
2. The private step opens whether or not the hand or deck holds Mị Nương, and the opponent's view
   carries no options.
3. Mị Nương from any other summon path (summon trap, `summon_self` from the graveyard, a non-Lễ vật
   `summon_card`, normal summon or set) is refused.
4. Equip DEF stacks with Sơn Tinh's Mực nước DEF and the material DEF and caps at `MaxDEF`.
5. A Khiêu khích on the defender's field still stops a Bay granted by an equip; Bay is lost when the
   equip leaves.
