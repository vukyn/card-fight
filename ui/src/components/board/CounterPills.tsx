import { Flex } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { Counter } from "@/types";

export interface CounterPillsProps {
	counters?: Counter[];
	/** Extra attacks left this turn; shown as one more pill in the same row. */
	extraAttacks?: number;
	/** The unit's attack lock is active (EFX-046); shown as a "Bị trói" pill in the same row. */
	attackLocked?: boolean;
	/** An equip keeps the unit from effect destroys (EFX-055); shown as a "Miễn phá" pill. */
	effectImmune?: boolean;
	/** The unit's attack condition is unmet (EFX-072, `attack_asleep`); shown as a "Đang ngủ" pill. */
	asleep?: boolean;
	/** The unit holds a material card (RUL-022, Khắc nhập); shown as a "Khắc nhập" pill. */
	merged?: boolean;
	/** Who owns the unit when that is not the side it stands on (RUL-021): "Của đối thủ" / "Của bạn"; shown as a pill. */
	foreign?: string;
	/** The unit's effects and keywords are off (EFX-080, Silencing Seal / Royal Edict); shown as a "Bị vô hiệu" pill. */
	negated?: boolean;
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

/**
 * A unit's pills in one row: a "label count" pill per counter, then "+N lượt đánh" (extra attacks)
 * and "Bị trói" (an attack lock, per unit or for its whole side). Draws nothing when the unit has none of the three.
 */
export function CounterPills({ counters, extraAttacks = 0, attackLocked = false, effectImmune = false, asleep = false, merged = false, foreign, negated = false, compact = false }: CounterPillsProps) {
	const { t } = useTranslation();
	if ((!counters || counters.length === 0) && extraAttacks <= 0 && !attackLocked && !effectImmune && !asleep && !merged && !foreign && !negated) return null;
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
					{t("pills.extraAttacks", { count: extraAttacks })}
				</Flex>
			)}
			{attackLocked && (
				<Flex
					data-attack-locked
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.locked.bg"
					color="counter.locked.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{t("pills.bound")}
				</Flex>
			)}
			{foreign && (
				<Flex
					data-foreign
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.foreign.bg"
					color="counter.foreign.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{foreign}
				</Flex>
			)}
			{merged && (
				<Flex
					data-merged
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.merged.bg"
					color="counter.merged.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{t("pills.merged")}
				</Flex>
			)}
			{asleep && (
				<Flex
					data-attack-asleep
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.asleep.bg"
					color="counter.asleep.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{t("pills.asleep")}
				</Flex>
			)}
			{negated && (
				<Flex
					data-negated
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.negated.bg"
					color="counter.negated.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{t("pills.negated")}
				</Flex>
			)}
			{effectImmune && (
				<Flex
					data-effect-immune
					align="center"
					px={compact ? "1" : "2"}
					rounded="full"
					bg="counter.immune.bg"
					color="counter.immune.fg"
					fontSize={compact ? "2xs" : "xs"}
					fontWeight="700"
					lineHeight={compact ? "1.4" : "1.5"}
					whiteSpace="nowrap"
					flexShrink={0}
				>
					{t("pills.immune")}
				</Flex>
			)}
		</Flex>
	);
}
