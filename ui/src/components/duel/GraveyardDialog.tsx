"use client";

import { useRef, type KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, chakra, Dialog, Flex, Portal, Text } from "@chakra-ui/react";
import type { Action, Card, Faction, Keyword, Tag } from "@/types";
import { RulesText } from "@/components/card";
import { cardTypeLine } from "@/utils";

export interface GraveyardDialogProps {
	open: boolean;
	/** Whose graveyard: the opponent's is read-only. */
	owner: "me" | "opponent";
	/** The graveyard, oldest first: the index is the `grave_idx` of its `activate:grave:<idx>` action. */
	cards: Card[];
	/** Only `activate:grave:<idx>` entries light a card; the dialog never evaluates rules. */
	legal: Action[];
	keywords?: Keyword[];
	/** Faction catalogue for the cost label; without it the id shows. */
	factions?: Faction[];
	tags?: Tag[];
	/** Called with the legal action id; once per `legal` while it stays the same. */
	onActivate(id: string): void;
	onClose(): void;
	/** Where focus goes when the dialog closes (the table root). */
	finalFocusEl?: () => HTMLElement | null;
}

const STEP: Record<string, number> = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 };

/**
 * The graveyard as a list, oldest first, each card with its rules. A card whose activation is legal
 * is lit with an "Activate" button. Arrows move between cards, Enter activates a lit one, Esc closes
 * (which gives the keyboard back to the table). The duel keys must be off while it is open.
 */
export function GraveyardDialog({ open, owner, cards, legal, keywords, factions, tags, onActivate, onClose, finalFocusEl }: GraveyardDialogProps) {
	const { t } = useTranslation();
	const listRef = useRef<HTMLUListElement>(null);
	const contentRef = useRef<HTMLDivElement>(null);
	// The `legal` an activation was already sent for: a held Enter or a double click must not send twice.
	const sentFor = useRef<Action[] | undefined>(undefined);

	const mine = owner === "me";
	const idOf = (index: number) => `activate:grave:${index}`;
	const lit = (index: number) => mine && legal.some((action) => action.id === idOf(index));
	const rows = () => [...(listRef.current?.querySelectorAll<HTMLElement>("li[data-grave]") ?? [])];

	const activate = (index: number) => {
		if (!lit(index) || sentFor.current === legal) return;
		sentFor.current = legal;
		onActivate(idOf(index));
	};

	const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
		const step = STEP[event.key];
		const all = rows();
		const at = all.findIndex((row) => row === event.currentTarget.ownerDocument.activeElement || row.contains(event.currentTarget.ownerDocument.activeElement));
		if (step !== undefined) {
			event.preventDefault();
			if (all.length === 0) return;
			all[Math.min(Math.max((at < 0 ? 0 : at + step), 0), all.length - 1)]?.focus();
			return;
		}
		if (event.key === "Enter" && at >= 0) {
			// Taken here, so a focused button's native click is not a second send.
			event.preventDefault();
			if (!event.repeat) activate(at);
		}
	};

	const firstLit = cards.findIndex((_, index) => lit(index));
	const title = mine ? t("duel.graveyard.titleMine") : t("duel.graveyard.titleOpponent");

	return (
		<Dialog.Root
			open={open}
			placement="center"
			lazyMount
			unmountOnExit
			scrollBehavior="inside"
			onOpenChange={(details) => !details.open && onClose()}
			initialFocusEl={() => rows()[Math.max(firstLit, 0)] ?? contentRef.current?.querySelector<HTMLElement>("button[data-close]") ?? null}
			finalFocusEl={finalFocusEl}
		>
			<Portal>
				<Dialog.Backdrop />
				<Dialog.Positioner>
					<Dialog.Content ref={contentRef} data-graveyard={owner} bg="panel.bg" color="panel.fg" borderWidth="1px" borderColor="table.zoneLine" maxW="lg" onKeyDown={onKeyDown}>
						<Dialog.Header>
							<Dialog.Title>
								{title} ({cards.length})
							</Dialog.Title>
						</Dialog.Header>
						<Dialog.Body>
							{cards.length === 0 ? (
								<Text color="panel.muted" data-empty>
									{t("duel.graveyard.empty")}
								</Text>
							) : (
								<chakra.ul ref={listRef} display="flex" flexDirection="column" gap="2" listStyle="none" m="0" p="0" aria-label={t("duel.graveyard.list")}>
									{cards.map((card, index) => (
										<Flex
											as="li"
											key={`${index}-${card.id}`}
											data-grave={index}
											data-lit={lit(index) || undefined}
											tabIndex={-1}
											gap="3"
											align="center"
											justify="space-between"
											p="3"
											rounded="md"
											borderWidth="1px"
											borderColor={lit(index) ? "cursor.ring" : "table.zoneLine"}
											outline="none"
											_focus={{ bg: "blackAlpha.400", borderColor: "cursor.ring" }}
										>
											<Box minW="0">
												<Text fontWeight="700">{card.name}</Text>
												<Text fontSize="xs" color="panel.muted">
													{cardTypeLine(card) ?? `ATK ${card.atk} DEF ${card.def}`}
												</Text>
												<Box fontSize="sm" mt="1">
													<RulesText card={card} keywords={keywords} factions={factions} tags={tags} />
												</Box>
											</Box>
											{lit(index) && (
												<Button size="sm" flexShrink={0} bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} onClick={() => activate(index)}>
													{t("duel.action.activate")}
												</Button>
											)}
										</Flex>
									))}
								</chakra.ul>
							)}
						</Dialog.Body>
						<Dialog.Footer>
							<Button data-close variant="outline" borderColor="table.zoneLine" color="panel.fg" onClick={onClose}>
								{t("common.close")}
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Positioner>
			</Portal>
		</Dialog.Root>
	);
}
