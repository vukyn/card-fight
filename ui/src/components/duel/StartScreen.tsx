"use client";

import { useEffect, useRef, type KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";
import { localName, type Lang } from "@/utils";
import { Box, Button, chakra, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";

/** One entry of GET /api/decks: `key` is what POST /api/matches takes, `name` is shown. */
export interface DeckOption {
	key: string;
	name: string;
	/** English display name of a shipped deck; account decks have none. */
	name_en?: string;
	/** The account's own deck (`my:<id>`): offered for your seat only, marked in the picker. */
	mine?: boolean;
}

export type StartFocus = "human" | "agent" | "start";
export type DeckSeat = "human" | "agent";

const ORDER: StartFocus[] = ["human", "agent", "start"];

export interface StartScreenProps {
	decks: DeckOption[];
	/** Key of your chosen deck. */
	humanDeck: string;
	/** Key of Claude's chosen deck. */
	agentDeck: string;
	/** Which control the keyboard cursor is on. */
	focused: StartFocus;
	/** Why the last start failed (server message). */
	error?: string;
	/** A start request is in flight: the start button is disabled. */
	busy?: boolean;
	/** A deck was chosen (click, or `←→` in a deck row). */
	onPick?: (seat: DeckSeat, key: string) => void;
	/** Start was asked for (the button, or `Enter` in a deck row). */
	onStart?: () => void;
	/**
	 * The cursor moved (`↑↓`, Tab, click). When given, the screen is interactive and DOM focus
	 * follows `focused`, so the ring and the focused control are always the same element.
	 */
	onFocusChange?: (focused: StartFocus) => void;
	/** Open the card shop; the entry is hidden when absent. */
	onShop?: () => void;
	/** Opens the card catalogue (`Tra cứu bài`). */
	onCards?: () => void;
	/** Opens the deck builder (`Bộ deck`); the entry is hidden when absent. */
	onDecks?: () => void;
	/** Opens the settings page (`Cài đặt`); the entry is hidden when absent. */
	onSettings?: () => void;
	/** Open the rules guide; the entry is hidden when absent. */
	onHelp?: () => void;
	/** The signed-in name, shown under the title. */
	username?: string;
	/** Log out; the `Đăng xuất` button is hidden when absent. */
	onLogout?: () => void;
}

/** The deck picker shown before a match: your deck (shipped, then your own), Claude's deck (shipped only), then start. */
export function StartScreen({ decks, humanDeck, agentDeck, focused, error, busy = false, onPick, onStart, onFocusChange, onShop, onCards, onDecks, onSettings, onHelp, username, onLogout }: StartScreenProps) {
	const { t } = useTranslation();
	// Claude plays shipped decks only: an account deck is offered for your seat alone.
	const seatDecks: Record<DeckSeat, DeckOption[]> = { human: decks, agent: decks.filter((deck) => !deck.mine) };
	const rootRef = useRef<HTMLDivElement>(null);
	const interactive = onFocusChange !== undefined;

	useEffect(() => {
		const root = rootRef.current;
		if (!interactive || !root) return;
		const control = root.querySelector<HTMLElement>(`[data-control="${focused}"]`);
		if (!control || control.contains(document.activeElement)) return;
		const target = control.querySelector<HTMLElement>('[aria-checked="true"]') ?? control;
		target.focus();
	}, [interactive, focused, humanDeck, agentDeck]);

	const move = (from: StartFocus, delta: number) => {
		const next = ORDER[ORDER.indexOf(from) + delta];
		if (next) onFocusChange?.(next);
	};

	const deckKeys = (seat: DeckSeat, value: string) => (event: KeyboardEvent) => {
		if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
			event.preventDefault();
			const list = seatDecks[seat];
			const at = list.findIndex((deck) => deck.key === value);
			const next = list[at + (event.key === "ArrowRight" ? 1 : -1)];
			if (next) onPick?.(seat, next.key);
		} else if (event.key === "ArrowUp" || event.key === "ArrowDown") {
			event.preventDefault();
			move(seat, event.key === "ArrowDown" ? 1 : -1);
		} else if (event.key === "Enter") {
			event.preventDefault();
			onStart?.();
		}
	};

	return (
		<Flex
			as="main"
			aria-label={t("start.ariaLabel")}
			minH="100dvh"
			align="center"
			justify="center"
			px="4"
			color="panel.fg"
			bgImage="radial-gradient(ellipse at center, {colors.table.felt} 0%, {colors.table.feltEdge} 100%)"
		>
			<Stack
				ref={rootRef}
				gap="6"
				w="full"
				maxW="lg"
				p="8"
				rounded="2xl"
				bg="panel.bg"
				borderWidth="1px"
				borderColor="table.zoneLine"
				boxShadow="0 24px 64px rgba(0, 0, 0, 0.55)"
			>
				<Stack gap="1" textAlign="center">
					<Heading as="h1" size="2xl" fontWeight="800" letterSpacing="tight">
						Card Fight
					</Heading>
					<Text fontSize="sm" color="panel.muted">
						{t("start.subtitle")}
					</Text>
				</Stack>

				{(username || onLogout) && (
					<HStack justify="center" gap="3">
						{username && (
							<Text fontSize="sm" color="panel.fg" fontWeight="600">
								{username}
							</Text>
						)}
						{onLogout && (
							<Button size="xs" variant="outline" color="panel.fg" onClick={onLogout}>
								{t("start.logout")}
							</Button>
						)}
					</HStack>
				)}

				<DeckPicker
					seat="human"
					label={t("start.yourDeck")}
					decks={seatDecks.human}
					value={humanDeck}
					focused={focused === "human"}
					onPick={onPick}
					onKeyDown={deckKeys("human", humanDeck)}
					onFocus={() => onFocusChange?.("human")}
				/>
				<DeckPicker
					seat="agent"
					label={t("start.claudeDeck")}
					decks={seatDecks.agent}
					value={agentDeck}
					focused={focused === "agent"}
					onPick={onPick}
					onKeyDown={deckKeys("agent", agentDeck)}
					onFocus={() => onFocusChange?.("agent")}
				/>

				<Button
					data-control="start"
					disabled={busy}
					onClick={() => onStart?.()}
					onFocus={() => onFocusChange?.("start")}
					onKeyDown={(event) => {
						if (event.key === "ArrowUp") {
							event.preventDefault();
							move("start", -1);
						}
					}}
					size="lg"
					data-focused={focused === "start" || undefined}
					aria-current={focused === "start" ? "true" : undefined}
					bg="cursor.ring"
					color="cursor.ink"
					fontWeight="700"
					_hover={{ bg: "cursor.ring" }}
					{...(focused === "start" && {
						outline: "3px solid",
						outlineColor: "cursor.ring",
						outlineOffset: "3px",
						boxShadow: "0 0 18px {colors.cursor.ring}",
					})}
				>
					{t("start.startButton")}
				</Button>

				{(onShop || onCards || onDecks || onSettings || onHelp) && (
					// Four entries share one row; a fifth wraps onto its own full-width row rather than squeezing the labels.
					<HStack gap="3" flexWrap="wrap">
						{onHelp && (
							<Button flex="1 1 6rem" variant="outline" onClick={onHelp} color="panel.fg">
								{t("start.howTo")}
							</Button>
						)}
						{onShop && (
							<Button flex="1 1 6rem" variant="outline" onClick={onShop} color="panel.fg">
								{t("start.shop")}
							</Button>
						)}
						{onDecks && (
							<Button flex="1 1 6rem" variant="outline" onClick={onDecks} color="panel.fg">
								{t("start.decks")}
							</Button>
						)}
						{onCards && (
							<Button flex="1 1 6rem" variant="outline" onClick={onCards} color="panel.fg">
								{t("start.catalog")}
							</Button>
						)}
						{onSettings && (
							<Button flex="1 1 6rem" variant="outline" onClick={onSettings} color="panel.fg">
								{t("start.settings")}
							</Button>
						)}
					</HStack>
				)}

				{error && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							{t("start.failed")}
						</Text>
						<Text fontSize="sm" color="panel.fg">
							{error}
						</Text>
					</Box>
				)}

				<Text fontSize="xs" color="panel.muted" textAlign="center">
					<Kbd size="sm">↑↓</Kbd> {t("start.keySelect")} · <Kbd size="sm">←→</Kbd> {t("start.keyDeck")} · <Kbd size="sm">Enter</Kbd> {t("start.keyStart")}
				</Text>
			</Stack>
		</Flex>
	);
}

interface DeckPickerProps {
	seat: DeckSeat;
	label: string;
	decks: DeckOption[];
	value: string;
	focused: boolean;
	onPick?: (seat: DeckSeat, key: string) => void;
	onKeyDown?: (event: KeyboardEvent) => void;
	onFocus?: () => void;
}

/**
 * One deck choice: every deck as a chip, the chosen one filled; the row ringed when focused.
 * A radio group with a roving tab stop: only the chosen chip is in the tab order.
 */
function DeckPicker({ seat, label, decks, value, focused, onPick, onKeyDown, onFocus }: DeckPickerProps) {
	const { t, i18n } = useTranslation();
	return (
		<Stack gap="2" data-focused={focused || undefined} data-control={seat}>
			<Text fontSize="sm" fontWeight="600" color={focused ? "cursor.ring" : "panel.fg"}>
				{label}
			</Text>
			<HStack
				role="radiogroup"
				aria-label={label}
				aria-current={focused ? "true" : undefined}
				onKeyDown={onKeyDown}
				onFocus={onFocus}
				gap="2"
				p="1.5"
				rounded="lg"
				flexWrap="wrap"
				bg="blackAlpha.400"
				borderWidth="1px"
				borderColor={focused ? "cursor.ring" : "table.zoneLine"}
				{...(focused && { outline: "3px solid", outlineColor: "cursor.ring", outlineOffset: "2px" })}
			>
				{decks.map((deck) => {
					const chosen = deck.key === value;
					return (
						<chakra.button
							type="button"
							key={deck.key}
							data-deck={deck.key}
							role="radio"
							aria-checked={chosen}
							tabIndex={chosen ? 0 : -1}
							onClick={() => onPick?.(seat, deck.key)}
							cursor="pointer"
							outline="none"
							flex="1"
							minW="24"
							px="3"
							py="2"
							rounded="md"
							textAlign="center"
							fontSize="sm"
							fontWeight={chosen ? "700" : "500"}
							bg={chosen ? "cursor.ring" : "transparent"}
							color={chosen ? "cursor.ink" : "panel.fg"}
						>
							{chosen && (
								<Box as="span" aria-hidden me="1">
									▸
								</Box>
							)}
							{localName(deck, i18n.language as Lang)}
							{deck.mine && (
								<Box as="span" data-mine ms="1.5" px="1" fontSize="2xs" fontWeight="600" rounded="sm" borderWidth="1px" borderColor="currentColor" opacity={0.85}>
									{t("start.mine")}
								</Box>
							)}
						</chakra.button>
					);
				})}
			</HStack>
		</Stack>
	);
}
