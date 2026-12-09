import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, getJson } from "./http";

function mockFetch(status: number, body: unknown) {
	vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(body), { status })));
}

afterEach(() => vi.unstubAllGlobals());

describe("getJson errors", () => {
	it("getJson throws ApiError with code and params", async () => {
		mockFetch(400, { error: "Deck cần ít nhất 20 lá (đang có 19)", code: "deck_too_small", params: { min: 20, count: 19 } });
		const failure = await getJson("/api/x").catch((error: unknown) => error);
		expect(failure).toBeInstanceOf(ApiError);
		const apiError = failure as ApiError;
		expect(apiError.status).toBe(400);
		expect(apiError.code).toBe("deck_too_small");
		expect(apiError.params).toEqual({ min: 20, count: 19 });
		expect(apiError.message).toBe("Deck cần ít nhất 20 lá (đang có 19)");
	});

	it("a body without code still throws its error text", async () => {
		mockFetch(500, { error: "boom" });
		const failure = (await getJson("/api/x").catch((error: unknown) => error)) as ApiError;
		expect(failure).toBeInstanceOf(ApiError);
		expect(failure.code).toBeUndefined();
		expect(failure.message).toBe("boom");
	});
});
