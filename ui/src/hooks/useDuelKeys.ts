import { useEffect, useRef } from "react";
import type { CursorEvent, PanelId } from "@/utils";

export type DuelShortcut = "B" | "E" | "T" | "L" | "C" | "H" | "G" | "S" | "Q" | "Space";

export interface DuelKeyHandlers {
	onCursor(e: CursorEvent): void;
	onShortcut(k: DuelShortcut): void;
}

const CURSOR_KEYS: Record<string, CursorEvent> = {
	ArrowLeft: "left",
	ArrowRight: "right",
	ArrowUp: "up",
	ArrowDown: "down",
	Enter: "enter",
	Escape: "esc",
};

const LETTERS = new Set<DuelShortcut>(["B", "E", "T", "L", "C", "H", "G", "S", "Q"]);

/** The letter that moves focus into the chat input. */
const CHAT_KEY = "C";

/** The letter that toggles view mode: a cursor event, not a shortcut. */
const VIEW_KEY = "V";

/** The side-panel block a shortcut acts on: the key does nothing while that block is hidden. */
const SHORTCUT_PANEL: Partial<Record<DuelShortcut, PanelId>> = { L: "log", C: "chat" };

/** Whether a shortcut acts with these panels shown; `L` and `C` are inert while the log / chat is hidden. */
export function shortcutShown(key: DuelShortcut, panels: Record<PanelId, boolean>): boolean {
	const panel = SHORTCUT_PANEL[key];
	return panel === undefined || panels[panel];
}

/** True when the key belongs to a form field the user is typing in. */
function isTyping(target: EventTarget | null): boolean {
	if (typeof HTMLElement === "undefined" || !(target instanceof HTMLElement)) return false;
	return target.isContentEditable || ["INPUT", "SELECT", "TEXTAREA"].includes(target.tagName);
}

/**
 * True when the key lands inside a region marked `data-native-keys` (the side panel): its
 * buttons are reached with Tab and must keep their own Enter/Space, or a keyboard player could
 * never press them.
 */
function keepsNativeKeys(target: EventTarget | null): boolean {
	return typeof Element !== "undefined" && target instanceof Element && target.closest("[data-native-keys]") !== null;
}

/** One key press, decided; exported so the key map is testable without a DOM. */
export function duelKeyDown(e: KeyboardEvent, handlers: DuelKeyHandlers): void {
	if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || isTyping(e.target)) return;
	if ((e.key === "Enter" || e.key === " ") && keepsNativeKeys(e.target)) return;
	const arrow = e.key.startsWith("Arrow");
	const cursor = CURSOR_KEYS[e.key];
	if (cursor !== undefined) {
		// Enter is taken from a focused button too, so one keystroke is never both its
		// native click and a cursor step.
		if (arrow || e.key === "Enter") e.preventDefault();
		// Holding a key repeats only movement; a held Enter must not play twice.
		if (e.repeat && !arrow) return;
		handlers.onCursor(cursor);
		return;
	}
	if (e.key === " ") {
		e.preventDefault();
		if (!e.repeat) handlers.onShortcut("Space");
		return;
	}
	if (e.key.length === 1 && e.key.toUpperCase() === VIEW_KEY) {
		if (!e.repeat) handlers.onCursor("view");
		return;
	}
	const letter = e.key.toUpperCase() as DuelShortcut;
	// Focus moves into the chat input on this keydown; without preventDefault the same press would
	// also type its "c" there.
	if (e.key.length === 1 && letter === CHAT_KEY) e.preventDefault();
	if (e.key.length === 1 && LETTERS.has(letter) && !e.repeat) handlers.onShortcut(letter);
}

/** Whether the duel keys listen: a duel is on screen and no dialog or the log owns the keyboard. */
export function duelKeysEnabled(state: {
	ready: boolean;
	gone: boolean;
	confirmOpen: boolean;
	logMode: boolean;
	decisionOpen: boolean;
	graveyardOpen?: boolean;
	/** The coin toss / first-second choice is on screen (CoinToss). */
	openingOpen?: boolean;
	/** The settings dialog (`S`) is open. */
	settingsOpen?: boolean;
}): boolean {
	return state.ready && !state.gone && !state.confirmOpen && !state.logMode && !state.decisionOpen && !state.graveyardOpen && !state.openingOpen && !state.settingsOpen;
}

/**
 * Duel-table keyboard: arrows/Enter/Esc/V drive the cursor, letters and Space fire shortcuts.
 * Listens on `window` only while `enabled` (the duel screen), so other screens keep their keys.
 * It swallows Enter and Space, except inside a `data-native-keys` region, so the caller must pass
 * `enabled = false` while a dialog or any other real button outside such a region needs them.
 */
export function useDuelKeys(handlers: DuelKeyHandlers, enabled: boolean): void {
	const ref = useRef(handlers);
	useEffect(() => {
		ref.current = handlers;
	});

	useEffect(() => {
		if (!enabled) return;
		const onKeyDown = (e: KeyboardEvent) => duelKeyDown(e, ref.current);
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [enabled]);
}
