import type { Action, AgentItem, AgentState, ChatLine, ChatStatus, GameEvent, PlayerView } from "@/types";
import type { Connection, ServerMsg } from "@/types";

export interface MatchState {
	view?: PlayerView;
	legal: Action[];
	log: GameEvent[];
	agent: AgentState | null;
	agentItems: AgentItem[];
	chat: ChatLine[];
	chatStatus: ChatStatus;
	error?: string;
	connection: Connection;
	/** While your trap window is open: when the server skips it for you (unix ms); absent otherwise. */
	decisionDeadline?: number;
}

export const initialMatchState: MatchState = {
	legal: [],
	log: [],
	agent: null,
	agentItems: [],
	chat: [],
	// Locked until the snapshot says otherwise.
	chatStatus: { on: false, busy: false, left: 0 },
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
				chat: message.chat ?? [],
				chatStatus: message.chat_status ?? initialMatchState.chatStatus,
				error: undefined,
				decisionDeadline: message.decision_deadline,
			};
		case "state":
			return { ...state, view: message.view, legal: message.legal, decisionDeadline: message.decision_deadline };
		case "entries":
			// A successful play clears a stale error, as the legacy client did.
			return { ...state, log: [...state.log, ...message.entries], error: undefined };
		case "agent":
			return { ...state, agentItems: [...state.agentItems, message.item] };
		case "agent_patch":
			if (message.index < 0 || message.index >= state.agentItems.length) return state;
			return { ...state, agentItems: state.agentItems.map((it, i) => (i === message.index ? message.item : it)) };
		case "entry_patch":
			return { ...state, log: state.log.map((e) => (e.seq === message.seq ? { ...e, reason: message.reason } : e)) };
		case "agent_status":
			return { ...state, agent: message.status };
		case "chat":
			return { ...state, chat: [...state.chat, message.line] };
		case "chat_status":
			return { ...state, chatStatus: { on: message.on, busy: message.busy, left: message.left } };
		case "error":
			return { ...state, error: message.message };
	}
}
