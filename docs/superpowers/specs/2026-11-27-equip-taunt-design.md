# Equip grants Khiêu khích, and Knight's Shield (EFX-047)

Status: approved by the owner 2026-11-27 ("làm luôn với lá").

## Intent

An equip spell can add ATK and grant Bất tử (`EFX-041`) but cannot grant Khiêu khích. Khiên hiệp sĩ
(`EFX-035`: "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích.") needs it. This change adds
the grant **and ships the card**.

## Goals

1. **Data:** `equip: {atk?, undying?, taunt?, faction?}`; at least one of `atk` / `undying` / `taunt`.
   `taunt` is a boolean (`true` only; `false` is the same as absent).
2. **Engine:** `EquipStats.Taunt bool`. `effectiveTaunt(p, slot)` = `Card.Taunt` or any attached
   equip with `Taunt`. The attack-target listing (`actions.go`, the taunt rule) reads it for both the
   "defender has a taunt monster" check and the "target is a taunt monster" check. When the equip
   leaves (unit destroyed, equip destroyed by Gust, any `leaveField`), the grant goes with it on the
   next read. A token can receive the grant from an equip without a faction (a faction equip never
   targets a token).
3. **View:** the unit view copy carries `taunt_granted: true` (omitted when false) when an equip
   grants Khiêu khích and the card has none printed. Both seats and the agent see it (equips are
   public). The UI's field-unit detail shows the "Khiêu khích" chip when `taunt || taunt_granted`;
   hand, catalog and deck builder keep the printed value.
4. **Card:** Knight's Shield, `knights_shield`, no 34, `name_vi` "Khiên Hiệp Sĩ", spell equip,
   rarity rare, `faction: knight`, `equip: {taunt: true, faction: knight}`, text
   "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích.", printings `normal`, `foil`, no
   image yet (art comes later with its record in `data/cards/art/knights_shield.md`).
5. Docs: agent prompt line (equip may grant Khiêu khích; `taunt_granted`), `docs/HowToPlay.md` +
   `HowToPlayDialog` (same sentence), `CLAUDE.md` (spell cards paragraph, Khiêu khích paragraph,
   the new card), `TODO.md` closes `EFX-047` and marks Khiên hiệp sĩ shipped in `EFX-035`.

## Non-goals

- Other granted keywords (Bay, Thu hồi). Art for the card.

## Approaches

- **Chosen:** mirror `EFX-041`: a field on `EquipStats`, an effective-value helper read by the rule,
  a view-only flag so printed and granted stay distinct.
- Set `Card.Taunt` on the view copy: rejected, it would show a granted keyword as printed and hide
  where it comes from.

## Left to the builder

- Test names; pool/price pins (`TestBasicPoolHasThirtyThreeCardsNormalFirst` and friends) move to 34.
