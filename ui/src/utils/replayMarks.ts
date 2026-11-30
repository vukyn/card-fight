import type { CursorPos } from "@/components/duel";
import type { Card, GameEvent, Unit } from "@/types";
import { zonePos } from "./boardEffects";
import { isAgentMove, type Step } from "./replay";

export interface ReplayMarks {
	/**
	 * The agent move the bubble shows, with its reason: the step's first agent action, else its
	 * last agent entry with a reason. Undefined when the step has neither (the table then falls
	 * back to the log's last agent reason) — never the human's own event.
	 */
	event?: GameEvent;
	usedCard?: Card;
	from?: CursorPos;
	/** A slot of yours, or `"hp"` for a direct attack on you. */
	to?: CursorPos | "hp";
}

/** First slot holding a card with this id; duplicates resolve to the first match (spec 5.4). */
function slotOf(field: (Unit | null)[], id: string | undefined): number | undefined {
	if (!id) return undefined;
	const idx = field.findIndex((unit) => unit?.card.id === id);
	return idx >= 0 ? idx : undefined;
}

/**
 * Where a replayed step points. An attack is looked up in the view shown BEFORE the step (a
 * destroyed card is gone from the view after it); a summon at its event's `slot`; a stance change
 * in the step's own view, where the card now stands. Display only: a miss just draws no arrow.
 */
export function replayMarks(step: Step): ReplayMarks | undefined {
	if (step.entries.length === 0) return undefined;
	const you = step.view.you;
	const byAgent = (entry: GameEvent) => entry.player !== you;
	const event =
		step.entries.find((entry) => byAgent(entry) && (isAgentMove(entry) || entry.type === "end_turn")) ??
		[...step.entries].reverse().find((entry) => byAgent(entry) && !!entry.reason);

	// A declared attack (paused for your trap window) points the same way as the battle that may follow.
	const attack = step.entries.find((entry) => (entry.type === "attack" || entry.type === "declare") && byAgent(entry));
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

	// A field spell Claude cast points at the zone it now holds.
	const cast = step.entries.find((entry) => entry.type === "cast" && byAgent(entry) && zonePos("opponent", entry.zone) !== undefined);
	if (cast) return { event, usedCard: cast.card, from: zonePos("opponent", cast.zone) };
	// A set card stays hidden: only its zone is marked.
	const set = step.entries.find((entry) => entry.type === "set" && byAgent(entry) && zonePos("opponent", entry.zone) !== undefined);
	if (set) return { event, usedCard: undefined, from: zonePos("opponent", set.zone) };

	const used = step.entries.find((entry) => (entry.type === "summon" || (entry.type === "change_stance" && entry.detail !== "effect")) && byAgent(entry));
	// A summon names its slot; a stance change is found by card id.
	const usedIdx = used?.type === "summon" && used.slot !== undefined ? used.slot : slotOf(step.view.opponent.field, used?.card?.id);
	return {
		event,
		usedCard: used?.card,
		from: usedIdx === undefined ? undefined : { row: "oppField", idx: usedIdx },
	};
}
