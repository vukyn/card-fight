import { Box, VisuallyHidden } from "@chakra-ui/react";
import type { CardSize } from "./faceProps";

/**
 * "ATK 5" at detail size; the bare number on the table, with the label kept for screen readers.
 * An ATK `bonus` (display only, from the unit) shows as a "+N" mark: the table adds it to the
 * number, the detail keeps the base and the bonus apart ("ATK 9+2").
 */
export function StatValue({ label, value, size, bonus = 0 }: { label: "ATK" | "DEF"; value: number; size: CardSize; bonus?: number }) {
	const mark = bonus > 0 && (
		<Box as="span" data-atk-bonus ml="1px" fontSize="0.8em">
			<span aria-hidden>{`+${bonus}`}</span>
			<VisuallyHidden>{` cộng ${bonus} ATK`}</VisuallyHidden>
		</Box>
	);
	if (size === "detail") {
		return (
			<span data-atk-value={label === "ATK" ? "" : undefined}>
				{`${label} ${value}`}
				{mark}
			</span>
		);
	}
	return (
		<span data-atk-value={label === "ATK" ? "" : undefined}>
			<VisuallyHidden>{`${label} `}</VisuallyHidden>
			{value + bonus}
			{mark}
		</span>
	);
}
