import { describe, expect, it } from "vitest";
import { fill, slot } from "./segments";
import type { Segment } from "./describeEvent";

const who: Segment = { text: "You", kind: "me" };
const card: Segment = { text: "Slime", kind: "card" };

describe("fill", () => {
	it("keeps text and slot order", () => {
		const text = `${slot("who")} drew ${slot("card")} today`;
		expect(fill(text, { who, card })).toEqual([who, { text: " drew ", kind: "plain" }, card, { text: " today", kind: "plain" }]);
	});

	it("adjacent slots leave no empty plain segment", () => {
		expect(fill(`${slot("who")}${slot("card")}`, { who, card })).toEqual([who, card]);
	});

	it("a key without slots is one plain segment", () => {
		expect(fill("Match started", {})).toEqual([{ text: "Match started", kind: "plain" }]);
		expect(fill("", {})).toEqual([]);
	});

	it("a slot used twice fills both places", () => {
		expect(fill(`${slot("card")} and ${slot("card")}`, { card }).map((segment) => segment.text)).toEqual(["Slime", " and ", "Slime"]);
	});
});
