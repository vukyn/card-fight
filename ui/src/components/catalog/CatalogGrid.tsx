import { chakra, Flex, SimpleGrid, Text } from "@chakra-ui/react";
import type { CardInfo } from "@/types";
import { CardFace } from "@/components/card";
import { collectorCode, missingArt, missingEffect, ownedTotal, type OwnedCounts } from "@/utils";
import { cardOf } from "./cardOf";

/** Grid columns; the page's arrow up/down moves by this many. */
export const CATALOG_COLUMNS = 6;

export interface CatalogGridProps {
	cards: CardInfo[];
	/** Index of the highlighted tile; -1 or out of range highlights none. */
	cursor: number;
	onPick(index: number): void;
	/** Owned copies per card; absent (collection not loaded): no count is shown. */
	owned?: OwnedCounts;
	/** Grid columns; defaults to `CATALOG_COLUMNS` (the deck editor uses fewer). */
	columns?: number;
}

function Chip({ children }: { children: string }) {
	return (
		<Text as="span" fontSize="2xs" px="1" py="0.5" whiteSpace="nowrap" borderRadius="sm" bg="whiteAlpha.200" color="panel.fg" borderWidth="1px" borderColor="panel.muted">
			{children}
		</Text>
	);
}

/** Every card as a small face with its collector code and a chip per gap; a click picks it. Keys are the page's job. */
export function CatalogGrid({ cards, cursor, onPick, owned, columns = CATALOG_COLUMNS }: CatalogGridProps) {
	if (cards.length === 0) {
		return (
			<Flex align="center" justify="center" minH="40" textAlign="center">
				<Text fontSize="sm" color="panel.muted">
					Không có lá nào khớp
				</Text>
			</Flex>
		);
	}
	return (
		<SimpleGrid columns={columns} gap="3" justifyItems="center">
			{cards.map((info, index) => {
				const first = info.printings[0];
				const selected = index === cursor;
				const count = owned ? ownedTotal(owned[info.id]) : 0;
				return (
					<chakra.button
						key={info.id}
						type="button"
						data-catalog-tile={info.id}
						aria-current={selected ? "true" : undefined}
						display="flex"
						flexDirection="column"
						alignItems="center"
						gap="1"
						p="1.5"
						borderRadius="md"
						cursor="pointer"
						outline={selected ? "3px solid" : "none"}
						outlineColor="cursor.ring"
						onClick={() => onPick(index)}
					>
						<CardFace card={cardOf(info)} image={first?.image} focusY={first?.focus_y} style={first?.style ?? "normal"} rarity={info.rarity} size="hand" />
						<Text fontSize="xs" color="panel.fg" fontWeight="600">
							{info.token || !info.series || info.no === undefined ? "Token" : collectorCode({ series: info.series, no: info.no })}
						</Text>
						<Flex gap="1" minH="5" wrap="nowrap">
							{count > 0 && <Chip>{`×${count}`}</Chip>}
							{missingArt(info) && <Chip>thiếu art</Chip>}
							{missingEffect(info) && <Chip>thiếu eff</Chip>}
						</Flex>
					</chakra.button>
				);
			})}
		</SimpleGrid>
	);
}
