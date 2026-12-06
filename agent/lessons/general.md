GENERAL LESSONS (26 games; wins incl. Knight vs Dragon/Goblin/Lac Hong, Dragon vs Forest/Knight/Goblin, JW pilgrims vs Lac Hong Crossbow t13, vs Fairy Tale t11, vs Lac Hong merge/Cuoi t20; losses: Forest x2, Knight vs Dragon, JW vs Lac Hong water t27, JW mirror x2, JW vs Fairy Tale t15, JW vs Lac Hong merge/Iron Horse t16 (g26, conceded with an empty field)).

A. Interface / mechanics
1. hand_idx shifts after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, always pass `card` for summon/set/cast/discard, do not batch dependent calls. No end_turn tool: use play(action_id="end_turn").
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slot>`. Non-sacrifice cards need an EMPTY slot.
3. Decisions during the opponent's turn (trap/chain windows, Pup/Slime/Page/Elite/Egg triggers): call wait_for_my_turn; the decision may already be open. When I summon, attack, cast or activate into a possible trap/chain, `play` says "not your turn": call wait_for_my_turn. After each attack call wait_for_my_turn before the next action. Token placement (Monkey Clone, Baby Slime) opens slot then stance decisions for me.
4. With an opp_effect trap (Guardian Veil), every opponent effect opens a chain window: choose:skip unless my monsters are threatened. The window ALSO opens when the opponent's attack-trap fires on MY attack (Poisoned Apple): chain Veil then.
5. Losing a battle costs (ATK-DEF) HP even in Defense. On-attack penalties (Cavalier / Elf Archer / Erlang Shen -3 DEF, Huntsman -2/-2, Big Bad Wolf -4 DEF) weaken my walls: subtract them first. Sealing Rune negates On Attack effects.
6. Add auras when counting damage (Dragon Sanctuary, Elite +1, equips, Mi Nuong, merges, environments like Flower-Fruit Mountain / Heavenly Palace +1 to JW on BOTH fields, Alchemy Furnace +2, Tang +2). Opponent's Headband / Magic Mirror gives negative ATK. Iron Horse (+2 ATK, Flying) on the opponent's monster makes it ignore my non-Taunt bodies; Golden Bamboo adds +5 (or +3 with equip) for one turn: count it in lethal math.
7. ONCE-PER-TURN `activate:*` (including activate:env) is legal ONLY in Main 1/2. Cast Declaration of War / Fifty Up Fifty Down / Golden Bamboo / pay Dark Knight in Main 1 before `to_battle`. Battle Mage: change stance BEFORE activating. Activating may open an opponent chain window: wait_for_my_turn.
8. A Defense-stance monster has no `attack:*` action: change stance in Main 1 before `to_battle` (once per card per turn). After attacking a monster cannot switch back.
9. One Normal Summon per turn (sacrifice summons included). Special Summons use no summon and can attack the same turn. A Normal Summoned monster can attack at once (not turn 1). After the summon is used, Main 2 offers no summon actions. Sacrifice needs bodies ON the field at the START of my turn: plan 2 turns ahead for Wukong (sac 2); one body per turn that dies each turn never gets there.
10. Free spells (Fortune Reading, Grave Calling, Lucky Rummage, Dragon Tomb, Gust, Wayfinding, Dragon Heart, Knighting Ceremony, Declaration of War, Blood Resurrection, Peach) use no summon. Cast dig spells first. Peach draws 2 with Wukong on field even at full HP.
11. If I win the toss, choose second. If the opponent chooses second, I go first (no draw, no battle on turn 1).
12. DAMAGE RULE: excess ATK over a target's ATK is damage only when the target is in ATTACK stance; a Defense target just dies. With several enemy attack-stance monsters, hit the LOWEST-ATK one. Guardian Veil stops destruction but NOT battle damage. Warding Charm blocks all damage.
13. Cuoi / Shadow Assassin (Recall) are good trap probes: attack with them FIRST. A cancelled attack means no recall. Knight's Challenge needs ANOTHER Knight.
14. Sacrificing a Dragon Egg, Page or Sha Wujing does NOT trigger Destroyed. 'Sent to Graveyard' DOES fire when discarding at end of turn.
15. Gust: choose:p0:<slot> = opponent's set cards, p0:env = their Environment. The AI DOES Gust my face-down traps.
16. Flying monsters attack directly while the opponent has non-Taunt monsters, but cannot pass a Taunt (they must target it). Nezha's extra attack kills my lone Taunt then goes direct. Water Level recalls monsters with DEF below the level. Veil / 72 do nothing with an empty field.
17. Only 3 Spell/Trap slots, shared by traps, continuous spells, equips and Headband. Golden Headband lock lifts as soon as Tang leaves. A Recalled monster cannot be re-summoned the same turn.
18. OPENING REDRAW: KEEP a hand with a real base body, even with spells. Redraw only when NO castable monster, or only Presence/Sacrifice cards. But a kept hand of Presence/Sacrifice cards plus one body is fragile (g26): when the bodies die the hand has zero legal summons.
19. 72 Transformations works only on Journey West monsters; Guardian Veil covers everything and can keep a lone sacrifice body alive.

B. Reading the opponent
20. The AI attacks when it wins on the numbers, targets the weakest monster (or my Taunt first), goes passive when behind, stalls/sets traps and CONCEDES at low HP. With my field empty it attacks directly with everything and finds exact lethal; it kills a lone Taunt then sends the rest direct. It pumps attackers with spells (Golden Bamboo) for big direct hits.
21. The AI fires set traps on the first attacks/summons it sees; attacking every turn drains them. It keeps a conditional trap until the condition is met. It sometimes skips trap windows.

C. Winning plans that worked
22. FASTEST (7-13 turns): one big evasive/high-ATK monster attacking every turn; hit an empty or Taunt-less field directly (Wukong 13 flying t7-11; Wukong 7-10 flying hit five times t12+).
23. Before an all-in, total kill damage + Slay 2 + direct hits + auras + extra attacks vs HP, plus the opponent's heal.
24. Unknown set trap eats the first attack: probe with the least valuable or a Recall monster, or Gust it. Set traps in Main 2 after attacking. Keep a Veil-type answer for the attack that matters.
25. Taunt first: kill the Taunt monster with the biggest hitter, then go direct. Go over high-DEF walls with flyers. Destroying a merged unit (Hundred-Knot Bamboo) kills both cards.

D. Mistakes to avoid
26. PASSIVITY and EMPTY FIELDS lost 6 games. When walled, use direct damage / tempo; kill engine pieces early.
27. Keep at least 2 monsters on the field and a cheap fodder body. Never end a turn with an EMPTY field when the opponent has big attackers. Before end_turn total the opponent's max damage vs my HP plus heals.
28. Fodder with ATK/DEF 5 or less cannot stop ATK 6-12 attackers. Healing 2/turn cannot replace bodies.
29. With no ATK 4+ monster in the first 3 turns: dig, keep a high-DEF Taunt. Compare deck sizes each turn.
30. Never name hidden cards in `reason` or commentary; the opponent reads everything.
31. Merge into lesson files; do not overwrite older notes (submit_lessons refuses a field much shorter than the old file).
32. Concede only when truly lost: empty field, no summonable card, opponent lethal (exact numbers) beats my best heal.
33. g26: racing with 3-ATK flyers while my defenders died one per turn lost to a faster, healing, pumped opponent. Build a 2-3 body board first, then attack.