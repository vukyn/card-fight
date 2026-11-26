import { Text } from "@chakra-ui/react";
import type { Faction } from "@/types";
import { factionLabel } from "@/utils";

export interface FactionLineProps {
	/** Faction id of the card; absent for a card with no faction, which renders nothing. */
	faction?: string;
	/** Faction catalogue for the label and colour; without it the id shows, in no colour. */
	factions?: Faction[];
}

/** Text colour of a faction on the dark panel: its token, or the panel colour when the catalogue does not know it. */
function factionColor(id: string, factions: Faction[] | undefined): string {
	const color = factions?.find((faction) => faction.id === id)?.color;
	return color ? `${color}.textOnDark` : "panel.fg";
}

/** The `Phe: <label>` line of a detail panel. A card with no faction (and a token) has no line. */
export function FactionLine({ faction, factions }: FactionLineProps) {
	if (!faction) return null;
	return (
		<Text data-faction={faction} fontSize="sm" color="panel.fg">
			Phe:{" "}
			<Text as="span" fontWeight="700" color={factionColor(faction, factions)}>
				{factionLabel(faction, factions)}
			</Text>
		</Text>
	);
}
