import { describe, expect, it } from "vitest";
import type { Card } from "../types/game";
import { effectiveFlying } from "./effectiveFlying";

const card = (flying?: boolean): Card => ({ id: "x", name: "X", atk: 1, def: 1, ...(flying && { flying }) });

describe("effectiveFlying", () => {
	it("is false when the card has none and nothing is granted", () => {
		expect(effectiveFlying({ card: card() })).toBe(false);
	});
	it("is true for a printed Bay", () => {
		expect(effectiveFlying({ card: card(true) })).toBe(true);
	});
	it("is true when an equip grants it", () => {
		expect(effectiveFlying({ card: card(), flying_granted: true })).toBe(true);
	});
});
