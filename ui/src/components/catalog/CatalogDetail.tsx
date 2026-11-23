import { Box, Flex, Stack, Text } from "@chakra-ui/react";
import type { CardInfo, Keyword } from "@/types";
import { CardFace } from "@/components/card";
import { EffectText } from "@/components/card/EffectText";
import { collectorCode, PRINTING_LABEL, RARITY_LABEL } from "@/utils";
import { cardOf } from "./cardOf";

export interface CatalogDetailProps {
	card: CardInfo;
	keywords?: Keyword[];
}

/** One card in full: every printing side by side, then effect, script file and art record. */
export function CatalogDetail({ card, keywords }: CatalogDetailProps) {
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
						<CardFace card={cardOf(card)} image={printing.image} style={printing.style} rarity={card.rarity} size="detail" />
						<Text fontSize="xs" color="panel.fg">
							{PRINTING_LABEL[printing.style]}
						</Text>
						{!printing.image && (
							<Text fontSize="xs" color="panel.muted">
								chưa có ảnh
							</Text>
						)}
					</Flex>
				))}
			</Flex>
			<Box fontSize="sm" color="panel.fg">
				{card.text ? <EffectText trigger={card.trigger} text={card.text} keywords={keywords} /> : <Text color="panel.muted">{card.token ? "Token — không có hiệu ứng" : "Chưa có hiệu ứng"}</Text>}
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
