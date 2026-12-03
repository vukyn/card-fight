GENERAL LESSONS (15 games: WINS Knight vs Dragon x3, Dragon vs Forest, Dragon vs Knight x2, Knight vs Goblin, Dragon vs Goblin, Knight vs Lac Hong x4 (t7, t14, t19, t26); LOSSES Forest vs Goblin, Knight vs Dragon t16, Forest vs Knight). Deck and opponent lessons are in their own sections.

A. Interface / mechanics
1. hand_idx shifts after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, always pass `card` for summon/set/cast/discard, and do not batch dependent calls. There is no end_turn tool: use play(action_id="end_turn").
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slot>`. Non-sacrifice cards (Cavalier, Assassin) need an EMPTY slot.
3. Decisions during the opponent's turn (Pup/Slime/Page/Elite/Egg triggers, trap and chain windows): call wait_for_my_turn; the decision may already be open. When I summon, attack or activate into a possible trap/chain, `play` says "not your turn": call wait_for_my_turn (it may return still_waiting many times).
4. If I hold an opp_effect trap (Guardian Veil), every opponent effect opens a chain window: choose:skip unless my monsters are threatened.
5. Losing a battle costs (ATK-DEF) HP even in Defense. Cavalier / Elf Archer (-3 DEF) weaken Defense walls, but Sealing Rune negates On Attack effects.
6. Add auras when counting damage (Dragon Sanctuary, Elite +1 to my others, Van Lang +1 to all Lac Hong, a Hundred-Knot Bamboo merge adds the material's ATK/DEF).
7. ONCE-PER-TURN `activate:*` (Dark Knight, Matriarch, Whelp/Squire evolution, Battle Mage) is legal ONLY in Main 1/2, not in Battle. Cast Declaration of War / pay Dark Knight in Main 1 before `to_battle`. Battle Mage: change stance BEFORE activating.
8. One Normal Summon per turn (sacrifice summons included). Special Summons (Egg, evolutions, Elite's Squire revive, Dragon Tomb, Matriarch, Blood Resurrection) use no summon and can attack the same turn.
9. Free spells (Fortune Reading, Grave Calling, Lucky Rummage, Dragon Tomb, Gust, Dragon Heart, Knighting Ceremony, Declaration of War, Blood Resurrection) use no summon. Cast dig spells first in Main 1.
10. If I win the toss, choose second. If the opponent chooses second, I go first (no draw, no battle on turn 1).
11. DAMAGE RULE: excess ATK over a target's ATK is damage only when the target is in ATTACK stance; a Defense target just dies. Each turn list ALL enemy attack-stance monsters and their ATK. Game 15 was won at opponent HP 2 by a 5-ATK Assassin hitting a fresh 3-ATK Attack-stance monster (diff 2 = lethal). With several Attack targets, hit the LOWEST-ATK one. Guardian Veil stops destruction but NOT battle damage; after it fires stop attacking into the ward (`wards`) unless the damage still wins.
12. Shadow Assassin (Recall) returns to hand after attacking: use it as the first probe into a face-down trap and as a repeatable attacker. Knight's Challenge needs ANOTHER Knight on the field.
13. Battle Mage (2 damage straight to HP, ignores Taunt, usable on the summon turn): ping first, THEN sacrifice it. With an empty enemy field, attacking directly (4) beats the ping (2).
14. Sacrificing a Dragon Egg or a Page does NOT trigger its Destroyed.
15. Gust: choose:p0:<slot> = opponent's set cards, p0:env = their Environment. Use it BEFORE an all-in to remove a set trap, or to kill an Environment engine.
16. Flying monsters attack directly while the opponent has non-Taunt monsters (not past Taunt). Water Level (Lac Hong): a rise Recalls monsters with DEF below the new level; DEF 5+ survives.
17. Blood Resurrection (5 HP per revive, no Battle that turn): the AI used it to pay itself down to 8 HP; I can revive a dead Battle Mage or fodder.

B. Reading the opponent
18. The AI usually attacks when it wins on the numbers, targets the weakest monster, and goes passive when behind. A losing AI stalls and sets traps. Check spell/trap slots before an all-in (an empty row = safe). It leaves weak monsters in Attack stance, which gives lethal ATK differences.

C. Winning plans that worked
19. FASTEST (7-8 turns): every turn summon one 4-6 ATK monster and attack every turn.
20. Before an all-in, total: kill damage + Slay 2 + direct hits + auras + extra attacks vs HP.
21. Unknown set trap eats the first attack: probe with the least valuable or a Recall monster. Set traps in Main 2 after attacking. Fire my Guardian Veil when a key evolving piece (2-Good Squire) is attacked.

D. Mistakes to avoid
22. PASSIVITY lost 3 games, but when walled, direct damage (pings) is the right tempo. Kill evolving pieces (Squire/Egg/Matriarch/Drummer/Whelp) before they grow.
23. Sacrifice-hand lock: keep at least 2 monsters on the field and a cheap fodder body for Elite/Dark Knight sacrifices. Before end_turn, total the opponent's max damage (Dark Knight doubles, Flying, pings, Crossbow).
24. Fodder with ATK/DEF 5 or less cannot stop ATK 8-9 attackers; if damage per turn >= my HP I need a real answer (Binding Roots, Labyrinth, kill it now, Cataclysm).
25. Keep HP as a resource (HP 2 or less disables HP-cost effects; Dark Elf/Tomb need HP above 3).
26. With no ATK 4+ monster in the first 3 turns: dig, keep a high-DEF Taunt, kill Squire/Page as soon as they appear.
27. Compare deck sizes each turn; AI Offering draw loops can deck the AI out.
28. Never name hidden cards (hand, set traps, deck contents) in `reason` or commentary; the opponent reads everything.
