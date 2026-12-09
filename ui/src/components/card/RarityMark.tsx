import { Box } from "@chakra-ui/react";
import type { Rarity } from "@/types";
import { useTranslation } from "react-i18next";
import { rarityLabel } from "@/utils";
import type { CardSize } from "./faceProps";

const GEM: Record<CardSize, string> = {
	board: "8px",
	hand: "9px",
	detail: "clamp(10px, 6cqw, 18px)",
};

export interface RarityMarkProps {
	rarity: Rarity;
	size: CardSize;
}

/**
 * A gem in a card's top corner, coloured by rarity (tokens `rarity.*`). The accessible label carries
 * the Vietnamese rarity name, so the colour is never the only cue; a legendary gem also gets a halo.
 */
export function RarityMark({ rarity, size }: RarityMarkProps) {
	const { t } = useTranslation();
	return (
		<Box
			role="img"
			aria-label={t("cards.rarityAria", { rarity: rarityLabel(rarity) })}
			data-rarity={rarity}
			flexShrink={0}
			w={GEM[size]}
			h={GEM[size]}
			bg={`rarity.${rarity}`}
			borderWidth="1px"
			borderStyle="solid"
			borderColor="rgba(0, 0, 0, 0.65)"
			transform="rotate(45deg) scale(0.8)"
			boxShadow={rarity === "legendary" ? "0 0 4px 1px {colors.rarity.legendary}" : undefined}
		/>
	);
}
