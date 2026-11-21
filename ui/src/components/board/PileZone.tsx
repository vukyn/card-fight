import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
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
}

const PILE_NAME: Record<PileZoneProps["kind"], string> = {
	deck: "Deck",
	discard: "Mộ",
};

/** Deck or discard pile beside the field: a face-down stack, or the top discarded card. */
export function PileZone({ kind, count, top, art }: PileZoneProps) {
	const name = PILE_NAME[kind];
	const empty = count <= 0;
	const showTop = kind === "discard" && !empty && top;
	const spoken = `${name}: ${count} lá${showTop ? `, trên cùng ${cardLabel(top)}` : ""}`;

	return (
		<Flex data-pile={kind} direction="column" align="center" gap="1" flexShrink={0}>
			<VisuallyHidden>{spoken}</VisuallyHidden>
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
						trống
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
							<CardFace card={top} image={art?.image} style={art?.style ?? "normal"} rarity={art?.info?.rarity} size="board" />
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
