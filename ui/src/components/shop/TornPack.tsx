import { useRef, type PointerEvent } from "react";
import { useTranslation } from "react-i18next";
import { Box, chakra, Image, Text, VisuallyHidden } from "@chakra-ui/react";
import type { PackInfo } from "@/types";
import { localName, type Lang } from "@/utils";
import { motion, MOTION_MS, TEAR_DRAG_PX } from "./motion";
import { PackWrapper } from "./PackWrapper";

const PACK_W = 200;

interface PackArtProps {
	pack: Pick<PackInfo, "name" | "name_en" | "series" | "image">;
}

/** The pack itself: its art, or a pattern from tokens with the series code and name. */
function PackArt({ pack }: PackArtProps) {
	const { i18n } = useTranslation();
	return (
		<Box position="relative" w="full" h="full" bg="cardBack.bg" color="cardBack.fg">
			<PackWrapper>
			{pack.image ? (
				<Image src={pack.image} alt="" w="full" h="full" objectFit="cover" />
			) : (
				<Box aria-hidden position="absolute" inset="0" bgImage="repeating-linear-gradient(45deg, {colors.cardBack.pattern} 0 8px, transparent 8px 16px)" />
			)}
			</PackWrapper>
			<Box position="absolute" insetX="0" bottom="5.5%" p="3" bg="blackAlpha.700" textAlign="center">
				<Text fontSize="sm" fontWeight="800" letterSpacing="widest" color="cardBack.edge">
					{pack.series.code}
				</Text>
				<Text fontSize="md" fontWeight="700">
					{pack.series.name}
				</Text>
				<Text fontSize="sm">{localName(pack, i18n.language as Lang)}</Text>
			</Box>
		</Box>
	);
}

export interface TornPackProps {
	pack: Pick<PackInfo, "name" | "name_en" | "series" | "image">;
	/** `whole` waits for the tear; `torn` splits it in two halves. */
	state: "whole" | "torn";
	/** How the whole pack arrives: zoomed to the centre from the shop, or flying in after `Mở tiếp`. */
	entrance: "zoom" | "flyIn";
	reducedMotion: boolean;
	onTear: () => void;
}

/** The pack in the middle of the opening: click, Enter (handled by the page) or a drag tears it. */
export function TornPack({ pack, state, entrance, reducedMotion, onTear }: TornPackProps) {
	const { t } = useTranslation();
	const start = useRef<{ x: number; y: number }>(undefined);

	if (state === "torn") {
		return (
			<Box data-part="torn-pack" position="relative" w={`${PACK_W}px`} aspectRatio="63 / 88" aria-hidden>
				{([-1, 1] as const).map((dir) => (
					<Box
						key={dir}
						data-part={dir < 0 ? "tear-left" : "tear-right"}
						position="absolute"
						inset="0"
						clipPath={dir < 0 ? "polygon(0 0, 52% 0, 46% 30%, 54% 55%, 47% 80%, 52% 100%, 0 100%)" : "polygon(52% 0, 100% 0, 100% 100%, 52% 100%, 47% 80%, 54% 55%, 46% 30%)"}
						css={{ "--tear-dir": String(dir) }}
						{...motion(reducedMotion, "packTear", MOTION_MS.tear, { easing: "cubic-bezier(0.3, 0, 0.6, 1)" })}
					>
						<PackArt pack={pack} />
					</Box>
				))}
			</Box>
		);
	}

	const onPointerDown = (event: PointerEvent<HTMLButtonElement>) => {
		start.current = { x: event.clientX, y: event.clientY };
	};
	const onPointerMove = (event: PointerEvent<HTMLButtonElement>) => {
		if (!start.current) return;
		if (Math.hypot(event.clientX - start.current.x, event.clientY - start.current.y) >= TEAR_DRAG_PX) {
			start.current = undefined;
			onTear();
		}
	};
	const onPointerEnd = () => {
		start.current = undefined;
	};

	return (
		<chakra.button
			type="button"
			data-part="pack"
			onClick={onTear}
			onPointerDown={onPointerDown}
			onPointerMove={onPointerMove}
			onPointerUp={onPointerEnd}
			onPointerCancel={onPointerEnd}
			onPointerLeave={onPointerEnd}
			w={`${PACK_W}px`}
			aspectRatio="63 / 88"
			rounded="xl"
			cursor="grab"
			// A drag on touch must tear, not scroll the page.
			touchAction="none"
			boxShadow="0 0 28px {colors.cursor.ring}"
			_focusVisible={{ outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "4px" }}
			{...(entrance === "zoom" ? motion(reducedMotion, "packZoom", MOTION_MS.zoom) : motion(reducedMotion, "packFlyIn", MOTION_MS.flyIn))}
		>
			{/* The name is the pack's visible text after this prefix (axe: label-content-name-mismatch). */}
			<VisuallyHidden>{t("shop.tearPrefix")}</VisuallyHidden>
			<PackArt pack={pack} />
		</chakra.button>
	);
}
