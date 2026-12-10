"use client";

import { useEffect, useRef, useState, type KeyboardEvent, type MouseEvent } from "react";
import { useTranslation } from "react-i18next";
import { Button, Dialog, Flex, Portal, Stack, Text } from "@chakra-ui/react";
import type { Card, CardInfo, Faction, Keyword } from "@/types";
import { CardFace } from "@/components/card";

import { cardArt } from "@/utils";

export type OpeningChoice = "keep" | "redraw";

export interface OpeningDialogProps {
	/** Open while you have not answered the opening redraw (RUL-027) and the server offers `keep`. */
	open: boolean;
	/** Your dealt hand, shown so the choice is informed. */
	hand: Card[];
	catalog: Record<string, CardInfo>;
	keywords?: Keyword[];
	factions?: Faction[];
	/** The server's legal actions; a new array (a fresh snapshot) lets you answer again after a play that never landed. */
	legal?: readonly unknown[];
	/** Called once per opening with the legal action id (`keep` or `redraw`). */
	onChoose(choice: OpeningChoice): void;
	/** When the server plays `keep` for you (unix ms); no countdown when absent. */
	deadline?: number;
	/** Where focus goes when the dialog closes (the table root). */
	finalFocusEl?: () => HTMLElement | null;
}

/** "Auto-keeps in Ns" until `deadline`; it ticks on its own, so the dialog around it does not re-render. */
function Countdown({ deadline }: { deadline: number }) {
	const { t } = useTranslation();
	const [now, setNow] = useState(() => Date.now());
	useEffect(() => {
		const timer = setInterval(() => setNow(Date.now()), 250);
		return () => clearInterval(timer);
	}, []);
	const left = Math.max(0, Math.ceil((deadline - now) / 1000));
	return (
		<Text data-countdown={left} fontSize="sm" color="panel.muted" fontVariantNumeric="tabular-nums">
			{t("duel.opening.countdown", { seconds: left })}
		</Text>
	);
}

/** Keeps focus where it is when the mouse goes down on the dialog's surroundings. */
const keepFocus = (event: MouseEvent) => {
	if (event.target === event.currentTarget) event.preventDefault();
};

const NEXT: Record<string, number> = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 };

/**
 * The opening redraw (RUL-027): after the coin toss and the deal you keep your hand or redraw it, at the same time as
 * Claude. "Keep" holds focus first; arrows move between the two buttons and Enter picks; Esc and a click outside do
 * nothing. The server keeps the hand for you when the countdown ends.
 */
export function OpeningDialog({ open, hand, catalog, keywords, factions, onChoose, legal, deadline, finalFocusEl }: OpeningDialogProps) {
	const { t } = useTranslation();
	const groupRef = useRef<HTMLDivElement>(null);
	// The answer already sent: a held Enter or a double click must not send twice. Reset when the dialog closes and
	// when `legal` is a new array: a play the socket dropped leaves the dialog open on a fresh snapshot, which asks again.
	const answered = useRef(false);
	useEffect(() => {
		answered.current = false;
	}, [open, legal]);
	// While it closes, the dialog keeps the hand it had, so it never flashes empty.
	const [shown, setShown] = useState(hand);
	if (open && hand !== shown) setShown(hand);

	const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
		const step = NEXT[event.key];
		if (step === undefined) return;
		event.preventDefault();
		const buttons = [...(groupRef.current?.querySelectorAll<HTMLButtonElement>("button[data-option]") ?? [])];
		const at = buttons.findIndex((button) => button === document.activeElement);
		buttons[(at + step + buttons.length) % buttons.length]?.focus();
	};

	const pick = (choice: OpeningChoice) => {
		if (!open || answered.current) return;
		answered.current = true;
		onChoose(choice);
	};

	return (
		<Dialog.Root
			open={open}
			placement="center"
			closeOnEscape={false}
			closeOnInteractOutside={false}
			lazyMount
			unmountOnExit
			initialFocusEl={() => groupRef.current?.querySelector<HTMLButtonElement>('button[data-option="keep"]') ?? null}
			finalFocusEl={finalFocusEl}
		>
			<Portal>
				<Dialog.Backdrop onMouseDown={keepFocus} />
				<Dialog.Positioner onMouseDown={keepFocus}>
					<Dialog.Content data-opening bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine" maxW="2xl" onKeyDown={onKeyDown}>
						<Dialog.Header>
							<Dialog.Title>{t("duel.opening.title")}</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body>
							<Stack gap="5" align="center">
								<Flex data-opening-hand gap="3" wrap="wrap" justify="center">
									{shown.map((card, index) => {
										const art = cardArt(catalog, card);
										return <CardFace key={`${card.id}-${index}`} card={card} image={art.image} focusY={art.focusY} style={art.style} rarity={art.info?.rarity} size="hand" keywords={keywords} factions={factions} />;
									})}
								</Flex>
								<Stack ref={groupRef} role="group" aria-label={t("duel.decision.options")} gap="2" w="full" maxW="xs">
									<Button
										data-option="keep"
										variant="outline"
										borderColor="table.zoneLine"
										color="panel.fg"
										_hover={{ bg: "blackAlpha.400" }}
										_focus={{ bg: "cursor.ring", color: "cursor.ink", borderColor: "cursor.ring" }}
										onClick={() => pick("keep")}
									>
										{t("duel.action.keep")}
									</Button>
									<Button
										data-option="redraw"
										variant="outline"
										borderColor="table.zoneLine"
										color="panel.fg"
										_hover={{ bg: "blackAlpha.400" }}
										_focus={{ bg: "cursor.ring", color: "cursor.ink", borderColor: "cursor.ring" }}
										onClick={() => pick("redraw")}
									>
										{t("duel.action.redraw")}
									</Button>
									{deadline !== undefined && <Countdown deadline={deadline} />}
								</Stack>
							</Stack>
						</Dialog.Body>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
