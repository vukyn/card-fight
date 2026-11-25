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
	/** Bất tử just saved this unit in this step: its shield flashes, or breaks and fades when that was the last save. */
	protecting?: boolean;
	/** An empty slot the summon being placed may land in (the slot step of the keyboard). */
	pickable?: boolean;
	/** The summon being placed gives this unit up: `offered` may be toggled, `chosen` is picked. */
	sacrifice?: "offered" | "chosen";
}

/**
 * The Bất tử shield over a slot: a flame-orange ring and glow around the zone plus a small shield
 * badge in its corner. Shown while the unit still has a save this turn; gone once spent, so a
 * slot without it reads "this one can be destroyed now". At rest it is static. A save in this step
 * plays `motion`: `flash` (a save is left) flares it once; `break` (the last save was just spent)
 * flares it, then swells and fades it out, so the shield leaves visibly. The caller passes no
 * motion under reduced motion (`protectingIdxs` is empty then).
 */
function Shield({ motion }: { motion?: "flash" | "break" }) {
	const breaking = motion === "break";
	return (
		<Box
			aria-hidden
			position="absolute"
			inset="0"
			pointerEvents="none"
			zIndex="1"
			{...(breaking ? { "data-shield-breaking": true } : { "data-shield": true })}
			{...(motion && {
				animationName: breaking ? "shieldBreak" : "shieldFlash",
				animationDuration: `${breaking ? 2 * EFFECT_MS : EFFECT_MS}ms`,
				animationTimingFunction: "ease-out",
				animationFillMode: "forwards",
			})}
		>
			<Box
				position="absolute"
				inset="-3px"
				rounded="xl"
				borderWidth="2px"
				borderColor="keyword.undying.textOnDark"
				boxShadow="0 0 14px {colors.keyword.undying.textOnDark}, inset 0 0 10px {colors.keyword.undying.textOnDark}"
				opacity={0.85}
				pointerEvents="none"
				zIndex="1"
			/>
			<Flex
				aria-hidden
				position="absolute"
				top="-8px"
				right="-8px"
				w="22px"
				h="22px"
				rounded="full"
				align="center"
				justify="center"
				bg="keyword.undying.text"
				borderWidth="1.5px"
				borderColor="keyword.undying.textOnDark"
				color="keyword.undying.textOnDark"
				boxShadow="0 0 8px {colors.keyword.undying.textOnDark}"
				pointerEvents="none"
				zIndex="2"
			>
				<svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
					<path d="M12 2 4 5v6c0 5 3.4 9.7 8 11 4.6-1.3 8-6 8-11V5l-8-3z" />
				</svg>
			</Flex>
		</Box>
	);
}

/**
 * One monster slot. The slot is square and as wide as a card is tall, so a
 * defense card lying sideways fits inside it and never reaches its neighbour.
 */
export function FieldZone({ index, unit, art, cursor = false, target = false, used = false, dimmed = false, arriving = false, protecting = false, pickable = false, sacrifice }: FieldZoneProps) {
	const parts = [`Ô ${index + 1}`, unit ? cardLabel(unit.card, unit.stance, unitBonus(unit)) : "trống"];
	if (unit?.counters?.length) parts.push(unit.counters.map((counter) => `${counter.label} ${counter.count}`).join(", "));
	if (unit?.extra_attacks) parts.push(`+${unit.extra_attacks} lượt đánh`);
	// Bất tử with a save left this turn: it cannot be destroyed in battle yet. Read from the view only.
	const shielded = unit !== undefined && (unit.card.undying ?? 0) > (unit.undying_used ?? 0);
	if (shielded) parts.push("còn Bất tử");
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
			{shielded ? <Shield motion={protecting ? "flash" : undefined} /> : unit && protecting ? <Shield motion="break" /> : null}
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
