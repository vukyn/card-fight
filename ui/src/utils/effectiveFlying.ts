import type { Unit } from "../types/game";

/**
 * Whether a unit on the field has Bay: its card's printed flag (not while it is negated, EFX-080) or
 * one an attached equip grants (EFX-061). Display only: the server decides every attack.
 */
export function effectiveFlying(unit: Pick<Unit, "card" | "flying_granted" | "negated">): boolean {
	return (!unit.negated && !!unit.card.flying) || !!unit.flying_granted;
}
