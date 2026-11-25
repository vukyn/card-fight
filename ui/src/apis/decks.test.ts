import { afterEach, describe, expect, it, vi } from "vitest";
import { createMyDeck, deleteMyDeck, getMyDeck, getMyDecks, updateMyDeck } from "./decks";

const reply = (status: number, body?: unknown) =>
	new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
const call = (mock: ReturnType<typeof vi.fn>, n = 0) => mock.mock.calls[n] as unknown as [string, RequestInit | undefined];

afterEach(() => vi.unstubAllGlobals());

const BODY = { name: "Rồng", cards: [{ card_id: "archer", printing: "normal" as const, count: 3 }] };

describe("account decks API", () => {
	it("lists and reads decks", async () => {
		const list = [{ id: 1, name: "A", updated_at: "2026-11-25T00:00:00Z", size: 30 }];
		const fetchMock = vi.fn(async (url: string) => reply(200, url.endsWith("/1") ? { id: 1, name: "A", cards: [] } : list));
		vi.stubGlobal("fetch", fetchMock);
		expect(await getMyDecks()).toEqual(list);
		expect(call(fetchMock)[0]).toBe("/api/my-decks");
		expect(await getMyDeck(1)).toEqual({ id: 1, name: "A", cards: [] });
		expect(call(fetchMock, 1)[0]).toBe("/api/my-decks/1");
	});
	it("creates with POST and updates with PUT, as JSON", async () => {
		const fetchMock = vi.fn(async (_url: string, init?: RequestInit) => reply(init?.method === "POST" ? 201 : 200, { id: 7 }));
		vi.stubGlobal("fetch", fetchMock);
		expect(await createMyDeck(BODY)).toEqual({ id: 7 });
		expect(call(fetchMock)[0]).toBe("/api/my-decks");
		expect(call(fetchMock)[1]).toMatchObject({ method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(BODY) });
		expect(await updateMyDeck(7, BODY)).toEqual({ id: 7 });
		expect(call(fetchMock, 1)[0]).toBe("/api/my-decks/7");
		expect(call(fetchMock, 1)[1]).toMatchObject({ method: "PUT", headers: { "Content-Type": "application/json" } });
	});
	it("throws the server's message on a refused save", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(409, { error: "Tên deck đã có" })));
		await expect(createMyDeck(BODY)).rejects.toThrow("Tên deck đã có");
		vi.stubGlobal("fetch", vi.fn(async () => reply(400, { error: "Archer (Foil): bạn chỉ có 1 bản" })));
		await expect(updateMyDeck(1, BODY)).rejects.toThrow("Archer (Foil): bạn chỉ có 1 bản");
	});
	it("deletes with a JSON body (the content-type guard), 204 resolves", async () => {
		const fetchMock = vi.fn(async () => new Response(null, { status: 204 }));
		vi.stubGlobal("fetch", fetchMock);
		await expect(deleteMyDeck(3)).resolves.toBeUndefined();
		expect(call(fetchMock)[0]).toBe("/api/my-decks/3");
		expect(call(fetchMock)[1]).toMatchObject({ method: "DELETE", headers: { "Content-Type": "application/json" }, body: "{}" });
		vi.stubGlobal("fetch", vi.fn(async () => reply(404, { error: "Không tìm thấy deck" })));
		await expect(deleteMyDeck(3)).rejects.toThrow("Không tìm thấy deck");
	});
});
