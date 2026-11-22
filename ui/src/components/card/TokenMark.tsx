import { Box } from "@chakra-ui/react";
import type { CardSize } from "./faceProps";

// About the footprint of the rarity gem (`RarityMark`), whose rotated square spans roughly its
// width x 1.13: a circle this size takes the same corner without crowding the name.
// `stroke` thickens the "T" past the UI font's heaviest weight so it reads as bold at every size.
const DOT: Record<CardSize, { size: string; font: string; ring: string; stroke: string }> = {
	board: { size: "10px", font: "7.5px", ring: "1px", stroke: "0.4px" },
	hand: { size: "11px", font: "8.5px", ring: "1px", stroke: "0.45px" },
	detail: { size: "clamp(12px, 7cqw, 21px)", font: "clamp(8.5px, 5.2cqw, 15px)", ring: "clamp(1px, 0.7cqw, 2px)", stroke: "clamp(0.45px, 0.35cqw, 1px)" },
};

export interface TokenMarkProps {
	size: CardSize;
	/** `ink` keeps the manga face black and white; `silver` is every other face. */
	tone?: "silver" | "ink";
}

/**
 * A token's mark: a small circled "T" in the name row, where a real card has its rarity gem (a token
 * has no rarity). The label names it for screen readers.
 */
export function TokenMark({ size, tone = "silver" }: TokenMarkProps) {
	const dot = DOT[size];
	const ink = tone === "ink";
	return (
		<Box
			role="img"
			aria-label="Token"
			data-token-mark
			flexShrink={0}
			display="inline-flex"
			alignItems="center"
			justifyContent="center"
			w={dot.size}
			h={dot.size}
			rounded="full"
			bg={ink ? "manga.paper" : "token.tab"}
			color={ink ? "manga.ink" : "token.ink"}
			borderWidth={dot.ring}
			borderStyle="solid"
			borderColor={ink ? "manga.ink" : "token.edge"}
			fontFamily="body"
			fontSize={dot.font}
			fontWeight="900"
			lineHeight="1"
			css={{ WebkitTextStroke: `${dot.stroke} currentColor` }}
		>
			<Box as="span" aria-hidden>
				T
			</Box>
		</Box>
	);
}
