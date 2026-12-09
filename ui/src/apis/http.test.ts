import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, getJson, getText } from "./http";
import { createMatch } from "./matches";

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

describe("getText errors", () => {
	it("throws ApiError with code and params from a JSON error body", async () => {
		mockFetch(404, { error: "not found", code: "not_found" });
		const failure = (await getText("/api/cards/x/art").catch((error: unknown) => error)) as ApiError;
		expect(failure).toBeInstanceOf(ApiError);
		expect(failure.status).toBe(404);
		expect(failure.code).toBe("not_found");
	});

	it("keeps the status when the body is not JSON", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => new Response("<html>", { status: 502 })));
		const failure = (await getText("/api/x").catch((error: unknown) => error)) as ApiError;
		expect(failure).toBeInstanceOf(ApiError);
		expect(failure.message).toBe("Error 502");
		expect(failure.code).toBeUndefined();
	});
});

describe("createMatch", () => {
	it("resolves a 409 as a conflict ApiError with its code", async () => {
		mockFetch(409, { error: "Một ván khác đang chạy", code: "match_running" });
		const result = await createMatch({ human_deck: "a", agent_deck: "b" });
		expect("conflict" in result && result.conflict).toBeInstanceOf(ApiError);
		expect("conflict" in result && result.conflict.code).toBe("match_running");
	});

	it("throws ApiError on another failure", async () => {
		mockFetch(400, { error: "unknown deck", code: "unknown_deck" });
		await expect(createMatch({ human_deck: "a", agent_deck: "b" })).rejects.toMatchObject({ status: 400, code: "unknown_deck" });
	});
});
