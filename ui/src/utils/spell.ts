import { i18n } from "@/i18n";
import type { Card, SideView, SpellSlot } from "@/types";

export type SpellKind = NonNullable<Card["spell"]>;

/** A card type that gets its own frame; a monster keeps its printing's frame. */
export type FrameType = "spell" | "trap";

/**
 * Name of each spell kind. Never drawn on a face (the face shows the kind as its emblem's icon):
 * it feeds the accessible names, the detail panel, the log and the graveyard list.
 */
export const spellKindLabel = (kind: SpellKind): string => i18n.t(`cards.spellKind.${kind}`);

/**
 * Name of the continuous spell that locks `locked`'s attacks (RUL-015, EFX-046): the first one on
 * `other`'s Phép/Bẫy row with `lock_opponent_attacks`, else an environment with `lock: "larger_side"` (EFX-083) on either side. Undefined while `locked.attacks_locked` is not set
 * (the server decides; this only names the card). With no such card found (a server bug), a name that
 * reads right on either side: the locking card is the opponent's on your side and yours on Claude's.
 */
export function sideLockName(locked: SideView, other: SideView): string | undefined {
	if (!locked.attacks_locked) return undefined;
	const slot = other.spells.find((zone) => zone?.card.spell === "continuous" && zone.card.continuous?.lock_opponent_attacks);
	if (slot) return slot.card.name;
	// EFX-083: an environment with lock "larger_side" may sit on either side's zone.
	const environment = [other.env, locked.env].find((card) => card?.environment?.lock === "larger_side");
	return environment?.name ?? "lá Liên tục";
}

/**
 * Cell note for a unit on a locked side, or undefined while it is not locked. A lock environment
 * (`lock: "larger_side"`, EFX-083) follows the monster count, so its note says that and reads the
 * same on either side; any other lock is the fixed one of a continuous spell.
 */
export function sideLockNote(locked: SideView, other: SideView): string | undefined {
	const name = sideLockName(locked, other);
	if (!name) return undefined;
	const countLock = [other.env, locked.env].some((card) => card?.name === name && card.environment?.lock === "larger_side");
	return countLock ? `Không được tấn công: bên này nhiều quái hơn (${name})` : `Bị trói: không tấn công được khi ${name} còn trên sân`;
}

/**
 * The detail panel's note for a continuous spell's zone: "Liên tục · còn N lượt", the same
 * countdown the strip's pill shows (WEB-020); just "Liên tục" without `turns_left`. Undefined for
 * any other card.
 */
export function continuousNote(slot: SpellSlot): string | undefined {
	if (slot.card.spell !== "continuous") return undefined;
	const left = slot.turns_left ?? 0;
	return left > 0 ? `${spellKindLabel("continuous")} · còn ${left} lượt` : spellKindLabel("continuous");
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
	if (type === "trap") return i18n.t("cards.typeName.trap");
	if (type !== "spell") return undefined;
	return card.spell && card.spell !== "instant" ? i18n.t("cards.typeName.spellKind", { kind: spellKindLabel(card.spell) }) : i18n.t("cards.typeName.spell");
}

/** "PHÉP · <kind>" / "BẪY" for text lists in place of ATK/DEF; undefined for a monster. Never on a face. */
export function cardTypeLine(card: Card): string | undefined {
	const type = frameType(card);
	if (type === "trap") return i18n.t("cards.typeLine.trap");
	if (type !== "spell") return undefined;
	return card.spell ? i18n.t("cards.typeLine.spellKind", { kind: spellKindLabel(card.spell) }) : i18n.t("cards.typeLine.spell");
}
