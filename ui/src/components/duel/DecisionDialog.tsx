"use client";

import { useEffect, useRef, useState, type KeyboardEvent, type MouseEvent } from "react";
import type { Lang } from "@/utils";
import { Button, Dialog, Flex, Portal, Stack, Text } from "@chakra-ui/react";
import type { Card, CardInfo, ChainLink, ChoiceOption, Decision, Faction, GameEvent, Keyword, SpellSlot, Tag } from "@/types";
import { ThumbImage } from "@/components/card";
import { cardOf } from "@/components/catalog";
import { CardDetail } from "@/components/panel";
import { useSettings } from "@/hooks";
import { cardArt, keywordLabel, optionLabel } from "@/utils";

export interface DecisionDialogProps {
	/** The open decision when it is yours to answer and the replay is idle; absent, the dialog is closed. */
	decision?: Decision;
	catalog: Record<string, CardInfo>;
	keywords?: Keyword[];
	factions?: Faction[];
	/** Tag catalogue for the detail's `Nhóm` line. */
	tags?: Tag[];
	/** Called once per decision with the picked option id; the caller sends its `choose:<id>` legal action. */
	onChoose(id: string): void;
	/** Where focus goes when the dialog closes (the table root). */
	finalFocusEl?: () => HTMLElement | null;
	/** A trap window: the event it answers, named in one line: the `declare` of an attack, or the `summon` of a
	 * Triệu hồi thường when the window's trigger is `opp_summon` (EFX-033). */
	declare?: GameEvent;
	/** A battle-destroy trap window (EFX-064): the line naming the destroyed monster and its killer. */
	battleLine?: string;
	/** When the server answers the decision for you (unix ms; EFX-040: Bỏ qua, else the first option); no countdown when absent. */
	deadline?: number;
	/** A trap window: your own Phép/Bẫy zones, so a `trap:<zone>` option shows its card. */
	spells?: (SpellSlot | null)[];
	/** A chain window (RUL-018): the open chain, whose newest link the window answers; it names the subtitle. */
	chain?: ChainLink[];
}

/** The card a trap window's `trap:<zone>` option fires, read from your own zones. */
function trapCard(spells: (SpellSlot | null)[] | undefined, optionId: string | undefined): Card | undefined {
	const zone = optionId?.match(/^trap:(\d+)$/)?.[1];
	return zone === undefined ? undefined : (spells?.[Number(zone)]?.card ?? undefined);
}

/** The card an option names, built from the catalogue; absent when the option names none or the catalogue lacks it. */
function optionCard(catalog: Record<string, CardInfo>, option: ChoiceOption | undefined): Card | undefined {
	const info = option?.card === undefined ? undefined : catalog[option.card];
	return info && cardOf(info);
}

/** "Tự bỏ qua sau Ns" until `deadline` ("Tự chọn "<first>" sau Ns" when there is no Bỏ qua, EFX-040); it ticks on its
 * own, so the dialog and the page around it do not re-render. */
function Countdown({ deadline, pick, lang }: { deadline: number; pick?: string; lang: Lang }) {
	const [now, setNow] = useState(() => Date.now());
	useEffect(() => {
		const timer = setInterval(() => setNow(Date.now()), 250);
		return () => clearInterval(timer);
	}, []);
	const left = Math.max(0, Math.ceil((deadline - now) / 1000));
	return (
		<Text data-countdown={left} fontSize="sm" color="panel.muted" fontVariantNumeric="tabular-nums">
			{lang === "en"
				? pick === undefined
					? `Auto-skip in ${left}s`
					: `Auto-picks "${pick}" in ${left}s`
				: pick === undefined
					? `Tự bỏ qua sau ${left}s`
					: `Tự chọn "${pick}" sau ${left}s`}
		</Text>
	);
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
 * A trap window (`window: "trap"`) names the declared attack instead, shows the trap the focused
 * option fires, and counts down to the server's automatic skip.
 */
export function DecisionDialog({ decision, catalog, keywords, factions, tags, onChoose, finalFocusEl, declare, battleLine, deadline, spells, chain }: DecisionDialogProps) {
	const lang = useSettings().settings.cardTextLang;
	const groupRef = useRef<HTMLDivElement>(null);
	// The decision already answered: a held Enter or a double click must not send twice.
	const answered = useRef<Decision | undefined>(undefined);
	// While it closes, the dialog keeps showing the decision it had, so it never flashes empty.
	const [shown, setShown] = useState(decision);
	if (decision && decision !== shown) setShown(decision);
	// The option holding focus; a trap window shows the card it fires.
	const [focusedId, setFocusedId] = useState<string>();
	// A chain window (RUL-018) fires a set trap like a trap window does, so it shares the card detail.
	const chainWindow = shown?.window === "chain";
	const newestLink = chain?.at(-1);
	// The third-summon window (EFX-078) lists its trap and hand cards like a chain window, without a chain.
	const thirdSummonWindow = shown?.window === "third_summon";
	const trapWindow = shown?.window === "trap";
	// A summon trap's window (EFX-033) answers a Triệu hồi thường, not an attack.
	const summonWindow = trapWindow && shown?.trigger === "opp_summon";
	// A battle-destroy trap's window (EFX-064) answers the decider's own monster dying in battle.
	const battleWindow = trapWindow && shown?.trigger === "ally_battle_destroyed";
	const firstTrap = shown?.options.find((option) => option.id.startsWith("trap:"))?.id;
	// Any other window: the focused option's card when it names one, else (before any focus) the first such card, else the source card.
	const focusedOption = shown?.options.find((option) => option.id === focusedId);
	const namedOption = focusedOption ?? (focusedId === undefined ? shown?.options.find((option) => option.card !== undefined) : undefined);
	// A chain window also lists the hand cards that can answer (RUL-030, `hand:<idx>`, each with its face): the detail follows the focused one.
	const hasHandOption = (chainWindow || thirdSummonWindow) && !!shown?.options.some((option) => option.id.startsWith("hand:"));
	const detailCard = chainWindow || thirdSummonWindow
		? (trapCard(spells, focusedId) ?? optionCard(catalog, focusedOption) ?? trapCard(spells, firstTrap) ?? optionCard(catalog, shown?.options.find((option) => option.card !== undefined)))
		: trapWindow
			? (trapCard(spells, focusedId) ?? trapCard(spells, firstTrap))
			: (optionCard(catalog, namedOption) ?? shown?.card);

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
							<Dialog.Title>
								{shown && (chainWindow ? "Phản hồi hiệu ứng" : thirdSummonWindow ? "Phản hồi Triệu hồi lá thứ 3" : summonWindow ? "Phản hồi Triệu hồi thường" : battleWindow ? "Phản hồi quái bị phá" : trapWindow ? "Phản hồi đòn tấn công" : shown.window === "place" ? `Đặt ${shown.card.name}` : shown.window === "summon_source" ? `Triệu hồi từ ${shown.card.name}` : shown.window === "deflect" ? `Chuyển đòn tấn công (${shown.card.name})` : shown.window === "purge" ? `Đưa quái vào mộ (${shown.card.name})` : `Hiệu ứng ${shown.card.name}${shown.trigger ? ` · ${keywordLabel(shown.trigger, keywords)}` : ""}`)}
							</Dialog.Title>
							{chainWindow && newestLink && (
								<Text data-chain-subtitle fontSize="sm" color="panel.muted">
									{`${newestLink.card.name}${newestLink.trigger ? ` · ${keywordLabel(newestLink.trigger, keywords)}` : ""} (${newestLink.player === shown?.decider ? "Bạn" : "Claude"})`}
								</Text>
							)}
							{shown?.by_opponent && (
								<Text data-by-opponent fontSize="sm" color="panel.muted">
									{lang === "en" ? "Claude's card: you choose." : "Lá của Claude: bạn chọn."}
								</Text>
							)}
							{hasHandOption && (
								<Text data-hand-hint fontSize="sm" color="panel.muted">
									Từ tay: bỏ 1 lá từ tay vào mộ để phản hồi (mỗi lượt 1 lá).
								</Text>
							)}
							{battleWindow && battleLine && (
								<Text data-declare fontSize="sm" color="panel.muted">
									{battleLine}
								</Text>
							)}
							{trapWindow && !battleWindow && declare?.card && (
								<Text data-declare fontSize="sm" color="panel.muted">
									{summonWindow
										? `${declare.card.name} được Triệu hồi thường`
										: `${declare.card.name} → ${declare.target ? declare.target.name : "bạn (tấn công trực tiếp)"}`}
								</Text>
							)}
						</Dialog.Header>
						<Dialog.Body>
							{shown && (
								<Flex gap="5" align="center" direction={{ base: "column", sm: "row" }}>
									{detailCard && <CardDetail card={detailCard} art={cardArt(catalog, detailCard)} keywords={keywords} factions={factions} tags={tags} />}
									<Stack ref={groupRef} role="group" aria-label="Lựa chọn" gap="2" flex="1" w="full">
										{shown.options.map((option) => {
												const optionFace = optionCard(catalog, option);
												const thumb = optionFace && cardArt(catalog, optionFace);
												return (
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
												onFocus={() => setFocusedId(option.id)}
													onMouseEnter={() => setFocusedId(option.id)}
											>
												{thumb?.image && (
													<ThumbImage src={thumb.image} alt="" aria-hidden="true" boxSize="8" rounded="sm" objectFit="cover" objectPosition={`center ${thumb.focusY ?? 50}%`} flexShrink={0} />
												)}
												{optionLabel(option, lang)}
											</Button>
											);
										})}
										{deadline !== undefined && (
											<Countdown deadline={deadline} lang={lang} pick={shown.options.some((option) => option.id === "skip") ? undefined : shown.options[0] && optionLabel(shown.options[0], lang)} />
										)}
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
