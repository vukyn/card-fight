import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Connection, PlayerView, ServerMsg } from "@/types";
import { createMatchSocket } from "./matchSocket";
import { initialMatchState, reduceMatch } from "./matchState";

class FakeSocket {
	static instances: FakeSocket[] = [];
	readyState = 0;
	sent: string[] = [];
	closedByClient = false;
	onopen: (() => void) | null = null;
	onmessage: ((e: { data: string }) => void) | null = null;
	onclose: (() => void) | null = null;
	url: string;
	constructor(url: string) {
		this.url = url;
		FakeSocket.instances.push(this);
	}
	send(data: string) {
		this.sent.push(data);
	}
	close() {
		this.closedByClient = true;
		this.readyState = 3;
	}
	open() {
		this.readyState = 1;
		this.onopen?.();
	}
	receive(m: ServerMsg) {
		this.onmessage?.({ data: JSON.stringify(m) });
	}
	drop() {
		this.readyState = 3;
		this.onclose?.();
	}
}

const FakeWS = FakeSocket as unknown as typeof WebSocket;

beforeEach(() => {
	FakeSocket.instances = [];
	vi.useFakeTimers();
	vi.stubGlobal("location", { protocol: "http:", host: "127.0.0.1:5173" });
});
afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

describe("createMatchSocket", () => {
	it("connects to /ws/matches/<id> and reports connection states", () => {
		const states: Connection[] = [];
		createMatchSocket("m1", () => {}, (c) => states.push(c), { WebSocket: FakeWS });
		expect(FakeSocket.instances[0].url).toBe("ws://127.0.0.1:5173/ws/matches/m1");
		FakeSocket.instances[0].open();
		expect(states).toEqual(["connecting", "open"]);
	});

	it("does not reconnect when the caller closes it from the lost handler", () => {
		const live = createMatchSocket(
			"m1",
			() => {},
			(c) => {
				if (c === "lost") live.close();
			},
			{ WebSocket: FakeWS, retryMs: 50 },
		);
		FakeSocket.instances[0].open();
		FakeSocket.instances[0].drop();
		vi.advanceTimersByTime(500);
		expect(FakeSocket.instances).toHaveLength(1);
	});

	it("uses wss on https", () => {
		vi.stubGlobal("location", { protocol: "https:", host: "h" });
		createMatchSocket("m1", () => {}, () => {}, { WebSocket: FakeWS });
		expect(FakeSocket.instances[0].url).toBe("wss://h/ws/matches/m1");
	});

	it("sends play with the exact JSON, and nothing while not open", () => {
		const socket = createMatchSocket("m1", () => {}, () => {}, { WebSocket: FakeWS });
		socket.send({ type: "play", action_id: "x" });
		expect(FakeSocket.instances[0].sent).toEqual([]);
		FakeSocket.instances[0].open();
		socket.send({ type: "play", action_id: "x" });
		expect(FakeSocket.instances[0].sent).toEqual(['{"type":"play","action_id":"x"}']);
	});

	it("delivers parsed server messages", () => {
		const got: ServerMsg[] = [];
		createMatchSocket("m1", (m) => got.push(m), () => {}, { WebSocket: FakeWS });
		FakeSocket.instances[0].receive({ type: "error", message: "nope" });
		expect(got).toEqual([{ type: "error", message: "nope" }]);
	});

	it("abnormal close reports lost, then reconnects after retryMs", () => {
		const states: Connection[] = [];
		createMatchSocket("m1", () => {}, (c) => states.push(c), { WebSocket: FakeWS, retryMs: 500 });
		FakeSocket.instances[0].open();
		FakeSocket.instances[0].drop();
		expect(states.at(-1)).toBe("lost");
		vi.advanceTimersByTime(499);
		expect(FakeSocket.instances).toHaveLength(1);
		vi.advanceTimersByTime(1);
		expect(FakeSocket.instances).toHaveLength(2);
		expect(states.at(-1)).toBe("connecting");
	});

	it("close() stops reconnecting, including a pending retry", () => {
		const socket = createMatchSocket("m1", () => {}, () => {}, { WebSocket: FakeWS });
		FakeSocket.instances[0].open();
		FakeSocket.instances[0].drop();
		socket.close();
		vi.advanceTimersByTime(10_000);
		expect(FakeSocket.instances).toHaveLength(1);

		const second = createMatchSocket("m2", () => {}, () => {}, { WebSocket: FakeWS });
		const live = FakeSocket.instances[1];
		second.close();
		expect(live.closedByClient).toBe(true);
		live.drop();
		vi.advanceTimersByTime(10_000);
		expect(FakeSocket.instances).toHaveLength(2);
	});

	it("reconnect replaces state from snapshot", () => {
		let state = initialMatchState;
		const view = { you: 0, turn: 3, over: false } as unknown as PlayerView;
		const event = (seq: number) => ({ seq, turn: 1, player: 0 as const, type: "draw" });
		createMatchSocket("m1", (m) => (state = reduceMatch(state, m)), () => {}, { WebSocket: FakeWS, retryMs: 10 });
		const first = FakeSocket.instances[0];
		first.open();
		first.receive({ type: "snapshot", view, legal: [], entries: [event(0), event(1)], agent: [], agent_status: null, chat: [], chat_status: { on: true, busy: false, left: 3 } });
		first.receive({ type: "entries", entries: [event(2)] });
		expect(state.log).toHaveLength(3);

		first.drop();
		vi.advanceTimersByTime(10);
		const second = FakeSocket.instances[1];
		second.open();
		second.receive({ type: "snapshot", view, legal: [], entries: [event(0), event(1), event(2)], agent: [], agent_status: null, chat: [], chat_status: { on: true, busy: false, left: 3 } });
		expect(state.log).toHaveLength(3); // replaced, not 6
	});
});
