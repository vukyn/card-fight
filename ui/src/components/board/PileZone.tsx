import { Box, chakra, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { Card } from "@/types";
import { CardBack, CardFace } from "@/components/card";
import { cardLabel, type CardArtResult } from "@/utils";
import { ZONE_SIZE } from "./zone";

export interface PileZoneProps {
	kind: "deck" | "discard";
	count: number;
	/** Top of the discard pile; the deck is always face down. */
	top?: Card;
	/** Printing, art and rarity of `top`, from `cardArt`; default the normal face with no art. */
	art?: CardArtResult;
	/** Makes the discard pile a button that opens the graveyard viewer. */
	onOpen?: () => void;
	/** Where the pile's name sits; `top` on the opponent's side, mirrored, so the pile lines up with its monster row. */
	labelPlacement?: "top" | "bottom";
}

/** Deck or discard pile beside the field: a face-down stack, or the top discarded card. */
export function PileZone({ kind, count, top, art, onOpen, labelPlacement = "bottom" }: PileZoneProps) {
	const { t } = useTranslation();
	const name = t(kind === "deck" ? "duel.board.pileDeck" : "duel.board.pileDiscard");
	const empty = count <= 0;
	const showTop = kind === "discard" && !empty && top;
	const spoken = showTop ? t("duel.board.pileCountTop", { name, count, card: cardLabel(top, undefined, 0, 0, t) }) : t("duel.board.pileCount", { name, count });

	const open = kind === "discard" && onOpen !== undefined;

	return (
		<Flex data-pile={kind} position="relative" direction={labelPlacement === "top" ? "column-reverse" : "column"} align="center" gap="1" flexShrink={0}>
			<VisuallyHidden>{spoken}</VisuallyHidden>
			{open && (
				// A text-free overlay over the pile: the pile's own visible text stays out of the button's name.
				<chakra.button
					type="button"
					aria-label={t("duel.board.openGraveyard")}
					onClick={onOpen}
					position="absolute"
					{...(labelPlacement === "top" ? { bottom: "0" } : { top: "0" })}
					left="0"
					w={`${ZONE_SIZE - 24}px`}
					h={`${ZONE_SIZE}px`}
					rounded="lg"
					cursor="pointer"
					zIndex="1"
					_focusVisible={{ outline: "2px solid", outlineColor: "cursor.ring" }}
				/>
			)}
			<Flex
				aria-hidden
				position="relative"
				align="center"
				justify="center"
				w={`${ZONE_SIZE - 24}px`}
				h={`${ZONE_SIZE}px`}
				rounded="lg"
				{...(empty && { borderWidth: "1.5px", borderStyle: "dashed", borderColor: "table.zoneLine", bg: "blackAlpha.300" })}
			>
				{empty ? (
					<Text fontSize="xs" color="panel.muted">
						{t("duel.board.empty")}
					</Text>
				) : kind === "deck" ? (
					// A second back peeks out below the top one, so the pile reads as a stack.
					<Box position="relative">
						<Box position="absolute" top="3px" left="3px" opacity={0.6}>
							<CardBack size="board" />
						</Box>
						<Box position="relative">
							<CardBack size="board" count={count} />
						</Box>
					</Box>
				) : (
					<Box position="relative">
						{showTop ? (
							<CardFace card={top} image={art?.image} focusY={art?.focusY} style={art?.style ?? "normal"} rarity={art?.info?.rarity} size="board" />
						) : (
							<CardBack size="board" />
						)}
						<Flex
							position="absolute"
							top="-8px"
							right="-8px"
							minW="22px"
							h="22px"
							px="1"
							align="center"
							justify="center"
							rounded="full"
							bg="panel.bg"
							color="panel.fg"
							fontSize="xs"
							fontWeight="700"
							borderWidth="1px"
							borderColor="table.zoneLine"
						>
							{count}
						</Flex>
					</Box>
				)}
			</Flex>
			<Text aria-hidden fontSize="xs" fontWeight="600" color="panel.muted" textTransform="uppercase" letterSpacing="wider">
				{name}
			</Text>
		</Flex>
	);
}
