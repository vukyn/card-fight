import { useCallback, useEffect, useReducer } from "react";
import type { Action, GameEvent, PlayerView } from "@/types";
import { initialReplayState, replayReducer, type Step } from "@/utils/replay";

/** Plays the agent's moves back one step per `stepMs`; fast-forwards on my turn or `skip`. */
export function useReplay(stepMs = 700) {
	const [state, dispatch] = useReducer(replayReducer, initialReplayState);
	const hasQueue = state.queue.length > 0;

	useEffect(() => {
		if (!hasQueue) return;
		const timer = setInterval(() => dispatch({ type: "tick" }), stepMs);
		return () => clearInterval(timer);
	}, [hasQueue, stepMs]);

	const push = useCallback(
		(step: Step) => dispatch({ type: "step", step, agentSeat: step.view.you === 0 ? 1 : 0 }),
		[],
	);
	const skip = useCallback(() => dispatch({ type: "skip" }), []);
	const reset = useCallback(
		(snapshot: { view: PlayerView; legal: Action[]; log: GameEvent[] }) =>
			dispatch({ type: "snapshot", ...snapshot }),
		[],
	);

	return { shown: state.shown, current: state.current, lastApplied: state.lastApplied, replaying: hasQueue, push, skip, reset };
}
