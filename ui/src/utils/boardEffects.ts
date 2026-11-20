import type { CursorPos } from "@/components/duel";
import type { Card, PlayerId, PlayerView, Unit } from "@/types";
import type { Step } from "./replay";

export type EffectOwner = "me" | "opponent";

/** Your HP box (`hp-me`) or the opponent's (`hp-opp`). */
export type HpAnchor = "hp-opp" | "hp-me";

/**
 * One short animation over the table, read from a step the server sent. Presentation only:
 * the state change itself is already on screen.
 */
export type BoardEffect =
	| { kind: "arrow"; from: CursorPos; to: CursorPos | HpAnchor }
	/** `amount` 0 shakes the slot without a number: a monster takes no HP damage. */
	| { kind: "hit"; at: CursorPos | HpAnchor; amount: number }
	| { kind: "destroy"; from: CursorPos; owner: EffectOwner; card: Card }
	/** `card` is set only for your own draw; the opponent's stays face down. */
	| { kind: "draw"; owner: EffectOwner; card?: Card };

const FIELD_ROW: Record<EffectOwner, CursorPos["row"]> = { me: "myField", opponent: "oppField" };

/**
 * The effects of one applied step, from its entries and the view shown before it (a destroyed
 * card is gone from the view after it). Display only: a card not found draws nothing; a step
 * without `before` animates nothing. Cards sharing an id take the first slot not used yet.
 */
export function boardEffects(step: Step, you: PlayerId): BoardEffect[] {
	const before = step.before;
	if (!before) return [];
	const ownerOf = (player: PlayerId): EffectOwner => (player === you ? "me" : "opponent");
	const sideOf = (owner: EffectOwner): PlayerView["me"] => (owner === "me" ? before.me : before.opponent);
	const firstSlot = (field: Unit[], id: string | undefined, skip: ReadonlySet<number> = new Set()) => {
		const idx = field.findIndex((unit, index) => unit.card.id === id && !skip.has(index));
		return idx >= 0 ? idx : undefined;
	};
	const destroyed: Record<EffectOwner, Set<number>> = { me: new Set(), opponent: new Set() };
	const effects: BoardEffect[] = [];

	for (const entry of step.entries) {
		const owner = ownerOf(entry.player);
		const foe: EffectOwner = owner === "me" ? "opponent" : "me";
		switch (entry.type) {
			case "attack": {
				const fromIdx = firstSlot(sideOf(owner).field, entry.card?.id);
				if (fromIdx === undefined) break;
				const from: CursorPos = { row: FIELD_ROW[owner], idx: fromIdx };
				if (!entry.target) {
					effects.push({ kind: "arrow", from, to: foe === "me" ? "hp-me" : "hp-opp" });
					break;
				}
				const toIdx = firstSlot(sideOf(foe).field, entry.target.id);
				if (toIdx === undefined) break;
				const to: CursorPos = { row: FIELD_ROW[foe], idx: toIdx };
				effects.push({ kind: "arrow", from, to }, { kind: "hit", at: to, amount: 0 });
				break;
			}
			case "damage":
				// The event's player is the victim.
				effects.push({ kind: "hit", at: owner === "me" ? "hp-me" : "hp-opp", amount: entry.amount ?? 0 });
				break;
			case "destroy": {
				const idx = firstSlot(sideOf(owner).field, entry.card?.id, destroyed[owner]);
				if (idx === undefined || !entry.card) break;
				destroyed[owner].add(idx);
				effects.push({ kind: "destroy", from: { row: FIELD_ROW[owner], idx }, owner, card: entry.card });
				break;
			}
			case "draw":
				effects.push({ kind: "draw", owner, card: owner === "me" ? entry.card : undefined });
				break;
		}
	}
	return effects;
}
