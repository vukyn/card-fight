import { useEffect, useRef, type RefObject } from "react";

export interface CatalogKeysOptions {
	/** Cards in the grid now. */
	count: number;
	/** Grid columns: up/down move by this many. */
	columns: number;
	cursor: number;
	setCursor(index: number): void;
	detailOpen: boolean;
	openDetail(): void;
	closeDetail(): void;
	/** Open the highlighted card's script / art prompt in the source dialog (the page ignores a card without one). */
	openScript(): void;
	openPrompt(): void;
	/** The source dialog is open: it owns the keyboard, the catalog keys stand down. */
	sourceOpen: boolean;
	searchRef: RefObject<HTMLInputElement | null>;
	/** Leave the page. */
	onBack(): void;
}

/** True when the key belongs to a form field the user is typing in. */
export function isTyping(target: EventTarget | null): target is HTMLElement {
	if (typeof HTMLElement === "undefined" || !(target instanceof HTMLElement)) return false;
	return target.isContentEditable || ["INPUT", "SELECT", "TEXTAREA"].includes(target.tagName);
}

/** True on or inside a button, a link or a `data-native-keys` region: they keep their own Enter. A grid tile is not one: it keeps DOM focus after a click, so Enter must act on the cursor, not the clicked tile. */
export function keepsNativeKeys(target: EventTarget | null): boolean {
	return typeof Element !== "undefined" && target instanceof Element && target.closest("[data-catalog-tile]") === null && target.closest("button, a, [data-native-keys]") !== null;
}

/** One key press, decided; exported so the key map is testable without a DOM. */
export function catalogKeyDown(e: KeyboardEvent, o: CatalogKeysOptions): void {
	if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
	// The dialog's own Esc closes it: the catalog must not also close the detail or leave the page.
	if (o.sourceOpen) return;
	if (isTyping(e.target)) {
		// In a field only Esc acts: it hands focus back to the page.
		if (e.key === "Escape") {
			// Chrome clears a search input on Esc by itself: keep the query, only hand focus back.
			e.preventDefault();
			e.target.blur();
		}
		return;
	}
	const last = o.count - 1;
	switch (e.key) {
		case "/":
			e.preventDefault();
			o.searchRef.current?.focus();
			return;
		case "ArrowLeft":
		case "ArrowRight":
		case "ArrowUp":
		case "ArrowDown": {
			e.preventDefault();
			if (o.count === 0) return;
			const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -o.columns, ArrowDown: o.columns }[e.key];
			o.setCursor(Math.min(last, Math.max(0, o.cursor + step)));
			return;
		}
		case "Enter":
			if (keepsNativeKeys(e.target)) return;
			e.preventDefault();
			// A held Enter opens once.
			if (o.count > 0 && !e.repeat) o.openDetail();
			return;
		case "s":
		case "S":
		case "p":
		case "P":
			if (!o.detailOpen) return;
			e.preventDefault();
			if (e.repeat) return;
			if (e.key.toLowerCase() === "s") o.openScript();
			else o.openPrompt();
			return;
		case "Escape":
			// A held Esc must not close the detail and then also leave the page.
			if (e.repeat) return;
			if (o.detailOpen) o.closeDetail();
			else o.onBack();
			return;
	}
}

/** Card-catalog keyboard on `window`: `/` search, arrows move, Enter opens the detail, `S`/`P` open a card's script / art prompt, Esc steps back. */
export function useCatalogKeys(options: CatalogKeysOptions): void {
	const ref = useRef(options);
	useEffect(() => {
		ref.current = options;
	});

	useEffect(() => {
		const onKeyDown = (e: KeyboardEvent) => catalogKeyDown(e, ref.current);
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, []);
}
