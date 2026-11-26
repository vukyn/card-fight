import { Box, Flex, Text } from "@chakra-ui/react";
import { CardArt } from "./CardArt";
import { hasRules } from "@/utils";
import { RulesText } from "./RulesText";
import { FitText } from "./FitText";
import { FactionTag } from "./FactionTag";
import { RarityMark } from "./RarityMark";
import { StatValue } from "./StatValue";
import { TokenMark } from "./TokenMark";
import { CARD_RADIUS, RULES_MAX_H, type CardSize, type FaceProps, inlineTagShare, nameFontSize } from "./faceProps";

const SPEC: Record<CardSize, {
	border: string;
	pad: string;
	gap: string;
	name: string;
	/** Space between the name and its rule, so the rotated rarity gem never touches the rule. */
	nameGap: string;
	stat: string;
	statX: string;
	artBorder: string;
	effect?: string;
}> = {
	board: { border: "3px", pad: "3px", gap: "3px", name: "10px", nameGap: "2px", stat: "11px", statX: "5px", artBorder: "2px" },
	hand: { border: "3px", pad: "4px", gap: "4px", name: "11px", nameGap: "2px", stat: "12px", statX: "6px", artBorder: "2px" },
	detail: {
		border: "clamp(3px, 3cqw, 6px)",
		pad: "4cqw",
		gap: "4cqw",
		name: "clamp(12px, 8cqw, 22px)",
		nameGap: "clamp(3px, 2.5cqw, 7px)",
		stat: "clamp(11px, 7cqw, 19px)",
		statX: "5cqw",
		artBorder: "clamp(2px, 2cqw, 4px)",
		effect: "clamp(8px, 4cqw, 12px)",
	},
};

/**
 * "Manga": white paper, a thick ink border, screentone dots behind the art, heavy type.
 * A token keeps the ink (the face stays black and white) but dashes the border, and wears the
 * circled "T" (ink on paper) in place of the rarity gem.
 */
export function MangaFace({ card, image, rarity, size, atkBonus, keywords, factions, factionPlacement = "rarity" }: FaceProps) {
	const spec = SPEC[size];
	const showRules = size === "detail" && hasRules(card);
	const token = card.token === true;

	return (
		<Flex
			data-token-frame={token || undefined}
			direction="column"
			gap={spec.gap}
			w="100%"
			h="100%"
			p={spec.pad}
			overflow="hidden"
			rounded={CARD_RADIUS[size]}
			bg="manga.paper"
			color="manga.ink"
			borderWidth={spec.border}
			borderStyle={token ? "dashed" : "solid"}
			borderColor="manga.ink"
			fontFamily="body"
			lineHeight="1.25"
		>
			<Flex direction="column" flexShrink={0} pb={spec.nameGap} borderBottomWidth={spec.artBorder} borderBottomStyle="solid" borderColor="manga.ink">
				<Flex align="center" gap="1">
					<Text flex="1" minW="0" truncate title={card.name} fontSize={nameFontSize(size, card.name, spec.name, 88 * (1 - inlineTagShare(card, factions, factionPlacement)))} fontWeight="900" textTransform="uppercase">
						{card.name}
					</Text>
					{factionPlacement === "rarity" && <FactionTag card={card} factions={factions} size={size} tone="light" layout="inline" />}
					{token ? <TokenMark size={size} tone="ink" /> : rarity && <RarityMark rarity={rarity} size={size} />}
				</Flex>
				{factionPlacement === "under-name" && <FactionTag card={card} factions={factions} size={size} tone="light" layout="line" />}
			</Flex>
			<Box flex="1" minH="0" borderWidth={spec.artBorder} borderStyle="solid" borderColor="manga.ink" overflow="hidden">
				<CardArt src={image} alt="" fit="tone" />
			</Box>
			{showRules && (
				<FitText fontSize={spec.effect!} maxH={RULES_MAX_H} fontWeight="700">
					<RulesText card={card} keywords={keywords} factions={factions} tone="light" />
				</FitText>
			)}
			<Flex flexShrink={0} justify="space-between" fontSize={spec.stat} fontWeight="900" lineHeight="1.35">
				<Box as="span" px={spec.statX} bg="manga.ink" color="manga.paper">
					<StatValue label="ATK" value={card.atk} size={size} bonus={atkBonus} />
				</Box>
				<Box as="span" px={spec.statX} bg="manga.ink" color="manga.paper">
					<StatValue label="DEF" value={card.def} size={size} />
				</Box>
			</Flex>
		</Flex>
	);
}
