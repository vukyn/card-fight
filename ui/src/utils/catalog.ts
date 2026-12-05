import type { CardInfo, PrintingStyle, Rarity } from "../types/game";
import type { CollectionEntry } from "../types/pack";
import { hasRules } from "./rulesLines";

export type Tri = "all" | "yes" | "no";

export interface CatalogFilter {
	query: string;
	rarity: Rarity | "all";
	art: Tri;
	effect: Tri;
	token: "hide" | "only" | "all";
	owned: Tri;
	/** `all` or a series code (`BAS`, `MYT`); a token has no series, so picking one hides tokens. */
	series: string;
	/** `all`, a faction id, or `none` (`FACTIONLESS`): only cards without a faction, the mercenaries any deck may run. */
	faction: string;
}

/** Owned copies per card id and printing. */
export type OwnedCounts = Record<string, Partial<Record<PrintingStyle, number>>>;

/** The faction filter value for cards without a faction ("đánh thuê"); no faction id is `none`. */
export const FACTIONLESS = "none";

export const DEFAULT_FILTER: CatalogFilter = { query: "", rarity: "all", art: "all", effect: "all", token: "all", owned: "all", faction: "all", series: "all" };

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

/**
 * True for a real card with no rules at all: no effect and no keyword (Khiêu khích, Bất tử, Thu hồi,
 * a cost, Tự huỷ). A keyword alone counts as an effect. A token is never missing an effect.
 */
export function missingEffect(card: CardInfo): boolean {
	return !card.token && !hasRules(card);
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

/** The series the cards belong to, one entry each, by code (tokens have none). */
export function catalogSeries(cards: CardInfo[]): { code: string; name: string }[] {
	const seen = new Map<string, string>();
	for (const card of cards) if (card.series && !seen.has(card.series.code)) seen.set(card.series.code, card.series.name);
	return [...seen].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)).map(([code, name]) => ({ code, name }));
}

/** Groups collection entries by card id, then printing. */
export function ownedCounts(entries: CollectionEntry[]): OwnedCounts {
	const owned: OwnedCounts = {};
	for (const entry of entries) (owned[entry.card_id] ??= {})[entry.printing] = entry.count;
	return owned;
}

/** Total copies of a card over every printing. */
export function ownedTotal(counts: OwnedCounts[string] | undefined): number {
	return Object.values(counts ?? {}).reduce((sum, count) => sum + (count ?? 0), 0);
}

/** `owned` filters only when the owned map is known (the collection loaded). */
export function filterCatalog(cards: CardInfo[], f: CatalogFilter, owned?: OwnedCounts): CardInfo[] {
	const query = foldText(f.query.trim());
	return cards.filter((card) => {
		if (f.series !== "all" && card.series?.code !== f.series) return false;
		if (f.faction === FACTIONLESS) {
			if (card.faction) return false;
		} else if (f.faction !== "all" && card.faction !== f.faction) return false;
		if (f.token === "hide" && card.token) return false;
		if (f.token === "only" && !card.token) return false;
		if (f.rarity !== "all" && card.rarity !== f.rarity) return false;
		if (f.art === "yes" && missingArt(card)) return false;
		if (f.art === "no" && !missingArt(card)) return false;
		if (f.effect === "yes" && !hasRules(card)) return false;
		if (f.effect === "no" && !missingEffect(card)) return false;
		if (owned && f.owned === "yes" && ownedTotal(owned[card.id]) < 1) return false;
		if (owned && f.owned === "no" && ownedTotal(owned[card.id]) >= 1) return false;
		if (query && !foldText(card.name).includes(query) && !foldText(card.name_vi ?? "").includes(query) && !foldText(card.id).includes(query)) return false;
		return true;
	});
}

/** Keeps a list cursor inside `0..length-1`; `-1` when the list is empty. */
export function clampCursor(cursor: number, length: number): number {
	if (length <= 0) return -1;
	return Math.min(Math.max(cursor, 0), length - 1);
}
