"use client";

import { useState } from "react";
import { Box, Image } from "@chakra-ui/react";

export interface CardArtProps {
	src?: string;
	alt: string;
	/** `frame`: art sits in the parchment window. `bleed`: art covers the whole card. `tone`: manga window on screentone dots. */
	fit: "frame" | "bleed" | "tone";
}

// Sunken stripes shown under the image while it loads, and alone when the card
// has no art or the file fails to load.
const PATTERN: Record<CardArtProps["fit"], string> = {
	frame: "repeating-linear-gradient(45deg, {colors.parchment.pattern} 0 6px, {colors.parchment.patternAlt} 6px 12px)",
	bleed: "repeating-linear-gradient(45deg, {colors.fullart.pattern} 0 6px, {colors.fullart.patternAlt} 6px 12px)",
	tone: "radial-gradient({colors.manga.tone} 1.2px, transparent 1.6px)",
};

export function CardArt({ src, alt, fit }: CardArtProps) {
	// Remember WHICH src failed, so a new src gets its own attempt without an effect.
	const [failedSrc, setFailedSrc] = useState<string>();
	const showImage = Boolean(src) && src !== failedSrc;

	return (
		<Box position="relative" w="100%" h="100%" overflow="hidden" bgImage={PATTERN[fit]} bgSize={fit === "tone" ? "6px 6px" : undefined} data-art={showImage ? "image" : "pattern"}>
			{showImage && (
				<Image
					src={src}
					alt={alt}
					w="100%"
					h="100%"
					objectFit="cover"
					draggable={false}
					onError={() => setFailedSrc(src)}
				/>
			)}
		</Box>
	);
}
