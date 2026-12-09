import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Stack, Text } from "@chakra-ui/react";
import type { CardInfo, Faction, Keyword, Tag } from "@/types";
import { CardFace, CardTypeText, FactionLine, RulesText, TagLine } from "@/components/card";
import { collectorCode, hasRules, printingLabel, rarityLabel, type OwnedCounts } from "@/utils";
import { cardOf } from "./cardOf";

export interface CatalogDetailProps {
	card: CardInfo;
	keywords?: Keyword[];
	/** Faction catalogue for the `Phe` line and the faction names in costs; without it the faction id shows, in no colour. */
	factions?: Faction[];
	/** Tag catalogue for the `Nhóm` line; without it the ids show. */
	tags?: Tag[];
	/** Owned copies per card and printing; absent (collection not loaded): no ownership line. */
	owned?: OwnedCounts;
	/** Open the script / art record viewer; without them the names are plain text. */
	onOpenScript?: () => void;
	onOpenPrompt?: () => void;
}

/** One card in full: every printing side by side, then effect, script file and art record. */
export function CatalogDetail({ card, keywords, factions, tags, owned, onOpenScript, onOpenPrompt }: CatalogDetailProps) {
	const { t } = useTranslation();
	const heading =
		card.token || !card.series || card.no === undefined
			? t("catalog.detail.token")
			: `${collectorCode({ series: card.series, no: card.no })}${card.rarity ? ` · ${rarityLabel(card.rarity)}` : ""}`;
	return (
		<Stack gap="3">
			<Box>
				<Text fontSize="md" fontWeight="700" color="panel.fg">
					{card.name}
				</Text>
				{card.name_vi && (
					<Text data-name-vi lang="vi" fontSize="sm" fontStyle="italic" color="panel.fg">
						{card.name_vi}
					</Text>
				)}
				<Text data-collector fontSize="sm" color="panel.muted">
					{heading}
				</Text>
				<CardTypeText card={cardOf(card)} />
			</Box>
			<Flex gap="4" wrap="wrap" align="flex-start">
				{card.printings.map((printing) => (
					<Flex key={printing.style} direction="column" align="center" gap="1" w="52">
						<CardFace card={cardOf(card)} image={printing.image} focusY={printing.focus_y} style={printing.style} rarity={card.rarity} size="detail" keywords={keywords} factions={factions} tags={tags} />
						<Text fontSize="xs" color="panel.fg">
							{printingLabel(printing.style)}
						</Text>
						{owned && !card.token && (
							<Text fontSize="xs" color="panel.fg" fontWeight="600">
								{(owned[card.id]?.[printing.style] ?? 0) > 0 ? t("catalog.detail.owned", { copies: owned[card.id]?.[printing.style] ?? 0 }) : t("catalog.detail.notOwned")}
							</Text>
						)}
						{!printing.image && (
							<Text fontSize="xs" color="panel.muted">
								{t("catalog.detail.noImage")}
							</Text>
						)}
					</Flex>
				))}
			</Flex>
			{!card.token && <FactionLine faction={card.faction} factions={factions} />}
			{!card.token && <TagLine tagIds={card.tags} tags={tags} />}
			<Box fontSize="sm" color="panel.fg">
				{hasRules(cardOf(card)) ? <RulesText card={cardOf(card)} keywords={keywords} factions={factions} tags={tags} /> : <Text color="panel.muted">{card.token ? t("catalog.detail.tokenNoEffect") : t("catalog.detail.noEffect")}</Text>}
			</Box>
			{card.script &&
				(onOpenScript ? (
					<Button data-source="script" variant="plain" size="xs" alignSelf="flex-start" px="0" h="auto" fontFamily="mono" color="panel.fg" textDecoration="underline" onClick={onOpenScript} title={t("catalog.detail.viewScript")}>
						{card.script}
					</Button>
				) : (
					<Text fontFamily="mono" fontSize="xs" color="panel.fg">
						{card.script}
					</Text>
				))}
			{card.art_record && onOpenPrompt ? (
				<Button data-source="prompt" variant="plain" size="xs" alignSelf="flex-start" px="0" h="auto" color="panel.muted" textDecoration="underline" onClick={onOpenPrompt} title={t("catalog.detail.viewPrompt")}>
					{t("catalog.detail.hasPrompt")}
				</Button>
			) : (
				<Text fontSize="xs" color="panel.muted">
					{card.art_record ? t("catalog.detail.hasPrompt") : t("catalog.detail.noPrompt")}
				</Text>
			)}
		</Stack>
	);
}
