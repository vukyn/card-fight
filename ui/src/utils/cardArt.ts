import type { Card, CardInfo, PrintingStyle } from "@/types";

export interface CardArtResult {
	style: PrintingStyle;
	image?: string;
	/** The printing's `focus_y`, when the card data sets one. */
	focusY?: number;
	info?: CardInfo;
}

/**
 * Which face and art a card shows; tokens are looked up by id like any card. The face is the
 * card's own printing when the catalogue has it, else `normal`; the image comes only from that
 * exact printing, never from another one.
 */
export function cardArt(catalog: Record<string, CardInfo>, card: Card): CardArtResult {
	const info = catalog[card.id];
	const own = info?.printings.find((printing) => printing.style === (card.printing ?? "normal"));
	if (own) return { style: own.style, image: own.image, ...(own.focus_y !== undefined && { focusY: own.focus_y }), info };
	return { style: "normal", image: undefined, info };
}

/** `BAS-001`: the series code and the card's number, padded to 3 digits. */
export function collectorCode(info: { series: { code: string }; no: number }): string {
	return `${info.series.code}-${String(info.no).padStart(3, "0")}`;
}
