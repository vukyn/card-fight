"use client";

import { useEffect, useLayoutEffect, useRef, useState, type CSSProperties } from "react";
import { Box, Text } from "@chakra-ui/react";
import type { Card, CardInfo } from "@/types";
import { ReplayArrow } from "@/components/board";
import { CARD_BOX, CardBack, CardFace } from "@/components/card";
import { ARROW_MS, DRAW_STAGGER_MS, EFFECT_MS, SHUFFLE_MS } from "@/consts";
import { useReducedMotion } from "@/hooks";
import { arrivalIndexes, cardArt, type BoardEffect, type EffectOwner, type HpAnchor } from "@/utils";
import { ANCHOR } from "./anchors";
import type { CursorPos } from "./DuelTable";

export interface EffectsLayerProps {
	/** The effects of the step just applied; a new array (by reference) plays them once. */
	effects: BoardEffect[];
	/** Arrows only, no shaking or flying; defaults to the OS `prefers-reduced-motion`. */
	reducedMotion?: boolean;
	/** Where a destroyed, drawn or summoned card's copy gets its printing and art; without it, the normal face and no art. */
	catalog?: Record<string, CardInfo>;
	/** Cards in your hand after the step (the value `handArrivals` gets): places each arriving card in the hand row. */
	handLength: number;
}

/** An effect with the viewport boxes it moves between. */
type Placed = (
	| { kind: "arrow"; from: DOMRect; to: DOMRect }
	| { kind: "hit"; at: string; rect: DOMRect; amount: number }
	| { kind: "heal"; at: string; rect: DOMRect; amount: number }
	| {
			kind: "destroy" | "draw" | "summon" | "return" | "cast" | "set";
			owner: EffectOwner;
			from: DOMRect;
			to: DOMRect;
			card?: Card;
			/** A set card that stays face down all the way (the opponent's): its back flies, never its face. */
			faceDown?: boolean;
			/** A spell zone it lands in (a cast) or leaves (a spell destroyed): under reduced motion that zone fades instead. */
			zone?: DOMRect;
	  }
	| { kind: "shuffle"; owner: EffectOwner; rect: DOMRect }
) & {
	/** When the item starts, in ms after the step: the i-th draw waits i × DRAW_STAGGER_MS, a shuffle waits for the flights before it. */
	delay: number;
};

/** How long an item moves once it starts. */
const lengthOf = (item: Placed) => (item.kind === "shuffle" ? SHUFFLE_MS : EFFECT_MS);

const CARD = CARD_BOX.board;

function targetSelector(target: CursorPos | HpAnchor): string | undefined {
	if (target === "hp-me") return ANCHOR.hp("me");
	if (target === "hp-opp") return ANCHOR.hp("opponent");
	if (target.row === "myField" || target.row === "oppField") return ANCHOR.field(target.row, target.idx);
	if (target.row === "mySpells" || target.row === "oppSpells" || target.row === "myEnv" || target.row === "oppEnv") return ANCHOR.spell(target.row, target.idx);
	return undefined;
}

/** `data-at` of a hit, so a test can tell which box took it. */
function targetName(target: CursorPos | HpAnchor): string {
	return typeof target === "string" ? target : `${target.row}-${target.idx}`;
}

/**
 * Measures every effect against the table under `root`; an effect whose anchor is missing is
 * dropped. Draws are staggered (`DRAW_STAGGER_MS` apart) so a deal leaves the decks card by
 * card; a shuffle starts once every flight placed before it has landed.
 */
function place(effects: BoardEffect[], root: Element, handLength: number): Placed[] {
	const rect = (selector: string | undefined) => (selector ? root.querySelector(selector)?.getBoundingClientRect() : undefined);
	const placed: Placed[] = [];
	let draws = 0;
	// Your arrivals aim at their own index in the hand row, not at the newest copy of their id.
	const arrivalIdx = arrivalIndexes(effects, handLength);
	const handTarget = (effect: BoardEffect) => {
		const idx = arrivalIdx.get(effect);
		return idx === undefined ? undefined : rect(ANCHOR.handAt(idx));
	};
	const flightsEnd = () => placed.reduce((end, item) => (item.kind === "arrow" || item.kind === "shuffle" ? end : Math.max(end, item.delay + EFFECT_MS)), 0);
	for (const effect of effects) {
		switch (effect.kind) {
			case "arrow": {
				const from = rect(targetSelector(effect.from));
				const to = rect(targetSelector(effect.to));
				if (from && to) placed.push({ kind: "arrow", from, to, delay: 0 });
				break;
			}
			case "hit": {
				const at = rect(targetSelector(effect.at));
				if (at) placed.push({ kind: "hit", at: targetName(effect.at), rect: at, amount: effect.amount, delay: 0 });
				break;
			}
			case "heal": {
				const at = rect(targetSelector(effect.at));
				if (at) placed.push({ kind: "heal", at: targetName(effect.at), rect: at, amount: effect.amount, delay: 0 });
				break;
			}
			case "destroy": {
				const from = rect(targetSelector(effect.from));
				const to = rect(ANCHOR.pile(effect.owner, "discard"));
				const spell = effect.from.row !== "myField" && effect.from.row !== "oppField";
				if (from && to) placed.push({ kind: "destroy", owner: effect.owner, from, to, card: effect.card, delay: 0, ...(spell && { zone: from }) });
				break;
			}
			case "draw": {
				const from = rect(ANCHOR.pile(effect.owner, effect.from === "grave" ? "discard" : "deck"));
				const to = (effect.card ? handTarget(effect) : undefined) ?? rect(ANCHOR.hand(effect.owner));
				if (from && to) placed.push({ kind: "draw", owner: effect.owner, from, to, card: effect.card, delay: draws++ * DRAW_STAGGER_MS });
				break;
			}
			case "return": {
				// Thu hồi: from the slot it left to its owner's hand (its index in your hand, or Claude's counter), or to the deck pile.
				const from = rect(targetSelector(effect.from));
				const to =
					effect.to === "deck"
						? rect(ANCHOR.pile(effect.owner, "deck"))
						: ((effect.owner === "me" ? handTarget(effect) : undefined) ?? rect(ANCHOR.hand(effect.owner)));
				if (from && to) placed.push({ kind: "return", owner: effect.owner, from, to, card: effect.card, delay: 0 });
				break;
			}
			case "graveToDeck": {
				// A graveyard card shuffled into the deck (EFX-066): the Thu hồi flight, from one pile to the other.
				const from = rect(ANCHOR.pile(effect.owner, "discard"));
				const to = rect(ANCHOR.pile(effect.owner, "deck"));
				if (from && to) placed.push({ kind: "return", owner: effect.owner, from, to, card: effect.card, delay: 0 });
				break;
			}
			case "shuffle": {
				const deck = rect(ANCHOR.pile(effect.owner, "deck"));
				if (deck) placed.push({ kind: "shuffle", owner: effect.owner, rect: deck, delay: flightsEnd() });
				break;
			}
			case "cast":
			case "set": {
				// A field spell or a set card: from its place in your hand row (Claude's hand counter) to its zone.
				const hand = rect(ANCHOR.hand(effect.owner));
				const to = rect(targetSelector(effect.to));
				const from = hand && effect.handIdx !== undefined && effect.handCount ? new DOMRect(hand.left + ((effect.handIdx + 0.5) * hand.width) / effect.handCount, hand.top, 0, hand.height) : hand;
				if (!from || !to) break;
				if (effect.kind === "set") placed.push({ kind: "set", owner: effect.owner, from, to, card: effect.card, faceDown: effect.faceDown, zone: to, delay: 0 });
				else placed.push({ kind: "cast", owner: effect.owner, from, to, card: effect.card, zone: to, delay: 0 });
				break;
			}
			case "summon": {
				const hand = rect(ANCHOR.hand(effect.owner));
				const pile = effect.from ? rect(ANCHOR.pile(effect.owner, effect.from === "grave" ? "discard" : "deck")) : undefined;
				const to = rect(targetSelector(effect.to));
				// A card an effect took from the deck or graveyard leaves from that pile; your card from its
				// own place in the hand row; Claude's from its hand counter.
				const from =
					effect.from
						? pile
						: hand && effect.handIdx !== undefined && effect.handCount
							? new DOMRect(hand.left + ((effect.handIdx + 0.5) * hand.width) / effect.handCount, hand.top, 0, hand.height)
							: hand;
				if (!from || !to) break;
				placed.push({ kind: "summon", owner: effect.owner, from, to, card: effect.card, delay: 0 });
				break;
			}
		}
	}
	return placed;
}

const centre = (box: DOMRect) => ({ x: box.left + box.width / 2, y: box.top + box.height / 2 });

/**
 * A card copy flying from one box's centre to another's, fading at the end. Claude's summon
 * flies face down and turns face up only for the second half, as it lands: the card is public
 * once it is on the field, never before.
 */
function Flight({ item, catalog }: { item: Extract<Placed, { kind: "destroy" | "draw" | "summon" | "return" | "cast" | "set" }>; catalog?: Record<string, CardInfo> }) {
	// A card from Claude's hand is hidden until it lands on the table (a summon or a field spell's cast);
	// a face-down set never turns (it carries no card).
	const hiddenUntilLanding = (item.kind === "summon" || item.kind === "cast") && item.owner === "opponent";
	const [landed, setLanded] = useState(!hiddenUntilLanding);
	useEffect(() => {
		if (!hiddenUntilLanding) return;
		const flip = setTimeout(() => setLanded(true), EFFECT_MS / 2);
		return () => clearTimeout(flip);
	}, [hiddenUntilLanding]);
	const from = centre(item.from);
	const to = centre(item.to);
	const shown = landed && !item.faceDown ? item.card : undefined;
	const art = shown ? cardArt(catalog ?? {}, shown) : undefined;
	const vector = { "--fly-x": `${to.x - from.x}px`, "--fly-y": `${to.y - from.y}px` } as CSSProperties;
	return (
		<Box
			data-effect={item.kind}
			data-owner={item.owner}
			data-face-down={item.faceDown ? true : undefined}
			position="fixed"
			left={`${from.x - CARD.w / 2}px`}
			top={`${from.y - CARD.h / 2}px`}
			style={vector}
			animationName={item.kind === "summon" || item.kind === "cast" || item.kind === "set" ? "boardSummon" : "boardFly"}
			animationDuration={`${EFFECT_MS}ms`}
			animationDelay={`${item.delay}ms`}
			animationTimingFunction="ease-in-out"
			animationFillMode="both"
			filter="drop-shadow(0 8px 16px rgba(0, 0, 0, 0.6))"
		>
			{shown && art ? <CardFace card={shown} image={art.image} eager focusY={art.focusY} style={art.style} rarity={art.info?.rarity} size="board" /> : <CardBack size="board" />}
		</Box>
	);
}

/**
 * A deck shuffle over the owner's deck pile: two card-back halves slide apart and back, twice.
 * Under reduced motion only a highlight fades in over the pile.
 */
function Shuffle({ item, reduced }: { item: Extract<Placed, { kind: "shuffle" }>; reduced: boolean }) {
	const { rect } = item;
	const box = { position: "fixed" as const, left: `${rect.left}px`, top: `${rect.top}px`, w: `${rect.width}px`, h: `${rect.height}px` };
	if (reduced) {
		return (
			<Box
				data-effect="shuffle"
				data-owner={item.owner}
				{...box}
				rounded="lg"
				borderWidth="2px"
				borderColor="cursor.ring"
				animationName="fadeIn"
				animationDuration={`${SHUFFLE_MS}ms`}
				animationDelay={`${item.delay}ms`}
				animationFillMode="both"
			/>
		);
	}
	return (
		<Box data-effect="shuffle" data-owner={item.owner} {...box} display="grid" placeItems="center">
			{[1, -1].map((side) => (
				<Box
					key={side}
					data-shuffle-half
					gridArea="1 / 1"
					style={{ "--side": side } as CSSProperties}
					animationName="deckShuffle"
					animationDuration={`${SHUFFLE_MS / 2}ms`}
					animationIterationCount="2"
					animationDelay={`${item.delay}ms`}
					animationTimingFunction="ease-in-out"
					animationFillMode="both"
					filter="drop-shadow(0 6px 12px rgba(0, 0, 0, 0.5))"
				>
					<CardBack size="board" />
				</Box>
			))}
		</Box>
	);
}

/**
 * A spell zone under reduced motion, instead of a flight: a highlight over the zone fades in as a
 * cast card arrives there, or fades out as a destroyed one leaves it.
 */
function ZoneFade({ item }: { item: { kind: "destroy" | "cast" | "set"; owner: EffectOwner; zone: DOMRect } }) {
	const { zone } = item;
	const arriving = item.kind !== "destroy";
	return (
		<Box
			data-effect="zone-fade"
			data-fade={arriving ? "in" : "out"}
			data-owner={item.owner}
			position="fixed"
			left={`${zone.left}px`}
			top={`${zone.top}px`}
			w={`${zone.width}px`}
			h={`${zone.height}px`}
			rounded="md"
			borderWidth="2px"
			borderColor="card.spellRim"
			boxShadow="0 0 14px {colors.card.spellRim}"
			animationName={arriving ? "fadeIn" : "fadeOut"}
			animationDuration={`${EFFECT_MS}ms`}
			animationTimingFunction="ease-out"
			animationFillMode="both"
		/>
	);
}

/** The HP gained, "+N" rising from the HP box; under reduced motion it only fades in place. */
function Heal({ item, reduced }: { item: Extract<Placed, { kind: "heal" }>; reduced: boolean }) {
	const { rect } = item;
	return (
		<Text
			data-effect="heal-amount"
			data-at={item.at}
			position="fixed"
			left={`${rect.left + rect.width / 2}px`}
			top={`${rect.top - 8}px`}
			transform="translate(-50%, 0)"
			fontSize="2xl"
			fontWeight="800"
			color="stat.heal"
			textShadow="0 2px 6px rgba(0, 0, 0, 0.8)"
			animationName={reduced ? "fadeIn" : "boardRise"}
			animationDuration={`${EFFECT_MS}ms`}
			animationTimingFunction="ease-out"
			animationFillMode={reduced ? "both" : "forwards"}
		>
			+{item.amount}
		</Text>
	);
}

/** A shaking red flash over the box that took the hit, and the damage rising from it. */
function Hit({ item }: { item: Extract<Placed, { kind: "hit" }> }) {
	const { rect } = item;
	return (
		<>
			<Box
				data-effect="hit"
				data-at={item.at}
				position="fixed"
				left={`${rect.left}px`}
				top={`${rect.top}px`}
				w={`${rect.width}px`}
				h={`${rect.height}px`}
				rounded="lg"
				borderWidth="3px"
				borderColor="stat.atk"
				bg="rgba(255, 122, 122, 0.25)"
				boxShadow="0 0 18px {colors.stat.atk}"
				animationName="boardShake"
				animationDuration={`${EFFECT_MS}ms`}
				animationTimingFunction="ease-out"
			/>
			{item.amount > 0 && (
				<Text
					data-effect="hit-amount"
					position="fixed"
					left={`${rect.left + rect.width / 2}px`}
					top={`${rect.top - 8}px`}
					fontSize="2xl"
					fontWeight="800"
					color="stat.atk"
					textShadow="0 2px 6px rgba(0, 0, 0, 0.8)"
					animationName="boardRise"
					animationDuration={`${EFFECT_MS}ms`}
					animationTimingFunction="ease-out"
					animationFillMode="forwards"
				>
					-{item.amount}
				</Text>
			)}
		</>
	);
}

/**
 * Presentational overlay for one applied step: hits shake, destroyed cards fly to their owner's
 * graveyard, drawn cards fly from the deck to the hand, a summoned card flies from the hand to
 * its slot, an attack draws its arrow. It measures the table it sits in, never takes pointer or
 * focus, and never holds the keyboard back: the board under it is already in its new state. Motion lasts `EFFECT_MS`, an arrow `ARROW_MS`.
 */
export function EffectsLayer({ effects, reducedMotion, catalog, handLength }: EffectsLayerProps) {
	const layerRef = useRef<HTMLDivElement>(null);
	const { reducedMotion: prefersReduced } = useReducedMotion();
	const reduced = reducedMotion ?? prefersReduced;
	// `generation` keys the items, so a new step never reuses an old flight's state.
	const [placed, setPlaced] = useState<{ effects: BoardEffect[]; items: Placed[]; generation: number }>();
	// Each holds the effects array whose motion / arrow already ended.
	const [motionDone, setMotionDone] = useState<BoardEffect[]>();
	const [arrowDone, setArrowDone] = useState<BoardEffect[]>();
	// Read when a new step is placed; a hand length changing alone must not replay the step.
	const handLengthRef = useRef(handLength);
	useLayoutEffect(() => {
		handLengthRef.current = handLength;
	}, [handLength]);

	useLayoutEffect(() => {
		const root = layerRef.current?.parentElement;
		if (!root || effects.length === 0) return;
		const frame = requestAnimationFrame(() => setPlaced((previous) => ({ effects, items: place(effects, root, handLengthRef.current), generation: (previous?.generation ?? 0) + 1 })));
		return () => cancelAnimationFrame(frame);
	}, [effects]);

	useEffect(() => {
		if (effects.length === 0) return;
		const arrow = setTimeout(() => setArrowDone(effects), ARROW_MS);
		return () => clearTimeout(arrow);
	}, [effects]);

	// Motion ends once the last item (a staggered draw or a delayed shuffle) has finished.
	useEffect(() => {
		if (effects.length === 0 || placed?.effects !== effects) return;
		const end = placed.items.reduce((last, item) => (item.kind === "arrow" ? last : Math.max(last, item.delay + lengthOf(item))), EFFECT_MS);
		const motion = setTimeout(() => setMotionDone(effects), end);
		return () => clearTimeout(motion);
	}, [effects, placed]);

	const items = placed?.effects === effects ? placed.items : [];
	const moving = motionDone !== effects;
	const motionOn = !reduced && moving;
	const arrowOn = arrowDone !== effects;

	return (
		<Box ref={layerRef} aria-hidden data-effects-layer position="fixed" inset="0" pointerEvents="none" zIndex="overlay">
			{items.map((item, index) => {
				const key = `${placed?.generation}-${index}`;
				if (item.kind === "arrow") return arrowOn ? <ReplayArrow key={key} from={item.from} to={item.to} /> : null;
				// A shuffle still shows under reduced motion, as a highlight fading in.
				if (item.kind === "shuffle") return moving ? <Shuffle key={key} item={item} reduced={reduced} /> : null;
				// The heal number shows under reduced motion too, fading in.
				if (item.kind === "heal") return moving ? <Heal key={key} item={item} reduced={reduced} /> : null;
				// A spell zone fades under reduced motion instead of flying.
				if ((item.kind === "cast" || item.kind === "set" || item.kind === "destroy") && item.zone && reduced) return moving ? <ZoneFade key={key} item={{ kind: item.kind, owner: item.owner, zone: item.zone }} /> : null;
				if (!motionOn) return null;
				if (item.kind === "hit") return <Hit key={key} item={item} />;
				return <Flight key={key} item={item} catalog={catalog} />;
			})}
		</Box>
	);
}
