import { Flex } from "@chakra-ui/react";
import type { CardInfo, Skin, Unit } from "@/types";
import { FieldZone } from "./FieldZone";

export interface FieldRowProps {
	/** Fixed slots as the server sends them: the index is the slot id, `null` an empty slot. */
	units: (Unit | null)[];
	/** Slot count comes from the data, never from the layout. */
	slots: number;
	owner: "me" | "opponent";
	skin: Skin;
	catalog: Record<string, CardInfo>;
	cursorIdx?: number;
	targetIdxs?: number[];
	usedIdxs?: number[];
	/** Units that have a legal action; when given, every other unit is dimmed (as in the hand). */
	actionableIdxs?: number[];
	/** Slots whose unit was just summoned and fades in. */
	arrivingIdxs?: number[];
	/** Empty slots the summon being placed may land in; copied from `legal`, never inferred. */
	pickableIdxs?: number[];
}

const ROW_LABEL: Record<FieldRowProps["owner"], string> = {
	me: "Field của bạn",
	opponent: "Field đối thủ",
};

/**
 * A side's monster slots: `slots` of them, or more if the data holds more units (a unit is
 * never dropped); empty ones (`null`) draw a dashed outline in their own place.
 */
export function FieldRow({ units, slots, owner, skin, catalog, cursorIdx, targetIdxs = [], usedIdxs = [], actionableIdxs, arrivingIdxs = [], pickableIdxs = [] }: FieldRowProps) {
	return (
		<Flex role="list" aria-label={ROW_LABEL[owner]} data-owner={owner} gap="3" justify="center" align="center">
			{Array.from({ length: Math.max(slots, units.length) }, (_, index) => {
				const unit = units[index] ?? undefined;
				return (
					<FieldZone
						key={index}
						index={index}
						unit={unit}
						skin={skin}
						image={unit ? catalog[unit.card.id]?.image : undefined}
						cursor={cursorIdx === index}
						target={targetIdxs.includes(index)}
						used={usedIdxs.includes(index)}
						dimmed={actionableIdxs !== undefined && !actionableIdxs.includes(index)}
						arriving={arrivingIdxs.includes(index)}
						pickable={pickableIdxs.includes(index)}
					/>
				);
			})}
		</Flex>
	);
}
