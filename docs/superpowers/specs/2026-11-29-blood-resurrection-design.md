# Blood Resurrection (`EFX-055` card 6): design

Status: approved by the owner 2026-11-29 ("duyệt, subagent").

## Intent

Card 6 of the eleven faction-less cards (`EFX-055`): "hiến 5 máu kéo 1 quái trong mộ lên sân (tối đa 2), nhưng sẽ
mất battle phase trong lượt này". It is a strong comeback spell: up to two monsters back from your graveyard, paid
in HP, at the cost of the turn's attacks.

## Owner decisions (2026-11-28 and 2026-11-29)

- Name **Blood Resurrection**, `name_vi` **Huyết Tế Hồi Sinh**, id `blood_resurrection`, no **61**.
- **Epic**, instant spell (`spell: instant`), **no faction**; `data/limits.yaml` `blood_resurrection: 1`.
- **Castable only in Main 1**, and the card text says so (owner 2026-11-29: "chỉ cho kích main 1, ghi rõ trong
  text"). This replaces the earlier "Main 2 if no unit attacked" reading, so no "attacked this turn" read is needed.
- **Any monster** in the owner's graveyard (no faction or name filter), up to **2**.
- **5 HP paid as each one is placed** (at most 10). Paying needs HP above 5 (the `pay_hp` rule: a payment never ends
  the game).
- The **first** revive has **no skip** (as Dragon Tomb: the gate guarantees it can happen); the **second** is
  optional (`Bỏ qua`).
- Casting it loses the battle phase this turn: `to_battle` is not legal for the rest of the turn.

## Card

```yaml
- id: blood_resurrection
  no: 61
  name: Blood Resurrection
  name_vi: Huyết Tế Hồi Sinh
  type: spell
  spell: instant
  rarity: epic
  printings: [normal, foil, fullart]   # images added when the owner sends the art
  effects:
    script: blood_resurrection.lua
    list:
      - trigger: cast
        text: "Chỉ dùng trong Main 1. Trả 5 HP: Triệu hồi ĐB 1 quái từ mộ của bạn; sau đó có thể trả thêm 5 HP để Triệu hồi ĐB thêm 1 quái. Lượt này bạn không được vào Battle phase."
```

## Behaviour

- **Gate** (`can_cast`): `ctx.phase() == "main1"`, `ctx.owner_hp() > 5`, `#ctx.own_field() < ctx.max_field()`, and
  at least one graveyard monster that can be Triệu hồi ĐB (`grave_cards{}` minus entries with `no_special_summon`).
- **Cast** (`on_cast`): `ctx.skip_battle()`, then `ctx.offer{ step = "card1" }`. Nothing is paid yet.
- **Steps**, all **public** (the graveyard and free slots are public):
  1. `card1`: one option per distinct revivable graveyard monster (`id` = card id, label = name), no skip.
  2. `place1:<id>`: `attack:<slot>` / `defense:<slot>` per free slot. On the answer: `pay_hp(5)`, then
     `summon_card("grave", id, slot, stance)`. Then, if HP is still above 5, a slot is free and a revivable
     monster remains, offer `card2`.
  3. `card2`: as `card1` plus `skip` "Bỏ qua".
  4. `place2:<id>`: as `place1`, with no further step.
- An empty option list drops the step (existing engine rule), so a field that filled meanwhile ends the effect.

## Engine and Lua API (v32)

- `ctx.phase()`: read-only, every hook (cast gate included): the current phase id (`setup`, `draw`, `main1`,
  `battle`, `main2`, `end`, as `engine.Phase`). `EffectAPI.Phase() Phase`.
- `ctx.skip_battle()`: only in `on_cast` (a script error in every other hook, `on_choice` of a cast included, and
  with any argument). Sets a per-turn flag on the game; while set, `LegalActions` omits `to_battle`. The flag resets
  at the next turn start (`drawPhase`). Emits a public event `battle_skip` {player = owner, card = the source}.
  After game over it does nothing. Calling it twice is harmless (one event per call is fine; the flag stays set).
  `EffectAPI.SkipBattle() error`.
- `ctx.pay_hp(n)` is also allowed in **`on_choice` of a `cast` decision** (engine `PayHP` and the sandbox both
  check: `hookChoice` with trigger `cast`). Other choice hooks still raise. Same rules otherwise (HP must be above
  n, `cost` event `detail` `hp`).
- `ctx.grave_cards{}` with an **empty table** lists every monster in the owner's graveyard (one per distinct id,
  oldest first), as `hand_cards{}` does for the hand. Every entry now also carries `no_special_summon` (boolean).
  The filtered forms are unchanged.

## UI, agent, docs

- Log line for `battle_skip`: "<who> bỏ Battle phase lượt này (<card>)" (`describeEvent`); the banter chat's event
  describer gets the same fact if it switches on event types.
- Agent prompt (`claude.md.tmpl`): one card line (Main 1 only, `to_battle` disappears from `legal` after the cast,
  the steps and the HP payments).
- `docs/HowToPlay.md` + `HowToPlayDialog`: one line for the card (edit both).
- CLAUDE.md "Narrow API" goes to v32 with the four changes; TECHNICAL_OVERVIEW; TODO `EFX-055` row 6 shipped;
  `docs/decisions.md` under `EFX-055`.

## Non-goals

- No "attacked this turn" read (Main 1 only makes it unnecessary).
- No view field for the skipped battle: `legal` already lacks `to_battle`, and the log says why.
- Art: added later when the owner sends it (prompt record in `data/cards/art/` in the same commit as the image).

## Left to the builder

Test names, file split, the exact log wording in the UI if it must match an existing pattern.
