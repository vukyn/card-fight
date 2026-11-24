"use client";

import { useEffect, useLayoutEffect, useRef, useState, type CSSProperties } from "react";
import { Box, Text } from "@chakra-ui/react";
import type { Card, CardInfo } from "@/types";
import { ReplayArrow } from "@/components/board";
import { CARD_BOX, CardBack, CardFace } from "@/components/card";
import { ARROW_MS, EFFECT_MS } from "@/consts";
import { useReducedMotion } from "@/hooks";
import { cardArt, type BoardEffect, type EffectOwner, type HpAnchor } from "@/utils";
import { ANCHOR } from "./anchors";
import type { CursorPos } from "./DuelTable";

export interface EffectsLayerProps {
	/** The effects of the step just applied; a new array (by reference) plays them once. */
	effects: BoardEffect[];
	/** Arrows only, no shaking or flying; defaults to the OS `prefers-reduced-motion`. */
	reducedMotion?: boolean;
	/** Where a destroyed, drawn or summoned card's copy gets its printing and art; without it, the normal face and no art. */
	catalog?: Record<string, CardInfo>;
}

/** An effect with the viewport boxes it moves between. */
type Placed =
	| { kind: "arrow"; from: DOMRect; to: DOMRect }
	| { kind: "hit"; at: string; rect: DOMRect; amount: number }
	| { kind: "destroy" | "draw" | "summon"; owner: EffectOwner; from: DOMRect; to: DOMRect; card?: Card };

const CARD = CARD_BOX.board;

function targetSelector(target: CursorPos | HpAnchor): string | undefined {
	if (target === "hp-me") return ANCHOR.hp("me");
	if (target === "hp-opp") return ANCHOR.hp("opponent");
	if (target.row === "myField" || target.row === "oppField") return ANCHOR.field(target.row, target.idx);
	return undefined;
}

/** `data-at` of a hit, so a test can tell which box took it. */
function targetName(target: CursorPos | HpAnchor): string {
	return typeof target === "string" ? target : `${target.row}-${target.idx}`;
}

/** Measures every effect against the table under `root`; an effect whose anchor is missing is dropped. */
function place(effects: BoardEffect[], root: Element): Placed[] {
	const rect = (selector: string | undefined) => (selector ? root.querySelector(selector)?.getBoundingClientRect() : undefined);
	const placed: Placed[] = [];
	for (const effect of effects) {
		switch (effect.kind) {
			case "arrow": {
				const from = rect(targetSelector(effect.from));
				const to = rect(targetSelector(effect.to));
				if (from && to) placed.push({ kind: "arrow", from, to });
				break;
			}
			case "hit": {
				const at = rect(targetSelector(effect.at));
				if (at) placed.push({ kind: "hit", at: targetName(effect.at), rect: at, amount: effect.amount });
				break;
			}
			case "destroy": {
				const from = rect(targetSelector(effect.from));
				const to = rect(ANCHOR.pile(effect.owner, "discard"));
				if (from && to) placed.push({ kind: "destroy", owner: effect.owner, from, to, card: effect.card });
				break;
			}
			case "draw": {
				const from = rect(ANCHOR.pile(effect.owner, "deck"));
				const cards = effect.card ? root.querySelectorAll(ANCHOR.handCard(effect.card.id)) : undefined;
				const to = cards?.[cards.length - 1]?.getBoundingClientRect() ?? rect(ANCHOR.hand(effect.owner));
				if (from && to) placed.push({ kind: "draw", owner: effect.owner, from, to, card: effect.card });
				break;
			}
			case "summon": {
				const hand = rect(ANCHOR.hand(effect.owner));
				const deck = rect(ANCHOR.pile(effect.owner, "deck"));
				const to = rect(targetSelector(effect.to));
				// A card an effect took from the deck leaves from the deck pile; your card from its
				// own place in the hand row; Claude's from its hand counter.
				const from =
					effect.from === "deck"
						? deck
						: hand && effect.handIdx !== undefined && effect.handCount
							? new DOMRect(hand.left + ((effect.handIdx + 0.5) * hand.width) / effect.handCount, hand.top, 0, hand.height)
							: hand;
				if (!from || !to) break;
				placed.push({ kind: "summon", owner: effect.owner, from, to, card: effect.card });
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
function Flight({ item, catalog }: { item: Extract<Placed, { kind: "destroy" | "draw" | "summon" }>; catalog?: Record<string, CardInfo> }) {
	const hiddenUntilLanding = item.kind === "summon" && item.owner === "opponent";
	const [landed, setLanded] = useState(!hiddenUntilLanding);
	useEffect(() => {
		if (!hiddenUntilLanding) return;
		const flip = setTimeout(() => setLanded(true), EFFECT_MS / 2);
		return () => clearTimeout(flip);
	}, [hiddenUntilLanding]);
	const from = centre(item.from);
	const to = centre(item.to);
	const shown = landed ? item.card : undefined;
	const art = shown ? cardArt(catalog ?? {}, shown) : undefined;
	const vector = { "--fly-x": `${to.x - from.x}px`, "--fly-y": `${to.y - from.y}px` } as CSSProperties;
	return (
		<Box
			data-effect={item.kind}
			data-owner={item.owner}
			position="fixed"
			left={`${from.x - CARD.w / 2}px`}
			top={`${from.y - CARD.h / 2}px`}
			style={vector}
			animationName={item.kind === "summon" ? "boardSummon" : "boardFly"}
			animationDuration={`${EFFECT_MS}ms`}
			animationTimingFunction="ease-in-out"
			animationFillMode="forwards"
			filter="drop-shadow(0 8px 16px rgba(0, 0, 0, 0.6))"
		>
			{shown && art ? <CardFace card={shown} image={art.image} style={art.style} rarity={art.info?.rarity} size="board" /> : <CardBack size="board" />}
		</Box>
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
export function EffectsLayer({ effects, reducedMotion, catalog }: EffectsLayerProps) {
	const layerRef = useRef<HTMLDivElement>(null);
	const { reducedMotion: prefersReduced } = useReducedMotion();
	const reduced = reducedMotion ?? prefersReduced;
	// `generation` keys the items, so a new step never reuses an old flight's state.
	const [placed, setPlaced] = useState<{ effects: BoardEffect[]; items: Placed[]; generation: number }>();
	// Each holds the effects array whose motion / arrow already ended.
	const [motionDone, setMotionDone] = useState<BoardEffect[]>();
	const [arrowDone, setArrowDone] = useState<BoardEffect[]>();

	useLayoutEffect(() => {
		const root = layerRef.current?.parentElement;
		if (!root || effects.length === 0) return;
		const frame = requestAnimationFrame(() => setPlaced((previous) => ({ effects, items: place(effects, root), generation: (previous?.generation ?? 0) + 1 })));
		return () => cancelAnimationFrame(frame);
	}, [effects]);

	useEffect(() => {
		if (effects.length === 0) return;
		const motion = setTimeout(() => setMotionDone(effects), EFFECT_MS);
		const arrow = setTimeout(() => setArrowDone(effects), ARROW_MS);
		return () => {
			clearTimeout(motion);
			clearTimeout(arrow);
		};
	}, [effects]);

	const items = placed?.effects === effects ? placed.items : [];
	const motionOn = !reduced && motionDone !== effects;
	const arrowOn = arrowDone !== effects;

	return (
		<Box ref={layerRef} aria-hidden data-effects-layer position="fixed" inset="0" pointerEvents="none" zIndex="overlay">
			{items.map((item, index) => {
				const key = `${placed?.generation}-${index}`;
				if (item.kind === "arrow") return arrowOn ? <ReplayArrow key={key} from={item.from} to={item.to} /> : null;
				if (!motionOn) return null;
				if (item.kind === "hit") return <Hit key={key} item={item} />;
				return <Flight key={key} item={item} catalog={catalog} />;
			})}
		</Box>
	);
}
