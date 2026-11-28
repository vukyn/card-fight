import { Box, chakra, Stack, Text } from "@chakra-ui/react";
import type { PackInfo, PrintingStyle, Rarity } from "@/types";
import { PRINTING_LABEL, RARITY_LABEL } from "@/utils";

const RANK: Rarity[] = ["common", "rare", "epic", "legendary"];

/** Printing rows in the order the server walks them (`printingOrder` in internal/shop). */
const PRINTINGS: PrintingStyle[] = ["normal", "foil", "fullart", "colorless", "manga"];

/** A row's share drawn as a bar between its label and its percent; decorative (the percent is the text). */
function OddsBar({ percent, color }: { percent: number; color: string }) {
	return (
		<Box as="td" w="full" py="0.5" pr="3" aria-hidden>
			<Box h="2" rounded="full" bg="blackAlpha.500" overflow="hidden">
				<Box data-odds-bar h="full" rounded="full" bg={color} style={{ width: `${Math.max(0, Math.min(100, percent))}%` }} />
			</Box>
		</Box>
	);
}

export interface OddsTableProps {
	pack: Pick<PackInfo, "slots" | "printing">;
}

/**
 * The published odds: one table per slot group (rarity rows in rank order), then the printing table and its rule.
 * Each row is label, a bar of its share (rarity colour; gold for printings) and the percent.
 */
export function OddsTable({ pack }: OddsTableProps) {
	return (
		<Stack gap="4" aria-label="Tỉ lệ ra bài">
			{pack.slots.map((slot, index) => (
				<Box key={index} as="table" w="full" fontSize="sm" aria-label={`${slot.count} lá, bảng ${index + 1}`}>
					<caption style={{ textAlign: "left" }}>
						<Text fontWeight="700" mb="1">
							{slot.count} lá
						</Text>
					</caption>
					<tbody>
						{RANK.filter((rarity) => slot.rarity[rarity] !== undefined).map((rarity) => (
							<tr key={rarity}>
								<chakra.th scope="row" textAlign="left" fontWeight="500" py="0.5" pr="4" color="panel.fg" whiteSpace="nowrap">
									<Box as="span" display="inline-block" w="2" h="2" mr="2" rounded="full" bg={`rarity.${rarity}`} aria-hidden />
									{RARITY_LABEL[rarity]}
								</chakra.th>
								<OddsBar percent={slot.rarity[rarity] ?? 0} color={`rarity.${rarity}`} />
								<Box as="td" textAlign="right" py="0.5" color="panel.fg" fontWeight="700">
									{slot.rarity[rarity]}%
								</Box>
							</tr>
						))}
					</tbody>
				</Box>
			))}
			<Box as="table" w="full" fontSize="sm" aria-label="Bản in">
				<caption style={{ textAlign: "left" }}>
					<Text fontWeight="700" mb="1">
						Bản in
					</Text>
				</caption>
				<tbody>
					{PRINTINGS.filter((style) => pack.printing[style] !== undefined).map((style) => (
						<tr key={style}>
							<chakra.th scope="row" textAlign="left" fontWeight="500" py="0.5" pr="4" color="panel.fg" whiteSpace="nowrap">
								{PRINTING_LABEL[style]}
							</chakra.th>
							<OddsBar percent={pack.printing[style] ?? 0} color="cardBack.edge" />
							<Box as="td" textAlign="right" py="0.5" color="panel.fg" fontWeight="700">
								{pack.printing[style]}%
							</Box>
						</tr>
					))}
				</tbody>
			</Box>
			<Text fontSize="sm" color="panel.muted">
				Lá không có bản in nào thì phần tỉ lệ đó chia đều cho các bản in đặc biệt lá có; tỉ lệ bản thường không đổi.
			</Text>
		</Stack>
	);
}
