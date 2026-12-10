import { Flex } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { SpellSlot, Unit } from "@/types";
import { equippedUnit } from "@/utils";
import { SpellZone } from "./SpellZone";

export interface SpellRowProps {
	/** The Phép/Bẫy zones as the server sends them: the index is the zone, `null` an empty one. */
	spells: (SpellSlot | null)[];
	/** Zone count comes from the data, never from the layout. */
	slots: number;
	owner: "me" | "opponent";
	/** The same side's monster slots, to name the monster an equip is attached to. */
	units: (Unit | null)[];
	/** The other side's monster slots, to name the monster an `equip_opp` equip is attached to (EFX-068). */
	otherUnits?: (Unit | null)[];
	cursorIdx?: number;
	/** Zones whose card was just cast and fades in. */
	arrivingIdxs?: number[];
}

/**
 * A side's Phép/Bẫy zones, gapped like the monster row so each zone lines up with a monster slot;
 * empty ones (`null`) are a faint outline in their own place.
 */
export function SpellRow({ spells, slots, owner, units, otherUnits = [], cursorIdx, arrivingIdxs = [] }: SpellRowProps) {
	const { t } = useTranslation();
	return (
		<Flex role="list" aria-label={t(owner === "me" ? "duel.board.spellsMine" : "duel.board.spellsOpponent")} data-owner={owner} gap="3" justify="center" align="center">
			{Array.from({ length: Math.max(slots, spells.length) }, (_, index) => {
				const slot = spells[index] ?? undefined;
				const equipped = slot ? equippedUnit(slot, { field: units }, { field: otherUnits })?.card.name : undefined;
				return <SpellZone key={index} index={index} slot={slot} equippedName={equipped} cursor={cursorIdx === index} arriving={arrivingIdxs.includes(index)} />;
			})}
		</Flex>
	);
}
