import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import type { Skin, Unit } from "@/types";
import { CardFace } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { cardLabel } from "@/utils";
import { ZONE_SIZE } from "./zone";

export interface FieldZoneProps {
	/** 0-based slot index; shown 1-based in the accessible name. */
	index: number;
	unit?: Unit;
	skin: Skin;
	image?: string;
	cursor?: boolean;
	target?: boolean;
	used?: boolean;
	/** The unit has no legal action; drawn dimmed unless it is the cursor, a target or used. */
	dimmed?: boolean;
	/** The unit was just summoned: it fades in as its flying copy lands (`EffectsLayer`). */
	arriving?: boolean;
}

/**
 * One monster slot. The slot is square and as wide as a card is tall, so a
 * defense card lying sideways fits inside it and never reaches its neighbour.
 */
export function FieldZone({ index, unit, skin, image, cursor = false, target = false, used = false, dimmed = false, arriving = false }: FieldZoneProps) {
	const parts = [`Ô ${index + 1}`, unit ? cardLabel(unit.card, unit.stance) : "trống"];
	if (unit && used) parts.push("đã dùng");
	if (target) parts.push("mục tiêu hợp lệ");
	const inactive = unit !== undefined && dimmed && !cursor && !target && !used;

	return (
		<Flex
			role="listitem"
			aria-current={cursor ? "true" : undefined}
			aria-disabled={inactive ? "true" : undefined}
			data-zone={index}
			data-target={target || undefined}
			position="relative"
			flexShrink={0}
			align="center"
			justify="center"
			w={`${ZONE_SIZE}px`}
			h={`${ZONE_SIZE}px`}
			rounded="lg"
			bg="blackAlpha.300"
			borderWidth="1.5px"
			borderStyle="dashed"
			borderColor={target ? "stat.atk" : unit ? "transparent" : "table.zoneLine"}
			boxShadow={target ? "0 0 0 2px {colors.stat.atk}, 0 0 16px {colors.stat.atk}" : undefined}
			// Empty slot under the cursor (e.g. a future summon target) still shows the ring.
			{...(cursor &&
				!unit && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
		>
			<VisuallyHidden>{parts.join(", ")}</VisuallyHidden>
			{unit ? (
				<Box
					aria-hidden
					data-arriving={arriving || undefined}
					{...(arriving && { animationName: "boardLand", animationDuration: `${EFFECT_MS}ms`, animationTimingFunction: "ease-out" })}
				>
					<CardFace
						card={unit.card}
						image={image}
						skin={skin}
						size="board"
						stance={unit.stance}
						state={cursor ? "cursor" : used ? "used" : inactive ? "dimmed" : "idle"}
					/>
				</Box>
			) : (
				<Text aria-hidden fontSize="xs" color="panel.muted" letterSpacing="wide">
					trống
				</Text>
			)}
		</Flex>
	);
}
