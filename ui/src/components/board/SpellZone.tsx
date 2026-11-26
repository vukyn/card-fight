import { Box, Flex, Text, VisuallyHidden } from "@chakra-ui/react";
import type { SpellSlot } from "@/types";
import { TypeEmblem, typeTone } from "@/components/card";
import { EFFECT_MS } from "@/consts";
import { cardLabel, frameType } from "@/utils";
import { EquipMark } from "./EquipMark";
import { SPELL_ZONE } from "./zone";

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
 */
export function SpellZone({ index, slot, equippedName, cursor = false, arriving = false }: SpellZoneProps) {
	const card = slot?.card;
	const equipped = card !== undefined && slot !== undefined && slot.equip_to >= 0;
	const parts = [`Phép ${index + 1}`, card ? cardLabel(card) : "trống"];
	if (equipped) parts.push(`trang bị cho Ô ${slot.equip_to + 1}${equippedName ? ` (${equippedName})` : ""}`);
	// A spell or trap (the row is the Phép/Bẫy row); its frame tone colours the strip.
	const type = card ? (frameType(card) ?? "spell") : "spell";

	return (
		<Flex
			role="listitem"
			aria-current={cursor ? "true" : undefined}
			data-spell-zone={index}
			data-filled={card ? true : undefined}
			position="relative"
			flexShrink={0}
			align="center"
			gap="1.5"
			w={`${SPELL_ZONE.w}px`}
			h={`${SPELL_ZONE.h}px`}
			px="2"
			rounded="md"
			{...(card
				? { bg: typeTone(type, "band"), borderWidth: "1.5px", borderColor: typeTone(type, "edge"), boxShadow: "0 2px 8px rgba(0, 0, 0, 0.45)" }
				: { borderWidth: "1px", borderStyle: "dashed", borderColor: "table.zoneLine", opacity: 0.55 })}
			{...(cursor && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
			{...(arriving && { animationName: "boardLand", animationDuration: `${EFFECT_MS}ms`, animationTimingFunction: "ease-out" })}
		>
			<VisuallyHidden>{parts.join(", ")}</VisuallyHidden>
			{card ? (
				<>
					<Box aria-hidden display="contents">
						<TypeEmblem card={card} type={type} size="hand" />
					</Box>
					<Text aria-hidden flex="1" minW="0" truncate fontSize="xs" fontWeight="700" color={typeTone(type, "edge")}>
						{card.name}
					</Text>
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
