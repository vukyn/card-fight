import { describe, expect, it } from "vitest";
import {
	DEFAULT_SETTINGS,
	mergeSettings,
	readSettings,
	SETTINGS_STORAGE_KEY,
	type Settings,
	writeSettings,
} from "@/utils/settingsStorage";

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

describe("settingsStorage", () => {
	it("defaults to today's look when empty", () => {
		const settings = readSettings(memoryStorage());
		expect(settings).toEqual(DEFAULT_SETTINGS);
		expect(settings).toEqual({
			version: 2,
			cardNameLang: "en",
			cardTextLang: "vi",
			uiLang: "vi",
			panels: { bubble: true, agent: true, chat: true, log: true },
			agentView: "basic",
		});
	});

	it("defaults uiLang to vi", () => {
		expect(DEFAULT_SETTINGS.uiLang).toBe("vi");
		expect(readSettings(memoryStorage()).uiLang).toBe("vi");
	});

	it("reads a version-1 object with uiLang vi and keeps its fields", () => {
		const storage = memoryStorage({
			[SETTINGS_STORAGE_KEY]: JSON.stringify({ version: 1, cardNameLang: "vi", agentView: "advanced" }),
		});
		const settings = readSettings(storage);
		expect(settings.uiLang).toBe("vi");
		expect(settings.cardNameLang).toBe("vi");
		expect(settings.agentView).toBe("advanced");
		expect(settings.version).toBe(2);
	});

	it("round-trips uiLang", () => {
		const storage = memoryStorage();
		writeSettings({ ...DEFAULT_SETTINGS, uiLang: "en" }, storage);
		expect(readSettings(storage).uiLang).toBe("en");
	});

	it("falls back to vi on an invalid uiLang", () => {
		const storage = memoryStorage({ [SETTINGS_STORAGE_KEY]: JSON.stringify({ version: 2, uiLang: "fr" }) });
		expect(readSettings(storage).uiLang).toBe("vi");
	});

	it("uses the cardfight.settings key", () => {
		expect(SETTINGS_STORAGE_KEY).toBe("cardfight.settings");
	});

	it("reads back what was written", () => {
		const storage = memoryStorage();
		const saved: Settings = {
			version: 2,
			cardNameLang: "vi",
			cardTextLang: "en",
			uiLang: "en",
			panels: { bubble: false, agent: true, chat: false, log: true },
			agentView: "advanced",
		};
		expect(writeSettings(saved, storage)).toBe(true);
		expect(readSettings(storage)).toEqual(saved);
	});

	it("falls back to defaults on broken JSON", () => {
		expect(readSettings(memoryStorage({ [SETTINGS_STORAGE_KEY]: "{" }))).toEqual(DEFAULT_SETTINGS);
	});

	it("keeps valid fields and defaults the invalid ones", () => {
		const storage = memoryStorage({
			[SETTINGS_STORAGE_KEY]: JSON.stringify({ version: 1, cardNameLang: "fr", panels: { log: false } }),
		});
		const settings = readSettings(storage);
		expect(settings.cardNameLang).toBe("en");
		expect(settings.panels).toEqual({ bubble: true, agent: true, chat: true, log: false });
	});

	it("migrates the legacy agentView key", () => {
		const settings = readSettings(memoryStorage({ "cardfight.agentView": "advanced" }));
		expect(settings).toEqual({ ...DEFAULT_SETTINGS, agentView: "advanced" });
	});

	it("prefers the settings object over the legacy key", () => {
		const storage = memoryStorage({
			"cardfight.agentView": "advanced",
			[SETTINGS_STORAGE_KEY]: JSON.stringify({ version: 1, agentView: "basic" }),
		});
		expect(readSettings(storage).agentView).toBe("basic");
	});

	it("swallows storage errors", () => {
		const storage = throwingStorage();
		expect(readSettings(storage)).toEqual(DEFAULT_SETTINGS);
		expect(() => writeSettings(DEFAULT_SETTINGS, storage)).not.toThrow();
	});

	it("reports a refused write as not persisted", () => {
		expect(writeSettings(DEFAULT_SETTINGS, throwingStorage())).toBe(false);
	});

	it("survives a missing localStorage", () => {
		expect(readSettings()).toEqual(DEFAULT_SETTINGS);
		expect(() => writeSettings(DEFAULT_SETTINGS)).not.toThrow();
	});
});

describe("mergeSettings", () => {
	it("returns the same object for a no-op patch", () => {
		expect(mergeSettings(DEFAULT_SETTINGS, {})).toBe(DEFAULT_SETTINGS);
		expect(mergeSettings(DEFAULT_SETTINGS, { cardNameLang: "en", agentView: "basic" })).toBe(DEFAULT_SETTINGS);
		expect(mergeSettings(DEFAULT_SETTINGS, { panels: { ...DEFAULT_SETTINGS.panels } })).toBe(DEFAULT_SETTINGS);
	});

	it("returns the same object for a no-op uiLang patch", () => {
		expect(mergeSettings(DEFAULT_SETTINGS, { uiLang: "vi" })).toBe(DEFAULT_SETTINGS);
		expect(mergeSettings(DEFAULT_SETTINGS, { uiLang: "en" }).uiLang).toBe("en");
	});

	it("ignores undefined values", () => {
		expect(mergeSettings(DEFAULT_SETTINGS, { cardNameLang: undefined, panels: undefined })).toBe(DEFAULT_SETTINGS);
	});

	it("applies a real change without mutating the input", () => {
		const next = mergeSettings(DEFAULT_SETTINGS, { cardTextLang: "en", panels: { ...DEFAULT_SETTINGS.panels, log: false } });
		expect(next).toEqual({ ...DEFAULT_SETTINGS, cardTextLang: "en", panels: { ...DEFAULT_SETTINGS.panels, log: false } });
		expect(DEFAULT_SETTINGS.cardTextLang).toBe("vi");
		expect(DEFAULT_SETTINGS.panels.log).toBe(true);
	});
});
