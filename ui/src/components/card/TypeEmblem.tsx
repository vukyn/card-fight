import { Box } from "@chakra-ui/react";
import type { IconType } from "react-icons";
import { LuHourglass, LuMountain, LuSparkles, LuSword, LuTriangleAlert } from "react-icons/lu";
import type { Card } from "@/types";
import { type FrameType, type SpellKind, typeName } from "@/utils";
import type { CardSize } from "./faceProps";
import { typeTone } from "./typeTone";

// The name row is ~12.5px tall at board size, so the emblem fits it without growing the row.
const EMBLEM: Record<CardSize, { box: string; icon: string }> = {
	board: { box: "12px", icon: "9px" },
	hand: { box: "13px", icon: "10px" },
	detail: { box: "clamp(13px, 8cqw, 22px)", icon: "clamp(9px, 5.5cqw, 15px)" },
};

/** The icon a spell's emblem draws per kind; instant is the default spell and keeps the sparkle. */
const KIND_ICON: Record<SpellKind, { icon: IconType; name: string }> = {
	instant: { icon: LuSparkles, name: "sparkles" },
	equip: { icon: LuSword, name: "sword" },
	environment: { icon: LuMountain, name: "mountain" },
	continuous: { icon: LuHourglass, name: "hourglass" },
};

const TRAP_ICON = { icon: LuTriangleAlert, name: "triangle-alert" };

export interface TypeEmblemProps {
	/** A spell or trap; a monster has no emblem. */
	card: Card;
	type: FrameType;
	size: CardSize;
	/** `ink` keeps the manga face black and white (ink fill, paper icon). */
	ink?: boolean;
}

/**
 * The type emblem leading a spell's or trap's name row: a circle with the spell kind's icon
 * (sparkle, sword, mountain) or a square with a warning triangle for a trap. The shape keeps the
 * type readable where colour cannot (colorless, manga); the label names it for screen readers.
 */
export function TypeEmblem({ card, type, size, ink = false }: TypeEmblemProps) {
	const emblem = EMBLEM[size];
	const kind = type === "spell" ? (card.spell ?? "instant") : undefined;
	const { icon: Icon, name } = kind ? KIND_ICON[kind] : TRAP_ICON;
	const label = typeName(card);
	return (
		<Box
			role="img"
			aria-label={label}
			title={label}
			data-type-emblem={type}
			data-icon={name}
			data-kind={type === "spell" ? card.spell : undefined}
			flexShrink={0}
			display="inline-flex"
			alignItems="center"
			justifyContent="center"
			w={emblem.box}
			h={emblem.box}
			rounded={type === "spell" ? "full" : "2px"}
			bg={ink ? "manga.ink" : typeTone(type, "edge")}
			color={ink ? "manga.paper" : typeTone(type, "ink")}
			css={{ "& svg": { width: emblem.icon, height: emblem.icon, strokeWidth: 2.5 } }}
		>
			<Icon aria-hidden />
		</Box>
	);
}
