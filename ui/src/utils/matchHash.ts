/** The hash of the shop page. Reserved: it is never a match id. */
const SHOP_HASH = "#shop";

/** The hash of the card catalog page. Reserved: it is never a match id. */
const CARDS_HASH = "#cards";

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
 * and so do the shop's and the catalog's hashes.
 */
export function parseMatchHash(hash: string): string | undefined {
	if (isShopHash(hash) || isCardsHash(hash)) return undefined;
	try {
		return decodeURIComponent(hash.replace(/^#/, "")) || undefined;
	} catch {
		return undefined;
	}
}
