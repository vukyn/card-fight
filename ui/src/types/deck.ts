import type { PrintingStyle } from "./game";

/** One line of an account deck: `count` copies of a card in one printing. */
export interface DeckCard {
	card_id: string;
	printing: PrintingStyle;
	count: number;
}

/** One entry of GET /api/my-decks. */
export interface MyDeckSummary {
	id: number;
	name: string;
	updated_at: string;
	/** Cards in the deck (30 for every saved deck). */
	size: number;
}

/** GET /api/my-decks/{id}. */
export interface MyDeck {
	id: number;
	name: string;
	cards: DeckCard[];
}

/** The body of POST /api/my-decks and PUT /api/my-decks/{id}. */
export interface SaveDeckRequest {
	name: string;
	cards: DeckCard[];
}
