import { Box } from "@chakra-ui/react";
import type { FrameType } from "@/utils";
import type { CardSize } from "./faceProps";
import { typeTone } from "./typeTone";

// Well under the stat row it replaces (`stat * 1.35`); the art window takes the freed height.
const STRIP_H: Record<CardSize, string> = { board: "5px", hand: "6px", detail: "clamp(5px, 3cqw, 10px)" };

export interface TypeFooterProps {
	type: FrameType;
	size: CardSize;
	rounded: string;
}

/**
 * The footer of a spell or trap, where a monster has ATK/DEF: a thin strip of the type's tone and
 * nothing in it, no words at any size. Decorative: the type emblem carries the accessible name.
 */
export function TypeFooter({ type, size, rounded }: TypeFooterProps) {
	return <Box aria-hidden data-type-line={type} flexShrink={0} h={STRIP_H[size]} rounded={rounded} bg={typeTone(type, "edge")} />;
}
