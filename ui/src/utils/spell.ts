import type { Card } from "@/types";

/** Type line per spell kind, shown on a spell's face in place of ATK/DEF. */
const SPELL_KIND_LABEL: Record<NonNullable<Card["spell"]>, string> = {
	instant: "Dùng ngay",
};

/** True for a Lá Phép: it has no ATK/DEF to show. */
export function isSpell(card: Card): boolean {
	return card.type === "spell";
}

/** "PHÉP · <kind>" for a spell; undefined for a monster. */
export function spellTypeLine(card: Card): string | undefined {
	if (!isSpell(card)) return undefined;
	const kind = card.spell ? SPELL_KIND_LABEL[card.spell] : undefined;
	return kind ? `PHÉP · ${kind}` : "PHÉP";
}
