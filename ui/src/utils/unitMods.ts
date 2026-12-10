import type { TFunction } from "i18next";
import { i18n } from "@/i18n";
import type { Unit } from "../types/game";

/**
 * The DEF a unit has on top of its card's DEF: the stored bonus plus the active timed DEF the server
 * computed for this view. Display only: the server decides every battle.
 */
export function unitDefBonus(unit: Pick<Unit, "def_bonus" | "def_aura">): number {
	return (unit.def_bonus ?? 0) + (unit.def_aura ?? 0);
}

/** How long a timed change lasts, from the event or view turn it is read in. */
export function modDuration(untilTurn: number, turn: number, t: TFunction = i18n.t.bind(i18n)): string {
	return t(untilTurn <= turn ? "notes.thisTurn" : "notes.untilOpponentTurnEnds");
}

/** One note per stat of each active timed change, e.g. "+2 ATK (lượt này)". */
export function modNotes(unit: Pick<Unit, "mods">, turn: number, t: TFunction = i18n.t.bind(i18n)): string[] {
	return (unit.mods ?? []).flatMap((mod) => {
		const duration = modDuration(mod.until_turn, turn, t);
		return [
			...(mod.atk ? [t("notes.modAtk", { amount: mod.atk, duration })] : []),
			...(mod.def ? [t("notes.modDef", { amount: mod.def, duration })] : []),
		];
	});
}
