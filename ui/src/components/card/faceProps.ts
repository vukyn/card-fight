import type { Card } from "@/types";

export type CardSize = "board" | "hand" | "detail";
export type CardState = "idle" | "cursor" | "selected" | "dimmed" | "used";

/** What every skin's face component receives; CardFace owns size box, stance and state. */
export interface FaceProps {
	card: Card;
	image?: string;
	size: CardSize;
	effectText?: string;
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
export function visibleEffect(size: CardSize, effectText?: string): string | undefined {
	const text = effectText?.trim();
	return text && size === "detail" ? text : undefined;
}
