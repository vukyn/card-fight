import { describe, expect, it } from "vitest";
import type { Action, AgentItem, ChatLine, GameEvent, PlayerView, ServerMsg } from "@/types";
import { initialMatchState, reduceMatch, type MatchState } from "./matchState";

const view = { you: 0, turn: 1, over: false } as unknown as PlayerView;
const view2 = { you: 0, turn: 2, over: false } as unknown as PlayerView;
const action = (id: string) => ({ id }) as unknown as Action;
const event = (seq: number) => ({ seq, turn: 1, player: 0, type: "draw" }) as GameEvent;
const item = (text: string): AgentItem => ({ kind: "text", text });
const line = (seq: number, from: ChatLine["from"], text: string): ChatLine => ({ seq, from, text, turn: 1 });
const CHAT_IDLE = { on: true, busy: false, left: 3 };

const withLog = (n: number): MatchState => ({
	...initialMatchState,
	log: Array.from({ length: n }, (_, i) => event(i)),
});

describe("reduceMatch", () => {
	it("snapshot replaces the whole log instead of appending", () => {
		const next = reduceMatch(withLog(5), {
			type: "snapshot",
			view,
			legal: [action("a")],
			entries: [event(0), event(1)],
			agent: [item("x")],
			agent_status: { state: "running", exit_code: 0 },
			chat: [line(1, "me", "gg")],
			chat_status: CHAT_IDLE,
		});
		expect(next.log).toHaveLength(2);
		expect(next.agentItems).toEqual([item("x")]);
		expect(next.agent?.state).toBe("running");
		expect(next.view).toBe(view);
		expect(next.legal).toEqual([action("a")]);
		expect(next.chat).toEqual([line(1, "me", "gg")]);
		expect(next.chatStatus).toEqual(CHAT_IDLE);
	});

	it("snapshot with null agent_status clears agent and error", () => {
		const start: MatchState = { ...initialMatchState, error: "boom", agent: { state: "done", exit_code: 0 } };
		const next = reduceMatch(start, { type: "snapshot", view, legal: [], entries: [], agent: [], agent_status: null, chat: [], chat_status: CHAT_IDLE });
		expect(next.agent).toBeNull();
		expect(next.error).toBeUndefined();
	});

	it("entries appends to the log", () => {
		const next = reduceMatch(withLog(2), { type: "entries", entries: [event(2), event(3)] });
		expect(next.log.map((e) => e.seq)).toEqual([0, 1, 2, 3]);
	});

	it("a state carries the trap window's deadline, and a state without one clears it", () => {
		const open = reduceMatch(initialMatchState, { type: "state", view, legal: [], decision_deadline: 1_700_000_045_000 });
		expect(open.decisionDeadline).toBe(1_700_000_045_000);
		expect(reduceMatch(open, { type: "state", view: view2, legal: [] }).decisionDeadline).toBeUndefined();
	});

	it("state replaces view and legal, keeps the log", () => {
		const start = { ...withLog(3), view, legal: [action("a")] };
		const next = reduceMatch(start, { type: "state", view: view2, legal: [action("b")] });
		expect(next.view).toBe(view2);
		expect(next.legal).toEqual([action("b")]);
		expect(next.log).toHaveLength(3);
	});

	it("agent appends an item", () => {
		const next = reduceMatch({ ...initialMatchState, agentItems: [item("a")] }, { type: "agent", item: item("b") });
		expect(next.agentItems).toEqual([item("a"), item("b")]);
	});

	it("agent_patch replaces one item and ignores an index out of range (AGT-013)", () => {
		const start = { ...initialMatchState, agentItems: [item("a"), item("Gọi [lá ẩn]")] };
		const next = reduceMatch(start, { type: "agent_patch", index: 1, item: item("Gọi Elf Archer") });
		expect(next.agentItems).toEqual([item("a"), item("Gọi Elf Archer")]);
		expect(reduceMatch(start, { type: "agent_patch", index: 5, item: item("x") }).agentItems).toEqual(start.agentItems);
	});

	it("entry_patch replaces the reason of the entry with that seq (AGT-013)", () => {
		const start = { ...withLog(3), error: "keep" };
		start.log[1] = { ...start.log[1], reason: "giữ [lá ẩn]" };
		const next = reduceMatch(start, { type: "entry_patch", seq: 1, reason: "giữ Elf Archer" });
		expect(next.log[1].reason).toBe("giữ Elf Archer");
		expect(next.log[0]).toBe(start.log[0]);
		expect(next.error).toBe("keep");
	});

	it("agent_status replaces the agent state", () => {
		const next = reduceMatch(initialMatchState, { type: "agent_status", status: { state: "stopped", exit_code: 1 } });
		expect(next.agent).toEqual({ state: "stopped", exit_code: 1 });
	});

	it("error sets the error", () => {
		expect(reduceMatch(initialMatchState, { type: "error", message: "illegal" }).error).toBe("illegal");
	});

	it("a successful play (entries) clears a stale error", () => {
		const next = reduceMatch({ ...initialMatchState, error: "illegal" }, { type: "entries", entries: [event(0)] });
		expect(next.error).toBeUndefined();
	});

	it("starts with chat locked off and empty", () => {
		expect(initialMatchState.chat).toEqual([]);
		expect(initialMatchState.chatStatus).toEqual({ on: false, busy: false, left: 0 });
	});

	it("a reconnect snapshot replaces the chat instead of appending", () => {
		const start: MatchState = { ...initialMatchState, chat: [line(1, "me", "a"), line(2, "claude", "b"), line(3, "me", "c")] };
		const next = reduceMatch(start, { type: "snapshot", view, legal: [], entries: [], agent: [], agent_status: null, chat: [line(1, "me", "a")], chat_status: CHAT_IDLE });
		expect(next.chat).toEqual([line(1, "me", "a")]);
	});

	it("chat appends a line", () => {
		const next = reduceMatch({ ...initialMatchState, chat: [line(1, "me", "hi")] }, { type: "chat", line: line(2, "claude", "chào") });
		expect(next.chat).toEqual([line(1, "me", "hi"), line(2, "claude", "chào")]);
	});

	it("chat_status replaces the chat status", () => {
		const next = reduceMatch(initialMatchState, { type: "chat_status", on: true, busy: true, left: 2 });
		expect(next.chatStatus).toEqual({ on: true, busy: true, left: 2 });
	});

	it("does not touch connection", () => {
		const msg: ServerMsg = { type: "entries", entries: [] };
		expect(reduceMatch({ ...initialMatchState, connection: "open" }, msg).connection).toBe("open");
	});
});
