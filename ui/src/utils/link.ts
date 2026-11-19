import type { Connection } from "@/types";

/** Failed connects in a row (closed before ever opening) after which the match counts as gone. */
export const MAX_LINK_FAILS = 3;

export interface LinkState {
	/** What the page shows: first connect, live, a reconnect in progress, or give up. */
	status: "connecting" | "open" | "reconnecting" | "gone";
	/** Connects in a row that closed without opening. */
	fails: number;
	/** Whether the current attempt opened. */
	opened: boolean;
	/** Whether any attempt opened. */
	everOpen: boolean;
}

export const initialLink: LinkState = { status: "connecting", fails: 0, opened: false, everOpen: false };

/**
 * Follows the socket's connection events. A browser cannot see the 404 of an unknown match:
 * the socket just closes without opening, so `max` such closes in a row mean the match is gone
 * (wrong id, or the server restarted). A drop after a successful open is not a failure.
 */
export function trackLink(state: LinkState, connection: Connection, max = MAX_LINK_FAILS): LinkState {
	if (state.status === "gone") return state;
	switch (connection) {
		case "connecting":
			return { ...state, opened: false, status: state.everOpen || state.fails > 0 ? "reconnecting" : "connecting" };
		case "open":
			return { status: "open", fails: 0, opened: true, everOpen: true };
		case "lost": {
			const fails = state.opened ? 0 : state.fails + 1;
			return { ...state, fails, opened: false, status: fails >= max ? "gone" : "reconnecting" };
		}
	}
}
