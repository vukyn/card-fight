"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Spinner, Stack, Text } from "@chakra-ui/react";
import { CoinToss, ConfirmDialog, DecisionDialog, DuelTable, GraveyardDialog, OpeningDialog, RevealOverlay } from "@/components/duel";
import { HowToPlayDialog } from "@/components/help";
import { ChatPanel } from "@/components/panel";
import { SettingsDialog } from "@/components/settings";
import { getCards, getCounters, getFactions, getKeywords, getTags } from "@/apis";
import { ARROW_MS, FIELD_SLOTS } from "@/consts";
import { duelKeysEnabled, shortcutShown, useDuelCursor, useDuelKeys, useLocale, useMatch, useSettings, type DuelShortcut, type UseMatchDeps } from "@/hooks";
import type { Action, CardInfo, CounterKindInfo, Faction, Keyword, PlayerId, Tag } from "@/types";
import { battleDestroyLine, boardEffects, chatInputLock, isSkipOnlyChainWindow, localizeEvents, localizeView, openingFrom, replayMarks, toTableProps, type BoardEffect, type LocaleContext, type Step } from "@/utils";

export interface DuelPageProps {
	matchId: string;
	/** Back to the start screen; `force` when the player agreed to drop an unfinished match. */
	onLeave: (options: { force: boolean }) => void;
	/** Fakes for stories: the socket factory, the card catalogue and the replay pace. */
	deps?: UseMatchDeps & {
		getCards?: () => Promise<Record<string, CardInfo>>;
		getKeywords?: () => Promise<Keyword[]>;
		getFactions?: () => Promise<Faction[]>;
		getTags?: () => Promise<Tag[]>;
		getCounters?: () => Promise<CounterKindInfo[]>;
	};
}

const SHORTCUT_ACTION: Partial<Record<DuelShortcut, Action["type"]>> = { B: "to_battle", E: "end_battle", T: "end_turn" };

const NO_LEGAL: Action[] = [];
const NO_EFFECTS: BoardEffect[] = [];

/** A replay step with its cards (entries, view, the view before it) in the language settings; the same step when nothing changes. */
function localizeStep(step: Step, ctx: LocaleContext): Step {
	const entries = localizeEvents(step.entries, ctx);
	const view = localizeView(step.view, ctx);
	const before = step.before && localizeView(step.before, ctx);
	if (entries === step.entries && view === step.view && before === step.before) return step;
	return { ...step, entries, view, ...(before && { before }) };
}

/** True for `ms` after `key` last changed. */
function useFresh(key: unknown, ms: number): boolean {
	const [stale, setStale] = useState<unknown>(undefined);
	useEffect(() => {
		if (key === undefined) return;
		const timer = setTimeout(() => setStale(key), ms);
		return () => clearTimeout(timer);
	}, [key, ms]);
	return key !== undefined && stale !== key;
}

/** The duel screen bound to one live match. */
export function DuelPage({ matchId, onLeave, deps }: DuelPageProps) {
	// The notices and confirms follow the interface language; the hook re-renders the page when it changes.
	const { t } = useTranslation();
	const loadCards = deps?.getCards ?? getCards;
	const [catalog, setCatalog] = useState<Record<string, CardInfo>>({});
	useEffect(() => {
		let alive = true;
		// Without the catalogue the cards still render, from the names in the view.
		loadCards().then((cards) => alive && typeof cards === "object" && cards !== null && setCatalog(cards), () => undefined);
		return () => {
			alive = false;
		};
	}, [loadCards]);

	const loadKeywords = deps?.getKeywords ?? getKeywords;
	const [rawKeywords, setKeywords] = useState<Keyword[]>();
	useEffect(() => {
		let alive = true;
		// Without the keywords effects show their body only.
		loadKeywords().then((list) => alive && setKeywords(list), () => undefined);
		return () => {
			alive = false;
		};
	}, [loadKeywords]);

	const loadFactions = deps?.getFactions ?? getFactions;
	const [rawFactions, setFactions] = useState<Faction[]>();
	useEffect(() => {
		let alive = true;
		// Without the factions the detail's `Phe` line shows the id.
		loadFactions().then((list) => alive && Array.isArray(list) && setFactions(list), () => undefined);
		return () => {
			alive = false;
		};
	}, [loadFactions]);

	const loadTags = deps?.getTags ?? getTags;
	const [rawTags, setTags] = useState<Tag[]>();
	useEffect(() => {
		let alive = true;
		// Without the tags the detail's `Nhóm` line shows the ids.
		loadTags().then((list) => alive && Array.isArray(list) && setTags(list), () => undefined);
		return () => {
			alive = false;
		};
	}, [loadTags]);

	const loadCounters = deps?.getCounters ?? getCounters;
	const [counters, setCounters] = useState<CounterKindInfo[]>();
	useEffect(() => {
		let alive = true;
		// Without the counter kinds the counter labels stay as the server sent them.
		loadCounters().then((list) => alive && Array.isArray(list) && setCounters(list), () => undefined);
		return () => {
			alive = false;
		};
	}, [loadCounters]);

	// Cards, keywords, factions and counters follow the language settings; `legal` and the agent's text do not.
	const { keywords, factions, tags, ctx, cards: shownCatalog } = useLocale(catalog, rawKeywords, rawFactions, counters, rawTags);

	const { state, play, restart, sendChat, setChatEnabled, link, gone, replay } = useMatch(matchId, deps);
	const shownView = replay.shown.view;
	const shownLog = replay.shown.log;
	const view = useMemo(() => shownView && localizeView(shownView, ctx), [shownView, ctx]);
	const log = useMemo(() => localizeEvents(shownLog, ctx), [shownLog, ctx]);
	// While Claude's moves are still being shown, the server's latest `legal` is already empty
	// (it is Claude's turn); the shown one is stale, so nothing on the table may act on it.
	const legal = replay.replaying ? NO_LEGAL : replay.shown.legal;
	const { cursor, step, point } = useDuelCursor(view, legal);
	const [logMode, setLogMode] = useState(false);
	const [confirmNew, setConfirmNew] = useState(false);
	// RUL-023: the concede confirm (`Q`, or `Đầu hàng` in the side panel), open only while the server says the seat may concede.
	const [confirmConcede, setConfirmConcede] = useState(false);
	const canConcede = view?.can_concede === true && !gone;
	// The rules guide (`H`, or `Cách chơi` in the side panel); the duel keys are off while it is open.
	const [help, setHelp] = useState(false);
	// The settings (`S`, or `Cài đặt` in the side panel); the duel keys are off while it is open.
	const { settings, persisted, update: updateSettings } = useSettings();
	const panels = settings.panels;
	const [settingsOpen, setSettingsOpen] = useState(false);
	const openSettings = () => {
		// The log could be hidden from the dialog, and log mode would then hold a keyboard with no log.
		setLogMode(false);
		setSettingsOpen(true);
	};
	// Whose graveyard is open (`G` opens yours, a click on a pile either); the duel keys are off while it is.
	const [graveyard, setGraveyard] = useState<"me" | "opponent">();
	// The last owner shown, so the title does not flip while the dialog animates closed.
	const [lastGraveyardOwner, setLastGraveyardOwner] = useState<"me" | "opponent">("me");
	const openGraveyard = (owner: "me" | "opponent") => {
		setLastGraveyardOwner(owner);
		setGraveyard(owner);
	};
	// Focus target after the "Ván mới" dialog closes: the table, not the panel button, whose
	// native Enter would reopen the dialog.
	const tableRef = useRef<HTMLDivElement>(null);
	// `C` focuses it; Esc there gives the keyboard back to the table.
	const chatInputRef = useRef<HTMLInputElement>(null);
	const arrowFresh = useFresh(replay.current, ARROW_MS);
	// Your decision on a card effect opens only once the replay has shown the move that caused it.
	const decision = view?.decision;
	const myOpenDecision = decision && !replay.replaying && !view.over && decision.decider === view.you ? decision : undefined;
	// RUL-030: a chain window with only `Bỏ qua` is never shown. The server answers it inside the play that
	// opened it, so a state message should never hold one; this is only a fallback, sent once per window,
	// keyed on the seq of the window's `decision open` event (a later state copy of the same window is
	// another object, so object identity would send a second skip).
	const autoSkip = isSkipOnlyChainWindow(myOpenDecision);
	const myDecision = autoSkip ? undefined : myOpenDecision;
	const autoSkipKey = autoSkip ? ([...log].reverse().find((e) => e.type === "decision" && e.detail === "open" && e.player === view?.you)?.seq ?? -1) : undefined;
	const autoSkipped = useRef<number | undefined>(undefined);
	useEffect(() => {
		if (autoSkipKey === undefined || autoSkipped.current === autoSkipKey) return;
		const action = legal.find((entry) => entry.id === "choose:skip");
		if (!action) return;
		autoSkipped.current = autoSkipKey;
		play(action.id);
	}, [autoSkipKey, legal, play]);
	// The dialog takes the keyboard, so an open log would leave it dead once the dialog closes.
	const decisionOpen = myDecision !== undefined;
	// A decision takes the keyboard, so it wins over a graveyard left open.
	const graveyardOpen = graveyard !== undefined && !decisionOpen;
	// The coin toss: shown from a snapshot without an `order` until it is done (after your choice,
	// or once Claude's has shown). A first snapshot that already holds the order never opens it.
	const opening = view ? openingFrom(view, log) : undefined;
	const [openingState, setOpeningState] = useState<"unknown" | "live" | "done">("unknown");
	if (view && openingState === "unknown") setOpeningState(opening && !opening.order ? "live" : "done");
	const canChooseOrder = view?.phase === "setup" && legal.some((entry) => entry.type === "order");
	// The `legal` your choice was sent against. A new legal still offering `order:*` (a fresh
	// snapshot after the socket dropped the choice) opens the choice again.
	const [orderSentWith, setOrderSentWith] = useState<Action[]>();
	const choiceLost = openingState === "done" && canChooseOrder && legal !== orderSentWith;
	const openingOpen = opening !== undefined && (openingState === "live" || choiceLost);
	// The opening redraw (RUL-027) asks once the coin toss is over; `actor` is not reliable in this step, so it reads `opening` and `legal`.
	const redrawOpen = view?.opening !== undefined && !view.opening.decided && !openingOpen && !replay.replaying && legal.some((entry) => entry.type === "opening");
	const [decisionWasOpen, setDecisionWasOpen] = useState(false);
	if (decisionOpen !== decisionWasOpen) {
		setDecisionWasOpen(decisionOpen);
		if (decisionOpen) {
			setLogMode(false);
			setGraveyard(undefined);
			setSettingsOpen(false);
		}
	}
	// One effects array per applied step (by reference), so each step plays once. Claude's
	// attack arrows keep their own path (`replayMarks`, with its ring); yours come from here.
	const you = view?.you;
	// The cards in them follow the language settings as they were when the step applied: a later language switch (or
	// a late catalogue) must not make a new array, which would play the step again.
	const lastApplied = replay.lastApplied;
	const [effectsOf, setEffectsOf] = useState<{ step: Step | undefined; you: PlayerId | undefined; effects: BoardEffect[] }>({ step: undefined, you: undefined, effects: NO_EFFECTS });
	let effects = effectsOf.effects;
	if (effectsOf.step !== lastApplied || effectsOf.you !== you) {
		effects =
			lastApplied && you !== undefined
				? boardEffects(localizeStep(lastApplied, ctx), you).filter((effect) => effect.kind !== "arrow" || effect.from.row === "myField")
				: NO_EFFECTS;
		setEffectsOf({ step: lastApplied, you, effects });
	}

	useDuelKeys(
		{
			onCursor(event) {
				const send = step(event);
				if (send) play(send);
			},
			onShortcut(key) {
				// `L` / `C` do nothing while the settings hide the log / the chat.
				if (!shortcutShown(key, panels)) return;
				if (key === "L") return setLogMode(true);
				if (key === "H") return setHelp(true);
				if (key === "S") return openSettings();
				if (key === "Q") {
					setLogMode(false);
					return canConcede ? setConfirmConcede(true) : undefined;
				}
				if (key === "G") {
					setLogMode(false);
					return openGraveyard("me");
				}
				// A locked input stays focusable (so typing into it never falls through to the table),
				// so `C` must not move the keyboard there while it is locked.
				if (key === "C") return chatInputLock(state.chatStatus) === undefined ? chatInputRef.current?.focus() : undefined;
				if (key === "Space") return replay.skip();
				const type = SHORTCUT_ACTION[key];
				const action = legal.find((entry) => entry.type === type);
				if (action) play(action.id);
			},
		},
		duelKeysEnabled({ ready: view !== undefined, gone, confirmOpen: confirmNew || confirmConcede, logMode, decisionOpen: myDecision !== undefined || redrawOpen, graveyardOpen, openingOpen, settingsOpen }) && !help,
	);

	// The log owns the keyboard: arrows scroll it natively (it has focus), Esc returns.
	useEffect(() => {
		if (!logMode) return;
		const onKeyDown = (event: KeyboardEvent) => {
			// A click into the chat input leaves log mode on; its typing is not a log key.
			if (event.target === chatInputRef.current) return;
			if (event.key === "Escape" || event.key.toUpperCase() === "L") {
				event.preventDefault();
				setLogMode(false);
			}
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [logMode]);

	if (gone) {
		return (
			<Notice title={t("duel.page.goneTitle")}>
				<Text color="panel.muted" fontSize="sm">
					{t("duel.page.goneBody", { matchId })}
				</Text>
				<Button autoFocus alignSelf="center" bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} onClick={() => onLeave({ force: false })}>
					{t("duel.page.back")}
				</Button>
			</Notice>
		);
	}

	if (!view || !cursor) {
		return (
			<Notice title={t("duel.page.loading")}>
				<Spinner alignSelf="center" color="cursor.ring" />
				{link === "reconnecting" && <LinkBanner />}
			</Notice>
		);
	}

	const marks = replay.current ? replayMarks(localizeStep(replay.current, ctx)) : undefined;
	// A trap window answers the attack declared last, or (Khi đối thủ Triệu hồi thường, EFX-033) the last summon.
	const answered = myDecision?.trigger === "opp_summon" ? "summon" : "declare";
	const declare = myDecision?.window === "trap" ? [...log].reverse().find((entry) => entry.type === answered) : undefined;
	const battleLine = myDecision?.window === "trap" && myDecision.trigger === "ally_battle_destroyed" ? battleDestroyLine(log, myDecision.decider) : undefined;
	const agent = state.agent ?? { state: "running" as const, exit_code: 0 };

	return (
		<Box ref={tableRef} data-duel-root tabIndex={-1} position="relative" outline="none">
			<DuelTable
				view={view}
				legal={legal}
				catalog={catalog}
				keywords={keywords}
				counterKinds={counters}
				factions={factions}
				tags={tags}
				fieldSlots={FIELD_SLOTS}
				{...toTableProps(cursor)}
				replay={marks && { ...marks, from: arrowFresh ? marks.from : undefined, to: arrowFresh ? marks.to : undefined }}
				replaying={replay.replaying}
				effects={effects}
				log={log}
				agent={agent}
				agentItems={state.agentItems}
				chat={
					<ChatPanel
						lines={state.chat}
						status={state.chatStatus}
						onSend={sendChat}
						onToggle={setChatEnabled}
						inputRef={chatInputRef}
						onEscape={() => tableRef.current?.focus()}
					/>
				}
				logFocused={logMode}
				onPointer={(target) => {
					setLogMode(false);
					const send = point(target);
					if (send) play(send);
				}}
				onRestart={agent.state === "stopped" ? restart : undefined}
				onNewGame={() => (view.over ? onLeave({ force: false }) : setConfirmNew(true))}
				onHelp={() => setHelp(true)}
				onSettings={openSettings}
				onConcede={canConcede ? () => setConfirmConcede(true) : undefined}
				panels={panels}
				onOpenGraveyard={(owner) => {
					setLogMode(false);
					openGraveyard(owner);
				}}
			/>
			{(link === "reconnecting" || state.error) && (
				<Stack position="fixed" top="3" left="50%" transform="translateX(-50%)" zIndex="toast" gap="2" align="center">
					{link === "reconnecting" && <LinkBanner />}
					{state.error && (
						<Text role="alert" px="4" py="1.5" rounded="full" bg="panel.bg" borderWidth="1px" borderColor="stat.atk" color="panel.fg" fontSize="sm">
							{state.error}
						</Text>
					)}
				</Stack>
			)}
			{openingOpen && (
				<CoinToss
					opening={opening}
					canChoose={canChooseOrder}
					skipFlip={choiceLost}
					onChoose={(order) => {
						// Only what the server offers is sent.
						const action = legal.find((entry) => entry.id === `order:${order}`);
						if (!action) return;
						setOrderSentWith(legal);
						play(action.id);
					}}
					onDone={() => {
						setOpeningState("done");
						tableRef.current?.focus();
					}}
				/>
			)}
			<OpeningDialog
				open={redrawOpen}
				legal={legal}
				hand={view.me.hand ?? []}
				catalog={shownCatalog}
				keywords={keywords}
				factions={factions}
				deadline={redrawOpen ? state.decisionDeadline : undefined}
				onChoose={(choice) => {
					// Only what the server offers is sent.
					if (legal.some((entry) => entry.id === choice)) play(choice);
				}}
				finalFocusEl={() => tableRef.current}
			/>
			<RevealOverlay me={view.me} opponent={view.opponent} catalog={catalog} />
			<DecisionDialog
				decision={myDecision}
				catalog={shownCatalog}
				keywords={keywords}
				factions={factions}
				tags={tags}
				onChoose={(id) => {
					// Only what the server offers is sent; an option without its legal action does nothing.
					const action = legal.find((entry) => entry.id === `choose:${id}`);
					if (action) play(action.id);
				}}
				finalFocusEl={() => tableRef.current}
				declare={declare}
				battleLine={battleLine}
				deadline={myDecision ? state.decisionDeadline : undefined}
				spells={view.me.spells}
				chain={view.chain}
			/>
			<GraveyardDialog
				open={graveyardOpen}
				owner={graveyard ?? lastGraveyardOwner}
				cards={(graveyard ?? lastGraveyardOwner) === "opponent" ? view.opponent.discard : view.me.discard}
				legal={legal}
				keywords={keywords}
				factions={factions}
				tags={tags}
				onActivate={(id) => {
					// Only what the server offers is sent.
					if (legal.some((entry) => entry.id === id)) play(id);
				}}
				onClose={() => setGraveyard(undefined)}
				finalFocusEl={() => tableRef.current}
			/>
			<ConfirmDialog
				open={confirmNew}
				title={t("duel.page.confirmNew.title")}
				body={t("duel.page.confirmNew.body")}
				confirmLabel={t("duel.page.confirmNew.confirm")}
				onConfirm={() => {
					setConfirmNew(false);
					onLeave({ force: true });
				}}
				onCancel={() => setConfirmNew(false)}
				finalFocusEl={() => tableRef.current}
			/>
			<ConfirmDialog
				open={confirmConcede && canConcede}
				title={t("duel.page.confirmConcede.title")}
				body={t("duel.page.confirmConcede.body")}
				confirmLabel={t("duel.page.confirmConcede.confirm")}
				onConfirm={() => {
					setConfirmConcede(false);
					play("concede");
				}}
				onCancel={() => setConfirmConcede(false)}
				finalFocusEl={() => tableRef.current}
			/>
			{/* The rules guide stays Vietnamese: it gets the server's keywords, not the localized ones. */}
			<HowToPlayDialog open={help} onClose={() => setHelp(false)} catalog={catalog} keywords={rawKeywords} finalFocusEl={() => tableRef.current} />
			{/* The form localizes its preview itself, so it gets the server's keywords. */}
			<SettingsDialog
				open={settingsOpen}
				onClose={() => setSettingsOpen(false)}
				settings={settings}
				onChange={updateSettings}
				persisted={persisted}
				catalog={catalog}
				keywords={rawKeywords}
				finalFocusEl={() => tableRef.current}
			/>
		</Box>
	);
}

function LinkBanner() {
	const { t } = useTranslation();
	return (
		<Text role="status" data-link="reconnecting" px="4" py="1.5" rounded="full" bg="cursor.ring" color="cursor.ink" fontWeight="700" fontSize="sm">
			{t("duel.page.reconnecting")}
		</Text>
	);
}

function Notice({ title, children }: { title: string; children: ReactNode }) {
	return (
		<Flex
			as="main"
			aria-label={title}
			minH="100dvh"
			align="center"
			justify="center"
			px="4"
			color="panel.fg"
			bgImage="radial-gradient(ellipse at center, {colors.table.felt} 0%, {colors.table.feltEdge} 100%)"
		>
			<Stack gap="4" maxW="md" p="8" rounded="2xl" bg="panel.bg" borderWidth="1px" borderColor="table.zoneLine" textAlign="center">
				<Text as="h1" fontSize="xl" fontWeight="800">
					{title}
				</Text>
				{children}
			</Stack>
		</Flex>
	);
}
