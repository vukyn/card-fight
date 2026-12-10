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

/** How `CardArt` lays the art out: in the parchment window, over the whole card, or in the manga window. */
export type ArtFit = "frame" | "bleed" | "tone";

/**
 * Default vertical focus per fit. The framed windows (`frame`, `tone`) are wider than the portrait
 * art, so `cover` crops it top and bottom: 20% keeps a figure's head, which usually sits in the
 * upper third. Full art nearly matches the card's ratio and stays centred.
 */
export const DEFAULT_FOCUS_Y: Record<ArtFit, number> = { frame: 20, tone: 20, bleed: 50 };

const ART_PREFIX = "/cards/img/";

/**
 * The small thumbnail of a served art URL: `/cards/img/<stem>.<ext>` -> `/cards/img/thumbs/<stem>.webp`
 * (`make thumbs`). Undefined for any other URL, so the caller keeps the full art.
 */
export function thumbUrl(src?: string): string | undefined {
	if (!src?.startsWith(ART_PREFIX)) return undefined;
	const name = src.slice(ART_PREFIX.length);
	const dot = name.lastIndexOf(".");
	if (name.includes("/") || dot <= 0) return undefined;
	return `${ART_PREFIX}thumbs/${name.slice(0, dot)}.webp`;
}

/** The URLs a card's art tries in order: its thumbnail first when `thumb` is set and it has one, then the full art. */
export function artCandidates(src: string | undefined, thumb: boolean): string[] {
	if (!src) return [];
	const small = thumb ? thumbUrl(src) : undefined;
	return small ? [small, src] : [src];
}
