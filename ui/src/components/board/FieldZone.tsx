import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import type { Unit } from "@/types";
import { CardFace } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { cardLabel, unitBonus, type CardArtResult } from "@/utils";
import { CounterPills } from "./CounterPills";
import { ZONE_SIZE } from "./zone";

export interface FieldZoneProps {
	/** 0-based slot index; shown 1-based in the accessible name. */
	index: number;
	unit?: Unit;
	/** Printing, art and rarity of the unit's card, from `cardArt`. */
	art?: CardArtResult;
	cursor?: boolean;
	target?: boolean;
	used?: boolean;
	/** The unit has no legal action; drawn dimmed unless it is the cursor, a target or used. */
	dimmed?: boolean;
	/** The unit was just summoned: it fades in as its flying copy lands (`EffectsLayer`). */
	arriving?: boolean;
	/** An empty slot the summon being placed may land in (the slot step of the keyboard). */
	pickable?: boolean;
	/** The summon being placed gives this unit up: `offered` may be toggled, `chosen` is picked. */
	sacrifice?: "offered" | "chosen";
}

/**
 * One monster slot. The slot is square and as wide as a card is tall, so a
 * defense card lying sideways fits inside it and never reaches its neighbour.
 */
export function FieldZone({ index, unit, art, cursor = false, target = false, used = false, dimmed = false, arriving = false, pickable = false, sacrifice }: FieldZoneProps) {
	const parts = [`Ô ${index + 1}`, unit ? cardLabel(unit.card, unit.stance, unitBonus(unit)) : "trống"];
	if (unit?.counters?.length) parts.push(unit.counters.map((counter) => `${counter.label} ${counter.count}`).join(", "));
	if (unit?.extra_attacks) parts.push(`+${unit.extra_attacks} lượt đánh`);
	if (unit && used) parts.push("đã dùng");
	if (target) parts.push("mục tiêu hợp lệ");
	const open = pickable && !unit;
	if (open) parts.push("chọn được để summon");
	if (sacrifice === "chosen") parts.push("đã chọn để hiến tế");
	else if (sacrifice === "offered") parts.push("chọn được để hiến tế");
	const inactive = unit !== undefined && dimmed && !cursor && !target && !used;

	return (
		<Flex
			role="listitem"
			aria-current={cursor ? "true" : undefined}
			aria-disabled={inactive ? "true" : undefined}
			data-zone={index}
			data-target={target || undefined}
			data-pickable={open || undefined}
			data-sacrifice={sacrifice}
			position="relative"
			flexShrink={0}
			align="center"
			justify="center"
			w={`${ZONE_SIZE}px`}
			h={`${ZONE_SIZE}px`}
			rounded="lg"
			bg={open ? "whiteAlpha.100" : "blackAlpha.300"}
			borderWidth="1.5px"
			borderStyle="dashed"
			borderColor={target || sacrifice === "chosen" ? "stat.atk" : open || sacrifice === "offered" ? "cursor.ring" : unit ? "transparent" : "table.zoneLine"}
			boxShadow={
				target || sacrifice === "chosen"
					? "0 0 0 2px {colors.stat.atk}, 0 0 16px {colors.stat.atk}"
					: open || sacrifice === "offered"
						? "0 0 12px {colors.cursor.ring}"
						: undefined
			}
			// Empty slot under the cursor (the summon slot step) still shows the ring.
			{...(cursor &&
				!unit && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
		>
			<VisuallyHidden>{parts.join(", ")}</VisuallyHidden>
			{unit?.counters?.length || unit?.extra_attacks ? (
				// Never over the stats row: an attack card (112 tall) takes the zone, so the pills sit over the top of its art;
				// a defense card is turned sideways and leaves a band under it. The name above already says them: sight only.
				<Box
					aria-hidden
					position="absolute"
					{...(unit.stance === "defense" ? { bottom: "1" } : { top: "6" })}
					left="0"
					right="0"
					px="1"
					zIndex="1"
					pointerEvents="none"
				>
					<CounterPills counters={unit.counters} extraAttacks={unit.extra_attacks} compact />
				</Box>
			) : null}
			{unit ? (
				<Box
					aria-hidden
					data-arriving={arriving || undefined}
					{...(arriving && { animationName: "boardLand", animationDuration: `${EFFECT_MS}ms`, animationTimingFunction: "ease-out" })}
				>
					<CardFace
						card={unit.card}
						image={art?.image}
						style={art?.style ?? "normal"}
						rarity={art?.info?.rarity}
						size="board"
						atkBonus={unitBonus(unit)}
						stance={unit.stance}
						state={cursor ? "cursor" : used ? "used" : inactive ? "dimmed" : "idle"}
					/>
				</Box>
			) : (
				<Text aria-hidden fontSize="xs" color={open ? "cursor.ring" : "panel.muted"} fontWeight={open ? "700" : undefined} letterSpacing="wide">
					{open ? `Ô ${index + 1}` : "trống"}
				</Text>
			)}
		</Flex>
	);
}
