"use client";

import { useState } from "react";
import { Box, Image } from "@chakra-ui/react";
import { artCandidates } from "@/utils";

export interface CardArtProps {
	src?: string;
	alt: string;
	/** `frame`: art sits in the parchment window. `bleed`: art covers the whole card. `tone`: manga window on screentone dots. */
	fit: "frame" | "bleed" | "tone";
	/** Where the art's subject sits vertically, 0-100 % from the top (`focus_y`); absent = `DEFAULT_FOCUS_Y[fit]`. */
	focusY?: number;
	/**
	 * Load at once. Default: lazy (`loading="lazy"`), so a long list fetches only the art near the
	 * viewport; a face that must show its art the moment it appears (a reveal, an animation) sets it.
	 */
	eager?: boolean;
	/**
	 * Show the small thumbnail of `src` (`/cards/img/thumbs/`, see `thumbUrl`) for a face too small to
	 * need the full art; when the thumbnail fails to load, the full art is tried before the pattern.
	 */
	thumb?: boolean;
}

/**
 * Default vertical focus per fit. The framed windows (`frame`, `tone`) are wider than the portrait
 * art, so `cover` crops it top and bottom: 20% keeps a figure's head, which usually sits in the
 * upper third. Full art nearly matches the card's ratio and stays centred.
 */
export const DEFAULT_FOCUS_Y: Record<CardArtProps["fit"], number> = { frame: 20, tone: 20, bleed: 50 };

// Sunken stripes shown under the image while it loads, and alone when the card
// has no art or the file fails to load.
const PATTERN: Record<CardArtProps["fit"], string> = {
	frame: "repeating-linear-gradient(45deg, {colors.parchment.pattern} 0 6px, {colors.parchment.patternAlt} 6px 12px)",
	bleed: "repeating-linear-gradient(45deg, {colors.fullart.pattern} 0 6px, {colors.fullart.patternAlt} 6px 12px)",
	tone: "radial-gradient({colors.manga.tone} 1.2px, transparent 1.6px)",
};

export function CardArt({ src, alt, fit, focusY, eager = false, thumb = false }: CardArtProps) {
	// Remember WHICH urls failed, so a new src gets its own attempt without an effect.
	const [failed, setFailed] = useState<string[]>([]);
	const current = artCandidates(src, thumb).find((url) => !failed.includes(url));
	const showImage = current !== undefined;

	return (
		<Box position="relative" w="100%" h="100%" overflow="hidden" bgImage={PATTERN[fit]} bgSize={fit === "tone" ? "6px 6px" : undefined} data-art={showImage ? "image" : "pattern"}>
			{showImage && (
				<Image
					src={current}
					alt={alt}
					loading={eager ? "eager" : "lazy"}
					decoding="async"
					w="100%"
					h="100%"
					objectFit="cover"
					objectPosition={`50% ${focusY ?? DEFAULT_FOCUS_Y[fit]}%`}
					data-focus-y={focusY ?? DEFAULT_FOCUS_Y[fit]}
					draggable={false}
					onError={() => setFailed((list) => [...list, current])}
				/>
			)}
		</Box>
	);
}
