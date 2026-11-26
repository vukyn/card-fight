import type { CursorPos } from "@/components/duel";
import { DRAW_STAGGER_MS } from "@/consts";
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
	/** The owner's HP rose by `amount` (an effect): a `+N` rises from their HP box. */
	| { kind: "heal"; at: HpAnchor; amount: number }
	| { kind: "destroy"; from: CursorPos; owner: EffectOwner; card: Card }
	/** `card` is set only for your own draw; the opponent's stays face down. */
	| { kind: "draw"; owner: EffectOwner; card?: Card }
	/**
	 * A card summoned from its owner's hand into the field slot `to`. `handIdx` / `handCount`
	 * (its place in your hand before the summon) are set only for your own summon.
	 */
	| { kind: "summon"; owner: EffectOwner; to: CursorPos; card: Card; handIdx?: number; handCount?: number; from?: "deck" | "grave" }
	/** The owner's deck was shuffled (match start, or a card taken from the deck by an effect). */
	| { kind: "shuffle"; owner: EffectOwner }
	/** Bất tử kept the unit in slot `at`: its shield flashes, or breaks when that was the last save (FieldZone, not EffectsLayer). */
	| { kind: "protect"; at: CursorPos }
	/** Thu hồi: a unit went back from the field slot `from` to its owner's hand; public, so face up. */
	| { kind: "return"; owner: EffectOwner; from: CursorPos; card: Card };

const FIELD_ROW: Record<EffectOwner, CursorPos["row"]> = { me: "myField", opponent: "oppField" };

/**
 * The effects of one applied step, from its entries and the view shown before it (a destroyed
 * card is gone from the view after it). Slots are fixed, so a slot read from `before` is where
 * the unit still stands; a summon lands in its event's `slot`. Display only: a card not found
 * draws nothing; a step without `before` animates nothing. Cards sharing an id take the first
 * slot not used yet.
 */
export function boardEffects(step: Step, you: PlayerId): BoardEffect[] {
	const before = step.before;
	if (!before) return [];
	const ownerOf = (player: PlayerId): EffectOwner => (player === you ? "me" : "opponent");
	const sideOf = (owner: EffectOwner): PlayerView["me"] => (owner === "me" ? before.me : before.opponent);
	const firstSlot = (field: (Unit | null)[], id: string | undefined, skip: ReadonlySet<number> = new Set()) => {
		const idx = field.findIndex((unit, index) => unit?.card.id === id && !skip.has(index));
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
			case "heal":
				// The event's player is the one healed.
				effects.push({ kind: "heal", at: owner === "me" ? "hp-me" : "hp-opp", amount: entry.amount ?? 0 });
				break;
			case "destroy": {
				const idx = firstSlot(sideOf(owner).field, entry.card?.id, destroyed[owner]);
				if (idx === undefined || !entry.card) break;
				destroyed[owner].add(idx);
				effects.push({ kind: "destroy", from: { row: FIELD_ROW[owner], idx }, owner, card: entry.card });
				break;
			}
			case "sacrifice": {
				// No `destroy` follows a sacrifice, so the card flies to the graveyard from here.
				const idx = entry.slot ?? firstSlot(sideOf(owner).field, entry.card?.id, destroyed[owner]);
				if (idx === undefined || !entry.card) break;
				destroyed[owner].add(idx);
				effects.push({ kind: "destroy", from: { row: FIELD_ROW[owner], idx }, owner, card: entry.card });
				break;
			}
			case "draw":
				effects.push({ kind: "draw", owner, card: owner === "me" ? entry.card : undefined });
				break;
			case "shuffle":
				effects.push({ kind: "shuffle", owner });
				break;
			case "protect":
				// Bất tử kept the unit: the slot's own shield plays it (the attack already shakes the target).
				if (entry.slot !== undefined) effects.push({ kind: "protect", at: { row: FIELD_ROW[owner], idx: entry.slot } });
				break;
			case "return":
				if (entry.slot !== undefined && entry.card) effects.push({ kind: "return", owner, from: { row: FIELD_ROW[owner], idx: entry.slot }, card: entry.card });
				break;
			case "summon": {
				const summonedCard = entry.card;
				// The event names the slot it filled; the views are never diffed for it.
				if (!summonedCard || entry.slot === undefined) break;
				const effect: BoardEffect = { kind: "summon", owner, to: { row: FIELD_ROW[owner], idx: entry.slot }, card: summonedCard };
				if (entry.from === "deck" || entry.from === "grave") {
					// An effect took it from the deck or graveyard: the hand did not change.
					effect.from = entry.from;
				} else if (owner === "me") {
					const hand = before.me.hand ?? [];
					const handIdx = leftHand(hand, step.view.me.hand ?? [], summonedCard.id);
					if (handIdx !== undefined) Object.assign(effect, { handIdx, handCount: hand.length });
				}
				effects.push(effect);
				break;
			}
		}
	}
	return effects;
}

/** Where the card left the hand: the first place the two hands differ, if it holds that card. */
function leftHand(before: Card[], after: Card[], id: string): number | undefined {
	const diverged = before.findIndex((handCard, index) => after[index]?.id !== handCard.id);
	if (diverged >= 0 && before[diverged].id === id) return diverged;
	const first = before.findIndex((handCard) => handCard.id === id);
	return first >= 0 ? first : undefined;
}

/**
 * When each card flying into `owner`'s hand in this step starts: the i-th draw, either seat, waits
 * i × DRAW_STAGGER_MS; a Thu hồi return (it appends too) leaves at once. Draws and returns never
 * share a step (draw phase vs battle), so the hand's last cards are these, in order.
 */
export function drawDelays(effects: BoardEffect[], owner: EffectOwner): number[] {
	const draws = effects.filter((effect) => effect.kind === "draw").flatMap((draw, index) => (draw.owner === owner ? [index * DRAW_STAGGER_MS] : []));
	const returns = effects.flatMap((effect) => (effect.kind === "return" && effect.owner === owner ? [0] : []));
	return [...draws, ...returns];
}

/**
 * The cards of your hand still in flight from the deck in this step: a draw appends, so your
 * draws are the last cards of the hand, in order. `delay` is when that card's flight starts
 * (the i-th draw of the step, either seat, waits i × DRAW_STAGGER_MS, as in `EffectsLayer`).
 * The hand keeps those cards hidden until their copy lands. Display only.
 */
export function handArrivals(effects: BoardEffect[], handLength: number): { idx: number; delay: number }[] {
	const delays = drawDelays(effects, "me");
	const first = handLength - delays.length;
	return delays.flatMap((delay, index) => (first + index >= 0 ? [{ idx: first + index, delay }] : []));
}
