import { afterEach, describe, expect, it } from "vitest";
import { en, i18n, setUiLanguage, vi } from "@/i18n";

// A literal copy of the server's codes (internal/server/errors.go); TestErrorCodesStable pins them there.
const SERVER_ERROR_CODES = [
	"not_logged_in", "bad_credentials", "username_taken", "invalid_username", "invalid_password", "server_error",
	"bad_content_type", "body_too_large", "bad_json", "not_found", "deck_not_found", "deck_name_taken",
	"deck_bad_name", "too_many_cards", "deck_unknown_card", "deck_bad_count", "deck_no_printing", "deck_too_small",
	"deck_too_large", "deck_banned", "deck_over_limit", "deck_not_owned", "unknown_pack", "pack_coming_soon",
	"insufficient_funds", "pack_save_failed", "pack_open_failed", "collection_read_failed", "unknown_deck",
	"match_running", "review_running", "match_start_failed", "agent_start_failed",
];

function flatten(node: unknown, prefix = ""): Record<string, string> {
	const out: Record<string, string> = {};
	for (const [key, value] of Object.entries(node as Record<string, unknown>)) {
		const path = prefix ? `${prefix}.${key}` : key;
		if (typeof value === "string") out[path] = value;
		else Object.assign(out, flatten(value, path));
	}
	return out;
}

const fold = (key: string) => key.replace(/_(one|other)$/, "");
const placeholders = (text: string) => [...text.matchAll(/{{\s*(\w+)\s*}}/g)].map((match) => match[1]).sort();

const viFlat = flatten(vi);
const enFlat = flatten(en);

afterEach(() => setUiLanguage("vi"));

describe("i18n resources", () => {
	it("en and vi have the same keys", () => {
		expect([...new Set(Object.keys(enFlat).map(fold))].sort()).toEqual([...new Set(Object.keys(viFlat).map(fold))].sort());
	});

	it("every vi plural has en _one and _other", () => {
		for (const key of Object.keys(viFlat).filter((name) => name.endsWith("_other"))) {
			const base = fold(key);
			expect(enFlat, `${base}_one`).toHaveProperty(`${base}_one`);
			expect(enFlat, `${base}_other`).toHaveProperty(`${base}_other`);
		}
	});

	it("placeholders match per key", () => {
		const byBase = (flat: Record<string, string>) => {
			const out: Record<string, string[]> = {};
			for (const [key, text] of Object.entries(flat)) out[fold(key)] = [...new Set([...(out[fold(key)] ?? []), ...placeholders(text)])].sort();
			return out;
		};
		const viBase = byBase(viFlat);
		const enBase = byBase(enFlat);
		for (const base of Object.keys(viBase)) expect(enBase[base], base).toEqual(viBase[base]);
	});

	it("no empty value", () => {
		for (const flat of [viFlat, enFlat]) {
			for (const [key, text] of Object.entries(flat)) expect(text.trim(), key).not.toBe("");
		}
	});

	it("every server error code has a text", () => {
		expect(SERVER_ERROR_CODES).toHaveLength(33);
		for (const code of SERVER_ERROR_CODES) {
			expect(viFlat, code).toHaveProperty(`errors.${code}`);
			expect(enFlat, code).toHaveProperty(`errors.${code}`);
		}
	});

	it("changeLanguage switches t", () => {
		expect(i18n.t("settings.title")).toBe("Cài đặt");
		setUiLanguage("en");
		expect(i18n.t("settings.title")).toBe("Settings");
	});

	it("uiLang row reads the same in both bundles", () => {
		expect(vi.settings.uiLang).toBe("Ngôn ngữ giao diện · Interface language");
		expect(en.settings.uiLang).toBe(vi.settings.uiLang);
	});
});
