import { Box, Flex, VisuallyHidden } from "@chakra-ui/react";
import { LuMountain } from "react-icons/lu";
import { useTranslation } from "react-i18next";
import type { Card } from "@/types";
import { CardFace } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { cardLabel, type CardArtResult } from "@/utils";
import { ENV_SCALE, ENV_ZONE } from "./zone";

export interface EnvZoneProps {
	owner: "me" | "opponent";
	/** The environment card; absent for an empty zone. */
	card?: Card;
	/** Printing, art and rarity of `card`, from `cardArt`. */
	art?: CardArtResult;
	cursor?: boolean;
	/** The environment already used its "Mỗi lượt" effect this turn: drawn dimmed (display only). */
	activated?: boolean;
	/** The card was just cast here: it fades in as its flying copy lands (`EffectsLayer`). */
	arriving?: boolean;
}

/**
 * A side's environment zone, beside its monster row: the card drawn a little smaller than a monster,
 * or a faint outline with a mountain when empty.
 */
export function EnvZone({ owner, card, art, cursor = false, activated = false, arriving = false }: EnvZoneProps) {
	const { t } = useTranslation();
	return (
		<Flex
			role="group"
			aria-label={t(owner === "me" ? "duel.board.envMine" : "duel.board.envOpponent")}
			aria-current={cursor ? "true" : undefined}
			data-spell-zone={0}
			data-filled={card ? true : undefined}
			position="relative"
			flexShrink={0}
			align="center"
			justify="center"
			w={`${ENV_ZONE.w}px`}
			h={`${ENV_ZONE.h}px`}
			rounded="lg"
			{...(!card && { borderWidth: "1px", borderStyle: "dashed", borderColor: "table.zoneLine", opacity: 0.55 })}
			{...(cursor && !card && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
		>
			<VisuallyHidden>{card ? (activated ? t("duel.board.envActivated", { card: cardLabel(card, undefined, 0, 0, t) }) : cardLabel(card, undefined, 0, 0, t)) : t("duel.board.empty")}</VisuallyHidden>
			{card ? (
				<Box
					aria-hidden
					position="relative"
					data-activated={activated ? true : undefined}
					{...(activated && { opacity: 0.55, filter: "grayscale(0.5)" })}
					w={`${ENV_ZONE.w - 8}px`}
					h={`${Math.round(ENV_ZONE.h * ENV_SCALE)}px`}
					{...(arriving && { animationName: "boardLand", animationDuration: `${EFFECT_MS}ms`, animationTimingFunction: "ease-out" })}
				>
					<Box position="absolute" top="0" left="0" transform={`scale(${ENV_SCALE})`} transformOrigin="top left">
						<CardFace card={card} image={art?.image} focusY={art?.focusY} style={art?.style ?? "normal"} rarity={art?.info?.rarity} size="board" state={cursor ? "cursor" : "idle"} />
					</Box>
				</Box>
			) : (
				<Box aria-hidden color="table.zoneLine" css={{ "& svg": { width: "20px", height: "20px" } }}>
					<LuMountain />
				</Box>
			)}
		</Flex>
	);
}
