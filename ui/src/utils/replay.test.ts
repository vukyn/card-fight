import { describe, expect, it } from "vitest";
import type { Action, GameEvent, PlayerView, ServerMsg } from "@/types";
import {
	initialReplayState,
	pairer,
	replayReducer,
	type ReplayState,
	type Step,
} from "./replay";

const view = (turn: number) => ({ you: 0, turn, over: false }) as unknown as PlayerView;
const action = (id: string) => ({ id }) as unknown as Action;
const event = (seq: number, player: 0 | 1) =>
	({ seq, turn: 1, player, type: "summon" }) as GameEvent;
const agentStep = (n: number): Step => ({ entries: [event(n, 1)], view: view(n), legal: [] });
const mine = (n: number): Step => ({ entries: [event(n, 0)], view: view(n), legal: [action("a")] });

const stanceStep = (n: number, detail?: string): Step => ({
	entries: [{ seq: n, turn: 1, player: 1, type: "change_stance", detail } as GameEvent],
	view: view(n),
	legal: [],
});

const push = (s: ReplayState, step: Step) =>
	replayReducer(s, { type: "step", step, agentSeat: 1 });

describe("replayReducer", () => {
	it("an effect stance change is not paced as an agent move", () => {
		const flushed = (step: Step) => replayReducer(push(initialReplayState, step), { type: "skip" });
		expect(flushed(stanceStep(1, "effect")).current).toBeUndefined();
		expect(flushed(stanceStep(2)).current?.entries[0].seq).toBe(2);
	});

	it("shows the agent's steps one per tick with only replayed log", () => {
		let s = initialReplayState;
		for (const n of [1, 2, 3]) s = push(s, agentStep(n));
		expect(s.queue).toHaveLength(3);
		expect(s.shown.log).toEqual([]);
		s = replayReducer(s, { type: "tick" });
		expect(s.shown.view?.turn).toBe(1);
		expect(s.shown.log.map((e) => e.seq)).toEqual([1]);
		expect(s.current?.entries[0].seq).toBe(1);
		s = replayReducer(s, { type: "tick" });
		expect(s.shown.view?.turn).toBe(2);
		expect(s.shown.log.map((e) => e.seq)).toEqual([1, 2]);
		s = replayReducer(s, { type: "tick" });
		expect(s.queue).toEqual([]);
		expect(s.shown.log.map((e) => e.seq)).toEqual([1, 2, 3]);
	});

	it("records the view shown before each queued step", () => {
		let s = replayReducer(initialReplayState, { type: "snapshot", view: view(0), legal: [], log: [] });
		s = push(s, agentStep(1));
		s = push(s, agentStep(2));
		expect(s.queue.map((x) => x.before?.turn)).toEqual([0, 1]);
		s = replayReducer(s, { type: "tick" });
		expect(s.current?.before?.turn).toBe(0);
		s = push(s, mine(3));
		expect(s.current?.before?.turn).toBe(1);
	});

	it("tick on an empty queue is a no-op", () => {
		expect(replayReducer(initialReplayState, { type: "tick" })).toEqual(initialReplayState);
	});

	it("fast-forwards when my legal arrives", () => {
		let s = initialReplayState;
		s = push(s, agentStep(1));
		s = push(s, agentStep(2));
		s = push(s, mine(3));
		expect(s.queue).toEqual([]);
		expect(s.current?.view.turn).toBe(2);
		expect(s.shown.view?.turn).toBe(3);
		expect(s.shown.legal).toHaveLength(1);
		expect(s.shown.log.map((e) => e.seq)).toEqual([1, 2, 3]);
	});

	it("queues the agent's step that opens my decision, so the dialog waits for the replay", () => {
		const choose = { id: "choose:skip", type: "choose" } as unknown as Action;
		let s = initialReplayState;
		s = push(s, agentStep(1));
		// Claude's attack destroyed my Slime: my legal is only the decision's choices.
		s = push(s, { entries: [event(2, 1)], view: view(2), legal: [choose] });
		expect(s.queue).toHaveLength(2);
		expect(s.shown.legal).toEqual([]);
		s = replayReducer(s, { type: "tick" });
		s = replayReducer(s, { type: "tick" });
		expect(s.queue).toEqual([]);
		expect(s.shown.legal).toEqual([choose]);
	});

	it("skip applies the whole queue", () => {
		let s = initialReplayState;
		s = push(s, agentStep(1));
		s = push(s, agentStep(2));
		s = replayReducer(s, { type: "skip" });
		expect(s.queue).toEqual([]);
		expect(s.shown.view?.turn).toBe(2);
		expect(s.shown.log).toHaveLength(2);
	});

	it("snapshot clears the queue and resets shown", () => {
		let s = push(initialReplayState, agentStep(1));
		s = replayReducer(s, { type: "snapshot", view: view(9), legal: [], log: [event(7, 0)] });
		expect(s.queue).toEqual([]);
		expect(s.current).toBeUndefined();
		expect(s.shown.view?.turn).toBe(9);
		expect(s.shown.log.map((e) => e.seq)).toEqual([7]);
	});

	it("applies my own step immediately when the queue is empty", () => {
		const own: Step = { entries: [event(1, 0)], view: view(1), legal: [] };
		const s = push(initialReplayState, own);
		expect(s.queue).toEqual([]);
		expect(s.shown.view?.turn).toBe(1);
		expect(s.shown.log).toHaveLength(1);
	});

	it("queues a non-agent step behind pending agent steps, keeping order", () => {
		let s = push(initialReplayState, agentStep(1));
		s = push(s, { entries: [event(2, 0)], view: view(2), legal: [] });
		expect(s.queue.map((x) => x.view.turn)).toEqual([1, 2]);
		expect(s.shown.view).toBeUndefined();
	});

	it("applies a lone state (empty entries) immediately when idle", () => {
		const s = push(initialReplayState, { entries: [], view: view(4), legal: [action("a")] });
		expect(s.shown.view?.turn).toBe(4);
		expect(s.shown.log).toEqual([]);
	});

	it("order second step is replayed: the deal with Claude's draws ends on screen", () => {
		// You chose to go second: your order, Claude goes first, the alternating deal, Claude's turn.
		const entries: GameEvent[] = [
			{ seq: 6, turn: 1, player: 0, type: "order", detail: "second" },
			{ seq: 7, turn: 1, player: 1, type: "first_player" },
			...[1, 0, 1, 0, 1, 0].map((player, index) => ({ seq: 8 + index, turn: 1, player: player as 0 | 1, type: "draw" })),
			{ seq: 14, turn: 1, player: 1, type: "turn_start" },
		];
		let s = push(initialReplayState, { entries, view: view(1), legal: [] });
		for (let i = 0; i < 3 && s.queue.length > 0; i++) s = replayReducer(s, { type: "tick" });
		expect(s.queue).toEqual([]);
		expect(s.shown.view?.turn).toBe(1);
		expect(s.shown.log.map((e) => e.seq)).toEqual(entries.map((e) => e.seq));
		expect(s.lastApplied?.entries).toBe(entries);
	});
});

const typed = (n: number, type: string, legal: Action[] = []): Step => ({
	entries: [{ seq: n, turn: 1, player: 1, type } as GameEvent],
	view: view(n),
	legal,
});

describe("replayReducer last agent move", () => {
	it("burst: current becomes the last real agent move", () => {
		let s = push(initialReplayState, typed(1, "attack"));
		s = push(s, typed(2, "summon"));
		s = push(s, typed(3, "end_turn", [action("a")]));
		expect(s.queue).toEqual([]);
		expect(s.shown.view?.turn).toBe(3);
		expect(s.current?.entries[0].type).toBe("summon");
	});

	it("keeps current when only end_turn is flushed", () => {
		let s = push(initialReplayState, typed(1, "attack"));
		s = replayReducer(s, { type: "tick" });
		const before = s.current;
		s = push(s, typed(2, "end_turn", [action("a")]));
		expect(s.current).toBe(before);
		expect(s.current?.entries[0].type).toBe("attack");
	});

	it("skip on an empty queue returns state unchanged", () => {
		let s = push(initialReplayState, typed(1, "attack"));
		s = replayReducer(s, { type: "tick" });
		expect(replayReducer(s, { type: "skip" })).toBe(s);
	});

	it("skip sets current to the last real agent move", () => {
		let s = push(initialReplayState, typed(1, "attack"));
		s = push(s, typed(2, "end_turn"));
		s = replayReducer(s, { type: "skip" });
		expect(s.queue).toEqual([]);
		expect(s.current?.entries[0].type).toBe("attack");
	});
});

describe("replayReducer lastApplied", () => {
	it("a step applied at once is lastApplied", () => {
		const own: Step = { entries: [event(1, 0)], view: view(1), legal: [] };
		const s = push(initialReplayState, own);
		expect(s.lastApplied?.view.turn).toBe(1);
		expect(s.lastApplied?.entries).toEqual(own.entries);
	});

	it("a queued step is not applied yet; a tick makes it lastApplied", () => {
		let s = push(initialReplayState, agentStep(1));
		expect(s.lastApplied).toBeUndefined();
		s = replayReducer(s, { type: "tick" });
		expect(s.lastApplied?.view.turn).toBe(1);
	});

	it("lastApplied is the last step after a flush", () => {
		let s = push(initialReplayState, agentStep(1));
		s = push(s, agentStep(2));
		s = push(s, mine(3));
		expect(s.lastApplied?.view.turn).toBe(3);
	});

	it("lastApplied is the last step after skip", () => {
		let s = push(initialReplayState, agentStep(1));
		s = push(s, agentStep(2));
		s = replayReducer(s, { type: "skip" });
		expect(s.lastApplied?.view.turn).toBe(2);
	});

	it("queuing behind a replay keeps the step shown last", () => {
		let s = push(initialReplayState, agentStep(1));
		s = replayReducer(s, { type: "tick" });
		const shown = s.lastApplied;
		s = push(s, agentStep(2));
		expect(s.lastApplied).toBe(shown);
	});

	it("snapshot animates nothing", () => {
		let s = push(initialReplayState, { entries: [event(1, 0)], view: view(1), legal: [] });
		s = replayReducer(s, { type: "snapshot", view: view(9), legal: [], log: [] });
		expect(s.lastApplied).toBeUndefined();
	});
});

describe("pairer", () => {
	const entries = (...e: GameEvent[]): ServerMsg => ({ type: "entries", entries: e });
	const state = (turn: number): ServerMsg => ({ type: "state", view: view(turn), legal: [] });

	it("buffers entries until the next state", () => {
		const next = pairer();
		expect(next(entries(event(1, 1)))).toBeUndefined();
		const step = next(state(1));
		expect(step?.entries.map((e) => e.seq)).toEqual([1]);
		expect(step?.view.turn).toBe(1);
	});

	it("merges consecutive entries messages", () => {
		const next = pairer();
		next(entries(event(1, 1)));
		next(entries(event(2, 1)));
		expect(next(state(1))?.entries).toHaveLength(2);
	});

	it("turns a lone state into an empty-entries step and does not leak entries", () => {
		const next = pairer();
		expect(next(state(1))?.entries).toEqual([]);
		next(entries(event(1, 1)));
		next(state(2));
		expect(next(state(3))?.entries).toEqual([]);
	});

	it("ignores other message types", () => {
		const next = pairer();
		expect(next({ type: "error", message: "x" })).toBeUndefined();
	});

	it("a cast is a real agent move", () => {
		let s = push(initialReplayState, typed(1, "cast"));
		s = push(s, typed(2, "end_turn"));
		s = replayReducer(s, { type: "skip" });
		expect(s.current?.entries[0].type).toBe("cast");
	});
});
