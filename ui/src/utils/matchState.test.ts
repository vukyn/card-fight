import { describe, expect, it } from "vitest";
import type { Action, AgentItem, GameEvent, PlayerView, ServerMsg } from "@/types";
import { initialMatchState, reduceMatch, type MatchState } from "./matchState";

const view = { you: 0, turn: 1, over: false } as unknown as PlayerView;
const view2 = { you: 0, turn: 2, over: false } as unknown as PlayerView;
const action = (id: string) => ({ id }) as unknown as Action;
const event = (seq: number) => ({ seq, turn: 1, player: 0, type: "draw" }) as GameEvent;
const item = (text: string): AgentItem => ({ kind: "text", text });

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
		});
		expect(next.log).toHaveLength(2);
		expect(next.agentItems).toEqual([item("x")]);
		expect(next.agent?.state).toBe("running");
		expect(next.view).toBe(view);
		expect(next.legal).toEqual([action("a")]);
	});

	it("snapshot with null agent_status clears agent and error", () => {
		const start: MatchState = { ...initialMatchState, error: "boom", agent: { state: "done", exit_code: 0 } };
		const next = reduceMatch(start, { type: "snapshot", view, legal: [], entries: [], agent: [], agent_status: null });
		expect(next.agent).toBeNull();
		expect(next.error).toBeUndefined();
	});

	it("entries appends to the log", () => {
		const next = reduceMatch(withLog(2), { type: "entries", entries: [event(2), event(3)] });
		expect(next.log.map((e) => e.seq)).toEqual([0, 1, 2, 3]);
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

	it("does not touch connection", () => {
		const msg: ServerMsg = { type: "entries", entries: [] };
		expect(reduceMatch({ ...initialMatchState, connection: "open" }, msg).connection).toBe("open");
	});
});
