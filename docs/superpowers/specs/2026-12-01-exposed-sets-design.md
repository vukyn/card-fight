# Exposed face-down cards (`EFX-063`)

Approved by the owner 2026-12-01.

## Intent

A face-down card is never shown to the opponent before it fires or leaves. Two cards break that on purpose:
Mị Châu (Lạc Hồng: while she is on the field the opponent sees her side's face-down cards) and Hoả Nhãn Kim
Tinh (Tây Du trap: on the opponent's Triệu hồi thường, flip every face-down card of theirs). The reveal must be an
explicit, logged, public state of the card, never a side door (`RUL-012` redaction points).

## Owner decisions 2026-12-01

- Hoả Nhãn Kim Tinh: the cards stay face down and **can still fire**; both seats see their names until they leave.
- Mị Châu: **only while she is on the field**; cards set later are seen too; they hide again when she leaves.
- Ship both cards with art.

## Rules

- **Two sources.** `SpellSlot.Shown` (engine-only, set by a trap result, kept until the card leaves its zone) and a
  live exposure: every face-down card of side `p` is visible while `p`'s field holds a unit whose card has
  `exposes_sets: true` (card data, monsters only; the controller's side, so a stolen Mị Châu exposes the
  controller's cards). `visibleSet(p, z) = FaceDown && (Shown || exposed(p))`.
- **Redaction points read it:** `Game.side` gives the opponent the full card and sets `exposed: true` on the view
  copy (both seats); `SpellCards` returns `id` / `name` with `face_down`; `MaskHidden` treats an exposed face-down
  card as public. `ViewEvents` still blanks the `set` event (stateless); the reveal is logged by `expose`.
- **Logging:** at the end of every `Apply`, each face-down card that became visible emits `expose`
  {player = its owner, card, zone} (public), once per stretch of visibility (`SpellSlot.ExposeLogged`, reset when it
  hides). No event when it hides.
- **Trap result:** an `opp_summon` trap's `on_trigger` may return `{ reveal_sets = true }` (alone; anything else with
  it is logged and counts as `{}`): every face-down card of the summoning player gets `Shown`. A negated trap
  reveals nothing. Lua API v55.

## Cards

- **My Chau** (`my_chau`, MYT 66, Mị Châu, rare 1/4, Phe Lạc Hồng): `exposes_sets: true`; Trên sân text (script
  `on_field` returns 0; the +2 lives in Divine Crossbow's script, which already reads "My Chau"); Bị phá: one
  `pearl_token` via the short-form `summon_token` (engine placement). Art on `normal` + `foil`.
- **Fiery Golden Eyes** (`fiery_golden_eyes`, MYT 67, Hoả Nhãn Kim Tinh, rare trap, Phe Tây Du): `opp_summon`;
  `can_trigger` needs a face-down card of the opponent (`spell_cards()`), `on_trigger` returns `{ reveal_sets = true }`.
  Art on `normal` + `foil` + `fullart`.

## UI and agent

An exposed face-down strip shows the name and a "Lộ" pill; log line "<card> của <ai> bị lộ". Prompt, HowToPlay
(md + dialog), docs.
