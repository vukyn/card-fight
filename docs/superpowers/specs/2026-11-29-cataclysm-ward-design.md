# Cataclysm and Arcane Ward (EFX-055 cards 7 and 8)

Approved by the owner 2026-11-29 (names, rarities and behaviour "duyệt như đề xuất"; Cataclysm limited to 1
copy; the ward covers every effect destroy). Earlier rulings (2026-11-28): card 7 destroys every monster on
both sides and Bất tử does not save it; card 8 protects against destroy effects whoever plays them ("bảo vệ
dc lá 7 dù ai dùng").

## Cards

- **Cataclysm** (`cataclysm`, no 57, Đại Thảm Hoạ): instant spell, epic, no faction, trigger `cast`, text
  "Phá huỷ toàn bộ quái trên sân." `data/limits.yaml`: `cataclysm: 1`.
- **Arcane Ward** (`arcane_ward`, no 58, Khiên Phép): equip spell, rare, no faction, no ATK, text "Quái được
  gắn không bị phá huỷ bởi hiệu ứng." Card data `equip: { immune_effect_destroy: true }`.

## Engine

- **Effect immunity.** `EquipStats.ImmuneEffectDestroy` (`immune_effect_destroy`), a grant like `taunt`:
  an equip may carry it instead of `atk` / `undying` / `taunt`. `g.effectImmune(p, slot)` reads the zones.
  Unit views carry `effect_immune` (omitted when false); `own_field()` / `opp_field()` entries carry
  `effect_immune` too.
- **One effect-destroy path.** `g.destroyByEffect(p, slot)`: an immune unit stays and an event `ward`
  (player = owner, card, slot) is emitted; otherwise `g.destroy`. Goblin Trap's `destroy` result and
  Cataclysm use it. Battle, Tự huỷ and sacrifice never read the ward.
- **`ctx.destroy_all_monsters()`** (Lua API v30), only in `on_cast` (trigger `cast`): the engine snapshots
  every unit, the caster's side first, then the opponent's, each in slot order, and destroys each one that
  is still the same unit in its slot through `destroyByEffect`, stopping at game over. Returns the number
  destroyed. Tokens vanish; Bất tử does not save; a unit placed during the loop (Stone Golem's tokens) is
  not in the snapshot.
- **Cataclysm's `can_cast`**: a unit on either field without `effect_immune`.

## UI and text

`CounterPills` pill "Miễn phá hiệu ứng" (`data-effect-immune`); log line "<card> được Khiên Phép bảo vệ:
không bị phá" for `ward`; prompt, `docs/HowToPlay.md` + `HowToPlayDialog`.
