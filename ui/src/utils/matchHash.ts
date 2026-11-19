/**
 * Reads the match id from a location hash (`#<id>`, URI-encoded). An empty or
 * malformed hash (one `decodeURIComponent` rejects, such as `#%`) means no match.
 */
export function parseMatchHash(hash: string): string | undefined {
	try {
		return decodeURIComponent(hash.replace(/^#/, "")) || undefined;
	} catch {
		return undefined;
	}
}
