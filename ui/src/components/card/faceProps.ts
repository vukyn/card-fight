import type { Card, Keyword, Rarity } from "@/types";

export type CardSize = "board" | "hand" | "detail";
export type CardState = "idle" | "cursor" | "selected" | "dimmed" | "used";

/** What every printing's face component receives; CardFace owns size box, stance and state. */
export interface FaceProps {
	card: Card;
	image?: string;
	/** Drawn as a small mark in the face's corner; absent when the catalogue has no entry for the card. */
	rarity?: Rarity;
	size: CardSize;
	/** A card's effect: the trigger keyword id and the body. Shown at detail size only. */
	effect?: CardEffect;
	/** Keyword catalogue the trigger is looked up in; without it only the body is drawn. */
	keywords?: Keyword[];
}

export interface CardEffect {
	trigger?: string;
	text: string;
}

/** Fixed boxes for the table sizes, 63:88. `detail` fills its panel's width instead. */
export const CARD_BOX: Record<Exclude<CardSize, "detail">, { w: number; h: number }> = {
	board: { w: 80, h: 112 },
	hand: { w: 92, h: 128 },
};

export const CARD_RADIUS: Record<CardSize, string> = {
	board: "6px",
	hand: "7px",
	detail: "10px",
};

/** Effect text is unreadable on the table (board and hand); only the detail panel shows it. */
export function visibleEffect(size: CardSize, effect?: CardEffect): CardEffect | undefined {
	const text = effect?.text.trim();
	return text && size === "detail" ? { trigger: effect?.trigger, text } : undefined;
}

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
