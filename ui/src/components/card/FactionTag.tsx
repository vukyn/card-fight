import { Text } from "@chakra-ui/react";
import type { Card, Faction } from "@/types";
import { factionLabel } from "@/utils";
import type { KeywordTone } from "./keywordTone";
import type { CardSize } from "./faceProps";

const FONT: Record<CardSize, string> = {
	board: "8px",
	hand: "9px",
	detail: "clamp(9px, 4.5cqw, 13px)",
};

export interface FactionTagProps {
	card: Card;
	/** Faction catalogue the label comes from; the id shows without it. */
	factions?: Faction[];
	size: CardSize;
	/** Surface the tag sits on: picks `faction.<id>.text` (light) or `.textOnDark` (dark). */
	tone: KeywordTone;
	/** `inline` sits beside the rarity gem (never shrinks); `line` is its own line under the name. */
	layout: "inline" | "line";
}

/** The card's faction as small coloured text; nothing for a mercenary (no faction) or a token. */
export function FactionTag({ card, factions, size, tone, layout }: FactionTagProps) {
	if (!card.faction || card.token) return null;
	return (
		<Text
			as="span"
			data-faction-tag={card.faction}
			flexShrink={layout === "inline" ? 0 : undefined}
			minW="0"
			truncate={layout === "line"}
			whiteSpace="nowrap"
			fontFamily="body"
			fontStyle="normal"
			fontWeight="700"
			textTransform="none"
			lineHeight="1.15"
			textShadow="none"
			fontSize={FONT[size]}
			color={`faction.${card.faction}.${tone === "light" ? "text" : "textOnDark"}`}
		>
			{factionLabel(card.faction, factions)}
		</Text>
	);
}
