import { describe, expect, it } from "vitest";
import type { Card, CardInfo } from "@/types";
import { cardArt, collectorCode } from "./cardArt";

function info(extra: Partial<CardInfo> = {}): CardInfo {
	return {
		id: "knight",
		name: "Knight",
		atk: 5,
		def: 4,
		series: { code: "BAS", name: "Basic" },
		no: 1,
		rarity: "rare",
		printings: [
			{ style: "normal", image: "/cards/img/knight.png" },
			{ style: "foil" },
		],
		...extra,
	};
}

const catalog = { knight: info() };
const withPrinting = (printing?: Card["printing"]): Card => ({ id: "knight", name: "Knight", atk: 5, def: 4, printing });

describe("cardArt", () => {
	it("uses the card's own printing", () => {
		const art = cardArt(catalog, withPrinting("normal"));
		expect(art.style).toBe("normal");
		expect(art.image).toBe("/cards/img/knight.png");
		expect(art.info).toBe(catalog.knight);
	});

	it("unknown printing falls back to normal without art", () => {
		const art = cardArt(catalog, withPrinting("manga"));
		expect(art.style).toBe("normal");
		expect(art.image).toBeUndefined();
	});

	it("missing printing uses normal", () => {
		const art = cardArt(catalog, withPrinting(undefined));
		expect(art.style).toBe("normal");
		expect(art.image).toBe("/cards/img/knight.png");
	});

	it("never borrows another printing's image", () => {
		const art = cardArt(catalog, withPrinting("foil"));
		expect(art.style).toBe("foil");
		expect(art.image).toBeUndefined();
	});

	it("a card missing from the catalogue is normal, no art, no info", () => {
		const art = cardArt({}, withPrinting("foil"));
		expect(art).toEqual({ style: "normal", image: undefined, info: undefined });
	});
});

describe("collectorCode", () => {
	it("pads to 3 digits", () => {
		expect(collectorCode(info())).toBe("BAS-001");
		expect(collectorCode(info({ no: 42 }))).toBe("BAS-042");
		expect(collectorCode(info({ no: 1234 }))).toBe("BAS-1234");
	});
});
