import type { Unit } from "../types/game";

/**
 * The ATK a unit has on top of its card's ATK: the stored bonus (Tiêu diệt) plus the Trên sân
 * aura the server computed for this view. Display only: the server decides every battle.
 */
export function unitBonus(unit: Pick<Unit, "atk_bonus" | "atk_aura">): number {
	return (unit.atk_bonus ?? 0) + (unit.atk_aura ?? 0);
}
