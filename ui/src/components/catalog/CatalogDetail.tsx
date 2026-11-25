import { Box, Flex, Stack, Text } from "@chakra-ui/react";
import type { CardInfo, Keyword } from "@/types";
import { CardFace, RulesText } from "@/components/card";
import { collectorCode, hasRules, PRINTING_LABEL, RARITY_LABEL, type OwnedCounts } from "@/utils";
import { cardOf } from "./cardOf";

export interface CatalogDetailProps {
	card: CardInfo;
	keywords?: Keyword[];
	/** Owned copies per card and printing; absent (collection not loaded): no ownership line. */
	owned?: OwnedCounts;
}

/** One card in full: every printing side by side, then effect, script file and art record. */
export function CatalogDetail({ card, keywords, owned }: CatalogDetailProps) {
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
					<Flex key={printing.style} direction="column" align="center" gap="1" w="40">
						<CardFace card={cardOf(card)} image={printing.image} style={printing.style} rarity={card.rarity} size="detail" keywords={keywords} />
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
			<Box fontSize="sm" color="panel.fg">
				{hasRules(cardOf(card)) ? <RulesText card={cardOf(card)} keywords={keywords} /> : <Text color="panel.muted">{card.token ? "Token — không có hiệu ứng" : "Chưa có hiệu ứng"}</Text>}
			</Box>
			{card.script && (
				<Text fontFamily="mono" fontSize="xs" color="panel.fg">
					{card.script}
				</Text>
			)}
			<Text fontSize="xs" color="panel.muted">
				{card.art_record ? "Có ghi chép prompt" : "Chưa có ghi chép prompt"}
			</Text>
		</Stack>
	);
}
