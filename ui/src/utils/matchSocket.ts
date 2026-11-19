import { ENDPOINTS } from "@/consts";
import type { ClientMsg, Connection, ServerMsg } from "@/types";

export interface MatchSocketDeps {
	WebSocket?: typeof WebSocket;
	retryMs?: number;
}

/**
 * Match WebSocket that reconnects after an unexpected close. Each (re)connect
 * makes the server send a fresh snapshot, so callers replace state from it.
 */
export function createMatchSocket(
	id: string,
	onMessage: (message: ServerMsg) => void,
	onConnection: (connection: Connection) => void,
	deps: MatchSocketDeps = {},
): { send(message: ClientMsg): void; close(): void } {
	const Impl = deps.WebSocket ?? WebSocket;
	const retryMs = deps.retryMs ?? 1000;
	const scheme = location.protocol === "https:" ? "wss" : "ws";
	const url = `${scheme}://${location.host}${ENDPOINTS.matchSocket(id)}`;
	let socket: WebSocket | null = null;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let closed = false;

	const connect = () => {
		if (closed) return;
		onConnection("connecting");
		const current = new Impl(url);
		socket = current;
		current.onopen = () => onConnection("open");
		current.onmessage = (event: MessageEvent) => {
			try {
				onMessage(JSON.parse(String(event.data)) as ServerMsg);
			} catch {
				// ignore a malformed frame
			}
		};
		current.onclose = () => {
			if (closed || socket !== current) return;
			onConnection("lost");
			// The caller may have closed the socket from its "lost" handler.
			if (closed) return;
			timer = setTimeout(connect, retryMs);
		};
	};
	connect();

	return {
		send(message) {
			if (socket && socket.readyState === 1) socket.send(JSON.stringify(message));
		},
		close() {
			closed = true;
			clearTimeout(timer);
			socket?.close();
			socket = null;
		},
	};
}
