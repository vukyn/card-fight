import type { Card, Stance } from "@/types";

/**
 * Example cards for the rules guide. Their numbers are fixed here (not read from the catalogue)
 * so each worked example keeps the arithmetic it was written for; the catalogue only lends art.
 */
export const EXAMPLE_CARDS = {
	eliteSwordsman: { id: "elite_swordsman", name: "Elite Swordsman", atk: 6, def: 4 },
	squire: { id: "squire", name: "Squire", atk: 3, def: 2 },
	goblinWarrior: { id: "goblin_warrior", name: "Goblin Warrior", atk: 3, def: 3 },
	wolfPup: { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2 },
	shieldBearer: { id: "shield_bearer", name: "Shield Bearer", atk: 2, def: 5 },
	slime: { id: "slime", name: "Slime", atk: 1, def: 2 },
	slimeEffect: { id: "slime", name: "Slime", atk: 1, def: 2, effects: [{ trigger: "destroyed", text: "có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1)." }] },
	goblinScout: { id: "goblin_scout", name: "Goblin Scout", atk: 2, def: 1, effects: [{ trigger: "graveyard", text: "rút 1 lá." }] },
	/**
	 * Costly examples for the summon tab: a price in monsters (Legendary Dragon's real price and effect),
	 * and a price in HP (an example only: the real Goblin Queen is free).
	 */
	sacrificeDragon: { id: "legendary_dragon", name: "Legendary Dragon", atk: 9, def: 7, cost: { sacrifice: 2 }, effects: [{ trigger: "kill", text: "+1 ATK." }] },
	presenceKing: { id: "goblin_king", name: "Goblin King", atk: 8, def: 6, cost: { presence: { name: "Goblin Queen" } } },
	bloodQueen: { id: "goblin_queen", name: "Goblin Queen", atk: 6, def: 5, cost: { hp: 5 } },
} satisfies Record<string, Card>;

/** Who a battle example's outcome hurts. */
export type Loser = "you" | "claude" | "none";

export interface BattleExample {
	key: string;
	title: string;
	attacker: Card;
	/** Absent for a direct attack on an empty field. */
	defender?: { card: Card; stance: Stance };
	/** The comparison, written out: `5 − ATK 2 = 3`. */
	math: string;
	/** What happens, in one line. */
	result: string;
	/** Which cards are destroyed: drawn crossed out. */
	destroyed: ("attacker" | "defender")[];
	loser: Loser;
}

/**
 * One example per row of the battle table (engine `resolveAttack`, docs/HowToPlay.md), always
 * with your card attacking Claude's. Written out by hand: the UI never evaluates rules.
 */
export const BATTLE_EXAMPLES: BattleExample[] = [
	{
		key: "win-attack",
		title: "Mạnh hơn quái đang Tấn công",
		attacker: EXAMPLE_CARDS.eliteSwordsman,
		defender: { card: EXAMPLE_CARDS.goblinScout, stance: "attack" },
		math: "ATK 6 − ATK 2 = 4",
		result: "Goblin Scout bị phá, đối phương mất 4 HP.",
		destroyed: ["defender"],
		loser: "claude",
	},
	{
		key: "win-defense",
		title: "Mạnh hơn quái đang Phòng thủ",
		attacker: EXAMPLE_CARDS.squire,
		defender: { card: EXAMPLE_CARDS.slime, stance: "defense" },
		math: "ATK 3 − DEF 2 = 1",
		result: "Slime bị phá, nhưng chủ của nó không mất HP (thắng quái Phòng thủ chỉ phá quái).",
		destroyed: ["defender"],
		loser: "none",
	},
	{
		key: "lose-attack",
		title: "Yếu hơn quái đang Tấn công",
		attacker: EXAMPLE_CARDS.wolfPup,
		defender: { card: EXAMPLE_CARDS.squire, stance: "attack" },
		math: "ATK 2 − ATK 3 = −1",
		result: "Wolf Pup của bạn bị phá, bạn mất 1 HP.",
		destroyed: ["attacker"],
		loser: "you",
	},
	{
		key: "lose-defense",
		title: "Yếu hơn quái đang Phòng thủ",
		attacker: EXAMPLE_CARDS.wolfPup,
		defender: { card: EXAMPLE_CARDS.shieldBearer, stance: "defense" },
		math: "ATK 2 − DEF 5 = −3",
		result: "Bạn mất 3 HP, nhưng không quái nào bị phá.",
		destroyed: [],
		loser: "you",
	},
	{
		key: "tie-attack",
		title: "Bằng nhau, cả hai Tấn công",
		attacker: EXAMPLE_CARDS.goblinWarrior,
		defender: { card: EXAMPLE_CARDS.goblinWarrior, stance: "attack" },
		math: "ATK 3 − ATK 3 = 0",
		result: "Cả hai quái bị phá, không ai mất HP.",
		destroyed: ["attacker", "defender"],
		loser: "none",
	},
	{
		key: "tie-defense",
		title: "Bằng nhau, quái kia Phòng thủ",
		attacker: EXAMPLE_CARDS.wolfPup,
		defender: { card: EXAMPLE_CARDS.slime, stance: "defense" },
		math: "ATK 2 − DEF 2 = 0",
		result: "Không có gì xảy ra.",
		destroyed: [],
		loser: "none",
	},
	{
		key: "direct",
		title: "Field đối phương trống: đánh thẳng",
		attacker: EXAMPLE_CARDS.eliteSwordsman,
		math: "ATK 6",
		result: "Đối phương mất 6 HP.",
		destroyed: [],
		loser: "claude",
	},
];
