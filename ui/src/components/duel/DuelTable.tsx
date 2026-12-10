import { useEffect, useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import { Box, Button, Flex, Grid, HStack, Kbd, Text } from "@chakra-ui/react";
import { LuFlag, LuSettings } from "react-icons/lu";
import type { Action, AgentItem, AgentState, AgentStatus, Card, CardInfo, Counter, CounterKindInfo, Faction, GameEvent, Keyword, PlayerView, Tag } from "@/types";
import { ActionMenu, EnvZone, FieldRow, Hand, PhaseBar, PileZone, PlayerStrip, ReplayArrow, SpellRow, WaterLevel, type PhaseButton } from "@/components/board";
import { AgentPanel, CardDetail, GameLog, ReasonBubble, SidePanel } from "@/components/panel";
import { SPELL_SLOTS } from "@/consts";
import { useDrawsInFlight, useOptionLabels, useReducedMotion, useSettings } from "@/hooks";
import { DEFAULT_SETTINGS, keywordLabel, type Lang, attackLockNote, cardArt, continuousNote, equippedUnit, equipsOn, costParts, costSuffix, describeEvent, effectiveFlying, effectiveTaunt, effectiveUndying, negatedNote, negatedCard, handArrivals, modNotes, sideLockNote, unitBonus, unitDefBonus, type BoardEffect, type PanelId } from "@/utils";
import { ANCHOR } from "./anchors";
import { ChainStrip } from "./ChainStrip";
import { EffectsLayer } from "./EffectsLayer";

/**
 * One stop of the keyboard cursor: a row of the table and a position in it. `oppHp` is the
 * opponent's HP box, the stop of a direct attack (its `idx` is always 0). `mySpells` / `oppSpells`
 * are a side's Phép/Bẫy zones (idx 0-2), `myEnv` / `oppEnv` its environment zone (idx 0).
 */
export type CursorPos = {
	row: "hand" | "myField" | "oppField" | "oppHp" | "buttons" | "mySpells" | "oppSpells" | "myEnv" | "oppEnv";
	idx: number;
};

/** The spell rows of the cursor: a side's Phép/Bẫy slots (idx 0-2) and its environment zone (idx 0). */
export type SpellRow = Extract<CursorPos["row"], "mySpells" | "oppSpells" | "myEnv" | "oppEnv">;

/** What a click on the table landed on: a cursor stop, or a row of the open action menu. */
export type TablePointer = CursorPos | { row: "menu"; idx: number };

export interface DuelTableProps {
	view: PlayerView;
	/** The only source of what can be done; the table never derives a move itself. */
	legal: Action[];
	catalog: Record<string, CardInfo>;
	/** Effect keywords for the detail panel and the log; without them effects show their body only. */
	keywords?: Keyword[];
	/** Counter kinds, for the counter lines of the log. */
	counterKinds?: CounterKindInfo[];
	/** Faction catalogue for the detail panel's `Phe` line. */
	factions?: Faction[];
	/** Tag catalogue for the detail's `Nhóm` line. */
	tags?: Tag[];
	/** Monster slots per side; comes from the ruleset, default 3. */
	fieldSlots?: number;
	cursor?: CursorPos;
	/** The open action menu, already filtered to the card under the cursor. */
	menu?: { actions: Action[]; focusedIdx: number; stancePick?: boolean };
	/**
	 * Picking a target for an attack: your attacker, the opponent slots it may hit, and whether
	 * a direct attack on the opponent's HP is legal (copied from `legal`, never inferred).
	 */
	targeting?: { attackerIdx: number; targetIdxs: number[]; direct?: boolean };
	/**
	 * Picking the slot a summon lands in: your empty slots it may take (slot ids, copied from the
	 * `field_idx` of the legal summons, never inferred).
	 */
	slotPicking?: { slots: number[]; handIdx: number; stance: string; chosen?: number[]; opponent?: true };
	/**
	 * Choosing the monsters a summon sacrifices: how many (`need`), which ones may be picked and
	 * which already are (slot ids from the legal summons, never inferred).
	 */
	sacrificing?: { need: number; candidates: number[]; chosen: number[]; handIdx: number; stance: string; opponent?: true };
	/**
	 * Picking the monster an equip spell goes on: your monsters its legal casts name (slot ids from
	 * the `field_idx` of the legal casts, never inferred).
	 */
	equipping?: { handIdx: number; slots: number[]; opponent?: boolean };
	/** View mode: the cursor only inspects cards, so the table says so instead of offering actions. */
	viewing?: boolean;
	/**
	 * One step of Claude's replayed turn: its agent move (the bubble shows it and its reason;
	 * absent, the bubble falls back to the log), the card it used and where its move points.
	 */
	replay?: { event?: GameEvent; usedCard?: Card; from?: CursorPos; to?: CursorPos | "hp" };
	/**
	 * Effects of the step just applied (hits, destroys, draws, summons, your attack's arrow); a
	 * new array plays once over the table. They never hold the keyboard back.
	 */
	effects?: BoardEffect[];
	/** Overrides the OS `prefers-reduced-motion` for the effects (stories). */
	reducedMotion?: boolean;
	/**
	 * Events already shown. While a turn is replayed it must hold only the entries replayed so
	 * far, never the ones still to come (phase 2 contract).
	 */
	log: GameEvent[];
	agent: AgentState;
	agentItems: AgentItem[];
	/** The banter chat panel, placed in the side panel under the agent. */
	chat?: ReactNode;
	/** Card shown in the detail panel; defaults to the hovered card, then the card under the cursor. */
	detail?: Card;
	/** Whether Claude's moves are still being replayed; defaults to `replay !== undefined`. */
	replaying?: boolean;
	/** The keyboard is in the log (`L`): the log takes DOM focus and draws its ring. */
	logFocused?: boolean;
	/**
	 * A click on a card, slot, HP box, phase button or menu row. One delegated listener on the
	 * table root reads the `data-*` attributes the board already renders.
	 */
	onPointer?: (target: TablePointer) => void;
	onRestart?: () => void;
	/** `Ván mới` in the side panel's action row. */
	onNewGame?: () => void;
	/** Opens the rules guide (`Cách chơi` in the side panel's action row). */
	onHelp?: () => void;
	/** Opens the settings (`Cài đặt` in the side panel's action row, also the `S` key). */
	onSettings?: () => void;
	/** Opens the concede confirm (`Đầu hàng` in the side panel's action row, also the `Q` key; RUL-023); absent while the seat may not concede. */
	onConcede?: () => void;
	/** Which side-panel blocks are shown (the settings); default all. The card detail is always shown. */
	panels?: Record<PanelId, boolean>;
	/** A click on a graveyard pile: opens that player's graveyard viewer. */
	onOpenGraveyard?: (owner: "me" | "opponent") => void;
}

/**
 * The side panel's always-visible top row: `Cách chơi`, `Ván mới` and `Cài đặt`, each shown when its
 * handler is given. It sits outside every block the settings can hide, so the three stay reachable.
 */
function PanelActions({ onHelp, onNewGame, onSettings, onConcede }: { onHelp?: () => void; onNewGame?: () => void; onSettings?: () => void; onConcede?: () => void }) {
	const { t } = useTranslation();
	if (!onHelp && !onNewGame && !onSettings && !onConcede) return null;
	return (
		<HStack gap="1" justify="flex-end">
			{onConcede && (
				<Button size="xs" variant="outline" colorPalette="red" onClick={onConcede} aria-keyshortcuts="Q" data-concede>
					<LuFlag aria-hidden />
					{t("duel.actions.concede")}
				</Button>
			)}
			{onHelp && (
				<Button size="xs" variant="outline" colorPalette="gray" onClick={onHelp} aria-keyshortcuts="H">
					{t("duel.actions.howTo")}
				</Button>
			)}
			{onNewGame && (
				<Button size="xs" variant="outline" colorPalette="gray" onClick={onNewGame}>
					{t("duel.actions.newMatch")}
				</Button>
			)}
			{onSettings && (
				<Button size="xs" variant="outline" colorPalette="gray" onClick={onSettings} aria-keyshortcuts="S">
					<LuSettings aria-hidden />
					{t("duel.actions.settings")}
				</Button>
			)}
		</HStack>
	);
}

/** Phase buttons in display order; `type` is matched against `legal`, never inferred. */
const PHASE_BUTTONS: { key: string; label: "duel.action.toBattle" | "duel.action.endBattle" | "duel.action.endTurn"; type: Action["type"] }[] = [
	{ key: "B", label: "duel.action.toBattle", type: "to_battle" },
	{ key: "E", label: "duel.action.endBattle", type: "end_battle" },
	{ key: "T", label: "duel.action.endTurn", type: "end_turn" },
];

/**
 * Gap between a side's columns (pile, environment, monsters, pile), the same as between monster slots:
 * five slots plus the environment zone and both piles must still fit a 1280px screen.
 */
const SIDE_GAP = "3";

const AGENT_DOT: Record<AgentStatus, string> = {
	running: "agent.running",
	stopped: "stat.atk",
	done: "panel.muted",
};

/** A translated string with `<k>Key</k>` spans drawn as key caps: the whole sentence stays one key in each language. */
function Keys({ text }: { text: string }) {
	return (
		<>
			{text.split(/(<k>.*?<\/k>)/).map((part, index) => {
				const key = /^<k>(.*)<\/k>$/.exec(part);
				return key ? (
					<Kbd key={index} size="sm">
						{key[1]}
					</Kbd>
				) : (
					part
				);
			})}
		</>
	);
}

/** CSS selector of the element a cursor position (or your HP box) stands for. */
function anchorSelector(pos: CursorPos | "hp"): string {
	if (pos === "hp") return ANCHOR.hp("me");
	switch (pos.row) {
		case "hand":
			return `[data-region="hand"] [data-hand-idx="${pos.idx}"]`;
		case "myField":
		case "oppField":
			return ANCHOR.field(pos.row, pos.idx);
		case "mySpells":
		case "oppSpells":
		case "myEnv":
		case "oppEnv":
			return ANCHOR.spell(pos.row, pos.idx);
		case "oppHp":
			return ANCHOR.hp("opponent");
		case "buttons":
			return `[data-who="me"] button[data-key="${PHASE_BUTTONS[pos.idx]?.key ?? ""}"]`;
	}
}

const SPELL_REGIONS = new Set<string>(["mySpells", "oppSpells", "myEnv", "oppEnv"]);

/** The cursor stop (or menu row) a DOM event target sits in, read from the board's `data-*` attributes. */
function pointerTarget(target: EventTarget | null, menu?: { actions: Action[] }): TablePointer | undefined {
	if (!(target instanceof Element)) return undefined;
	const option = target.closest("[data-action]");
	if (option) {
		const idx = menu?.actions.findIndex((action) => action.id === option.getAttribute("data-action")) ?? -1;
		return idx >= 0 ? { row: "menu", idx } : undefined;
	}
	const handCard = target.closest('[data-region="hand"] [data-hand-idx]');
	if (handCard) return { row: "hand", idx: Number(handCard.getAttribute("data-hand-idx")) };
	const spellZone = target.closest("[data-spell-zone]");
	const spellRegion = spellZone?.closest("[data-region]")?.getAttribute("data-region");
	if (spellZone && SPELL_REGIONS.has(spellRegion ?? "")) return { row: spellRegion as SpellRow, idx: Number(spellZone.getAttribute("data-spell-zone")) };
	const zone = target.closest("[data-zone]");
	const region = zone?.closest("[data-region]")?.getAttribute("data-region");
	if (zone && (region === "myField" || region === "oppField")) return { row: region, idx: Number(zone.getAttribute("data-zone")) };
	if (target.closest('[data-who="opponent"] [data-hp]')) return { row: "oppHp", idx: 0 };
	const button = target.closest('[data-who="me"] button[data-key]');
	if (button) {
		const idx = PHASE_BUTTONS.findIndex((entry) => entry.key === button.getAttribute("data-key"));
		return idx >= 0 ? { row: "buttons", idx } : undefined;
	}
	return undefined;
}

/** Keys the duel keyboard acts on; pressing one hands the detail panel back to the cursor. */
const TABLE_KEYS = new Set(["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Enter", "Escape", " ", "b", "e", "t", "k", "l", "v"]);

/**
 * The card under the mouse, for the detail panel. The most recent input wins: a table key
 * clears it (the keyboard cursor shows again), a later pointer move over a card sets it again.
 * It only changes when the hovered stop does, not on every element crossing.
 */
function useHovered(): [CursorPos | undefined, (next: CursorPos | undefined) => void] {
	const [hovered, setHovered] = useState<CursorPos>();
	const update = (next: CursorPos | undefined) =>
		setHovered((previous) => (previous?.row === next?.row && previous?.idx === next?.idx ? previous : next));
	useEffect(() => {
		const onKeyDown = (event: KeyboardEvent) => {
			// Typing in a form field (the chat input) is not a table key.
			if (event.target instanceof HTMLElement && ["INPUT", "TEXTAREA"].includes(event.target.tagName)) return;
			if (TABLE_KEYS.has(event.key.length === 1 ? event.key.toLowerCase() : event.key)) setHovered(undefined);
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, []);
	return [hovered, update];
}

type Rects = Record<string, DOMRect | undefined>;

/**
 * Viewport boxes of named elements inside `root`, for the fixed overlays (arrow, rings, menu).
 * Re-measured after layout, on resize, scroll, font load and the end of a CSS transition.
 */
function useAnchorRects(root: RefObject<HTMLElement | null>, selectors: Record<string, string | undefined>): Rects {
	const key = JSON.stringify(selectors);
	const [rects, setRects] = useState<Rects>({});

	useLayoutEffect(() => {
		const element = root.current;
		if (!element) return;
		const wanted = JSON.parse(key) as Record<string, string | undefined>;
		let frame = 0;
		let alive = true;
		const measure = () => {
			const next: Rects = { root: element.getBoundingClientRect() };
			for (const [name, selector] of Object.entries(wanted)) {
				const found = selector ? element.querySelector(selector) : null;
				next[name] = found?.getBoundingClientRect();
			}
			setRects(next);
		};
		const schedule = () => {
			cancelAnimationFrame(frame);
			frame = requestAnimationFrame(measure);
		};
		schedule();
		const observer = new ResizeObserver(schedule);
		observer.observe(element);
		window.addEventListener("resize", schedule);
		window.addEventListener("scroll", schedule, true);
		element.addEventListener("transitionend", schedule);
		document.fonts?.ready.then(() => alive && schedule());
		return () => {
			alive = false;
			cancelAnimationFrame(frame);
			observer.disconnect();
			window.removeEventListener("resize", schedule);
			window.removeEventListener("scroll", schedule, true);
			element.removeEventListener("transitionend", schedule);
		};
	}, [root, key]);

	return rects;
}

/** A ring drawn over a measured box; purely decorative. */
function Ring({ rect, color, dashed = false }: { rect: DOMRect; color: string; dashed?: boolean }) {
	return (
		<Box
			aria-hidden
			position="fixed"
			left={`${rect.left - 4}px`}
			top={`${rect.top - 4}px`}
			w={`${rect.width + 8}px`}
			h={`${rect.height + 8}px`}
			rounded="xl"
			borderWidth="3px"
			borderStyle={dashed ? "dashed" : "solid"}
			borderColor={color}
			boxShadow={`0 0 18px {colors.${color}}`}
			pointerEvents="none"
			zIndex="docked"
		/>
	);
}

/** What the notes of `cardAt` word: the interface language through `t`, and the served terms through the localized catalogues. */
type NoteContext = { t: TFunction; keywords?: Keyword[]; factions?: Faction[]; textLang?: Lang };

/** The card a cursor position points at, read straight from the view. */
function cardAt(view: PlayerView, cursor: CursorPos | undefined, { t, keywords, factions, textLang }: NoteContext): { card?: Card; note?: string; atkBonus?: number; defBonus?: number; counters?: Counter[]; extraAttacks?: number } {
	if (!cursor) return {};
	if (cursor.row === "hand") return { card: view.me.hand?.[cursor.idx] };
	if (cursor.row === "buttons" || cursor.row === "oppHp") return {};
	const side = cursor.row === "myField" || cursor.row === "mySpells" || cursor.row === "myEnv" ? view.me : view.opponent;
	const otherSide = side === view.me ? view.opponent : view.me;
	if (cursor.row === "myEnv" || cursor.row === "oppEnv") return side.env ? { card: side.env, note: t("duel.table.note.env") } : {};
	if (cursor.row === "mySpells" || cursor.row === "oppSpells") {
		const zone = side.spells[cursor.idx];
		if (!zone) return {};
		// The opponent's face-down card is blank: nothing to show. Your own shows, marked face down.
		if (zone.face_down) return cursor.row === "oppSpells" ? {} : { card: zone.card, note: t("duel.table.note.faceDown") };
		if (zone.equip_to < 0) return { card: zone.card, note: continuousNote(zone, t), counters: zone.counters };
		const monster = equippedUnit(zone, side, otherSide);
		const slot = zone.equip_to + 1;
		const name = monster?.card.name ?? "";
		const note = zone.equip_opp
			? monster
				? t("duel.table.note.equipToOtherNamed", { slot, name })
				: t("duel.table.note.equipToOther", { slot })
			: monster
				? t("duel.table.note.equipToNamed", { slot, name })
				: t("duel.table.note.equipTo", { slot });
		return { card: zone.card, note };
	}
	const unit = side.field[cursor.idx];
	if (!unit) return {};
	const parts: string[] = [unit.stance === "attack" ? t("duel.table.note.stanceAttack") : t("duel.table.note.stanceDefense")];
	const equips = equipsOn(side.spells, otherSide.spells, cursor.idx);
	if (equips.length > 0) parts.push(t("duel.board.equips", { names: equips.map((equip) => (equip.opp ? t("duel.board.equipOther", { name: equip.name }) : equip.name)).join(", ") }));
	if (unit.foreign) parts.push(side === view.me ? t("duel.board.foreignOnMine") : t("duel.board.foreignOnOpponent"));
	if (unit.material) parts.push(t("duel.table.note.material", { name: unit.material.name, atk: unit.material.atk, def: unit.material.def }));
	if (unit.attacked) parts.push(unit.extra_attacks ? t("duel.table.note.attackedExtra", { count: unit.extra_attacks }) : t("duel.table.note.attacked"));
	const lockNote = attackLockNote(unit, t, factions);
	if (lockNote) parts.push(lockNote);
	if (unit.water_immune_granted) parts.push(t("duel.table.note.waterImmune", { recall: keywordLabel("recall", keywords, textLang) }));
	if (unit.attack_asleep) parts.push(t("duel.board.asleep"));
	if (unit.negated) parts.push(negatedNote(t));
	const sideLock = sideLockNote(side, otherSide, t);
	if (sideLock) parts.push(sideLock);
	parts.push(...modNotes(unit, view.turn, t));
	const undying = effectiveUndying(unit);
	if (undying > 0 && (unit.undying_used ?? 0) >= undying) parts.push(t("duel.table.note.undyingSpent", { undying: keywordLabel("undying", keywords, textLang) }));
	const taunt = effectiveTaunt(unit);
	const flying = effectiveFlying(unit);
	// A negated unit (EFX-080) shows no printed keyword chip; what its equips grant is added back below.
	const base = unit.negated ? negatedCard(unit.card) : unit.card;
	return { card: undying > 0 || taunt || flying ? { ...base, ...(undying > 0 ? { undying } : {}), ...(taunt ? { taunt } : {}), ...(flying ? { flying } : {}) } : base, note: parts.join(" · "), atkBonus: unitBonus(unit), defBonus: unitDefBonus(unit), counters: unit.counters, extraAttacks: unit.extra_attacks };
}

/** The latest event of the other seat that carries a reason. */
function lastAgentReason(log: GameEvent[], you: PlayerView["you"]): GameEvent | undefined {
	for (let index = log.length - 1; index >= 0; index--) {
		const event = log[index];
		if (event.player !== you && event.reason) return event;
	}
	return undefined;
}

/**
 * The whole duel screen, layout A: the table on the left (opponent on top, you at the
 * bottom, phases in between) and the side panel on the right. Purely presentational:
 * cursor, menu, targeting and replay arrive as props.
 */
export function DuelTable({
	view,
	legal,
	catalog,
	keywords,
	counterKinds,
	factions,
	tags,
	fieldSlots = 3,
	cursor,
	menu,
	targeting,
	slotPicking,
	sacrificing,
	equipping,
	viewing = false,
	replay,
	effects,
	reducedMotion,
	log,
	agent,
	agentItems,
	chat,
	detail,
	replaying = replay !== undefined,
	logFocused = false,
	onPointer,
	onRestart,
	onNewGame,
	onHelp,
	onSettings,
	onConcede,
	panels = DEFAULT_SETTINGS.panels,
	onOpenGraveyard,
}: DuelTableProps) {
	const rootRef = useRef<HTMLDivElement>(null);
	const [hovered, setHovered] = useHovered();
	const { reducedMotion: prefersReduced } = useReducedMotion();
	const reduced = reducedMotion ?? prefersReduced;
	// Claude's counter counts a drawn card only once its face-down copy has landed.
	const opponentInFlight = useDrawsInFlight(effects, "opponent", reduced);
	const { me, opponent } = view;
	const agentStatus = agent.state;
	// Display only (turn labels); what can be done always comes from `legal` alone.
	const isMyTurn = view.current === view.you && !view.over;
	// Who may act now; differs from the turn while an effect's decision is open.
	const myMove = view.actor === view.you && !view.over;
	// The log sentences follow the interface language; the hook re-renders the table when it changes.
	const { t } = useTranslation();
	const textLang = useSettings().settings.cardTextLang;
	const labels = useOptionLabels(view.decision, textLang);
	const discardOnly = legal.length > 0 && legal.every((action) => action.type === "discard");

	const rects = useAnchorRects(rootRef, {
		table: menu ? "main" : undefined,
		cursor: cursor && menu ? anchorSelector(cursor) : undefined,
		hpCursor: cursor?.row === "oppHp" ? anchorSelector(cursor) : undefined,
		attacker: targeting ? anchorSelector({ row: "myField", idx: targeting.attackerIdx }) : undefined,
		replayFrom: replay?.from ? anchorSelector(replay.from) : undefined,
		replayTo: replay?.to ? anchorSelector(replay.to) : undefined,
	});

	const actionableHand = [...new Set(legal.filter((action) => action.hand_idx >= 0).map((action) => action.hand_idx))];
	// Your units named by a legal action; read from `legal` alone, like the hand.
	const actionableMine = [
		...new Set(
			legal.flatMap((action) => {
				if (action.type === "change_stance" && action.field_idx >= 0) return [action.field_idx];
				if (action.type === "attack" && action.attacker_idx >= 0) return [action.attacker_idx];
				return [];
			}),
		),
	];
	const usedMine = me.field.flatMap((unit, index) => (unit?.attacked && !unit.extra_attacks ? [index] : []));
	const usedTheirs = opponent.field.flatMap((unit, index) => (unit?.attacked && !unit.extra_attacks ? [index] : []));
	// Slots a summon of this step lands in fade in under the flying copy; presentation only.
	// Slots Bất tử saved in this step: their shield flashes or breaks; nothing under reduced motion.
	const protecting = (row: "myField" | "oppField") =>
		reduced ? [] : (effects ?? []).flatMap((effect) => (effect.kind === "protect" && effect.at.row === row ? [effect.at.idx] : []));
	// Slots an equip kept from an effect destroy in this step: their ward shield flashes (EFX-055); nothing under reduced motion.
	const warding = (row: "myField" | "oppField") =>
		reduced ? [] : (effects ?? []).flatMap((effect) => (effect.kind === "ward" && effect.at.row === row ? [effect.at.idx] : []));
	const arriving = (row: CursorPos["row"]) =>
		reduced ? [] : (effects ?? []).flatMap((effect) => ((effect.kind === "summon" || effect.kind === "cast" || effect.kind === "set") && effect.to.row === row ? [effect.to.idx] : []));

	const buttons: PhaseButton[] = PHASE_BUTTONS.map((button, index) => ({
		key: button.key,
		label: t(button.label),
		enabled: legal.some((action) => action.type === button.type),
		focused: cursor?.row === "buttons" && cursor.idx === index,
	}));

	// While picking a summon slot the cursor sits on an empty slot, so the panel shows the hand card being summoned.
	const placing = slotPicking ?? sacrificing;
	// The monsters a summon sacrifices, on the row they stand in (RUL-031: a summon_opp sacrifices the opponent's).
	const sacrificeMarks = sacrificing
		? { offered: sacrificing.candidates, chosen: sacrificing.chosen }
		: slotPicking?.chosen
			? { offered: [], chosen: slotPicking.chosen }
			: undefined;
	const noteContext: NoteContext = { t, keywords, factions, textLang };
	const pointed: { card?: Card; note?: string; atkBonus?: number; defBonus?: number; counters?: Counter[]; extraAttacks?: number } = placing
		? {
				card: view.me.hand?.[placing.handIdx],
				note: t("duel.table.note.pickSlot"), // WEB-023: the stance comes after the slot
			}
		: equipping
			? { card: view.me.hand?.[equipping.handIdx], note: t("duel.table.note.pickMonster") }
			: cardAt(view, cursor, noteContext);
	const hover = cardAt(view, hovered, noteContext);
	const detailCard = detail ?? hover.card ?? pointed.card ?? replay?.usedCard;
	const detailBonus = detail ? undefined : hover.card ? hover.atkBonus : pointed.atkBonus;
	const detailDefBonus = detail ? undefined : hover.card ? hover.defBonus : pointed.defBonus;
	const detailCounters = detail ? undefined : hover.card ? hover.counters : pointed.counters;
	const detailExtra = detail ? undefined : hover.card ? hover.extraAttacks : pointed.extraAttacks;
	const detailNote = detail ? undefined : hover.card ? hover.note : pointed.note;
	// A replayed step speaks for itself; otherwise the latest reasoned move of Claude.
	const bubbleEvent = replay?.event ?? lastAgentReason(log, view.you);
	const menuTitle = pointed.card?.name ?? t("duel.table.menuTitle");
	const opponentTop = opponent.discard[opponent.discard.length - 1];
	const myTop = me.discard[me.discard.length - 1];

	return (
		<Grid
			ref={rootRef}
			onClick={(event) => {
				const target = pointerTarget(event.target, menu);
				if (target) onPointer?.(target);
			}}
			onPointerMove={(event) => {
				const target = pointerTarget(event.target);
				setHovered(target && target.row !== "menu" ? target : undefined);
			}}
			onPointerLeave={() => setHovered(undefined)}
			templateColumns="minmax(0, 1fr) auto"
			h="100dvh"
			overflow="hidden"
			color="panel.fg"
			bgImage="radial-gradient(ellipse at center, {colors.table.felt} 0%, {colors.table.feltEdge} 100%)"
		>
			<Flex
				as="main"
				aria-label={t("duel.table.aria")}
				position="relative"
				direction="column"
				justify="center"
				gap="3"
				px="6"
				py="3"
				minW="0"
				minH="0"
			>
				<PlayerStrip
					who="opponent"
					label={t("duel.seat.claude")}
					hp={opponent.hp}
					handCount={Math.max(0, opponent.hand_count - opponentInFlight)}
					isTurn={!view.over && view.current !== view.you}
					status={<AgentChip status={agentStatus} />}
					hpTarget={targeting?.direct === true}
					wards={opponent.wards}
					noBattleDamage={opponent.no_battle_damage}
					hpCursor={cursor?.row === "oppHp"}
				/>

				{/* Claude's side, mirrored: its Phép/Bẫy row above its monsters (away from the centre), the environment
				    zone beside the monsters, the piles' names on top so the piles line up with the monster row. */}
				<Grid data-region="oppField" templateColumns="repeat(4, auto)" columnGap={SIDE_GAP} rowGap="1" justifyContent="center" alignItems="end">
					<Box gridColumn="1" gridRow="1 / span 2">
						<PileZone kind="discard" labelPlacement="top" count={opponent.discard.length} top={opponentTop} art={opponentTop && cardArt(catalog, opponentTop)} onOpen={onOpenGraveyard && (() => onOpenGraveyard("opponent"))} />
					</Box>
					<Box data-region="oppSpells" gridColumn="3" gridRow="1">
						<SpellRow owner="opponent" spells={opponent.spells} units={opponent.field} otherUnits={me.field} slots={SPELL_SLOTS} cursorIdx={cursor?.row === "oppSpells" ? cursor.idx : undefined} arrivingIdxs={arriving("oppSpells")} />
					</Box>
					<Box data-region="oppEnv" gridColumn="2" gridRow="2">
						<EnvZone owner="opponent" card={opponent.env} art={opponent.env && cardArt(catalog, opponent.env)} cursor={cursor?.row === "oppEnv"} activated={opponent.env_activated} arriving={arriving("oppEnv").length > 0} />
					</Box>
					<Box gridColumn="3" gridRow="2">
						<FieldRow
							owner="opponent"
							units={opponent.field}
							slots={fieldSlots}
							catalog={catalog}
							spells={opponent.spells}
							otherSpells={me.spells}
							sideLock={sideLockNote(opponent, me, t)}
							keywords={keywords}
							factions={factions}
							cursorIdx={cursor?.row === "oppField" ? cursor.idx : undefined}
							targetIdxs={targeting?.targetIdxs}
							usedIdxs={usedTheirs}
							actionableIdxs={equipping?.opponent ? equipping.slots : undefined}
							equipTargetIdxs={equipping?.opponent ? equipping.slots : undefined}
							arrivingIdxs={arriving("oppField")}
							protectingIdxs={protecting("oppField")}
							wardingIdxs={warding("oppField")}
							pickableIdxs={slotPicking?.opponent ? slotPicking.slots : undefined}
							sacrifice={placing?.opponent ? sacrificeMarks : undefined}
						/>
					</Box>
					<Box gridColumn="4" gridRow="1 / span 2">
						<PileZone kind="deck" labelPlacement="top" count={opponent.deck_count} />
					</Box>
				</Grid>

				<Box position="relative">
					<Flex align="center" gap="4">
						<Text w="32" flexShrink={0} whiteSpace="nowrap" fontSize="sm" fontWeight="600" color="panel.muted">
							{t("duel.table.turn", { turn: view.turn })}
						</Text>
						<Box flex="1">
							<PhaseBar phase={view.phase} over={view.over} />
						</Box>
						<Text w="32" flexShrink={0} whiteSpace="nowrap" fontSize="sm" fontWeight="600" textAlign="end" color={isMyTurn ? "cursor.ring" : "panel.muted"}>
							{view.over ? t("duel.table.over") : isMyTurn ? t("duel.table.yourTurn") : t("duel.table.claudeTurn")}
						</Text>
					</Flex>
					{view.chain && view.chain.length > 0 && <ChainStrip chain={view.chain} me={view.you} keywords={keywords} />}
					<Flex justify="center" align="center" gap="3" minH="7" mt="1.5">
						<WaterLevel level={view.water_level} />
						<TableHint
							viewing={viewing}
							view={view}
							myMove={myMove}
							discardOnly={discardOnly}
							targeting={targeting !== undefined}
							equipping={equipping !== undefined}
							slotPicking={slotPicking !== undefined}
							sacrificing={sacrificing}
							replaying={replaying}
							agentStatus={agentStatus}
							keywords={keywords}
							factions={factions}
							textLang={textLang}
						/>
						{!viewing && !view.over && (
							<Text data-hint="view-key" fontSize="xs" color="panel.muted">
								<Keys text={t("duel.table.keysView")} />
							</Text>
						)}
					</Flex>
					{view.over && <GameOverBanner won={view.winner === view.you} />}
				</Box>

				{/* Your side: the Phép/Bẫy row under your monsters (away from the centre), the environment zone beside them. */}
				<Grid data-region="myField" templateColumns="repeat(4, auto)" columnGap={SIDE_GAP} rowGap="1" justifyContent="center" alignItems="start">
					<Box gridColumn="1" gridRow="1 / span 2">
						<PileZone kind="deck" count={me.deck_count} />
					</Box>
					<Box data-region="myEnv" gridColumn="2" gridRow="1">
						<EnvZone owner="me" card={me.env} art={me.env && cardArt(catalog, me.env)} cursor={cursor?.row === "myEnv"} activated={me.env_activated} arriving={arriving("myEnv").length > 0} />
					</Box>
					<Box gridColumn="3" gridRow="1">
						<FieldRow
							owner="me"
							units={me.field}
							slots={fieldSlots}
							catalog={catalog}
							spells={me.spells}
							otherSpells={opponent.spells}
							sideLock={sideLockNote(me, opponent, t)}
							keywords={keywords}
							factions={factions}
							cursorIdx={cursor?.row === "myField" ? cursor.idx : undefined}
							usedIdxs={usedMine}
							actionableIdxs={equipping && !equipping.opponent ? equipping.slots : actionableMine}
							arrivingIdxs={arriving("myField")}
							protectingIdxs={protecting("myField")}
							wardingIdxs={warding("myField")}
							pickableIdxs={slotPicking && !slotPicking.opponent ? slotPicking.slots : undefined}
							equipTargetIdxs={equipping && !equipping.opponent ? equipping.slots : undefined}
							sacrifice={placing && !placing.opponent ? sacrificeMarks : undefined}
						/>
					</Box>
					<Box gridColumn="4" gridRow="1 / span 2">
						<PileZone kind="discard" count={me.discard.length} top={myTop} art={myTop && cardArt(catalog, myTop)} onOpen={onOpenGraveyard && (() => onOpenGraveyard("me"))} />
					</Box>
					<Box data-region="mySpells" gridColumn="3" gridRow="2">
						<SpellRow owner="me" spells={me.spells} units={me.field} otherUnits={opponent.field} slots={SPELL_SLOTS} cursorIdx={cursor?.row === "mySpells" ? cursor.idx : undefined} arrivingIdxs={arriving("mySpells")} />
					</Box>
				</Grid>

				<Box data-region="hand">
					<Hand
						cards={me.hand ?? []}
						catalog={catalog}
						cursorIdx={cursor?.row === "hand" ? cursor.idx : undefined}
						actionableIdxs={actionableHand}
						arriving={reduced ? [] : handArrivals(effects ?? [], me.hand?.length ?? 0)}
					/>
				</Box>

				<PlayerStrip who="me" label={t("duel.seat.you")} hp={me.hp} isTurn={isMyTurn} buttons={buttons} logKey={panels.log} wards={me.wards} noBattleDamage={me.no_battle_damage} />
			</Flex>

			<Box h="100dvh" minH="0" overflowY="auto">
				<SidePanel
					actions={<PanelActions onHelp={onHelp} onNewGame={onNewGame} onSettings={onSettings} onConcede={onConcede} />}
					panels={panels}
					detail={<CardDetail card={detailCard} art={detailCard && cardArt(catalog, detailCard)} note={detailNote} atkBonus={detailBonus} defBonus={detailDefBonus} counters={detailCounters} extraAttacks={detailExtra} keywords={keywords} factions={factions} tags={tags} />}
					bubble={
						<ReasonBubble
							reason={bubbleEvent?.reason}
							actionText={bubbleEvent ? describeEvent(bubbleEvent, view.you, { labels, keywords, counters: counterKinds, textLang, t }).text : undefined}
						/>
					}
					agent={
						<AgentPanel
							status={agentStatus}
							items={agentItems}
							stderr={agent.stderr_tail}
							exitCode={agent.exit_code}
							onRestart={view.over ? undefined : onRestart}
						/>
					}
					chat={chat}
					log={<GameLog events={log} you={view.you} focused={logFocused} labels={labels} keywords={keywords} counters={counterKinds} lang={textLang} />}
				/>
			</Box>

			{rects.attacker && <Ring rect={rects.attacker} color="cursor.ring" dashed />}
			{rects.hpCursor && <Ring rect={rects.hpCursor} color="cursor.ring" />}
			{rects.replayFrom && <Ring rect={rects.replayFrom} color="replay.arrow" />}
			{rects.replayFrom && rects.replayTo && <ReplayArrow from={rects.replayFrom} to={rects.replayTo} />}
			{effects && <EffectsLayer effects={effects} handLength={me.hand?.length ?? 0} reducedMotion={reducedMotion} catalog={catalog} />}
			{menu && rects.cursor && rects.table && (
				<MenuAnchor anchorRect={rects.cursor} areaRect={rects.table}>
					<ActionMenu actions={menu.actions} focusedIdx={menu.focusedIdx} title={menuTitle} card={pointed.card} keywords={keywords} stancePick={menu.stancePick} />
				</MenuAnchor>
			)}
		</Grid>
	);
}

/**
 * Places the action menu above the element under the cursor: its bottom edge just over the
 * element's top, centred on it, and clamped inside the table area. The menu measures itself
 * first (hidden for that frame), since its size depends on its rows.
 */
function MenuAnchor({ anchorRect, areaRect, children }: { anchorRect: DOMRect; areaRect: DOMRect; children: ReactNode }) {
	const GAP = 10;
	const MARGIN = 8;
	const menuRef = useRef<HTMLDivElement>(null);
	const [size, setSize] = useState<{ width: number; height: number }>();

	useLayoutEffect(() => {
		const element = menuRef.current;
		if (!element) return;
		const measure = () => {
			const { width, height } = element.getBoundingClientRect();
			setSize((previous) => (previous && previous.width === width && previous.height === height ? previous : { width, height }));
		};
		measure();
		const observer = new ResizeObserver(measure);
		observer.observe(element);
		return () => observer.disconnect();
	}, []);

	const width = size?.width ?? 0;
	const height = size?.height ?? 0;
	const minLeft = areaRect.left + MARGIN;
	const maxLeft = Math.max(minLeft, areaRect.right - MARGIN - width);
	const left = Math.min(maxLeft, Math.max(minLeft, anchorRect.left + anchorRect.width / 2 - width / 2));
	const top = Math.max(areaRect.top + MARGIN, anchorRect.top - GAP - height);
	return (
		<Box ref={menuRef} data-menu-anchor position="fixed" zIndex="popover" left={`${left}px`} top={`${top}px`} visibility={size ? "visible" : "hidden"}>
			{children}
		</Box>
	);
}

function AgentChip({ status }: { status: AgentStatus }) {
	const { t } = useTranslation();
	const dot = AGENT_DOT[status];
	return (
		<HStack gap="1.5" px="2.5" py="1" rounded="full" bg="blackAlpha.500" flexShrink={0} data-agent={status}>
			<Box aria-hidden w="2" h="2" rounded="full" bg={dot} />
			<Text fontSize="xs" color="panel.fg">
				{t("duel.agent.chip", { status: t(`duel.agent.status.${status}`) })}
			</Text>
		</HStack>
	);
}

/** One line under the phase bar telling you what the table is waiting for. */
function TableHint({
	viewing,
	view,
	myMove,
	discardOnly,
	targeting,
	equipping,
	slotPicking,
	sacrificing,
	replaying,
	agentStatus,
	keywords,
	factions,
	textLang,
}: {
	viewing: boolean;
	view: PlayerView;
	/** `view.actor` is you: the hint follows who may act, not whose turn it is. */
	myMove: boolean;
	discardOnly: boolean;
	targeting: boolean;
	equipping: boolean;
	slotPicking: boolean;
	sacrificing?: { need: number; handIdx: number; opponent?: true };
	replaying: boolean;
	agentStatus: AgentStatus;
	/** The localized catalogues: a served term inside the sentence (Sacrifice, a faction) follows the card text language. */
	keywords?: Keyword[];
	factions?: Faction[];
	textLang: Lang;
}) {
	const { t } = useTranslation();
	if (view.over) return null;
	let content: ReactNode;
	let strong = false;
	let hint: string | undefined;
	const decision = view.decision;
	if (viewing) {
		strong = true;
		content = <Keys text={t("duel.table.hint.viewing")} />;
	} else if (discardOnly) {
		strong = true;
		content = t("duel.table.hint.discard");
	} else if (targeting) {
		content = <Keys text={t("duel.table.hint.targeting")} />;
	} else if (equipping) {
		content = <Keys text={t("duel.table.hint.equipping")} />;
	} else if (sacrificing) {
		// A weighted unit (RUL-014) can pay with fewer monsters than the cost: then name the cost, not a count.
		const card = view.me.hand?.[sacrificing.handIdx];
		const cost = card?.cost?.sacrifice ?? sacrificing.need;
		// A named Hiến tế (RUL-016) spells out what each sacrificed monster must be.
		const named = card ? costParts(card, factions, textLang).find((part) => part.id === "sacrifice" && part.all) : undefined;
		const sacrifice = keywordLabel("sacrifice", keywords, textLang).toLowerCase();
		content = (
			<Keys
				text={
					sacrificing.opponent
						? t("duel.table.hint.sacrificeOpponent", { amount: sacrificing.need, sacrifice })
						: named
							? t("duel.table.hint.sacrificeNamed", { sacrifice, cost: costSuffix(named, textLang) })
							: cost === sacrificing.need
								? t("duel.table.hint.sacrificeCount", { count: cost, sacrifice })
								: t("duel.table.hint.sacrificeNeed", { amount: cost, sacrifice })
				}
			/>
		);
	} else if (slotPicking) {
		content = <Keys text={t("duel.table.hint.slotPicking")} />;
	} else if (replaying) {
		content = <Keys text={t("duel.table.hint.replaying")} />;
	} else if (!myMove && agentStatus === "stopped") {
		strong = true;
		content = t("duel.table.hint.agentStopped");
	} else if (view.opening?.decided && !view.opening.opponent_decided) {
		// The opening redraw (RUL-027): you answered, Claude has not; the hint names no card.
		hint = "deciding";
		content = t("duel.table.hint.openingWait");
	} else if (decision && decision.decider !== view.you) {
		hint = "deciding";
		// A trap window names no card: whether Claude holds a trap at all stays hidden.
		content =
			decision.window === "trap" || decision.window === "chain" || decision.window === "third_summon" || decision.window === "summon_source"
				? t("duel.table.hint.claudeResponding")
				: t("duel.table.hint.claudeDeciding", { card: decision.card.name });
	} else if (decision) {
		hint = "decide";
		strong = true;
		const title =
			decision.window === "chain"
				? t("duel.decision.title.chain")
				: decision.window === "third_summon"
					? t("duel.decision.title.thirdSummon")
					: decision.window === "trap"
						? decision.trigger === "opp_summon"
							? t("duel.decision.title.summon", { normalSummon: keywordLabel("normal_summon", keywords, textLang) })
							: decision.trigger === "ally_battle_destroyed"
								? t("duel.decision.title.battle")
								: t("duel.decision.title.trap")
						: t("duel.decision.title.effect", { card: decision.card.name });
		content = t("duel.table.hint.decideIn", { title });
	} else if (!myMove) {
		content = t("duel.table.hint.claudeThinking");
	} else {
		content = <Keys text={t("duel.table.hint.play")} />;
	}
	return (
		<Text
			role="status"
			data-hint={discardOnly ? "discard" : hint}
			fontSize="sm"
			px="3"
			py="0.5"
			rounded="full"
			color={strong ? "cursor.ink" : "panel.muted"}
			bg={strong ? "cursor.ring" : "blackAlpha.400"}
			fontWeight={strong ? "700" : "500"}
		>
			{content}
		</Text>
	);
}

function GameOverBanner({ won }: { won: boolean }) {
	const { t } = useTranslation();
	return (
		<Flex
			role="status"
			data-result={won ? "win" : "lose"}
			position="absolute"
			top="50%"
			left="50%"
			transform="translate(-50%, -50%)"
			direction="column"
			align="center"
			gap="1"
			px="10"
			py="4"
			rounded="2xl"
			bg="panel.bg"
			borderWidth="2px"
			borderColor={won ? "cursor.ring" : "stat.atk"}
			boxShadow="0 16px 48px rgba(0, 0, 0, 0.6)"
			zIndex="docked"
			whiteSpace="nowrap"
		>
			<Text fontSize="3xl" fontWeight="800" color={won ? "cursor.ring" : "stat.atk"}>
				{won ? t("duel.table.result.won") : t("duel.table.result.lost")}
			</Text>
			<Text fontSize="sm" color="panel.muted">
				{t("duel.table.result.next")}
			</Text>
		</Flex>
	);
}
