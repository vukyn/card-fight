import { describe, expect, it, vi } from "vitest";
import { deckEditorKeyDown, type DeckEditorKeysOptions } from "./useDeckEditorKeys";

const press = (key: string, extra: Partial<KeyboardEvent> = {}) => {
	const preventDefault = vi.fn();
	const event = { key, repeat: false, defaultPrevented: false, ctrlKey: false, metaKey: false, altKey: false, shiftKey: false, target: null, preventDefault, ...extra } as unknown as KeyboardEvent;
	return { event, preventDefault };
};

const options = (patch: Partial<DeckEditorKeysOptions> = {}): DeckEditorKeysOptions => ({
	zone: "grid",
	setZone: vi.fn(),
	count: 10,
	columns: 4,
	cursor: 0,
	setCursor: vi.fn(),
	lineCount: 3,
	line: 0,
	setLine: vi.fn(),
	addHighlighted: vi.fn(),
	addLine: vi.fn(),
	removeLine: vi.fn(),
	cyclePrinting: vi.fn(),
	save: vi.fn(),
	focusSearch: vi.fn(),
	focusName: vi.fn(),
	leave: vi.fn(),
	blocked: false,
	...patch,
});

describe("deckEditorKeyDown", () => {
	it("grid: arrows move by one and by a row, Enter adds the highlighted card, [ ] change printing", () => {
		const o = options({ cursor: 5 });
		deckEditorKeyDown(press("ArrowDown").event, o);
		expect(o.setCursor).toHaveBeenLastCalledWith(9);
		deckEditorKeyDown(press("ArrowLeft").event, o);
		expect(o.setCursor).toHaveBeenLastCalledWith(4);
		deckEditorKeyDown(press("Enter").event, o);
		expect(o.addHighlighted).toHaveBeenCalledTimes(1);
		deckEditorKeyDown(press("Enter", { repeat: true }).event, o);
		expect(o.addHighlighted).toHaveBeenCalledTimes(1);
		deckEditorKeyDown(press("]").event, o);
		expect(o.cyclePrinting).toHaveBeenLastCalledWith(1);
		deckEditorKeyDown(press("[").event, o);
		expect(o.cyclePrinting).toHaveBeenLastCalledWith(-1);
		expect(o.removeLine).not.toHaveBeenCalled();
	});
	it("Tab switches between the grid and the deck column", () => {
		const grid = options();
		const tab = press("Tab");
		deckEditorKeyDown(tab.event, grid);
		expect(grid.setZone).toHaveBeenCalledWith("deck");
		expect(tab.preventDefault).toHaveBeenCalled();
		const deck = options({ zone: "deck" });
		deckEditorKeyDown(press("Tab", { shiftKey: true }).event, deck);
		expect(deck.setZone).toHaveBeenCalledWith("grid");
	});
	it("Tab on a button keeps its native focus move; on a grid tile it switches the zone", () => {
		class FakeButton {
			isTile: boolean;
			constructor(isTile = false) {
				this.isTile = isTile;
			}
			closest(selector: string) {
				return selector === "[data-catalog-tile]" && !this.isTile ? null : this;
			}
		}
		vi.stubGlobal("Element", FakeButton);
		try {
			const o = options();
			const onButton = press("Tab", { target: new FakeButton() as unknown as EventTarget });
			deckEditorKeyDown(onButton.event, o);
			expect(onButton.preventDefault).not.toHaveBeenCalled();
			expect(o.setZone).not.toHaveBeenCalled();
			const onTile = press("Tab", { target: new FakeButton(true) as unknown as EventTarget });
			deckEditorKeyDown(onTile.event, o);
			expect(onTile.preventDefault).toHaveBeenCalled();
			expect(o.setZone).toHaveBeenCalledWith("deck");
		} finally {
			vi.unstubAllGlobals();
		}
	});
	it("deck: ↑↓ select a line (clamped), Backspace/Delete remove one, Enter adds one", () => {
		const o = options({ zone: "deck", line: 2 });
		deckEditorKeyDown(press("ArrowDown").event, o);
		expect(o.setLine).toHaveBeenLastCalledWith(2);
		deckEditorKeyDown(press("ArrowUp").event, o);
		expect(o.setLine).toHaveBeenLastCalledWith(1);
		deckEditorKeyDown(press("Backspace").event, o);
		deckEditorKeyDown(press("Delete").event, o);
		expect(o.removeLine).toHaveBeenCalledTimes(2);
		deckEditorKeyDown(press("Enter").event, o);
		expect(o.addLine).toHaveBeenCalledTimes(1);
		expect(o.addHighlighted).not.toHaveBeenCalled();
		expect(o.setCursor).not.toHaveBeenCalled();
	});
	it("Ctrl+S and ⌘S save (the browser's save never opens), once per press", () => {
		const o = options();
		const ctrl = press("s", { ctrlKey: true });
		deckEditorKeyDown(ctrl.event, o);
		expect(ctrl.preventDefault).toHaveBeenCalled();
		deckEditorKeyDown(press("S", { metaKey: true }).event, o);
		deckEditorKeyDown(press("s", { metaKey: true, repeat: true }).event, o);
		expect(o.save).toHaveBeenCalledTimes(2);
	});
	it("/ focuses the search, N the name, Esc leaves once", () => {
		const o = options();
		deckEditorKeyDown(press("/").event, o);
		deckEditorKeyDown(press("n").event, o);
		deckEditorKeyDown(press("Escape").event, o);
		deckEditorKeyDown(press("Escape", { repeat: true }).event, o);
		expect(o.focusSearch).toHaveBeenCalledTimes(1);
		expect(o.focusName).toHaveBeenCalledTimes(1);
		expect(o.leave).toHaveBeenCalledTimes(1);
	});
	it("stands down while blocked (a dialog is open)", () => {
		const o = options({ blocked: true });
		for (const key of ["Enter", "Escape", "Tab", "Backspace", "ArrowRight"]) deckEditorKeyDown(press(key).event, o);
		deckEditorKeyDown(press("s", { ctrlKey: true }).event, o);
		expect(o.addHighlighted).not.toHaveBeenCalled();
		expect(o.leave).not.toHaveBeenCalled();
		expect(o.setZone).not.toHaveBeenCalled();
		expect(o.save).not.toHaveBeenCalled();
	});
	it("in a form field only Esc (blur) and Ctrl+S act", () => {
		class FakeField {
			tagName = "INPUT";
			isContentEditable = false;
			blur = vi.fn();
			closest() {
				return null;
			}
		}
		vi.stubGlobal("HTMLElement", FakeField);
		try {
			const field = new FakeField();
			const o = options();
			const typing = (key: string, extra: Partial<KeyboardEvent> = {}) => press(key, { target: field as unknown as EventTarget, ...extra }).event;
			deckEditorKeyDown(typing("Backspace"), o);
			deckEditorKeyDown(typing("n"), o);
			deckEditorKeyDown(typing("Tab"), o);
			deckEditorKeyDown(typing("s", { ctrlKey: true }), o);
			expect(o.save).toHaveBeenCalledTimes(1);
			expect(o.focusName).not.toHaveBeenCalled();
			expect(o.setZone).not.toHaveBeenCalled();
			deckEditorKeyDown(typing("Escape"), o);
			expect(field.blur).toHaveBeenCalledTimes(1);
			expect(o.leave).not.toHaveBeenCalled();
		} finally {
			vi.unstubAllGlobals();
		}
	});
});
