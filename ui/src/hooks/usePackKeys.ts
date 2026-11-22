import { useEffect, useRef } from "react";

/** What a key means during a pack opening; the opening decides what each does in its step. */
export type PackKey = "enter" | "space" | "left" | "right" | "up" | "down" | "flipAll" | "back";

const KEYS: Record<string, PackKey> = {
	Enter: "enter",
	" ": "space",
	ArrowLeft: "left",
	ArrowRight: "right",
	ArrowUp: "up",
	ArrowDown: "down",
	Escape: "back",
	a: "flipAll",
	A: "flipAll",
};

/** Movement keys: the only ones that repeat while held. */
const MOVES = new Set<PackKey>(["left", "right", "up", "down"]);

/** True when the key belongs to a form field the user is typing in. */
function isTyping(target: EventTarget | null): boolean {
	if (typeof HTMLElement === "undefined" || !(target instanceof HTMLElement)) return false;
	return target.isContentEditable || ["INPUT", "SELECT", "TEXTAREA"].includes(target.tagName);
}

/** True inside a `data-native-keys` region (the button bar): its buttons keep their own Enter/Space. */
function keepsNativeKeys(target: EventTarget | null): boolean {
	return typeof Element !== "undefined" && target instanceof Element && target.closest("[data-native-keys]") !== null;
}

/** One key press, decided; exported so the key map is testable without a DOM. */
export function packKeyDown(e: KeyboardEvent, onKey: (key: PackKey) => void): void {
	if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || isTyping(e.target)) return;
	const key = KEYS[e.key];
	if (key === undefined) return;
	if ((key === "enter" || key === "space") && keepsNativeKeys(e.target)) return;
	// Enter and Space would also click a focused button (or scroll the page): one keystroke, one action.
	if (key !== "back") e.preventDefault();
	// Holding a key repeats only movement; a held Enter must not tear or flip twice.
	if (e.repeat && !MOVES.has(key)) return;
	onKey(key);
}

/** Pack-opening keyboard on `window` while `enabled`. It ignores form fields and `data-native-keys` buttons. */
export function usePackKeys(onKey: (key: PackKey) => void, enabled: boolean): void {
	const ref = useRef(onKey);
	useEffect(() => {
		ref.current = onKey;
	});

	useEffect(() => {
		if (!enabled) return;
		const onKeyDown = (e: KeyboardEvent) => packKeyDown(e, ref.current);
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [enabled]);
}
