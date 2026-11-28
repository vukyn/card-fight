import type { CardInfo, PackInfo, Rarity } from "@/types";

/** One card the shop fans out behind a pack: its name and the art of its normal printing. */
export interface ShowcaseCard {
	id: string;
	name: string;
	image: string;
}

const RAREST_FIRST: Rarity[] = ["legendary", "epic", "rare", "common"];

/**
 * The cards the shop shows off behind a pack: the rarest first, each rarity in the pack's own
 * order, only cards the catalogue knows with art on their normal printing, at most `limit`.
 */
export function packShowcase(pack: Pick<PackInfo, "cards">, catalog: Record<string, CardInfo>, limit = 4): ShowcaseCard[] {
	const out: ShowcaseCard[] = [];
	for (const rarity of RAREST_FIRST) {
		for (const card of pack.cards[rarity] ?? []) {
			if (out.length >= limit) return out;
			const info = catalog[card.id];
			const image = info?.printings?.find((printing) => printing.style === "normal")?.image;
			if (info && image) out.push({ id: card.id, name: info.name, image });
		}
	}
	return out;
}

/** `index` moved into `0..length-1`, wrapping both ways; 0 for an empty list. */
export function wrapIndex(index: number, length: number): number {
	return length > 0 ? ((index % length) + length) % length : 0;
}
