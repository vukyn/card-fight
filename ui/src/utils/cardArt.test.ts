import { describe, expect, it } from "vitest";
import type { Card, CardInfo } from "@/types";
import { artCandidates, cardArt, collectorCode, thumbUrl } from "./cardArt";

// A real (non-token) catalogue entry, so the collector's code is always defined.
type RealCardInfo = Exclude<CardInfo, { token: true }>;

function info(extra: Partial<RealCardInfo> = {}): RealCardInfo {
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

// A token as GET /api/cards lists it: no series, number or rarity.
const slimeToken: CardInfo = {
	id: "slime_token",
	name: "Baby Slime",
	atk: 1,
	def: 1,
	token: true,
	printings: [
		{ style: "normal", image: "/cards/img/slime_token.webp" },
		{ style: "fullart", image: "/cards/img/slime_token.webp" },
		{ style: "colorless" },
		{ style: "manga", image: "/cards/img/slime_token_manga.webp" },
	],
};
const tokenCatalog = { ...catalog, slime_token: slimeToken };
const token = (printing?: Card["printing"]): Card => ({ id: "slime_token", name: "Baby Slime", atk: 1, def: 1, token: true, printing });

describe("cardArt for tokens", () => {
	it("token uses its own printing's art only", () => {
		const manga = cardArt(tokenCatalog, token("manga"));
		expect(manga).toEqual({ style: "manga", image: "/cards/img/slime_token_manga.webp", info: slimeToken });
		// A printing listed without art stays art-less: it never borrows the normal image.
		const colorless = cardArt(tokenCatalog, token("colorless"));
		expect(colorless.style).toBe("colorless");
		expect(colorless.image).toBeUndefined();
		// A printing the token does not have reads as normal, never borrowing that printing's art.
		const foil = cardArt(tokenCatalog, token("foil"));
		expect(foil.style).toBe("normal");
		expect(foil.image).toBeUndefined();
	});

	it("carries the printing's own focus_y, 0 included; absent stays absent", () => {
		const focused: CardInfo = { ...slimeToken, printings: [{ style: "normal", image: "/n.webp", focus_y: 0 }, { style: "manga", image: "/m.webp" }] };
		const cat = { ...catalog, slime_token: focused };
		expect(cardArt(cat, token("normal")).focusY).toBe(0);
		expect("focusY" in cardArt(cat, token("manga"))).toBe(false);
		// The fallback to normal never borrows another printing's focus.
		expect("focusY" in cardArt(cat, token("foil"))).toBe(false);
	});

	it("token missing printing falls back to normal art", () => {
		const art = cardArt(tokenCatalog, token(undefined));
		expect(art).toEqual({ style: "normal", image: "/cards/img/slime_token.webp", info: slimeToken });
	});
});

describe("collectorCode", () => {
	it("pads to 3 digits", () => {
		expect(collectorCode(info())).toBe("BAS-001");
		expect(collectorCode(info({ no: 42 }))).toBe("BAS-042");
		expect(collectorCode(info({ no: 1234 }))).toBe("BAS-1234");
	});
});

describe("thumbUrl", () => {
	it("maps a served art URL to its webp thumbnail", () => {
		expect(thumbUrl("/cards/img/knight.webp")).toBe("/cards/img/thumbs/knight.webp");
		expect(thumbUrl("/cards/img/knight.png")).toBe("/cards/img/thumbs/knight.webp");
		expect(thumbUrl("/cards/img/a.b.JPEG")).toBe("/cards/img/thumbs/a.b.webp");
	});
	it("keeps an escaped name escaped", () => {
		expect(thumbUrl("/cards/img/big%20wolf.webp")).toBe("/cards/img/thumbs/big%20wolf.webp");
	});
	it("has no thumbnail for anything else", () => {
		expect(thumbUrl(undefined)).toBeUndefined();
		expect(thumbUrl("")).toBeUndefined();
		expect(thumbUrl("/n.webp")).toBeUndefined();
		expect(thumbUrl("/cards/img/thumbs/knight.webp")).toBeUndefined();
		expect(thumbUrl("/cards/img/knight")).toBeUndefined();
		expect(thumbUrl("https://example.com/cards/img/knight.webp")).toBeUndefined();
	});
});

describe("artCandidates", () => {
	it("tries the thumbnail first, then the full art", () => {
		expect(artCandidates("/cards/img/knight.webp", true)).toEqual(["/cards/img/thumbs/knight.webp", "/cards/img/knight.webp"]);
	});
	it("is the full art alone without thumb or without a thumbnail URL", () => {
		expect(artCandidates("/cards/img/knight.webp", false)).toEqual(["/cards/img/knight.webp"]);
		expect(artCandidates("/fixtures/knight.svg", true)).toEqual(["/fixtures/knight.svg"]);
	});
	it("is empty without art", () => {
		expect(artCandidates(undefined, true)).toEqual([]);
		expect(artCandidates("", false)).toEqual([]);
	});
});
