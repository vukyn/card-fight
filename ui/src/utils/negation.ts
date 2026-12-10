import type { TFunction } from "i18next";
import { i18n } from "@/i18n";
import type { Card } from "../types/game";

/** The slot's hidden text and the field detail's note for a negated unit (EFX-080). */
export const negatedNote = (t: TFunction = i18n.t.bind(i18n)): string => t("notes.negated");

/** The printed keywords a negated unit loses (EFX-080); equip grants live on the unit, not the card. */
const NEGATED_KEYS = ["taunt", "flying", "undying", "recall", "water_immune", "self_destruct", "attack_needs", "deflect"] as const satisfies readonly (keyof Card)[];

/**
 * A negated unit's card for the field detail (EFX-080): the printed keywords are off, so their chips
 * go; stats and effect text stay (the note says they do nothing). Equip-granted keywords are added
 * back by the caller from the unit's `*_granted` fields. Display only: the server decides every rule.
 */
export function negatedCard(card: Card): Card {
	const out: Card = { ...card };
	for (const key of NEGATED_KEYS) delete out[key];
	return out;
}
