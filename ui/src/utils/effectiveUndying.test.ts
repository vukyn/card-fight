import { describe, expect, it } from "vitest";
import type { Card } from "../types/game";
import { effectiveUndying } from "./effectiveUndying";

const card = (undying?: number): Card => ({ id: "x", name: "X", atk: 1, def: 1, ...(undying !== undefined && { undying }) });

describe("effectiveUndying", () => {
	it("is 0 when the card has none and nothing is granted", () => {
		expect(effectiveUndying({ card: card() })).toBe(0);
	});
	it("adds the equip-granted bonus to the printed value", () => {
		expect(effectiveUndying({ card: card(1), undying_bonus: 1 })).toBe(2);
	});
	it("counts a bonus on a unit with no printed Bất tử", () => {
		expect(effectiveUndying({ card: card(), undying_bonus: 1 })).toBe(1);
	});
	it("treats a missing bonus as 0", () => {
		expect(effectiveUndying({ card: card(2) })).toBe(2);
	});
});
