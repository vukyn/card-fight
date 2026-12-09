import type { ComponentType } from "react";
import { Box, type BoxProps } from "@chakra-ui/react";
import type { Card, Faction, Keyword, PrintingStyle, Rarity, Stance, Tag } from "@/types";
import { ColorlessFace } from "./ColorlessFace";
import { FoilFace } from "./FoilFace";
import { FullArtFace } from "./FullArtFace";
import { MangaFace } from "./MangaFace";
import { ParchmentFace } from "./ParchmentFace";
import { CARD_BOX, CARD_RADIUS, type CardSize, type CardState, type FaceProps } from "./faceProps";

export interface CardFaceProps {
	card: Card;
	image?: string;
	/** The printing's art focus (`focus_y`, 0-100 % from the top); absent = the face's default. */
	focusY?: number;
	style: PrintingStyle;
	/** Load the art at once instead of lazily; for faces that must show their art the moment they appear. */
	eager?: boolean;
	/**
	 * Show the full art even at a table size. By default `board` and `hand` faces show the small
	 * thumbnail and `detail` the full art; a face shown on its own, as a reveal, sets this.
	 */
	fullArt?: boolean;
	rarity?: Rarity;
	size: CardSize;
	stance?: Stance;
	state?: CardState;
	atkBonus?: number;
	defBonus?: number;
	keywords?: Keyword[];
	factions?: Faction[];
	tags?: Tag[];
}

// A new printing = one more face component here plus its story; nothing else changes.
// An unknown style (data newer than this build) reads as `normal`.
const FACES: Record<PrintingStyle, ComponentType<FaceProps>> = {
	normal: ParchmentFace,
	fullart: FullArtFace,
	foil: FoilFace,
	colorless: ColorlessFace,
	manga: MangaFace,
};

// Applied to the outermost box, so a defense card's ring and lift follow the
// horizontal slot it occupies. `dimmed` / `used` mark inactive cards, which
// WCAG exempts from text contrast; a filter keeps axe's contrast check on the
// undimmed colours rather than failing every greyed-out card.
const STATE_STYLE: Record<CardState, BoxProps> = {
	idle: {},
	cursor: {
		outline: "3px solid",
		outlineColor: "cursor.ring",
		outlineOffset: "2px",
		boxShadow: "0 0 14px 2px {colors.cursor.ring}",
	},
	selected: {
		transform: "translateY(-8px)",
		outline: "2px solid",
		outlineColor: "panel.fg",
		outlineOffset: "2px",
		boxShadow: "0 8px 16px rgba(0, 0, 0, 0.5)",
	},
	dimmed: { filter: "saturate(0.5) brightness(0.5)" },
	used: { filter: "grayscale(1) brightness(0.85)" },
};

/** One card face in the card's printing; `defense` lies it sideways inside a horizontal slot. */
export function CardFace({ card, image, focusY, eager, fullArt = false, style, rarity, size, stance = "attack", state = "idle", atkBonus, defBonus, keywords, factions, tags }: CardFaceProps) {
	const Face = FACES[style] ?? ParchmentFace;
	const defense = stance === "defense";
	const box = size === "detail" ? undefined : CARD_BOX[size];
	const thumb = size !== "detail" && !fullArt;

	const face = (
		<Box
			// Detail-size faces size their text in cqw against this box.
			css={size === "detail" ? { containerType: "inline-size" } : undefined}
			w={box ? `${box.w}px` : defense ? "calc(100% * 63 / 88)" : "100%"}
			h={box ? `${box.h}px` : undefined}
			aspectRatio={box ? undefined : "63 / 88"}
			{...(defense && {
				position: "absolute",
				top: "50%",
				left: "50%",
				transform: "translate(-50%, -50%) rotate(90deg)",
			})}
		>
			<Face card={card} image={image} focusY={focusY} eager={eager} thumb={thumb} rarity={rarity} size={size} atkBonus={atkBonus} defBonus={defBonus} keywords={keywords} factions={factions} tags={tags} />
		</Box>
	);

	return (
		<Box
			data-card={card.id}
			data-printing={style}
			data-size={size}
			data-stance={stance}
			data-state={state}
			position="relative"
			flexShrink={0}
			rounded={CARD_RADIUS[size]}
			transition="transform 120ms ease-out, filter 120ms ease-out, box-shadow 120ms ease-out"
			{...(defense && {
				// The slot is the card's box turned sideways, so a defense card never overlaps its neighbours.
				w: box ? `${box.h}px` : "100%",
				h: box ? `${box.w}px` : undefined,
				aspectRatio: box ? undefined : "88 / 63",
			})}
			{...(!defense && size === "detail" && { w: "100%" })}
			{...STATE_STYLE[state]}
		>
			{face}
		</Box>
	);
}
