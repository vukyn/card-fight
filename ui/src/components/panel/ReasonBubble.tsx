import { useTranslation } from "react-i18next";
import { Box, Text } from "@chakra-ui/react";
import { agentText } from "@/utils";

export interface ReasonBubbleProps {
	/** Why the acting seat made the move (the agent's `reason`). */
	reason?: string;
	/** The move itself, shown above the reason. */
	actionText?: string;
}

/** A speech bubble with the last move's reason; renders nothing when there is none. */
export function ReasonBubble({ reason, actionText }: ReasonBubbleProps) {
	// The reason is the agent's own text; only the server's marks read in the interface language.
	const { t } = useTranslation();
	if (!reason && !actionText) return null;
	return (
		<Box
			position="relative"
			bg="blackAlpha.500"
			borderWidth="1px"
			borderColor="table.zoneLine"
			rounded="lg"
			px="3"
			py="2"
			color="panel.fg"
		>
			{actionText && (
				<Text fontSize="xs" color="panel.muted" mb={reason ? "1" : undefined}>
					{actionText}
				</Text>
			)}
			{reason && (
				<Text fontSize="sm" fontStyle="italic">
					“{agentText(reason, t)}”
				</Text>
			)}
		</Box>
	);
}
