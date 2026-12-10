import { Flex } from "@chakra-ui/react";
import { useTranslation } from "react-i18next";
import type { CardInfo, Faction, Keyword, SpellSlot, Unit } from "@/types";
import { cardArt, equipsOn } from "@/utils";
import { FieldZone } from "./FieldZone";

export interface FieldRowProps {
	/** Fixed slots as the server sends them: the index is the slot id, `null` an empty slot. */
	units: (Unit | null)[];
	/** Slot count comes from the data, never from the layout. */
	slots: number;
	owner: "me" | "opponent";
	catalog: Record<string, CardInfo>;
	cursorIdx?: number;
	targetIdxs?: number[];
	usedIdxs?: number[];
	/** Units that have a legal action; when given, every other unit is dimmed (as in the hand). */
	actionableIdxs?: number[];
	/** Slots whose unit was just summoned and fades in. */
	arrivingIdxs?: number[];
	/** Slots whose unit Bất tử just saved in this step: the shield flashes, or breaks on the last save. */
	protectingIdxs?: number[];
	/** Slots whose unit an equip just kept from an effect destroy in this step: the ward shield flashes (EFX-055). */
	wardingIdxs?: number[];
	/** Empty slots the summon being placed may land in; copied from `legal`, never inferred. */
	pickableIdxs?: number[];
	/** Own monsters a summon may sacrifice, and the ones already picked; copied from `legal`. */
	sacrifice?: { offered: number[]; chosen: number[] };
	/** The same side's Phép/Bẫy zones: each equip marks the unit it is attached to. */
	spells?: (SpellSlot | null)[];
	/** The other side's Phép/Bẫy zones: an equip cast on this side's unit from there (EFX-068, `equip_opp`) marks it too. */
	otherSpells?: (SpellSlot | null)[];
	/** Units the equip being cast may go on; copied from `legal`. */
	equipTargetIdxs?: number[];
	/** The served keyword catalogue (the shield note names Undying), localized by the page. */
	keywords?: Keyword[];
	/** The served faction catalogue (an equip lock names a faction), localized by the page. */
	factions?: Faction[];
	/** Name of the other side's continuous spell locking this side's attacks (RUL-015); every unit shows "Bị trói". */
	sideLock?: string;
}

/**
 * A side's monster slots: `slots` of them, or more if the data holds more units (a unit is
 * never dropped); empty ones (`null`) draw a dashed outline in their own place.
 */
export function FieldRow({ units, slots, owner, catalog, cursorIdx, targetIdxs = [], usedIdxs = [], actionableIdxs, arrivingIdxs = [], protectingIdxs = [], wardingIdxs = [], pickableIdxs = [], sacrifice, spells = [], otherSpells = [], equipTargetIdxs = [], keywords, factions, sideLock }: FieldRowProps) {
	const { t } = useTranslation();
	return (
		<Flex role="list" aria-label={t(owner === "me" ? "duel.board.fieldMine" : "duel.board.fieldOpponent")} data-owner={owner} gap="3" justify="center" align="center">
			{Array.from({ length: Math.max(slots, units.length) }, (_, index) => {
				const unit = units[index] ?? undefined;
				const equips = equipsOn(spells, otherSpells, index);
				return (
					<FieldZone
						key={index}
						index={index}
						unit={unit}
						art={unit ? cardArt(catalog, unit.card) : undefined}
						cursor={cursorIdx === index}
						target={targetIdxs.includes(index)}
						used={usedIdxs.includes(index)}
						dimmed={actionableIdxs !== undefined && !actionableIdxs.includes(index)}
						arriving={arrivingIdxs.includes(index)}
						protecting={protectingIdxs.includes(index)}
						warding={wardingIdxs.includes(index)}
						pickable={pickableIdxs.includes(index)}
						sacrifice={sacrifice?.chosen.includes(index) ? "chosen" : sacrifice?.offered.includes(index) ? "offered" : undefined}
						equips={equips}
						equipTarget={equipTargetIdxs.includes(index)}
						keywords={keywords}
							factions={factions}
							sideLock={sideLock}
						fieldOwner={owner}
					/>
				);
			})}
		</Flex>
	);
}
