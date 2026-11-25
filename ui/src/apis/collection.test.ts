import { afterEach, describe, expect, it, vi } from "vitest";
import { getCollection } from "./collection";

const reply = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

afterEach(() => vi.unstubAllGlobals());

describe("getCollection", () => {
	it("GETs /api/collection and returns balance and cards", async () => {
		const body = { balance: 3, cards: [{ card_id: "a", printing: "normal", count: 2 }] };
		const fetchMock = vi.fn(async () => reply(200, body));
		vi.stubGlobal("fetch", fetchMock);
		expect(await getCollection()).toEqual(body);
		expect((fetchMock.mock.calls[0] as unknown as [string])[0]).toBe("/api/collection");
	});
	it("throws on a failure", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(500, { error: "boom" })));
		await expect(getCollection()).rejects.toThrow();
	});
});
