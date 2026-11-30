import { describe, expect, it } from "vitest";
import { isCardsHash, isDecksHash, isSettingsHash, isShopHash, parseMatchHash } from "./matchHash";

describe("parseMatchHash", () => {
	it("decodes the match id", () => {
		expect(parseMatchHash("#m-1")).toBe("m-1");
		expect(parseMatchHash("#a%20b")).toBe("a b");
	});
	it("treats an empty hash as no match", () => {
		expect(parseMatchHash("")).toBeUndefined();
		expect(parseMatchHash("#")).toBeUndefined();
	});
	it("treats a malformed hash as no match instead of throwing", () => {
		expect(parseMatchHash("#%")).toBeUndefined();
		expect(parseMatchHash("#%E0%A4%A")).toBeUndefined();
	});
});

describe("shop hash", () => {
	it("#shop is not a match id", () => {
		expect(parseMatchHash("#shop")).toBeUndefined();
	});
	it("isShopHash is true only for #shop", () => {
		expect(isShopHash("#shop")).toBe(true);
		expect(isShopHash("#shop2")).toBe(false);
		expect(isShopHash("#Shop")).toBe(false);
		expect(isShopHash("shop")).toBe(false);
		expect(isShopHash("#m-1")).toBe(false);
		expect(isShopHash("")).toBe(false);
	});
});

describe("cards hash", () => {
	it("#cards is not a match id", () => {
		expect(parseMatchHash("#cards")).toBeUndefined();
	});
	it("isCardsHash is true only for #cards", () => {
		expect(isCardsHash("#cards")).toBe(true);
		expect(isCardsHash("#Cards")).toBe(false);
		expect(isCardsHash("cards")).toBe(false);
	});
	it("isDecksHash is true only for #decks, which is never a match id", () => {
		expect(isDecksHash("#decks")).toBe(true);
		expect(isDecksHash("#decks2")).toBe(false);
		expect(isDecksHash("decks")).toBe(false);
		expect(parseMatchHash("#decks")).toBeUndefined();
	});
});

describe("settings hash", () => {
	it("isSettingsHash is true only for #settings, which is never a match id", () => {
		expect(isSettingsHash("#settings")).toBe(true);
		expect(isSettingsHash("#cards")).toBe(false);
		expect(isSettingsHash("#Settings")).toBe(false);
		expect(isSettingsHash("settings")).toBe(false);
		expect(parseMatchHash("#settings")).toBeUndefined();
	});
	it("a malformed hash is still no match", () => {
		expect(isSettingsHash("#%")).toBe(false);
		expect(parseMatchHash("#%")).toBeUndefined();
	});
});
