GENERAL LESSONS (22 games: WINS Knight vs Dragon x3, Dragon vs Forest, Dragon vs Knight x2, Knight vs Goblin, Dragon vs Goblin, Knight vs Lac Hong x4, Lac Hong vs JW x2, JW vs JW t10, JW pilgrims vs Lac Hong Crossbow t13; LOSSES Forest vs Goblin, Knight vs Dragon t16, Forest vs Knight, JW vs Lac Hong t27, JW vs JW t10 (conceded), JW pilgrims vs JW demons t12 (conceded after a bad redraw)).

A. Interface / mechanics
1. hand_idx shifts after every card played or drawn. Pick actions by `card`/`name` in the latest `legal`, always pass `card` for summon/set/cast/discard, and do not batch dependent calls. There is no end_turn tool: use play(action_id="end_turn"). Only mcp__cardfight tools exist.
2. Sacrifice summon id: `summon:<hand>:<slot>:<stance>:<sacrificed slot>`. Non-sacrifice cards need an EMPTY slot (a full field blocks them, e.g. Sha Wujing).
3. Decisions during the opponent's turn (trap and chain windows, Pup/Slime/Page/Elite/Egg triggers): call wait_for_my_turn; the decision may already be open. When I summon, attack, cast or activate into a possible trap/chain, `play` says "not your turn": call wait_for_my_turn. After each attack call wait_for_my_turn before the next action. Token placement (Monkey Clone) opens slot then stance decisions for me.
4. If I hold an opp_effect trap (Guardian Veil), every opponent effect opens a chain window: choose:skip unless my monsters are threatened. An opponent chain window opening on each of my effects does not mean it has a negate; the AI usually skips.
5. Losing a battle costs (ATK-DEF) HP even in Defense. Cavalier / Elf Archer / Erlang Shen (-3 DEF) weaken Defense walls, but Sealing Rune negates On Attack effects.
6. Add auras when counting damage (Dragon Sanctuary, Elite +1, Van Lang, Lac Long Quan, equips, Mi Nuong, merges, environments like Flower-Fruit Mountain / Heavenly Palace +1 to JW on BOTH fields, Alchemy Furnace +2). The opponent's Golden Headband gives my monster negative atk_aura.
7. ONCE-PER-TURN `activate:*` (including activate:env) is legal ONLY in Main 1/2, not in Battle. Cast Declaration of War / Fifty Up Fifty Down / Golden Bamboo / pay Dark Knight in Main 1 before `to_battle`. Battle Mage: change stance BEFORE activating.
8. STANCE BEFORE BATTLE: a Defense-stance monster has no `attack:*` action. Change stance in Main 1 before `to_battle` (once per card per turn). After attacking a monster cannot switch back.
9. One Normal Summon per turn (sacrifice summons included). Special Summons use no summon and can attack the same turn. A monster Normal Summoned this turn can attack at once (not turn 1). After the summon is used, Main 2 offers no summon actions.
10. Free spells (Fortune Reading, Grave Calling, Lucky Rummage, Dragon Tomb, Gust, Wayfinding, Dragon Heart, Knighting Ceremony, Declaration of War, Blood Resurrection) use no summon. Cast dig spells first in Main 1.
11. If I win the toss, choose second. If the opponent chooses second, I go first (no draw, no battle on turn 1).
12. DAMAGE RULE: excess ATK over a target's ATK is damage only when the target is in ATTACK stance; a Defense target just dies. Each turn list ALL enemy attack-stance monsters and their ATK. With several Attack targets, hit the LOWEST-ATK one. Guardian Veil stops destruction but NOT battle damage. Warding Charm blocks all damage (the attack is wasted).
13. Shadow Assassin / Cuoi (Recall) are good trap probes: attack with them FIRST. A cancelled attack (72 Transformations) means no recall. Knight's Challenge needs ANOTHER Knight.
14. Sacrificing a Dragon Egg or a Page does NOT trigger its Destroyed. A 'Sent to Graveyard' search (Au Co) DOES fire when discarding at end of turn.
15. Gust: choose:p0:<slot> = opponent's set cards, p0:env = their Environment. The AI DOES use Gust on my face-down traps, so do not count on a set trap surviving.
16. Flying monsters attack directly while the opponent has non-Taunt monsters. If a Flying monster with an extra attack (Nezha) first kills my lone Taunt, its second attack goes DIRECT the same turn. Water Level: a rise Recalls monsters with DEF below the new level.
17. Each player has only 3 Spell/Trap slots shared by traps, continuous spells, equips and Headband.
18. Golden Headband lock lifts as soon as Tang Sanzang leaves. A Recalled/returned monster cannot be re-summoned the same turn.
19. OPENING REDRAW: cheap defenders plus one big sacrifice monster is a fine keep. A hand with ONE base body plus spells is borderline (game 21: the redraw was worse). Redraw when the hand has NO castable monster, or only Presence/Sacrifice cards (game 22: such a redraw turned into a win).
20. Recall effects (Princess Iron Fan) on the opponent's only monster/Taunt open direct attacks. Redirect traps may never open if Taunt forced the attack. Veil / 72 do nothing with an empty field.

B. Reading the opponent
21. The AI usually attacks when it wins on the numbers, targets the weakest monster, and goes passive when behind. A losing AI stalls, sets traps, and CONCEDES at low HP. With my field empty it attacks directly with everything and finds exact lethal. It kills a lone Taunt with its biggest monster and sends the rest direct. Fast JW builds (Jade Emperor / Nezha / Erlang Shen / Bull Demon King) exist: do not assume passivity. Divine Crossbow + Battle Mage chip about 5 per turn: count it in the race.
22. The AI fires its set traps (Warding Charm, Guardian Veil) on the first attacks it sees, even on a Wukong direct hit; attacking every turn drains them.

C. Winning plans that worked
23. FASTEST (7-13 turns): get one big evasive/high-ATK monster out and attack every turn; hit an empty or Taunt-less field directly.
24. Before an all-in, total: kill damage + Slay 2 + direct hits + auras + extra attacks vs HP, and add the opponent's heal per turn. Exact lethal with two flyers (12+8 vs 20) won on turn 13 when only one trap remained and it was skipped.
25. Unknown set trap eats the first attack: probe with the least valuable or a Recall monster, or Gust it first. Set traps in Main 2 after attacking.
26. Taunt first: kill the Taunt monster with the biggest hitter, then send the others direct (or next turn if flying).
27. Protect a growing monster (Saint Giong) with Guardian Veil; keep it in Defense until it is big.

D. Mistakes to avoid
28. PASSIVITY lost 4 games. When walled, use direct damage / tempo; kill engine pieces early.
29. Keep at least 2 monsters on the field and a cheap fodder body. Never end a turn with an EMPTY field when the opponent has big attackers. Before end_turn total the opponent's max damage against my HP plus heals.
30. Fodder with ATK/DEF 5 or less cannot stop ATK 7-12 attackers. Healing cannot replace bodies.
31. With no ATK 4+ monster in the first 3 turns: dig, keep a high-DEF Taunt. Compare deck sizes each turn.
32. Never name hidden cards in `reason` or commentary; the opponent reads everything.
33. Merge into lesson files; do not overwrite older notes.
34. Concede only when truly lost: empty field, no summonable card, opponent lethal beats my best heal.