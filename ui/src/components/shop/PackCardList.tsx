import { Box, HStack, Stack, Text } from "@chakra-ui/react";
import type { PackInfo, Rarity } from "@/types";
import { PRINTING_LABEL, RARITY_LABEL } from "@/utils";

const RANK: Rarity[] = ["common", "rare", "epic", "legendary"];

export interface PackCardListProps {
	cards: PackInfo["cards"];
}

/** Every card the pack can hold, grouped by rarity, each with its printings. */
export function PackCardList({ cards }: PackCardListProps) {
	return (
		<Stack gap="3" aria-label="Các lá có thể ra">
			{RANK.filter((rarity) => cards[rarity]?.length).map((rarity) => (
				<Box key={rarity} as="section" aria-label={RARITY_LABEL[rarity]}>
					<Text fontSize="sm" fontWeight="700" mb="1">
						{RARITY_LABEL[rarity]}
					</Text>
					<Stack as="ul" gap="0.5" listStyleType="none" m="0" p="0">
						{cards[rarity]!.map((card) => (
							<HStack as="li" key={card.id} justify="space-between" fontSize="sm" gap="3">
								<Text as="span" color="panel.fg">
									{card.id}
								</Text>
								<Text as="span" color="panel.muted">
									{card.printings.map((style) => PRINTING_LABEL[style]).join(" · ")}
								</Text>
							</HStack>
						))}
					</Stack>
				</Box>
			))}
		</Stack>
	);
}
