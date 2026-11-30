# First Tây Du wave (CRD-016) — design

Owner approval 2026-11-30 (answers to the proposal, in chat: "duyệt"). Lua API stays v37: no new Lua call.

## Why

`CRD-013` fixed 32 Tây Du cards (`docs/factions/tay_du.md`). This item ships the ones today's engine can build,
plus the faction itself, so the second MYT faction is playable. The art is already on the branch: 22 images and
22 records in `data/cards/art/` (19 cards + 3 tokens).

## Goals

- Faction `tay_du`: label "Tây Du", `LabelEN` **"Journey West"**, theme token `faction.tay_du` in red ochre
  (cà sa, around `#f87171`–`#fb923c`, a `text` and a `textOnDark` value like `faction.lac_hong`).
- 19 cards, MYT numbers 11–29 in the order of the table below, and 3 tokens, in `data/cards/myt.yaml`.
- Every card bilingual (`name_vi`, `text_en`, GLOSSARY EN labels verbatim, `{card:<id>}` for a card named in a text).
- The UI shows an environment's ATK bonus even when the environment has an effect (GAP B below).

## Non-goals

- **White Dragon Horse / Bạch Long Mã:** deferred to `EFX-056` (its Hiện diện names Tang Sanzang, not built).
  The TODO counts "20 … 3 partly" become 19.
- The parts of three cards that need other engine items (they print only the part that works; their text grows
  when the item lands, `TODO.md` `CRD-016`):
  - Taishang Laojun: the summon search for Lò Luyện Đan (`EFX-058`);
  - 72 Transformations: the extra Monkey Clone (`EFX-070`).
- New Lua API, new keywords, new counters.
- Flavour in brackets ("(Cân Đẩu Vân)", "(72 phép biến hoá)"): Bay and Bất tử are flag chips, not text, so it
  cannot print.

## Anti-goals

- A changed line in `internal/cards/testdata/agent_text.golden.json`: the owner approved regenerating it only as
  an insertion (new cards, tokens, faction). Any removed or changed line stops the work.
- A private step that tells the opponent what is in hand or deck (it must open while a slot is free even with
  nothing to pick, only `Bỏ qua` then).
- A spell or trap that can be used for nothing (gates below).

## Approaches

1. **Chosen: data + scripts copied from shipped precedents, one small UI fix.** Every card maps onto a shipped
   card's script (table below). One PR.
2. Reword the two environments so the ATK bonus sits inside the effect body: rejected, it would read as a per-turn
   buff ("Mỗi lượt: +1 ATK …").
3. Split into two PRs (faction + plain cards, then the decision cards): rejected, no engine risk justifies it and
   the art lands once.

## The cards

Ids are fixed by the art on the branch. Rarity, stats and cost as listed. "Text" is the Vietnamese body; the
builder writes `text_en` with GLOSSARY labels. Printings: monsters `normal` + `foil`; spells, traps and
environments `normal` + `foil` + `fullart`; tokens `normal` + `fullart` (MYT token precedent, `myt.yaml`).

| no | id | card | type · rarity · stats · cost | effect (shipped wording) | precedent |
|---|---|---|---|---|---|
| 11 | `sun_wukong` | Sun Wukong / Tôn Ngộ Không | monster · legendary · 7/5 · Hiến tế 2 · `flying` · `undying: 2` | Mỗi lượt: đặt 1 token {card:monkey_clone_token} vào ô trống. | Phoenix Warrior data, Celestial Dragonkin Bay, Stone Golem token, Dragon Matriarch gate |
| 12 | `zhu_bajie` | Zhu Bajie / Trư Bát Giới | monster · epic · 5/6 · Hiến tế 1 | Cuối lượt: nếu không tấn công, hồi 2 HP. | `mai_an_tiem.lua` |
| 13 | `sha_wujing` | Sha Wujing / Sa Tăng | monster · common · 2/5 | Bị phá: rút 1 lá. | `coconut_boy.lua` |
| 14 | `flowing_sand_river` | Flowing Sand River / Lưu Sa Hà | trap · common | Khi bị tấn công: chuyển đòn sang {card:sha_wujing} của bạn. | `knights_challenge.lua` |
| 15 | `jade_emperor` | Jade Emperor / Ngọc Hoàng | monster · legendary · 4/8 · Hiến tế 2 | Khi được Triệu hồi thường: có thể Triệu hồi ĐB {card:erlang_shen} hoặc {card:nezha} từ tay hoặc deck. | `baby_goblin.lua`, `dragon_matriarch.lua` |
| 16 | `erlang_shen` | Erlang Shen / Nhị Lang Thần | monster · epic · 6/4 · Hiến tế 1 | Khi được Triệu hồi thường: đặt 1 token {card:celestial_hound_token}. Khi tấn công: quái bị tấn công −3 DEF. | Stone Golem token, `cavalier.lua` |
| 17 | `nezha` | Nezha / Na Tra | monster · rare · 4/2 · `flying` | Mỗi lượt: trả 2 HP, đánh thêm 1 lần. | `dark_knight.lua` (incl. its `cost` hook) |
| 18 | `taishang_laojun` | Taishang Laojun / Thái Thượng Lão Quân | monster · rare · 1/4 | Mỗi lượt: hiến tế 1 quái khác của bạn, rút 2 lá. | `goblin_elder.lua` without the faction filter (`treant.lua`: any own unit, tokens count) |
| 19 | `guanyin` | Guanyin / Quan Âm Bồ Tát | monster · epic · 2/6 · Hiến tế 1 | Mỗi lượt: Triệu hồi ĐB 1 quái Phe Tây Du từ mộ của bạn. | `dragon_tomb.lua` as a Mỗi lượt |
| 20 | `heavenly_soldier` | Heavenly Soldier / Thiên Binh | monster · common · 4/2 · Hiện diện (Phe Tây Du) | — (no effect) | `lac_viet_warrior` |
| 21 | `five_elements_mountain` | Five Elements Mountain / Ngũ Hành Sơn | instant · rare | Trói 1 quái đối thủ: không tấn công được đến hết lượt sau. | `binding_roots.lua` (same script) |
| 22 | `peach_of_immortality` | Peach of Immortality / Bàn Đào | instant · rare | Hồi 4 HP. Nếu {card:sun_wukong} có trên sân của bạn: rút 2 lá. | `forest_rain.lua`, `hung_kings_offering.lua` (`own_field()` in `on_cast`) |
| 23 | `heavenly_palace` | Heavenly Palace / Thiên Đình | environment · epic · `environment: {atk: 1, faction: tay_du}` | Mỗi lượt: đặt 1 token {card:heavenly_guard_token} vào ô trống. | Ancient Forest data, Goblin Village env `per_turn` |
| 24 | `heavens_net` | Heaven's Net / Thiên La Địa Võng | trap · rare | Khi bị tấn công: nếu đối thủ đánh thẳng vào bạn, huỷ đòn. Nếu quái tấn công có Bay, phá huỷ nó. | `vine_trap.lua` + v38 `{cancel = true, destroy = "attacker"}` (amended 2026-11-30: `EFX-064` merged, owner decision Q5 ships it with the faction) |
| 25 | `seventy_two_transformations` | 72 Transformations / 72 Phép Thần Thông | trap · rare | Khi bị tấn công: nếu quái bị tấn công thuộc Phe Tây Du, huỷ đòn. | `vine_trap.lua`, `ancient_oath.lua` gate |
| 26 | `red_boy` | Red Boy / Hồng Hài Nhi | monster · rare · 4/1 | Tiêu diệt: gây 2 sát thương cho đối thủ. | `fire_dragonkin.lua` |
| 27 | `white_bone_demon` | White Bone Demon / Bạch Cốt Tinh | monster · common · 2/2 | Bị phá: có thể Triệu hồi ĐB 1 {card:white_bone_demon} từ deck. | `wolf_pup.lua` |
| 28 | `minor_demon` | Minor Demon / Tiểu Yêu | monster · common · 2/1 | Xuống mộ: rút 1 lá. | `goblin_scout.lua` |
| 29 | `flower_fruit_mountain` | Flower-Fruit Mountain / Hoa Quả Sơn | environment · rare · `environment: {atk: 1, faction: tay_du}` | Mỗi lượt: hồi 2 HP. | Ancient Forest data, `forest_cleric.lua` |

The wording column is the builder's starting point, written from the `tay_du.md` sentences; the exact Vietnamese
may change to pass the loader (a body never starts with a keyword label plus ":", at most 200 runes) as long as
the meaning stays. The whole set goes to the owner in the PR.

Tokens (no `no`, no faction, id ends `_token`): `monkey_clone_token` Monkey Clone / Khỉ Phân Thân 2/1;
`celestial_hound_token` Celestial Hound / Hao Thiên Khuyển 2/1; `heavenly_guard_token` Heavenly Guard /
Thiên Binh Thủ Vệ 1/2. Each declared under the card that places it (`tokens:`), as the shipped placers do.

## Rulings (owner-approved 2026-11-30)

1. **Environment ATK line (GAP B).** Today `rulesLines` and `RulesText` skip an environment's `text` once it has an
   effect body (`ui/src/utils/rulesLines.ts:117`, `ui/src/components/card/RulesText.tsx:66`), so "+1 ATK cho
   quái Phe Tây Du" would vanish on Heavenly Palace and Flower-Fruit Mountain. Fix: an `envBonusLine(card,
   factions)` beside `equipLimitLine`, drawn when `card.environment?.atk` and an effect body exist, in both places,
   localized like the rest; a vitest case and a `Card/RulesText` story. A passive environment is unchanged.
2. **Flowing Sand River** opens on a direct attack too (it becomes a battle with Sa Tăng, Knight's Challenge
   precedent). `can_trigger` needs an own unit with id `sha_wujing` in a slot other than the attacked one
   (`ctx.event.target` may be nil), so the window never opens for nothing. One Sa Tăng: the attack moves at once;
   several: the engine's public `slot:<n>` pick. ⚠️ `tay_du.md` says Heaven's Net is "the only trap on a direct
   attack"; this ruling makes Flowing Sand River answer direct attacks as well (it moves them, it does not cancel
   them). Recorded so the owner sees the overlap in the PR.
3. **Peach of Immortality** `can_cast`: HP below the maximum **or** Sun Wukong on the own field. With Wukong at
   full HP it heals 0 and still draws 2.
4. **Jade Emperor** places Erlang Shen or Nezha by Triệu hồi ĐB, so Erlang Shen's Khi được Triệu hồi thường
   (the hound) does not fire from it. Accepted, no exception. The step is private (`has_card`, options per zone
   and card that holds one, plus `skip`), opened while a slot is free.
5. **Guanyin**: public pick, one option per distinct graveyard id (`grave_cards{faction = "tay_du"}`, entries
   with `no_special_summon` dropped), **no skip**; `can_activate` needs a free slot and such a monster, so the
   activation is never wasted. Then `summon_card("grave", id)` and the engine's slot and stance steps.
6. **No limits**: no Tây Du card goes into `data/limits.yaml` (owner 2026-11-30, "ko giới hạn"; Saint Giong
   precedent), Sun Wukong and the Taishang Laojun + Monkey Clone draw loop included.
7. **Golden**: regenerate `agent_text.golden.json` with `UPDATE_GOLDEN=1`; the diff must be insertions only
   (cards, tokens, faction). Approved in advance on that condition.

## Builder's calls (stated, correctable)

- **Gates** follow the "never for nothing" rule: Sun Wukong, Heavenly Palace need a free slot
  (`#own_field() < max_field()`); Flower-Fruit Mountain HP below max; Taishang Laojun another own unit; Nezha
  HP > 2 (Dark Knight). Erlang Shen's and Jade Emperor's placement drops silently with no free slot.
- **Zhu Bajie** "không tấn công" = `not ctx.attacked`; a cancelled attack counts as made (owner option A,
  `EFX-034`).
- **Heaven's Net** `can_trigger` = `ctx.event.target == nil` (a Bay direct attack opens it too); `on_trigger`
  `{cancel = true}`, no stance change.
- **72 Transformations** `can_trigger` = target exists and `target.faction == "tay_du"` (tokens have faction `""`,
  so never protected); `on_trigger` `{cancel = true}`.
- **White Bone Demon**: Wolf Pup's private `summon` / `skip` step, opened while a slot is free even with no copy
  left in the deck.
- **Heavenly Palace token** is the first environment `per_turn` that places a token (`hookActivate`, slot -1,
  allowed by `placeHookOK`): pinned by an engine/effects test. Its printing follows the environment's printing.
- **Mask words** (`genericNameWords`): nothing added. No Tây Du name shares a faction word.
- **Agent prompt**: per-card lines in `claude.md.tmpl` only where a card brings a decision the agent must
  answer (Jade Emperor's private step, Flowing Sand River's redirect pick, Guanyin's pick), with one
  `TestPromptTayDu`; the faction list comes from `engine.Factions` (`TestPromptFactions` updated).
- **HowToPlay**: no new mechanic, so no new section; Bay's text that names Celestial Dragonkin as the only Bay
  card is updated where it appears (`CLAUDE.md`, rules docs).

## What changes

- `internal/engine/types.go` `Factions`; `data/cards/GLOSSARY.md` faction row; `ui/src/theme` token; the faction
  pins (`TestLiveFactions`, `internal/server/factions_test.go`, `ui/src/fixtures/factions.ts`,
  `CardsPage.stories.tsx`, `TestPromptFactions`).
- `data/cards/myt.yaml` (19 cards + 3 tokens) and 17 new scripts in `data/cards/effects/` (Heavenly Soldier has
  none; Five Elements Mountain is a copy of `binding_roots.lua` under its own name).
- Card pins: `TestShippedDataLoads` 73 → 92; `TestShippedCardPrices` (`sacrificeOne` += zhu_bajie, erlang_shen,
  guanyin; `sacrificeTwo` += sun_wukong, jade_emperor; `priced` += heavenly_soldier); `TestShippedUndyingRecall`
  += sun_wukong 2; `TestFactionLoaded` += all 19; a new `internal/cards/tay_du_test.go` like
  `lac_hong_test.go` (no, stats, rarity, kind, faction, tokens, printings).
- Effects tests per card through the real scripts (`internal/effects/tay_du_test.go`, text-matches-data plus
  behaviour), MCP no-leak tests for the two private steps (Jade Emperor, White Bone Demon).
- GAP B UI fix + vitest + story.
- Golden regenerated (insertions only).
- Docs: `make faction-docs` (fills `docs/factions/tay_du.md`'s generated block; prune the shipped rows from the
  planned table, keep the partial cards' remaining parts), `docs/factions/README.md` index row,
  `docs/card-design.md` register rows planned → shipped, `CLAUDE.md` (faction list, Bay line, MYT count),
  `TODO.md` (close `CRD-016`, note Bạch Long Mã under `EFX-056`, update `CRD-013` counts), `docs/decisions.md`
  record, the 22 art record headers (MYT numbers filled in).

## Done when

- `go test ./cmd/... ./internal/... -race`, `make test-web`, `make build-storybook` pass; `TestFactionDocsUpToDate`
  passes.
- The golden diff has no `-` line.
- Every new card loads, shows its art on each printing, and its script behaves as its text says in a test.
- No smoke test starts a match (it spends the owner's `claude` quota).
