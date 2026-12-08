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
	/**
	 * `card` is set only for your own draw; the opponent's stays face down. A searched card (EFX-055) is a draw
	 * face up for both, and `handIdx` is where it was inserted in the hand, sent only to its owner (absent: the end).
	 */
	| { kind: "draw"; owner: EffectOwner; card?: Card; handIdx?: number; from?: "grave" }
	/**
	 * A card summoned from its owner's hand into the field slot `to`. `handIdx` / `handCount`
	 * (its place in your hand before the summon) are set only for your own summon.
	 */
	| { kind: "summon"; owner: EffectOwner; to: CursorPos; card: Card; handIdx?: number; handCount?: number; from?: "deck" | "grave" }
	/**
	 * A field spell cast from its owner's hand into the spell zone `to` (a Phép/Bẫy slot or the
	 * environment zone). `handIdx` / `handCount` as for a summon: only for your own cast.
	 */
	| { kind: "cast"; owner: EffectOwner; to: CursorPos; card: Card; handIdx?: number; handCount?: number }
	/**
	 * A card set face down from its owner's hand into the Phép/Bẫy zone `to`. `faceDown` flights show the back all
	 * the way and carry no card (the opponent's set); your own shows its face, with `handIdx` / `handCount` as for a cast.
	 */
	| { kind: "set"; owner: EffectOwner; to: CursorPos; faceDown: boolean; card?: Card; handIdx?: number; handCount?: number }
	/** A graveyard card an effect shuffled into its owner's deck (EFX-066): it flies from the graveyard pile to the deck pile, face up. */
	| { kind: "graveToDeck"; owner: EffectOwner; card: Card }
	/** The owner's deck was shuffled (match start, or a card taken from the deck by an effect). */
	| { kind: "shuffle"; owner: EffectOwner }
	/** Bất tử kept the unit in slot `at`: its shield flashes, or breaks when that was the last save (FieldZone, not EffectsLayer). */
	| { kind: "protect"; at: CursorPos }
	/** An equip (Arcane Ward) kept the unit from an effect destroy (EFX-055): its ward shield flashes. */
	| { kind: "ward"; at: CursorPos }
	/**
	 * Thu hồi: a unit went back from the field slot `from` to its owner's hand; public, so face up.
	 * `handIdx` is where it was inserted in the hand, sent only to the card's owner (absent: the end).
	 * `to: "deck"` (EFX-073): it went into its owner's deck instead, so it flies to the deck pile and is no hand arrival.
	 */
	| { kind: "return"; owner: EffectOwner; from: CursorPos; card: Card; handIdx?: number; to?: "deck" };

const FIELD_ROW: Record<EffectOwner, CursorPos["row"]> = { me: "myField", opponent: "oppField" };
const SPELL_ROW: Record<EffectOwner, CursorPos["row"]> = { me: "mySpells", opponent: "oppSpells" };
const ENV_ROW: Record<EffectOwner, CursorPos["row"]> = { me: "myEnv", opponent: "oppEnv" };

/** The cursor stop of an event's spell `zone` ("0".."2" or "env"); undefined for no or an unknown zone. */
export function zonePos(owner: EffectOwner, zone: string | undefined): CursorPos | undefined {
	if (zone === "env") return { row: ENV_ROW[owner], idx: 0 };
	if (!zone || !/^\d+$/.test(zone)) return undefined;
	return { row: SPELL_ROW[owner], idx: Number(zone) };
}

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
	const afterSide = (owner: EffectOwner): PlayerView["me"] => (owner === "me" ? step.view.me : step.view.opponent);
	const destroyed: Record<EffectOwner, Set<number>> = { me: new Set(), opponent: new Set() };
	const spent: Record<EffectOwner, Set<number>> = { me: new Set(), opponent: new Set() };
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
			case "retire": {
				// A continuous spell that retired on its own effect (EFX-069) flies from its zone like a zoned destroy.
				const zone = zonePos(owner, entry.zone);
				if (zone && entry.card) effects.push({ kind: "destroy", from: zone, owner, card: entry.card });
				break;
			}
			case "destroy": {
				// A spell leaving its zone flies from that zone; it never stood in a monster slot.
				const zone = zonePos(owner, entry.zone);
				if (zone) {
					// A negated environment never replaced the one still shown in the zone: a flight from that zone would
					// read as the old one leaving, so only its cast flight plays; the log says it was negated (WEB-027).
					const kept = afterSide(owner).env;
					if (entry.zone === "env" && entry.detail === "negated" && kept && kept.id !== entry.card?.id) break;
					if (entry.card) effects.push({ kind: "destroy", from: zone, owner, card: entry.card });
					break;
				}
				const idx = firstSlot(sideOf(owner).field, entry.card?.id, destroyed[owner]);
				if (idx === undefined || !entry.card) break;
				destroyed[owner].add(idx);
				// A foreign unit (RUL-021) leaves its controller's row for its owner's graveyard.
				effects.push({ kind: "destroy", from: { row: FIELD_ROW[owner], idx }, owner: entry.foreign ? foe : owner, card: entry.card });
				break;
			}
			case "sacrifice": {
				// No `destroy` follows a sacrifice, so the card flies to the graveyard from here.
				const idx = entry.slot ?? firstSlot(sideOf(owner).field, entry.card?.id, destroyed[owner]);
				if (idx === undefined || !entry.card) break;
				destroyed[owner].add(idx);
				effects.push({ kind: "destroy", from: { row: FIELD_ROW[owner], idx }, owner: entry.foreign ? foe : owner, card: entry.card });
				break;
			}
			case "draw":
				effects.push({ kind: "draw", owner, card: owner === "me" ? entry.card : undefined });
				break;
			case "search":
			case "create":
				// A created card (EFX-065) flies in like a searched one.
				// A searched card flies into the hand like a draw, face up for both: the event shows it (EFX-055).
				// It lands at a random place, like a Thu hồi return: `hand_idx`, sent only to its owner (EFX-021).
				effects.push({ kind: "draw", owner, card: entry.card, handIdx: entry.hand_idx });
				break;
			case "grave_to_hand":
				// A graveyard card taken into the hand (EFX-092) arrives like a searched one (public card, `hand_idx` for its owner only), but leaves the graveyard pile.
				effects.push({ kind: "draw", owner, card: entry.card, handIdx: entry.hand_idx, from: "grave" });
				break;
			case "grave_to_deck":
				if (entry.card) effects.push({ kind: "graveToDeck", owner, card: entry.card });
				break;
			case "shuffle":
				effects.push({ kind: "shuffle", owner });
				break;
			case "protect":
				// Bất tử kept the unit: the slot's own shield plays it (the attack already shakes the target).
				if (entry.slot !== undefined) effects.push({ kind: "protect", at: { row: FIELD_ROW[owner], idx: entry.slot } });
				break;
			case "ward":
				// An equip kept the unit from an effect destroy: the slot's ward shield plays it (EFX-055).
				if (entry.slot !== undefined) effects.push({ kind: "ward", at: { row: FIELD_ROW[owner], idx: entry.slot } });
				break;
			case "return":
				// A token Thu hồi vanishes (EFX-073): nothing flies.
				if (entry.detail === "token") break;
				if (entry.slot !== undefined && entry.card) {
					// A foreign unit (RUL-021): `player` is its owner, but it stood on the other row.
					const from = { row: FIELD_ROW[entry.foreign ? foe : owner], idx: entry.slot };
					effects.push(
						entry.detail === "deck"
							? { kind: "return", owner, from, card: entry.card, to: "deck" }
							: { kind: "return", owner, from, card: entry.card, handIdx: entry.hand_idx },
					);
				}
				break;
			case "cast": {
				// Only a field spell names a zone; an instant goes straight to the graveyard and flies nowhere.
				const to = zonePos(owner, entry.zone);
				if (!to || !entry.card) break;
				const effect: BoardEffect = { kind: "cast", owner, to, card: entry.card };
				if (owner === "me") {
					const hand = before.me.hand ?? [];
					const handIdx = leftHand(hand, step.view.me.hand ?? [], entry.card.id);
					if (handIdx !== undefined) Object.assign(effect, { handIdx, handCount: hand.length });
				}
				effects.push(effect);
				break;
			}
			case "set": {
				const to = zonePos(owner, entry.zone);
				if (!to) break;
				if (owner === "opponent") {
					effects.push({ kind: "set", owner, to, faceDown: true });
					break;
				}
				if (!entry.card) break;
				const effect: BoardEffect = { kind: "set", owner, to, card: entry.card, faceDown: false };
				const hand = before.me.hand ?? [];
				const handIdx = leftHand(hand, step.view.me.hand ?? [], entry.card.id);
				if (handIdx !== undefined) Object.assign(effect, { handIdx, handCount: hand.length });
				effects.push(effect);
				break;
			}
			case "trap": {
				// A fired trap is revealed and goes to its owner's graveyard; no `destroy` event follows.
				const from = zonePos(owner, entry.zone);
				if (!from || !entry.card) break;
				// A trap answering a chain (RUL-018 Ruling 7) stays face up in its zone until its link resolves; it
				// flies then, on that link's `effect` / `negate` (WEB-027).
				const after = afterSide(owner).spells[Number(entry.zone)];
				if (after && !after.face_down && after.card.id === entry.card.id) break;
				effects.push({ kind: "destroy", from, owner, card: entry.card });
				break;
			}
			case "effect":
			case "negate": {
				// The link of a trap that waited face up in its zone is done: the trap leaves it now (WEB-027).
				if (entry.card?.type !== "trap") break;
				const id = entry.card.id;
				const zone = sideOf(owner).spells.findIndex(
					(slot, idx) => slot && !slot.face_down && slot.card.id === id && afterSide(owner).spells[idx]?.card.id !== id && !spent[owner].has(idx),
				);
				if (zone < 0) break;
				spent[owner].add(zone);
				effects.push({ kind: "destroy", from: { row: SPELL_ROW[owner], idx: zone }, owner, card: entry.card });
				break;
			}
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

/** One card of your hand arriving in this step: its place in the hand once the step has landed, and when its flight starts. */
interface Arrival {
	effect: BoardEffect;
	idx: number;
	delay: number;
}

/**
 * The arrivals of `owner`'s hand in effect order. A draw takes the end of the hand; a Thu hồi
 * return or a searched card goes to its `handIdx` (the end when unknown) and pushes every earlier arrival at or
 * after that place one to the right. The hand starts as `handLength - arrivals` cards. The i-th
 * draw of the step, either seat, waits i × DRAW_STAGGER_MS; a return leaves at once.
 */
function arrivalsOf(effects: BoardEffect[], owner: EffectOwner, handLength: number): Arrival[] {
	const arrivals: Arrival[] = [];
	let draws = 0;
	for (const effect of effects) {
		if (effect.kind === "draw") {
			if (effect.owner === owner) arrivals.push({ effect, idx: -1, delay: draws * DRAW_STAGGER_MS });
			draws++;
		} else if (effect.kind === "return" && effect.to !== "deck" && effect.owner === owner) {
			arrivals.push({ effect, idx: -1, delay: 0 });
		}
	}
	// Any card leaving the hand in a step (a summon, a discard) comes before that step's arrivals
	// (a Xuống mộ draw can follow it), so the cards already there are the first `start` of the final hand.
	const start = handLength - arrivals.length;
	arrivals.forEach((arrival, order) => {
		const end = start + order;
		const placed = arrival.effect.kind === "return" || arrival.effect.kind === "draw" ? arrival.effect.handIdx : undefined;
		const at = placed !== undefined ? Math.min(Math.max(placed, 0), end) : end;
		for (let earlier = 0; earlier < order; earlier++) if (arrivals[earlier].idx >= at) arrivals[earlier].idx++;
		arrival.idx = at;
	});
	return arrivals;
}

/**
 * When each card flying into `owner`'s hand in this step starts: the i-th draw, either seat, waits
 * i × DRAW_STAGGER_MS; a Thu hồi return leaves at once. Draws and a return can share a step (an
 * attack: a kill draw, the defender's Bị phá / Xuống mộ draw, then the return), so a return is not
 * always the last card of the hand: see `handArrivals` for where each one lands.
 */
export function drawDelays(effects: BoardEffect[], owner: EffectOwner): number[] {
	return arrivalsOf(effects, owner, 0).map((arrival) => arrival.delay);
}

/**
 * The cards of your hand still in flight in this step, by their index in the hand once it has
 * landed (`arrivalsOf`). `delay` is when that card's flight starts. The hand keeps those cards
 * hidden until their copy lands. Display only.
 */
export function handArrivals(effects: BoardEffect[], handLength: number): { idx: number; delay: number }[] {
	return arrivalsOf(effects, "me", handLength).flatMap(({ idx, delay }) => (idx >= 0 ? [{ idx, delay }] : []));
}

/** The index in your hand each of your draw / return effects lands on (`handArrivals`' view, keyed by effect). */
export function arrivalIndexes(effects: BoardEffect[], handLength: number): Map<BoardEffect, number> {
	return new Map(arrivalsOf(effects, "me", handLength).flatMap(({ effect, idx }) => (idx >= 0 ? [[effect, idx] as const] : [])));
}
