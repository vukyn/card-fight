import type { Unit } from "../types/game";

/**
 * Whether a unit on the field counts as a Khiêu khích monster: its card's printed flag or one an
 * attached equip grants. Display only: the server decides every battle.
 */
export function effectiveTaunt(unit: Pick<Unit, "card" | "taunt_granted">): boolean {
	return !!unit.card.taunt || !!unit.taunt_granted;
}
