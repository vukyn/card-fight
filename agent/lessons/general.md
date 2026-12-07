GENERAL LESSONS (32 games; g32 LOSS conceded t21 vs Lac Hong, no bodies for 5 turns; g31 WIN t20 vs Forest via two flying Wukongs; g30 LOSS conceded t10 vs Forest after a bad redraw; g29 WIN vs Knight, opponent conceded).
A. Interface / mechanics
1. hand_idx shifts after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, always pass `card` for summon/set/cast/discard. No end_turn tool: use play(action_id="end_turn"). Play ids (set:0, summon:...) are action_ids, not tools.
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slots, comma-separated>`. Non-sacrifice cards need an EMPTY slot; a full field blocks a non-sacrifice summon (only sacrifice cards can still be summoned).
3. Decisions during the opponent's turn (trap/chain windows, Slime/Pup/Page/Elite/Egg triggers): call wait_for_my_turn. After I summon, attack, cast or activate into a possible trap/chain, `play` says not your turn: call wait_for_my_turn. After each attack call wait_for_my_turn before the next action. Slime's Baby Slime: choose:summon, then slot, then defense.
4. With an opp_effect trap (Guardian Veil) every opponent spell/effect opens a chain window: choose:skip unless my monsters are threatened.
5. Losing a battle costs (ATK-DEF) HP even in Defense. On-attack penalties (Cavalier/Elf Archer/Erlang Shen -3 DEF, Huntsman -2/-2, Big Bad Wolf -4 DEF) weaken my walls.
6. Add auras when counting damage (Dragon Sanctuary, Elite +1, equips, Mi Nuong, merges, Flower-Fruit Mountain +1 ATK to JW on BOTH fields, Tang +2, Alchemy Furnace +2, Ancient Forest +1/+2, Lac Long Quan +1 to other Lac Hong). Opponent's Headband gives -2 ATK. Instant pumps (Golden Bamboo +5) can be cast in their Main 1 before attacking: assume +5 on their best attacker when judging if my monster survives.
7. ONCE-PER-TURN `activate:*` (incl. activate:env, Wukong Clone) is legal ONLY in Main 1/2, NOT in Battle: do Mountain heal / Battle Mage ping / Clone BEFORE to_battle. The Mountain heal is absent from legal at full HP.
8. A Defense-stance monster has no `attack:*` action: change stance in Main 1 before to_battle (a monster summoned on an earlier turn can flip and attack the same turn). After attacking a monster cannot switch.
9. One Normal Summon per turn. Special Summons use no summon. A Normal Summoned monster can attack at once (not turn 1). Sacrifice needs bodies on the field at the START of my turn.
10. Free spells (Wayfinding, Lucky Rummage, Peach, Gust...) use no summon. Cast dig spells first; Rummage can discard a dead card.
11. If I win the toss, choose second. (If the opponent wins the toss and picks second, I go first and skip the turn-1 draw/battle.)
12. DAMAGE RULE: excess ATK over a target's ATK is damage only when the target is in ATTACK stance; a Defense target just dies. Guardian Veil stops destruction but NOT battle damage; Warding Charm blocks damage.
13. Cuoi / Shadow Assassin (Recall) are good trap probes. Attack with the cheapest body first.
14. Sacrificing a Dragon Egg, Page or Sha does NOT trigger Destroyed.
15. Gust: the AI DOES Gust my face-down traps, face-up equips and Environment.
16. Flying monsters attack directly while the opponent has non-Taunt monsters, but cannot pass a Taunt. Water Level recalls monsters with DEF below the level.
17. Only 3 Spell/Trap slots shared by traps, continuous spells, equips and Headband. Golden Headband lock lifts as soon as Tang leaves; a merge (Hundred-Knot Bamboo) destroys the Headband on the merged-away monster.
18. OPENING REDRAW: count REAL base bodies (castable with no condition and no sacrifice). Redraw ONLY with zero real bodies; keep any hand with one solid body and a follow-up (g30 redraw was worse than keeping; g31 kept 2 Slimes + 2 traps and won; g32 kept Mage/Slime/Bajie and still starved later).
19. 72 Transformations works only on Journey West monsters (tokens and Slime are not JW) and never stops direct attacks.
20. Opponent's Forest Labyrinth locks MY attacks for 2 turns (me.attacks_locked) but costs them 3 HP per End phase; summons and stance changes still work. It expires at their End phase, so I attack again the next turn: plan lethal for then.
B. Reading the opponent
21. The AI attacks when it wins on the numbers, targets the weakest monster (Taunt first), goes passive when behind, stalls/sets traps and CONCEDES at low HP. With my field empty it attacks directly with everything and finds exact lethal. With a bait body it kills it first, then goes direct.
22. The AI fires set traps on the first attack/summon it sees (g31: two Vine Traps on Horse, then Bajie). It keeps a conditional trap until the condition is met.
23. Goblin AI: Baby Goblin pair T2 + Goblin Trap, Queen 6/5 T4, Cataclysm T6, Sealing Rune, Gust, Drummer. Forest AI: Wolf Pup T1, Ancient Forest, passive/trap-heavy or Assassin + Archer aggression (see vs-forest). Dragon/Knight/Lac Hong: see their files.
C. Winning plans
24. FASTEST: one big evasive monster (Wukong flying 10 ATK with Tang + Mountain) hitting every turn, or 2-3 solid attackers on an empty field. Build a second finisher as insurance against heals/locks.
25. Before an all-in, total damage + direct hits + auras + extra attacks vs HP, plus the opponent's heal.
26. Probe set traps with the least valuable body; do not waste Veil on tokens/cheap bodies.
27. Taunt first: kill the Taunt monster with the biggest hitter, then go direct. Kill small evolving bodies at once.
D. Mistakes to avoid
28. PASSIVITY and EMPTY FIELDS lost 10 games. Never end a turn with an empty field. Keep 2+ bodies. Fodder with ATK/DEF 5 or less cannot stop ATK 6+ attackers. Once my field is empty the AI deals 10-15 per turn: heal cannot keep pace, so protect the last body instead of trading it for 4 damage.
29. Never name hidden cards in `reason` or commentary.
30. All bodies in one fragile basket loses to a big attacker (g27 three Tangs died to a 6 ATK Queen); hold cards for a Wukong/Bajie turn. g28: with a sacrifice-2 finisher in hand keep TWO bodies alive.
31. Merge into lesson files; do not overwrite older notes.
32. Concede only when truly lost: empty field, no summonable card, opponent lethal beats my best heal (g32: 10 HP vs 15 ATK, no body = concede).