import { afterEach, describe, expect, it, vi } from "vitest";
import { openPack } from "./packs";

const reply = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

afterEach(() => vi.unstubAllGlobals());

describe("openPack", () => {
	it("POSTs {} as JSON and unwraps cards", async () => {
		const fetchMock = vi.fn(async () => reply(200, { cards: [{ id: "a", printing: "normal", rarity: "common" }], balance: 7 }));
		vi.stubGlobal("fetch", fetchMock);
		const opened = await openPack("base set");
		expect(opened).toEqual({ cards: [{ id: "a", printing: "normal", rarity: "common" }], balance: 7 });
		const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe("/api/packs/base%20set/open");
		expect(init.method).toBe("POST");
		expect(new Headers(init.headers).get("Content-Type")).toBe("application/json");
		expect(init.body).toBe("{}");
	});
	it("throws the server's 402 message", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(402, { error: "Không đủ tiền để mở gói" })));
		await expect(openPack("x")).rejects.toThrow("Không đủ tiền để mở gói");
	});
	it("throws the server's error", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(404, { error: "unknown pack" })));
		await expect(openPack("x")).rejects.toThrow("unknown pack");
	});
});
