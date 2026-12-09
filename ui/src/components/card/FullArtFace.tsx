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
import { CHAMFER, chamfer } from "./typeShape";
import { typeTone } from "./typeTone";
import { CARD_RADIUS, RULES_MAX_H, type CardSize, type FaceProps, nameFontSize } from "./faceProps";

const SPEC: Record<CardSize, {
	border: string;
	/** A spell's or trap's border: one step thicker, so its tone reads on the felt. */
	typeBorder: string;
	padX: string;
	padY: string;
	name: string;
	stat: string;
	chipX: string;
	chipRadius: string;
	/** Detail only: effect text never shows on the table. */
	effect?: string;
}> = {
	board: { border: "2px", typeBorder: "3px", padX: "4px", padY: "3px", name: "10px", stat: "11px", chipX: "5px", chipRadius: "4px" },
	hand: { border: "2px", typeBorder: "3px", padX: "5px", padY: "4px", name: "11px", stat: "12px", chipX: "6px", chipRadius: "5px" },
	detail: {
		border: "clamp(2px, 1.5cqw, 3px)",
		typeBorder: "clamp(3px, 2cqw, 4px)",
		padX: "5cqw",
		padY: "4cqw",
		name: "clamp(12px, 8cqw, 22px)",
		stat: "clamp(12px, 8cqw, 20px)",
		chipX: "4.5cqw",
		chipRadius: "clamp(4px, 4cqw, 8px)",
		effect: "clamp(8px, 4cqw, 12px)",
	},
};

const TEXT_SHADOW = "0 1px 2px rgba(0, 0, 0, 0.85)";

/**
 * Printing "Tràn viền": art covers the card, name and stats sit on dark fades, red ATK / blue DEF chips.
 * A token gets a silver dashed frame and a circled "T" instead of the rarity gem. A spell or trap gets
 * a thicker frame in its type's tone, the type emblem before its name, an art layer in its type's
 * shape (arched top / cut corners, the tone showing around it) and a thin tone strip in place of the
 * stat chips.
 */
export function FullArtFace({ card, image, focusY, eager, thumb, rarity, size, atkBonus, defBonus, keywords, factions, tags }: FaceProps) {
	const spec = SPEC[size];
	const showRules = size === "detail" && hasRules(card);
	const token = card.token === true;
	const type = frameType(card);
	const edge = token ? "token.edge" : type ? typeTone(type, "edge") : "fullart.frame";

	return (
		<Box
			data-token-frame={token || undefined}
			position="relative"
			w="100%"
			h="100%"
			overflow="hidden"
			rounded={CARD_RADIUS[size]}
			borderWidth={type ? spec.typeBorder : spec.border}
			borderStyle={token ? "dashed" : "solid"}
			borderColor={edge}
			bg={type ? edge : "fullart.pattern"}
			color="white"
			fontFamily="body"
			lineHeight="1.25"
		>
			{type ? (
				<Box
					data-window={type}
					position="absolute"
					inset="0"
					overflow="hidden"
					bg="fullart.pattern"
					css={type === "spell" ? { borderRadius: "50% 50% 0 0 / 16% 16% 0 0" } : { clipPath: chamfer(`calc(${CHAMFER[size]} * 1.4)`) }}
				>
					<CardArt src={image} alt="" fit="bleed" focusY={focusY} eager={eager} thumb={thumb} />
				</Box>
			) : (
				<Box position="absolute" inset="0">
					<CardArt src={image} alt="" fit="bleed" focusY={focusY} eager={eager} thumb={thumb} />
				</Box>
			)}
			<Box
				position="absolute"
				top="0"
				left="0"
				right="0"
				px={spec.padX}
				pt={spec.padY}
				pb={`calc(${spec.padY} * 3)`}
				bgGradient="to-b"
				gradientFrom="blackAlpha.800"
				gradientTo="transparent"
			>
				<Flex align="center" gap="1">
					{type && <TypeEmblem card={card} type={type} size={size} />}
					<Text flex="1" minW="0" truncate title={card.name} fontSize={nameFontSize(size, card.name, spec.name, undefined, !!type)} fontWeight="700" textShadow={TEXT_SHADOW}>
						{card.name}
					</Text>
					{token ? <TokenMark size={size} /> : rarity && <RarityMark rarity={rarity} size={size} />}
				</Flex>
			</Box>
			<Flex
				direction="column"
				gap={spec.padY}
				position="absolute"
				bottom="0"
				left="0"
				right="0"
				px={spec.padX}
				pb={spec.padY}
				pt={`calc(${spec.padY} * 4)`}
				bgGradient="to-t"
				gradientFrom="blackAlpha.900"
				gradientTo="transparent"
			>
				{showRules && (
					<FitText fontSize={spec.effect!} maxH={RULES_MAX_H} fontStyle="italic" textShadow={TEXT_SHADOW}>
						<RulesText card={card} keywords={keywords} factions={factions} tags={tags} />
					</FitText>
				)}
				{type ? (
					<TypeFooter type={type} size={size} rounded="2px" />
				) : (
					<Flex justify="space-between" fontSize={spec.stat} fontWeight="800" lineHeight="1.35">
						<Box as="span" px={spec.chipX} rounded={spec.chipRadius} bg="fullart.atk">
							<StatValue label="ATK" value={card.atk} size={size} bonus={atkBonus} />
						</Box>
						<Box as="span" px={spec.chipX} rounded={spec.chipRadius} bg="fullart.def">
							<StatValue label="DEF" value={card.def} size={size} bonus={defBonus} />
						</Box>
					</Flex>
				)}
			</Flex>
		</Box>
	);
}
