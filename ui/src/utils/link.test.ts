import { describe, expect, it } from "vitest";
import type { Connection } from "@/types";
import { initialLink, trackLink } from "./link";

const run = (events: Connection[]) => events.reduce((state, event) => trackLink(state, event), initialLink);

describe("trackLink", () => {
	it("first connect is not a reconnect", () => {
		expect(run(["connecting"]).status).toBe("connecting");
		expect(run(["connecting", "open"]).status).toBe("open");
	});

	it("a drop after open reconnects without counting a failure", () => {
		const state = run(["connecting", "open", "lost"]);
		expect(state).toMatchObject({ status: "reconnecting", fails: 0 });
		expect(trackLink(state, "connecting").status).toBe("reconnecting");
	});

	it("three closes in a row without opening mean the match is gone", () => {
		const twice = run(["connecting", "lost", "connecting", "lost"]);
		expect(twice).toMatchObject({ status: "reconnecting", fails: 2 });
		expect(run(["connecting", "lost", "connecting", "lost", "connecting", "lost"]).status).toBe("gone");
	});

	it("an open resets the count (server restart after a live session)", () => {
		const state = run(["connecting", "lost", "connecting", "lost", "connecting", "open", "lost", "connecting", "lost"]);
		expect(state).toMatchObject({ status: "reconnecting", fails: 1 });
	});

	it("gone is final", () => {
		const gone = run(["connecting", "lost", "connecting", "lost", "connecting", "lost"]);
		expect(trackLink(gone, "open").status).toBe("gone");
	});
});
