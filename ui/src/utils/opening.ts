import type { GameEvent, PlayerView } from "@/types";

export type Seat = "me" | "opponent";

/** The match opening as the log tells it: who won the coin toss, and their choice once made. */
export interface Opening {
	winner: Seat;
	order?: "first" | "second";
}

/**
 * Reads the opening from the shown view and log: undefined when the log has no `coin_toss`
 * (a match from before the setup phase). Display only; the engine tossed and recorded both.
 */
export function openingFrom(view: PlayerView, log: GameEvent[]): Opening | undefined {
	const toss = log.find((entry) => entry.type === "coin_toss");
	if (!toss) return undefined;
	const opening: Opening = { winner: toss.player === view.you ? "me" : "opponent" };
	const order = log.find((entry) => entry.type === "order");
	if (order) opening.order = order.detail === "second" ? "second" : "first";
	return opening;
}
