# Ally-destroyed zone trigger and Eighty-One Tribulations (EFX-069)

## Intent

Tây Du's 81 Kiếp Nạn (`CRD-013`): "Mỗi khi 1 quái Phe Tây Du của bạn bị phá: +1 Nạn. Đủ 9 Nạn: rút 3 lá, rồi phép này
vào mộ." Nothing in the engine reacts to a player's own monster being destroyed, and a zone script cannot send its own
spell to the graveyard.

## Approaches

1. **A continuous-spell trigger `ally_destroyed` plus `ctx.retire()` (chosen).** The counting and the threshold stay in
   the card's script; the engine only says "one of your monsters was destroyed".
2. Card data (`continuous: { count_destroyed: { faction }, at, draw }`): one card, so a data rule would be a one-off.
3. Reuse `destroy_spell` for the self-removal: it emits `destroy`, which the owner refused (decision 3).

## Design

- **Trigger** `ally_destroyed` = "Khi quái của bạn bị phá" / "When Your Monster Is Destroyed", continuous spells only (a
  load error on any other card). Hook `on_ally_destroyed(ctx)`.
- **When** (owner 2026-12-03): a unit standing on the spell owner's **field** (the controller's side, decision 2) leaves
  through `Game.destroy`: battle, effect and Tự huỷ destroys (decision 1). Never for Hiến tế, Thu hồi, a Mực nước recall,
  a Bất tử save or a ward. A token counts (faction `""`). A merged unit counts once (its top card).
- **Order**: a trigger link like the others, raised after the destroyed card's Bị phá and Xuống mộ, so it resolves after
  them at the next checkpoint; one link per firing spell, zone order; resolves only while the same spell is in its zone
  and the game goes on; emits `effect` (detail `ally_destroyed`, zone).
- **ctx**: `ctx.event.destroyed = {slot, id, name, faction}`; the zone calls of a continuous spell (`ctx.zone`, counters);
  Cuối lượt's powers (draw, summon_token, add_counter on the zone, heal, damage, getters); no offer.
- **`ctx.retire()`** (only in `on_ally_destroyed`): the spell leaves its zone for its owner's graveyard with **no
  `destroy` event** (decision 3); a new public event `retire` {player, card, zone}. A second call is a script error.
- **Counter** `tribulation` = "Nạn" / "Tribulation", zone kind, max 9.
- **Card** (decision 4): Eighty-One Tribulations / 81 Kiếp Nạn (`eighty_one_tribulations`), MYT, epic continuous spell,
  Phe Tây Du, no `turns` (never expires), art on normal + foil + fullart. Script: a Tây Du faction destroyed → +1 Nạn;
  at 9 → draw 3, then `retire()`.
- Lua API v56.

## Builder calls

- Tokens and created cards fire the trigger (faction `""`), so a script filters by faction itself.
- The hook runs with the engine's Cuối lượt permissions (the equip-hook precedent), plus `retire`.
