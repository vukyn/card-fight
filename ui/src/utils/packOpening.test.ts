import { afterEach, describe, expect, it } from "vitest";
import { setUiLanguage } from "@/i18n";
import { errorText } from "@/i18n/errors";
import type { PackPull } from "@/types";
import { enterFlip, INITIAL_OPENING, openingReducer, parsePulls, type OpeningState } from "./packOpening";

const PULLS: PackPull[] = [
	{ id: "a", printing: "normal", rarity: "common" },
	{ id: "b", printing: "foil", rarity: "rare" },
	{ id: "c", printing: "normal", rarity: "legendary" },
];

const revealing = (flipped = [false, false, false], cursor = 0): OpeningState => ({ step: "revealing", pulls: PULLS, flipped, cursor });

describe("openingReducer", () => {
	it("tear moves ready to tearing", () => {
		expect(openingReducer(INITIAL_OPENING, { type: "tear" }).step).toBe("tearing");
	});

	it("tear while tearing is ignored", () => {
		const tearing = openingReducer(INITIAL_OPENING, { type: "tear" });
		expect(openingReducer(tearing, { type: "tear" })).toBe(tearing);
	});

	it("opened moves to dealing with all cards face down", () => {
		const tearing = openingReducer(INITIAL_OPENING, { type: "tear" });
		const dealing = openingReducer(tearing, { type: "opened", pulls: PULLS });
		expect(dealing.step).toBe("dealing");
		expect(dealing.pulls).toEqual(PULLS);
		expect(dealing.flipped).toEqual([false, false, false]);
		expect(dealing.cursor).toBe(0);
		expect(openingReducer(dealing, { type: "dealt" }).step).toBe("revealing");
	});

	it("flip without index flips first face-down", () => {
		const next = openingReducer(revealing([true, false, false]), { type: "flip" });
		expect(next.flipped).toEqual([true, true, false]);
		expect(next.cursor).toBe(1);
		expect(next.step).toBe("revealing");
		expect(openingReducer(revealing(), { type: "flip", index: 2 }).flipped).toEqual([false, false, true]);
	});

	it("flip on the last face-up card is a no-op", () => {
		const state = revealing([false, false, true], 2);
		expect(openingReducer(state, { type: "flip", index: 2 })).toBe(state);
		expect(openingReducer(state, { type: "flip", index: 7 })).toBe(state);
	});

	it("last flip moves to overview", () => {
		const next = openingReducer(revealing([true, false, true]), { type: "flip" });
		expect(next.step).toBe("overview");
		expect(next.flipped).toEqual([true, true, true]);
	});

	it("flipAll flips every card and moves to overview", () => {
		const next = openingReducer(revealing([false, true, false]), { type: "flipAll" });
		expect(next.step).toBe("overview");
		expect(next.flipped).toEqual([true, true, true]);
	});

	it("flipAll when all flipped is a no-op", () => {
		const overview = openingReducer(revealing(), { type: "flipAll" });
		expect(openingReducer(overview, { type: "flipAll" })).toBe(overview);
		expect(openingReducer(overview, { type: "flip" })).toBe(overview);
	});

	it("move clamps", () => {
		const left = openingReducer(revealing(), { type: "move", delta: -1 });
		expect(left.cursor).toBe(0);
		let state = revealing();
		for (let step = 0; step < 5; step++) state = openingReducer(state, { type: "move", delta: 1 });
		expect(state.cursor).toBe(2);
	});

	it("moveRow walks the overview grid by rows", () => {
		// Five cards in rows of 3: [0 1 2] / [3 4].
		const five = Array.from({ length: 5 }, (_, at) => PULLS[at % PULLS.length]);
		const overview = (cursor: number): OpeningState => ({ step: "overview", pulls: five, flipped: five.map(() => true), cursor });
		expect(openingReducer(overview(1), { type: "moveRow", delta: 1 }).cursor).toBe(4);
		// The row below is shorter: down from the last column lands on the last card.
		expect(openingReducer(overview(2), { type: "moveRow", delta: 1 }).cursor).toBe(4);
		expect(openingReducer(overview(4), { type: "moveRow", delta: -1 }).cursor).toBe(1);
		// No row above or below: the same state object.
		const top = overview(0);
		expect(openingReducer(top, { type: "moveRow", delta: -1 })).toBe(top);
		const bottom = overview(3);
		expect(openingReducer(bottom, { type: "moveRow", delta: 1 })).toBe(bottom);
		// The reveal is one row: up/down change nothing there.
		const reveal = revealing();
		expect(openingReducer(reveal, { type: "moveRow", delta: 1 })).toBe(reveal);
	});

	it("failed moves to error with retry", () => {
		const tearing = openingReducer(INITIAL_OPENING, { type: "tear" });
		const error = openingReducer(tearing, { type: "failed", error: "Mất kết nối" });
		expect(error.step).toBe("error");
		expect(error.error).toBe("Mất kết nối");
		// An empty pack is a failure too, never a reveal with nothing to flip.
		expect(openingReducer(tearing, { type: "opened", pulls: [] }).step).toBe("error");
	});

	it("retry moves error to tearing", () => {
		const error = openingReducer(openingReducer(INITIAL_OPENING, { type: "tear" }), { type: "failed", error: "x" });
		const retried = openingReducer(error, { type: "retry" });
		expect(retried.step).toBe("tearing");
		expect(retried.error).toBeUndefined();
		expect(openingReducer(retried, { type: "retry" })).toBe(retried);
	});

	it("next resets", () => {
		const overview = openingReducer(revealing(), { type: "flipAll" });
		expect(openingReducer(overview, { type: "next" })).toEqual(INITIAL_OPENING);
		// Mid-reveal there is no next: the pack must be finished first.
		const mid = revealing();
		expect(openingReducer(mid, { type: "next" })).toBe(mid);
	});

	it("two consecutive Enters flip two cards", () => {
		let state = revealing();
		state = openingReducer(state, enterFlip(state));
		state = openingReducer(state, enterFlip(state));
		expect(state.flipped).toEqual([true, true, false]);
		// With the cursor moved onto a face-down card, Enter flips that one instead.
		state = openingReducer(revealing([true, false, false], 2), enterFlip(revealing([true, false, false], 2)));
		expect(state.flipped).toEqual([true, false, true]);
	});

	it("opened with a malformed body fails instead of throwing", () => {
		const tearing = openingReducer(INITIAL_OPENING, { type: "tear" });
		const broken = openingReducer(tearing, { type: "opened", pulls: undefined as unknown as never });
		expect(broken.step).toBe("error");
		expect(broken.error).toBeTruthy();
	});
});

describe("parsePulls", () => {
	it("accepts a well-formed list", () => {
		expect(parsePulls(PULLS)).toEqual(PULLS);
	});

	it("rejects a malformed body", () => {
		for (const body of [undefined, null, {}, "x", [{ id: "a" }], [{ id: 1, printing: "normal", rarity: "common" }]]) {
			expect(() => parsePulls(body)).toThrow();
		}
	});
});

describe("opening error texts", () => {
	afterEach(() => setUiLanguage("vi"));

	it("an empty pack keeps its problem and reads in the language of the moment", () => {
		const opened = openingReducer(openingReducer(INITIAL_OPENING, { type: "tear" }), { type: "opened", pulls: [] });
		expect(opened.error).toEqual({ code: "pack_empty", params: {} });
		expect(errorText(opened.error)).toBe("Gói không có lá nào");
		setUiLanguage("en");
		expect(errorText(opened.error)).toBe("The pack has no cards");
	});

	it("a malformed answer keeps its code and reads in the language of the moment", () => {
		const failure = (() => {
			try {
				parsePulls("nope");
			} catch (error) {
				return error;
			}
		})();
		expect(errorText(failure)).toBe("Máy chủ trả về dữ liệu không hợp lệ");
		setUiLanguage("en");
		expect(errorText(failure)).toBe("The server returned invalid data");
	});

	it("a malformed answer in the reducer follows the language too", () => {
		const broken = openingReducer(openingReducer(INITIAL_OPENING, { type: "tear" }), { type: "opened", pulls: "x" as never });
		setUiLanguage("en");
		expect(errorText(broken.error)).toBe("The server returned invalid data");
	});
});
