import type { PrintingStyle, Rarity } from "./game";

/** One roll table of a pack: `count` cards drawn with these rarity weights (percent). */
export interface PackSlot {
	count: number;
	rarity: Partial<Record<Rarity, number>>;
}

/** A card a pack can hold, with the printings it exists in. */
export interface PackCardInfo {
	id: string;
	printings: PrintingStyle[];
}

/** One entry of GET /api/packs. */
export interface PackInfo {
	id: string;
	name: string;
	/** English display name (shipped packs); absent falls back to `name`. */
	name_en?: string;
	series: { code: string; name: string };
	size: number;
	/** Coins one opening costs. */
	price: number;
	/** URL of the pack art; the tile draws its own when absent. */
	image?: string;
	slots: PackSlot[];
	/**
	 * Percent chance of each printing (sums to 100). A card without one of the special printings
	 * has that share split evenly over the special printings it has; the normal share never moves.
	 */
	printing: Partial<Record<PrintingStyle, number>>;
	cards: Partial<Record<Rarity, PackCardInfo[]>>;
	/** On the shelf but not for sale yet (CRD-006): `Mở gói` stays disabled and the server answers 409. */
	coming_soon?: boolean;
}

/** One card pulled by POST /api/packs/{id}/open, in reveal order. */
export interface PackPull {
	id: string;
	printing: PrintingStyle;
	rarity: Rarity;
}

/** The answer of POST /api/packs/{id}/open: the pulls in reveal order and the balance left. */
export interface PackOpenResult {
	cards: PackPull[];
	balance: number;
}

/** One owned printing of GET /api/collection. */
export interface CollectionEntry {
	card_id: string;
	printing: PrintingStyle;
	count: number;
}

/** GET /api/collection. */
export interface Collection {
	balance: number;
	cards: CollectionEntry[];
}
