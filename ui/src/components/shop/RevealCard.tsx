import { useTranslation } from "react-i18next";
import { Box, chakra, VisuallyHidden } from "@chakra-ui/react";
import { CARD_BOX, CardBack, CardFace } from "@/components/card";
import type { Card, PackPull } from "@/types";
import { printingLabel, rarityLabel, type CardArtResult } from "@/utils";
import { beatMs, motion, MOTION_MS, rarityColorVar } from "./motion";

const BOX = CARD_BOX.hand;

export interface RevealCardProps {
	pull: PackPull;
	/** The card as drawn (name and stats from the catalogue, the pulled printing). */
	card: Card;
	art: CardArtResult;
	index: number;
	/** Cards in the pack; the deal starts each card from the pack in the middle. */
	total: number;
	flipped: boolean;
	/** Where this card is in the flow: dealt face down, waiting to be flipped, or settled in the grid. */
	phase: "dealing" | "revealing" | "overview";
	cursor: boolean;
	/** Extra wait before this card turns (staggers `Lật hết`). */
	flipDelay: number;
	reducedMotion: boolean;
	onClick: () => void;
}

/**
 * One pulled card. Face down it glows in its rarity's colour; flipping mounts the face, which turns
 * once (`cardFlip`). A legendary shakes and flashes first; a special printing flashes as it lands.
 * The element stays mounted from deal to overview, so a card never turns twice.
 */
export function RevealCard({ pull, card, art, index, total, flipped, phase, cursor, flipDelay, reducedMotion, onClick }: RevealCardProps) {
	const { t } = useTranslation();
	const legendary = pull.rarity === "legendary";
	const special = pull.printing !== "normal";
	const glow = rarityColorVar(pull.rarity);
	const beat = beatMs(legendary);
	const slot =
		phase === "overview"
			? motion(reducedMotion, "overviewSettle", MOTION_MS.settle, { delay: index * MOTION_MS.settleStagger })
			: motion(reducedMotion, "cardDeal", MOTION_MS.deal, { delay: index * MOTION_MS.dealStagger });
	// Face up, the name comes from the face itself (its visible text must be in the name, per axe),
	// with the position and the printing added for screen readers.
	const downLabel = t("shop.reveal.down", { position: index + 1, rarity: rarityLabel(pull.rarity) });

	return (
		<chakra.button
			type="button"
			tabIndex={-1}
			aria-label={flipped ? undefined : downLabel}
			data-card-index={index}
			data-flipped={flipped}
			data-cursor={cursor || undefined}
			onClick={onClick}
			position="relative"
			flexShrink={0}
			w={`${BOX.w}px`}
			h={`${BOX.h}px`}
			rounded="7px"
			cursor={flipped ? "zoom-in" : "pointer"}
			outline={cursor ? "3px solid" : "none"}
			outlineColor="cursor.ring"
			outlineOffset="4px"
			css={{ "--deal-x": `${(Math.floor(total / 2) - index) * (BOX.w + 16)}px` }}
			{...slot}
		>
			{flipped && <VisuallyHidden>{t("shop.reveal.up", { position: index + 1 })}</VisuallyHidden>}
			{flipped ? (
				<Box data-part="beat" position="relative" {...(legendary && !reducedMotion ? motion(false, "legendaryShake", MOTION_MS.shake, { delay: flipDelay, easing: "ease-in-out" }) : {})}>
					<Box css={{ perspective: "700px" }}>
						<Box
							data-part="flip"
							position="relative"
							css={{ transformStyle: "preserve-3d" }}
							{...motion(reducedMotion, "cardFlip", MOTION_MS.flip, { delay: flipDelay + beat })}
						>
							<Box css={{ backfaceVisibility: "hidden" }}>
								<CardFace card={card} image={art.image} eager focusY={art.focusY} style={art.style} rarity={pull.rarity} size="hand" />
							</Box>
							<Box position="absolute" inset="0" transform="rotateY(180deg)" css={{ backfaceVisibility: "hidden" }}>
								<CardBack size="hand" />
							</Box>
						</Box>
					</Box>
					{/* Under reduced motion the face's fade replaces both flashes, so they are not drawn. */}
					{legendary && !reducedMotion && (
						<Box
							data-part="burst"
							aria-hidden
							position="absolute"
							inset="-40%"
							pointerEvents="none"
							rounded="full"
							bgImage={`radial-gradient(circle, white 0%, ${glow} 30%, transparent 65%)`}
							{...motion(false, "flashBurst", MOTION_MS.flash, { delay: flipDelay + MOTION_MS.shake - MOTION_MS.flash / 2 })}
						/>
					)}
					{special && !reducedMotion && (
						<Box
							data-part="printing-flash"
							aria-hidden
							position="absolute"
							inset="0"
							rounded="7px"
							pointerEvents="none"
							bgImage="linear-gradient(110deg, transparent 30%, rgba(255, 255, 255, 0.85) 50%, transparent 70%)"
							bgSize="250% 100%"
							{...motion(false, "printingFlash", MOTION_MS.printingFlash, { delay: flipDelay + beat + MOTION_MS.flip })}
						/>
					)}
				</Box>
			) : (
				<Box
					data-part="back"
					rounded="7px"
					boxShadow={`0 0 10px 2px ${glow}`}
					css={{ "--glow": glow }}
					{...(phase === "revealing" ? motion(reducedMotion, "rarityGlow", 1400, { easing: "ease-in-out", infinite: true }) : {})}
				>
					<CardBack size="hand" />
				</Box>
			)}
			{flipped && <VisuallyHidden>{t("shop.reveal.printing", { printing: printingLabel(art.style) })}</VisuallyHidden>}
		</chakra.button>
	);
}
