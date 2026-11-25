/** The hash of the shop page. Reserved: it is never a match id. */
const SHOP_HASH = "#shop";

/** The hash of the card catalog page. Reserved: it is never a match id. */
const CARDS_HASH = "#cards";

/** The hash of the deck builder. Reserved: it is never a match id. */
const DECKS_HASH = "#decks";

/** True for the deck builder's hash (`#decks` exactly). */
export function isDecksHash(hash: string): boolean {
	return hash === DECKS_HASH;
}

/** True for the catalog's hash (`#cards` exactly). */
export function isCardsHash(hash: string): boolean {
	return hash === CARDS_HASH;
}

/** True for the shop's hash (`#shop` exactly). */
export function isShopHash(hash: string): boolean {
	return hash === SHOP_HASH;
}

/**
 * Reads the match id from a location hash (`#<id>`, URI-encoded). An empty or
 * malformed hash (one `decodeURIComponent` rejects, such as `#%`) means no match,
 * and so do the shop's, the catalog's and the deck builder's hashes.
 */
export function parseMatchHash(hash: string): string | undefined {
	if (isShopHash(hash) || isCardsHash(hash) || isDecksHash(hash)) return undefined;
	try {
		return decodeURIComponent(hash.replace(/^#/, "")) || undefined;
	} catch {
		return undefined;
	}
}
