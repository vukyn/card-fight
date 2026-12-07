import type { Decision } from "@/types";

/**
 * A chain window (RUL-030) that offers only `Bỏ qua`: the rule opens it whenever the opponent's hand is not
 * empty, so it says nothing about the hand and there is nothing to decide. The duel answers it at once and
 * never shows it. A window with any other option (a trap, a hand card) is never answered for you.
 */
export function isSkipOnlyChainWindow(decision: Decision | undefined): boolean {
	return decision?.window === "chain" && decision.options.length > 0 && decision.options.every((option) => option.id === "skip");
}
