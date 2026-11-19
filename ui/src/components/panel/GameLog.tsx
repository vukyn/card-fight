import { useEffect, useRef } from "react";
import { Box, Stack, Text } from "@chakra-ui/react";
import type { GameEvent, PlayerId } from "@/types";
import { describeEvent } from "@/utils";

export interface GameLogProps {
	events: GameEvent[];
	you: PlayerId;
	/** The keyboard is in the log: it takes DOM focus (arrows scroll it natively) and draws the focus ring. */
	focused: boolean;
}

/** Scrolling match log; phase changes are separators, a move's reason follows it in italics. */
export function GameLog({ events, you, focused }: GameLogProps) {
	const ref = useRef<HTMLDivElement>(null);
	useEffect(() => {
		const node = ref.current;
		if (node) node.scrollTop = node.scrollHeight;
	}, [events.length]);
	useEffect(() => {
		const node = ref.current;
		if (!node) return;
		if (focused) node.focus();
		else if (document.activeElement === node) node.blur();
	}, [focused]);

	return (
		<Box bg="panel.bg" color="panel.fg" rounded="md" p="3">
			<Text as="h3" fontSize="sm" fontWeight="700" mb="2">
				Log ván
			</Text>
			<Stack
				ref={ref}
				role="log"
				aria-live="polite"
				aria-label="Log ván"
				tabIndex={0}
				gap="1"
				maxH="64"
				overflowY="auto"
				rounded="sm"
				outline={focused ? "2px solid" : undefined}
				outlineColor="cursor.ring"
				outlineOffset="2px"
			>
				{events.map((event) => {
					const line = describeEvent(event, you);
					if (line.kind === "hidden") return null;
					if (line.kind === "phase") {
						return (
							<Text key={event.seq} fontSize="xs" color="panel.muted" textAlign="center" letterSpacing="wide">
								{line.text}
							</Text>
						);
					}
					return (
						<Text key={event.seq} fontSize="sm">
							{line.text}
							{event.reason && (
								<Text as="span" fontStyle="italic" color="panel.muted">
									{" "}
									- “{event.reason}”
								</Text>
							)}
						</Text>
					);
				})}
			</Stack>
		</Box>
	);
}
