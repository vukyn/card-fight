import { describe, expect, it } from "vitest";
import { STICK_SLACK, atBottom } from "./useStickToBottom";

describe("atBottom", () => {
	it("is true at the very bottom", () => {
		expect(atBottom({ scrollTop: 600, clientHeight: 400, scrollHeight: 1000 })).toBe(true);
	});
	it("is true within the slack", () => {
		expect(atBottom({ scrollTop: 600 - STICK_SLACK, clientHeight: 400, scrollHeight: 1000 })).toBe(true);
	});
	it("is false once the reader scrolled up past the slack", () => {
		expect(atBottom({ scrollTop: 600 - STICK_SLACK - 1, clientHeight: 400, scrollHeight: 1000 })).toBe(false);
	});
	it("is true when the content fits", () => {
		expect(atBottom({ scrollTop: 0, clientHeight: 400, scrollHeight: 300 })).toBe(true);
	});
});
