import type { ReactNode } from "react";
import { Stack } from "@chakra-ui/react";
import type { PanelId } from "@/utils";

export interface SidePanelProps {
	/** An always-visible row at the top (Cách chơi, Ván mới, Cài đặt); none when absent. */
	actions?: ReactNode;
	detail: ReactNode;
	bubble: ReactNode;
	agent: ReactNode;
	/** The banter chat; absent in stories that only show the table. */
	chat?: ReactNode;
	log: ReactNode;
	/** Which optional blocks are shown (the settings); default all. The card detail is always shown. */
	panels?: Record<PanelId, boolean>;
}

const ALL_PANELS: Record<PanelId, boolean> = { bubble: true, agent: true, chat: true, log: true };

/**
 * The right-hand column: the action row, card detail, then the reason bubble, the agent, the chat
 * and the log. A hidden block is not rendered at all, so the blocks left take its room.
 * `data-native-keys`: its buttons keep their own Enter/Space (see `useDuelKeys`).
 */
export function SidePanel({ actions, detail, bubble, agent, chat, log, panels = ALL_PANELS }: SidePanelProps) {
	return (
		<Stack as="aside" data-native-keys aria-label="Bảng bên phải" gap="3" w="72" minW="72" minH="full" p="3" bg="blackAlpha.500">
			{actions}
			{detail}
			{panels.bubble && bubble}
			{panels.agent && agent}
			{panels.chat && chat}
			{panels.log && log}
		</Stack>
	);
}
