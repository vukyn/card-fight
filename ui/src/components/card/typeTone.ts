import type { FrameType } from "@/utils";

export type TonePart = "edge" | "ink" | "rim" | "band";

const SUFFIX: Record<TonePart, string> = { edge: "", ink: "Ink", rim: "Rim", band: "Band" };

/**
 * Theme token of a spell's or trap's frame tone (`card.spell`, `card.trapInk`, …). `edge` is the
 * tone itself: border, art window edge, footer strip and emblem fill.
 */
export function typeTone(type: FrameType, part: TonePart): string {
	return `card.${type}${SUFFIX[part]}`;
}
