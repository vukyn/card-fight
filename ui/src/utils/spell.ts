import type { Card, SideView } from "@/types";

export type SpellKind = NonNullable<Card["spell"]>;

/** A card type that gets its own frame; a monster keeps its printing's frame. */
export type FrameType = "spell" | "trap";

/**
 * Name of each spell kind. Never drawn on a face (the face shows the kind as its emblem's icon):
 * it feeds the accessible names, the detail panel, the log and the graveyard list.
 */
export const SPELL_KIND_LABEL: Record<SpellKind, string> = {
	instant: "Dùng ngay",
	equip: "Trang bị",
	environment: "Môi trường",
	continuous: "Liên tục",
};

/**
 * Name of the continuous spell that locks `locked`'s attacks (RUL-015, EFX-046): the first one on
 * `other`'s Phép/Bẫy row with `lock_opponent_attacks`. Undefined while `locked.attacks_locked` is not set
 * (the server decides; this only names the card).
 */
export function sideLockName(locked: SideView, other: SideView): string | undefined {
	if (!locked.attacks_locked) return undefined;
	const slot = other.spells.find((zone) => zone?.card.spell === "continuous" && zone.card.continuous?.lock_opponent_attacks);
	return slot?.card.name ?? "lá Liên tục của đối thủ";
}

/** True for a Lá Phép: it has no ATK/DEF to show. */
export function isSpell(card: Card): boolean {
	return card.type === "spell";
}

/** The card's own frame: `spell` or `trap`; undefined for a monster or token. */
export function frameType(card: Card): FrameType | undefined {
	return card.type === "spell" || card.type === "trap" ? card.type : undefined;
}

/**
 * Accessible type name: "Lá Bẫy", "Lá Phép", or "Lá Phép <kind>" for a non-default spell kind
 * (instant is the default and says nothing more); undefined for a monster.
 */
export function typeName(card: Card): string | undefined {
	const type = frameType(card);
	if (type === "trap") return "Lá Bẫy";
	if (type !== "spell") return undefined;
	return card.spell && card.spell !== "instant" ? `Lá Phép ${SPELL_KIND_LABEL[card.spell]}` : "Lá Phép";
}

/** "PHÉP · <kind>" / "BẪY" for text lists in place of ATK/DEF; undefined for a monster. Never on a face. */
export function cardTypeLine(card: Card): string | undefined {
	const type = frameType(card);
	if (type === "trap") return "BẪY";
	if (type !== "spell") return undefined;
	return card.spell ? `PHÉP · ${SPELL_KIND_LABEL[card.spell]}` : "PHÉP";
}
