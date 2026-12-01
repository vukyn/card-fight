MERGED LESSONS (14 games: WINS Knight vs Dragon t12, Dragon vs Forest t13, Knight vs Dragon t10, Dragon vs Knight t9, Knight vs Dragon t8, Dragon vs Knight t8, Knight vs Goblin t15, Dragon vs Goblin t11, Knight vs Lac Hong t14, Knight vs Lac Hong t26 (Battle Mage pings), Knight vs Lac Hong t7 (fastest); LOSSES Forest vs Goblin t19, Knight vs Dragon t16, Forest vs Knight t10).

A. Interface / mechanics
1. hand_idx changes after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, and always pass `card` for summon/set/cast/discard. Do not batch calls that depend on a hand index (a set: failed once after a summon shifted the hand).
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slot>`. Non-sacrifice cards (Cavalier, Assassin) need an EMPTY slot: with 3 monsters on the field they are unplayable and clog the hand.
3. Decisions during the opponent's turn (Pup/Slime/Page/Elite/Egg triggers, trap and chain windows): call wait_for_my_turn; the decision may already be open when it returns. Answer it, then continue. When I summon, attack or activate into a possible trap/chain, the opponent gets a private window: `play` says "not your turn", so call wait_for_my_turn. It often returns still_waiting many times; keep calling.
4. Every opponent effect opens a chain window if I hold an opp_effect trap (Guardian Veil). choose:skip unless my monsters are threatened.
5. Losing a battle costs (ATK-DEF) HP even in Defense. Cavalier / Elf Archer (-3 DEF on attack) weaken Defense walls, but Sealing Rune negates monster On Attack effects and Destroyed triggers.
6. Add auras and buffs when counting damage (Dragon Sanctuary +1 to ALL Dragons on both sides; Elite +1 to my others; Van Lang +1 to all Lac Hong on both sides).
7. ONCE-PER-TURN `activate:*` actions (Dark Knight, Matriarch, Whelp/Squire evolution, Battle Mage ping) are legal ONLY in Main 1/Main 2, NOT during Battle. Cast Declaration of War / pay Dark Knight in Main 1 before `to_battle`. Battle Mage: change stance BEFORE activating.
8. Only one Normal Summon per turn including sacrifice summons. Special Summons (Egg, Whelp/Squire evolution, Dragon Tomb, Matriarch, Blood Resurrection) use no summon and can attack the same turn.
9. Free spells (Fortune Reading, Grave Calling, Lucky Rummage, Dragon Tomb, Gust, Sanctuary, Dragon Heart, Knighting Ceremony, Declaration of War, Blood Resurrection) use no summon. Cast dig spells first in Main 1.
10. If I win the toss I choose second (extra card, first attack). If the opponent chooses second, I go first (no draw and no battle on turn 1).
11. Excess ATK over a target's ATK is damage when the target is in Attack stance; a Defense target only dies. With several Attack targets, hit the LOWEST-stat one.
12. Shadow Assassin (Recall) returns to hand after attacking; use it as the first probe into a face-down trap. Knight's Challenge needs ANOTHER Knight on the field.
13. Battle Mage (2 damage straight to HP, ignores Taunt/field, usable on the summon turn): ping first, THEN sacrifice it. With an empty enemy field, attacking directly (4) beats the ping (2).
14. Sacrificing a Dragon Egg or a Page does NOT trigger its Destroyed.
15. Gust opens a decision: choose:p0:<slot> = opponent's set cards, p0:env = their Environment, p1:... = mine. Use it BEFORE an all-in to remove a set trap, or kill an Environment engine (Van Lang).
16. Flying monsters get attack:<slot>:direct even while the opponent has non-Taunt monsters (not past Taunt).
17. Equips on fragile monsters lose both cards. Arcane Ward only stops destroy EFFECTS, not battle death.
18. Opponent's Guardian Veil fires on my first attack or monster activation; after it fires stop attacking into the ward (`wards` in the view). It does NOT stop Battle Mage damage.
19. Water Level (Lac Hong): when it rises, monsters with DEF below the new level are Recalled (Tsunami +2 took my DEF 4 Elites at level 5). It recedes 1 per End phase without a raise. DEF 5+ survives.
20. Squire evolution can take Elite Swordsman from the DECK (keep a hand copy for a later sacrifice summon). Knight's Shield (Taunt equip) on an Elite shields squishier monsters.
21. Blood Resurrection (pay 5 HP per revive, up to 2, no Battle that turn): revives a dead Battle Mage, or fodder for an Elite sacrifice.

B. Reading the opponent
22. The AI usually attacks only when it wins on the numbers, targets the weakest monster, and goes passive when behind. A losing AI stalls and sets traps. Check spell/trap slots before an all-in (an empty row = no traps = safe all-in).
23. AI Dragon: Egg turn 1 and 3, Grave Calling, Dragon Sanctuary, Ancient Guardian 5/8 Taunt Undying, Battle Mage, Matriarch -> Egg -> Whelp -> Legendary Dragon 9/7 around turn 12, Dragonkins, Dragon Tomb, Ancient Oath. Kill Egg/Whelp/Matriarch early or have ATK 11+ before turn 12.
24. AI Goblin: Scout T2, Baby Goblin pair, Elder, Lucky Rummage, Goblin Village, Cataclysm around turn 4+, Drummer, Battle Mage, Queen 6/5, Warrior 3/3 Taunt, King 8/6, Sealing Rune / Goblin Trap. Expect Cataclysm: don't overcommit.
25. AI Forest: Vine Trap set turn 2, Binding Roots, Gust, mostly ATK 2-3. ATK 5-6 early dominates.
26. AI Knight: Battle Mage T1 + 2 set traps (Knight's Challenge), Page -> Squire -> Assassin, never attacks into bigger monsters. Kill Page/Squire immediately.
27. AI Lac Hong: Van Lang (raises water every turn), Son Tinh 3/7 Taunt (DEF grows with water), Coconut Boy 0/4, Lac Hau, Ancient Guardian 5/8 Taunt Undying, Hung King XVIII, Thuy Tinh 6/3, Tsunami x2; some games Sealing Rune + Guardian Veil. Very passive and weak early. Game 14: no traps, no attackers, dead on turn 7 to fast Knight beats. Games 12-13 had thick Taunt walls (Cavalier + Elite all-in won t14; two Battle Mages pinging won at t26 as it decked itself via Offering draws).

C. Winning plans that worked
28. FASTEST (7-8 turns): every turn summon one 4-6 ATK monster and attack every turn.
29. Before an all-in, total: kill damage + Slay 2 + direct hits + auras + extra attacks vs HP. Exact lethal counts.
30. DRAGON: T1 Dragon Sanctuary + Egg in Defense. When the Egg is destroyed take the Whelp in Attack; Whelp kills for counter 1; Dragon Heart for counter 2; evolve to Legendary Dragon (10 ATK on turn 5 in game 11).
31. KNIGHT FAST LINE (game 14, win t7): T1 Squire in Defense + Knighting Ceremony (Good); the end-of-turn Good (it did not attack) makes 2. T3 evolve Squire to Elite from the deck (6/4, attacks at once) + summon a Page; hit the empty field for 9. T5 sacrifice the Page for Dark Knight (9 ATK with Elite aura), pay 2 HP in Main 1 for the extra attack: first attack kills the Taunt (-2 DEF), second goes direct, plus Elite direct = 15. T7 DK kills the blocker, extra attack direct for lethal. Keep spare Dark Knights in hand.
32. KNIGHT (game 12): T2 Cavalier kills the Taunt; Page -> Assassin; T10 sacrifice Page for Elite; Fortune Reading -> Declaration of War -> lethal. Per-turn order: free spells -> summon -> stance changes -> activate (DK extra attack) -> to_battle -> kill blockers first, then direct hits; Main 2: summon/set.
33. KNIGHT vs wall decks (games 10, 13): Battle Mage in Defense + ping every turn; add a second Mage if drawn. Burn HP with pings instead of attacking into 8 DEF walls. Keep HP high and DEF 5+ bodies in play.
34. Vine Trap / unknown set trap eats the first attack: probe with the least valuable or a Recall/Undying monster. Set traps in Main 2 after attacking.

D. Mistakes to avoid
35. PASSIVITY lost 3 games, but when the board is walled, direct damage (pings) is the right tempo. Kill evolving pieces (Squire/Egg/Matriarch/Drummer/Whelp) before they grow.
36. Sacrifice-hand lock: keep at least 2 monsters on the field and a cheap fodder body for Elite/Dark Knight sacrifices. Before end_turn, total the opponent's max damage (Dark Knight doubles, Flying, pings, Crossbow).
37. Weak fodder with ATK/DEF 5 or less cannot stop ATK 8-9 attackers; with damage per turn >= my HP I need a real answer (Binding Roots, Labyrinth, kill it now, Cataclysm).
38. Keep HP as a resource (HP 2 or less disables HP-cost effects; Dark Elf/Tomb need HP above 3).
39. Forest: heal cannot offset 20+ damage per turn. Save Forest Rain for low HP. Use Rummage early to find attackers.
40. With no ATK 4+ monster in the first 3 turns: dig, keep a high-DEF Taunt, kill Squire/Page as soon as they appear.
41. Knight Commander (needs Elite + Dark Knight) is nearly uncastable; discard it first when over the hand limit.
42. Compare deck sizes each turn; AI Offering draw loops can deck the AI out.
43. Never name hidden cards (hand, set traps, deck contents) in `reason` or commentary; the opponent reads everything. Only name the card being played now.