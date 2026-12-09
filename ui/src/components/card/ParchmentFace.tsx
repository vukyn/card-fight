import type { ReactNode } from "react";
import { Box, Flex, Text } from "@chakra-ui/react";
import { CardArt } from "./CardArt";
import { frameType, hasRules } from "@/utils";
import { RulesText } from "./RulesText";
import { FitText } from "./FitText";
import { RarityMark } from "./RarityMark";
import { StatValue } from "./StatValue";
import { TokenMark } from "./TokenMark";
import { TypeEmblem } from "./TypeEmblem";
import { TypeFooter } from "./TypeFooter";
import { TypeWindow } from "./TypeWindow";
import { typeTone } from "./typeTone";
import { CARD_RADIUS, RULES_MAX_H, type CardSize, type FaceProps, nameFontSize } from "./faceProps";

// Detail size scales with the panel through container units (CardFace makes
// the card box an inline-size container); the table sizes are fixed pixels.
const SPEC: Record<CardSize, {
	border: string;
	rim: string;
	pad: string;
	gap: string;
	name: string;
	nameX: string;
	nameY: string;
	stat: string;
	statX: string;
	/** Detail only: effect text never shows on the table. */
	effect?: string;
	artBorder: string;
}> = {
	board: { border: "2px", rim: "1px", pad: "3px", gap: "3px", name: "10px", nameX: "3px", nameY: "1px", stat: "11px", statX: "5px", artBorder: "1px" },
	hand: { border: "2px", rim: "1px", pad: "4px", gap: "4px", name: "11px", nameX: "4px", nameY: "2px", stat: "12px", statX: "6px", artBorder: "1.5px" },
	detail: {
		border: "clamp(2px, 2cqw, 4px)",
		rim: "clamp(1px, 1.3cqw, 3px)",
		// Tight frame: every cqw of padding comes out of the art window's height.
		pad: "3cqw",
		gap: "2.5cqw",
		name: "clamp(12px, 7.5cqw, 22px)",
		nameX: "3.5cqw",
		nameY: "1cqw",
		stat: "clamp(11px, 6.5cqw, 19px)",
		statX: "5cqw",
		effect: "clamp(8px, 4cqw, 12px)",
		artBorder: "clamp(1px, 1.3cqw, 3px)",
	},
};

/**
 * Printing "Thường": cream card, bronze border, name band, framed art, round stat pills.
 * A token swaps the cream paper for cool silver paper, the bronze border for a silver dashed one and
 * the rarity gem for a circled "T". A spell or trap takes its type's tone (azure / magenta-rose) for
 * border, rim and bands, leads its name with the type emblem, shapes its art window (arched / cut
 * corners) and has a thin tone strip in place of the stats.
 */
export function ParchmentFace({ card, image, focusY, eager, thumb, rarity, size, atkBonus, defBonus, keywords, factions, tags, artOverlay }: FaceProps & {
	/** Laid over the art and clipped to its frame (the foil sheen). */
	artOverlay?: ReactNode;
}) {
	const spec = SPEC[size];
	const showRules = size === "detail" && hasRules(card);
	const token = card.token === true;
	const type = frameType(card);
	const edge = token ? "token.edge" : type ? typeTone(type, "edge") : "parchment.edge";
	const band = token ? "token.band" : type ? typeTone(type, "band") : "parchment.band";
	const rim = token ? "token.band" : type ? typeTone(type, "rim") : "parchment.rim";
	const art = (
		<>
			<CardArt src={image} alt="" fit="frame" focusY={focusY} eager={eager} thumb={thumb} />
			{artOverlay}
		</>
	);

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
			bg={token ? "token.paper" : "parchment.bg"}
			color="parchment.ink"
			borderWidth={spec.border}
			borderStyle={token ? "dashed" : "solid"}
			borderColor={edge}
			boxShadow={`inset 0 0 0 ${spec.rim} {colors.${rim}}`}
			fontFamily="parchment"
			lineHeight="1.25"
		>
			<Flex flexShrink={0} align="center" gap="1" px={spec.nameX} py={spec.nameY} rounded="3px" bg={band}>
				{type && <TypeEmblem card={card} type={type} size={size} />}
				<Text flex="1" minW="0" truncate title={card.name} fontSize={nameFontSize(size, card.name, spec.name, undefined, !!type)} fontWeight="700">
					{card.name}
				</Text>
				{token ? <TokenMark size={size} /> : rarity && <RarityMark rarity={rarity} size={size} />}
			</Flex>
			{type ? (
				<TypeWindow type={type} size={size} border={spec.artBorder} edge={edge}>
					{art}
				</TypeWindow>
			) : (
				<Box flex="1" minH="0" borderWidth={spec.artBorder} borderStyle="solid" borderColor={edge} rounded="3px" overflow="hidden" position="relative">
					{art}
				</Box>
			)}
			{showRules && (
				<FitText
					fontSize={spec.effect!}
					maxH={RULES_MAX_H}
					fontStyle="italic"
					px={spec.nameX}
					py={spec.nameY}
					rounded="3px"
					bg={band}
				>
					<RulesText card={card} keywords={keywords} factions={factions} tags={tags} tone="light" />
				</FitText>
			)}
			{type ? (
				<TypeFooter type={type} size={size} rounded="2px" />
			) : (
				/* Stats use the UI sans: Georgia's old-style figures read small at table size. */
				<Flex flexShrink={0} justify="space-between" fontFamily="body" fontSize={spec.stat} fontWeight="700" lineHeight="1.35">
					<Box as="span" px={spec.statX} rounded="full" bg="parchment.ink" color={token ? "token.paper" : "parchment.bg"}>
						<StatValue label="ATK" value={card.atk} size={size} bonus={atkBonus} />
					</Box>
					<Box as="span" px={spec.statX} rounded="full" bg="parchment.ink" color={token ? "token.paper" : "parchment.bg"}>
						<StatValue label="DEF" value={card.def} size={size} bonus={defBonus} />
					</Box>
				</Flex>
			)}
		</Flex>
	);
}
