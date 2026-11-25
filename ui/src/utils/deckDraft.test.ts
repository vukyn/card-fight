import { describe, expect, it } from "vitest";
import { clearDeckDraft, deckDraftKey, readDeckDraft, writeDeckDraft } from "./deckDraft";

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
