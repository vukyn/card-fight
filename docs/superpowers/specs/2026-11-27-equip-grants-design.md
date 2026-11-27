# Equip grants: faction limit and granted Bất tử (EFX-041)

Status: approved by the owner 2026-11-27 ("làm trước, chưa ship lá").

## Intent

An equip spell today only adds ATK (`equip: {atk}`). Planned cards need two more things:
Giáp vảy rồng ("Chỉ gắn cho quái Phe Rồng. Quái được gắn có Bất tử (1)."), Rìu Goblin,
Khiên hiệp sĩ, Hạt giống sự sống. This change adds the engine and loader support. **No card
ships in this change**: Giáp vảy rồng ships with `EFX-032`.

## Goals

- **Faction limit:** `equip: { faction: <id> }`. `cast:<hand>:<slot>` is legal only on an own
  unit that matches the faction (`Presence{Faction}.Matches`; a token never matches). No target
  left = no cast action for that card.
- **Granted Bất tử:** `equip: { undying: N }` (1-9). While equipped, the unit's effective Bất tử
  is `Card.Undying + sum(equip.undying of its equips)`, capped at `maxUndying` (9). Battle
  (`battleDestroy`) reads the effective value.
- When the equip leaves, the grant leaves. `UndyingUsed` stays as counted (a unit that already
  used its one save loses Bất tử for the rest of the turn).
- **Data shape:** `equip` keys are `atk`, `undying`, `faction`, each optional, but at least one of
  `atk` / `undying` is required. `atk` 1-9 when present, `undying` 1-9, `faction` an id from
  `engine.Factions`.
- **Views:** a unit view copy carries `undying_bonus` (omitted when 0), set like `atk_aura`, only
  the part that fits under the cap. `card.undying + undying_bonus` is the value battle uses. The
  UI shield, the `còn Bất tử` / `hết Bất tử lượt này` labels and the unit's `Bất tử (N)` chip read
  that sum. The agent sees the same field.
- Agent prompt, `docs/HowToPlay.md` and `HowToPlayDialog` explain both rules.

## Non-goals

- Granting `taunt` / `recall`. The data shape leaves room (another key in `equip`), nothing more.
- Shipping any card.
- A Lua hook on equips (Hạt giống sự sống's trigger is a later item).

## Approaches

1. **Data keys on `equip`, engine computes effective values (chosen).** Same owner rule as
   Bất tử / Khiêu khích: same rule, another number = data. No script.
2. Lua hook on equip spells. Rejected: nothing here is per-card logic; it widens the sandbox.
3. Mutate `Unit.Card.Undying` on attach/detach. Rejected: two writers of one value, and detach
   paths (`leaveField`, Gió lốc) would each need to undo it; reading from the zones is how the
   ATK bonus already works.

## Left to the builder

Names of helpers, test names, where the story lives.
