import type { ReactNode } from "react";
import { Box } from "@chakra-ui/react";

/** Teeth along the crimped top and bottom edges. */
const TEETH = 22;
/** How deep a tooth cuts into the pack, in % of its height. */
const TOOTH = 1.4;

/** The pack's outline: straight sides, a zigzag crimp along the top and the bottom. */
function crimpOutline(): string {
	const step = 100 / TEETH;
	const top: string[] = [];
	const bottom: string[] = [];
	for (let i = 0; i <= TEETH; i++) {
		const x = (i * step).toFixed(2);
		top.push(`${x}% ${i % 2 ? TOOTH : 0}%`);
		bottom.push(`${x}% ${i % 2 ? 100 - TOOTH : 100}%`);
	}
	return `polygon(${[...top, ...bottom.reverse()].join(", ")})`;
}

const OUTLINE = crimpOutline();

/** A crimped seal strip: fine vertical ridges over a darker band. */
const CRIMP = "repeating-linear-gradient(90deg, rgba(255, 255, 255, 0.16) 0 2px, rgba(0, 0, 0, 0.28) 2px 5px), linear-gradient(rgba(10, 8, 20, 0.55), rgba(10, 8, 20, 0.35))";

export interface PackWrapperProps {
	/** The pack's art (or its fallback pattern), filling the whole wrapper. */
	children: ReactNode;
}

/**
 * The foil wrapper drawn around a pack's art: a crimped zigzag top and bottom with ridged seal
 * strips, darker sides and a soft diagonal sheen. The art itself is full bleed and frameless; this
 * is the only outline (its corners rounded), so a glow belongs on a parent as a `drop-shadow` (it follows the zigzag).
 */
export function PackWrapper({ children }: PackWrapperProps) {
	return (
		<Box data-part="pack-wrapper" w="full" h="full" rounded="xl" overflow="hidden">
		<Box position="relative" w="full" h="full" overflow="hidden" style={{ clipPath: OUTLINE }}>
			{children}
			<Box aria-hidden position="absolute" insetX="0" top="0" h="5.5%" bgImage={CRIMP} borderBottom="1px solid rgba(255, 255, 255, 0.12)" />
			<Box aria-hidden position="absolute" insetX="0" bottom="0" h="5.5%" bgImage={CRIMP} borderTop="1px solid rgba(255, 255, 255, 0.12)" />
			<Box
				aria-hidden
				position="absolute"
				inset="0"
				pointerEvents="none"
				bgImage="linear-gradient(115deg, transparent 30%, rgba(255, 255, 255, 0.14) 45%, transparent 58%)"
				boxShadow="inset 10px 0 14px -10px rgba(0, 0, 0, 0.7), inset -10px 0 14px -10px rgba(0, 0, 0, 0.7)"
			/>
		</Box>
		</Box>
	);
}
