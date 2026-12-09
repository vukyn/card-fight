import type { Card, Faction, Keyword, Rarity, Tag } from "@/types";

export type CardSize = "board" | "hand" | "detail";
export type CardState = "idle" | "cursor" | "selected" | "dimmed" | "used";

/** What every printing's face component receives; CardFace owns size box, stance and state. */
export interface FaceProps {
	card: Card;
	image?: string;
	/** Vertical art focus, 0-100 % from the top (`focus_y`); absent = `CardArt`'s default for the face. */
	focusY?: number;
	/** Load the art at once instead of when it nears the viewport (see `CardArt`). */
	eager?: boolean;
	/** Show the art's small thumbnail instead of the full file (see `CardArt`); `CardFace` sets it from the size. */
	thumb?: boolean;
	/** Drawn as a small mark in the face's corner; absent when the catalogue has no entry for the card. */
	rarity?: Rarity;
	size: CardSize;
	/** ATK a unit gained from effects (display only): the table face adds it, the detail face shows it beside the base. */
	atkBonus?: number;
	/** DEF a unit gained from effects, shown like `atkBonus` (EFX-059). */
	defBonus?: number;
	/** Keyword catalogue the card's cost, self-destruct and trigger are looked up in; without it the rules show plain labels. */
	keywords?: Keyword[];
	/** Faction catalogue for the faction names in the cost; without it the id shows. */
	factions?: Faction[];
	/** Tag catalogue for the Nhóm in a summon restriction; without it the line has no label. */
	tags?: Tag[];
}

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
 * lower for wider lettering (bold uppercase). `emblem` is true when a type emblem (spell, trap)
 * leads the band: the name then has only `EMBLEM_BAND_SHARE` of it.
 */
export function nameFontSize(size: CardSize, name: string, tableSize: string, charsPerBand = 110, emblem = false): string {
	if (size !== "detail") return tableSize;
	const perChar = (charsPerBand * (emblem ? EMBLEM_BAND_SHARE : 1)) / Math.max(name.length, 1);
	return `clamp(11px, min(8cqw, ${perChar.toFixed(2)}cqw), 22px)`;
}

/** Share of the name band left to the name beside a type emblem (the emblem and its gap take the rest). */
export const EMBLEM_BAND_SHARE = 0.75;
