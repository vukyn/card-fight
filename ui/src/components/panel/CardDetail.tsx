import { Box, Flex, Stack, Text } from "@chakra-ui/react";
import type { Card } from "@/types";
import { CardFace } from "@/components/card";
import { collectorCode, PRINTING_LABEL, RARITY_LABEL, type CardArtResult } from "@/utils";

export interface CardDetailProps {
	card?: Card;
	/** Printing, art and catalogue entry of `card`, from `cardArt`. */
	art?: CardArtResult;
	/** Free caption under the card, e.g. its stance or a hint about why it is there. */
	note?: string;
}

/**
 * The card under the cursor at reading size, with its collector's code (a token says `Token` instead);
 * a hint when there is none.
 */
export function CardDetail({ card, art, note }: CardDetailProps) {
	if (!card) {
		return (
			<Flex align="center" justify="center" minH="40" px="4" textAlign="center">
				<Text fontSize="sm" color="panel.muted">
					Di chuyển con trỏ tới một lá để xem
				</Text>
			</Flex>
		);
	}
	const style = art?.style ?? "normal";
	const info = art?.info;
	return (
		<Stack gap="2" align="center">
			<Box w="full" maxW="56">
				<CardFace card={card} image={art?.image} style={style} rarity={info?.rarity} size="detail" effectText={card.text} />
			</Box>
			{/* A token has no collector's code and no rarity: its line just says what it is. */}
			{info?.token || card.token ? (
				<Text data-collector fontSize="sm" color="panel.fg" fontWeight="600" textAlign="center">
					{`Token · ${PRINTING_LABEL[style]}`}
				</Text>
			) : (
				info && (
					<Text data-collector fontSize="sm" color="panel.fg" fontWeight="600" textAlign="center">
						{`${collectorCode(info)} · ${RARITY_LABEL[info.rarity]} · ${PRINTING_LABEL[style]}`}
					</Text>
				)
			)}
			{note && (
				<Text fontSize="sm" color="panel.muted" textAlign="center">
					{note}
				</Text>
			)}
		</Stack>
	);
}
