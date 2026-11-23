import { describe, expect, it } from "vitest";
import { KEYWORDS } from "@/fixtures";
import { effectLine } from "./effectLine";

describe("effectLine", () => {
	it("prefixes the keyword label", () => {
		expect(effectLine("graveyard", "rút 1 lá.", KEYWORDS)).toBe("Xuống mộ: rút 1 lá.");
	});
	it("gives the body for an unknown trigger", () => {
		expect(effectLine("nope", "rút 1 lá.", KEYWORDS)).toBe("rút 1 lá.");
	});
	it("gives the body when keywords are undefined", () => {
		expect(effectLine("graveyard", "rút 1 lá.", undefined)).toBe("rút 1 lá.");
	});
	it("gives the body when there is no trigger", () => {
		expect(effectLine(undefined, "rút 1 lá.", KEYWORDS)).toBe("rút 1 lá.");
	});
});
