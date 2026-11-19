import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import type { Phase } from "@/types";

export interface PhaseBarProps {
	phase: Phase;
	over: boolean;
}

const PHASES: { id: Phase; label: string }[] = [
	{ id: "draw", label: "Draw" },
	{ id: "main1", label: "Main 1" },
	{ id: "battle", label: "Battle" },
	{ id: "main2", label: "Main 2" },
	{ id: "end", label: "End" },
];

/** The turn's five phases in order, the current one highlighted; faded once the match is over. */
export function PhaseBar({ phase, over }: PhaseBarProps) {
	return (
		<Flex
			as="ol"
			aria-label="Phase"
			data-over={over || undefined}
			listStyleType="none"
			justify="center"
			align="center"
			gap="1"
			// A filter, not opacity: axe checks contrast on the undimmed colours (as CardFace does).
			filter={over ? "saturate(0.3) brightness(0.6)" : undefined}
		>
			{PHASES.map((entry, index) => {
				const current = entry.id === phase;
				return (
					<Flex as="li" key={entry.id} align="center" gap="1" aria-current={current ? "step" : undefined}>
						{index > 0 && (
							<Box aria-hidden w="3" h="1px" bg="table.zoneLine" />
						)}
						<Text
							as="span"
							px="3"
							py="1"
							rounded="full"
							fontSize="xs"
							fontWeight={current ? "700" : "500"}
							letterSpacing="wide"
							bg={current ? "cursor.ring" : "blackAlpha.500"}
							color={current ? "cursor.ink" : "panel.fg"}
							boxShadow={current ? "0 0 12px {colors.cursor.ring}" : undefined}
						>
							{entry.label}
						</Text>
					</Flex>
				);
			})}
			{over && (
				<li>
					<VisuallyHidden>Ván đã kết thúc</VisuallyHidden>
				</li>
			)}
		</Flex>
	);
}
