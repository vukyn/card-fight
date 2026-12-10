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
- **Not here:** cards already under a `TODO.md` item, except Heavenly Soldier and White Dragon Horse, kept until `CRD-040` ships (Battle Mage: kept as printed, `CRD-025` refused, stall decks get no answer, burn is a strategy: `CRD-036` refused; the shipped decks, `tay_du_pilgrims` among them, `CRD-035`; its list change and measurement were `CRD-030`, closed 2026-12-08).
- **Cleared:** Golden Headband (MYT 68), watched as weak? (mixed) from 2026-12-06; g34, g35 and g39 used it as removal ("Headband Elder early", "Headband an Elite (7->5)", "Headband the King", `as-tay_du_pilgrims.md`), so it left the table on 2026-12-10. Its one weak spot stays known: it is dead against wall / burn decks (g33).

First filled 2026-12-07 from a scan of every lesson file (26 games) and `games.md`; updated the same day with g27-g31 (`tay_du_pilgrims` vs `goblin`, `dragon`, `knight`, `forest` x2: 2 won, 3 lost); g32-g33 added the same night (both lost vs Lạc Hồng). Rechecked 2026-12-10 against g34-g39 (all `tay_du_pilgrims` on the 24-card `CRD-035` list: vs `goblin`, `knight`, `fairy_tale_forest`, `fairy_tale_palace` x2, `tay_du_demons`; 2 won, 4 lost) and the cards shipped since (`EFX-092`, `EFX-093`, `CRD-037`).

| card | kind | evidence | flexibility ideas | status |
| --- | --- | --- | --- | --- |
| Heavenly Soldier / Thiên Binh (MYT 47, common 4/2, Tây Du; `tay_du_pilgrims` x2, `tay_du_heaven` x2 since `CRD-035`) | brick | Hiện diện: needs another Tây Du monster. `as-tay_du_pilgrims.md`: "Soldier/Horse are Presence cards, dead without a body"; g26 (2026-12-06, loss vs `lac_hong_growth`): "Wukong x2 + Soldier + Horse sat in hand with no legal summon". 2026-12-07 (g27-g31, `as-tay_du_pilgrims.md`): "a stranded one is sacrifice fodder"; two of the three losses came from too few real bodies: g28 vs `dragon` "one-real-body opener, no castable monster t5/t7", g30 vs `forest` "redraw into zero bodies". g33 (2026-12-07, loss t28 vs `lac_hong_crossbow`): the reverse case, a full field of Soldier/Sha/Bajie "left Tang x2, Horse x2, Soldier, Sha stranded in hand" for 10 turns; `general.md` now says "keep one slot free". 2026-12-10 (g35, g37, g38): g35 "no castable body after Tang+Bajie+Soldier died" with Horse x2 in hand; g37 redrew a hand of 2 Soldier + Wukong + Peach; g38 (loss vs `fairy_tale_palace`) "2 Soldier/2 Horse/2 Wukong/2 Ruyi stranded, Slime is NOT JW for Soldier presence, first JW body on my 6th turn". Stranded in 5+ games (g26, g28, g30, g33, g38): past the 3-game bar. | Summonable without Hiện diện as a weaker body (e.g. 2/2), full 4/2 with it; or a Tây Du token counts as the presence. | `CRD-040` (owner 2026-12-10: keeps Hiện diện; comes down with a Tây Du summon, searches Tang when it goes to the graveyard; a weaker body without Hiện diện rejected) |
| White Dragon Horse / Bạch Long Mã (MYT 58, rare 3/2 Bay, Tây Du; `tay_du_pilgrims` x2 since `CRD-035`) | brick | Hiện diện: Tang Sanzang only, so stricter than Heavenly Soldier. Same lessons and g26 line; g26 also: two Horses "attacking for 3 each" while the real threats sat in hand. 2026-12-07: "Horse needs literally Tang"; once out it earns its place: g31 "Horse direct (ate Vine Trap)", g29 "Horse killed Squire", then both times sacrificed for Bajie / Wukong. So the trouble is getting it out, not what it does. g33: two Horses stranded again, this time behind a full field, not a missing Tang. 2026-12-10: stranded again in g35 (x2, "no castable body") and g38 (x2). | Accept any Tây Du monster as the presence; or, without Tang, enter in Defense and give Bay to a Tây Du monster instead of attacking. | `CRD-040` (owner 2026-12-10: any Tây Du monster counts as its Hiện diện) |
| 72 Transformations / 72 Phép Thần Thông (MYT 52, rare trap, Tây Du; `tay_du_pilgrims` x1 since `CRD-035`) | weak | `as-tay_du_pilgrims.md`: "72 only delays one attack, JW monsters only"; g26: "I burned 72 on a Tang attack on turn 5". Its Monkey Clone part needs Sun Wukong. 2026-12-10: `general.md` #19 "works only on Journey West monsters (tokens and Slime are not JW) and never stops direct attacks"; `as-tay_du_pilgrims.md` #9 "does nothing vs direct attacks on an empty field". | Protect any own monster, not only Tây Du; or leave something even without Wukong (e.g. a 1/1 token). | watch |
| Ruyi Jingu Bang / Như Ý Kim Cô Bổng (MYT 60, epic equip, Tây Du; `tay_du_pilgrims` x2) | brick (body drought) | Added 2026-12-10. `as-tay_du_pilgrims.md` #1 lists it as dead-in-hand risk beside Horse, Soldier and Wukong. The card already fits any Tây Du monster (+2 ATK, +4 on Wukong), so it strands only when the deck has no body out: the same drought as Soldier and Horse, not a flaw of its own. g35: Ruyi in a hand with no castable body; g38: 2 Ruyi stranded; g39: Iron Fan recalled the lone body and stripped Ruyi. It wins when Wukong lands (g37: "Wukong+Ruyi flew 11/turn"). | No card change first: re-read after the Soldier / Horse fix. If it still strands, return it to the hand when its monster leaves. | watch |
| Flowing Sand River / Lưu Sa Hà (MYT 41, common trap, Tây Du) | weak, unused | The older `as-tay_du_pilgrims.md` (before 2026-12-06): "Flowing Sand River is weak"; cut from `tay_du_pilgrims` by `CRD-030`, so no shipped deck runs it. Redirects onto Sha Wujing only. | Redirect onto any own Defense monster, with a bonus when it is Sha Wujing. | watch |
| Magic Mirror / Gương Thần (MYT 90, rare trap, Cổ Tích; `fairy_tale_palace` x1 since `CRD-035`) | weak | `vs-fairy_tale.md` (the opponent's view, g23-g24): "only -2/-3: ignore, do not waste Veil". −1 ATK per Cổ Tích monster on its owner's field, and the palace deck fields few. | A floor (at least −2) or count tokens too; or also negate the attack's On Attack effect. | watch |
| Hundred-Knot Bamboo / Cây Tre Trăm Đốt (MYT 23, epic instant, Lạc Hồng; `lac_hong_growth` x1 since `CRD-035`, was x2, `lac_hong_swarm` x1) | weak in one deck | `as-lac_hong_growth.md`: "Lucky Rummage: discard Hundred-Knot Bamboo (merge is weak, the material loses its growth bonuses)". The same merge was strong for the opponent in g26 (`vs-lac_hong.md`: a merged 6/7 Iron Horse flyer), so it is a deck fit, not a dead card. | Keep the material's counters / growth on the merged unit; or move it out of `lac_hong_growth`. | watch |
| Bo Chinh / Bồ Chính (MYT 12, common 1/2, Lạc Hồng; `lac_hong_swarm` x1 since `CRD-035`) | weak | `as-lac_hong_swarm.md`: "Keep the hand at 5 or fewer: Bo Chinh and extra Slimes are discard fodder". Trên sân +1 ATK to own tokens only. | Also +1 DEF to tokens, or make a token on Normal Summon so the aura has a target. | watch |
| Knight Commander / Thống Lĩnh Hiệp Sĩ (BAS 49, legendary 9/8, Hiệp sĩ; `knight` x1, beside Oath of Two Blades x1 since `CRD-035`) | brick | `as-knight.md`: "Discard Knight Commander first when over the hand limit". Needs Elite Swordsman **and** Dark Knight on the field as its Hiến tế, Normal Summon only. Since `EFX-093` (2026-12-08) Oath of Two Blades (BAS 52) can Special Summon it (`special_by_tag: oath`), a second way out of the hand. No `knight` game played by the agent since, so no evidence either way yet. | Wait for games with Oath in the deck before changing the card; the ideas above (2 Hiệp sĩ with one Elite or Dark Knight, or discard for a Squire) stay if it still bricks. | watch (Oath shipped, waiting for games) |
| Squire / Hiệp Sĩ Tập Sự (BAS 42) and Knight's Page / Thị Đồng (BAS 45), common, Hiệp sĩ; `knight` x3 each | dead late | `as-knight.md`: "They are one-ofs: once dead in the graveyard the Squires and Pages become useless fodder (game 15)": they fetch Elite / Dark Knight from the deck or hand only, and the deck runs 1-2 of each. Since `CRD-037` (2026-12-08) Knight Chaplain (BAS 53, `knight` x2) shuffles a Knight monster from the graveyard into the deck each turn, so a dead Elite / Dark Knight can be fetched again (and gives a free Squire); no agent `knight` game since. | Squire's evolution may also take from the graveyard; or the deck runs more Elite / Dark Knight copies. | watch (Chaplain shipped, waiting for games) |
| Molten Giant / Khổng Lồ Dung Nham (BAS 73, epic, faction-less, `EFX-077`) | brick (by design) | Known at design (`CRD-028`): it needs 2 opponent monsters to sacrifice, so it does nothing against a small board. No game evidence yet. | Accept 1 opponent monster with a weaker controller penalty. | watch |

## Pool gaps

Missing roles across the pool or a deck, not one card. Read from the shipped data on 2026-12-07.

### Recycling (graveyard back to play) — `CRD-034`

Read 2026-12-07: seven cards took anything back from the graveyard, none to the hand. Since `EFX-092` / `CRD-037` (2026-12-08) every faction has one more (second table).

| card | what comes back | shipped decks (copies) |
| --- | --- | --- |
| Blood Resurrection (faction-less) | any monster, graveyard → field, HP, no Battle phase | `knight`, `lac_hong_growth`, `lac_hong_swarm`, `tay_du_demons` (1 each) |
| Dragon Tomb (Rồng) | a Rồng monster → field, 3 HP | `dragon` (1) |
| Dark Elf (Rừng) | itself → field, 3 HP | `forest` (2) |
| Elite Swordsman (Hiệp sĩ) | Destroyed: a Squire from hand, graveyard or deck → field | `knight` (2) |
| Guanyin (Tây Du) | Mỗi lượt: a Tây Du monster → field | `tay_du_heaven` (1) |
| Prince Charming (Cổ Tích) | Sleeping Beauty or Snow White → field | `fairy_tale_palace` (2) |
| Hung Temple / Đền Hùng (Lạc Hồng) | a Lạc Hồng monster → deck, then heal 2 | `lac_hong_water`, `lac_hong_growth` (1 each) |

Added by `EFX-092` and `CRD-037`:

| card | what comes back | shipped decks |
| --- | --- | --- |
| Turtle Claw / Móng Thần Kim Quy (Lạc Hồng) | the Divine Crossbow, else a Lạc Hồng monster → hand | `lac_hong_swarm`, `lac_hong_crossbow`, `lac_hong_growth` |
| Acorn Keeper / Sóc Giữ Hạt (Rừng) | Bị phá: another Rừng monster → hand | `forest` |
| Scavenge / Hôi Của (Goblin) | up to two Goblin monsters → hand | `goblin` |
| Book of Life and Death / Sổ Sinh Tử (Tây Du) | 3 turns: each own Tây Du monster destroyed → hand | `tay_du_pilgrims`, `tay_du_demons`, `tay_du_heaven` |
| Hatchery Keeper / Người Giữ Tổ Rồng (Rồng) | Triệu hồi thường: a Dragon Egg or Dragon Whelp → hand | `dragon` |
| Gleaning / Mót Lúa (faction-less) | three monsters → deck, then draw 2 | `fairy_tale_palace`, `tay_du_pilgrims`, `lac_hong_crossbow` |
| Knight Chaplain / Tuyên Uý Hiệp Sĩ (Hiệp sĩ) | Mỗi lượt: a Knight monster → deck (+ a Squire from the deck after Elite, Dark Knight or Commander) | `knight` |

- **No recycling at all** (2026-12-07): `tay_du_pilgrims`, `goblin`, `fairy_tale_forest`, `lac_hong_crossbow`. Closed: since `CRD-035` (2026-12-09) every shipped deck runs a recycling card of `CRD-034`, or Đền Hùng / Prince Charming.
- **Graveyard → hand:** none existed on 2026-12-07 (only → field or → deck); since `EFX-092` (2026-12-08) five cards do it (Turtle Claw, Acorn Keeper, Scavenge, Book of Life and Death, Hatchery Keeper). Fairy Tale has no → hand card; Prince Charming (→ field) and Gleaning (→ deck) cover it.
- **Evidence:** `as-knight.md` "once dead in the graveyard the Squires and Pages become useless fodder (game 15)"; g26 (`as-tay_du_pilgrims.md`): one body lost per turn, nothing came back.
- ⚠️ Since `RUL-032` (an effect draw from an empty deck loses) graveyard → deck also guards against deck-out, and the planned mill cards (`CRD-028`) make it matter more; a thinner deck (`RUL-033`) more again.

