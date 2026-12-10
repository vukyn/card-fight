import { useTranslation } from "react-i18next";
import { Box, Flex, Stack, Text } from "@chakra-ui/react";
import type { Card, Counter, Faction, Keyword, Tag } from "@/types";
import { CardFace, CardTypeText, FactionLine, TagLine } from "@/components/card";
import { CounterPills } from "@/components/board";
import { collectorCode, printingLabel, rarityLabel, type CardArtResult } from "@/utils";

export interface CardDetailProps {
	card?: Card;
	/** Printing, art and catalogue entry of `card`, from `cardArt`. */
	art?: CardArtResult;
	/** Free caption under the card, e.g. its stance or a hint about why it is there. */
	note?: string;
	/** ATK the unit gained from effects, when the card is a field unit (display only). */
	atkBonus?: number;
	/** DEF the unit gained from effects (display only). */
	defBonus?: number;
	/** Counters on the unit (display only). */
	counters?: Counter[];
	/** Extra attacks the unit has this turn (display only). */
	extraAttacks?: number;
	/** Keyword catalogue for the effect chip; without it only the effect body shows. */
	keywords?: Keyword[];
	/** Faction catalogue for the `Phe` line; without it the id shows. */
	factions?: Faction[];
	/** Tag catalogue for the `Nhóm` line; without it the line is skipped. */
	tags?: Tag[];
}

/**
 * The card under the cursor at reading size, with its collector's code (a token says `Token` instead)
 * and, for a spell or trap, its type in words; a hint when there is none.
 */
export function CardDetail({ card, art, note, atkBonus, defBonus, counters, extraAttacks, keywords, factions, tags }: CardDetailProps) {
	const { t } = useTranslation();
	if (!card) {
		return (
			<Flex data-card-detail align="center" justify="center" minH="40" px="4" textAlign="center">
				<Text fontSize="sm" color="panel.muted">
					{t("duel.table.detailEmpty")}
				</Text>
			</Flex>
		);
	}
	const style = art?.style ?? "normal";
	const info = art?.info;
	const collectorLine =
		info?.token || card.token
			? `${t("duel.table.token")} · ${printingLabel(style)}`
			: info && `${collectorCode(info)} · ${rarityLabel(info.rarity)} · ${printingLabel(style)}`;
	return (
		<Stack data-card-detail gap="2" align="center">
			<Box w="full" maxW="56">
				<CardFace card={card} image={art?.image} focusY={art?.focusY} style={style} rarity={info?.rarity} size="detail" atkBonus={atkBonus} defBonus={defBonus} keywords={keywords} factions={factions} tags={tags} />
			</Box>
			{/* A token has no collector's code and no rarity: its line just says what it is. */}
			{collectorLine && (
				<Text data-collector fontSize="sm" color="panel.fg" fontWeight="600" textAlign="center">
					{collectorLine}
				</Text>
			)}
			<CardTypeText card={card} textAlign="center" />
			{/* A token has no faction line; the view's own faction wins, so the line survives a failed cards list. */}
			{!info?.token && !card.token && <FactionLine faction={card.faction ?? info?.faction} factions={factions} />}
			{!info?.token && !card.token && <TagLine tagIds={card.tags ?? info?.tags} tags={tags} />}
			<CounterPills counters={counters} extraAttacks={extraAttacks} />
			{note && (
				<Text fontSize="sm" color="panel.muted" textAlign="center">
					{note}
				</Text>
			)}
		</Stack>
	);
}
