import type { ReactNode } from "react";
import { Stack } from "@chakra-ui/react";

export interface SidePanelProps {
	detail: ReactNode;
	bubble: ReactNode;
	agent: ReactNode;
	log: ReactNode;
}

/** The right-hand column: card detail on top, then the reason bubble, the agent and the log. */
export function SidePanel({ detail, bubble, agent, log }: SidePanelProps) {
	return (
		<Stack as="aside" aria-label="Bảng bên phải" gap="3" w="72" minW="72" minH="full" p="3" bg="blackAlpha.500">
			{detail}
			{bubble}
			{agent}
			{log}
		</Stack>
	);
}
