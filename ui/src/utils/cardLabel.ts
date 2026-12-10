import type { TFunction } from "i18next";
import { i18n } from "@/i18n";
import type { Card, Stance } from "@/types";
import { typeName } from "./spell";

/**
 * Accessible name of a card on the table, e.g. "Wolf, ATK 5 DEF 2, defense". A token says so
 * ("Baby Slime (token), …"), as its frame does for the eye. `atkBonus` (display only) reads as "ATK 7, plus 2 ATK"; `defBonus` likewise.
 * A spell or trap has no stats: it reads its type name, as its emblem does ("Lucky Rummage, Spell",
 * "Iron Sword, Equip Spell", "Thorn Net, Trap").
 */
export function cardLabel(card: Card, stance?: Stance, atkBonus = 0, defBonus = 0, t: TFunction = i18n.t.bind(i18n)): string {
	const type = typeName(card, t);
	if (type) return `${card.name}, ${type}`;
	const plus = (amount: number, stat: string) => t("spoken.plus", { amount, stat });
	const atk = atkBonus > 0 ? `${card.atk + atkBonus}, ${plus(atkBonus, "ATK")}` : atkBonus < 0 ? `${card.atk + atkBonus}, ${t("spoken.minus", { amount: -atkBonus, stat: "ATK" })}` : `${card.atk}`;
	const def = defBonus > 0 ? `${card.def + defBonus}, ${plus(defBonus, "DEF")}` : `${card.def}`;
	const base = `${card.name}${card.token ? " (token)" : ""}, ATK ${atk} DEF ${def}`;
	return stance ? `${base}, ${t(stance === "attack" ? "spoken.stanceAttack" : "spoken.stanceDefense")}` : base;
}
