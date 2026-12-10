import { Box, VisuallyHidden } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { CardSize } from "./faceProps";

/**
 * "ATK 5" at detail size; the bare number on the table, with the label kept for screen readers.
 * An ATK or DEF `bonus` (display only, from the unit) always leaves the number as the EFFECTIVE ATK:
 * the table shows it with a separate "+N" pill (never a sum), the detail as "ATK 11 (9+2)" (DEF alike).
 * Screen readers get the total and the bonus ("11, cộng 2 ATK"). A negative bonus (an opponent's
 * equip, EFX-068) shows as a red "−N" pill, "ATK 2 (4−2)" and "trừ 2 ATK"; the server floors the total at 0.
 */
export function StatValue({ label, value, size, bonus = 0 }: { label: "ATK" | "DEF"; value: number; size: CardSize; bonus?: number }) {
	const { t } = useTranslation();
	const total = value + bonus;
	const malus = bonus < 0;
	const sign = malus ? `−${-bonus}` : `+${bonus}`;
	const spoken = bonus !== 0 && <VisuallyHidden>{`, ${malus ? t("spoken.minus", { amount: -bonus, stat: label }) : t("spoken.plus", { amount: bonus, stat: label })}`}</VisuallyHidden>;
	if (size === "detail") {
		return (
			<span data-atk-value={label === "ATK" ? "" : undefined} data-def-value={label === "DEF" ? "" : undefined}>
				{`${label} ${total}`}
				{bonus !== 0 && (
					<Box as="span" data-atk-bonus={label === "ATK" ? "" : undefined} data-def-bonus={label === "DEF" ? "" : undefined} data-malus={malus ? "" : undefined} ml="1" aria-hidden>
						{`(${value}${sign})`}
					</Box>
				)}
				{spoken}
			</span>
		);
	}
	return (
		<span data-atk-value={label === "ATK" ? "" : undefined} data-def-value={label === "DEF" ? "" : undefined}>
			<VisuallyHidden>{`${label} `}</VisuallyHidden>
			{total}
			{bonus !== 0 && (
				<Box
					as="span"
					data-atk-bonus={label === "ATK" ? "" : undefined}
					data-def-bonus={label === "DEF" ? "" : undefined}
					data-malus={malus ? "" : undefined}
					aria-hidden
					ml="1px"
					px="1"
					borderRadius="full"
					bg={malus ? "stat.malus" : "currentColor"}
					fontSize="0.65em"
					fontWeight="bold"
					lineHeight="1.3"
					verticalAlign="middle"
				>
					<Box as="span" color={malus ? "white" : "bg"} mixBlendMode="normal">
						{sign}
					</Box>
				</Box>
			)}
			{spoken}
		</span>
	);
}
