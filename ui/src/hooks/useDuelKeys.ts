import { useEffect, useRef } from "react";
import type { CursorEvent } from "@/utils";

export type DuelShortcut = "B" | "E" | "T" | "K" | "L" | "Space";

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

const LETTERS = new Set<DuelShortcut>(["B", "E", "T", "K", "L"]);

/** True when the key belongs to a form field the user is typing in. */
function isTyping(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;
	return target.isContentEditable || ["INPUT", "SELECT", "TEXTAREA"].includes(target.tagName);
}

/**
 * Duel-table keyboard: arrows/Enter/Esc drive the cursor, letters and Space fire shortcuts.
 * Listens on `window` only while `enabled` (the duel screen), so other screens keep their keys.
 * It swallows Enter and Space, so the caller must pass `enabled = false` while a dialog or any
 * other real button outside the table needs those keys.
 */
export function useDuelKeys(handlers: DuelKeyHandlers, enabled: boolean): void {
	const ref = useRef(handlers);
	useEffect(() => {
		ref.current = handlers;
	});

	useEffect(() => {
		if (!enabled) return;
		const onKeyDown = (e: KeyboardEvent) => {
			if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || isTyping(e.target)) return;
			const arrow = e.key.startsWith("Arrow");
			const cursor = CURSOR_KEYS[e.key];
			if (cursor !== undefined) {
				// Enter is taken from a focused button too, so one keystroke is never both its
				// native click and a cursor step.
				if (arrow || e.key === "Enter") e.preventDefault();
				// Holding a key repeats only movement; a held Enter must not play twice.
				if (e.repeat && !arrow) return;
				ref.current.onCursor(cursor);
				return;
			}
			if (e.key === " ") {
				e.preventDefault();
				if (!e.repeat) ref.current.onShortcut("Space");
				return;
			}
			const letter = e.key.toUpperCase() as DuelShortcut;
			if (e.key.length === 1 && LETTERS.has(letter) && !e.repeat) ref.current.onShortcut(letter);
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [enabled]);
}
