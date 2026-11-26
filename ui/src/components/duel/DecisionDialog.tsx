"use client";

import { useRef, useState, type KeyboardEvent, type MouseEvent } from "react";
import { Button, Dialog, Flex, Portal, Stack } from "@chakra-ui/react";
import type { CardInfo, Decision, Faction, Keyword } from "@/types";
import { CardDetail } from "@/components/panel";
import { cardArt, keywordLabel } from "@/utils";

export interface DecisionDialogProps {
	/** The open decision when it is yours to answer and the replay is idle; absent, the dialog is closed. */
	decision?: Decision;
	catalog: Record<string, CardInfo>;
	keywords?: Keyword[];
	factions?: Faction[];
	/** Called once per decision with the picked option id; the caller sends its `choose:<id>` legal action. */
	onChoose(id: string): void;
	/** Where focus goes when the dialog closes (the table root). */
	finalFocusEl?: () => HTMLElement | null;
}

/** Keeps focus where it is when the mouse goes down on the dialog's surroundings. */
const keepFocus = (event: MouseEvent) => {
	if (event.target === event.currentTarget) event.preventDefault();
};

const NEXT: Record<string, number> = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 };

/**
 * A card effect asks you to choose (the title adds the keyword of the effect that asks): the source card at detail size with its effect text, and one
 * button per option. Arrows move between the buttons and Enter picks; Esc and a click outside do
 * nothing, because declining is an option of its own. The duel keys must be off while it is open.
 */
export function DecisionDialog({ decision, catalog, keywords, factions, onChoose, finalFocusEl }: DecisionDialogProps) {
	const groupRef = useRef<HTMLDivElement>(null);
	// The decision already answered: a held Enter or a double click must not send twice.
	const answered = useRef<Decision | undefined>(undefined);
	// While it closes, the dialog keeps showing the decision it had, so it never flashes empty.
	const [shown, setShown] = useState(decision);
	if (decision && decision !== shown) setShown(decision);

	// On the whole dialog: after a click elsewhere in it, an arrow brings the keyboard back to the options.
	const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
		const step = NEXT[event.key];
		if (step === undefined) return;
		event.preventDefault();
		const buttons = [...(groupRef.current?.querySelectorAll<HTMLButtonElement>("button[data-option]") ?? [])];
		const at = buttons.findIndex((button) => button === document.activeElement);
		buttons[(at + step + buttons.length) % buttons.length]?.focus();
	};

	const pick = (id: string) => {
		if (!decision || answered.current === decision) return;
		answered.current = decision;
		onChoose(id);
	};

	return (
		<Dialog.Root
			open={decision !== undefined}
			placement="center"
			closeOnEscape={false}
			closeOnInteractOutside={false}
			lazyMount
			unmountOnExit
			initialFocusEl={() => groupRef.current?.querySelector<HTMLButtonElement>("button[data-option]") ?? null}
			finalFocusEl={finalFocusEl}
		>
			<Portal>
				{/* A click outside the dialog must not drop focus to the page, where no key reaches the options. */}
				<Dialog.Backdrop onMouseDown={keepFocus} />
				<Dialog.Positioner onMouseDown={keepFocus}>
					<Dialog.Content data-decision bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine" maxW="xl" onKeyDown={onKeyDown}>
						<Dialog.Header>
							<Dialog.Title>{shown && `Hiệu ứng ${shown.card.name}${shown.trigger ? ` · ${keywordLabel(shown.trigger, keywords)}` : ""}`}</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body>
							{shown && (
								<Flex gap="5" align="center" direction={{ base: "column", sm: "row" }}>
									<CardDetail card={shown.card} art={cardArt(catalog, shown.card)} keywords={keywords} factions={factions} />
									<Stack ref={groupRef} role="group" aria-label="Lựa chọn" gap="2" flex="1" w="full">
										{shown.options.map((option) => (
											<Button
												key={option.id}
												data-option={option.id}
												variant="outline"
												justifyContent="flex-start"
												borderColor="table.zoneLine"
												color="panel.fg"
												_hover={{ bg: "blackAlpha.400" }}
												_focus={{ bg: "cursor.ring", color: "cursor.ink", borderColor: "cursor.ring" }}
												onClick={() => pick(option.id)}
											>
												{option.label}
											</Button>
										))}
									</Stack>
								</Flex>
							)}
						</Dialog.Body>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
