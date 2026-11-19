import { Box, Flex, Stack, Text } from "@chakra-ui/react";
import type { Card, Skin } from "@/types";
import { CardFace } from "@/components/card";

export interface CardDetailProps {
	card?: Card;
	image?: string;
	skin: Skin;
	/** Free caption under the card, e.g. its stance or a hint about why it is there. */
	note?: string;
}

/** The card under the cursor at reading size; a hint when there is none. */
export function CardDetail({ card, image, skin, note }: CardDetailProps) {
	if (!card) {
		return (
			<Flex align="center" justify="center" minH="40" px="4" textAlign="center">
				<Text fontSize="sm" color="panel.muted">
					Di chuyển con trỏ tới một lá để xem
				</Text>
			</Flex>
		);
	}
	return (
		<Stack gap="2" align="center">
			<Box w="full" maxW="56">
				<CardFace card={card} image={image} skin={skin} size="detail" />
			</Box>
			{note && (
				<Text fontSize="sm" color="panel.muted" textAlign="center">
					{note}
				</Text>
			)}
		</Stack>
	);
}
