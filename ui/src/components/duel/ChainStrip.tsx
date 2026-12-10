"use client";

import { useTranslation } from "react-i18next";
import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import type { ChainLink, Keyword, PlayerId } from "@/types";
import { useSettings } from "@/hooks";
import { keywordLabel } from "@/utils";

export interface ChainStripProps {
	/** The open chain, bottom link first (`view.chain`). */
	chain: ChainLink[];
	/** Your seat, to tell your links from Claude's. */
	me: PlayerId;
	keywords?: Keyword[];
}

/**
 * The open chain (RUL-018) as one small card per link, bottom first, the newest (the one a window answers) marked
 * `data-newest`. Pure display; renders nothing while no chain is open. The strip itself is no live region: only the
 * newest link is announced, so a screen reader hears one short line per new link, not the whole chain again (WEB-027).
 */
export function ChainStrip({ chain, me, keywords }: ChainStripProps) {
	const { t } = useTranslation();
	const lang = useSettings().settings.cardTextLang;
	if (chain.length === 0) return null;
	const top = chain[chain.length - 1];
	return (
		<Flex
			data-chain-strip
			role="group"
			aria-label={t("duel.chain.label")}
			justify="center"
			align="stretch"
			gap="1.5"
			wrap="nowrap"
			overflowX="auto"
			py="1"
		>
			<VisuallyHidden role="status" data-chain-announce>
				{t("duel.chain.announce", { link: chain.length, seat: top.player === me ? t("duel.seat.you") : t("duel.seat.claude"), card: top.card.name })}
			</VisuallyHidden>
			{chain.map((link, index) => {
				const newest = index === chain.length - 1;
				const mine = link.player === me;
				return (
					<Box
						key={`${index}-${link.card.id}`}
						data-chain-link={index + 1}
						data-newest={newest ? "" : undefined}
						data-owner={mine ? "me" : "opponent"}
						px="2"
						py="1"
						minW="24"
						maxW="36"
						rounded="md"
						bg="table.feltEdge"
						borderWidth={newest ? "2px" : "1px"}
						borderColor={newest ? "cursor.ring" : "table.zoneLine"}
						color="panel.fg"
					>
						<Text fontSize="2xs" color="panel.muted" lineClamp="1">
							{index + 1} · {mine ? t("duel.seat.you") : t("duel.seat.claude")}
						</Text>
						<Text fontSize="xs" fontWeight="700" lineClamp="1">
							{link.card.name}
						</Text>
						{link.trigger && (
							<Text fontSize="2xs" color="panel.muted" lineClamp="1">
								{keywordLabel(link.trigger, keywords, lang)}
							</Text>
						)}
					</Box>
				);
			})}
		</Flex>
	);
}
