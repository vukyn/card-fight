"use client";

import { useTranslation } from "react-i18next";
import { Box, HStack, Text } from "@chakra-ui/react";
import { CardFace } from "@/components/card";
import { useReducedMotion } from "@/hooks";
import type { CardInfo, SideView } from "@/types";
import { cardArt } from "@/utils";

export interface RevealOverlayProps {
	/** The two sides of the displayed view; the one holding `revealed` is the caster. */
	me: Pick<SideView, "revealed">;
	opponent: Pick<SideView, "revealed">;
	catalog: Record<string, CardInfo>;
	/** Fade only; defaults to the OS `prefers-reduced-motion`. */
	reducedMotion?: boolean;
}

const FADE_MS = 250;
const STAGGER_MS = 120;

/**
 * The top deck cards a spell turned face up for both seats (EFX-055, Fortune Reading), shown while the
 * caster's choice is open. Pure display and never interactive: no buttons, no focus, `pointer-events` off, and
 * it sits at the top edge, on a layer under the modal dialogs, so the caster's decision dialog (centred) always wins. Renders nothing when
 * neither side has a reveal.
 */
export function RevealOverlay({ me, opponent, catalog, reducedMotion }: RevealOverlayProps) {
	const { t } = useTranslation();
	const { reducedMotion: prefersReduced } = useReducedMotion();
	const reduced = reducedMotion ?? prefersReduced;
	const mine = (me.revealed?.length ?? 0) > 0;
	const revealed = mine ? me.revealed : opponent.revealed;
	if (!revealed || revealed.length === 0) return null;
	const who = mine ? t("duel.seat.you") : t("duel.seat.claude");
	return (
		<Box
			position="fixed"
			top="3"
			left="50%"
			transform="translateX(-50%)"
			zIndex="banner"
			pointerEvents="none"
			data-reveal-overlay
			data-reveal-who={mine ? "me" : "opponent"}
			data-reveal-count={revealed.length}
			role="status"
			animationName="fadeIn"
			animationDuration={`${FADE_MS}ms`}
			animationFillMode="both"
		>
			<Box px="4" py="3" rounded="xl" bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine" boxShadow="0 12px 40px rgba(0, 0, 0, 0.6)">
				<Text fontWeight="700" fontSize="sm" textAlign="center" mb="2">
					{t("duel.reveal.topCard", { seat: who })}
				</Text>
				<HStack gap="3" justify="center" align="flex-start">
					{revealed.map(({ pos, card }, index) => {
						const art = cardArt(catalog, card);
						return (
							<Box
								key={`${pos}-${card.id}`}
								data-reveal-pos={pos}
								animationName="fadeIn"
								animationDuration={`${FADE_MS}ms`}
								animationDelay={reduced ? "0ms" : `${index * STAGGER_MS}ms`}
								animationFillMode="both"
							>
								<CardFace card={card} image={art?.image} eager focusY={art?.focusY} style={art?.style ?? "normal"} rarity={art?.info?.rarity} size="hand" />
							</Box>
						);
					})}
				</HStack>
			</Box>
		</Box>
	);
}
