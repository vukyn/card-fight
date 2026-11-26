import { Fragment } from "react";
import { Box } from "@chakra-ui/react";

/**
 * A spell's type line ("PHÉP · Dùng ngay"), drawn where a monster shows ATK/DEF: one band in the
 * Lá Phép tone (`card.spell`). Each face passes its own stat size and corner rounding. It wraps
 * on the narrow table sizes, so the whole line always shows.
 */
export function SpellTypeLine({ text, fontSize, px, rounded }: { text: string; fontSize: string; px: string; rounded: string }) {
	return (
		<Box
			data-spell-type
			flexShrink={0}
			px={px}
			rounded={rounded}
			bg="card.spell"
			color="card.spellInk"
			fontFamily="body"
			fontSize={fontSize}
			fontWeight="700"
			lineHeight="1.35"
			textAlign="center"
		>
			{/* On a narrow table card the line wraps after "PHÉP ·", never inside the kind. */}
			{text.split(" · ").map((part, index, parts) => (
				<Fragment key={part}>
					{index > 0 && " "}
					<Box as="span" whiteSpace="nowrap">
						{index < parts.length - 1 ? `${part} ·` : part}
					</Box>
				</Fragment>
			))}
		</Box>
	);
}
