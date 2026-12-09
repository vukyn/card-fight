import { useTranslation } from "react-i18next";
import { Box, HoverCard, HStack, Portal, Stack, Text } from "@chakra-ui/react";
import { CardFace } from "@/components/card";
import { cardOf } from "@/components/catalog";
import type { CardInfo, PackInfo, Rarity } from "@/types";
import { cardArt, printingLabel, rarityLabel } from "@/utils";

const RANK: Rarity[] = ["common", "rare", "epic", "legendary"];

export interface PackCardListProps {
	cards: PackInfo["cards"];
	/** Card names by id; a card missing here shows its id. */
	names?: Record<string, string>;
	/**
	 * The card catalogue: a card it holds (with printings) shows its face, normal printing, while the
	 * pointer rests on or keyboard focus reaches its name. A card it lacks is plain text.
	 */
	catalog?: Record<string, CardInfo>;
}

/** The face of one listed card, shown beside its name on hover or focus. */
function CardPreview({ info, rarity, children }: { info: CardInfo; rarity: Rarity; children: React.ReactNode }) {
	const card = cardOf(info);
	const art = cardArt({ [info.id]: info }, card);
	return (
		<HoverCard.Root openDelay={150} closeDelay={80} positioning={{ placement: "right" }} lazyMount unmountOnExit>
			<HoverCard.Trigger asChild>{children}</HoverCard.Trigger>
			<Portal>
				<HoverCard.Positioner>
					<HoverCard.Content data-card-preview bg="transparent" boxShadow="none" p="0" borderWidth="0">
						<CardFace card={card} image={art.image} focusY={art.focusY} style={art.style} rarity={rarity} size="hand" />
					</HoverCard.Content>
				</HoverCard.Positioner>
			</Portal>
		</HoverCard.Root>
	);
}

/** Every card the pack can hold, grouped by rarity, each with its printings. */
export function PackCardList({ cards, names = {}, catalog = {} }: PackCardListProps) {
	const { t } = useTranslation();
	if (!RANK.some((rarity) => cards[rarity]?.length)) {
		// A coming-soon pack (CRD-006) lists no card yet.
		return (
			<Text fontSize="sm" color="panel.muted">
				{t("shop.noCards")}
			</Text>
		);
	}
	return (
		<Stack gap="3" aria-label={t("shop.cardListAria")}>
			{RANK.filter((rarity) => cards[rarity]?.length).map((rarity) => (
				<Box key={rarity} as="section" aria-label={rarityLabel(rarity)}>
					<Text fontSize="sm" fontWeight="700" mb="1">
						<Box as="span" display="inline-block" w="2" h="2" mr="2" rounded="full" bg={`rarity.${rarity}`} aria-hidden />
						{rarityLabel(rarity)}
					</Text>
					<Stack as="ul" gap="0.5" listStyleType="none" m="0" p="0">
						{cards[rarity]!.map((card) => {
							const info = catalog[card.id];
							const label = names[card.id] ?? card.id;
							return (
								<HStack as="li" key={card.id} justify="space-between" fontSize="sm" gap="3">
									{info?.printings ? (
										<CardPreview info={info} rarity={rarity}>
											<Text as="span" tabIndex={0} color="panel.fg" cursor="default" textDecoration="underline dotted" textUnderlineOffset="3px" _focusVisible={{ outline: "2px solid", outlineColor: "cursor.ring", outlineOffset: "2px", rounded: "sm" }}>
												{label}
											</Text>
										</CardPreview>
									) : (
										<Text as="span" color="panel.fg">
											{label}
										</Text>
									)}
									<Text as="span" color="panel.muted">
										{card.printings.map((style) => printingLabel(style)).join(" · ")}
									</Text>
								</HStack>
							);
						})}
					</Stack>
				</Box>
			))}
		</Stack>
	);
}
