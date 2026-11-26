import type { Action, PlayerView } from "@/types";
import type { CursorPos } from "@/components/duel";
import { FIELD_SLOTS } from "@/consts";

type Row = CursorPos["row"];

/**
 * What the cursor is doing: moving over stops, inside a card's menu, picking an attack target,
 * picking the empty slot a summon lands in (`slots` are slot ids, `menuAt` the hand card; `chosen`
 * is the sacrifice already made, when the summon costs monsters), choosing the monsters a summon
 * sacrifices, or only viewing cards.
 */
export type CursorMode =
	| { kind: "browse" }
	| { kind: "menu"; at: CursorPos; actions: Action[]; focusedIdx: number }
	| { kind: "target"; attackerIdx: number; targets: CursorPos[]; idx: number }
	| { kind: "slot"; handIdx: number; stance: string; slots: number[]; idx: number; menuAt: CursorPos; chosen?: number[] }
	| {
			kind: "sacrifice";
			handIdx: number;
			stance: string;
			/** How many monsters the summon gives up. */
			need: number;
			/** Own monster slots offered for it, ascending (the union over the legal summons). */
			candidates: number[];
			/** The slots toggled so far, ascending. */
			chosen: number[];
			idx: number;
			menuAt: CursorPos;
	  }
	| { kind: "view"; back: CursorPos };

export type CursorState = { pos: CursorPos; mode: CursorMode };

export type CursorEvent = "left" | "right" | "up" | "down" | "enter" | "esc" | "view" | { legalChanged: true };

export type CursorCtx = { view: PlayerView; legal: Action[] };

/** Rows in screen order, top to bottom; `up`/`down` walk this list. `oppHp` is only a target. */
const ROWS: Row[] = ["oppField", "myField", "hand", "buttons"];

/** Phase buttons in their fixed slots; a slot index is the `buttons` stop index. */
const BUTTON_TYPES: Action["type"][] = ["to_battle", "end_battle", "end_turn"];

/** Rows tried first when there is no previous position to keep. */
const START_ROWS: Row[] = ["hand", "myField", "buttons", "oppField"];

/** Slot ids holding a unit; empty slots are never a stop of their own. */
const filled = (field: PlayerView["me"]["field"]) =>
	field.slice(0, FIELD_SLOTS).flatMap((unit, index) => (unit ? [index] : []));
const range = (n: number) => Array.from({ length: n }, (_, i) => i);
const uniqueSorted = (xs: number[]) => [...new Set(xs)].sort((a, b) => a - b);

/**
 * The stops of each row. With an empty `legal` (not your turn, or the game is over) every
 * visible card is a stop so it can be inspected; otherwise only places that hold a legal action.
 */
export function cursorStops(view: PlayerView, legal: Action[]): Record<Row, number[]> {
	if (legal.length === 0) {
		return {
			hand: range(view.me.hand?.length ?? 0),
			myField: filled(view.me.field),
			oppField: filled(view.opponent.field),
			oppHp: [],
			buttons: [],
		};
	}
	const hand: number[] = [];
	const myField: number[] = [];
	const buttons: number[] = [];
	for (const a of legal) {
		if (a.type === "summon" || a.type === "discard" || a.type === "cast") hand.push(a.hand_idx);
		else if (a.type === "change_stance" || (a.type === "activate" && a.field_idx >= 0)) myField.push(a.field_idx);
		else if (a.type === "attack") myField.push(a.attacker_idx);
		else buttons.push(BUTTON_TYPES.indexOf(a.type));
	}
	return {
		hand: uniqueSorted(hand),
		myField: uniqueSorted(myField),
		oppField: [],
		oppHp: [],
		buttons: uniqueSorted(buttons.filter((i) => i >= 0)),
	};
}

/**
 * The menu entries of one stop, in `legal` order. All attacks of one attacker collapse into a
 * single entry (its first attack), which opens target picking instead of being sent. Likewise
 * the summons of one hand card collapse into one entry per stance (its first summon), which
 * opens slot picking when there is more than one empty slot. A discard or a cast is one entry,
 * sent as is.
 */
export function actionsAt(pos: CursorPos, legal: Action[]): Action[] {
	switch (pos.row) {
		case "hand": {
			const stances = new Set<string>();
			return legal.filter((a) => {
				if (a.type === "discard" || a.type === "cast") return a.hand_idx === pos.idx;
				if (a.type !== "summon" || a.hand_idx !== pos.idx || stances.has(a.stance)) return false;
				stances.add(a.stance);
				return true;
			});
		}
		case "myField": {
			let attackSeen = false;
			return legal.filter((a) => {
				if (a.type === "change_stance" || (a.type === "activate" && a.field_idx >= 0)) return a.field_idx === pos.idx;
				if (a.type !== "attack" || a.attacker_idx !== pos.idx || attackSeen) return false;
				attackSeen = true;
				return true;
			});
		}
		case "buttons":
			return legal.filter((a) => a.type === BUTTON_TYPES[pos.idx]);
		default:
			return [];
	}
}

/** The attacks of one attacker, and the stop each one aims at. */
function attackTargets(attackerIdx: number, legal: Action[]): { pos: CursorPos; action: Action }[] {
	return legal
		.filter((a) => a.type === "attack" && a.attacker_idx === attackerIdx)
		.map((a) => ({
			pos: a.direct ? { row: "oppHp", idx: 0 } : { row: "oppField", idx: a.target_idx },
			action: a,
		}));
}

/** The summons of one hand card in one stance: one per empty slot, in `legal` order. */
function summonsOf(handIdx: number, stance: string, legal: Action[]): Action[] {
	return legal.filter((a) => a.type === "summon" && a.hand_idx === handIdx && a.stance === stance);
}

const sameSlots = (a: number[] | undefined, b: number[]) => a !== undefined && a.length === b.length && a.every((slot, index) => slot === b[index]);

/** The sacrifice step of one stance, read from `legal` alone; undefined when no legal summon costs monsters. */
function sacrificeStep(handIdx: number, stance: string, menuAt: CursorPos, chosen: number[], legal: Action[]): CursorState | undefined {
	const summons = summonsOf(handIdx, stance, legal).filter((a) => a.sacrifice !== undefined && a.sacrifice.length > 0);
	if (summons.length === 0) return undefined;
	// Only slots that keep the choice so far extendable to a legal set: a full choice is then always legal.
	const extendable = summons.filter((a) => chosen.every((slot) => a.sacrifice?.includes(slot)));
	if (extendable.length === 0) return undefined;
	const candidates = uniqueSorted(extendable.flatMap((a) => a.sacrifice ?? []));
	return {
		pos: { row: "myField", idx: candidates[0] },
		mode: { kind: "sacrifice", handIdx, stance, need: extendable[0].sacrifice?.length ?? 0, candidates, chosen, idx: 0, menuAt },
	};
}

/** The hand card's menu again, focused on the entry of `stance` (or the first entry). */
function menuAtStance(at: CursorPos, stance: string, legal: Action[]): CursorState {
	const actions = actionsAt(at, legal);
	const focusedIdx = Math.max(
		actions.findIndex((a) => a.type === "summon" && a.stance === stance),
		0,
	);
	return { pos: at, mode: { kind: "menu", at, actions, focusedIdx } };
}

/** Nearest value of `stops` to `idx`; ties go to the lower one. */
function nearest(stops: number[], idx: number): number {
	return stops.reduce((best, s) => (Math.abs(s - idx) < Math.abs(best - idx) ? s : best), stops[0]);
}

/** `pos` if it is still a stop, else the nearest stop: same row first, then the closest row. */
function anchor(pos: CursorPos, stops: Record<Row, number[]>): CursorPos {
	if (stops[pos.row].length > 0) return { row: pos.row, idx: nearest(stops[pos.row], pos.idx) };
	const at = ROWS.indexOf(pos.row);
	const rows = ROWS.filter((r) => stops[r].length > 0).sort(
		(a, b) => Math.abs(ROWS.indexOf(a) - at) - Math.abs(ROWS.indexOf(b) - at),
	);
	if (rows.length === 0) return pos;
	return { row: rows[0], idx: nearest(stops[rows[0]], pos.idx) };
}

/** Where the cursor starts for a new `legal`: the first stop, hand first. */
export function initialCursor(view: PlayerView, legal: Action[]): CursorState {
	const stops = cursorStops(view, legal);
	const row = START_ROWS.find((r) => stops[r].length > 0) ?? "hand";
	return { pos: { row, idx: stops[row][0] ?? 0 }, mode: { kind: "browse" } };
}

const browse = (pos: CursorPos): CursorState => ({ pos, mode: { kind: "browse" } });

function moveBrowse(pos: CursorPos, e: "left" | "right" | "up" | "down", stops: Record<Row, number[]>): CursorPos {
	if (e === "left" || e === "right") {
		const row = stops[pos.row];
		const at = row.indexOf(pos.idx);
		if (at < 0) return anchor(pos, stops);
		const next = row[at + (e === "right" ? 1 : -1)];
		return next === undefined ? pos : { row: pos.row, idx: next };
	}
	const step = e === "down" ? 1 : -1;
	for (let r = ROWS.indexOf(pos.row) + step; r >= 0 && r < ROWS.length; r += step) {
		const row = stops[ROWS[r]];
		if (row.length > 0) return { row: ROWS[r], idx: nearest(row, pos.idx) };
	}
	return pos;
}

/**
 * One keyboard step. Every stop, menu entry and target comes from `ctx.legal`; `send` is the id
 * of the action to play, copied from `legal`, never built.
 */
export function cursorReducer(
	s: CursorState,
	e: CursorEvent,
	ctx: CursorCtx,
): { state: CursorState; send?: string } {
	const stops = cursorStops(ctx.view, ctx.legal);
	const mode = s.mode;
	// View mode points at every visible card and never offers an action, so it ignores `legal`.
	const viewStops = cursorStops(ctx.view, []);
	if (typeof e === "object") {
		if (mode.kind === "view") return { state: { pos: anchor(s.pos, viewStops), mode } };
		// The slot step sits on an empty slot, never a stop: go back to its hand card.
		return { state: browse(anchor(mode.kind === "slot" || mode.kind === "sacrifice" ? mode.menuAt : s.pos, stops)) };
	}
	if (e === "view") {
		if (mode.kind === "view") return { state: browse(anchor(mode.back, stops)) };
		const back: CursorPos =
			mode.kind === "menu"
				? mode.at
				: mode.kind === "target"
					? { row: "myField", idx: mode.attackerIdx }
					: mode.kind === "slot" || mode.kind === "sacrifice"
						? mode.menuAt
						: s.pos;
		return { state: { pos: anchor(s.pos, viewStops), mode: { kind: "view", back } } };
	}
	switch (mode.kind) {
		case "browse": {
			if (e === "enter") {
				if (ctx.legal.length === 0) return { state: s };
				const actions = actionsAt(s.pos, ctx.legal);
				if (actions.length === 0) return { state: s };
				return { state: { pos: s.pos, mode: { kind: "menu", at: s.pos, actions, focusedIdx: 0 } } };
			}
			if (e === "esc") return { state: s };
			return { state: browse(moveBrowse(s.pos, e, stops)) };
		}
		case "view": {
			if (e === "esc") return { state: browse(anchor(mode.back, stops)) };
			if (e === "enter") return { state: s };
			return { state: { pos: moveBrowse(s.pos, e, viewStops), mode } };
		}
		case "menu": {
			if (e === "esc") return { state: browse(mode.at) };
			if (e === "up" || e === "down") {
				const focusedIdx = Math.min(
					Math.max(mode.focusedIdx + (e === "down" ? 1 : -1), 0),
					mode.actions.length - 1,
				);
				return { state: { pos: s.pos, mode: { ...mode, focusedIdx } } };
			}
			if (e !== "enter") return { state: s };
			const action = mode.actions[mode.focusedIdx];
			// The menu is a snapshot: if `legal` moved on before `legalChanged` arrived, drop it
			// rather than send an action that is no longer legal.
			const stale = { state: browse(anchor(mode.at, stops)) };
			if (!action) return stale;
			if (action.type === "summon") {
				// The entry stands for every summon of its stance; the empty slots come from `legal`.
				const summons = summonsOf(action.hand_idx, action.stance, ctx.legal);
				if (summons.length === 0) return stale;
				const sacrifice = sacrificeStep(action.hand_idx, action.stance, mode.at, [], ctx.legal);
				if (sacrifice) return { state: sacrifice };
				if (summons.length === 1) return { state: browse(mode.at), send: summons[0].id };
				const slots = summons.map((a) => a.field_idx);
				return {
					state: {
						pos: { row: "myField", idx: slots[0] },
						mode: { kind: "slot", handIdx: action.hand_idx, stance: action.stance, slots, idx: 0, menuAt: mode.at },
					},
				};
			}
			if (!ctx.legal.some((a) => a.id === action.id)) return stale;
			if (action.type !== "attack") return { state: browse(mode.at), send: action.id };
			const targets = attackTargets(action.attacker_idx, ctx.legal).map((t) => t.pos);
			if (targets.length === 0) return stale;
			return {
				state: { pos: targets[0], mode: { kind: "target", attackerIdx: action.attacker_idx, targets, idx: 0 } },
			};
		}
		case "target": {
			const at: CursorPos = { row: "myField", idx: mode.attackerIdx };
			if (e === "esc") {
				const actions = actionsAt(at, ctx.legal);
				const focusedIdx = Math.max(
					actions.findIndex((a) => a.type === "attack"),
					0,
				);
				return { state: { pos: at, mode: { kind: "menu", at, actions, focusedIdx } } };
			}
			if (e === "left" || e === "right") {
				const idx = Math.min(Math.max(mode.idx + (e === "right" ? 1 : -1), 0), mode.targets.length - 1);
				return { state: { pos: mode.targets[idx], mode: { ...mode, idx } } };
			}
			if (e !== "enter") return { state: s };
			const chosen = mode.targets[mode.idx];
			const hit = attackTargets(mode.attackerIdx, ctx.legal).find(
				(t) => t.pos.row === chosen.row && t.pos.idx === chosen.idx,
			);
			if (!hit) return { state: s };
			return { state: browse(at), send: hit.action.id };
		}
		case "sacrifice": {
			if (e === "esc") return { state: menuAtStance(mode.menuAt, mode.stance, ctx.legal) };
			if (e === "left" || e === "right") {
				const idx = Math.min(Math.max(mode.idx + (e === "right" ? 1 : -1), 0), mode.candidates.length - 1);
				return { state: { pos: { row: "myField", idx: mode.candidates[idx] }, mode: { ...mode, idx } } };
			}
			if (e !== "enter") return { state: s };
			// The step is a snapshot of `legal`: rebuild it, and drop it if no summon still costs monsters.
			const step = sacrificeStep(mode.handIdx, mode.stance, mode.menuAt, mode.chosen, ctx.legal);
			if (!step || step.mode.kind !== "sacrifice") return { state: browse(anchor(mode.menuAt, stops)) };
			const slot = mode.candidates[mode.idx];
			const has = mode.chosen.includes(slot);
			if (!has && mode.chosen.length >= step.mode.need) return { state: s };
			const chosen = has ? mode.chosen.filter((x) => x !== slot) : uniqueSorted([...mode.chosen, slot]);
			const grown = sacrificeStep(mode.handIdx, mode.stance, mode.menuAt, chosen, ctx.legal);
			// No legal set holds this choice: ignore the pick rather than stall on a full selection.
			if (!grown || grown.mode.kind !== "sacrifice") return { state: has ? browse(anchor(mode.menuAt, stops)) : s };
			const at = Math.max(grown.mode.candidates.indexOf(slot), 0);
			const next: CursorState = { pos: { row: "myField", idx: grown.mode.candidates[at] }, mode: { ...grown.mode, idx: at, chosen } };
			if (chosen.length !== grown.mode.need) return { state: next };
			const matching = summonsOf(mode.handIdx, mode.stance, ctx.legal).filter((a) => sameSlots(a.sacrifice, chosen));
			if (matching.length === 0) return { state: next };
			if (matching.length === 1) return { state: browse(mode.menuAt), send: matching[0].id };
			const slots = uniqueSorted(matching.map((a) => a.field_idx));
			return {
				state: {
					pos: { row: "myField", idx: slots[0] },
					mode: { kind: "slot", handIdx: mode.handIdx, stance: mode.stance, slots, idx: 0, menuAt: mode.menuAt, chosen },
				},
			};
		}
		case "slot": {
			if (e === "esc") {
				if (mode.chosen === undefined) return { state: menuAtStance(mode.menuAt, mode.stance, ctx.legal) };
				// Back to the sacrifice step with the choice kept.
				return { state: sacrificeStep(mode.handIdx, mode.stance, mode.menuAt, mode.chosen, ctx.legal) ?? browse(anchor(mode.menuAt, stops)) };
			}
			if (e === "left" || e === "right") {
				const idx = Math.min(Math.max(mode.idx + (e === "right" ? 1 : -1), 0), mode.slots.length - 1);
				return { state: { pos: { row: "myField", idx: mode.slots[idx] }, mode: { ...mode, idx } } };
			}
			if (e !== "enter") return { state: s };
			// The step is a snapshot of `legal`, like a menu: a summon that left it is dropped.
			const chosen = summonsOf(mode.handIdx, mode.stance, ctx.legal).find(
				(a) => a.field_idx === mode.slots[mode.idx] && (mode.chosen === undefined || sameSlots(a.sacrifice, mode.chosen)),
			);
			if (!chosen) return { state: browse(anchor(mode.menuAt, stops)) };
			return { state: browse(mode.menuAt), send: chosen.id };
		}
	}
}

/** The `DuelTable` props (`cursor`, `menu`, `targeting`, `slotPicking`) for one cursor state. */
export function toTableProps(s: CursorState): {
	cursor: CursorPos;
	menu?: { actions: Action[]; focusedIdx: number };
	targeting?: { attackerIdx: number; targetIdxs: number[]; direct?: boolean };
	slotPicking?: { slots: number[]; handIdx: number; stance: string; chosen?: number[] };
	sacrificing?: { need: number; candidates: number[]; chosen: number[]; handIdx: number; stance: string };
	viewing: boolean;
} {
	const { mode } = s;
	if (mode.kind === "slot") {
		const slotPicking = { slots: mode.slots, handIdx: mode.handIdx, stance: mode.stance, ...(mode.chosen && { chosen: mode.chosen }) };
		return { cursor: s.pos, slotPicking, viewing: false };
	}
	if (mode.kind === "sacrifice") {
		const { need, candidates, chosen, handIdx, stance } = mode;
		return { cursor: s.pos, sacrificing: { need, candidates, chosen, handIdx, stance }, viewing: false };
	}
	if (mode.kind === "menu") return { cursor: mode.at, menu: { actions: mode.actions, focusedIdx: mode.focusedIdx }, viewing: false };
	if (mode.kind === "target") {
		return {
			cursor: s.pos,
			targeting: {
				attackerIdx: mode.attackerIdx,
				targetIdxs: mode.targets.filter((t) => t.row === "oppField").map((t) => t.idx),
				direct: mode.targets.some((t) => t.row === "oppHp"),
			},
			viewing: false,
		};
	}
	return { cursor: s.pos, viewing: mode.kind === "view" };
}
