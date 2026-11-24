import { describe, expect, it, vi } from "vitest";
import { duelKeyDown, duelKeysEnabled, type DuelKeyHandlers } from "./useDuelKeys";

const press = (key: string, extra: Partial<KeyboardEvent> = {}) =>
	({ key, repeat: false, defaultPrevented: false, ctrlKey: false, metaKey: false, altKey: false, target: null, preventDefault() {}, ...extra }) as unknown as KeyboardEvent;

describe("useDuelKeys", () => {
	it("V fires the view cursor event once while held", () => {
		const handlers: DuelKeyHandlers = { onCursor: vi.fn(), onShortcut: vi.fn() };
		duelKeyDown(press("v"), handlers);
		duelKeyDown(press("V", { repeat: true }), handlers);
		duelKeyDown(press("V", { ctrlKey: true }), handlers);
		expect(handlers.onCursor).toHaveBeenCalledTimes(1);
		expect(handlers.onCursor).toHaveBeenCalledWith("view");
		expect(handlers.onShortcut).not.toHaveBeenCalled();
	});

	it("C fires chat focus once while held", () => {
		const handlers: DuelKeyHandlers = { onCursor: vi.fn(), onShortcut: vi.fn() };
		const preventDefault = vi.fn();
		duelKeyDown(press("c", { preventDefault }), handlers);
		duelKeyDown(press("C", { repeat: true, preventDefault }), handlers);
		duelKeyDown(press("c", { metaKey: true }), handlers);
		expect(handlers.onShortcut).toHaveBeenCalledTimes(1);
		expect(handlers.onShortcut).toHaveBeenCalledWith("C");
		// The press that moves focus into the chat input must not also type a "c" into it.
		expect(preventDefault).toHaveBeenCalledTimes(2);
		expect(handlers.onCursor).not.toHaveBeenCalled();
	});

	it("H opens the rules guide once while held", () => {
		const handlers: DuelKeyHandlers = { onCursor: vi.fn(), onShortcut: vi.fn() };
		duelKeyDown(press("h"), handlers);
		duelKeyDown(press("H", { repeat: true }), handlers);
		duelKeyDown(press("h", { ctrlKey: true }), handlers);
		expect(handlers.onShortcut).toHaveBeenCalledTimes(1);
		expect(handlers.onShortcut).toHaveBeenCalledWith("H");
		expect(handlers.onCursor).not.toHaveBeenCalled();
	});

	it("G opens the graveyard once while held", () => {
		const handlers: DuelKeyHandlers = { onCursor: vi.fn(), onShortcut: vi.fn() };
		duelKeyDown(press("g"), handlers);
		duelKeyDown(press("G", { repeat: true }), handlers);
		duelKeyDown(press("g", { ctrlKey: true }), handlers);
		expect(handlers.onShortcut).toHaveBeenCalledTimes(1);
		expect(handlers.onShortcut).toHaveBeenCalledWith("G");
		expect(handlers.onCursor).not.toHaveBeenCalled();
	});

	it("K is not a shortcut", () => {
		const handlers: DuelKeyHandlers = { onCursor: vi.fn(), onShortcut: vi.fn() };
		duelKeyDown(press("k"), handlers);
		duelKeyDown(press("K"), handlers);
		expect(handlers.onShortcut).not.toHaveBeenCalled();
		expect(handlers.onCursor).not.toHaveBeenCalled();
	});

	it("disabled while a decision dialog is open", () => {
		const idle = { ready: true, gone: false, confirmOpen: false, logMode: false, decisionOpen: false };
		expect(duelKeysEnabled(idle)).toBe(true);
		// The dialog owns arrows and Enter; Esc must not reach the table either.
		expect(duelKeysEnabled({ ...idle, decisionOpen: true })).toBe(false);
		expect(duelKeysEnabled({ ...idle, graveyardOpen: true })).toBe(false);
		expect(duelKeysEnabled({ ...idle, confirmOpen: true })).toBe(false);
		expect(duelKeysEnabled({ ...idle, logMode: true })).toBe(false);
		expect(duelKeysEnabled({ ...idle, ready: false })).toBe(false);
		expect(duelKeysEnabled({ ...idle, gone: true })).toBe(false);
	});

	it("disabled while the coin toss is open", () => {
		const idle = { ready: true, gone: false, confirmOpen: false, logMode: false, decisionOpen: false };
		expect(duelKeysEnabled({ ...idle, openingOpen: true })).toBe(false);
		expect(duelKeysEnabled({ ...idle, openingOpen: false })).toBe(true);
	});
});
