import type { Faction } from "@/types";

/** Label of a card with no faction: the only faction copy the UI owns (the server sends no label for it). */
export const MERCENARY_LABEL = "Đánh thuê";

/** A faction's display label from the catalogue; the id itself when the catalogue is missing or lacks it. */
export function factionLabel(id: string, factions: Faction[] | undefined): string {
	return factions?.find((faction) => faction.id === id)?.label ?? id;
}
