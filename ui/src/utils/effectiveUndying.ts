import type { Unit } from "../types/game";

/**
 * The Bất tử saves a unit on the field has per turn: its card's printed value (none while it is
 * negated, EFX-080) plus what an attached equip grants. Display only: the server decides every battle.
 */
export function effectiveUndying(unit: Pick<Unit, "card" | "undying_bonus" | "negated">): number {
	return (unit.negated ? 0 : (unit.card.undying ?? 0)) + (unit.undying_bonus ?? 0);
}
