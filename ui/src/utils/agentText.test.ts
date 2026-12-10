import { readFileSync } from "node:fs";
import { join } from "node:path";
import { afterEach, describe, expect, it } from "vitest";
import { i18n, setUiLanguage } from "@/i18n";
import { HIDDEN_MARK, OPENING_SEAL_TEXT, agentText } from "./agentText";

afterEach(() => setUiLanguage("vi"));

describe("agentText", () => {
	it("vi is the identity", () => {
		expect(agentText(`Play ${HIDDEN_MARK} then ${HIDDEN_MARK}`)).toBe(`Play ${HIDDEN_MARK} then ${HIDDEN_MARK}`);
		expect(agentText(OPENING_SEAL_TEXT)).toBe(OPENING_SEAL_TEXT);
	});

	it("en replaces every hidden mark", () => {
		setUiLanguage("en");
		expect(agentText("Play [lá ẩn] then [lá ẩn]", i18n.t.bind(i18n))).toBe("Play [hidden card] then [hidden card]");
		expect(agentText("Play [lá ẩn] then [lá ẩn]")).toBe("Play [hidden card] then [hidden card]");
	});

	it("en replaces the opening seal only on equality", () => {
		setUiLanguage("en");
		expect(agentText(OPENING_SEAL_TEXT)).toBe("[Claude is choosing in the opening step]");
		expect(agentText(`${OPENING_SEAL_TEXT} more`)).toBe(`${OPENING_SEAL_TEXT} more`);
	});

	it("marks mirror the server", () => {
		const dir = join(__dirname, "../../../internal/match");
		const mask = readFileSync(join(dir, "mask.go"), "utf8");
		const match = readFileSync(join(dir, "match.go"), "utf8");
		expect(mask.match(/const HiddenMark = "([^"]*)"/)?.[1]).toBe(HIDDEN_MARK);
		expect(match.match(/const OpeningSealText = "([^"]*)"/)?.[1]).toBe(OPENING_SEAL_TEXT);
	});
});
