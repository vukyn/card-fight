import { useEffect, useRef } from "react";
import { isTyping, keepsNativeKeys } from "./useCatalogKeys";

/** Where the editor's arrows act: the card grid, or the deck column's lines. */
export type DeckEditorZone = "grid" | "deck";

export interface DeckEditorKeysOptions {
	zone: DeckEditorZone;
	setZone(zone: DeckEditorZone): void;
	/** Cards in the grid now. */
	count: number;
	/** Grid columns: up/down move by this many. */
	columns: number;
	cursor: number;
	setCursor(index: number): void;
	/** Lines in the deck column now, and the selected one. */
	lineCount: number;
	line: number;
	setLine(index: number): void;
	/** One copy of the highlighted card, in the printing chosen in the detail (does nothing when blocked). */
	addHighlighted(): void;
	/** One copy more / fewer of the selected deck line. */
	addLine(): void;
	removeLine(): void;
	/** The detail's printing choice, one step back or on. */
	cyclePrinting(delta: -1 | 1): void;
	/** Save (the editor ignores it unless the deck is legal). */
	save(): void;
	focusSearch(): void;
	focusName(): void;
	/** Leave the editor (it confirms first when there are unsaved changes). */
	leave(): void;
	/** A dialog is open: it owns the keyboard. */
	blocked: boolean;
}

/** One key press, decided; exported so the key map is testable without a DOM. */
export function deckEditorKeyDown(e: KeyboardEvent, o: DeckEditorKeysOptions): void {
	if (e.defaultPrevented || o.blocked) return;
	// Save works from anywhere, the name field included; the browser's own save dialog never opens.
	if ((e.ctrlKey || e.metaKey) && !e.altKey && (e.key === "s" || e.key === "S")) {
		e.preventDefault();
		if (!e.repeat) o.save();
		return;
	}
	if (e.ctrlKey || e.metaKey || e.altKey) return;
	if (isTyping(e.target)) {
		if (e.key === "Escape") {
			e.preventDefault();
			e.target.blur();
		}
		return;
	}
	switch (e.key) {
		case "Tab":
			// On a button, a link or a native-keys region Tab moves focus as usual, so every button stays reachable;
			// on the page itself, a grid tile or a deck line it switches the zone the arrows act on.
			if (keepsNativeKeys(e.target)) return;
			e.preventDefault();
			o.setZone(o.zone === "grid" ? "deck" : "grid");
			return;
		case "/":
			e.preventDefault();
			o.focusSearch();
			return;
		case "n":
		case "N":
			// preventDefault keeps the letter out of the field that is about to take focus.
			e.preventDefault();
			o.focusName();
			return;
		case "Escape":
			if (!e.repeat) o.leave();
			return;
	}
	if (o.zone === "grid") {
		switch (e.key) {
			case "ArrowLeft":
			case "ArrowRight":
			case "ArrowUp":
			case "ArrowDown": {
				e.preventDefault();
				if (o.count === 0) return;
				const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -o.columns, ArrowDown: o.columns }[e.key];
				o.setCursor(Math.min(o.count - 1, Math.max(0, o.cursor + step)));
				return;
			}
			case "Enter":
				if (keepsNativeKeys(e.target)) return;
				e.preventDefault();
				// A held Enter adds once.
				if (o.count > 0 && !e.repeat) o.addHighlighted();
				return;
			case "[":
			case "]":
				e.preventDefault();
				o.cyclePrinting(e.key === "[" ? -1 : 1);
				return;
		}
		return;
	}
	switch (e.key) {
		case "ArrowUp":
		case "ArrowDown":
			e.preventDefault();
			if (o.lineCount === 0) return;
			o.setLine(Math.min(o.lineCount - 1, Math.max(0, o.line + (e.key === "ArrowDown" ? 1 : -1))));
			return;
		case "Enter":
			if (keepsNativeKeys(e.target)) return;
			e.preventDefault();
			if (o.lineCount > 0 && !e.repeat) o.addLine();
			return;
		case "Backspace":
		case "Delete":
			e.preventDefault();
			if (o.lineCount > 0 && !e.repeat) o.removeLine();
			return;
	}
}

/** Deck editor keyboard on `window` (see `deckEditorKeyDown`). */
export function useDeckEditorKeys(options: DeckEditorKeysOptions): void {
	const ref = useRef(options);
	useEffect(() => {
		ref.current = options;
	});

	useEffect(() => {
		const onKeyDown = (e: KeyboardEvent) => deckEditorKeyDown(e, ref.current);
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, []);
}
