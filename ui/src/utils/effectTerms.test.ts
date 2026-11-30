import { describe, expect, it } from "vitest";
import { KEYWORDS } from "@/fixtures";
import { effectTerms } from "./effectTerms";

const special = KEYWORDS.find((keyword) => keyword.id === "special_summon");

const normal = KEYWORDS.find((keyword) => keyword.id === "normal_summon");

describe("effectTerms", () => {
	it("colours Thu hồi in an effect body (EFX-073)", () => {
		const parts = effectTerms("Thu hồi 1 quái của đối thủ về deck.", KEYWORDS);
		expect(parts[0]).toMatchObject({ text: "Thu hồi", keyword: { id: "recall" } });
	});
	it("colours Triệu hồi thường and Triệu hồi ĐB in one body", () => {
		const parts = effectTerms("Sau Triệu hồi thường, có thể Triệu hồi ĐB 1 Baby Slime.", KEYWORDS);
		expect(parts.filter((part) => part.keyword).map((part) => part.text)).toEqual(["Triệu hồi thường", "Triệu hồi ĐB"]);
		expect(parts.find((part) => part.text === "Triệu hồi thường")?.keyword).toEqual(normal);
		expect(parts.find((part) => part.text === "Triệu hồi ĐB")?.keyword).toEqual(special);
	});
	it("marks an in-text keyword label inside the body", () => {
		expect(effectTerms("có thể Triệu hồi ĐB 1 Baby Slime.", KEYWORDS)).toEqual([
			{ text: "có thể " },
			{ text: "Triệu hồi ĐB", keyword: special },
			{ text: " 1 Baby Slime." },
		]);
	});
	it("matches at the start and more than once", () => {
		const parts = effectTerms("Triệu hồi ĐB A, rồi Triệu hồi ĐB B", KEYWORDS);
		expect(parts.filter((part) => part.keyword).length).toBe(2);
		expect(parts[0]).toEqual({ text: "Triệu hồi ĐB", keyword: special });
	});
	it("is case-sensitive", () => {
		expect(effectTerms("triệu hồi đb 1 Baby Slime.", KEYWORDS)).toEqual([{ text: "triệu hồi đb 1 Baby Slime." }]);
	});
	it("never marks a trigger keyword's label", () => {
		expect(effectTerms("+1 ATK khi Trên sân.", KEYWORDS)).toEqual([{ text: "+1 ATK khi Trên sân." }]);
	});
	it("gives the body whole without keywords", () => {
		expect(effectTerms("Triệu hồi ĐB 1 Baby Slime.", undefined)).toEqual([{ text: "Triệu hồi ĐB 1 Baby Slime." }]);
		expect(effectTerms("", KEYWORDS)).toEqual([]);
	});
});
