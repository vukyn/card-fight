import type { DeckCard, SaveDeckRequest } from "@/types";

/** The localStorage key of an unsaved deck: per account and per deck (`new` for a deck not saved yet). */
export function deckDraftKey(username: string, id: number | undefined): string {
	return `cf:deck-draft:${username}:${id ?? "new"}`;
}

const isLine = (value: unknown): value is DeckCard => {
	const line = value as DeckCard | null;
	return !!line && typeof line.card_id === "string" && typeof line.printing === "string" && Number.isInteger(line.count);
};

// Reaching window.localStorage can itself throw (blocked site data, sandboxed frames), so every
// access sits inside a try: a draft is a convenience and never breaks the editor.
function storage(given?: Storage): Storage | undefined {
	return given ?? (typeof window === "undefined" ? undefined : window.localStorage);
}

/** The saved draft, or undefined when none is stored, it does not parse, or storage fails. */
export function readDeckDraft(key: string, given?: Storage): SaveDeckRequest | undefined {
	try {
		const raw = storage(given)?.getItem(key);
		if (!raw) return undefined;
		const draft = JSON.parse(raw) as Partial<SaveDeckRequest> | null;
		if (!draft || typeof draft.name !== "string" || !Array.isArray(draft.cards) || !draft.cards.every(isLine)) return undefined;
		return { name: draft.name, cards: draft.cards };
	} catch {
		return undefined;
	}
}

/** Stores the draft; a storage failure is ignored. */
export function writeDeckDraft(key: string, draft: SaveDeckRequest, given?: Storage): void {
	try {
		storage(given)?.setItem(key, JSON.stringify(draft));
	} catch {
		// A draft is a convenience.
	}
}

/** Drops the draft; a storage failure is ignored. */
export function clearDeckDraft(key: string, given?: Storage): void {
	try {
		storage(given)?.removeItem(key);
	} catch {
		// A draft is a convenience.
	}
}
