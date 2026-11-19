import { describe, expect, it } from "vitest";
import { parseMatchHash } from "./matchHash";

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
