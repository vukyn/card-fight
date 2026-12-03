import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import type { SpellSlot } from "@/types";
import { TypeEmblem, typeTone } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { cardLabel, frameType } from "@/utils";
import { CounterPills } from "./CounterPills";
import { EquipMark } from "./EquipMark";
import { SPELL_ZONE } from "./zone";

// The card back's diamond lattice (`CardBack`), for the opponent's face-down strip.
const BACK_LATTICE =
	"repeating-linear-gradient(45deg, {colors.cardBack.pattern} 0 2px, transparent 2px 9px), repeating-linear-gradient(-45deg, {colors.cardBack.pattern} 0 2px, transparent 2px 9px)";

export interface SpellZoneProps {
	/** 0-based Phép/Bẫy zone; shown 1-based in the accessible name. */
	index: number;
	/** The card in the zone; absent for an empty zone. */
	slot?: SpellSlot;
	/** Name of the monster an equip is attached to (`slot.equip_to`), for the accessible name. */
	equippedName?: string;
	cursor?: boolean;
	/** The card was just cast here: it fades in as its flying copy lands (`EffectsLayer`). */
	arriving?: boolean;
}

/**
 * One Phép/Bẫy zone: a low strip as wide as a monster slot, so the row lines up under (or over)
 * the monsters. A card shows as its type emblem and name on the spell tone; the card itself is in
 * the detail panel. An equip carries the badge its monster carries too. An empty zone is a faint outline.
 * A face-down card shows its name and an "úp" marker to its owner, and only a card back with "Lá úp" to the opponent.
 */
export function SpellZone({ index, slot, equippedName, cursor = false, arriving = false }: SpellZoneProps) {
	const card = slot?.card;
	const equipped = card !== undefined && slot !== undefined && slot.equip_to >= 0;
	// A face-down card: the owner still reads its name; the opponent's copy is blank and is never named.
	const faceDown = card !== undefined && slot?.face_down === true;
	const hidden = faceDown && !card.name;
	// EFX-063: an exposed face-down card is named to both seats.
	const exposed = faceDown && !hidden && slot?.exposed === true;
	const parts = [`Phép ${index + 1}`, hidden ? "Lá úp" : faceDown ? `${card.name}, đang úp${exposed ? ", đã bị lộ" : ""}` : card ? cardLabel(card) : "trống"];
	if (equipped) parts.push(`trang bị cho Ô ${slot.equip_to + 1}${slot.equip_opp ? " bên kia" : ""}${equippedName ? ` (${equippedName})` : ""}`);
	// A continuous spell's countdown (RUL-015), from the view.
	const turnsLeft = card ? (slot?.turns_left ?? 0) : 0;
	if (turnsLeft > 0) parts.push(`còn ${turnsLeft} lượt`);
	// A spell or trap (the row is the Phép/Bẫy row); its frame tone colours the strip.
	const counters = card ? slot?.counters : undefined;
	const activated = card !== undefined && slot?.activated === true;
	if (counters && counters.length > 0) parts.push(counters.map((counter) => `${counter.label} ${counter.count}`).join(", "));
	if (activated) parts.push("đã kích hoạt lượt này");
	const type = card ? (frameType(card) ?? "spell") : "spell";

	return (
		<Flex
			role="listitem"
			aria-current={cursor ? "true" : undefined}
			data-spell-zone={index}
			data-filled={card ? true : undefined}
			data-face-down={faceDown ? (hidden ? "hidden" : exposed ? "exposed" : "own") : undefined}
			position="relative"
			flexShrink={0}
			align="center"
			gap="1.5"
			w={`${SPELL_ZONE.w}px`}
			h={`${SPELL_ZONE.h}px`}
			px="2"
			rounded="md"
			{...(hidden
				? { bg: "cardBack.bg", bgImage: BACK_LATTICE, borderWidth: "1.5px", borderColor: typeTone(type, "edge"), boxShadow: "0 2px 8px rgba(0, 0, 0, 0.45)" }
				: card
					? { bg: typeTone(type, "band"), borderWidth: "1.5px", borderColor: typeTone(type, "edge"), boxShadow: "0 2px 8px rgba(0, 0, 0, 0.45)" }
					: { borderWidth: "1px", borderStyle: "dashed", borderColor: "table.zoneLine", opacity: 0.55 })}
			{...(cursor && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
			// Spent this turn: desaturated rather than faded, so the name keeps its contrast.
			{...(activated && { filter: "saturate(0.3) brightness(0.85)" })}
			data-activated={activated ? true : undefined}
			{...(arriving && { animationName: "boardLand", animationDuration: `${EFFECT_MS}ms`, animationTimingFunction: "ease-out" })}
		>
			<VisuallyHidden>{parts.join(", ")}</VisuallyHidden>
			{hidden ? (
				<Text aria-hidden flex="1" textAlign="center" fontSize="xs" fontWeight="800" color={typeTone(type, "rim")} textShadow="0 1px 2px rgba(0, 0, 0, 0.8)">
					Lá úp
				</Text>
			) : card ? (
				<>
					<Box aria-hidden display="contents">
						<TypeEmblem card={card} type={type} size="hand" />
					</Box>
					<Text aria-hidden flex="1" minW="0" truncate fontSize="xs" fontWeight="700" color={typeTone(type, "edge")}>
						{card.name}
					</Text>
					{faceDown && (
						<Text aria-hidden flexShrink={0} px="1" rounded="sm" fontSize="2xs" fontWeight="800" lineHeight="1.4" bg={typeTone(type, "edge")} color={typeTone(type, "ink")}>
							úp
						</Text>
					)}
					{exposed && (
						<Text aria-hidden data-exposed flexShrink={0} px="1" rounded="sm" fontSize="2xs" fontWeight="800" lineHeight="1.4" bg="counter.immune.bg" color="counter.immune.fg">
							Lộ
						</Text>
					)}
					{turnsLeft > 0 && (
						<Text aria-hidden data-turns-left={turnsLeft} flexShrink={0} px="1" rounded="sm" fontSize="2xs" fontWeight="800" lineHeight="1.4" whiteSpace="nowrap" bg={typeTone(type, "edge")} color={typeTone(type, "ink")}>
							{`${turnsLeft} lượt`}
						</Text>
					)}
					{counters && counters.length > 0 && (
						// Under the strip's bottom edge, centred, so the name keeps the strip's width.
						<Box aria-hidden data-zone-counters position="absolute" bottom="-7px" left="0" right="0" zIndex="1" pointerEvents="none">
							<CounterPills counters={counters} compact />
						</Box>
					)}
					{equipped && (
						// On the zone's corner, as on its monster's, so the name keeps the strip's width.
						<Box aria-hidden position="absolute" top="-8px" right="-6px" zIndex="1" pointerEvents="none">
							<EquipMark zone={index} />
						</Box>
					)}
				</>
			) : null}
		</Flex>
	);
}
