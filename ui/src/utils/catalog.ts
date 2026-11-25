import type { CardInfo, Rarity } from "../types/game";

export type Tri = "all" | "yes" | "no";

export interface CatalogFilter {
	query: string;
	rarity: Rarity | "all";
	art: Tri;
	effect: Tri;
	token: "hide" | "only" | "all";
}

export const DEFAULT_FILTER: CatalogFilter = { query: "", rarity: "all", art: "all", effect: "all", token: "all" };

/** Lowercase, accent-free text for searching (`đ` has no decomposition, so it is mapped by hand). */
export function foldText(s: string): string {
	return s
		.toLowerCase()
		.normalize("NFD")
		.replace(/[̀-ͯ]/g, "")
		.replace(/đ/g, "d");
}

/** True when any printing has no image. */
export function missingArt(card: CardInfo): boolean {
	return card.printings.length === 0 || card.printings.some((printing) => !printing.image);
}

/** True for a real card without effect text; a token is never missing an effect. */
export function missingEffect(card: CardInfo): boolean {
	return !card.token && !card.effects?.length;
}

/** Series by code then number, tokens after every series (by id). Returns a new array. */
export function sortCatalog(cards: CardInfo[]): CardInfo[] {
	return [...cards].sort((a, b) => {
		if (!!a.token !== !!b.token) return a.token ? 1 : -1;
		if (a.token || b.token) return a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
		const aCode = a.series?.code ?? "";
		const bCode = b.series?.code ?? "";
		if (aCode !== bCode) return aCode < bCode ? -1 : 1;
		return (a.no ?? 0) - (b.no ?? 0);
	});
}

export function filterCatalog(cards: CardInfo[], f: CatalogFilter): CardInfo[] {
	const query = foldText(f.query.trim());
	return cards.filter((card) => {
		if (f.token === "hide" && card.token) return false;
		if (f.token === "only" && !card.token) return false;
		if (f.rarity !== "all" && card.rarity !== f.rarity) return false;
		if (f.art === "yes" && missingArt(card)) return false;
		if (f.art === "no" && !missingArt(card)) return false;
		if (f.effect === "yes" && !card.effects?.length) return false;
		if (f.effect === "no" && !missingEffect(card)) return false;
		if (query && !foldText(card.name).includes(query) && !foldText(card.id).includes(query)) return false;
		return true;
	});
}

/** Keeps a list cursor inside `0..length-1`; `-1` when the list is empty. */
export function clampCursor(cursor: number, length: number): number {
	if (length <= 0) return -1;
	return Math.min(Math.max(cursor, 0), length - 1);
}
