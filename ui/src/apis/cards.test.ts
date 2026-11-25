import { afterEach, describe, expect, it, vi } from "vitest";
import { fetchCardArt, fetchCardScript } from "./cards";

afterEach(() => vi.unstubAllGlobals());

describe("card source fetches", () => {
	it("returns the script text and escapes the id", async () => {
		const fetchMock = vi.fn(async () => new Response("function on_destroyed() end", { status: 200, headers: { "Content-Type": "text/plain" } }));
		vi.stubGlobal("fetch", fetchMock);
		expect(await fetchCardScript("a b")).toBe("function on_destroyed() end");
		expect((fetchMock.mock.calls[0] as unknown as [string])[0]).toBe("/api/cards/a%20b/script");
	});
	it("reads the art record and throws the server's error on 404", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify({ error: "not found" }), { status: 404 })));
		await expect(fetchCardArt("x")).rejects.toThrow("not found");
	});
});
