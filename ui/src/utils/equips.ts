import type { Presence, SideView, SpellSlot, Unit } from "@/types";

/** One equip attached to a unit: the zone holding it, on which side, and its name. */
export interface AttachedEquip {
	zone: number;
	/** True when the equip sits in the other side's zone (EFX-068, `equip_opp`). */
	opp: boolean;
	name: string;
}

/**
 * The equips attached to `side`'s unit in `idx`, as the engine reads them: `side`'s own equips, then
 * the ones `other` cast on it (`equip_opp`, EFX-068), each in zone order. Display only.
 */
export function equipsOn(spells: (SpellSlot | null)[], otherSpells: (SpellSlot | null)[], idx: number): AttachedEquip[] {
	const own = spells.flatMap((zone, z) => (zone && !zone.equip_opp && zone.equip_to === idx ? [{ zone: z, opp: false, name: zone.card.name }] : []));
	const opp = otherSpells.flatMap((zone, z) => (zone && zone.equip_opp && zone.equip_to === idx ? [{ zone: z, opp: true, name: zone.card.name }] : []));
	return [...own, ...opp];
}

/** The unit an equip in one of `side`'s zones is attached to: on `side`'s field, or `other`'s with `equip_opp`. */
export function equippedUnit(zone: SpellSlot, side: Pick<SideView, "field">, other: Pick<SideView, "field">): Unit | undefined {
	if (zone.equip_to < 0) return undefined;
	return (zone.equip_opp ? other.field : side.field)[zone.equip_to] ?? undefined;
}

/** How a Hiện diện-shaped match reads in a sentence: the name, `tên có "X"` or `Phe <id>`. */
function presenceText(p: Presence): string {
	if (p.name) return p.name;
	if (p.contains) return `quái tên có "${p.contains}"`;
	return `quái Phe ${p.faction ?? ""}`;
}

/**
 * The note for a unit whose attacks are locked: an equip lock (EFX-068) names what holds it, any
 * other lock is Binding Roots' turn lock. Undefined when the unit is not locked.
 */
export function attackLockNote(unit: Pick<Unit, "attack_locked" | "attack_lock_while">): string | undefined {
	if (unit.attack_lock_while) return `Bị trói: không tấn công được khi chủ lá trang bị còn ${presenceText(unit.attack_lock_while)} trên sân`;
	if (unit.attack_locked) return "Bị trói: không tấn công được cho đến khi lượt của chủ nó kết thúc";
	return undefined;
}
