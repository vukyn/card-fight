"use client";

import { useCallback, useEffect, useReducer, useRef, useState } from "react";
import { checkSession as defaultCheckSession } from "@/apis";
import type { ServerMsg } from "@/types";
import { createMatchSocket, initialLink, initialMatchState, pairer, reduceMatch, trackLink, type LinkState, type MatchState } from "@/utils";
import { useReplay } from "./useReplay";

export interface UseMatchDeps {
	/** Swapped for a fake transport in stories. */
	socket?: typeof createMatchSocket;
	/** Replay pace per step. */
	stepMs?: number;
	/**
	 * Run on every dropped connection (WEB-013): a WebSocket refused with 401 (logged out in
	 * another tab, the session expired) only looks like a failed socket, so the session is asked
	 * for directly; when it is gone the app drops to the login screen. Swapped in stories.
	 */
	checkSession?: () => Promise<unknown>;
}

/**
 * One live match: the socket, the server's state, the reconnect watch and the replay of Claude's
 * moves. Every snapshot (first connect and each reconnect) replaces the state and restarts the
 * replay; entries are paired with the state that follows them, never across a reconnect.
 */
export function useMatch(id: string, deps: UseMatchDeps = {}) {
	const { socket: factory = createMatchSocket, stepMs, checkSession = defaultCheckSession } = deps;
	const [match, dispatch] = useReducer(reduceMatch, initialMatchState);
	const [link, setLink] = useState<LinkState>(initialLink);
	const replay = useReplay(stepMs);
	const { push, reset } = replay;
	const socketRef = useRef<ReturnType<typeof createMatchSocket> | null>(null);
	// A ref, not an effect dependency: a new function per render must not reconnect the socket.
	const checkSessionRef = useRef(checkSession);
	useEffect(() => {
		checkSessionRef.current = checkSession;
	}, [checkSession]);

	useEffect(() => {
		let pair = pairer();
		let linkState = initialLink;
		const onMessage = (message: ServerMsg) => {
			dispatch(message);
			if (message.type === "snapshot") {
				pair = pairer();
				reset({ view: message.view, legal: message.legal, log: message.entries });
				return;
			}
			const step = pair(message);
			if (step) push(step);
		};
		const socket = factory(id, onMessage, (connection) => {
			// Entries buffered before a drop belong to a state that will never arrive.
			if (connection !== "open") pair = pairer();
			if (connection === "lost") void checkSessionRef.current();
			linkState = trackLink(linkState, connection);
			setLink(linkState);
			if (linkState.status === "gone") socketRef.current?.close();
		});
		socketRef.current = socket;
		if (linkState.status === "gone") socket.close();
		return () => {
			socket.close();
			if (socketRef.current === socket) socketRef.current = null;
		};
	}, [id, factory, push, reset]);

	const play = useCallback((actionId: string) => socketRef.current?.send({ type: "play", action_id: actionId }), []);
	const restart = useCallback(() => socketRef.current?.send({ type: "restart_agent" }), []);
	// Banter chat goes to the chat Claude only; the server refuses a line while the chat is locked.
	const sendChat = useCallback((text: string) => socketRef.current?.send({ type: "chat", text }), []);
	const setChatEnabled = useCallback((on: boolean) => socketRef.current?.send({ type: "chat_enabled", on }), []);

	const connection = link.status === "open" ? "open" : link.status === "connecting" ? "connecting" : "lost";
	const state: MatchState = { ...match, connection };
	return { state, play, restart, sendChat, setChatEnabled, link: link.status, gone: link.status === "gone", replay };
}
