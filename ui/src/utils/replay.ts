import type { Action, GameEvent, PlayerId, PlayerView, ServerMsg } from "@/types";

/** One `entries` message plus the `state` right after it. */
export interface Step {
	entries: GameEvent[];
	view: PlayerView;
	legal: Action[];
	/** The view shown just before this step; set when the step is queued (arrow lookups). */
	before?: PlayerView;
}

export interface ReplayState {
	shown: { view?: PlayerView; legal: Action[]; log: GameEvent[] };
	queue: Step[];
	/** The step most recently ticked into view; its agent move (`replayMarks`) drives the table's bubble. */
	current?: Step;
	/** The step most recently put on screen by any path (at once, tick, flush: its last step); the board animates it. */
	lastApplied?: Step;
}

export type ReplayAction =
	| { type: "step"; step: Step; agentSeat: PlayerId }
	| { type: "tick" }
	| { type: "skip" }
	| { type: "snapshot"; view: PlayerView; legal: Action[]; log: GameEvent[] };

export const initialReplayState: ReplayState = { shown: { legal: [], log: [] }, queue: [] };

function apply(shown: ReplayState["shown"], step: Step): ReplayState["shown"] {
	return { view: step.view, legal: step.legal, log: [...shown.log, ...step.entries] };
}

/** Event types that are a real move of the agent (ending the turn is not one). */
export const AGENT_MOVES: ReadonlySet<string> = new Set(["summon", "change_stance", "attack", "to_battle", "end_battle", "discard", "cast", "set"]);

/** A real agent move: an effect stance change (`detail` "effect", e.g. Fifty Up, Fifty Down) is the spell's, not a move. */
export function isAgentMove(entry: GameEvent): boolean {
	return AGENT_MOVES.has(entry.type) && !(entry.type === "change_stance" && entry.detail === "effect");
}

/** Applies every step at once; `current` becomes the last flushed step holding a real agent move. */
function flush(state: ReplayState, steps: Step[], agentSeat: PlayerId): ReplayState {
	const last = [...steps].reverse().find((step) =>
		step.entries.some((entry) => entry.player === agentSeat && isAgentMove(entry)),
	);
	return { shown: steps.reduce(apply, state.shown), queue: [], current: last ?? state.current, lastApplied: steps.at(-1) };
}

/** Displays what the server sent, paced; it never derives intermediate state. */
export function replayReducer(state: ReplayState, action: ReplayAction): ReplayState {
	switch (action.type) {
		case "step": {
			const { agentSeat } = action;
			const step: Step = { ...action.step, before: state.queue.at(-1)?.view ?? state.shown.view };
			// The server sends `legal` only for the human seat: my turn, stop replaying. A legal of
			// only `choose` actions is my decision on an effect Claude's move triggered: it waits in the
			// queue, so the replay shows that move before the dialog opens.
			if (step.legal.some((entry) => entry.type !== "choose")) {
				return flush(state, [...state.queue, step], agentSeat);
			}
			const byAgent = step.entries.some((entry) => entry.player === agentSeat);
			if (!byAgent && state.queue.length === 0) {
				return { shown: apply(state.shown, step), queue: [], lastApplied: step };
			}
			return { ...state, queue: [...state.queue, step] };
		}
		case "tick": {
			const [next, ...rest] = state.queue;
			if (!next) return state;
			return { shown: apply(state.shown, next), queue: rest, current: next, lastApplied: next };
		}
		case "skip": {
			if (state.queue.length === 0) return state;
			const agentSeat = (state.queue[0].view.you === 0 ? 1 : 0) as PlayerId;
			return flush(state, state.queue, agentSeat);
		}
		case "snapshot":
			return { shown: { view: action.view, legal: action.legal, log: action.log }, queue: [] };
	}
}

/** Pairs the WS sequence into steps: entries wait for the next state; a lone state is an empty step. */
export function pairer(): (message: ServerMsg) => Step | undefined {
	let pending: GameEvent[] = [];
	return (message) => {
		if (message.type === "entries") {
			pending = [...pending, ...message.entries];
			return undefined;
		}
		if (message.type === "state") {
			const step: Step = { entries: pending, view: message.view, legal: message.legal };
			pending = [];
			return step;
		}
		return undefined;
	};
}
