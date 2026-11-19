import type { CursorPos } from "@/components/duel";
import type { Card, GameEvent, Unit } from "@/types";
import type { Step } from "./replay";

export interface ReplayMarks {
	/** The step's first event: the move the bubble shows, with its reason. */
	event: GameEvent;
	usedCard?: Card;
	from?: CursorPos;
	/** A slot of yours, or `"hp"` for a direct attack on you. */
	to?: CursorPos | "hp";
}

/** First slot holding a card with this id; duplicates resolve to the first match (spec 5.4). */
function slotOf(field: Unit[], id: string | undefined): number | undefined {
	if (!id) return undefined;
	const idx = field.findIndex((unit) => unit.card.id === id);
	return idx >= 0 ? idx : undefined;
}

/**
 * Where a replayed step points. An attack is looked up in the view shown BEFORE the step (a
 * destroyed card is gone from the view after it); a summon or stance change in the step's own
 * view, where the card now stands. Display only: a miss just draws no arrow.
 */
export function replayMarks(step: Step): ReplayMarks | undefined {
	const event = step.entries[0];
	if (!event) return undefined;
	const you = step.view.you;
	const byAgent = (entry: GameEvent) => entry.player !== you;

	const attack = step.entries.find((entry) => entry.type === "attack" && byAgent(entry));
	if (attack) {
		const prior = step.before ?? step.view;
		const fromIdx = slotOf(prior.opponent.field, attack.card?.id);
		const toIdx = slotOf(prior.me.field, attack.target?.id);
		return {
			event,
			usedCard: attack.card,
			from: fromIdx === undefined ? undefined : { row: "oppField", idx: fromIdx },
			to: attack.target ? (toIdx === undefined ? undefined : { row: "myField", idx: toIdx }) : "hp",
		};
	}

	const used = step.entries.find((entry) => (entry.type === "summon" || entry.type === "change_stance") && byAgent(entry));
	const usedIdx = slotOf(step.view.opponent.field, used?.card?.id);
	return {
		event,
		usedCard: used?.card,
		from: usedIdx === undefined ? undefined : { row: "oppField", idx: usedIdx },
	};
}
