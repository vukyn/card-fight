# Card watchlist

Cards suspected of being weak, dead or stuck in hand ("brick"), before there is enough evidence for a `TODO.md`
item. The goal is not always a stronger card: often a more flexible one (a base effect that works in every match, a
way to use it without its condition, a way to cycle it).

- **Sources:** the agent's lessons (`agent/lessons/*.md`), the game log (`agent/lessons/games.md`), the owner's
  remarks. Cite each, with the date or the game (`g26` = the 26th game counted in the lessons; the run ids are in
  `games.md`).
- **Kinds:** **brick** (stuck in hand: needs a condition that is often missing), **dead** (does little in most
  matches), **weak** (the price is higher than what it gives), **repeat** (another card does the same), **unused**
  (no shipped deck runs it).
- **Flow:** `watch` → `TODO` (an item once the evidence is enough, e.g. seen in 3+ games or the owner asks) →
  removed from this file when fixed, with the record in `docs/decisions.md` under that item's code.
- **Not here:** cards already under a `TODO.md` item (Battle Mage: kept as printed, `CRD-025` refused, stall decks' answer is `CRD-036`; the shipped decks, `tay_du_pilgrims` among them, `CRD-035`; its list change and measurement were `CRD-030`, closed 2026-12-08).

First filled 2026-12-07 from a scan of every lesson file (26 games) and `games.md`; updated the same day with g27-g31 (`tay_du_pilgrims` vs `goblin`, `dragon`, `knight`, `forest` x2: 2 won, 3 lost); g32-g33 added the same night (both lost vs Lạc Hồng).

| card | kind | evidence | flexibility ideas | status |
| --- | --- | --- | --- | --- |
| Heavenly Soldier / Thiên Binh (MYT 47, common 4/2, Tây Du; `tay_du_pilgrims` x2, `tay_du_heaven` x2 since `CRD-035`) | brick | Hiện diện: needs another Tây Du monster. `as-tay_du_pilgrims.md`: "Soldier/Horse are Presence cards, dead without a body"; g26 (2026-12-06, loss vs `lac_hong_growth`): "Wukong x2 + Soldier + Horse sat in hand with no legal summon". 2026-12-07 (g27-g31, `as-tay_du_pilgrims.md`): "a stranded one is sacrifice fodder"; two of the three losses came from too few real bodies: g28 vs `dragon` "one-real-body opener, no castable monster t5/t7", g30 vs `forest` "redraw into zero bodies". g33 (2026-12-07, loss t28 vs `lac_hong_crossbow`): the reverse case, a full field of Soldier/Sha/Bajie "left Tang x2, Horse x2, Soldier, Sha stranded in hand" for 10 turns; `general.md` now says "keep one slot free". | Summonable without Hiện diện as a weaker body (e.g. 2/2), full 4/2 with it; or a Tây Du token counts as the presence. | watch |
| White Dragon Horse / Bạch Long Mã (MYT 58, rare 3/2 Bay, Tây Du; `tay_du_pilgrims` x2 since `CRD-035`) | brick | Hiện diện: Tang Sanzang only, so stricter than Heavenly Soldier. Same lessons and g26 line; g26 also: two Horses "attacking for 3 each" while the real threats sat in hand. 2026-12-07: "Horse needs literally Tang"; once out it earns its place: g31 "Horse direct (ate Vine Trap)", g29 "Horse killed Squire", then both times sacrificed for Bajie / Wukong. So the trouble is getting it out, not what it does. g33: two Horses stranded again, this time behind a full field, not a missing Tang. | Accept any Tây Du monster as the presence; or, without Tang, enter in Defense and give Bay to a Tây Du monster instead of attacking. | watch |
| Eighty-One Tribulations / 81 Kiếp Nạn (MYT 69, epic continuous, Tây Du; cut from `tay_du_pilgrims` and `tay_du_demons` by `CRD-035`, so no shipped deck runs it) | dead, unused | Needs 9 own Tây Du monsters destroyed to draw 3. `as-tay_du_pilgrims.md`: "Tribulations is low value (1 counter g25, 6 in g26): cast only into a spare slot". It also holds one of 3 Phép/Bẫy slots. | A smaller threshold with a smaller reward (e.g. draw 1 at every 3 counters); or a counter on any own monster destroyed. The owner (2026-12-09): a card to rework, not the faction's dead card. | TODO (`CRD-039`) |
| 72 Transformations / 72 Phép Thần Thông (MYT 52, rare trap, Tây Du; `tay_du_pilgrims` x1 since `CRD-035`) | weak | `as-tay_du_pilgrims.md`: "72 only delays one attack, JW monsters only"; g26: "I burned 72 on a Tang attack on turn 5". Its Monkey Clone part needs Sun Wukong. | Protect any own monster, not only Tây Du; or leave something even without Wukong (e.g. a 1/1 token). | watch |
| Golden Headband / Vòng Kim Cô (MYT 68, rare equip on an opponent monster, Tây Du; `tay_du_pilgrims` x1, cut from 2 by `CRD-030`) | weak? (mixed) | `as-tay_du_pilgrims.md` (2026-12-06): "Headband is only -2 ATK and its Tang lock fails once Tang dies"; the earlier version said "Do not rely on it". **Counter-evidence 2026-12-07:** the rewritten file says "Headband is removal: -2 ATK on their best attacker lets Bajie kill it" (g29: "Headband on Elite so Bajie killed it", `vs-knight.md` "Headband on Elite drops it to 4 so a 5 ATK kills it"; `vs-goblin.md`: the answer to Goblin Queen 6/5 is "Headband (-2 ATK -> 4) then attack with a 5+ ATK monster"); `vs-dragon.md`: wasted on a Whelp that was then sacrificed. Its value is as a removal enabler, not the lock. g33 (vs `lac_hong_crossbow`): "Golden Headband is dead against walls/burn decks; use it only on a real attacker" (the deck never attacks, it burns). | Keep watching before any change; if changed, keep the −2 and make the Tang lock the bonus, or let the equip survive its target being sacrificed (move to another monster). | watch |
| Flowing Sand River / Lưu Sa Hà (MYT 41, common trap, Tây Du) | weak, unused | The older `as-tay_du_pilgrims.md` (before 2026-12-06): "Flowing Sand River is weak"; cut from `tay_du_pilgrims` by `CRD-030`, so no shipped deck runs it. Redirects onto Sha Wujing only. | Redirect onto any own Defense monster, with a bonus when it is Sha Wujing. | watch |
| Magic Mirror / Gương Thần (MYT 90, rare trap, Cổ Tích; `fairy_tale_palace` x1 since `CRD-035`) | weak | `vs-fairy_tale.md` (the opponent's view, g23-g24): "only -2/-3: ignore, do not waste Veil". −1 ATK per Cổ Tích monster on its owner's field, and the palace deck fields few. | A floor (at least −2) or count tokens too; or also negate the attack's On Attack effect. | watch |
| Hundred-Knot Bamboo / Cây Tre Trăm Đốt (MYT 23, epic instant, Lạc Hồng; `lac_hong_growth` x1 since `CRD-035`, was x2, `lac_hong_swarm` x1) | weak in one deck | `as-lac_hong_growth.md`: "Lucky Rummage: discard Hundred-Knot Bamboo (merge is weak, the material loses its growth bonuses)". The same merge was strong for the opponent in g26 (`vs-lac_hong.md`: a merged 6/7 Iron Horse flyer), so it is a deck fit, not a dead card. | Keep the material's counters / growth on the merged unit; or move it out of `lac_hong_growth`. | watch |
| Bo Chinh / Bồ Chính (MYT 12, common 1/2, Lạc Hồng; `lac_hong_swarm` x1 since `CRD-035`) | weak | `as-lac_hong_swarm.md`: "Keep the hand at 5 or fewer: Bo Chinh and extra Slimes are discard fodder". Trên sân +1 ATK to own tokens only. | Also +1 DEF to tokens, or make a token on Normal Summon so the aura has a target. | watch |
| Knight Commander / Thống Lĩnh Hiệp Sĩ (BAS 48, legendary 9/8, Hiệp sĩ; `knight` x1, beside Oath of Two Blades x1 since `CRD-035`) | brick | `as-knight.md`: "Discard Knight Commander first when over the hand limit". Needs Elite Swordsman **and** Dark Knight on the field as its Hiến tế, Normal Summon only. | Accept 2 Hiệp sĩ monsters with one of them Elite or Dark Knight; or let it be discarded for value (search a Squire). | watch |
| Squire / Hiệp Sĩ Tập Sự (BAS 41) and Knight's Page / Thị Đồng (BAS 44), common, Hiệp sĩ; `knight` x3 each | dead late | `as-knight.md`: "They are one-ofs: once dead in the graveyard the Squires and Pages become useless fodder (game 15)": they fetch Elite / Dark Knight from the deck or hand only, and the deck runs 1-2 of each. | Squire's evolution may also take from the graveyard; or the deck runs more Elite / Dark Knight copies. | watch |
| Molten Giant / Khổng Lồ Dung Nham (BAS 71, epic, faction-less, `EFX-077`) | brick (by design) | Known at design (`CRD-028`): it needs 2 opponent monsters to sacrifice, so it does nothing against a small board. No game evidence yet. | Accept 1 opponent monster with a weaker controller penalty. | watch |

## Pool gaps

Missing roles across the pool or a deck, not one card. Read from the shipped data on 2026-12-07.

### Recycling (graveyard back to play) — `CRD-034`

Seven cards take anything back from the graveyard, and none to the hand:

| card | what comes back | shipped decks (copies) |
| --- | --- | --- |
| Blood Resurrection (faction-less) | any monster, graveyard → field, HP, no Battle phase | `knight`, `lac_hong_growth`, `lac_hong_swarm`, `tay_du_demons` (1 each) |
| Dragon Tomb (Rồng) | a Rồng monster → field, 3 HP | `dragon` (1) |
| Dark Elf (Rừng) | itself → field, 3 HP | `forest` (2) |
| Elite Swordsman (Hiệp sĩ) | Destroyed: a Squire from hand, graveyard or deck → field | `knight` (2) |
| Guanyin (Tây Du) | Mỗi lượt: a Tây Du monster → field | `tay_du_heaven` (1) |
| Prince Charming (Cổ Tích) | Sleeping Beauty or Snow White → field | `fairy_tale_palace` (2) |
| Hung Temple / Đền Hùng (Lạc Hồng) | a Lạc Hồng monster → deck, then heal 2 | `lac_hong_water`, `lac_hong_growth` (1 each) |

- **No recycling at all** (2026-12-07): `tay_du_pilgrims`, `goblin`, `fairy_tale_forest`, `lac_hong_crossbow`. Closed: since `CRD-035` (2026-12-09) every shipped deck runs a recycling card of `CRD-034`, or Đền Hùng / Prince Charming.
- **No graveyard → hand** card exists; only graveyard → field (6) or → deck (Đền Hùng).
- **Evidence:** `as-knight.md` "once dead in the graveyard the Squires and Pages become useless fodder (game 15)"; g26 (`as-tay_du_pilgrims.md`): one body lost per turn, nothing came back.
- ⚠️ Since `RUL-032` (an effect draw from an empty deck loses) graveyard → deck also guards against deck-out, and the planned mill cards (`CRD-028`) make it matter more; a thinner deck (`RUL-033`) more again.

