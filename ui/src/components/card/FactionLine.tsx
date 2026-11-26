import { Text } from "@chakra-ui/react";
import type { Faction } from "@/types";
import { factionLabel, MERCENARY_LABEL } from "@/utils";

export interface FactionLineProps {
	/** Faction id of the card; absent for a mercenary (Đánh thuê). */
	faction?: string;
	/** Faction catalogue for the label and colour; without it the id shows, in no colour. */
	factions?: Faction[];
}

/** Text colour of a faction on the dark panel: its token, or the panel colour when the catalogue does not know it (or the card has none). */
function factionColor(id: string | undefined, factions: Faction[] | undefined): string {
	const color = id ? factions?.find((faction) => faction.id === id)?.color : undefined;
	return color ? `${color}.textOnDark` : "panel.fg";
}

/** The `Phe: <label>` line of a detail panel. Tokens have no faction line: the caller leaves it out. */
export function FactionLine({ faction, factions }: FactionLineProps) {
	return (
		<Text data-faction={faction ?? "none"} fontSize="sm" color="panel.fg">
			Phe:{" "}
			<Text as="span" fontWeight="700" color={factionColor(faction, factions)}>
				{faction ? factionLabel(faction, factions) : MERCENARY_LABEL}
			</Text>
		</Text>
	);
}
