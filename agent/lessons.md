MERGED LESSONS (11 games: WIN Knight vs Dragon t12; LOSS Forest vs Goblin t19; LOSS Knight vs Dragon t16; WIN Dragon vs Forest t13; LOSS Forest vs Knight t10; WIN Knight vs Dragon t10; WIN Dragon vs Knight t9; WIN Knight vs Dragon t8; WIN Dragon vs Knight t8; WIN Knight vs Goblin t15; WIN Dragon vs Goblin t11 at 26 HP).

A. Interface / mechanics
1. hand_idx changes after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, and always pass `card` for summon/set/cast/discard.
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slot>`.
3. Decisions during the opponent's turn (Pup/Slime/Page/Elite/Egg triggers, trap windows): call wait_for_my_turn; the decision may already be open when it returns (it was when Cataclysm killed my Egg). Answer it, then continue. When I summon or attack into a possible trap, the opponent gets a private trap window: `play` says "not your turn", so call wait_for_my_turn and retry.
4. Losing a battle costs (ATK-DEF) HP even in Defense. Cavalier / Elf Archer (-3 DEF on attack) make Defense walls weak.
5. Add auras and buffs when counting damage (Dragon Sanctuary +1 to ALL Dragons on both sides; Elite +1 to others). If the opponent Gusts my Sanctuary, my Dragons lose 1 ATK at once (atk_bonus from Slay stays).
6. ONCE-PER-TURN `activate:*` actions (Dark Knight extra attack, Matriarch, Whelp evolution, Battle Mage ping) are legal ONLY in Main 1/Main 2, NOT during Battle. Dark Knight's extra attack must be paid in Main 1 before `to_battle`. Whelp evolution: attack first (to earn the counter), `end_battle`, then Dragon Heart / activate in Main 2.
7. Only one Normal Summon per turn including sacrifice summons. Special Summons (Egg, Whelp evolution, Dragon Tomb, Matriarch) use no summon, so chain them in addition.
8. Free spells (Fortune Reading, Grave Calling, Lucky Rummage, Dragon Tomb, Gust, Dragon Sanctuary, Dragon Heart) use no summon. Cast them first in Main 1 unless they depend on a battle result.
9. If I win the toss I choose second (extra card, first attack). If I am forced first, turn 1 has no Battle: set up Environment + Egg / Battle Mage and ping.
10. Excess ATK over a target's ATK/DEF is damage even when the target is destroyed: check "my ATK - blocker's stat >= opponent HP" for lethal before looking for a direct attack. With several targets, attack the LOWEST-stat one to maximize damage.
11. Shadow Assassin (Recall) returns to hand after attacking: safe from counterattack but must be re-summoned. Attacking directly then recalling is a free 5-6 damage. Knight's Challenge needs ANOTHER Knight on the field.
12. Battle Mage: with an empty enemy field, attacking directly (4) beats the activate (2). Use the activate when a blocker exists. Ping first, THEN sacrifice the Mage as fodder.
13. Sacrificing a Dragon Egg does NOT trigger its Destroyed. With Dragon Sanctuary one Egg pays the whole Sacrifice. A Whelp summoned in Attack can attack immediately.
14. Gust opens a decision: choose:p0:<slot> = opponent's set cards, p1:... = mine / env. Use it BEFORE an all-in to remove a set trap.
15. Flying (Celestial Dragonkin) gets attack:<slot>:direct even while the opponent has non-Taunt monsters.
16. Dragon Scale Armor (Undying 1) on an early attacker makes attacks into unknown traps safe, BUT Cataclysm/destroy effects kill the monster and the equip together. Against Goblin (Cataclysm in deck) do not over-invest in one monster.
17. Summon-trap (opp_summon) timing: the opponent sees a trap window after EVERY normal summon of mine. A set Goblin Trap may wait until the AI has a Goblin. Treat fresh summons as bait; only summon a body I can spare.
18. Fire Dragonkin (5/2, no sacrifice, Slay 2 dmg) is a strong early play (6 ATK with Sanctuary). Effect-summons (Egg destroyed, Whelp evolution) pay no sacrifice cost.

B. Reading the opponent
19. The AI usually attacks only when it wins on the numbers, targets the weakest monster, holds 1-5 cards, and goes passive when behind. A losing AI stalls and sets traps. Check spell/trap slots for set cards before an all-in (the game 11 Goblin AI set none).
20. AI Dragon: Egg turn 1 and 3, Grave Calling to mill Legendary Dragon, Dragon Sanctuary, Slime fodder, Ancient Guardian 5/8 Taunt Undying, Battle Mage, Matriarch -> Egg -> Whelp -> Legendary Dragon 9/7 (around turn 12), Celestial/Fire Dragonkin, Dragon Tomb, Ancient Oath. Kill Egg/Whelp/Matriarch early or have ATK 11+ before turn 12.
21. AI Goblin: Scout T2, Baby Goblin pair, Elder, Lucky Rummage, Goblin Village (summon branch each turn; Gust on my Sanctuary), Cataclysm on turn 4 once my board was stronger, Drummer, Battle Mage (pings 2 per turn from T8), Queen 6/5 (left in Attack at 1 HP), Warrior 3/3 Taunt, King 8/6, Sealing Rune / Goblin Trap in older games. Its monsters are weak (ATK 1-4): a 10 ATK Legendary dominates. Expect Cataclysm: keep Egg/Wolf Pup-style recovery and don't overcommit.
22. AI Forest: Vine Trap set turn 2, Binding Roots, Gust, mostly ATK 2-3 monsters. ATK 5-6 early dominates.
23. AI Knight: usually Battle Mage T1 + 2 set traps (one was Knight's Challenge), then Page -> Squire -> Shadow Assassin, one summon per turn, never attacks into bigger monsters. Squire 3/2 -> Assassin 5/2 -> Elite 6/4 + Page -> Dark Knight 8/4 turn 8. Kill Page/Squire immediately and it never evolves.

C. Winning plans that worked
24. FASTEST (games 8 & 9, 8 turns, no damage taken): go second; every turn summon one 4-5 ATK monster and attack every turn.
25. Before an all-in total: kill damage + Slay 2 + direct hits + auras vs HP. Pre-clear traps with Gust.
26. DRAGON (games 7 and 11): T1 Dragon Sanctuary + Egg in Defense. When the Egg is destroyed (battle or Cataclysm) take the Whelp from the deck in Attack. Whelp kills a small monster for counter 1; Main 2 cast Dragon Heart for counter 2; activate -> Legendary Dragon from deck (10 ATK on turn 5 in game 11). Each kill gives Legendary +1 ATK. Never Normal Summon a Whelp except with Egg/fodder sacrifice.
27. DRAGON (game 4): go first, turn 1 bait, turn 3 sacrifice for Matriarch 6/7 + Scale Armor, turn 5 Egg -> Ancient Guardian.
28. KNIGHT (game 6): turn 2 Squire in Defense; turn 4 sacrifice Squire for Dark Knight 8/4. Per-turn order: free spells -> summon -> Dark Knight extra attack in Main 1 -> to_battle -> first attack kills the blocker, later attacks go direct.
29. KNIGHT (game 10, 15 turns): T1 Battle Mage Defense + ping each turn; T7 ping, then sacrifice Mage for Elite Swordsman 6/4; T11 Gust set trap; T13 both attack direct. Elite alone is fine: if destroyed it fetches a Squire. Do NOT play Squire into a field with a 3-ATK attacker.
30. Vine Trap eats the first attack: probe with an Undying/high-DEF monster, or attack with the least valuable monster first.
31. Undying N only stops N destroys per turn; HP damage still counts.
32. Holding Gust / a set trap when nothing needs them costs nothing; set traps in Main 2 after attacking.

D. Mistakes to avoid
33. PASSIVITY lost 3 games (Knight vs Dragon, Forest vs Goblin, Forest vs Knight). Take tempo and HP pressure early, kill evolving pieces (Squire/Egg/Matriarch/Drummer/Whelp) before they grow. Attacking every turn with every monster ends games by turn 8-11.
34. Sacrifice-hand lock: a hand full of sacrifice cards with an empty field means death. Keep at least 2 monsters on the field (or a recovery effect) and 1 non-sacrifice monster in hand. Before end_turn, total the opponent's max damage (ATK sum with auras, Dark Knight double attacks, Recall, Flying, Battle Mage pings).
35. Weak fodder with ATK/DEF 5 or less cannot stop ATK 8-9 attackers. When the opponent's damage per turn is at least my HP, I need a real answer (big heal, Binding Roots, Labyrinth, killing the monster now, Cataclysm).
36. Equips on fragile monsters lose both cards. Keep HP as a resource (HP 2 or less disables HP-cost effects; Dark Elf/Tomb need HP above 3). Arcane Ward draws Gust; it is mostly bait.
37. Forest: Wolf Pup revival limited to roughly 3-4 copies. Heal cannot offset 20+ damage per turn. Save Forest Rain for low HP. Use Rummage early (turns 3-5) to find attackers.
38. With no monster of ATK 4+ in the first 3 turns: dig (Rummage / Fortune Reading), keep a high-DEF Taunt, kill Squire/Page as soon as they appear.
39. Never name hidden cards (hand, set traps, deck contents) in `reason` or commentary; the opponent reads everything. Only name the card being played now.