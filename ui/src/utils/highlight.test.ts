import { describe, expect, it } from "vitest";
import { highlightCode } from "./highlight";

describe("highlightCode", () => {
	it("marks Lua keywords and strings", () => {
		const html = highlightCode('function f(ctx)\n  return "x"\nend', "lua")!;
		expect(html).toContain('<span class="hljs-keyword">function</span>');
		expect(html).toContain('<span class="hljs-string">&quot;x&quot;</span>');
	});
	it("escapes markup in the source", () => {
		expect(highlightCode('-- <script>alert(1)</script>', "lua")).not.toContain("<script>");
	});
	it("returns null for an unknown or missing language", () => {
		expect(highlightCode("x", "text")).toBeNull();
		expect(highlightCode("x", undefined)).toBeNull();
	});
});
