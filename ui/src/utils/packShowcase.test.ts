import { describe, expect, it } from "vitest";
import type { CardInfo, PackInfo } from "@/types";
import { packShowcase, wrapIndex } from "./packShowcase";

const art = (id: string, rarity: CardInfo["rarity"], image?: string) =>
	({ id, name: id.toUpperCase(), atk: 1, def: 1, rarity, printings: [{ style: "normal", ...(image && { image }) }] }) as unknown as CardInfo;

const pack = {
	cards: {
		common: [{ id: "c1", printings: ["normal"] }],
		rare: [{ id: "r1", printings: ["normal"] }],
		epic: [{ id: "e1", printings: ["normal"] }, { id: "e2", printings: ["normal"] }],
		legendary: [{ id: "l1", printings: ["normal"] }, { id: "l2", printings: ["normal"] }, { id: "l3", printings: ["normal"] }],
	},
} as unknown as PackInfo;

const catalog: Record<string, CardInfo> = {
	c1: art("c1", "common", "/c1.webp"),
	r1: art("r1", "rare", "/r1.webp"),
	e1: art("e1", "epic", "/e1.webp"),
	e2: art("e2", "epic", "/e2.webp"),
	l1: art("l1", "legendary", "/l1.webp"),
	l2: art("l2", "legendary"),
	l3: art("l3", "legendary", "/l3.webp"),
};

describe("packShowcase", () => {
	it("takes the rarest cards with art first, in pack order, up to the limit", () => {
		expect(packShowcase(pack, catalog, 4)).toEqual([
			{ id: "l1", name: "L1", image: "/l1.webp" },
			{ id: "l3", name: "L3", image: "/l3.webp" },
			{ id: "e1", name: "E1", image: "/e1.webp" },
			{ id: "e2", name: "E2", image: "/e2.webp" },
		]);
	});

	it("skips cards the catalogue lacks or that have no art, and returns fewer when short", () => {
		expect(packShowcase({ cards: { legendary: [{ id: "l2", printings: ["normal"] }, { id: "zz", printings: ["normal"] }] } } as unknown as PackInfo, catalog, 4)).toEqual([]);
	});

	it("survives a catalogue entry without printings (a partial catalogue)", () => {
		const partial = { l1: { id: "l1", name: "L1" } } as unknown as Record<string, CardInfo>;
		expect(packShowcase(pack, partial, 4)).toEqual([]);
	});
});

describe("wrapIndex", () => {
	it("wraps both ways and stays 0 for an empty list", () => {
		expect(wrapIndex(-1, 3)).toBe(2);
		expect(wrapIndex(3, 3)).toBe(0);
		expect(wrapIndex(1, 3)).toBe(1);
		expect(wrapIndex(5, 0)).toBe(0);
	});
});
