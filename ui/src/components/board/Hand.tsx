import { Box, Flex, VisuallyHidden } from "@chakra-ui/react";
import type { Card, CardInfo } from "@/types";
import { CardFace, type CardState } from "@/components/card";
import { cardArt, cardLabel } from "@/utils";

export interface HandProps {
	cards: Card[];
	catalog: Record<string, CardInfo>;
	cursorIdx?: number;
	/** Cards that have a legal action; when given, every other card is dimmed. */
	actionableIdxs?: number[];
}

/** The player's hand: cards fanned with a slight overlap, the card under the cursor lifted. */
export function Hand({ cards, catalog, cursorIdx, actionableIdxs }: HandProps) {
	return (
		<Flex role="list" aria-label="Tay bài" justify="center" align="flex-end" pt="5" minH="150px">
			{cards.map((card, index) => {
				const isCursor = cursorIdx === index;
				const actionable = actionableIdxs === undefined || actionableIdxs.includes(index);
				const art = cardArt(catalog, card);
				const state: CardState = isCursor ? "cursor" : actionable ? "idle" : "dimmed";
				return (
					<Box
						// Same card id can appear twice in a hand, so the key carries the index.
						key={`${index}:${card.id}`}
						role="listitem"
						aria-current={isCursor ? "true" : undefined}
						aria-disabled={actionable ? undefined : "true"}
						data-hand-idx={index}
						position="relative"
						// A slight overlap that still leaves the covered card's corner stat chips readable.
						ms={index === 0 ? "0" : "-6px"}
						zIndex={isCursor ? 1 : undefined}
						transform={isCursor ? "translateY(-16px)" : "translateY(0)"}
						transition="transform 120ms ease-out"
					>
						<VisuallyHidden>{cardLabel(card)}</VisuallyHidden>
						<Box aria-hidden boxShadow="-4px 0 10px rgba(0, 0, 0, 0.35)" rounded="7px">
							<CardFace card={card} image={art.image} style={art.style} rarity={art.info?.rarity} size="hand" state={state} />
						</Box>
					</Box>
				);
			})}
		</Flex>
	);
}
