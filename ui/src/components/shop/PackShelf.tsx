import { useTranslation } from "react-i18next";
import { Box, Flex, HStack, IconButton, Image, Text } from "@chakra-ui/react";
import { LuChevronLeft, LuChevronRight } from "react-icons/lu";
import { useReducedMotion } from "@/hooks";
import type { PackInfo } from "@/types";
import { localName, wrapIndex, type Lang, type ShowcaseCard } from "@/utils";
import { ThumbImage } from "@/components/card";
import { ComingSoonBadge } from "./ComingSoonBadge";
import { PackWrapper } from "./PackWrapper";

/** The selected pack's width (owner 2026-11-28: full size, the page scrolls rather than shrink it). */
export const PACK_W = "min(18rem, 70vw)";

/** A neighbour pack's width beside the selected one. */
const SIDE_W = "9rem";

/**
 * A pack's cover inside its drawn wrapper (`PackWrapper`): its art full bleed, or a pattern from
 * tokens with the series code and name when it has none.
 */
export function PackCover({ pack, w }: { pack: Pick<PackInfo, "name" | "series" | "image">; w: string }) {
	return (
		<Box position="relative" w={w} aspectRatio="63 / 88" rounded="xl" overflow="hidden" bg="cardBack.bg" color="cardBack.fg" style={{ clipPath: "inherit" }}>
			<PackWrapper>
			{pack.image ? (
				<Image src={pack.image} alt="" w="full" h="full" objectFit="cover" />
			) : (
				<>
					<Box aria-hidden position="absolute" inset="0" bgImage="repeating-linear-gradient(45deg, {colors.cardBack.pattern} 0 8px, transparent 8px 16px)" />
					<Flex position="absolute" inset="0" direction="column" align="center" justify="center" gap="1" p="3" textAlign="center">
						<Text fontSize="sm" fontWeight="800" letterSpacing="widest" color="cardBack.edge">
							{pack.series.code}
						</Text>
						<Text fontSize="md" fontWeight="700">
							{pack.series.name}
						</Text>
					</Flex>
				</>
			)}
			</PackWrapper>
		</Box>
	);
}

/** Where each of the (up to four) showcase cards fans out behind the pack: a shift in card widths and a tilt. */
const FAN = [
	{ x: -100, r: -22 },
	{ x: -37, r: -8 },
	{ x: 37, r: 8 },
	{ x: 100, r: 22 },
];

export interface PackShelfProps {
	packs: PackInfo[];
	/** The selected pack's index into `packs`. */
	index: number;
	onIndex(index: number): void;
	/** The selected pack's showcase (`packShowcase`), fanned out behind it. */
	showcase: ShowcaseCard[];
}

/**
 * The shop's shelf: the selected pack large in the middle with its best cards fanned out behind
 * it, its neighbours dimmed on either side, arrows and one dot per pack below. The keyboard
 * (←/→) lives on the page; the arrows and dots are plain buttons.
 */
export function PackShelf({ packs, index, onIndex, showcase }: PackShelfProps) {
	const { t, i18n } = useTranslation();
	const lang = i18n.language as Lang;
	const { reducedMotion } = useReducedMotion();
	const selected = packs[index];
	const many = packs.length > 1;
	const side = (offset: number) => packs[wrapIndex(index + offset, packs.length)];
	const bob = reducedMotion ? undefined : { animationName: "packBob", animationDuration: "2.4s", animationTimingFunction: "ease-in-out", animationIterationCount: "infinite" };
	if (!selected) return null;
	return (
		<Flex direction="column" align="center" gap="5" w="full" role="group" aria-label={t("shop.shelf.ariaLabel")}>
			<HStack gap={{ base: "3", md: "7" }} justify="center" w="full">
				{many && (
					<IconButton aria-label={t("shop.shelf.prev")} variant="outline" rounded="full" size="lg" borderColor="table.zoneLine" color="panel.fg" _hover={{ borderColor: "cursor.ring", bg: "whiteAlpha.100" }} onClick={() => onIndex(wrapIndex(index - 1, packs.length))}>
						<LuChevronLeft />
					</IconButton>
				)}
				{many && (
					<Box aria-hidden opacity="0.4" filter="saturate(0.6)" display={{ base: "none", md: "block" }} data-part="side-pack">
						<PackCover pack={side(-1)} w={SIDE_W} />
					</Box>
				)}
				<Box position="relative" w={PACK_W} aspectRatio="63 / 88" mt="10" data-part="selected-pack">
					<Box aria-hidden position="absolute" inset="0" display="flex" justifyContent="center" alignItems="flex-start">
						{showcase.map((card, at) => {
							const fan = FAN[at] ?? FAN[FAN.length - 1];
							return (
								<ThumbImage
									key={card.id}
									src={card.image}
									alt=""
									title={card.name}
									data-part="showcase-card"
									position="absolute"
									top="-9%"
									w="40%"
									h="auto"
									aspectRatio="63 / 88"
									objectFit="cover"
									rounded="lg"
									borderWidth="2px"
									borderColor="cardBack.edge"
									boxShadow="0 10px 24px rgba(0, 0, 0, 0.55)"
									transformOrigin="50% 120%"
									transform={`translateX(${fan.x}%) rotate(${fan.r}deg)`}
								/>
							);
						})}
					</Box>
					<Box
						position="absolute"
						inset="0"
						filter="drop-shadow(0 0 1.5px #ffd23f) drop-shadow(0 0 10px rgba(255, 210, 63, 0.45)) drop-shadow(0 22px 30px rgba(0, 0, 0, 0.6))"
						{...bob}
					>
						<PackCover pack={selected} w="full" />
						<Text srOnly>{localName(selected, lang)}</Text>
					</Box>
					{selected.coming_soon && (
						<Box aria-hidden position="absolute" top="14%" left="50%" transform="translateX(-50%) rotate(-6deg)" data-part="coming-soon-ribbon">
							<ComingSoonBadge />
						</Box>
					)}
				</Box>
				{many && (
					<Box aria-hidden opacity="0.4" filter="saturate(0.6)" display={{ base: "none", md: "block" }} data-part="side-pack">
						<PackCover pack={side(1)} w={SIDE_W} />
					</Box>
				)}
				{many && (
					<IconButton aria-label={t("shop.shelf.next")} variant="outline" rounded="full" size="lg" borderColor="table.zoneLine" color="panel.fg" _hover={{ borderColor: "cursor.ring", bg: "whiteAlpha.100" }} onClick={() => onIndex(wrapIndex(index + 1, packs.length))}>
						<LuChevronRight />
					</IconButton>
				)}
			</HStack>
			{many && (
				<HStack gap="2" aria-label={t("shop.shelf.pick")}>
					{packs.map((pack, at) => (
						<Box
							as="button"
							key={pack.id}
							aria-label={localName(pack, lang)}
							aria-current={at === index ? "true" : undefined}
							onClick={() => onIndex(at)}
							h="2.5"
							w={at === index ? "7" : "2.5"}
							rounded="full"
							bg={at === index ? "cursor.ring" : "whiteAlpha.300"}
							cursor="pointer"
							transition="width 160ms ease"
							_focusVisible={{ outline: "2px solid", outlineColor: "cursor.ring", outlineOffset: "2px" }}
						/>
					))}
				</HStack>
			)}
		</Flex>
	);
}
