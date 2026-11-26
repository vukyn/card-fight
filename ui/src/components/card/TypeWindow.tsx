import type { ReactNode } from "react";
import { Box } from "@chakra-ui/react";
import type { FrameType } from "@/utils";
import type { CardSize } from "./faceProps";
import { ARCH, ARCH_SQUARE, CHAMFER, chamfer } from "./typeShape";

export interface TypeWindowProps {
	type: FrameType;
	size: CardSize;
	border: string;
	/** Colour token of the window's edge. */
	edge: string;
	/** Square bottom corners (manga); otherwise 3px, like a monster's window. */
	square?: boolean;
	children: ReactNode;
}

/**
 * A spell's or trap's art window in its type's shape: an arched top for a spell, cut corners for a
 * trap (a monster keeps the plain rectangle). It fills the face's free height, like the monster's.
 */
export function TypeWindow({ type, size, border, edge, square = false, children }: TypeWindowProps) {
	if (type === "spell") {
		return (
			<Box data-window={type} flex="1" minH="0" borderWidth={border} borderStyle="solid" borderColor={edge} overflow="hidden" position="relative" css={{ borderRadius: square ? ARCH_SQUARE : ARCH }}>
				{children}
			</Box>
		);
	}
	const c = CHAMFER[size];
	// A clipped box cannot draw its own border on the cut edges, so the edge colour is a backing
	// box and the art sits inset by the border width in the same polygon.
	return (
		<Box data-window={type} flex="1" minH="0" position="relative" bg={edge} css={{ clipPath: chamfer(c) }}>
			<Box position="absolute" inset={border} overflow="hidden" css={{ clipPath: chamfer(`calc(${c} - ${border} * 0.4)`) }}>
				{children}
			</Box>
		</Box>
	);
}
