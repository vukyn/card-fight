"use client";

import { useEffect, useRef, useState, type CSSProperties, type KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, HStack, Stack, Text } from "@chakra-ui/react";
import { useReducedMotion } from "@/hooks";
import type { Opening } from "@/utils";

/** How long the coin spins before it lands (reduced motion: how long it fades in). */
export const COIN_FLIP_MS = 1400;
const COIN_FADE_MS = 400;
/** How long Claude's choice stays on screen before the overlay closes. */
export const COIN_CHOSE_MS = 1300;

export interface CoinTossProps {
	opening: Opening;
	/** True while the phase is `setup` and you hold the `order:*` legal actions. */
	canChoose: boolean;
	/** The page loaded mid-setup: no flip, open at the result and the choice. */
	skipFlip: boolean;
	/** Fade instead of flip; defaults to the OS `prefers-reduced-motion`. */
	reducedMotion?: boolean;
	/** Called once with your choice; the caller sends its `order:<order>` legal action. */
	onChoose: (order: "first" | "second") => void;
	/** Called once the overlay is finished: at once after your choice, or after Claude's choice has shown. */
	onDone: () => void;
}

const NEXT: Record<string, number> = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 };



/**
 * The match opening over the table: a coin flips and lands on the toss winner's face (read from
 * the log, never computed), then the winner chooses to go first or second. When you won, two
 * buttons take the keyboard (arrows move, Enter picks once; Esc and a click outside do nothing);
 * when Claude won, it waits for Claude's `order` and shows it for a beat. Not a modal: the decks
 * and hands stay visible, so the deal plays behind it. The duel keys must be off while it shows.
 */
export function CoinToss({ opening, canChoose, skipFlip, reducedMotion, onChoose, onDone }: CoinTossProps) {
	const { t } = useTranslation();
	const { reducedMotion: prefersReduced } = useReducedMotion();
	const reduced = reducedMotion ?? prefersReduced;
	const [landed, setLanded] = useState(skipFlip);
	const chosen = useRef(false);
	const groupRef = useRef<HTMLDivElement>(null);

	useEffect(() => {
		if (landed) return;
		const timer = setTimeout(() => setLanded(true), reduced ? COIN_FADE_MS : COIN_FLIP_MS);
		return () => clearTimeout(timer);
	}, [landed, reduced]);

	const choosing = landed && canChoose && opening.winner === "me" && !opening.order;
	const claudeChose = landed && opening.winner === "opponent" && opening.order !== undefined;

	useEffect(() => {
		if (choosing) groupRef.current?.querySelector<HTMLButtonElement>("button[data-order]")?.focus();
	}, [choosing]);

	const doneRef = useRef(onDone);
	useEffect(() => {
		doneRef.current = onDone;
	});
	useEffect(() => {
		if (!claudeChose) return;
		const timer = setTimeout(() => doneRef.current(), COIN_CHOSE_MS);
		return () => clearTimeout(timer);
	}, [claudeChose]);

	const pick = (order: "first" | "second") => {
		if (chosen.current) return;
		chosen.current = true;
		onChoose(order);
		onDone();
	};

	const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
		const step = NEXT[event.key];
		if (step === undefined) return;
		event.preventDefault();
		const buttons = [...(groupRef.current?.querySelectorAll<HTMLButtonElement>("button[data-order]") ?? [])];
		const at = buttons.findIndex((button) => button === document.activeElement);
		buttons[(at + step + buttons.length) % buttons.length]?.focus();
	};

	// 0deg shows the "Bạn" face, 180deg the "Claude" face.
	const land = opening.winner === "me" ? "0deg" : "180deg";
	const face = { position: "absolute" as const, inset: "0", rounded: "full", display: "grid", placeItems: "center", fontWeight: "800", backfaceVisibility: "hidden" as const };

	return (
		<Box position="fixed" inset="0" zIndex="modal" display="grid" placeItems="center" pointerEvents="none" data-coin-toss>
			<Stack
				role="dialog"
				aria-label={t("duel.coin.label")}
				data-native-keys
				align="center"
				gap="4"
				px="8"
				py="6"
				rounded="2xl"
				bg="panel.bg"
				color="panel.fg"
				borderWidth="1px"
				borderColor="table.zoneLine"
				boxShadow="0 12px 40px rgba(0, 0, 0, 0.6)"
				pointerEvents="auto"
				onKeyDown={onKeyDown}
			>
				<Box style={{ perspective: "600px" }}>
					<Box
						data-coin
						position="relative"
						w="24"
						h="24"
						style={{ transformStyle: "preserve-3d", transform: `rotateY(${land})`, "--land": land } as CSSProperties}
						animationName={skipFlip ? undefined : reduced ? "fadeIn" : "coinFlip"}
						animationDuration={`${reduced ? COIN_FADE_MS : COIN_FLIP_MS}ms`}
						animationTimingFunction="cubic-bezier(0.2, 0.7, 0.3, 1)"
						animationFillMode="both"
					>
						<Box {...face} bg="cursor.ring" color="cursor.ink">
							{t("duel.seat.you")}
						</Box>
						<Box {...face} bg="stat.def" color="cursor.ink" style={{ transform: "rotateY(180deg)" }}>
							{t("duel.seat.claude")}
						</Box>
					</Box>
				</Box>
				<Box minH="16" textAlign="center">
					{landed && <Text fontWeight="700">{t("duel.coin.won", { seat: opening.winner === "me" ? t("duel.seat.you") : t("duel.seat.claude") })}</Text>}
					{choosing && (
						<HStack ref={groupRef} role="group" aria-label={t("duel.coin.order")} gap="3" mt="3" justify="center">
							{(["first", "second"] as const).map((order) => (
								<Button
									key={order}
									data-order={order}
									variant="outline"
									borderColor="table.zoneLine"
									color="panel.fg"
									_hover={{ bg: "blackAlpha.400" }}
									_focus={{ bg: "cursor.ring", color: "cursor.ink", borderColor: "cursor.ring" }}
									onClick={() => pick(order)}
								>
									{order === "first" ? t("duel.action.goFirst") : t("duel.action.goSecond")}
								</Button>
							))}
						</HStack>
					)}
					{landed && opening.winner === "opponent" && !opening.order && (
						<Text mt="2" color="fg.muted">
							{t("duel.coin.choosing")}
						</Text>
					)}
					{claudeChose && <Text mt="2">{opening.order === "first" ? t("duel.coin.choseFirst") : t("duel.coin.choseSecond")}</Text>}
				</Box>
			</Stack>
		</Box>
	);
}
