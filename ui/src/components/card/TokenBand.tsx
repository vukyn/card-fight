import { Box } from "@chakra-ui/react";
import type { CardSize } from "./faceProps";

const SPEC: Record<CardSize, { font: string; padX: string; border: string; radius: string }> = {
	board: { font: "7px", padX: "3px", border: "1px", radius: "3px" },
	hand: { font: "8px", padX: "4px", border: "1px", radius: "3px" },
	detail: { font: "clamp(9px, 5.5cqw, 14px)", padX: "2.5cqw", border: "clamp(1px, 0.6cqw, 2px)", radius: "clamp(3px, 2cqw, 5px)" },
};

export interface TokenBandProps {
	size: CardSize;
	/**
	 * `corner`: flush in the top-right corner of the art window it sits in.
	 * `hang`: a free tab just under the row it sits in (the full-art face, whose art fills the card).
	 */
	placement?: "corner" | "hang";
}

/**
 * The `TOKEN` tab a token card wears in the corner a real card keeps for its rarity gem. It is laid
 * over the art rather than in the name row, so the name keeps its full width even at board size.
 * The label names it for screen readers; a token has no rarity.
 */
export function TokenBand({ size, placement = "corner" }: TokenBandProps) {
	const spec = SPEC[size];
	const hang = placement === "hang";
	return (
		<Box
			role="img"
			aria-label="Token"
			data-token-band
			position="absolute"
			top={hang ? "100%" : "0"}
			right="0"
			mt={hang ? "2px" : undefined}
			zIndex="1"
			px={spec.padX}
			bg="token.tab"
			color="token.ink"
			borderStyle="solid"
			borderColor="token.edge"
			// In the corner only the two inner sides show; hanging free, all four do.
			borderWidth={hang ? spec.border : `0 0 ${spec.border} ${spec.border}`}
			borderRadius={hang ? spec.radius : `0 0 0 ${spec.radius}`}
			fontFamily="body"
			fontSize={spec.font}
			fontWeight="800"
			letterSpacing="0.08em"
			lineHeight="1.35"
			whiteSpace="nowrap"
			pointerEvents="none"
		>
			TOKEN
		</Box>
	);
}
