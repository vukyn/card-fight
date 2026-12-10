import { useEffect, useMemo } from "react";
import { Box, Stack, Text } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { CounterKindInfo, GameEvent, Keyword, PlayerId } from "@/types";
import { useStickToBottom } from "@/hooks";
import { agentText, describeEvent, skippedChainWindowSeqs, type Lang, type OptionLabels, type SegmentKind } from "@/utils";

export interface GameLogProps {
	events: GameEvent[];
	you: PlayerId;
	/** The keyboard is in the log: it takes DOM focus (arrows scroll it natively) and draws the focus ring. */
	focused: boolean;
	/** Labels of decision options seen so far, for the answer lines (`useOptionLabels`). */
	labels?: OptionLabels;
	/** The text language: answer lines read the English label when it is `en` (AGT-016). */
	lang?: Lang;
	/** Keyword catalogue for effect lines. */
	keywords?: Keyword[];
	/** Counter kinds, for the counter lines' label. */
	counters?: CounterKindInfo[];
}

const SEGMENT_COLOR: Partial<Record<SegmentKind, string>> = {
	card: "log.card",
	me: "log.me",
	opponent: "log.opponent",
	damage: "log.damage",
	heal: "log.heal",
};

/** Scrolling match log; phase changes are separators, a move's reason follows it in italics. */
export function GameLog({ events, you, focused, labels, keywords, counters, lang }: GameLogProps) {
	// The lines are built on every render, so a switch of the interface language rewrites them at once.
	const { t } = useTranslation();
	const ref = useStickToBottom<HTMLDivElement>(events.length);
	// RUL-030: a skipped chain window changed nothing; its open, answer and `mắt 1` lines are left out.
	const skipped = useMemo(() => skippedChainWindowSeqs(events), [events]);
	useEffect(() => {
		const node = ref.current;
		if (!node) return;
		if (focused) node.focus();
		else if (document.activeElement === node) node.blur();
	}, [focused, ref]);

	return (
		<Box bg="panel.bg" color="panel.fg" rounded="md" p="3">
			<Text as="h3" fontSize="sm" fontWeight="700" mb="2">
				{t("log.title")}
			</Text>
			<Stack
				ref={ref}
				role="log"
				aria-live="polite"
				aria-label={t("log.title")}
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
					if (skipped.has(event.seq)) return null;
					const line = describeEvent(event, you, { labels, keywords, counters, textLang: lang, t });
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
							{line.segments.map((segment, index) => (
								<Text
									as="span"
									key={index}
									data-kind={segment.kind}
									color={SEGMENT_COLOR[segment.kind]}
									fontWeight={segment.kind === "plain" ? undefined : "700"}
								>
									{segment.text}
								</Text>
							))}
							{event.reason && (
								<Text as="span" fontStyle="italic" color="panel.muted">
									{" "}
									- “{agentText(event.reason, t)}”
								</Text>
							)}
						</Text>
					);
				})}
			</Stack>
		</Box>
	);
}
