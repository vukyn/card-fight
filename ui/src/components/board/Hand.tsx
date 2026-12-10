import { Box, Flex, VisuallyHidden } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { Card, CardInfo } from "@/types";
import { CardFace, type CardState } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { cardArt, cardLabel } from "@/utils";

export interface HandProps {
	cards: Card[];
	catalog: Record<string, CardInfo>;
	cursorIdx?: number;
	/** Cards that have a legal action; when given, every other card is dimmed. */
	actionableIdxs?: number[];
	/**
	 * Cards just drawn whose copy is still flying from the deck (`handArrivals`): each stays
	 * hidden for its flight's `delay` and fades in as the copy lands. Empty under reduced motion.
	 */
	arriving?: { idx: number; delay: number }[];
}

/** The player's hand: cards fanned with a slight overlap, the card under the cursor lifted. */
export function Hand({ cards, catalog, cursorIdx, actionableIdxs, arriving = [] }: HandProps) {
	const { t } = useTranslation();
	return (
		<Flex role="list" aria-label={t("duel.board.hand")} justify="center" align="flex-end" pt="5" minH="150px">
			{cards.map((card, index) => {
				const isCursor = cursorIdx === index;
				const actionable = actionableIdxs === undefined || actionableIdxs.includes(index);
				const art = cardArt(catalog, card);
				const state: CardState = isCursor ? "cursor" : actionable ? "idle" : "dimmed";
				const landing = arriving.find((item) => item.idx === index);
				return (
					<Box
						// Same card id can appear twice in a hand, so the key carries the index.
						key={`${index}:${card.id}`}
						role="listitem"
						aria-current={isCursor ? "true" : undefined}
						aria-disabled={actionable ? undefined : "true"}
						data-hand-idx={index}
						data-arriving={landing ? "true" : undefined}
						// `backwards` holds the keyframe's opening opacity 0 through the delay.
						{...(landing && {
							animationName: "boardLand",
							animationDuration: `${EFFECT_MS}ms`,
							animationDelay: `${landing.delay}ms`,
							animationTimingFunction: "ease-out",
							animationFillMode: "backwards",
						})}
						position="relative"
						// A slight overlap that still leaves the covered card's corner stat chips readable.
						ms={index === 0 ? "0" : "-6px"}
						zIndex={isCursor ? 1 : undefined}
						transform={isCursor ? "translateY(-16px)" : "translateY(0)"}
						transition="transform 120ms ease-out"
					>
						<VisuallyHidden>{card.created ? t("duel.board.handCreated", { card: cardLabel(card, undefined, 0, 0, t) }) : cardLabel(card, undefined, 0, 0, t)}</VisuallyHidden>
						<Box aria-hidden boxShadow="-4px 0 10px rgba(0, 0, 0, 0.35)" rounded="7px">
							<CardFace card={card} image={art.image} focusY={art.focusY} style={art.style} rarity={art.info?.rarity} size="hand" state={state} />
						</Box>
						{card.created && (
							// EFX-065: a created card vanishes instead of reaching the graveyard; the badge says it is not a deck card.
							<Box
								aria-hidden
								data-created
								position="absolute"
								top="-8px"
								left="50%"
								transform="translateX(-50%)"
								px="1.5"
								rounded="full"
								bg="counter.asleep.bg"
								color="counter.asleep.fg"
								fontSize="2xs"
								fontWeight="700"
								lineHeight="1.5"
								whiteSpace="nowrap"
								pointerEvents="none"
							>
								{t("duel.board.created")}
							</Box>
						)}
					</Box>
				);
			})}
		</Flex>
	);
}
