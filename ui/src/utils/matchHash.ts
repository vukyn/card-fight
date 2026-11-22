/** The hash of the shop page. Reserved: it is never a match id. */
const SHOP_HASH = "#shop";

/** True for the shop's hash (`#shop` exactly). */
export function isShopHash(hash: string): boolean {
	return hash === SHOP_HASH;
}

/**
 * Reads the match id from a location hash (`#<id>`, URI-encoded). An empty or
 * malformed hash (one `decodeURIComponent` rejects, such as `#%`) means no match,
 * and so does the shop's hash.
 */
export function parseMatchHash(hash: string): string | undefined {
	if (isShopHash(hash)) return undefined;
	try {
		return decodeURIComponent(hash.replace(/^#/, "")) || undefined;
	} catch {
		return undefined;
	}
}
