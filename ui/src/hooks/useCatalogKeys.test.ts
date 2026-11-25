import { describe, expect, it, vi } from "vitest";
import { catalogKeyDown, type CatalogKeysOptions } from "./useCatalogKeys";

const press = (key: string, extra: Partial<KeyboardEvent> = {}) => {
	const preventDefault = vi.fn();
	const event = { key, repeat: false, defaultPrevented: false, ctrlKey: false, metaKey: false, altKey: false, target: null, preventDefault, ...extra } as unknown as KeyboardEvent;
	return { event, preventDefault };
};

const options = (patch: Partial<CatalogKeysOptions> = {}) => {
	const searchRef = { current: { focus: vi.fn(), blur: vi.fn() } as unknown as HTMLInputElement };
	const opts: CatalogKeysOptions = {
		count: 10,
		columns: 6,
		cursor: 0,
		setCursor: vi.fn(),
		detailOpen: false,
		openDetail: vi.fn(),
		closeDetail: vi.fn(),
		openScript: vi.fn(),
		openPrompt: vi.fn(),
		sourceOpen: false,
		searchRef,
		onBack: vi.fn(),
		...patch,
	};
	return opts;
};

/** A stand-in form field: Node has no DOM, so the target is faked as an HTMLElement-like. */
class FakeField {
	tagName = "INPUT";
	isContentEditable = false;
	blur = vi.fn();
	closest() {
		return null;
	}
}

/** A stand-in button: `closest` finds the native-keys selector. */
class FakeButton {
	isTile: boolean;
	constructor(isTile = false) {
		this.isTile = isTile;
	}
	closest(selector: string) {
		return selector === "[data-catalog-tile]" && !this.isTile ? null : this;
	}
}

describe("catalogKeyDown", () => {
	it("/ outside an input focuses search and prevents default", () => {
		const opts = options();
		const { event, preventDefault } = press("/");
		catalogKeyDown(event, opts);
		expect(opts.searchRef.current!.focus).toHaveBeenCalledTimes(1);
		expect(preventDefault).toHaveBeenCalled();
	});

	it("/ inside the input is untouched", () => {
		vi.stubGlobal("HTMLElement", FakeField);
		try {
			const opts = options();
			const { event, preventDefault } = press("/", { target: new FakeField() as unknown as EventTarget });
			catalogKeyDown(event, opts);
			expect(opts.searchRef.current!.focus).not.toHaveBeenCalled();
			expect(preventDefault).not.toHaveBeenCalled();
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("ArrowRight at the last index stays", () => {
		const opts = options({ cursor: 9 });
		catalogKeyDown(press("ArrowRight").event, opts);
		expect(opts.setCursor).toHaveBeenCalledWith(9);
	});

	it("ArrowLeft at 0 stays and moves by one otherwise", () => {
		const first = options({ cursor: 0 });
		catalogKeyDown(press("ArrowLeft").event, first);
		expect(first.setCursor).toHaveBeenCalledWith(0);
		const mid = options({ cursor: 4 });
		catalogKeyDown(press("ArrowLeft").event, mid);
		expect(mid.setCursor).toHaveBeenCalledWith(3);
	});

	it("ArrowDown moves by columns, clamped to the last card", () => {
		const opts = options({ cursor: 2 });
		catalogKeyDown(press("ArrowDown").event, opts);
		expect(opts.setCursor).toHaveBeenLastCalledWith(8);
		const last = options({ cursor: 8 });
		catalogKeyDown(press("ArrowDown").event, last);
		expect(last.setCursor).toHaveBeenLastCalledWith(9);
	});

	it("ArrowUp moves by columns, clamped to 0", () => {
		const opts = options({ cursor: 8 });
		catalogKeyDown(press("ArrowUp").event, opts);
		expect(opts.setCursor).toHaveBeenLastCalledWith(2);
		const first = options({ cursor: 3 });
		catalogKeyDown(press("ArrowUp").event, first);
		expect(first.setCursor).toHaveBeenLastCalledWith(0);
	});

	it("arrows do nothing on an empty grid", () => {
		const opts = options({ count: 0, cursor: -1 });
		catalogKeyDown(press("ArrowDown").event, opts);
		catalogKeyDown(press("Enter").event, opts);
		expect(opts.setCursor).not.toHaveBeenCalled();
		expect(opts.openDetail).not.toHaveBeenCalled();
	});

	it("Enter opens the detail", () => {
		const opts = options({ cursor: 3 });
		catalogKeyDown(press("Enter").event, opts);
		expect(opts.openDetail).toHaveBeenCalledTimes(1);
	});

	it("Esc in the input blurs it and does nothing else", () => {
		vi.stubGlobal("HTMLElement", FakeField);
		try {
			const opts = options({ detailOpen: true });
			const field = new FakeField();
			const { event, preventDefault } = press("Escape", { target: field as unknown as EventTarget });
			catalogKeyDown(event, opts);
			expect(field.blur).toHaveBeenCalledTimes(1);
			expect(preventDefault).toHaveBeenCalled();
			expect(opts.closeDetail).not.toHaveBeenCalled();
			expect(opts.onBack).not.toHaveBeenCalled();
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("Esc closes an open detail, else leaves the page", () => {
		const open = options({ detailOpen: true });
		catalogKeyDown(press("Escape").event, open);
		expect(open.closeDetail).toHaveBeenCalledTimes(1);
		expect(open.onBack).not.toHaveBeenCalled();
		const closed = options();
		catalogKeyDown(press("Escape").event, closed);
		expect(closed.onBack).toHaveBeenCalledTimes(1);
		expect(closed.closeDetail).not.toHaveBeenCalled();
	});

	it("a held Esc leaves once at most and modifiers are ignored", () => {
		const opts = options();
		catalogKeyDown(press("Escape", { repeat: true }).event, opts);
		catalogKeyDown(press("ArrowRight", { metaKey: true }).event, opts);
		expect(opts.onBack).not.toHaveBeenCalled();
		expect(opts.setCursor).not.toHaveBeenCalled();
	});

	it("Enter inside a grid tile opens the cursor's detail, prevented", () => {
		vi.stubGlobal("Element", FakeButton);
		try {
			const opts = options();
			// The tile is a button, but `closest` finds the tile marker: the page decides, not the native click.
			const tile = new FakeButton(true);
			const { event, preventDefault } = press("Enter", { target: tile as unknown as EventTarget });
			catalogKeyDown(event, opts);
			expect(preventDefault).toHaveBeenCalled();
			expect(opts.openDetail).toHaveBeenCalledTimes(1);
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("Enter on a native button is left alone", () => {
		vi.stubGlobal("Element", FakeButton);
		try {
			const opts = options();
			const { event, preventDefault } = press("Enter", { target: new FakeButton() as unknown as EventTarget });
			catalogKeyDown(event, opts);
			expect(preventDefault).not.toHaveBeenCalled();
			expect(opts.openDetail).not.toHaveBeenCalled();
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("S and P with a detail open call the source handlers, prevented", () => {
		const opts = options({ detailOpen: true });
		const s = press("s");
		catalogKeyDown(s.event, opts);
		const p = press("P");
		catalogKeyDown(p.event, opts);
		expect(opts.openScript).toHaveBeenCalledTimes(1);
		expect(opts.openPrompt).toHaveBeenCalledTimes(1);
		expect(s.preventDefault).toHaveBeenCalled();
	});

	it("S and P do nothing with no detail open", () => {
		const opts = options();
		catalogKeyDown(press("s").event, opts);
		catalogKeyDown(press("p").event, opts);
		expect(opts.openScript).not.toHaveBeenCalled();
		expect(opts.openPrompt).not.toHaveBeenCalled();
	});

	it("typing S or P in a form field opens nothing", () => {
		vi.stubGlobal("HTMLElement", FakeField);
		try {
			const opts = options({ detailOpen: true });
			const target = new FakeField() as unknown as EventTarget;
			const { event, preventDefault } = press("s", { target });
			catalogKeyDown(event, opts);
			catalogKeyDown(press("P", { target }).event, opts);
			expect(opts.openScript).not.toHaveBeenCalled();
			expect(opts.openPrompt).not.toHaveBeenCalled();
			expect(preventDefault).not.toHaveBeenCalled();
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it("while the source dialog is open the catalog ignores Esc, S and P", () => {
		const opts = options({ detailOpen: true, sourceOpen: true });
		catalogKeyDown(press("Escape").event, opts);
		catalogKeyDown(press("s").event, opts);
		catalogKeyDown(press("p").event, opts);
		catalogKeyDown(press("ArrowRight").event, opts);
		expect(opts.closeDetail).not.toHaveBeenCalled();
		expect(opts.onBack).not.toHaveBeenCalled();
		expect(opts.openScript).not.toHaveBeenCalled();
		expect(opts.openPrompt).not.toHaveBeenCalled();
		expect(opts.setCursor).not.toHaveBeenCalled();
	});
});
