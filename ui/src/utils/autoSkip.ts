import type { Decision, GameEvent } from "@/types";

/**
 * A chain window (RUL-030) or third-summon window (EFX-078) that offers only `Bỏ qua`: the rule opens it whenever the opponent's hand is not
 * empty, so it says nothing about the hand and there is nothing to decide. The duel answers it at once and
 * never shows it. A window with any other option (a trap, a hand card) is never answered for you.
 */
export function isSkipOnlyChainWindow(decision: Decision | undefined): boolean {
	return (decision?.window === "chain" || decision?.window === "third_summon") && decision.options.length > 0 && decision.options.every((option) => option.id === "skip");
}

const isChainOpen = (e: GameEvent | undefined) => e?.type === "decision" && e.detail === "open" && (e.trigger === "opp_effect" || e.trigger === "opp_third_summon");

/**
 * The seqs of the log lines a skipped chain window (RUL-030) adds without changing anything: the window's
 * `open`, the `Bỏ qua` answer right after it (same seat, no reason), and the `mắt 1` chain line it opened on (a third-summon window opens on none).
 * The server skips a skip-only window inside the play that opened it, so nearly every link would otherwise add
 * three lines. Both seats see the window open on public facts only, so hiding every such pair hides nothing
 * the reader could tell apart. A timed-out skip (reason `timeout`), a skip with a reason and a deeper link stay.
 */
export function skippedChainWindowSeqs(events: readonly GameEvent[]): Set<number> {
	const hidden = new Set<number>();
	events.forEach((open, i) => {
		const answer = events[i + 1];
		if (!isChainOpen(open) || answer?.type !== "decision" || answer.detail !== "skip" || answer.player !== open.player || answer.reason) return;
		hidden.add(open.seq).add(answer.seq);
		const link = events[i - 1];
		// The third-summon window opens on no link of its own, so only a chain window takes the `mắt 1` line.
		if (open.trigger === "opp_effect" && link?.type === "chain" && link.link === 1) hidden.add(link.seq);
	});
	return hidden;
}
