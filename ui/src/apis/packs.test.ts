import { afterEach, describe, expect, it, vi } from "vitest";
import { openPack } from "./packs";

const reply = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

afterEach(() => vi.unstubAllGlobals());

describe("openPack", () => {
	it("POSTs {} as JSON and unwraps cards", async () => {
		const fetchMock = vi.fn(async () => reply(200, { cards: [{ id: "a", printing: "normal", rarity: "common" }] }));
		vi.stubGlobal("fetch", fetchMock);
		const cards = await openPack("base set");
		expect(cards).toEqual([{ id: "a", printing: "normal", rarity: "common" }]);
		const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe("/api/packs/base%20set/open");
		expect(init.method).toBe("POST");
		expect(new Headers(init.headers).get("Content-Type")).toBe("application/json");
		expect(init.body).toBe("{}");
	});
	it("throws the server's error", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(404, { error: "unknown pack" })));
		await expect(openPack("x")).rejects.toThrow("unknown pack");
	});
});
