import type { Phase } from "@/types";

/** The turn's phases in order, with the label shown for each (PhaseBar and the log share it). */
export const PHASES: { id: Phase; label: string }[] = [
	{ id: "draw", label: "Draw" },
	{ id: "main1", label: "Main 1" },
	{ id: "battle", label: "Battle" },
	{ id: "main2", label: "Main 2" },
	{ id: "end", label: "End" },
];

/** Log labels: the turn's phases plus the pre-game `setup` (not shown on the PhaseBar). */
export const PHASE_LABEL: Record<string, string> = { setup: "Chuẩn bị", ...Object.fromEntries(PHASES.map((p) => [p.id, p.label])) };
