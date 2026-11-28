import { Box, Flex, HStack, IconButton, Image, Text } from "@chakra-ui/react";
import { LuChevronLeft, LuChevronRight } from "react-icons/lu";
import { useReducedMotion } from "@/hooks";
import type { PackInfo } from "@/types";
import { wrapIndex, type ShowcaseCard } from "@/utils";

/** A pack's cover: its art, or a pattern from tokens with the series code and name when it has none. */
export function PackCover({ pack, w }: { pack: Pick<PackInfo, "name" | "series" | "image">; w: string }) {
	return (
		<Box position="relative" w={w} aspectRatio="63 / 88" rounded="xl" overflow="hidden" bg="cardBack.bg" color="cardBack.fg">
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
		</Box>
	);
}

/** Where each of the (up to four) showcase cards fans out behind the pack. */
const FAN = [
	{ x: -120, r: -22 },
	{ x: -44, r: -8 },
	{ x: 44, r: 8 },
	{ x: 120, r: 22 },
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
	const { reducedMotion } = useReducedMotion();
	const selected = packs[index];
	const many = packs.length > 1;
	const side = (offset: number) => packs[wrapIndex(index + offset, packs.length)];
	const bob = reducedMotion ? undefined : { animationName: "packBob", animationDuration: "2.4s", animationTimingFunction: "ease-in-out", animationIterationCount: "infinite" };
	if (!selected) return null;
	return (
		<Flex direction="column" align="center" gap="5" w="full" role="group" aria-label="Các gói bài">
			<HStack gap={{ base: "3", md: "7" }} justify="center" w="full">
				{many && (
					<IconButton aria-label="Gói trước" variant="outline" rounded="full" size="lg" borderColor="table.zoneLine" color="panel.fg" _hover={{ borderColor: "cursor.ring", bg: "whiteAlpha.100" }} onClick={() => onIndex(wrapIndex(index - 1, packs.length))}>
						<LuChevronLeft />
					</IconButton>
				)}
				{many && (
					<Box aria-hidden opacity="0.4" filter="saturate(0.6)" display={{ base: "none", md: "block" }} data-part="side-pack">
						<PackCover pack={side(-1)} w="36" />
					</Box>
				)}
				<Box position="relative" w={{ base: "56", md: "72" }} aspectRatio="63 / 88" mt="10" data-part="selected-pack">
					<Box aria-hidden position="absolute" inset="0" display="flex" justifyContent="center" alignItems="flex-start">
						{showcase.map((card, at) => {
							const fan = FAN[at] ?? FAN[FAN.length - 1];
							return (
								<Image
									key={card.id}
									src={card.image}
									alt=""
									title={card.name}
									data-part="showcase-card"
									position="absolute"
									top="-10"
									w="120px"
									h="auto"
									aspectRatio="63 / 88"
									objectFit="cover"
									rounded="lg"
									borderWidth="2px"
									borderColor="cardBack.edge"
									boxShadow="0 10px 24px rgba(0, 0, 0, 0.55)"
									transformOrigin="50% 120%"
									transform={`translateX(${fan.x}px) rotate(${fan.r}deg)`}
								/>
							);
						})}
					</Box>
					<Box position="absolute" inset="0" rounded="xl" borderWidth="3px" borderColor="cursor.ring" boxShadow="0 0 0 6px rgba(255, 210, 63, 0.12), 0 24px 60px rgba(0, 0, 0, 0.6)" overflow="hidden" {...bob}>
						<PackCover pack={selected} w="full" />
						<Text srOnly>{selected.name}</Text>
					</Box>
				</Box>
				{many && (
					<Box aria-hidden opacity="0.4" filter="saturate(0.6)" display={{ base: "none", md: "block" }} data-part="side-pack">
						<PackCover pack={side(1)} w="36" />
					</Box>
				)}
				{many && (
					<IconButton aria-label="Gói sau" variant="outline" rounded="full" size="lg" borderColor="table.zoneLine" color="panel.fg" _hover={{ borderColor: "cursor.ring", bg: "whiteAlpha.100" }} onClick={() => onIndex(wrapIndex(index + 1, packs.length))}>
						<LuChevronRight />
					</IconButton>
				)}
			</HStack>
			{many && (
				<HStack gap="2" aria-label="Chọn gói">
					{packs.map((pack, at) => (
						<Box
							as="button"
							key={pack.id}
							aria-label={pack.name}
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
