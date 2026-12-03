GENERAL LESSONS (16 games: WINS Knight vs Dragon x3, Dragon vs Forest, Dragon vs Knight x2, Knight vs Goblin, Dragon vs Goblin, Knight vs Lac Hong x4 (t7, t14, t19, t26); LOSSES Forest vs Goblin, Knight vs Dragon t16, Forest vs Knight, Journey West vs Lac Hong t27). Deck and opponent lessons are in their own sections.

A. Interface / mechanics
1. hand_idx shifts after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, always pass `card` for summon/set/cast/discard, and do not batch dependent calls. There is no end_turn tool: use play(action_id="end_turn").
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slot>`. Non-sacrifice cards need an EMPTY slot.
3. Decisions during the opponent's turn (Pup/Slime/Page/Elite/Egg triggers, trap and chain windows): call wait_for_my_turn; the decision may already be open. When I summon, attack or activate into a possible trap/chain, `play` says "not your turn": call wait_for_my_turn (it may return still_waiting many times).
4. If I hold an opp_effect trap (Guardian Veil), every opponent effect opens a chain window: choose:skip unless my monsters are threatened.
5. Losing a battle costs (ATK-DEF) HP even in Defense. Cavalier / Elf Archer (-3 DEF) weaken Defense walls, but Sealing Rune negates On Attack effects.
6. Add auras when counting damage (Dragon Sanctuary, Elite +1 to my others, Van Lang +1 to all Lac Hong, equips, Mi Nuong +3, a Hundred-Knot Bamboo merge adds the material's ATK/DEF).
7. ONCE-PER-TURN `activate:*` (Dark Knight, Matriarch, Whelp/Squire evolution, Battle Mage, env heal) is legal ONLY in Main 1/2, not in Battle. Cast Declaration of War / pay Dark Knight in Main 1 before `to_battle`. Battle Mage: change stance BEFORE activating.
8. STANCE BEFORE BATTLE: a Defense-stance monster has no `attack:*` action. Change stance in Main 1 before `to_battle` (once per card per turn). Game 16 wasted a whole turn by entering Battle with the attacker still in Defense. After attacking a monster cannot switch back, so it sits in Attack stance and takes damage on the opponent's turn.
9. One Normal Summon per turn (sacrifice summons included). Special Summons use no summon and can attack the same turn.
10. Free spells (Fortune Reading, Grave Calling, Lucky Rummage, Dragon Tomb, Gust, Wayfinding, Dragon Heart, Knighting Ceremony, Declaration of War, Blood Resurrection) use no summon. Cast dig spells first in Main 1.
11. If I win the toss, choose second. If the opponent chooses second, I go first (no draw, no battle on turn 1).
12. DAMAGE RULE: excess ATK over a target's ATK is damage only when the target is in ATTACK stance; a Defense target just dies (no HP loss for its owner). Each turn list ALL enemy attack-stance monsters and their ATK. With several Attack targets, hit the LOWEST-ATK one. Guardian Veil stops destruction but NOT battle damage; after it fires stop attacking into the ward (`wards`).
13. Shadow Assassin (Recall) is a good trap probe. Knight's Challenge needs ANOTHER Knight. Battle Mage: ping first, THEN sacrifice it; with an empty enemy field attacking directly beats the ping.
14. Sacrificing a Dragon Egg or a Page does NOT trigger its Destroyed.
15. Gust: choose:p0:<slot> = opponent's set cards, p0:env = their Environment. Use it BEFORE an all-in or to kill an engine.
16. Flying monsters attack directly while the opponent has non-Taunt monsters. Water Level: a rise Recalls monsters with DEF below the new level (not a destroy, no damage, but the field empties). It recedes at the end of a turn with no raise, so a Thuy Tinh/Van Lang deck keeps it at 5 on its own turn: only DEF 5+ monsters stay.
17. Blood Resurrection (5 HP per revive, no Battle that turn) can revive fodder.
18. Each player has only 3 Spell/Trap slots shared by traps, continuous spells, equips and equips on the opponent's monsters (Golden Headband). When full, no equip/trap can be cast: do not park low-value continuous spells there.

B. Reading the opponent
19. The AI usually attacks when it wins on the numbers, targets the weakest monster, and goes passive when behind. A losing AI stalls and sets traps. Check spell/trap slots before an all-in. It leaves weak monsters in Attack stance, which gives lethal ATK differences. With my field empty it attacks directly with everything and finds exact lethal.

C. Winning plans that worked
20. FASTEST (7-8 turns): every turn summon one 4-6 ATK monster and attack every turn.
21. Before an all-in, total: kill damage + Slay 2 + direct hits + auras + extra attacks vs HP.
22. Unknown set trap eats the first attack: probe with the least valuable or a Recall monster. Set traps in Main 2 after attacking. Fire my Guardian Veil when a key piece is attacked.

D. Mistakes to avoid
23. PASSIVITY lost 4 games (game 16: passed turns 10-17 while the AI built an engine). When walled, use direct damage / pings / tempo; kill engine pieces (Squire/Egg/Matriarch/Drummer/Whelp/Hung King) early.
24. Keep at least 2 monsters on the field and a cheap fodder body for Elite/Dark Knight/Sun Wukong sacrifices. Never end a turn with an EMPTY field when the opponent has big attackers. Before end_turn, total the opponent's max damage (doubles, Flying, pings, Crossbow, equips) against my HP plus heals.
25. Fodder with ATK/DEF 5 or less cannot stop ATK 8-12 attackers; if damage per turn >= my HP I need a real answer (Binding Roots, Labyrinth, kill it now, Cataclysm) BEFORE it arrives, not after.
26. Keep HP as a resource but do not waste it early: later turns often need every point (game 16 ended exactly at lethal after I took 4 for nothing).
27. With no ATK 4+ monster in the first 3 turns: dig, keep a high-DEF Taunt, kill Squire/Page as soon as they appear.
28. Compare deck sizes each turn; AI Offering draw loops can deck the AI out, but only win that race if I stay above lethal.
29. Never name hidden cards (hand, set traps, deck contents) in `reason` or commentary; the opponent reads everything.