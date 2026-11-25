import { Flex } from "@chakra-ui/react";
import type { Counter } from "@/types";

export interface CounterPillsProps {
	counters?: Counter[];
	/** Extra attacks left this turn; shown as one more pill in the same row. */
	extraAttacks?: number;
	/** Small pills for a board slot; the default reads at detail size. */
	compact?: boolean;
}

/** Token pair per kind, written out so Chakra sees the literal token names. */
const PILL = {
	growth: { bg: "counter.growth.bg", fg: "counter.growth.fg" },
	good: { bg: "counter.good.bg", fg: "counter.good.fg" },
	evil: { bg: "counter.evil.bg", fg: "counter.evil.fg" },
};
type Kind = keyof typeof PILL;

/** "label count" pills for the counters on a unit, always one row; draws nothing without counters. */
export function CounterPills({ counters, extraAttacks = 0, compact = false }: CounterPillsProps) {
	if ((!counters || counters.length === 0) && extraAttacks <= 0) return null;
	return (
		<Flex data-counters wrap="nowrap" gap="1" justify="center" maxW="full">
			{(counters ?? []).map((counter) => {
				const colors = PILL[counter.kind as Kind] ?? PILL.growth;
				return (
					<Flex
						key={counter.kind}
						data-counter={counter.kind}
						align="center"
						px={compact ? "1" : "2"}
						rounded="full"
						bg={colors.bg}
						color={colors.fg}
						fontSize={compact ? "2xs" : "xs"}
						fontWeight="700"
						lineHeight={compact ? "1.4" : "1.5"}
						whiteSpace="nowrap"
						flexShrink={0}
					>
						{`${counter.label} ${counter.count}`}
					</Flex>
				);
			})}
			{extraAttacks > 0 && (
				<Flex
					data-extra-attacks={extraAttacks}
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.extra.bg"
					color="counter.extra.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{`+${extraAttacks} lượt đánh`}
				</Flex>
			)}
		</Flex>
	);
}
