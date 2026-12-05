import type { Action, PlayerView } from "@/types";
import type { CursorPos } from "@/components/duel";
import { FIELD_SLOTS, SPELL_SLOTS } from "@/consts";

type Row = CursorPos["row"];

/**
 * What the cursor is doing: moving over stops, inside a card's menu, picking an attack target,
 * picking the empty slot a summon lands in (`slots` are slot ids, `menuAt` the hand card; `chosen`
 * is the sacrifice already made, when the summon costs monsters), choosing the monsters a summon
 * sacrifices, picking the monster an equip spell goes on (`slots` are your monster slots its legal
 * casts name), or only viewing cards.
 */
export type CursorMode =
	| { kind: "browse" }
	| {
			kind: "menu";
			at: CursorPos;
			actions: Action[];
			focusedIdx: number;
			/** WEB-023: the stance pick of a hand summon, after its slot: the entries are that slot's summons, sent as is. */
			pick?: { handIdx: number; slot: number; chosen?: number[]; slots: number[] } & Flow;
	  }
	| { kind: "target"; attackerIdx: number; targets: CursorPos[]; idx: number }
	| ({ kind: "slot"; handIdx: number; stance: string; slots: number[]; idx: number; menuAt: CursorPos; chosen?: number[] } & Flow)
	| ({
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
	  } & Flow)
	| { kind: "equip"; handIdx: number; slots: number[]; idx: number; menuAt: CursorPos; row: "myField" | "oppField" }
	| { kind: "view"; back: CursorPos };

export type CursorState = { pos: CursorPos; mode: CursorMode };

export type CursorEvent = "left" | "right" | "up" | "down" | "enter" | "esc" | "view" | { legalChanged: true };

export type CursorCtx = { view: PlayerView; legal: Action[] };

/**
 * Lines of the table in screen order, top to bottom; `up`/`down` walk them, `left`/`right` walk the
 * stops of one line. An environment zone shares its monster row's line, left of slot 0 (`column`).
 * `oppHp` is only a target.
 */
const LINES: Row[][] = [["oppSpells"], ["oppEnv", "oppField"], ["myEnv", "myField"], ["mySpells"], ["hand"], ["buttons"]];

const lineOf = (row: Row) => (row === "oppHp" ? 1 : LINES.findIndex((line) => line.includes(row)));

/** Horizontal place of a stop within its line: the environment zone sits before slot 0. */
const column = (pos: CursorPos) => (pos.row === "myEnv" || pos.row === "oppEnv" ? -1 : pos.idx);

/** Phase buttons in their fixed slots; a slot index is the `buttons` stop index. */
const BUTTON_TYPES: Action["type"][] = ["to_battle", "end_battle", "end_turn"];

/** Rows tried first when there is no previous position to keep. */
const START_ROWS: Row[] = ["hand", "myField", "buttons", "myEnv", "mySpells", "oppField"];

/** Slot ids holding a unit; empty slots are never a stop of their own. */
const filled = (field: PlayerView["me"]["field"]) =>
	field.slice(0, FIELD_SLOTS).flatMap((unit, index) => (unit ? [index] : []));
/** Phép/Bẫy zones holding a card; like slots, an empty zone is never a stop. */
const filledSpells = (spells: PlayerView["me"]["spells"] | undefined) =>
	(spells ?? []).slice(0, SPELL_SLOTS).flatMap((zone, index) => (zone ? [index] : []));
const range = (n: number) => Array.from({ length: n }, (_, i) => i);
const uniqueSorted = (xs: number[]) => [...new Set(xs)].sort((a, b) => a - b);

/**
 * The stops of each row. With an empty `legal` (not your turn, or the game is over) every
 * visible card is a stop so it can be inspected (the spell and environment zones included);
 * otherwise only places that hold a legal action (a spell zone only for a continuous spell's activation).
 */
export function cursorStops(view: PlayerView, legal: Action[]): Record<Row, number[]> {
	if (legal.length === 0) {
		return {
			hand: range(view.me.hand?.length ?? 0),
			myField: filled(view.me.field),
			oppField: filled(view.opponent.field),
			oppHp: [],
			buttons: [],
			mySpells: filledSpells(view.me.spells),
			oppSpells: filledSpells(view.opponent.spells),
			myEnv: view.me.env ? [0] : [],
			oppEnv: view.opponent.env ? [0] : [],
		};
	}
	const hand: number[] = [];
	const myField: number[] = [];
	const buttons: number[] = [];
	let myEnv: number[] = [];
	const mySpells: number[] = [];
	for (const a of legal) {
		if (isEnvActivation(a)) myEnv = [0];
		else if (isZoneActivation(a)) mySpells.push(zoneOf(a));
		else if (a.type === "summon" || a.type === "summon_opp" || a.type === "summon_free" || a.type === "discard" || a.type === "cast" || a.type === "set") hand.push(a.hand_idx);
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
		mySpells: uniqueSorted(mySpells),
		oppSpells: [],
		myEnv,
		oppEnv: [],
	};
}

/** The activation of your own environment's "Mỗi lượt" effect (`activate:env`), offered from its zone. */
export const isEnvActivation = (a: Action) => a.type === "activate" && a.id === "activate:env";

/** The activation of a continuous spell's "Mỗi lượt" effect (`activate:zone:<n>`), offered from its zone. */
export const isZoneActivation = (a: Action) => a.type === "activate" && a.id.startsWith("activate:zone:");
/** The Phép/Bẫy zone a zone activation names. */
const zoneOf = (a: Action) => Number(a.id.slice("activate:zone:".length));

/**
 * The menu entries of one stop, in `legal` order. All attacks of one attacker collapse into a
 * single entry (its first attack), which opens target picking instead of being sent. Likewise
 * the summons of one hand card collapse into one entry (its first summon), which opens the
 * sacrifice step (when it costs monsters), then the slot step (when more than one slot is empty),
 * then the stance pick (WEB-023: slot first, then stance). The casts of one equip spell (one
 * per target monster) collapse into one entry, which opens the target step when there is more
 * than one target. A discard, a set or any other cast is one entry, sent as is.
 */
export function actionsAt(pos: CursorPos, legal: Action[]): Action[] {
	switch (pos.row) {
		case "hand": {
			let summonSeen = false;
			let summonOppSeen = false;
			let summonFreeSeen = false;
			let equipSeen = false;
			return legal.filter((a) => {
				// RUL-031: the summon_opp actions of one hand card collapse into one entry too.
				if (a.type === "summon_opp") {
					if (a.hand_idx !== pos.idx || summonOppSeen) return false;
					summonOppSeen = true;
					return true;
				}
				// EFX-076: so do its summon_free actions.
				if (a.type === "summon_free") {
					if (a.hand_idx !== pos.idx || summonFreeSeen) return false;
					summonFreeSeen = true;
					return true;
				}
				if (a.type === "cast" && a.field_idx >= 0) {
					if (a.hand_idx !== pos.idx || equipSeen) return false;
					equipSeen = true;
					return true;
				}
				if (a.type === "discard" || a.type === "cast" || a.type === "set") return a.hand_idx === pos.idx;
				if (a.type !== "summon" || a.hand_idx !== pos.idx || summonSeen) return false;
				summonSeen = true;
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
		case "myEnv":
			return legal.filter(isEnvActivation);
		case "mySpells":
			return legal.filter((a) => isZoneActivation(a) && zoneOf(a) === pos.idx);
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

/** The casts of one equip spell in hand: one per monster it may go on, in `legal` order. */
function equipCastsOf(handIdx: number, legal: Action[]): Action[] {
	return legal.filter((a) => a.type === "cast" && a.hand_idx === handIdx && a.field_idx >= 0);
}

/** The hand card's menu again, focused on its cast entry. */
function menuAtCast(at: CursorPos, legal: Action[]): CursorState {
	const actions = actionsAt(at, legal);
	const focusedIdx = Math.max(
		actions.findIndex((a) => a.type === "cast"),
		0,
	);
	return { pos: at, mode: { kind: "menu", at, actions, focusedIdx } };
}

/**
 * How a summon's steps run: `opp` walks the opponent's row (a summon_opp, RUL-031, or a
 * `summon_to: opponent` card, WEB-028), `via` reads the summon_opp (or summon_free, EFX-076) actions
 * instead of the summons.
 * Both absent for a summon onto your own field, so its modes keep their shape.
 */
export type Flow = { opp?: true; via?: "summon_opp" | "summon_free" };
const viaOf = (flow: Flow): Action["type"] => flow.via ?? "summon";
const rowOf = (opp?: true): "myField" | "oppField" => (opp ? "oppField" : "myField");
const flowOf = (flow: Flow): Flow => ({ ...(flow.opp && { opp: flow.opp }), ...(flow.via && { via: flow.via }) });

/** The summons of one hand card in one stance: one per empty slot, in `legal` order. */
function summonsOf(handIdx: number, stance: string, legal: Action[], flow: Flow = {}): Action[] {
	return legal.filter((a) => a.type === viaOf(flow) && a.hand_idx === handIdx && a.stance === stance);
}

const sameSlots = (a: number[] | undefined, b: number[]) => a !== undefined && a.length === b.length && a.every((slot, index) => slot === b[index]);

/** The sacrifice step of one stance, read from `legal` alone; undefined when no legal summon costs monsters. */
function sacrificeStep(handIdx: number, stance: string, menuAt: CursorPos, chosen: number[], legal: Action[], flow: Flow = {}): CursorState | undefined {
	const summons = summonsOf(handIdx, stance, legal, flow).filter((a) => a.sacrifice !== undefined && a.sacrifice.length > 0);
	if (summons.length === 0) return undefined;
	// Only slots that keep the choice so far extendable to a legal set: a full choice is then always legal.
	const extendable = summons.filter((a) => chosen.every((slot) => a.sacrifice?.includes(slot)));
	if (extendable.length === 0) return undefined;
	const candidates = uniqueSorted(extendable.flatMap((a) => a.sacrifice ?? []));
	return {
		pos: { row: rowOf(flow.opp), idx: candidates[0] },
		mode: { kind: "sacrifice", handIdx, stance, need: extendable[0].sacrifice?.length ?? 0, candidates, chosen, idx: 0, menuAt, ...flowOf(flow) },
	};
}

/** The hand card's menu again, focused on its summon entry (or the first entry). */
function menuAtStance(at: CursorPos, _stance: string, legal: Action[], flow: Flow = {}): CursorState {
	const actions = actionsAt(at, legal);
	const focusedIdx = Math.max(
		actions.findIndex((a) => a.type === viaOf(flow)),
		0,
	);
	return { pos: at, mode: { kind: "menu", at, actions, focusedIdx } };
}

/** Every summon of one hand card that lands in `slot`, either stance, keeping the sacrifice `chosen`. */
function summonsAtSlot(handIdx: number, slot: number, chosen: number[] | undefined, legal: Action[], flow: Flow = {}): Action[] {
	return legal.filter(
		(a) => a.type === viaOf(flow) && a.hand_idx === handIdx && a.field_idx === slot && (chosen === undefined || sameSlots(a.sacrifice, chosen)),
	);
}

/**
 * After the slot (WEB-023): the stance pick, a menu at the hand card with that slot's summons, or the
 * summon itself when only one stance is legal. `slots` is the slot step to go back to (one slot: none).
 */
function afterSlot(handIdx: number, slot: number, chosen: number[] | undefined, slots: number[], menuAt: CursorPos, legal: Action[], flow: Flow = {}): { state: CursorState; send?: string } | undefined {
	const summons = summonsAtSlot(handIdx, slot, chosen, legal, flow);
	if (summons.length === 0) return undefined;
	if (summons.length === 1) return { state: browse(menuAt), send: summons[0].id };
	return { state: { pos: menuAt, mode: { kind: "menu", at: menuAt, actions: summons, focusedIdx: 0, pick: { handIdx, slot, chosen, slots, ...flowOf(flow) } } } };
}

/** Nearest value of `stops` to `idx`; ties go to the lower one. */
function nearest(stops: number[], idx: number): number {
	return stops.reduce((best, s) => (Math.abs(s - idx) < Math.abs(best - idx) ? s : best), stops[0]);
}

/** The stops of one line, left to right. */
function lineStops(line: Row[], stops: Record<Row, number[]>): CursorPos[] {
	return line.flatMap((row) => stops[row].map((idx) => ({ row, idx }))).sort((a, b) => column(a) - column(b));
}

/** The stop of `line` nearest to `pos` horizontally; ties go to the left one. */
function nearestIn(line: CursorPos[], pos: CursorPos): CursorPos {
	const x = column(pos);
	return line.reduce((best, s) => (Math.abs(column(s) - x) < Math.abs(column(best) - x) ? s : best), line[0]);
}

/** `pos` if it is still a stop, else the nearest stop: same row first, then its line, then the closest line. */
function anchor(pos: CursorPos, stops: Record<Row, number[]>): CursorPos {
	if (stops[pos.row].length > 0) return { row: pos.row, idx: nearest(stops[pos.row], pos.idx) };
	const at = lineOf(pos.row);
	const lines = LINES.map((line) => lineStops(line, stops))
		.map((line, index) => ({ line, distance: Math.abs(index - at) }))
		.filter(({ line }) => line.length > 0)
		.sort((a, b) => a.distance - b.distance);
	if (lines.length === 0) return pos;
	return nearestIn(lines[0].line, pos);
}

/** Where the cursor starts for a new `legal`: the first stop, hand first. */
export function initialCursor(view: PlayerView, legal: Action[]): CursorState {
	const stops = cursorStops(view, legal);
	const row = START_ROWS.find((r) => stops[r].length > 0) ?? "hand";
	return { pos: { row, idx: stops[row][0] ?? 0 }, mode: { kind: "browse" } };
}

const browse = (pos: CursorPos): CursorState => ({ pos, mode: { kind: "browse" } });

function moveBrowse(pos: CursorPos, e: "left" | "right" | "up" | "down", stops: Record<Row, number[]>): CursorPos {
	const at = lineOf(pos.row);
	if (e === "left" || e === "right") {
		const line = at >= 0 ? lineStops(LINES[at], stops) : [];
		const here = line.findIndex((stop) => stop.row === pos.row && stop.idx === pos.idx);
		if (here < 0) return anchor(pos, stops);
		return line[here + (e === "right" ? 1 : -1)] ?? pos;
	}
	const step = e === "down" ? 1 : -1;
	for (let l = at + step; l >= 0 && l < LINES.length; l += step) {
		const line = lineStops(LINES[l], stops);
		if (line.length > 0) return nearestIn(line, pos);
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
		// The slot and target steps sit on slots that are not stops: go back to their hand card.
		return { state: browse(anchor(mode.kind === "slot" || mode.kind === "sacrifice" || mode.kind === "equip" ? mode.menuAt : s.pos, stops)) };
	}
	if (e === "view") {
		if (mode.kind === "view") return { state: browse(anchor(mode.back, stops)) };
		const back: CursorPos =
			mode.kind === "menu"
				? mode.at
				: mode.kind === "target"
					? { row: "myField", idx: mode.attackerIdx }
					: mode.kind === "slot" || mode.kind === "sacrifice" || mode.kind === "equip"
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
			if (e === "esc" && mode.pick) {
				const { handIdx, slot, chosen, slots } = mode.pick;
				const flow = flowOf(mode.pick);
				const stance = mode.actions[0]?.stance ?? "attack";
				if (slots.length > 1) {
					return { state: { pos: { row: rowOf(flow.opp), idx: slot }, mode: { kind: "slot", handIdx, stance, slots, idx: Math.max(slots.indexOf(slot), 0), menuAt: mode.at, ...(chosen && { chosen }), ...flow } } };
				}
				if (chosen) return { state: sacrificeStep(handIdx, stance, mode.at, chosen, ctx.legal, flow) ?? browse(anchor(mode.at, stops)) };
				return { state: menuAtStance(mode.at, stance, ctx.legal, flow) };
			}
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
			if (mode.pick) {
				// The stance pick: its entries are final summons.
				if (!ctx.legal.some((a) => a.id === action.id)) return stale;
				return { state: browse(mode.at), send: action.id };
			}
			if (action.type === "summon" || action.type === "summon_opp" || action.type === "summon_free") {
				// The entry stands for every summon of the card; slots and stances come from `legal` (WEB-023:
				// sacrifice step, then slot step, then stance pick). A summon_opp (RUL-031) runs the same steps
				// on the opponent's row; so does a summon_to: opponent card's slot step (WEB-028).
				const flow: Flow =
					action.type === "summon_opp"
						? { opp: true, via: "summon_opp" }
						: action.type === "summon_free"
							? { via: "summon_free" }
						: ctx.view.me.hand?.[action.hand_idx]?.summon_to === "opponent"
							? { opp: true }
							: {};
				const summons = ctx.legal.filter((a) => a.type === action.type && a.hand_idx === action.hand_idx);
				if (summons.length === 0) return stale;
				const sacrifice = sacrificeStep(action.hand_idx, action.stance, mode.at, [], ctx.legal, flow);
				if (sacrifice) return { state: sacrifice };
				const slots = uniqueSorted(summons.map((a) => a.field_idx));
				if (slots.length === 1) return afterSlot(action.hand_idx, slots[0], undefined, slots, mode.at, ctx.legal, flow) ?? stale;
				return {
					state: {
						pos: { row: rowOf(flow.opp), idx: slots[0] },
						mode: { kind: "slot", handIdx: action.hand_idx, stance: action.stance, slots, idx: 0, menuAt: mode.at, ...flow },
					},
				};
			}
			if (!ctx.legal.some((a) => a.id === action.id)) return stale;
			if (action.type === "cast" && action.field_idx >= 0) {
				// The entry stands for every cast of this equip; its target monsters come from `legal`.
				const casts = equipCastsOf(action.hand_idx, ctx.legal);
				if (casts.length === 1) return { state: browse(mode.at), send: casts[0].id };
				const slots = uniqueSorted(casts.map((a) => a.field_idx));
				// An opponent equip (EFX-068) targets the opponent's monsters.
				const row = ctx.view.me.hand?.[action.hand_idx]?.equip?.opponent ? "oppField" : "myField";
				return {
					state: { pos: { row, idx: slots[0] }, mode: { kind: "equip", handIdx: action.hand_idx, slots, idx: 0, menuAt: mode.at, row } },
				};
			}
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
			if (e === "esc") return { state: menuAtStance(mode.menuAt, mode.stance, ctx.legal, flowOf(mode)) };
			if (e === "left" || e === "right") {
				const idx = Math.min(Math.max(mode.idx + (e === "right" ? 1 : -1), 0), mode.candidates.length - 1);
				return { state: { pos: { row: rowOf(mode.opp), idx: mode.candidates[idx] }, mode: { ...mode, idx } } };
			}
			if (e !== "enter") return { state: s };
			// The step is a snapshot of `legal`: rebuild it, and drop it if no summon still costs monsters.
			const step = sacrificeStep(mode.handIdx, mode.stance, mode.menuAt, mode.chosen, ctx.legal, flowOf(mode));
			if (!step || step.mode.kind !== "sacrifice") return { state: browse(anchor(mode.menuAt, stops)) };
			const slot = mode.candidates[mode.idx];
			const has = mode.chosen.includes(slot);
			const chosen = has ? mode.chosen.filter((x) => x !== slot) : uniqueSorted([...mode.chosen, slot]);
			const grown = sacrificeStep(mode.handIdx, mode.stance, mode.menuAt, chosen, ctx.legal, flowOf(mode));
			// No legal set holds this choice: ignore the pick rather than stall on a full selection.
			if (!grown || grown.mode.kind !== "sacrifice") return { state: has ? browse(anchor(mode.menuAt, stops)) : s };
			const at = Math.max(grown.mode.candidates.indexOf(slot), 0);
			const next: CursorState = { pos: { row: rowOf(mode.opp), idx: grown.mode.candidates[at] }, mode: { ...grown.mode, idx: at, chosen } };
			// Complete once the choice is exactly a legal set: legal sets are minimal (RUL-014), so none
			// holds another and a complete choice can never grow into a bigger legal one.
			const matching = summonsOf(mode.handIdx, mode.stance, ctx.legal, flowOf(mode)).filter((a) => sameSlots(a.sacrifice, chosen));
			if (matching.length === 0) return { state: next };
			const slots = uniqueSorted(matching.map((a) => a.field_idx));
			if (slots.length === 1) return afterSlot(mode.handIdx, slots[0], chosen, slots, mode.menuAt, ctx.legal, flowOf(mode)) ?? { state: next };
			return {
				state: {
					pos: { row: rowOf(mode.opp), idx: slots[0] },
					mode: { kind: "slot", handIdx: mode.handIdx, stance: mode.stance, slots, idx: 0, menuAt: mode.menuAt, chosen, ...flowOf(mode) },
				},
			};
		}
		case "equip": {
			if (e === "esc") return { state: menuAtCast(mode.menuAt, ctx.legal) };
			if (e === "left" || e === "right") {
				const idx = Math.min(Math.max(mode.idx + (e === "right" ? 1 : -1), 0), mode.slots.length - 1);
				return { state: { pos: { row: mode.row, idx: mode.slots[idx] }, mode: { ...mode, idx } } };
			}
			if (e !== "enter") return { state: s };
			// The step is a snapshot of `legal`, like a menu: a cast that left it is dropped.
			const chosen = equipCastsOf(mode.handIdx, ctx.legal).find((a) => a.field_idx === mode.slots[mode.idx]);
			if (!chosen) return { state: browse(anchor(mode.menuAt, stops)) };
			return { state: browse(mode.menuAt), send: chosen.id };
		}
		case "slot": {
			if (e === "esc") {
				if (mode.chosen === undefined) return { state: menuAtStance(mode.menuAt, mode.stance, ctx.legal, flowOf(mode)) };
				// Back to the sacrifice step with the choice kept.
				return { state: sacrificeStep(mode.handIdx, mode.stance, mode.menuAt, mode.chosen, ctx.legal, flowOf(mode)) ?? browse(anchor(mode.menuAt, stops)) };
			}
			if (e === "left" || e === "right") {
				const idx = Math.min(Math.max(mode.idx + (e === "right" ? 1 : -1), 0), mode.slots.length - 1);
				return { state: { pos: { row: rowOf(mode.opp), idx: mode.slots[idx] }, mode: { ...mode, idx } } };
			}
			if (e !== "enter") return { state: s };
			// The step is a snapshot of `legal`, like a menu: a slot whose summons left it is dropped.
			return afterSlot(mode.handIdx, mode.slots[mode.idx], mode.chosen, mode.slots, mode.menuAt, ctx.legal, flowOf(mode)) ?? { state: browse(anchor(mode.menuAt, stops)) };
		}
	}
}

/** The `DuelTable` props (`cursor`, `menu`, `targeting`, `slotPicking`, `sacrificing`, `equipping`) for one cursor state. */
export function toTableProps(s: CursorState): {
	cursor: CursorPos;
	menu?: { actions: Action[]; focusedIdx: number; stancePick?: boolean };
	targeting?: { attackerIdx: number; targetIdxs: number[]; direct?: boolean };
	slotPicking?: { slots: number[]; handIdx: number; stance: string; chosen?: number[]; opponent?: true };
	sacrificing?: { need: number; candidates: number[]; chosen: number[]; handIdx: number; stance: string; opponent?: true };
	equipping?: { handIdx: number; slots: number[]; opponent?: boolean };
	viewing: boolean;
} {
	const { mode } = s;
	if (mode.kind === "equip") return { cursor: s.pos, equipping: { handIdx: mode.handIdx, slots: mode.slots, ...(mode.row === "oppField" && { opponent: true }) }, viewing: false };
	if (mode.kind === "slot") {
		const slotPicking = { slots: mode.slots, handIdx: mode.handIdx, stance: mode.stance, ...(mode.chosen && { chosen: mode.chosen }), ...(mode.opp && { opponent: mode.opp }) };
		return { cursor: s.pos, slotPicking, viewing: false };
	}
	if (mode.kind === "sacrifice") {
		const { need, candidates, chosen, handIdx, stance } = mode;
		return { cursor: s.pos, sacrificing: { need, candidates, chosen, handIdx, stance, ...(mode.opp && { opponent: mode.opp }) }, viewing: false };
	}
	if (mode.kind === "menu") {
		return { cursor: mode.at, menu: { actions: mode.actions, focusedIdx: mode.focusedIdx, ...(mode.pick && { stancePick: true }) }, viewing: false };
	}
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
