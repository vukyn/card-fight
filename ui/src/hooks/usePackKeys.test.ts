import { describe, expect, it, vi } from "vitest";
import { packKeyDown } from "./usePackKeys";

const press = (key: string, extra: Partial<KeyboardEvent> = {}) =>
	({ key, repeat: false, defaultPrevented: false, ctrlKey: false, metaKey: false, altKey: false, target: null, preventDefault() {}, ...extra }) as unknown as KeyboardEvent;

describe("usePackKeys", () => {
	it("A flips all", () => {
		const onKey = vi.fn();
		packKeyDown(press("a"), onKey);
		packKeyDown(press("A", { repeat: true }), onKey);
		packKeyDown(press("a", { metaKey: true }), onKey);
		expect(onKey).toHaveBeenCalledTimes(1);
		expect(onKey).toHaveBeenCalledWith("flipAll");
	});

	it("maps the other keys", () => {
		const onKey = vi.fn();
		for (const key of ["Enter", " ", "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Escape"]) packKeyDown(press(key), onKey);
		expect(onKey.mock.calls.map(([key]) => key)).toEqual(["enter", "space", "left", "right", "up", "down", "back"]);
	});

	it("a held Enter tears once", () => {
		const onKey = vi.fn();
		packKeyDown(press("Enter"), onKey);
		packKeyDown(press("Enter", { repeat: true }), onKey);
		packKeyDown(press("ArrowRight", { repeat: true }), onKey);
		packKeyDown(press("ArrowDown", { repeat: true }), onKey);
		expect(onKey.mock.calls.map(([key]) => key)).toEqual(["enter", "right", "down"]);
	});

	it("typing in an input does nothing", () => {
		const onKey = vi.fn();
		// Node has no DOM: a stand-in HTMLElement class makes the target an input field.
		class FakeElement {
			tagName = "INPUT";
			isContentEditable = false;
			closest() {
				return null;
			}
		}
		vi.stubGlobal("HTMLElement", FakeElement);
		vi.stubGlobal("Element", FakeElement);
		try {
			const target = new FakeElement();
			for (const key of ["a", "Enter", " ", "ArrowLeft", "Escape"]) packKeyDown(press(key, { target: target as unknown as EventTarget }), onKey);
		} finally {
			vi.unstubAllGlobals();
		}
		expect(onKey).not.toHaveBeenCalled();
	});
});
