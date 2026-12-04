# Cổ Tích: Rừng sâu (`CRD-011`, section 1)

Date 2026-12-04. Owner answers 2026-12-04:
1. Khu Rừng Tối is activated (Mỗi lượt, once per turn by the player), with no aura.
2. Every Triệu hồi ĐB here (Thợ Săn, Heo Gỗ, Heo Gạch) and the Sói Con token: the player picks the stance.
3. Sói Già's Tiêu diệt (heal 2) uses the existing rule: only when it destroys the defender and survives.
4. No limit on Khu Rừng Tối in `limits.yaml`.

Art: supplied 2026-12-04 (`data/cards/images/<id>.webp`, records in `data/cards/art/`).

## Intent

Ship the seven remaining "Rừng sâu" cards of the Cổ Tích list (`docs/factions/fairy_tale.md`), plus the Sói Con token. The Brick House Pig, Brick Wall and Cursed Spindle cards shipped earlier with `EFX-070`. The section plays as chains of summons (Cô Bé → Thợ Săn; Heo Rơm → Heo Gỗ → Heo Gạch) and a hard wall.

## Engine

Only one change is needed: **an environment may carry no aura** when it has a `per_turn` effect. Today the loader requires `environment: {atk and/or def}` (`internal/cards/cards.go`). That rule stays for an environment without effects. An environment with effects may omit the `environment:` block, or leave it empty, and then gives no bonus. Every aura reader must treat a missing aura as 0. Everything else uses existing API:
- `on_attack`;
- `on_kill`;
- `on_destroyed` with a private `offer`;
- `has_card`, and `summon_card` in the short form, so the player picks slot and stance;
- environment `per_turn` with `can_activate`, and `summon_token` in the short form.

## Cards (MYT 72-78, Phe Cổ Tích `fairy_tale`; renumber at rebase if main takes these)

| card | data | script |
| --- | --- | --- |
| Big Bad Wolf / Sói Già (`big_bad_wolf`, 72, legendary 7/4, Hiến tế 2) | normal + foil + fullart | `on_attack` → `{ target_def = -4 }`; `on_kill` → `heal(2)` |
| Little Red Riding Hood / Cô Bé Quàng Khăn Đỏ (`little_red_riding_hood`, 73, rare 1/3) | | `on_destroyed`: a private step that always opens: `hand` "Từ tay" / "From hand" if the hand holds `huntsman`, `deck` "Từ deck" / "From deck" if the deck does, `skip` "Bỏ qua" / "Skip". A pick calls `summon_card(zone, "huntsman")` |
| The Huntsman / Người Thợ Săn (`huntsman`, 74, rare 4/3) | | `on_attack` → `{ target_atk = -2, target_def = -2 }` |
| Grandmother / Bà Ngoại (`grandmother`, 75, common 0/3) | | `on_destroyed` → `heal(3)` |
| Straw House Pig / Heo Nhà Rơm (`straw_house_pig`, 76, common 1/1) | | `on_destroyed`: a private step that always opens: `card:wood_house_pig` "Lấy Heo Nhà Gỗ" when the deck holds it, plus `skip`; a pick calls `summon_card("deck", "wood_house_pig")` |
| Wood House Pig / Heo Nhà Gỗ (`wood_house_pig`, 77, common 1/3) | | the same, with `brick_house_pig` |
| Dark Forest / Khu Rừng Tối (`dark_forest`, 78, epic environment, normal + foil + fullart) | no aura; the token `wolf_cub_token` is top-level only, not declared on the card | `per_turn`; `can_activate`: `#own_field() < max_field()`; `on_activate`: `summon_token(owner, {id = "wolf_cub_token"})` |
| Wolf Cub / Sói Con (`wolf_cub_token`, token 2/1) | image `wolf_cub_token.webp` | none |

Card texts are the list's Vietnamese wording, with English twins in the GLOSSARY style:
- Sói Già: "Khi tấn công: quái bị tấn công −4 DEF." and "Tiêu diệt: hồi 2 HP."
- Khu Rừng Tối: "Mỗi lượt: đặt 1 token Sói Con (2/1) vào ô trống của bạn."

The private steps follow the CLAUDE.md private-step rule: they open while a slot is free, whatever the hand or deck holds, and the opponent sees no options. A Bị phá in a battle that ends the game opens nothing.

## Agent, UI, docs

- Prompt lines for the chains and Dark Forest, plus a `TestPrompt…` assert.
- The agent golden is regenerated (owner-approved for this card set).
- `make faction-docs`; move the rows out of Planned.
- TODO: the `CRD-011` / `CRD-017` lines.
- `docs/card-design.md` register.
- CLAUDE.md: the environment-without-aura rule in the spell paragraph.
- HowToPlay + `HowToPlayDialog`, if they state that environments always give a bonus.

## Review focus

1. Dark Forest with a full field: no `activate:env` is listed; the token takes the slot and stance the player picks.
2. The pig chain: Heo Rơm → Heo Gỗ → Heo Gạch, each step skippable; a deck without the next pig shows only Bỏ qua.
3. Cô Bé's step lists only the zones that hold the Huntsman; the opponent sees `options: []`.
4. Sói Già's −4 DEF applies to the battle only, floors at 0, and does nothing on a direct attack; the heal fires only on a kill it survives.
5. Every aura reader (`spellBonus`, `defAura`, views, `/api/cards`) treats an aura-less environment as 0, with no panic on a nil aura.
