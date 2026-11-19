import type { Action, AgentItem, AgentState, GameEvent, PlayerView } from "@/types";
import type { Connection, ServerMsg } from "@/types";

export interface MatchState {
	view?: PlayerView;
	legal: Action[];
	log: GameEvent[];
	agent: AgentState | null;
	agentItems: AgentItem[];
	error?: string;
	connection: Connection;
}

export const initialMatchState: MatchState = {
	legal: [],
	log: [],
	agent: null,
	agentItems: [],
	connection: "connecting",
};

/** Applies one server message; the server owns every rule, this only stores what it says. */
export function reduceMatch(state: MatchState, message: ServerMsg): MatchState {
	switch (message.type) {
		case "snapshot":
			return {
				...state,
				view: message.view,
				legal: message.legal,
				log: message.entries,
				agentItems: message.agent,
				agent: message.agent_status,
				error: undefined,
			};
		case "state":
			return { ...state, view: message.view, legal: message.legal };
		case "entries":
			// A successful play clears a stale error, as the legacy client did.
			return { ...state, log: [...state.log, ...message.entries], error: undefined };
		case "agent":
			return { ...state, agentItems: [...state.agentItems, message.item] };
		case "agent_status":
			return { ...state, agent: message.status };
		case "error":
			return { ...state, error: message.message };
	}
}
