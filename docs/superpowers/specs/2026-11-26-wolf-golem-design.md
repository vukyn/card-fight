# Wolf Pup and Stone Golem effects (EFX-030, EFX-031)

Date: 2026-11-26. Owner decisions taken in chat on 2026-11-26.

## Intent

Two Phe Rừng monsters that have no effect yet get one. Both use the Bị phá trigger and only
the existing Lua API (v11). No engine change and no new API.

## Wolf Pup (EFX-030)

Card text: "Triệu hồi ĐB 1 Wolf Pup khác từ deck." (trigger `destroyed`, Bị phá).

- `data/cards/basic.yaml`: `wolf_pup` gets `effects: { script: wolf_pup.lua, list: [{ trigger: destroyed, text: ... }] }`.
- `data/cards/effects/wolf_pup.lua`, the Dragon Egg pattern (`EFX-010`), **one private step**:
  - `on_destroyed`: when `#ctx.free_slots(ctx.owner) > 0`, call `ctx.offer{ step = "summon", private = true }`.
    It opens whether or not the deck holds a Wolf Pup, so the opponent learns nothing about the deck.
    (The dead pup's slot is already empty here, so it counts as free.)
  - `choice_options`: re-check `free_slots` (empty -> return `{}`, the offer drops). When
    `ctx.has_card("deck", "wolf_pup")`, list one option per free slot and stance:
    `attack:<slot>` "Tấn công, ô N" and `defense:<slot>` "Phòng thủ, ô N" (at most 6: the field has 3 slots).
    Always add `skip` "Bỏ qua" last. With no pup in the deck the list is only `Bỏ qua`.
  - `on_choice`: `skip` does nothing; otherwise `ctx.summon_card("deck", "wolf_pup", slot, stance)`.
    The deck reshuffles (`shuffle` event) and the `summon` event carries `from: "deck"`.
- Owner decision: private, one step (not Dragon Egg's three steps).
- Not triggered by a sacrifice or an End-phase discard (Bị phá only). Not after game over (engine gate).
- A chain is bounded by `cards.MaxCopies` (3).

## Stone Golem (EFX-031)

Card text: `Triệu hồi ĐB 2 token "Đá vụn" 0/2 ở thế Phòng thủ (nếu còn ô trống).` (trigger `destroyed`).

- `stone_golem` gets `effects: { script: stone_golem.lua, list: [{ trigger: destroyed, text: ... }] }`.
- `data/cards/effects/stone_golem.lua`: `on_destroyed` summons `rubble_token` with
  `ctx.summon_token(ctx.owner, slot, "defense", { id = "rubble_token" })` into the first (lowest)
  two of `ctx.free_slots(ctx.owner)`; one free slot gives one token, none gives nothing.
  Compulsory, no decision. The Golem's own slot counts as free.
- Token `rubble_token` in `basic.yaml` `tokens:`: name `Đá vụn`, atk 0, def 2, printings
  `normal`, `fullart`, `colorless`, `manga` (owner decision: all four, `normal` first), **no `image`**
  (owner decision: no art for now; the UI shows the art-less card). No art record yet: a record is
  added with the image.

## Docs

- Agent prompt (`internal/agent/claude.md.tmpl`): one line per card, with Wolf Pup's
  private decision ids (`choose:attack:<ô>`, `choose:defense:<ô>`, `choose:skip`) and the fact that
  only `Bỏ qua` shows when the deck has no Wolf Pup; Đá vụn is a token (vanishes when destroyed).
- `docs/HowToPlay.md` + `HowToPlayDialog` (edit both), `CLAUDE.md`, `TODO.md` (both rows done,
  Done paragraph), `docs/decisions.md` records `EFX-030` and `EFX-031`.

## Left to the builder

Test names and harness choice, exact Vietnamese wording of the rule lines.
