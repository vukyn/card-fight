# Continuous spells with scripts, counters and activation (`EFX-062`)

Date: 2026-11-30. Status: approved by the owner ("ok"; Nỏ Thần enters with 1 Lẫy).

## Intent

A continuous spell today is data only (turns, upkeep, attack lock). Four approved MYT cards need a
continuous spell that keeps counters, acts at a turn start or end, and can be activated once per
turn: Divine Crossbow / Nỏ Thần, Golden Turtle / Thần Kim Quy and An Duong Vuong (Lạc Hồng), and
Alchemy Furnace / Lò Luyện Đan (Tây Du). This item builds that and ships the four. Mị Châu waits on
`EFX-063`; 81 Kiếp Nạn on `EFX-069`.

## Approaches

Only one sensible way: give continuous spells a script with the existing trigger ids, counters on
the spell zone and an `activate:zone:<n>` action. A data-only rule per card (no script) was dropped:
the four cards differ in every step, which is what scripts are for.

## Design

### Card data

- A continuous spell may carry `effects` (script + list) with triggers `turn_start`, `turn_end`,
  `per_turn` (any subset, each at most once). With effects it needs no lasting data
  (`lock_opponent_attacks` / `upkeep_hp`); `turns` becomes optional (absent = never expires).
  Without effects the old rules stand (a lasting effect and `turns` required).
- `one_per_field: true` (any card type that occupies a zone; used by a continuous spell here): the
  cast is not legal while the caster's own field (zones) holds a card with the same id.
- `counters_start: {kind: n}` (optional, continuous spells with effects only): counters the zone
  gets when the spell lands. Nỏ Thần: `{bolt: 1}`.

### Counters on a spell zone

- `SpellSlot.Counters map[string]int`, shown as `counters: [{kind, label, count}]` on the zone in
  both views (public), lost when the spell leaves.
- `engine.CounterKinds` gains `bolt` "Lẫy" / "Bolt" (max 5) and `elixir` "Kim Đan" / "Elixir"
  (max 3); every kind carries its own max (existing kinds keep 2). The unit counter rules read the
  per-kind max.
- Event `counter` with `zone` (instead of `slot`) for a zone counter; `detail` = kind, `amount` =
  new count; a use emits `counter` with the new (lower) count.

### Triggers and activation

- `turn_start`: at its owner's turn start, after the monsters' Đầu lượt hooks, for each own
  continuous spell listing it, in zone order (not after game over).
- `turn_end`: at its owner's End phase, after the monsters' Cuối lượt hooks and before the upkeep
  tick, in zone order.
- `per_turn`: the action `activate:zone:<n>` (type `activate`) in the owner's Main 1 / Main 2, no
  decision open, once per turn per zone (mark reset at the owner's turn start, `SideView` zone
  `activated`), gated by an optional `can_activate`. Events `activate` with `zone`, then `effect`.
  It is a chain link like every activation (`RUL-018`): an `opp_effect` trap may answer it.
- A spell's hooks run with no source unit; `ctx.zone` is the source zone.

### Lua API v45 (spell zone hooks)

Allowed in a continuous spell's `on_turn_start` / `on_turn_end` / `on_activate` / its choice hooks:
- `ctx.counter(kind)` (read, own zone), `ctx.add_counter(kind)` (own zone, +1 to its max), and
  `ctx.use_counter(kind)` (−1, returns false when 0; only `on_activate` / `on_choice` / the zone's
  `cost`; owner decision 2026-11-30: a counter spent in `cost` stays spent when the activation is
  negated, like every chain cost).
- `ctx.set_counter(kind, n)` (`on_activate` / `on_choice` of `per_turn` only; 0..max), for "về 1".
- `ctx.damage(n)` and `ctx.heal(n)` as today (now also in these hooks); `damage` n up to 99 when
  called from a spell zone hook (Nỏ Thần can reach 5 + 4 = 9 today; cap 99 keeps it simple).
- `ctx.boost` extended to `on_choice` of a `per_turn` decision (Lò Luyện Đan; `lasts = "turn"`).
- `ctx.add_spell_counter(name, kind)`: +1 counter of `kind` to the owner's own continuous spell
  named `name` (exact English name); only in `on_activate` of a monster `per_turn` (Thần Kim Quy);
  returns false when there is no such spell or it is at the max.
- `ctx.spell_counter(name, kind)` (read-only, any hook): that count, 0 when absent (Thần Kim Quy's
  gate).
- Gates: `can_activate` of a zone reads `counter` and the getters.

### Cards (`data/cards/myt.yaml`)

| no | id | name / name_vi | type | data | effects |
|---|---|---|---|---|---|
| 39 | `divine_crossbow` | Divine Crossbow / Nỏ Thần | continuous spell, epic, Lạc Hồng | no `turns`, `one_per_field`, `counters_start: {bolt: 1}`, `normal`+`foil`+`fullart`, text "Không hết hạn; chỉ 1 Nỏ Thần trên sân của bạn." | `turn_start` "+1 Lẫy (tối đa 5)."; `per_turn` "gây sát thương bằng số Lẫy cho đối thủ, rồi Lẫy về 1." — gate: Lẫy ≥ 1; damage = Lẫy + 2 × (own units named "An Duong Vuong" or "My Chau"); then `set_counter(bolt, 1)` |
| 40 | `golden_turtle` | Golden Turtle / Thần Kim Quy | monster, rare, 2/5, Lạc Hồng, `taunt` | `normal`+`foil` | `per_turn` "+1 Lẫy cho Nỏ Thần của bạn." — gate: `spell_counter("Divine Crossbow", "bolt")` between 1 and 4 (a Nỏ Thần exists and is below 5) |
| 41 | `an_duong_vuong` | An Duong Vuong / An Dương Vương | monster, legendary, 6/6, Hiến tế 2, Lạc Hồng | `normal`+`foil`+`fullart` | `on_field` "Nỏ Thần gây thêm 2 sát thương." (hook returns 0: the bonus is read by Nỏ Thần); `destroyed` "Triệu hồi ĐB Thần Kim Quy từ deck." (`summon_card("deck", "golden_turtle")`, engine placement) |
| 42 | `alchemy_furnace` | Alchemy Furnace / Lò Luyện Đan | continuous spell, epic, Tây Du | `turns: 3`, `normal`+`foil`+`fullart` | `turn_end` "+1 Kim Đan (tối đa 3)."; `per_turn` "dùng 1 Kim Đan: hồi 3 HP hoặc +2 ATK cho 1 quái đến hết lượt." — gate: Kim Đan ≥ 1; `cost(ctx)` spends the Kim Đan (`use_counter("elixir")`); public step `heal` / `atk` (no skip; `atk` only with an own unit), `atk` then a public `slot:<n>` pick over own units (tokens included), `boost(slot, {atk = 2, lasts = "turn"})` |

Art: owner-made, prompts in § Art prompts; no art = the loader logs until it lands.

### UI

- Zone counters as pills on the spell strip (`data-zone-counters`), the same `CounterPills` look;
  the detail lists them.
- The spell strip is a cursor stop with "Kích hoạt" when `activate:zone:<n>` is legal (like
  `activate:env`); dimmed while `activated`.
- Log lines: the zone `counter` event ("<card>: <label> <n>"), the zone activation as the field one.
- Rules text in `docs/HowToPlay.md` + `HowToPlayDialog` (edit both).

### Agent and docs

Prompt (`claude.md.tmpl`): zone counters, `activate:zone:<n>`, the four cards; `TestPromptSpellCounters`.
⚠️ `AGT-016` (another branch) rewrites the prompt in English: whoever merges second rebases the
paragraph. CLAUDE.md (v45 bullet), TECHNICAL_OVERVIEW, card-design register, TODO (`EFX-062` done;
`CRD-010`/`CRD-013` counts; `EFX-069` now waits only on its own trigger), decisions record.

## Builder calls

Nỏ Thần's +2 bonus lives in its own script (An Dương Vương / Mị Châu only print it); Lò Luyện Đan's
step has no skip; `damage` from a spell zone hook capped at 99; one activation per zone per turn.

## Art prompts

Divine Crossbow (`divine_crossbow`), reference `lac_viet_warrior.webp`:

```
Fantasy trading card illustration of "Divine Crossbow", the legendary magic crossbow of the ancient Au Lac kingdom (Vietnam, Co Loa citadel legend). A huge ornate bronze crossbow mounted on a carved wooden stand atop a spiral earthen rampart, its trigger made from a glowing golden turtle claw, bronze fittings engraved with Dong Son sun and heron motifs. A volley of glowing golden bolts launches from it in a fan across the sky, each trailing light. Behind it: the spiral walls of an ancient citadel, rice fields and a misty river at dawn. No person. Mythic, mighty, protective mood. Object centered, filling most of the frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

Golden Turtle (`golden_turtle`), reference `lac_viet_warrior.webp`:

```
Fantasy trading card illustration of "Golden Turtle", the sacred golden turtle spirit of Vietnamese legend who helped build the Co Loa citadel. A giant wise turtle with a shining golden shell carved with ancient patterns, kind ancient eyes and a long white beard, rising from a calm misty river, holding one radiant golden claw out toward the viewer. Water ripples around it, golden light glows on the surface. Behind: a spiral earthen citadel wall, banyan trees and soft morning mist. Serene, protective, ancient mood, not cartoonish. Creature centered, filling most of the frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

An Duong Vuong (`an_duong_vuong`), reference `lac_viet_warrior.webp`:

```
Fantasy trading card illustration of "An Duong Vuong", the king of the ancient Au Lac kingdom (Vietnam, Co Loa citadel legend). A stern, regal middle-aged king with a short black beard, wearing a tall bronze crown with bird-feather crest, layered robes of deep red and bronze with Dong Son geometric patterns, a bronze chest plate with a radiant sun, a jade belt. He stands atop a spiral earthen rampart, one hand resting on a great ornate bronze crossbow beside him that glows with golden light, the other hand raised in command. Behind: the spiral walls of the citadel, soldiers on the ramparts, a misty river and golden sky. Majestic, commanding, ancestral mood, fully clothed, dignified. Character centered, full body, filling most of the frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```

Alchemy Furnace (`alchemy_furnace`), reference `sun_wukong.webp`:

```
Fantasy trading card illustration of "Alchemy Furnace", the eight-trigram elixir furnace of the heavenly sage from the classic Chinese tale Journey to the West. A large ornate bronze cauldron-furnace on three legs, engraved with the eight trigrams and cloud patterns, its lid slightly lifted as golden and violet smoke pours out, three glowing golden elixir pills floating above it in the smoke. Fire glows red-orange beneath it. Background: a celestial palace hall with jade pillars and drifting clouds. No person. Mystical, potent, sacred mood. Object centered, filling most of the frame. Painterly fantasy trading card illustration, match the painting style of the attached image, vertical 3:4 portrait composition, leave some empty space at the bottom. No text, no letters, no border, no card frame, no watermark.
```
