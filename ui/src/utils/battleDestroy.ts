import type { GameEvent, PlayerId } from "@/types";

/**
 * The line of a battle-destroy trap window (EFX-064): the decider's monster that just died and the monster that
 * destroyed it, read from the last `attack` and the last `destroy` of the decider's own monster (an equip's destroy carries a `zone` and is skipped) in the log.
 */
export function battleDestroyLine(log: readonly GameEvent[], decider: PlayerId): string | undefined {
	const destroy = [...log].reverse().find((entry) => entry.type === "destroy" && entry.player === decider && entry.card && !entry.zone);
	const attack = [...log].reverse().find((entry) => entry.type === "attack" && entry.card && entry.target);
	if (!destroy?.card || !attack?.card || !attack.target) return undefined;
	const killer = attack.player === decider ? attack.target : attack.card;
	return `${destroy.card.name} bị ${killer.name} phá`;
}
