import type { ReactNode } from "react";
import { Stack } from "@chakra-ui/react";

export interface SidePanelProps {
	detail: ReactNode;
	bubble: ReactNode;
	agent: ReactNode;
	/** The banter chat; absent in stories that only show the table. */
	chat?: ReactNode;
	log: ReactNode;
}

/**
 * The right-hand column: card detail on top, then the reason bubble, the agent, the chat and the
 * log.
 * `data-native-keys`: its buttons keep their own Enter/Space (see `useDuelKeys`).
 */
export function SidePanel({ detail, bubble, agent, chat, log }: SidePanelProps) {
	return (
		<Stack as="aside" data-native-keys aria-label="Bảng bên phải" gap="3" w="72" minW="72" minH="full" p="3" bg="blackAlpha.500">
			{detail}
			{bubble}
			{agent}
			{chat}
			{log}
		</Stack>
	);
}
