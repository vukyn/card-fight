import type { Faction } from "@/types";

/** A faction's display label from the catalogue; the id itself when the catalogue is missing or lacks it. */
export function factionLabel(id: string, factions: Faction[] | undefined): string {
	return factions?.find((faction) => faction.id === id)?.label ?? id;
}
