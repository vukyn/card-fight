import { describe, expect, it } from "vitest";
import { readSkin, SKIN_STORAGE_KEY, writeSkin } from "@/utils/skinStorage";

// Minimal in-memory Storage: the unit project runs in node, which has no localStorage.
function memoryStorage(initial: Record<string, string> = {}): Storage {
	const data = new Map(Object.entries(initial));
	return {
		get length() {
			return data.size;
		},
		clear: () => data.clear(),
		getItem: (key) => data.get(key) ?? null,
		key: (index) => [...data.keys()][index] ?? null,
		removeItem: (key) => void data.delete(key),
		setItem: (key, value) => void data.set(key, String(value)),
	};
}

function throwingStorage(): Storage {
	const fail = () => {
		throw new Error("storage blocked");
	};
	return { length: 0, clear: fail, getItem: fail, key: fail, removeItem: fail, setItem: fail };
}

describe("skinStorage", () => {
	it("defaults to parchment when nothing is stored", () => {
		expect(readSkin(memoryStorage())).toBe("parchment");
	});

	it("reads back a skin it wrote", () => {
		const storage = memoryStorage();
		writeSkin("fullart", storage);
		expect(storage.getItem(SKIN_STORAGE_KEY)).toBe("fullart");
		expect(readSkin(storage)).toBe("fullart");
	});

	it("falls back to parchment on an unknown value", () => {
		expect(readSkin(memoryStorage({ [SKIN_STORAGE_KEY]: "xyz" }))).toBe("parchment");
	});

	it("swallows storage errors", () => {
		const storage = throwingStorage();
		expect(readSkin(storage)).toBe("parchment");
		expect(() => writeSkin("fullart", storage)).not.toThrow();
	});

	it("uses the cardfight.skin key", () => {
		expect(SKIN_STORAGE_KEY).toBe("cardfight.skin");
	});

	it("survives a missing localStorage when no storage is passed", () => {
		// node has no window: the default-storage path must not throw either.
		expect(readSkin()).toBe("parchment");
		expect(() => writeSkin("fullart")).not.toThrow();
	});
});
