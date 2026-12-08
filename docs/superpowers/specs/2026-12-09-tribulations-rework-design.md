# CRD-039: Eighty-One Tribulations reworked

Raised 2026-12-09 by the owner when `CRD-035` cut the card from both Tây Du decks: "ghi nhận lại để tối ưu chứ ko phải lá chết luôn của phe". Approved the same day: "A, duyệt, nâng lua api".

## Why

Eighty-One Tribulations / 81 Kiếp Nạn (MYT 69, epic continuous spell, Phe Tây Du) gained 1 Nạn per own Tây Du monster destroyed and drew 3 at 9. In play it never paid: 1 Nạn in g25, 6 in g26 (`as-tay_du_pilgrims.md`). It also listened to the same event as Book of Life and Death.

## Approaches

- **A (chosen): the journey moves by itself.** Đầu lượt: +1 Nạn; each own Tây Du monster destroyed: +1 Nạn. At 3 and at 6 Nạn draw 1; at 9 draw 2, then the spell goes to the graveyard (thỉnh được kinh). Works in every match (at most 9 of its owner's turns), faster when the pilgrims suffer; 4 cards in all, along the way. Needs `ctx.retire()` at Đầu lượt: `EFX-094`, Lua API v73 (owner approved).
- B: destroys only, draw 1 per 3 Nạn, retire at 9. No engine change, but still dead when none of its owner's monsters die. Rejected.

## Card

| field | value |
| --- | --- |
| text | Không hết hạn. Đủ 3 Nạn, đủ 6 Nạn: rút 1 lá. Đủ 9 Nạn: rút 2 lá, rồi phép này vào mộ (thỉnh được kinh). |
| text_en | Never expires. At 3 and at 6 Tribulation: draw 1 card. At 9 Tribulation: draw 2 cards, then this card goes to the graveyard. |
| `turn_start` (draws) | +1 Nạn. / +1 Tribulation. |
| `ally_destroyed` (draws) | nếu đó là quái Phe Tây Du: +1 Nạn. / if it is a Journey West monster: +1 Tribulation. |

Same number, rarity and art. Counter `tribulation` (zone, max 9) unchanged.

## Engine (`EFX-094`)

`effectAPI.Retire` and the sandbox's `ctx.retire` accept the zone `turn_start` hook as well as `ally_destroyed`; everything else is refused as before.

## What moves

`data/cards/myt.yaml`, `eighty_one_tribulations.lua`, its tests; `internal/engine/zone_effects.go`, `internal/effects/sandbox.go` and their tests; `docs/lua-api.md` (v73), `docs/mechanics.md`, `docs/HowToPlay.md` + `HowToPlayDialog.tsx`, the agent prompt, `docs/card-design.md` register, `docs/card-watchlist.md` (row removed), `docs/factions/tay_du.md` (regenerated), the agent-text golden; `tay_du_pilgrims` takes it back for Lucky Rummage; `TODO.md` closes `CRD-039`, adds `EFX-094`; `docs/decisions.md`.
