import { Box, Button, Flex, Stack, Text } from "@chakra-ui/react";
import type { CardInfo, Faction, Keyword } from "@/types";
import { CardFace, RulesText } from "@/components/card";
import { collectorCode, factionLabel, hasRules, MERCENARY_LABEL, PRINTING_LABEL, RARITY_LABEL, type OwnedCounts } from "@/utils";
import { cardOf } from "./cardOf";

export interface CatalogDetailProps {
	card: CardInfo;
	keywords?: Keyword[];
	/** Faction catalogue for the `Phe` line and the faction names in costs; without it the faction id shows, in no colour. */
	factions?: Faction[];
	/** Owned copies per card and printing; absent (collection not loaded): no ownership line. */
	owned?: OwnedCounts;
	/** Open the script / art record viewer; without them the names are plain text. */
	onOpenScript?: () => void;
	onOpenPrompt?: () => void;
}

/** Text colour of a faction on the dark panel: its token, or the panel colour when the catalogue does not know it (or the card has none). */
function factionColor(id: string | undefined, factions: Faction[] | undefined): string {
	const color = id ? factions?.find((faction) => faction.id === id)?.color : undefined;
	return color ? `${color}.textOnDark` : "panel.fg";
}

/** One card in full: every printing side by side, then effect, script file and art record. */
export function CatalogDetail({ card, keywords, factions, owned, onOpenScript, onOpenPrompt }: CatalogDetailProps) {
	const heading =
		card.token || !card.series || card.no === undefined
			? "Token"
			: `${collectorCode({ series: card.series, no: card.no })}${card.rarity ? ` · ${RARITY_LABEL[card.rarity]}` : ""}`;
	return (
		<Stack gap="3">
			<Box>
				<Text fontSize="md" fontWeight="700" color="panel.fg">
					{card.name}
				</Text>
				<Text data-collector fontSize="sm" color="panel.muted">
					{heading}
				</Text>
			</Box>
			<Flex gap="4" wrap="wrap" align="flex-start">
				{card.printings.map((printing) => (
					<Flex key={printing.style} direction="column" align="center" gap="1" w="52">
						<CardFace card={cardOf(card)} image={printing.image} style={printing.style} rarity={card.rarity} size="detail" keywords={keywords} factions={factions} />
						<Text fontSize="xs" color="panel.fg">
							{PRINTING_LABEL[printing.style]}
						</Text>
						{owned && !card.token && (
							<Text fontSize="xs" color="panel.fg" fontWeight="600">
								{(owned[card.id]?.[printing.style] ?? 0) > 0 ? `Đang có: ${owned[card.id]?.[printing.style]}` : "Chưa có"}
							</Text>
						)}
						{!printing.image && (
							<Text fontSize="xs" color="panel.muted">
								chưa có ảnh
							</Text>
						)}
					</Flex>
				))}
			</Flex>
			{!card.token && (
				<Text data-faction={card.faction ?? "none"} fontSize="sm" color="panel.fg">
					Phe:{" "}
					<Text as="span" fontWeight="700" color={factionColor(card.faction, factions)}>
						{card.faction ? factionLabel(card.faction, factions) : MERCENARY_LABEL}
					</Text>
				</Text>
			)}
			<Box fontSize="sm" color="panel.fg">
				{hasRules(cardOf(card)) ? <RulesText card={cardOf(card)} keywords={keywords} factions={factions} /> : <Text color="panel.muted">{card.token ? "Token — không có hiệu ứng" : "Chưa có hiệu ứng"}</Text>}
			</Box>
			{card.script &&
				(onOpenScript ? (
					<Button data-source="script" variant="plain" size="xs" alignSelf="flex-start" px="0" h="auto" fontFamily="mono" color="panel.fg" textDecoration="underline" onClick={onOpenScript} title="Xem script (S)">
						{card.script}
					</Button>
				) : (
					<Text fontFamily="mono" fontSize="xs" color="panel.fg">
						{card.script}
					</Text>
				))}
			{card.art_record && onOpenPrompt ? (
				<Button data-source="prompt" variant="plain" size="xs" alignSelf="flex-start" px="0" h="auto" color="panel.muted" textDecoration="underline" onClick={onOpenPrompt} title="Xem ghi chép prompt (P)">
					Có ghi chép prompt
				</Button>
			) : (
				<Text fontSize="xs" color="panel.muted">
					{card.art_record ? "Có ghi chép prompt" : "Chưa có ghi chép prompt"}
				</Text>
			)}
		</Stack>
	);
}
