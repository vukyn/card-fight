import { Box, chakra, Image, Text } from "@chakra-ui/react";
import { useReducedMotion } from "@/hooks";
import type { PackInfo } from "@/types";

export interface PackTileProps {
	pack: Pick<PackInfo, "name" | "series" | "image">;
	selected?: boolean;
	onSelect?: () => void;
	/** Enter on the tile: picks the pack and opens it at once (a click only picks it). */
	onOpen?: () => void;
}

/** A pack drawn from tokens (series name + code), or its art when it has one. Bobs under hover and focus. */
export function PackTile({ pack, selected = false, onSelect, onOpen }: PackTileProps) {
	const { reducedMotion } = useReducedMotion();
	const bob = reducedMotion
		? undefined
		: { animationName: "packBob", animationDuration: "1.2s", animationTimingFunction: "ease-in-out", animationIterationCount: "infinite" };
	return (
		<chakra.button
			type="button"
			onClick={onSelect}
			onKeyDown={(event) => {
				// Enter opens; preventDefault keeps it from also firing the click. A held Enter never repeats the open.
				if (event.key !== "Enter" || !onOpen) return;
				event.preventDefault();
				if (event.repeat) return;
				onSelect?.();
				onOpen();
			}}
			aria-pressed={selected}
			data-bob={reducedMotion ? "off" : "on"}
			position="relative"
			w="36"
			aspectRatio="63 / 88"
			rounded="lg"
			overflow="hidden"
			bg="cardBack.bg"
			color="cardBack.fg"
			borderWidth="2px"
			borderColor={selected ? "cursor.ring" : "cardBack.edge"}
			boxShadow={selected ? "0 0 18px {colors.cursor.ring}" : "0 6px 16px rgba(0, 0, 0, 0.45)"}
			cursor="pointer"
			_hover={bob}
			_focusVisible={{ ...bob, outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "3px" }}
		>
			{pack.image ? (
				<Image src={pack.image} alt="" w="full" h="full" objectFit="cover" />
			) : (
				<Box
					aria-hidden
					position="absolute"
					inset="0"
					bgImage="repeating-linear-gradient(45deg, {colors.cardBack.pattern} 0 6px, transparent 6px 12px)"
				/>
			)}
			<Box position="absolute" insetX="0" bottom="0" p="2" bg="blackAlpha.700" textAlign="center">
				<Text fontSize="xs" fontWeight="800" letterSpacing="widest" color="cardBack.edge">
					{pack.series.code}
				</Text>
				<Text fontSize="sm" fontWeight="700">
					{pack.series.name}
				</Text>
				<Text fontSize="xs">{pack.name}</Text>
			</Box>
		</chakra.button>
	);
}
