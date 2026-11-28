import type { ChatLine, ChatStatus } from "./chat";
import type { Action, AgentItem, AgentState, GameEvent, PlayerView } from "./game";

/** Server -> UI messages; mirrors internal/server/ws.go. */
export type ServerMsg =
	| {
			type: "snapshot";
			view: PlayerView;
			legal: Action[];
			entries: GameEvent[];
			agent: AgentItem[];
			agent_status: AgentState | null;
			chat: ChatLine[];
			chat_status: ChatStatus;
			/** While your trap window is open: when the server skips it for you (unix ms). */
			decision_deadline?: number;
	  }
	| { type: "state"; view: PlayerView; legal: Action[]; decision_deadline?: number }
	| { type: "entries"; entries: GameEvent[] }
	| { type: "agent"; item: AgentItem }
	// AGT-013: an earlier reason / agent item re-masked once a hidden card name became public.
	| { type: "entry_patch"; seq: number; reason: string }
	| { type: "agent_patch"; index: number; item: AgentItem }
	| { type: "agent_status"; status: AgentState }
	| { type: "chat"; line: ChatLine }
	| ({ type: "chat_status" } & ChatStatus)
	| { type: "error"; message: string };

/** UI -> server commands. */
export type ClientMsg =
	| { type: "play"; action_id: string }
	| { type: "restart_agent" }
	// Banter chat: goes to the chat Claude only, never to the playing agent.
	| { type: "chat"; text: string }
	| { type: "chat_enabled"; on: boolean };

export type Connection = "connecting" | "open" | "lost";
