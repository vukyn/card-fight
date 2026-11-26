import type { Card, Faction, Keyword, Rarity } from "@/types";
import { factionLabel } from "@/utils";

export type CardSize = "board" | "hand" | "detail";
export type CardState = "idle" | "cursor" | "selected" | "dimmed" | "used";

/** What every printing's face component receives; CardFace owns size box, stance and state. */
export interface FaceProps {
	card: Card;
	image?: string;
	/** Drawn as a small mark in the face's corner; absent when the catalogue has no entry for the card. */
	rarity?: Rarity;
	size: CardSize;
	/** ATK a unit gained from effects (display only): the table face adds it, the detail face shows it beside the base. */
	atkBonus?: number;
	/** Keyword catalogue the card's cost, self-destruct and trigger are looked up in; without it the rules show plain labels. */
	keywords?: Keyword[];
	/** Faction catalogue for the faction names in the cost; without it the id shows. */
	factions?: Faction[];
	/** TEMPORARY (owner picks one, then this prop goes): faction tag beside the rarity gem, or on its own line under the name. */
	factionPlacement?: FactionPlacement;
}

export type FactionPlacement = "rarity" | "under-name";

/** Fixed boxes for the table sizes, 63:88. `detail` fills its panel's width instead. */
export const CARD_BOX: Record<Exclude<CardSize, "detail">, { w: number; h: number }> = {
	board: { w: 80, h: 112 },
	hand: { w: 92, h: 128 },
};

/**
 * Tallest the rules text may grow on a detail face, about a third of the 63:88 card (in the
 * card's container width units), so the art keeps the rest; longer rules shrink their font.
 */
export const RULES_MAX_H = "45cqw";

export const CARD_RADIUS: Record<CardSize, string> = {
	board: "6px",
	hand: "7px",
	detail: "10px",
};

/**
 * Name font size. On the table the size is fixed and a long name ends in "…" (the detail panel
 * shows it whole). At detail size the font shrinks with the name's length so it fits the band:
 * `charsPerBand` is roughly how many characters of the face's font fill the band at 1cqw each,
 * lower for wider lettering (bold uppercase).
 */
export function nameFontSize(size: CardSize, name: string, tableSize: string, charsPerBand = 110): string {
	if (size !== "detail") return tableSize;
	const perChar = charsPerBand / Math.max(name.length, 1);
	return `clamp(11px, min(8cqw, ${perChar.toFixed(2)}cqw), 22px)`;
}

/**
 * Share of the name band an inline tag takes (0 when none): detail faces shrink the name font by
 * the remainder so the whole name still fits beside the tag.
 */
export function inlineTagShare(card: Card, factions: Faction[] | undefined, placement: FactionPlacement): number {
	if (placement !== "rarity" || !card.faction || card.token) return 0;
	return Math.min(0.5, 0.05 + 0.03 * factionLabel(card.faction, factions).length);
}
