import { useId } from "react";
import { Box, Flex, Kbd, Stack, Text } from "@chakra-ui/react";
import type { Action, Card } from "@/types";
import { actionLabel, stancePickLabel, summonEntryLabel } from "@/utils";

export interface ActionMenuProps {
	/** Legal actions for the card under the cursor, already filtered from `legal`. */
	actions: Action[];
	focusedIdx: number;
	/** The hand card the menu is for, when it is one; a summon shows its HP cost from it. */
	card?: Card;
	/** Usually the card's name. */
	title: string;
	/** WEB-023: the menu is a summon's stance pick (after its slot); otherwise a summon entry shows no stance. */
	stancePick?: boolean;
}

/**
 * The menu `Enter` opens on a card: one row per legal action, the focused row highlighted.
 * A listbox driven by `aria-activedescendant`: the table keeps DOM focus and moves a virtual cursor,
 * so the listbox is not a tab stop of its own (`tabIndex={-1}`).
 */
export function ActionMenu({ actions, focusedIdx, title, card, stancePick }: ActionMenuProps) {
	const baseId = useId();
	const optionId = (index: number) => `${baseId}-option-${index}`;
	const focusedAction = actions[focusedIdx];

	return (
		<Stack
			gap="1"
			minW="200px"
			maxW="280px"
			p="2"
			rounded="lg"
			bg="panel.bg"
			color="panel.fg"
			borderWidth="1px"
			borderColor="cursor.ring"
			boxShadow="0 12px 32px rgba(0, 0, 0, 0.55)"
		>
			<Text px="2" pt="1" fontSize="sm" fontWeight="700" lineClamp={2}>
				{title}
			</Text>
			<Box
				as="ul"
				role="listbox"
				aria-label={`Hành động: ${title}`}
				aria-activedescendant={focusedAction ? optionId(focusedIdx) : undefined}
				tabIndex={-1}
				listStyleType="none"
				rounded="md"
				_focusVisible={{ outline: "2px solid", outlineColor: "cursor.ring", outlineOffset: "2px" }}
			>
				{actions.map((action, index) => {
					const focused = index === focusedIdx;
					return (
						<Flex
							as="li"
							key={action.id}
							id={optionId(index)}
							role="option"
							aria-selected={focused}
							data-action={action.id}
							align="center"
							gap="2"
							px="2"
							py="1.5"
							rounded="md"
							fontSize="sm"
							fontWeight={focused ? "700" : "500"}
							bg={focused ? "cursor.ring" : "transparent"}
							color={focused ? "cursor.ink" : "panel.fg"}
						>
							<Box as="span" aria-hidden w="3" textAlign="center">
								{focused ? "▸" : ""}
							</Box>
							{action.type !== "summon" && action.type !== "summon_opp" && action.type !== "summon_free" ? actionLabel(action, card) : stancePick ? stancePickLabel(action) : summonEntryLabel(action, card)}
						</Flex>
					);
				})}
			</Box>
			<Text px="2" pb="1" fontSize="xs" color="panel.muted">
				<Kbd size="sm">Enter</Kbd> chọn · <Kbd size="sm">Esc</Kbd> huỷ
			</Text>
		</Stack>
	);
}
