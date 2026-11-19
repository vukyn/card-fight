import { Box, Flex, Kbd, Stack, Text } from "@chakra-ui/react";
import type { Action } from "@/types";
import { actionLabel } from "@/utils";

export interface ActionMenuProps {
	/** Legal actions for the card under the cursor, already filtered from `legal`. */
	actions: Action[];
	focusedIdx: number;
	/** Usually the card's name. */
	title: string;
}

/** The menu `Enter` opens on a card: one row per legal action, the focused row highlighted. */
export function ActionMenu({ actions, focusedIdx, title }: ActionMenuProps) {
	return (
		<Stack
			as="section"
			aria-label={`Action: ${title}`}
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
			<Box as="ul" listStyleType="none">
				{actions.map((action, index) => {
					const focused = index === focusedIdx;
					return (
						<Flex
							as="li"
							key={action.id}
							data-action={action.id}
							aria-current={focused ? "true" : undefined}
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
							{actionLabel(action)}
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
