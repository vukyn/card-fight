import { useTranslation } from "react-i18next";
import { Box, Button, chakra, Flex, Stack, Text } from "@chakra-ui/react";
import type { CardInfo, Faction, Keyword, PrintingStyle, Tag } from "@/types";
import { CardFace, CardTypeText, FactionLine, RulesText, TagLine } from "@/components/card";
import { collectorCode, hasRules, printingLabel, rarityLabel, type OwnedCounts } from "@/utils";
import { cardOf } from "@/components/catalog/cardOf";

export interface DeckCardDetailProps {
	card: CardInfo;
	keywords?: Keyword[];
	factions?: Faction[];
	/** Tag catalogue for the `Nhóm` line; without it the ids show. */
	tags?: Tag[];
	owned: OwnedCounts;
	/** The printing Enter / `Thêm vào deck` adds. */
	printing: PrintingStyle;
	onChoose(printing: PrintingStyle): void;
	/** Why one more copy cannot go in (the add button is then disabled), or undefined. */
	blocked?: string;
	onAdd(): void;
}

/** The highlighted card in the editor: the chosen printing's face, every printing with its owned count to choose from, and the add button. */
export function DeckCardDetail({ card, keywords, factions, tags, owned, printing, onChoose, blocked, onAdd }: DeckCardDetailProps) {
	const { t } = useTranslation();
	const face = card.printings.find((entry) => entry.style === printing) ?? card.printings[0];
	const heading = card.series && card.no !== undefined ? `${collectorCode({ series: card.series, no: card.no })}${card.rarity ? ` · ${rarityLabel(card.rarity)}` : ""}` : "";
	return (
		<Stack gap="3">
			<Box>
				<Text fontSize="md" fontWeight="700" color="panel.fg">
					{card.name}
				</Text>
				<Text fontSize="sm" color="panel.muted">
					{heading}
				</Text>
				<CardTypeText card={cardOf(card)} />
			</Box>
			<FactionLine faction={card.faction} factions={factions} />
			<TagLine tagIds={card.tags} tags={tags} />
			<Flex justify="center">
				<Box w="56">
					<CardFace card={cardOf(card)} image={face?.image} focusY={face?.focus_y} style={face?.style ?? "normal"} rarity={card.rarity} size="detail" keywords={keywords} factions={factions} tags={tags} />
				</Box>
			</Flex>
			<Stack gap="1">
				<Text fontSize="xs" fontWeight="600" color="panel.muted">
					{t("decks.detail.printings")}
				</Text>
				<Flex role="radiogroup" aria-label={t("decks.detail.printingsAria")} gap="1.5" wrap="wrap" data-native-keys>
					{card.printings.map((entry) => {
						const chosen = entry.style === printing;
						const have = owned[card.id]?.[entry.style] ?? 0;
						return (
							<chakra.button
								key={entry.style}
								type="button"
								role="radio"
								aria-checked={chosen}
								data-printing={entry.style}
								onClick={() => onChoose(entry.style)}
								px="2"
								py="1"
								rounded="md"
								fontSize="xs"
								cursor="pointer"
								borderWidth="1px"
								borderColor={chosen ? "cursor.ring" : "table.zoneLine"}
								bg={chosen ? "cursor.ring" : "transparent"}
								color={chosen ? "cursor.ink" : "panel.fg"}
								fontWeight={chosen ? "700" : "500"}
							>
								{printingLabel(entry.style)} · {have > 0 ? t("decks.detail.have", { have }) : t("decks.detail.haveNone")}
							</chakra.button>
						);
					})}
				</Flex>
			</Stack>
			<Button size="sm" onClick={onAdd} disabled={blocked !== undefined} bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} data-native-keys>
				{t("decks.detail.add")}
			</Button>
			{blocked && (
				<Text data-add-blocked fontSize="xs" color="stat.atk">
					{blocked}
				</Text>
			)}
			<Box fontSize="sm" color="panel.fg">
				{hasRules(cardOf(card)) ? <RulesText card={cardOf(card)} keywords={keywords} factions={factions} tags={tags} /> : <Text color="panel.muted">{t("catalog.detail.noEffect")}</Text>}
			</Box>
		</Stack>
	);
}
