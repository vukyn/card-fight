import { afterEach, describe, expect, it, vi } from "vitest";
import { getMe, login, logout, register } from "./auth";
import { setUnauthorizedHandler } from "./http";

const reply = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

afterEach(() => {
	vi.unstubAllGlobals();
	setUnauthorizedHandler(null);
});

describe("getMe", () => {
	it("maps 401 to null", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(401, { error: "Chưa đăng nhập" })));
		await expect(getMe()).resolves.toBeNull();
	});
	it("returns the user on 200", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(200, { username: "vu" })));
		await expect(getMe()).resolves.toEqual({ username: "vu" });
	});
});

describe("login / register", () => {
	it("login throws the server's error text on 401", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(401, { error: "Sai tên đăng nhập hoặc mật khẩu" })));
		await expect(login("vu", "x")).rejects.toThrow("Sai tên đăng nhập hoặc mật khẩu");
	});
	it("login POSTs the credentials as JSON", async () => {
		const fetchMock = vi.fn(async () => reply(200, { username: "vu" }));
		vi.stubGlobal("fetch", fetchMock);
		await expect(login("vu", "pw")).resolves.toEqual({ username: "vu" });
		const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe("/api/auth/login");
		expect(new Headers(init.headers).get("Content-Type")).toBe("application/json");
		expect(JSON.parse(init.body as string)).toEqual({ username: "vu", password: "pw" });
	});
	it("register throws the 409 text", async () => {
		vi.stubGlobal("fetch", vi.fn(async () => reply(409, { error: "Tên đăng nhập đã tồn tại" })));
		await expect(register("vu", "pw")).rejects.toThrow("Tên đăng nhập đã tồn tại");
	});
});

describe("logout", () => {
	it("POSTs {} as JSON (the server rejects other content types)", async () => {
		const fetchMock = vi.fn(async () => new Response(null, { status: 204 }));
		vi.stubGlobal("fetch", fetchMock);
		await logout();
		const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe("/api/auth/logout");
		expect(init.method).toBe("POST");
		expect(new Headers(init.headers).get("Content-Type")).toBe("application/json");
		expect(init.body).toBe("{}");
	});
});

describe("unauthorized handler", () => {
	it("fires on a 401 outside /api/auth/, not on one inside", async () => {
		const handler = vi.fn();
		setUnauthorizedHandler(handler);
		vi.stubGlobal("fetch", vi.fn(async () => reply(401, { error: "Chưa đăng nhập" })));
		const { requestJson } = await import("./http");
		await requestJson("/api/auth/me");
		expect(handler).not.toHaveBeenCalled();
		await requestJson("/api/packs");
		expect(handler).toHaveBeenCalledTimes(1);
	});
});
