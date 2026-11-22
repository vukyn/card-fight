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
	series: { code: string; name: string };
	size: number;
	/** URL of the pack art; the tile draws its own when absent. */
	image?: string;
	slots: PackSlot[];
	/** Percent chance per non-normal printing a card has. */
	special: number;
	cards: Partial<Record<Rarity, PackCardInfo[]>>;
}

/** One card pulled by POST /api/packs/{id}/open, in reveal order. */
export interface PackPull {
	id: string;
	printing: PrintingStyle;
	rarity: Rarity;
}
