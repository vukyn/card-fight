import type { Card, Stance } from "@/types";
import { typeName } from "./spell";

const STANCE_LABEL: Record<Stance, string> = {
	attack: "tấn công",
	defense: "phòng thủ",
};

/**
 * Accessible name of a card on the table, e.g. "Wolf, ATK 5 DEF 2, phòng thủ". A token says so
 * ("Baby Slime (token), …"), as its frame does for the eye. `atkBonus` (display only) reads as "ATK 7, cộng 2 ATK".
 * A spell or trap has no stats: it reads its type name, as its emblem does ("Lucky Rummage, Lá Phép",
 * "Iron Sword, Lá Phép Trang bị", "Lưới gai, Lá Bẫy").
 */
export function cardLabel(card: Card, stance?: Stance, atkBonus = 0): string {
	const type = typeName(card);
	if (type) return `${card.name}, ${type}`;
	const atk = atkBonus > 0 ? `${card.atk + atkBonus}, cộng ${atkBonus} ATK` : `${card.atk}`;
	const base = `${card.name}${card.token ? " (token)" : ""}, ATK ${atk} DEF ${card.def}`;
	return stance ? `${base}, ${STANCE_LABEL[stance]}` : base;
}
