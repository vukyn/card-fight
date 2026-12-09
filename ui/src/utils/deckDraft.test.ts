import { describe, expect, it } from "vitest";
import { clearDeckDraft, deckDraftKey, deckSnapshot, readDeckDraft, writeDeckDraft } from "./deckDraft";

class MemoryStorage {
	items = new Map<string, string>();
	getItem(key: string) {
		return this.items.get(key) ?? null;
	}
	setItem(key: string, value: string) {
		this.items.set(key, value);
	}
	removeItem(key: string) {
		this.items.delete(key);
	}
}

const broken = {
	getItem() {
		throw new Error("blocked");
	},
	setItem() {
		throw new Error("blocked");
	},
	removeItem() {
		throw new Error("blocked");
	},
} as unknown as Storage;

describe("deck drafts", () => {
	it("keys per account and deck", () => {
		expect(deckDraftKey("vu", 4)).toBe("cf:deck-draft:vu:4");
		expect(deckDraftKey("vu", undefined)).toBe("cf:deck-draft:vu:new");
	});
	it("round-trips, clears, and drops a malformed value", () => {
		const store = new MemoryStorage() as unknown as Storage;
		const draft = { name: "Rồng", cards: [{ card_id: "archer", printing: "foil" as const, count: 2 }] };
		writeDeckDraft("k", draft, store);
		expect(readDeckDraft("k", store)).toEqual(draft);
		clearDeckDraft("k", store);
		expect(readDeckDraft("k", store)).toBeUndefined();
		store.setItem("k", "{not json");
		expect(readDeckDraft("k", store)).toBeUndefined();
		store.setItem("k", JSON.stringify({ name: "x", cards: [{ card_id: 1 }] }));
		expect(readDeckDraft("k", store)).toBeUndefined();
	});
	it("never throws when storage does", () => {
		expect(() => writeDeckDraft("k", { name: "", cards: [] }, broken)).not.toThrow();
		expect(readDeckDraft("k", broken)).toBeUndefined();
		expect(() => clearDeckDraft("k", broken)).not.toThrow();
	});
});

describe("deckSnapshot", () => {
	const a = { card_id: "archer", printing: "normal" as const, count: 2 };
	const b = { card_id: "knight", printing: "normal" as const, count: 1 };
	it("ignores line order", () => {
		expect(deckSnapshot("x", [a, b])).toBe(deckSnapshot("x", [b, a]));
	});
	it("sorts by id then printing", () => {
		const normal = { card_id: "archer", printing: "normal" as const, count: 1 };
		const foil = { card_id: "archer", printing: "foil" as const, count: 1 };
		expect(deckSnapshot("x", [normal, foil])).toBe(deckSnapshot("x", [foil, normal]));
	});
	it("trims the name", () => {
		expect(deckSnapshot("  x ", [a])).toBe(deckSnapshot("x", [a]));
	});
});
