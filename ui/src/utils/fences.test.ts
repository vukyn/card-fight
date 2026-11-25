import { describe, expect, it } from "vitest";
import { splitFences } from "./fences";

describe("splitFences", () => {
	it("splits text, code, text and drops the language tag", () => {
		const input = "Intro line\n\n```lua\nlocal a = 1\nreturn a\n```\n\nOutro";
		expect(splitFences(input)).toEqual([
			{ kind: "text", body: "Intro line" },
			{ kind: "code", body: "local a = 1\nreturn a" },
			{ kind: "text", body: "Outro" },
		]);
	});

	it("handles two code blocks and a bare fence", () => {
		const input = "```\none\n```\n```text\ntwo\n```";
		expect(splitFences(input)).toEqual([
			{ kind: "code", body: "one" },
			{ kind: "code", body: "two" },
		]);
	});

	it("keeps plain text as one text part", () => {
		expect(splitFences("just words\nmore")).toEqual([{ kind: "text", body: "just words\nmore" }]);
	});

	it("an unclosed fence is one text part, never a crash", () => {
		const input = "```lua\nlocal a = 1";
		expect(splitFences(input)).toEqual([{ kind: "text", body: input }]);
		expect(splitFences("Before\n```\nopen")).toEqual([{ kind: "text", body: "Before\n```\nopen" }]);
	});

	it("an empty input has no parts", () => {
		expect(splitFences("")).toEqual([]);
	});
});
