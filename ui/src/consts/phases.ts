import type { TFunction } from "i18next";
import { i18n } from "@/i18n";
import type { Phase } from "@/types";

/** The turn's phases in order, with the label shown for each (PhaseBar and the log share it). */
export const PHASES: { id: Phase; label: string }[] = [
	{ id: "draw", label: "Draw" },
	{ id: "main1", label: "Main 1" },
	{ id: "battle", label: "Battle" },
	{ id: "main2", label: "Main 2" },
	{ id: "end", label: "End" },
];

/** A log label: `setup` (the pre-game phase, not on the PhaseBar) is translated, the other phases keep their English labels, an unknown id reads as itself. */
export function phaseLabel(id: string, t: TFunction = i18n.t.bind(i18n)): string {
	if (id === "setup") return t("duel.phase.setup");
	return PHASES.find((phase) => phase.id === id)?.label ?? id;
}
