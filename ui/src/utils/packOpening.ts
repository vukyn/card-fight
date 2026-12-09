import { ApiError } from "@/apis/http";
import type { DeckProblem } from "@/i18n/errors";
import { i18n } from "@/i18n";
import type { PackPull } from "@/types";

/** The steps of one pack opening, in order; `error` is a failed open that can be retried. */
export type OpeningStep = "ready" | "tearing" | "dealing" | "revealing" | "overview" | "error";

export interface OpeningState {
	step: OpeningStep;
	/** The pulled cards in reveal order, as the server sent them; never re-sorted. */
	pulls: PackPull[];
	/** One entry per pull: true once that card is face up. */
	flipped: boolean[];
	/** The highlighted card (keyboard cursor). */
	cursor: number;
	/** A failed open, kept as an object (`ApiError`, `DeckProblem`, `Error`) so it reads in the language of the moment it is shown. */
	error?: unknown;
}

export type OpeningEvent =
	| { type: "tear" }
	| { type: "opened"; pulls: PackPull[] }
	| { type: "failed"; error: unknown }
	| { type: "dealt" }
	| { type: "flip"; index?: number }
	| { type: "flipAll" }
	| { type: "move"; delta: -1 | 1 }
	| { type: "moveRow"; delta: -1 | 1 }
	| { type: "retry" }
	| { type: "next" };

/** Cards per row of the overview grid; `moveRow` steps by this many. */
export const OVERVIEW_COLUMNS = 3;

export const INITIAL_OPENING: OpeningState = { step: "ready", pulls: [], flipped: [], cursor: 0 };

/** The empty-pack message: the server never sends one, but an empty reveal would have nothing to flip. */
const EMPTY_PACK: DeckProblem = { code: "pack_empty", params: {} };

/** The message of an answer that is not a list of pulls. */
const malformed = () => new ApiError(i18n.t("errors.pack_malformed"), 0, "pack_malformed");

const RARITIES = new Set(["common", "rare", "epic", "legendary"]);

/** The pulls of an open answer, checked; throws Error(malformed()) when the body is not a list of pulls. */
export function parsePulls(body: unknown): PackPull[] {
	const valid =
		Array.isArray(body) &&
		body.every(
			(pull) =>
				typeof pull === "object" &&
				pull !== null &&
				typeof pull.id === "string" &&
				typeof pull.printing === "string" &&
				typeof pull.rarity === "string" &&
				RARITIES.has(pull.rarity),
		);
	if (!valid) throw malformed();
	return body as PackPull[];
}

/**
 * What Enter does while revealing: flip the highlighted card, or, once that one is face up, the
 * next face-down card, so Enter pressed again and again flips the whole pack in order.
 */
export function enterFlip(state: OpeningState): OpeningEvent {
	return state.flipped[state.cursor] ? { type: "flip" } : { type: "flip", index: state.cursor };
}

/**
 * The opening flow as a pure state machine. An event that does not apply to the current step
 * returns the same state object, so a repeated key (a held Enter during the tear) changes nothing.
 */
export function openingReducer(state: OpeningState, event: OpeningEvent): OpeningState {
	switch (event.type) {
		case "tear":
			return state.step === "ready" ? { ...state, step: "tearing" } : state;
		case "opened":
			if (state.step !== "tearing") return state;
			if (!Array.isArray(event.pulls)) return { ...state, step: "error", error: malformed() };
			if (event.pulls.length === 0) return { ...state, step: "error", error: EMPTY_PACK };
			return { step: "dealing", pulls: event.pulls, flipped: event.pulls.map(() => false), cursor: 0 };
		case "failed":
			return state.step === "tearing" ? { ...state, step: "error", error: event.error } : state;
		case "dealt":
			return state.step === "dealing" ? { ...state, step: "revealing" } : state;
		case "flip": {
			if (state.step !== "revealing") return state;
			const index = event.index ?? state.flipped.indexOf(false);
			if (index < 0 || index >= state.flipped.length || state.flipped[index]) return state;
			const flipped = state.flipped.map((face, at) => face || at === index);
			return { ...state, flipped, cursor: index, step: flipped.every(Boolean) ? "overview" : "revealing" };
		}
		case "flipAll":
			if (state.step !== "revealing") return state;
			return { ...state, flipped: state.flipped.map(() => true), step: "overview" };
		case "move": {
			if (state.step !== "revealing" && state.step !== "overview") return state;
			const cursor = Math.min(Math.max(state.cursor + event.delta, 0), state.pulls.length - 1);
			return cursor === state.cursor ? state : { ...state, cursor };
		}
		case "moveRow": {
			// Overview only (the reveal is a single row). Up needs a row above; down goes to the card
			// below, or to the last card when the row below is shorter; no row below changes nothing.
			if (state.step !== "overview") return state;
			const last = state.pulls.length - 1;
			const row = Math.floor(state.cursor / OVERVIEW_COLUMNS);
			let cursor = state.cursor;
			if (event.delta < 0 && row > 0) cursor -= OVERVIEW_COLUMNS;
			if (event.delta > 0 && row < Math.floor(last / OVERVIEW_COLUMNS)) cursor = Math.min(cursor + OVERVIEW_COLUMNS, last);
			return cursor === state.cursor ? state : { ...state, cursor };
		}
		case "retry":
			return state.step === "error" ? { ...state, step: "tearing", error: undefined } : state;
		case "next":
			return state.step === "overview" || state.step === "error" ? INITIAL_OPENING : state;
	}
}
