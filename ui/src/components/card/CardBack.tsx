import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import { CARD_BOX, CARD_RADIUS } from "./faceProps";

export interface CardBackProps {
	size: "board" | "hand";
	/** Shown in the centre medallion, e.g. cards left in the deck. */
	count?: number;
}

// Diamond lattice over a deep plum ground; the medallion is this game's own mark.
const LATTICE =
	"repeating-linear-gradient(45deg, {colors.cardBack.pattern} 0 2px, transparent 2px 9px), repeating-linear-gradient(-45deg, {colors.cardBack.pattern} 0 2px, transparent 2px 9px)";

/** The face-down side of a card (deck, opponent's hand). Same back for every printing. */
export function CardBack({ size, count }: CardBackProps) {
	const { t } = useTranslation();
	const box = CARD_BOX[size];
	const medallion = size === "board" ? 34 : 40;

	return (
		<Flex
			data-testid="card-back"
			data-size={size}
			flexShrink={0}
			align="center"
			justify="center"
			w={`${box.w}px`}
			h={`${box.h}px`}
			rounded={CARD_RADIUS[size]}
			bg="cardBack.bg"
			bgImage={LATTICE}
			borderWidth="2px"
			borderStyle="solid"
			borderColor="cardBack.edge"
			outline="1px solid"
			outlineColor="cardBack.edge"
			outlineOffset="-6px"
		>
			<Flex
				align="center"
				justify="center"
				w={`${medallion}px`}
				h={`${medallion}px`}
				rounded="full"
				bg="cardBack.bg"
				borderWidth="2px"
				borderStyle="solid"
				borderColor="cardBack.edge"
				boxShadow="0 0 0 3px {colors.cardBack.bg}"
			>
				{count === undefined ? (
					<Box aria-hidden w="40%" h="40%" bg="cardBack.edge" transform="rotate(45deg)" rounded="2px" />
				) : (
					<Text color="cardBack.fg" fontWeight="700" fontSize={size === "board" ? "13px" : "15px"} lineHeight="1">
						{count}
						<VisuallyHidden> {t("cards.unit")}</VisuallyHidden>
					</Text>
				)}
			</Flex>
		</Flex>
	);
}
