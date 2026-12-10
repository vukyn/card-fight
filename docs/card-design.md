# Designing cards

How to design new cards for card-fight: a faction, a wave, or one card. It records the method the owner
approved while fixing the MYT factions (Lạc Hồng `CRD-010`, Tây Du `CRD-013`, Cổ Tích `CRD-011`, 2026-11-29/30),
the mistakes caught on the way, and a **register of every mechanic in use**, so a new card can be checked for
repeats before it is proposed.

The card rules themselves live in `docs/mechanics.md` (keywords and mechanics), `docs/lua-api.md` (the Lua API), `CLAUDE.md` (engine invariants) and `docs/HowToPlay.md`.
This file does not repeat them; it says how to use them when designing.

## The process

1. **Read first.** The faction's TODO entry (its theme and any owner decisions), the register below, and the
   open engine items in `TODO.md` (`EFX-*`, `RUL-*`), so a proposal reuses a filed capability instead of filing
   a second one.
2. **Propose the whole list in one message**, as tables grouped by play style (format below), with the
   rarity and type counts and the number buildable today. Ask the owner to approve or change.
3. **Iterate on the owner's answers.** Expect rounds: names, balance, repeats, scope. Each round, answer every
   point, show only what changed, and re-count.
4. **Write it to `TODO.md`** once approved, in one commit:
   - the faction's planned card list in `docs/factions/<faction id>.md`, outside the generated `<!-- cards:begin -->` block (when cards ship, run `make faction-docs` and delete their rows from the planned list): every card with type, rarity, ATK/DEF, cost,
     effect and what it needs, the counts, and the owner's decisions with their reasons; the faction entry
     (`CRD-0xx`) in `TODO.md` keeps only its status and points at that file;
   - a **wave item** for the cards today's engine can build (`CRD-0yy`), listing them, including the ones that
     ship with part of their effect;
   - one **engine item** per missing capability (`EFX-*` / `RUL-*`), naming the cards that wait on it; when a card
     reuses an existing item, add its name to that item's row;
   - update the register in this file in the same commit.
5. **Build the wave** (spec, plan, TDD as usual), then the art: one prompt per card, the owner generates the
   image, the art record goes in `data/cards/art/<id>.md` (`data/cards/art/README.md`).

### Proposal table

One table per play style, a one-line description of the style in its heading:

```
**1. Thầy trò thỉnh kinh** (Đường Tăng draws the attacks, the disciples each have a role)
| lá | loại · độ hiếm · ATK/DEF · cost | hiệu ứng | cần |
|---|---|---|---|
| Sun Wukong / Tôn Ngộ Không | quái · legendary · 7/5 · Hiến tế 2 | Bay (Cân Đẩu Vân). Bất tử (2). Mỗi lượt: ... | ✓ |
| Tang Sanzang / Đường Tăng | quái · rare · 0/4 | Khiêu khích. Trên sân: +2 ATK cho Sun Wukong, Zhu Bajie, Sha Wujing | shipped (`EFX-056`, MYT 57) |
```

- **Name:** English `name` (ASCII) / Vietnamese `name_vi` (every word capitalised, at most 30 characters).
- **Effect:** the Vietnamese card text, keywords spelled exactly as the engine labels them (Bị phá, Xuống mộ,
  Mỗi lượt, Khi tấn công, Tiêu diệt, Trên sân, Triệu hồi ĐB, Triệu hồi thường, Khiêu khích, Bất tử, Bay, Thu hồi...).
  A short story hint in the text is welcome ("Quạt Ba Tiêu", "Cân Đẩu Vân").
- **Needs:** ✓ (today's Lua API builds it), an engine item code, or "mới" with what is missing.
  A card buildable only in part says which part (`✓ (the cancel), EFX-070 (the token)`).
- **After the tables:** counts by rarity (legendary / epic / rare / common), monsters vs spells and traps
  (traps and environments counted), the tokens, and the list of ✓ cards.

Shipped cards suspected of being weak, dead or stuck in hand are tracked in `docs/card-watchlist.md` (evidence from
the agent's lessons and play) until they earn a `TODO.md` item.

## Design principles

- **Story first, engine second.** Write the effect the legend asks for. If the engine cannot do it, keep the
  effect and file the capability as its own item; do not shrink the card to fit the engine. A card may ship
  with the part the engine can do and grow later (its printed text says only what it does).
- **One role per card.** Every card answers "what does this one do that no other card does?" Two cards with the
  same mechanic and a different number are one card twice.
- **Play styles.** A faction has two to four styles, each a deck on its own (Lạc Hồng four, Tây Du three,
  Cổ Tích two by owner decision). Fewer, sharper styles beat many thin ones.
- **Cards that lean on each other.** Prefer synergy by name or faction inside a style (Lọ Lem calls Hoàng Tử,
  Hoàng Tử wakes Người Đẹp; Đường Tăng's Khiêu khích pulls an attack, Lưu Sa Hà moves it onto Sa Tăng).
- **Rarity.** About 3-4 legendaries per faction, a skew is fine; commons are the plain bodies and the
  enablers. Owner: more cards per faction are fine, MYT may grow past 55.
- **Faction text.** A faction-limited card says so in the text ("Phe Tây Du", "quái Phe Cổ Tích của bạn").

## Checklist before proposing

Each rule comes from a mistake caught in review (see the log below).

- [ ] **No repeated mechanic.** Look the card up in the register. A trap, environment or equip that does what
      another already does is replaced or given a twist that changes how it plays, not only its number.
- [ ] **No dead card.** A conditional card needs a base effect that works in every match; the condition only
      adds to it (Thiên La Địa Võng cancels every direct attack, and destroys only a Bay attacker).
- [ ] **No card that makes another useless.** Check pairs inside the faction (Sa Tăng with Khiêu khích made
      Lưu Sa Hà, which redirects onto him, pointless).
- [ ] **Free summons are bounded.** A Triệu hồi ĐB ignores every cost (Hiến tế, HP, Hiện diện). A card that
      special-summons "any" card can cheat out the faction's most expensive one; name the targets or exclude
      the costly ones (Bà Tiên Đỡ Đầu summons only the three princesses).
- [ ] **Counters have a cap** (Kim Đan at most 3; unit counters are capped at `engine.MaxCounters`).
- [ ] **No ATK or DEF below 0.** Every reduction floors at 0; a negative grant says so in its engine item.
- [ ] **Environments differ in kind**, not "+1 ATK plus a perk" each (token maker, defensive wall, card draw
      for HP...). An environment never costs its owner more than it gives without a choice.
- [ ] **Words match the engine.** Use the keyword the engine defines ("Thu hồi", not "hút"; "Triệu hồi ĐB", not
      "gọi ra"). A word that is not yet an in-text keyword is fine if its engine item makes it one.
- [ ] **Hidden information.** An effect that reads a hand or a deck is a private step; one that shows a hidden
      card to the opponent is its own engine item (`EFX-063`), never a side effect.
- [ ] **Every `choice_options` entry has a `label_en`** (the agent reads English only, `AGT-016`; a missing one is a script error). Build it from the English card name: `label = name .. " (ô 1)"`, `label_en = name .. " (slot 1)"`.
- [ ] **Never cast for nothing.** A spell or activation gets a gate (`can_cast` / `can_activate`) so it is not
      listed when it would do nothing.
- [ ] **A legendary always has a `fullart` printing** (same image as `normal`, after `foil`).
- [ ] **A line by which its activator draws or searches carries `draws: true`** (`EFX-086`), so Bottomless Well
      can answer it; a line that only makes the opponent draw does not, and its card goes in `drawsLabelExceptions`
      with the reason. `TestShippedDrawsLabelsMatchScripts` fails per card when the script and the labels disagree.

## Register of mechanics

Shipped cards (BAS, MYT) and cards fixed in `docs/factions/` but not built yet (marked *planned*, with the faction
item). Update it whenever a list is fixed or a card ships. Check new traps, environments and equips against it
first: those are where repeats were found.

### Traps

| mechanic | card | faction | status |
| --- | --- | --- | --- |
| −ATK, fixed, on a condition | Ancient Oath (−3 when the target is Phe Rồng) | Rồng | shipped |
| −ATK scaling with your faction's monsters | Magic Mirror / Gương Thần | Cổ Tích | shipped (`CRD-017`, MYT 90) |
| target +DEF in the battle, cancel when a named card is the target | Rising Mountain / Núi Dâng | Lạc Hồng | shipped (`EFX-059`) |
| redirect to a faction monster | Knight's Challenge | Hiệp sĩ | shipped |
| redirect to a named monster (also on a direct attack) | Flowing Sand River / Lưu Sa Hà (to Sa Tăng) | Tây Du | shipped (`CRD-016`) |
| summon, then redirect onto it | Brick Wall / Bức Tường Gạch | Cổ Tích | shipped (`EFX-070`) |
| cancel + attacker to Phòng thủ | Vine Trap | Rừng | shipped |
| cancel + lock the attacker through its owner's next turn | Spider Web / Tơ Nhện | Tây Du | shipped (`EFX-070`) |
| cancel for a faction target (+ a token on a named target) | 72 Transformations / 72 Phép Thần Thông | Tây Du | cancel shipped (`CRD-016`), the Monkey Clone token on a Sun Wukong target shipped (`EFX-070`) |
| cancel a direct attack (+ destroy a Bay attacker) | Heaven's Net / Thiên La Địa Võng | Tây Du | shipped (`CRD-016`) |
| destroy the attacker while a named card is on your field | Poisoned Apple / Táo Độc (Evil Queen) | Cổ Tích | shipped (`CRD-017`, MYT 89) |
| Thu hồi the attacker to its owner's deck (`attacker = "deck"`, + `draw = 1` with a named card on your field) | Purple-Gold Gourd / Bình Hồ Lô | Tây Du | shipped (`EFX-073`; the draw clause matches Golden & Silver Horn Kings since `EFX-058`) |
| when your monster dies in battle, destroy its killer (trap on an own battle destroy, window before Bị phá) | Promise / Lời Hẹn Ước | Lạc Hồng | shipped (`EFX-064`) |
| a trap destroys a monster by effect (`destroy = "killer"` / `"attacker"`; Arcane Ward keeps it) | Promise (killer); Poisoned Apple and Heaven's Net (attacker) | Lạc Hồng; Cổ Tích; Tây Du | shipped (`EFX-064`; Heaven's Net `CRD-016`), Poisoned Apple planned |
| one trap answering an attack and any opponent chain link (`attacked` + `opp_effect`, one script) | Guardian Veil, Warding Charm | — | shipped (`EFX-055`) |
| turn ward: your monsters cannot be destroyed this turn (battle and effects; the attack still happens; Hiến tế, Tự huỷ, Thu hồi still remove) | Guardian Veil / Màn Chắn Thiêng | — | shipped (`EFX-055`) |
| negate any link (monster, spell or trap), then the opponent draws 1 (`opp_draw`, resolves with the negate) | Nullify / Hư Không Hoá | — | shipped (`EFX-055`, limit 2) |
| answer an opponent's effect by which they draw or search (`opp_draw_effect`, only links whose line carries `draws: true`) and mill the activator before it resolves (`opp_mill`) | Bottomless Well / Giếng Không Đáy | — | shipped (`EFX-086`, MYT 116) |
| turn ward: you take no damage this turn (battle and effects; HP costs are not damage) | Warding Charm / Bùa Hộ Thân | — | shipped (`EFX-055`) |
| summon trap: destroy or return to hand | Goblin Trap | Goblin | shipped |
| summon trap: put to sleep (Phòng thủ + lock through its owner's next turn) | Cursed Spindle / Con Thoi Nguyền Rủa | Cổ Tích | shipped (`EFX-070`) |
| summon trap: reveal the opponent's face-down cards (`reveal_sets`; they still fire) | Fiery Golden Eyes / Hoả Nhãn Kim Tinh | Tây Du | shipped (`EFX-063`) |
| summon trap on the opponent's third summon of a turn: destroy every monster they summoned that turn | Falling Stars / Mưa Sao Băng | — | shipped (`EFX-078`, `EFX-079`, MYT 115; trigger `opp_third_summon`, result `destroy_summoned`) |
| Khi quái của bạn bị phá trong chiến đấu: 3 damage to the opponent | Backfire / Phản Hoả | — | shipped (`EFX-091`, MYT 111) |

### Environments

| mechanic | card | faction | status |
| --- | --- | --- | --- |
| your faction +1 ATK / +2 DEF (`own_only`), and each heal of yours 1 more (`heal_bonus`) | Ancient Forest | Rừng | shipped (`CRD-033`; was +1 ATK to the faction on both fields) |
| +1 ATK to a faction, a monster weighs 2 as a sacrifice | Dragon Sanctuary | Rồng | shipped |
| Mỗi lượt: summon from hand, or sacrifice to destroy a spell | Goblin Village | Goblin | shipped |
| +1 ATK, Mỗi lượt: raise or lower the water level (a public pick of the legal moves) | Van Lang / Văn Lang | Lạc Hồng | shipped (`RUL-020`) |
| Đầu lượt: raise the water level 1; never recalled by it (`water_immune`) | Thuy Tinh / Thủy Tinh | Lạc Hồng | shipped (`RUL-020`) |
| Khiêu khích, Mỗi lượt: lower the water level 1, Trên sân: +1 DEF per level (`self_def`) | Son Tinh / Sơn Tinh | Lạc Hồng | shipped (`RUL-020`) |
| instant: raise the water level 2; the rise recalls every monster with DEF below the level | Tsunami / Sóng Thần | Lạc Hồng | shipped (`RUL-020`) |
| Khi được Triệu hồi thường: raise or lower the water level 1 | Lac Hau / Lạc Hầu | Lạc Hồng | shipped (`RUL-020`) |
| +1 DEF (environment `def`), Mỗi lượt: shuffle a Lạc Hồng graveyard monster into the deck (a public pick, no skip; `ctx.grave_to_deck`), then heal 2 | Hung Temple / Đền Hùng | Lạc Hồng | shipped (`EFX-066`) |
| +1 ATK, Mỗi lượt: a token | Heavenly Palace / Thiên Đình | Tây Du | shipped (`CRD-016`) |
| +1 ATK, Mỗi lượt: heal 2 | Flower-Fruit Mountain / Hoa Quả Sơn | Tây Du | shipped (`CRD-016`) |
| +1 ATK, the opponent's turn start (`opp_turn_start`): 1 damage to them | Flaming Mountains / Hoả Diệm Sơn | Tây Du | shipped (`EFX-071`) |
| Mỗi lượt: a token, no aura (an environment may have no `environment:` block when it has effects) | Dark Forest / Khu Rừng Tối | Cổ Tích | shipped `CRD-011` (MYT 80) |
| your Phòng thủ monsters +2 DEF (`environment: {stance: defense, own_only: true}`) | Enchanted Castle / Lâu Đài Phép | Cổ Tích | shipped `CRD-011` (MYT 91) |
| no aura: the side with more monsters cannot attack; destroys itself at a turn end with equal counts | Barren Waste / Đồng Hoang | — | shipped (`EFX-083`, MYT 118) |

⚠️ The three Tây Du environments share one shape (approved before the "differ in kind" rule). A new faction
should not copy it.

### Equips and continuous spells

| mechanic | card | faction | status |
| --- | --- | --- | --- |
| +ATK | Iron Sword | — | shipped |
| +2 ATK per other own monster of its faction, max +4 (`equip.per_ally`) | Goblin Axe | Goblin | shipped (`CRD-031`; was a Goblin-only Iron Sword) |
| grants Khiêu khích | Knight's Shield | Hiệp sĩ | shipped |
| grants Bất tử | Dragon Scale Armor; Glass Slipper / Giày Thuỷ Tinh (+3 ATK on Lọ Lem) | Rồng; Cổ Tích | shipped; shipped (`CRD-017`, MYT 88) |
| immune to effect destroys | Arcane Ward | — | shipped |
| heal when the monster dies | Seed of Life | Rừng | shipped |
| +ATK, more on a named monster | Ruyi Jingu Bang / Như Ý Kim Cô Bổng | Tây Du | shipped (`EFX-056`, MYT 60) |
| on an opponent's monster: −ATK (floored at 0), lock while a named card stands on the caster's field (equip `target: opponent`, `lock_attack_while`, zone `equip_opp`) | Golden Headband / Vòng Kim Cô | Tây Du | shipped (`EFX-068`, MYT 68) |
| +2/+2, special-summons a named card on attach (`equip_attached`, `ctx.equipped()`; private hand / deck / skip step, then placement; `offering` tag) | Nine-Tusk Elephant / Voi Chín Ngà, Nine-Spur Rooster / Gà Chín Cựa, Nine-Mane Horse / Ngựa Chín Hồng Mao | Lạc Hồng | shipped (`EFX-061`, MYT 29-31) |
| the equipped unit is never recalled by the Mực nước (equip `water_immune`) | Nine-Tusk Elephant / Voi Chín Ngà | Lạc Hồng | shipped (`CRD-022`) |
| immune to effect destroys + Tiêu diệt on the equip: draw 1 when the equipped monster slays | Nine-Spur Rooster / Gà Chín Cựa | Lạc Hồng | shipped (`CRD-022`; the immunity repeats Arcane Ward's, owner's choice) |
| on attach, the equipped monster may attack 1 more time this turn | Nine-Mane Horse / Ngựa Chín Hồng Mao | Lạc Hồng | shipped (`CRD-022`) |
| +ATK and Bay (equip `flying: true`, `flying_granted`), no faction limit | Iron Horse / Ngựa Sắt | Lạc Hồng | shipped (`EFX-061`, MYT 32) |
| continuous: the opponent cannot attack, HP upkeep | Forest Labyrinth | Rừng | shipped |
| continuous: the first opponent Special Summon of each of their turns draws you 1 (`opp_special_summon` trigger) | Lookout Tower / Chòi Canh | — | shipped (`EFX-082`, MYT 107) |
| continuous, 3 turns: negate every monster's effects and keywords, both fields (card data `negate_monsters`), 4 HP to cast (`cast_hp`) | Silencing Seal / Ấn Phong Ấn | — | shipped (`EFX-080`, MYT 103) |
| continuous, 5 turns: +1 to each effect damage the opponent takes, its own damage event, copies stack (card data `opp_effect_damage_bonus`, no script; battle damage and HP costs excluded) | Nightmare Room / Phòng Ác Mộng | — | shipped (`EFX-089`, MYT 113) |
| continuous, 5 turns: the opponent's heals become damage (what the heal would gain; card data `opp_heal_to_damage`, no script) | Bitter Fruit / Trái Đắng | — | shipped (`EFX-090`, MYT 101) |
| continuous, 5 turns: one monster per faction per side (purge on landing) / one faction per side | Law of One / Luật Độc Tôn, Single Banner / Cờ Đơn Phe | — | shipped (`EFX-085`, BAS 73, 74; card data `faction_limit`, purge like a sacrifice; art) |
| continuous, scripted, zone counters (Bolt max 5): +1 at turn start, Mỗi lượt deals damage equal to them then resets to 1, enters with 1, one per field, never expires | Divine Crossbow / Nỏ Thần | Lạc Hồng | shipped (`EFX-062`, MYT 13) |
| a monster that adds a counter to a named spell (Mỗi lượt +1 Bolt); a monster that boosts that spell's damage (+2) and summons the first when destroyed | Golden Turtle / Thần Kim Quy; An Duong Vuong / An Dương Vương | Lạc Hồng | shipped (`EFX-062`, MYT 14-15) |
| continuous, scripted, Elixir (max 3): +1 at the End, Mỗi lượt spends 1 (in cost) for 3 HP or +2 ATK this turn, lasts 3 turns | Alchemy Furnace / Lò Luyện Đan | Tây Du | shipped (`EFX-062`, MYT 64) |
| continuous, scripted, a journey counter: +1 Nạn (Tribulation, max 9) at its owner's Đầu lượt (`turn_start`) and per own Tây Du monster destroyed (`ally_destroyed`); draw 1 at 3 and at 6, draw 2 at 9 and retire to the graveyard (`ctx.retire`, no destroy event; at Đầu lượt since `EFX-094`); never expires | Eighty-One Tribulations / 81 Kiếp Nạn | Tây Du | shipped (`EFX-069`, MYT 69; reworked `CRD-039`: was 9 deaths only, draw 3 at the end, dead in play) |
| continuous, 3 turns: when your faction monster is destroyed, it goes from the graveyard to your hand (`on_ally_destroyed`, `ctx.grave_to_hand`) | Book of Life and Death / Sổ Sinh Tử | Tây Du | shipped (`EFX-092`, MYT 70) |

### Instant spells

| mechanic | cards |
| --- | --- |
| draw / discard-and-draw | Lucky Rummage; Hung King's Offering; Square Rice Cake (+heal); draw 1 for a price: the opponent draws 1 (Shared Fortune), pay 3 HP for 1 or 5 HP for 2, the player picks (Blood Price) (shipped `CRD-029`); the opponent heals 2 (Borrowed Luck, shipped `EFX-075`) |
| heal | Forest Rain; Peach of Immortality / Bàn Đào |
| destroy a spell or trap | Gust; every opponent spell or trap for 4 HP: Typhoon (shipped `CRD-029`) |
| effect damage | Fireball (3, BAS 72); Volcanic Burst (pay 2 HP: 5, MYT 98) (shipped `EFX-088`) |
| destroy every monster | Cataclysm |
| the opponent Thu hồi về deck monsters until both fields match (only while behind) | Scales of Fate / Cán Cân Định Mệnh (MYT 112, shipped `EFX-081`: a step the opponent decides) |
| negate the opponent's monsters' effects and keywords this turn, arrivals included; they take no battle damage this turn | Royal Edict / Chiếu Chỉ (shipped `EFX-080`, MYT 102, `ctx.negate_opponent_monsters`) |
| lock one opponent monster | Binding Roots; Five Elements Mountain / Ngũ Hành Sơn |
| extra attack | Declaration of War |
| counters on a named unit | Dragon Heart, Knighting Ceremony |
| revive from the graveyard | Dragon Tomb (faction, HP); Blood Resurrection (any, HP, no battle) |
| revive a named pair: one of two, both while a third named card stands | Out of the Wolf's Belly / Thoát Khỏi Bụng Sói (Cổ Tích, MYT 92, shipped `CRD-037`) |
| graveyard → hand (`ctx.grave_to_hand`): up to 2 of a faction; a named spell, else a faction monster | Scavenge / Hôi Của (Goblin), Turtle Claw / Móng Thần Kim Quy (Lạc Hồng) (shipped `EFX-092`, BAS 24, MYT 37) |
| shuffle 3 graveyard monsters into the deck, then draw 2 (needs 3 there) | Gleaning / Mót Lúa (shipped `EFX-092`, BAS 75) |
| send two named monsters from the hand or field to the graveyard and pay 5 HP: Special Summon a "Chỉ Triệu hồi thường" monster from the hand or deck (`special_by_tag`), no Battle phase | Oath of Two Blades / Lời Thề Song Kiếm (Hiệp sĩ, shipped `EFX-093`, BAS 51) |
| summon from the deck | Goblin Rally (empty field only) |
| timed buff: +ATK this turn (more with no equip) | Golden Bamboo / Tre Đằng Ngà (`EFX-059`) |
| DEF buff until the end of the opponent's turn, with a stance change by effect (one choice per unit) | Fifty Up, Fifty Down / 50 Lên Non, 50 Xuống Biển (`EFX-059`) |
| merge two own monsters into one slot, ATK and DEF added (Khắc nhập: the second card is material, its effects off; both leave together) | Hundred-Knot Bamboo / Cây Tre Trăm Đốt (`RUL-022`, MYT 23) |
| summon onto the opponent's field under their control (`summon_to: opponent`); the owner steals a random hand card at their turn start (`take_random_opp_hand`); every leave goes to the owner's zones and the owner draws (`leave`, "Rời sân") | Trong Thuy / Trọng Thủy (`RUL-021`, MYT 27) |
| Special Summon from the hand onto the opponent's field by sacrificing N of their monsters (`summon_opp`; no summon used, no summon trap, their Xuống mộ fire); never Normal Summoned (`special_only`) | River Serpent / Thuồng Luồng (MYT 97), Molten Giant / Khổng Lồ Dung Nham (BAS 71) (`RUL-031`) |
| one monster of a tag per field, a foreign one counting for its controller (`tag_limit`); a free Special Summon to your own field while the opponent holds the tag (`summon_free`) | River Serpent / Thuồng Luồng (MYT 97, Cự Thú, `EFX-076`) |
| from the hand, Special Summon it beside each own summon of a faction (`follow_summon`, Xuống theo quân; asked only while you hold it, an owner-approved leak; no per-turn limit) | Heavenly Soldier / Thiên Binh (MYT 47, Tây Du, `CRD-040`) |
| an effect at the start of the controller's turn, burning the controller (`controller_turn_start`, `ctx.lose_hp`) | Molten Giant / Khổng Lồ Dung Nham (BAS 71, `EFX-077`) |
| deck search / mill / look | Wayfinding (environment), Grave Calling (mill), Fortune Reading (top 3, public) |
| mill the opponent / force the opponent to draw (deck-out, `RUL-032`) | Heaven's Bounty (opponent draws 3, shipped `CRD-029`), Clean Slate (both discard the hand and redraw, max 5, shipped `EFX-087`); Bookworm (summoned, 3), Hungry Ghost (Mỗi lượt, 2), Whirlpool (continuous, 2 per opponent turn) (shipped `EFX-084`, `ctx.mill_opp`); Bottomless Well (trap, mills 3 when the opponent activates a draw or search, shipped `EFX-086`, MYT 116) |
| deck search from a monster (Bị phá / Xuống mộ / Khi được Triệu hồi thường / Mỗi lượt; any card kind; a private step that always opens, card + skip; `EFX-058`) | Kinh Duong Vuong, Cao Lo, Golden & Silver Horn Kings, Hung King XVIII, Taishang Laojun; Heavenly Soldier (Xuống mộ: Tang Sanzang, `CRD-040`) |
| card tags (`tags`, `engine.Tags`; a group searched by `deck_cards{ tag }`; `EFX-058`) | Lễ vật: Hung King's Offering, Square Rice Cake |

### Monster patterns

Common and fine to reuse with a different twist; listed so a faction does not lean on one alone.

- **Bị phá → summon the next one** (chains): Slime, Wolf Pup, Dragon Egg, Knight's Page, Elite Swordsman, White Bone Demon;
  Little Red Riding Hood → Huntsman, the three pigs (straw → wood → brick; Brick shipped with `EFX-070`), shipped `CRD-011` (Straw House Pig MYT 78, Wood House Pig MYT 79; Brick House Pig MYT 71).
- **Bị phá / Xuống mộ → draw or heal or damage:** Goblin Scout, Thornbush, Coconut Boy, Sha Wujing / Sa Tăng, Minor Demon; Grandmother (shipped `CRD-011`, MYT 77).
- **Back from the graveyard (`CRD-034`; the Hatchery Keeper and Acorn Keeper shipped, `EFX-092`; the Goblin Shaman and Knight Chaplain shipped, `CRD-037`):** Khi được Triệu hồi thường → a named card to the hand (Hatchery Keeper, BAS 12), Bị phá → another faction monster to the hand (Acorn Keeper, BAS 40) (`EFX-092`); Mỗi lượt sacrifice itself → 2 faction monsters revived in Defense (Goblin Shaman), Mỗi lượt shuffle a faction monster into the deck, a Squire from the deck for a named one (Knight Chaplain) (`CRD-037`).
- **Khi tấn công −DEF / −ATK:** Elf Archer, Cavalier (−3 DEF), Dark Knight (−1/−1), Knight Commander (−2/−2), Erlang Shen; Big Bad Wolf (−4 DEF), Huntsman (shipped `CRD-011`, MYT 74, 76). Since `RUL-026` a win over a Defense monster deals no HP damage, so the −DEF cards (Elf Archer, Cavalier, Erlang Shen, Huntsman) only help kill; their value is the kill, not damage.
- **Tiêu diệt:** Legendary Dragon (+ATK), Dragon Whelp (counter), Fire Dragonkin (damage), Red Boy (damage); Bull Demon King (+ATK, `EFX-056`, MYT 59); Big Bad Wolf (heal, shipped `CRD-011`, MYT 74).
- **Mỗi lượt:** heal (Forest Cleric), damage (Battle Mage; Ember Imp, 1 per opponent monster, max 3, shipped `CRD-029`), sacrifice-to-heal (Forest Guardian, Treant), sacrifice-to-draw (Goblin Elder, Wandering Scholar), summon from hand/deck/grave (Goblin Queen, Dragon Matriarch, Guanyin, Fairy Godmother, Prince Charming; Frog Prince sacrifices itself for the Prince, `CRD-017`), pay 2 HP for 3 damage (Evil Queen), tokens (Sun Wukong), pay HP for an extra attack (Dark Knight 3 HP, Nezha 2 HP), Thu hồi an opponent's monster to its owner's hand (Princess Iron Fan, `EFX-060`).
- **Thu hồi** (one term: a monster leaves the field to its owner's hand at a random position, or, when the text says "về deck", into its deck, shuffled; not a destroy, a token vanishes): after attacking, as card data (Shadow Assassin); by effect, `ctx.recall` (Princess Iron Fan) or a trap's `attacker` result (Purple-Gold Gourd); Sóng Thần (`RUL-020`) and the Mực nước rule recall by the level (see the Mực nước row below).
- **Khi được Triệu hồi thường:** Baby Goblin, Jade Emperor, Erlang Shen, Lang Lieu (creates a Square Rice Cake that vanishes, `EFX-065`); Cinderella (summons Prince Charming), Snow White (a Dwarf token in Phòng thủ on every empty slot), `CRD-017`.
- **Đầu lượt / Cuối lượt:** Goblin Drummer (damage), Squire (counter), Mai An Tiem (draw), Saint Giong (+2 ATK +2 DEF, capped); Zhu Bajie (heal). An environment may carry Đầu lượt or Đầu lượt của đối thủ (`EFX-071`): Flaming Mountains (damage at the opponent's turn start).
- **Token hatch** (`EFX-057`, token data `hatch`): Hundred-Egg Sac (from Au Co) gains an egg at its owner's turn start and hatches into 2 Lac Viet Child tokens. **Deflect** (`EFX-067`, monster data `deflect`): Cuoi moves an attack on himself to another own monster once per turn (a monster's own redirect, beside the trap redirects).
- **Hiến tế costs:** by count; filtered (`sacrifice_match`: Goblin Queen); named per monster (`sacrifice_all`, `RUL-016`: Knight Commander); weighted by an environment (`RUL-014`: Dragon Sanctuary) or by the card itself (`cost.sacrifice_weight`, `RUL-019`: Lac Long Quan, a Phe Lạc Hồng monster counts 2).
- **Trên sân auras:** Elite Swordsman, Goblin King, Knight Commander; targeted grants by name, token or faction (`EFX-056`): Tang Sanzang, Bull Demon King (names), Bo Chinh (own tokens), Lac Long Quan (faction); token count: Lac Lord. Hiện diện by faction: White Dragon Horse (any Tây Du monster since `CRD-040`, was Tang Sanzang only; also Bay), Heavenly Soldier. Attack only with a named card on the field (`attack_needs`, `EFX-072`): planned Sleeping Beauty (Prince Charming). Mi Nuong (`EFX-061`, names Son Tinh / Thuy Tinh: +3 ATK and Bất tử (1)).
- **Hand traps (`RUL-030`, trigger `from_hand`, once per seat per turn, the card goes to the graveyard):** Moth Spirit / Hồn Bướm Đêm (MYT 104, negates a Spell), Hush Crow / Quạ Câm (MYT 105, `deck_lock`: no effect move from deck to hand until the turn ends), Night Owl / Cú Mèo Canh Đêm (MYT 106, opponent's turn only, `summon_draw` 2: draw 1 per opponent Special Summon, tokens counted, max 2). New mechanics: **hand trap** (`from_hand` window), **deck lock** (`deck_lock` result, hand-only), **summon draw** (`summon_draw` result, hand-only), **opponent Special Summon trigger** (`opp_special_summon`, continuous spells; the count is `EFX-078`'s to reuse). Keeping one in hand has value; they answer only a link, never an attack.
- **Onto the opponent's field (Kaiju role, planned `CRD-028`):** River Serpent (MYT 97: sacrifice 1 of theirs, `summon_opp`; Cự Thú, one per field, free to your field against a Cự Thú, `EFX-076`), Molten Giant (BAS 71: sacrifice 2 of theirs; its controller loses 2 HP each turn, `EFX-077`); both shipped 2026-12-06. **Hand-trap punisher (Nibiru role, shipped 2026-12-08):** Omen Comet (MYT 114, `special_only`: on the opponent's third summon of a turn it sacrifices every monster on both fields, returns itself from the graveyard to your field and gives the opponent a Star Shard token; `EFX-078`, `EFX-079`). New mechanics: **third-summon window** (`third_summon`, a per-turn summon count `Game.summons`), **opp_third_summon trap trigger**, the result keys **sacrifice_board**, **summon_self**, **opp_token**, **destroy_summoned**, and an opt-in gate for `from_hand` cards there (`ctx.event.kind == "third_summon"`).
- **Summon restrictions (`EFX-061`):** `summon_by_tag` (the card enters only through a `summon_card` run by a card with that tag, never Normal Summoned, Set or any other special summon: Mi Nuong, summoned by the Nine-* gifts, tag `offering`) and `one_per_field` on a monster (Mi Nuong; a second copy is refused while one stands on the owner's field).
- **A named way past "Chỉ Triệu hồi thường" (`EFX-093`, shipped 2026-12-08):** `special_by_tag` beside `no_special_summon` lets only a `summon_card` run by a card with that tag in (Knight Commander, tag `oath`, by Oath of Two Blades); every other Special Summon still refuses it. New mechanics: card data **special_by_tag**, tag **oath**, `ctx.sacrifice` in a cast choice and `ctx.has_card` in `can_cast` (Lua API v71).

## Mistakes caught (log)

| date | mistake | rule it produced |
| --- | --- | --- |
| 2026-11-30 | Tây Du's first list fitted the engine and lost the story; the owner asked for effects from the legend | Story first, engine second |
| 2026-11-30 | Hoả Diệm Sơn hurt both players while the other two environments were free | An environment never costs its owner without a choice |
| 2026-11-30 | Kim Đan had no cap | Counters have a cap |
| 2026-11-30 | Sa Tăng had Khiêu khích, so Lưu Sa Hà (redirect onto Sa Tăng) was dead | No card that makes another useless |
| 2026-11-30 | Fairy Godmother could special-summon the Evil Queen (Hiến tế 2) for free | Free summons are bounded |
| 2026-11-30 | Táo Độc copied Vine Trap; Bức Tường Gạch copied Ancient Oath; Bình Hồ Lô copied Táo Độc; Heaven's Net and Hoả Nhãn copied Goblin Trap | No repeated mechanic; the register |
| 2026-11-30 | Heaven's Net only stopped Bay monsters, about four in the whole game | No dead card |
| 2026-11-30 | The Cổ Tích environments copied Tây Du's "+1 ATK + a perk" shape | Environments differ in kind |
| 2026-11-30 | "Hút" (suck in) used for Bình Hồ Lô | Words match the engine: "Thu hồi về deck" |
| 2026-12-06 | Goblin Axe "+1 per other Goblin, max +4" could reach only +2 on a 3-slot field (`MaxField`) | Check a per-unit grant and its cap against the field size |
| 2026-11-29 | Card 10 of `EFX-055` was called buildable but `sacrifice_self` was choice-only | Check the hook permissions in `docs/lua-api.md` before marking ✓ |
