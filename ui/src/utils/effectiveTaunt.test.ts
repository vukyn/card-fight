import { describe, expect, it } from "vitest";
import type { Card } from "../types/game";
import { effectiveTaunt } from "./effectiveTaunt";

const card = (taunt?: boolean): Card => ({ id: "x", name: "X", atk: 1, def: 1, ...(taunt && { taunt }) });

describe("effectiveTaunt", () => {
	it("is false when the card has none and nothing is granted", () => {
		expect(effectiveTaunt({ card: card() })).toBe(false);
	});
	it("is true for a printed Khiêu khích", () => {
		expect(effectiveTaunt({ card: card(true) })).toBe(true);
	});
	it("is true when an equip grants it", () => {
		expect(effectiveTaunt({ card: card(), taunt_granted: true })).toBe(true);
	});
	it("is true when both apply", () => {
		expect(effectiveTaunt({ card: card(true), taunt_granted: true })).toBe(true);
	});
});
