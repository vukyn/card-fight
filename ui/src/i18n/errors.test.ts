import { afterEach, describe, expect, it } from "vitest";
import { ApiError } from "@/apis/http";
import { setUiLanguage } from "@/i18n";
import { errorText } from "./errors";

afterEach(() => setUiLanguage("vi"));

describe("errorText", () => {
	it("translates by code in vi and en", () => {
		const failure = new ApiError("x", 400, "deck_too_small", { min: 20, count: 19 });
		expect(errorText(failure)).toBe("Deck cần ít nhất 20 lá (đang có 19)");
		setUiLanguage("en");
		expect(errorText(failure)).toBe("A deck needs at least 20 cards (it has 19)");
	});

	it("unknown code falls back to error", () => {
		expect(errorText(new ApiError("server says", 400, "brand_new_code"))).toBe("server says");
	});

	it("card param resolves through nameOf", () => {
		const problem = { code: "deck_banned", params: { card: "goblin_scout" } };
		expect(errorText(problem, () => "Goblin Scout")).toContain("Goblin Scout");
		expect(errorText(problem)).toContain("goblin_scout");
	});

	it("printing param follows uiLang", () => {
		const problem = { code: "deck_not_owned", params: { card: "slime", printing: "fullart", have: 1 } };
		expect(errorText(problem)).toContain("Tràn viền");
		setUiLanguage("en");
		expect(errorText(problem)).toContain("Full Art");
	});

	it("plain Error keeps its message", () => {
		expect(errorText(new Error("plain"))).toBe("plain");
		expect(errorText("odd")).toBe("odd");
	});
});
