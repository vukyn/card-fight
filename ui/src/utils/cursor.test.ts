import { describe, expect, it } from "vitest";
import type { Action, PlayerView, Scenario, Stance } from "@/types";
import { card, SCENARIOS } from "@/fixtures";
import {
	actionsAt,
	cursorReducer,
	cursorStops,
	initialCursor,
	isZoneActivation,
	toTableProps,
	type CursorEvent,
	type CursorState,
} from "@/utils/cursor";

const MOVES: CursorEvent[] = ["left", "right", "up", "down", "enter", "esc"];
const PHASE_IDS = new Set(["to_battle", "end_battle", "end_turn"]);

/** Every state reachable from `start` in at most `depth` events, and every id sent on the way. */
function explore(start: CursorState, ctx: { view: PlayerView; legal: Action[] }, depth = 40) {
	const sent = new Map<string, CursorState>();
	const seen = new Set<string>([JSON.stringify(start)]);
	let frontier = [start];
	for (let step = 0; step < depth && frontier.length > 0; step++) {
		const next: CursorState[] = [];
		for (const state of frontier) {
			for (const e of MOVES) {
				const out = cursorReducer(state, e, ctx);
				if (out.send !== undefined) {
					if (!sent.has(out.send)) sent.set(out.send, state);
					continue;
				}
				const key = JSON.stringify(out.state);
				if (seen.has(key)) continue;
				seen.add(key);
				next.push(out.state);
			}
		}
		frontier = next;
	}
	return { sent, states: [...seen].map((s) => JSON.parse(s) as CursorState) };
}

function startStates(view: PlayerView, legal: Action[]): CursorState[] {
	const stops = cursorStops(view, legal);
	return (Object.keys(stops) as (keyof typeof stops)[]).flatMap((row) =>
		stops[row].map((idx) => ({ pos: { row, idx }, mode: { kind: "browse" } }) as CursorState),
	);
}

const playable = (Object.entries(SCENARIOS) as [string, Scenario][]).filter(([, s]) => s.legal.length > 0);

const activateField = (slot: number): Action => ({
	id: `activate:field:${slot}`,
	type: "activate",
	hand_idx: -1,
	field_idx: slot,
	attacker_idx: -1,
	target_idx: -1,
	grave_idx: -1,
	direct: false,
	stance: "",
});

const castHand = (handIdx: number): Action => ({
	id: `cast:${handIdx}`,
	type: "cast",
	hand_idx: handIdx,
	field_idx: -1,
	attacker_idx: -1,
	target_idx: -1,
	grave_idx: -1,
	direct: false,
	stance: "",
});

describe("cursor", () => {
	it("a hand card whose only action is cast is a stop, its menu offers it once and Enter sends it", () => {
		const view = SCENARIOS.myMain1.view;
		const legal = [castHand(1), ...SCENARIOS.myMain1.legal.filter((a) => a.type === "end_turn")];
		expect(cursorStops(view, legal).hand).toEqual([1]);
		expect(actionsAt({ row: "hand", idx: 1 }, legal).map((a) => a.id)).toEqual(["cast:1"]);
		const ctx = { view, legal };
		const opened = cursorReducer({ pos: { row: "hand", idx: 1 }, mode: { kind: "browse" } }, "enter", ctx);
		expect(opened.send).toBeUndefined();
		expect(opened.state.mode.kind === "menu" && opened.state.mode.actions.map((a) => a.id)).toEqual(["cast:1"]);
		const sent = cursorReducer(opened.state, "enter", ctx);
		expect(sent.send).toBe("cast:1");
		expect(sent.state.mode.kind).toBe("browse");
	});

	it("a hand trap's set is one Úp entry, sent at once with no zone step", () => {
		const view = SCENARIOS.myMain1.view;
		const set: Action = { ...castHand(1), id: "set:1", type: "set" };
		const legal = [set, ...SCENARIOS.myMain1.legal.filter((a) => a.type === "end_turn")];
		expect(cursorStops(view, legal).hand).toEqual([1]);
		expect(actionsAt({ row: "hand", idx: 1 }, legal).map((a) => a.id)).toEqual(["set:1"]);
		const ctx = { view, legal };
		const opened = cursorReducer({ pos: { row: "hand", idx: 1 }, mode: { kind: "browse" } }, "enter", ctx);
		expect(opened.state.mode.kind === "menu" && opened.state.mode.actions.map((a) => a.id)).toEqual(["set:1"]);
		const sent = cursorReducer(opened.state, "enter", ctx);
		expect(sent.send).toBe("set:1");
		expect(sent.state.mode.kind).toBe("browse");
	});

	it("a cast sits beside the summons of the same hand card", () => {
		const s = SCENARIOS.myMain1;
		const summons = actionsAt({ row: "hand", idx: 0 }, s.legal);
		const legal = [...s.legal, castHand(0)];
		expect(actionsAt({ row: "hand", idx: 0 }, legal).map((a) => a.id)).toEqual([...summons.map((a) => a.id), "cast:0"]);
	});

	it("a field unit whose only action is activate is a stop and its menu offers it", () => {
		const view = SCENARIOS.myMain1.view;
		const slot = view.me.field.findIndex((unit) => unit !== null);
		const legal = [activateField(slot)];
		expect(cursorStops(view, legal).myField).toEqual([slot]);
		expect(actionsAt({ row: "myField", idx: slot }, legal).map((a) => a.id)).toEqual([`activate:field:${slot}`]);
	});

	it("a continuous spell zone is a stop with an activation only while activate:zone:<n> is legal", () => {
		const base = SCENARIOS.myMain1.view;
		const spell = base.me.hand![0];
		const view = { ...base, me: { ...base.me, spells: [null, { card: spell, equip_to: -1 }, null] } };
		const legal = [{ ...activateField(-1), id: "activate:zone:1" }];
		expect(cursorStops(view, legal).mySpells).toEqual([1]);
		expect(actionsAt({ row: "mySpells", idx: 1 }, legal).map((a) => a.id)).toEqual(["activate:zone:1"]);
		expect(actionsAt({ row: "mySpells", idx: 0 }, legal)).toEqual([]);
		expect(cursorStops(view, SCENARIOS.myMain1.legal).mySpells).toEqual([]);
		expect(isZoneActivation(legal[0])).toBe(true);
		expect(isZoneActivation({ ...legal[0], id: "activate:env" })).toBe(false);
	});

	it("your environment is a stop with an activation only while activate:env is legal", () => {
		const base = SCENARIOS.myMain1.view;
		const view = { ...base, me: { ...base.me, env: base.me.hand?.[0] } };
		const legal = [{ ...activateField(-1), id: "activate:env" }];
		expect(cursorStops(view, legal).myEnv).toEqual([0]);
		expect(actionsAt({ row: "myEnv", idx: 0 }, legal).map((a) => a.id)).toEqual(["activate:env"]);
		expect(cursorStops(view, SCENARIOS.myMain1.legal).myEnv).toEqual([]);
		expect(initialCursor(view, legal).pos).toEqual({ row: "myEnv", idx: 0 });
	});

	it("has playable scenarios to walk", () => {
		expect(playable.length).toBeGreaterThan(3);
	});

	it.each(playable)("every legal action is reachable (%s)", (_, s) => {
		const ctx = { view: s.view, legal: s.legal };
		const sent = new Set<string>();
		const viaButtons = new Set<string>();
		for (const start of startStates(s.view, s.legal)) {
			for (const [id, from] of explore(start, ctx).sent) {
				sent.add(id);
				if (from.pos.row === "buttons") viaButtons.add(id);
			}
		}
		const ids = s.legal.map((a) => a.id);
		expect([...sent].sort()).toEqual([...ids].sort());
		expect([...viaButtons].sort()).toEqual(ids.filter((id) => PHASE_IDS.has(id)).sort());
		// Starting from the initial cursor alone must reach the same set.
		const fromInitial = explore(initialCursor(s.view, s.legal), ctx).sent;
		expect([...fromInitial.keys()].sort()).toEqual([...ids].sort());
	});

	it("direct attack targets the HP box", () => {
		const s = SCENARIOS.myBattleDirect;
		const ctx = { view: s.view, legal: s.legal };
		let state: CursorState = { pos: { row: "myField", idx: 0 }, mode: { kind: "browse" } };
		state = cursorReducer(state, "enter", ctx).state;
		expect(state.mode.kind).toBe("menu");
		if (state.mode.kind !== "menu") return;
		const attackIdx = state.mode.actions.findIndex((a) => a.type === "attack");
		expect(attackIdx).toBeGreaterThanOrEqual(0);
		while (state.mode.kind === "menu" && state.mode.focusedIdx < attackIdx) {
			state = cursorReducer(state, "down", ctx).state;
		}
		state = cursorReducer(state, "enter", ctx).state;
		expect(state.mode).toEqual({ kind: "target", attackerIdx: 0, targets: [{ row: "oppHp", idx: 0 }], idx: 0 });
		expect(state.pos).toEqual({ row: "oppHp", idx: 0 });
		expect(toTableProps(state).targeting).toEqual({ attackerIdx: 0, targetIdxs: [], direct: true });
		const out = cursorReducer(state, "enter", ctx);
		expect(out.send).toBe("attack:0:direct");
	});

	it("attack targets are the attacker's legal target slots, and esc steps back", () => {
		const s = SCENARIOS.myBattle;
		const ctx = { view: s.view, legal: s.legal };
		let state: CursorState = { pos: { row: "myField", idx: 0 }, mode: { kind: "browse" } };
		state = cursorReducer(state, "enter", ctx).state;
		expect(state.mode.kind === "menu" && state.mode.actions.length).toBe(1);
		state = cursorReducer(state, "enter", ctx).state;
		expect(state.mode.kind).toBe("target");
		expect(toTableProps(state).targeting).toEqual({ attackerIdx: 0, targetIdxs: [0, 1], direct: false });
		state = cursorReducer(state, "right", ctx).state;
		expect(state.pos).toEqual({ row: "oppField", idx: 1 });
		expect(cursorReducer(state, "enter", ctx).send).toBe("attack:0:1");
		state = cursorReducer(state, "esc", ctx).state;
		expect(state.mode.kind).toBe("menu");
		expect(state.pos).toEqual({ row: "myField", idx: 0 });
		state = cursorReducer(state, "esc", ctx).state;
		expect(state).toEqual({ pos: { row: "myField", idx: 0 }, mode: { kind: "browse" } });
	});

	it("end phase forces hand", () => {
		const s = SCENARIOS.myEndDiscard;
		const ctx = { view: s.view, legal: s.legal };
		const start = initialCursor(s.view, s.legal);
		expect(start.pos.row).toBe("hand");
		const opened = cursorReducer(start, "enter", ctx).state;
		expect(opened.mode.kind).toBe("menu");
		if (opened.mode.kind !== "menu") return;
		expect(opened.mode.actions.map((a) => a.id)).toEqual([`discard:${start.pos.idx}`]);
		// A legal change into the end phase also pulls the cursor to the hand.
		const fromButtons: CursorState = { pos: { row: "buttons", idx: 2 }, mode: { kind: "browse" } };
		expect(cursorReducer(fromButtons, { legalChanged: true }, ctx).state.pos.row).toBe("hand");
		expect(cursorStops(s.view, s.legal).myField).toEqual([]);
	});

	it("legal change closes menu and re-anchors", () => {
		const s = SCENARIOS.myMain1;
		let state: CursorState = { pos: { row: "hand", idx: 2 }, mode: { kind: "browse" } };
		state = cursorReducer(state, "enter", { view: s.view, legal: s.legal }).state;
		expect(state.mode.kind).toBe("menu");
		const legal = s.legal.filter((a) => a.hand_idx !== 2);
		const out = cursorReducer(state, { legalChanged: true }, { view: s.view, legal });
		expect(out.send).toBeUndefined();
		expect(out.state.mode.kind).toBe("browse");
		expect(cursorStops(s.view, legal)[out.state.pos.row]).toContain(out.state.pos.idx);
		expect(out.state.pos).toEqual({ row: "hand", idx: 1 });
		// A position still legal is kept.
		const kept = cursorReducer(
			{ pos: { row: "hand", idx: 1 }, mode: { kind: "browse" } },
			{ legalChanged: true },
			{ view: s.view, legal },
		);
		expect(kept.state.pos).toEqual({ row: "hand", idx: 1 });
	});

	it("a menu never sends an action that left legal", () => {
		const s = SCENARIOS.myMain1;
		const opened = cursorReducer(
			{ pos: { row: "hand", idx: 2 }, mode: { kind: "browse" } },
			"enter",
			{ view: s.view, legal: s.legal },
		).state;
		const legal = s.legal.filter((a) => a.hand_idx !== 2);
		const out = cursorReducer(opened, "enter", { view: s.view, legal });
		expect(out.send).toBeUndefined();
		expect(out.state.mode.kind).toBe("browse");
		expect(cursorStops(s.view, legal)[out.state.pos.row]).toContain(out.state.pos.idx);

		// An attack entry whose attacks are all gone does not enter target mode.
		const b = SCENARIOS.myBattle;
		const menu = cursorReducer(
			{ pos: { row: "myField", idx: 0 }, mode: { kind: "browse" } },
			"enter",
			{ view: b.view, legal: b.legal },
		).state;
		const noAttacks = b.legal.filter((a) => a.type !== "attack");
		const after = cursorReducer(menu, "enter", { view: b.view, legal: noAttacks });
		expect(after.send).toBeUndefined();
		expect(after.state.mode.kind).toBe("browse");
	});

	it("claude turn browse", () => {
		const s = SCENARIOS.claudeTurnAttack;
		expect(s.legal).toEqual([]);
		const ctx = { view: s.view, legal: s.legal };
		const stops = cursorStops(s.view, s.legal);
		expect(stops.hand).toEqual(s.view.me.hand!.map((_, i) => i));
		const filled = (field: typeof s.view.me.field) => field.flatMap((u, i) => (u ? [i] : []));
		expect(stops.myField).toEqual(filled(s.view.me.field));
		expect(stops.oppField).toEqual(filled(s.view.opponent.field));
		expect(stops.buttons).toEqual([]);
		expect(stops.oppHp).toEqual([]);
		const { sent, states } = explore(initialCursor(s.view, s.legal), ctx);
		expect(sent.size).toBe(0);
		expect(states.every((st) => st.mode.kind === "browse")).toBe(true);
		const visited = new Set(states.map((st) => `${st.pos.row}:${st.pos.idx}`));
		const expected = [
			...stops.hand.map((i) => `hand:${i}`),
			...stops.myField.map((i) => `myField:${i}`),
			...stops.oppField.map((i) => `oppField:${i}`),
		];
		expect([...visited].sort()).toEqual(expected.sort());
	});

	it("no stop on inactive units", () => {
		const s = SCENARIOS.myMain1;
		// The golem (slot 1) already changed stance and has no attack in main1.
		expect(s.view.me.field[1]?.stance_changed).toBe(true);
		expect(cursorStops(s.view, s.legal).myField).toEqual([0]);
		expect(actionsAt({ row: "myField", idx: 1 }, s.legal)).toEqual([]);
	});

	it("buttons keep their fixed slots and open a confirm menu", () => {
		const s = SCENARIOS.myMain1;
		const ctx = { view: s.view, legal: s.legal };
		expect(cursorStops(s.view, s.legal).buttons).toEqual([0, 2]);
		const opened = cursorReducer({ pos: { row: "buttons", idx: 2 }, mode: { kind: "browse" } }, "enter", ctx);
		expect(opened.send).toBeUndefined();
		expect(toTableProps(opened.state).menu?.actions.map((a) => a.id)).toEqual(["end_turn"]);
		expect(cursorReducer(opened.state, "enter", ctx).send).toBe("end_turn");
	});

	describe("summon slot", () => {
		const gap = SCENARIOS.fieldGap;
		const gapCtx = { view: gap.view, legal: gap.legal };
		const hand0: CursorState = { pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } };
		/** Hand card 0's menu, then the stance at `focusedIdx`. */
		const pickStance = (focusedIdx: number, ctx = gapCtx) => {
			let state = cursorReducer(hand0, "enter", ctx).state;
			for (let i = 0; i < focusedIdx; i++) state = cursorReducer(state, "down", ctx).state;
			return cursorReducer(state, "enter", ctx);
		};

		it("a hand card has one summon entry; the stance comes last (WEB-023)", () => {
			const empty = SCENARIOS.fieldEmpty;
			// Three empty slots, so six summons of card 0, but only one menu entry.
			expect(empty.legal.filter((a) => a.type === "summon" && a.hand_idx === 0)).toHaveLength(6);
			expect(actionsAt({ row: "hand", idx: 0 }, empty.legal).filter((a) => a.type === "summon")).toHaveLength(1);
			// Discard (end phase) keeps one entry per card.
			const end = SCENARIOS.myEndDiscard;
			expect(actionsAt({ row: "hand", idx: 1 }, end.legal).map((a) => a.id)).toEqual(["discard:1"]);
		});

		it("a single empty slot goes straight to the stance pick", () => {
			const s = SCENARIOS.myMain1;
			const ctx = { view: s.view, legal: s.legal };
			const menu = cursorReducer({ pos: { row: "hand", idx: 1 }, mode: { kind: "browse" } }, "enter", ctx).state;
			const pick = cursorReducer(menu, "enter", ctx);
			expect(pick.send).toBeUndefined();
			expect(pick.state.mode.kind === "menu" && pick.state.mode.pick?.slot).toBe(2);
			expect(toTableProps(pick.state).menu?.stancePick).toBe(true);
			expect(pick.state.mode.kind === "menu" && pick.state.mode.actions.map((a) => a.stance)).toEqual(["attack", "defense"]);
			const out = cursorReducer(cursorReducer(pick.state, "down", ctx).state, "enter", ctx);
			expect(out.send).toBe("summon:1:2:defense");
			expect(out.state).toEqual({ pos: { row: "hand", idx: 1 }, mode: { kind: "browse" } });
		});

		it("slot picking walks only empty slots", () => {
			const out = pickStance(0);
			expect(out.send).toBeUndefined();
			let state = out.state;
			expect(state.mode).toEqual({ kind: "slot", handIdx: 0, stance: "attack", slots: [0, 2], idx: 0, menuAt: { row: "hand", idx: 0 } });
			expect(state.pos).toEqual({ row: "myField", idx: 0 });
			expect(toTableProps(state)).toEqual({ cursor: { row: "myField", idx: 0 }, slotPicking: { slots: [0, 2], handIdx: 0, stance: "attack" }, viewing: false });
			// The middle slot holds the Wolf Pup, so `right` jumps over it.
			state = cursorReducer(state, "right", gapCtx).state;
			expect(state.pos).toEqual({ row: "myField", idx: 2 });
			expect(cursorReducer(state, "right", gapCtx).state).toEqual(state);
			for (const e of ["up", "down"] as const) expect(cursorReducer(state, e, gapCtx).state).toEqual(state);
			expect(cursorReducer(state, "left", gapCtx).state.pos).toEqual({ row: "myField", idx: 0 });
		});

		it("enter in slot picking opens that slot's stance pick", () => {
			let state = cursorReducer(pickStance(0).state, "right", gapCtx).state;
			const pick = cursorReducer(state, "enter", gapCtx);
			expect(pick.send).toBeUndefined();
			expect(pick.state.mode.kind === "menu" && pick.state.mode.actions.map((a) => a.id)).toEqual(["summon:0:2:attack", "summon:0:2:defense"]);
			expect(cursorReducer(pick.state, "enter", gapCtx).send).toBe("summon:0:2:attack");
			state = cursorReducer(pick.state, "down", gapCtx).state;
			const out = cursorReducer(state, "enter", gapCtx);
			expect(out.send).toBe("summon:0:2:defense");
			expect(out.state).toEqual(hand0);
		});

		it("esc steps back: stance pick to slot step, slot step to the menu", () => {
			const picking = cursorReducer(pickStance(0).state, "right", gapCtx).state;
			const pick = cursorReducer(picking, "enter", gapCtx).state;
			const backToSlot = cursorReducer(pick, "esc", gapCtx).state;
			expect(backToSlot.mode.kind).toBe("slot");
			expect(backToSlot.pos).toEqual({ row: "myField", idx: 2 });
			const back = cursorReducer(backToSlot, "esc", gapCtx).state;
			expect(back.pos).toEqual({ row: "hand", idx: 0 });
			expect(back.mode.kind).toBe("menu");
			if (back.mode.kind !== "menu") return;
			expect(back.mode.actions[back.mode.focusedIdx].type).toBe("summon");
			expect(cursorReducer(back, "esc", gapCtx).state).toEqual(hand0);
			// V from the slot step remembers the hand card.
			const viewing = cursorReducer(picking, "view", gapCtx).state;
			expect(cursorReducer(viewing, "esc", gapCtx).state).toEqual(hand0);
		});

		it("stale slot action is dropped", () => {
			const picking = cursorReducer(pickStance(0).state, "right", gapCtx).state;
			const legal = gap.legal.filter((a) => !(a.type === "summon" && a.field_idx === 2));
			const out = cursorReducer(picking, "enter", { view: gap.view, legal });
			expect(out.send).toBeUndefined();
			expect(out.state.mode.kind).toBe("browse");
			expect(cursorStops(gap.view, legal)[out.state.pos.row]).toContain(out.state.pos.idx);
			// A legal change while picking also closes the step.
			const changed = cursorReducer(picking, { legalChanged: true }, gapCtx);
			expect(changed.state).toEqual(hand0);
		});

		it("view stops skip empty slots", () => {
			const stops = cursorStops(gap.view, []);
			expect(stops.myField).toEqual([1]);
			expect(stops.oppField).toEqual([0, 2]);
			// With a legal list the empty slots are no stop either: a summon stops on the hand.
			expect(cursorStops(gap.view, gap.legal).myField).toEqual([1]);
			let state = cursorReducer({ pos: { row: "myField", idx: 1 }, mode: { kind: "browse" } }, "view", gapCtx).state;
			state = cursorReducer(state, "up", gapCtx).state;
			expect(state.pos.row).toBe("oppField");
			state = cursorReducer({ ...state, pos: { row: "oppField", idx: 0 } }, "right", gapCtx).state;
			expect(state.pos).toEqual({ row: "oppField", idx: 2 });
		});
	});

	describe("summon with a sacrifice", () => {
		const base = SCENARIOS.fieldGap;
		const summon = (slot: number, sacrifice: number[]): Action => ({
			id: `summon:0:${slot}:attack:${sacrifice.join(",")}`,
			type: "summon",
			hand_idx: 0,
			field_idx: slot,
			attacker_idx: -1,
			target_idx: -1,
			grave_idx: -1,
			direct: false,
			stance: "attack",
			sacrifice,
		});
		// Sacrifice two of three monsters: {0,1} and {0,2} may land in either freed slot, {1,2} only in slot 1.
		const legal = [summon(0, [0, 1]), summon(1, [0, 1]), summon(0, [0, 2]), summon(2, [0, 2]), summon(1, [1, 2])];
		const ctx = { view: base.view, legal };
		const hand0: CursorState = { pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } };
		const inSacrifice = () => cursorReducer(cursorReducer(hand0, "enter", ctx).state, "enter", ctx);
		const press = (state: CursorState, ...events: CursorEvent[]) => events.reduce((acc, e) => cursorReducer(acc.state, e, ctx), { state } as { state: CursorState; send?: string });

		it("a stance whose summons carry a sacrifice opens the sacrifice step", () => {
			const out = inSacrifice();
			expect(out.send).toBeUndefined();
			expect(out.state.mode).toEqual({
				kind: "sacrifice",
				handIdx: 0,
				stance: "attack",
				need: 2,
				candidates: [0, 1, 2],
				chosen: [],
				idx: 0,
				menuAt: { row: "hand", idx: 0 },
			});
			expect(toTableProps(out.state).sacrificing).toEqual({ need: 2, candidates: [0, 1, 2], chosen: [], handIdx: 0, stance: "attack" });
		});

		it("toggling 0 then 2 enters the slot step with the slots of the matching summons", () => {
			const out = press(inSacrifice().state, "enter", "right", "right", "enter");
			expect(out.send).toBeUndefined();
			expect(out.state.mode).toEqual({ kind: "slot", handIdx: 0, stance: "attack", slots: [0, 2], idx: 0, menuAt: { row: "hand", idx: 0 }, chosen: [0, 2] });
			expect(toTableProps(out.state).slotPicking).toEqual({ slots: [0, 2], handIdx: 0, stance: "attack", chosen: [0, 2] });
			// Enter in the slot step sends the summon of that slot and that sacrifice.
			expect(press(out.state, "right", "enter").send).toBe("summon:0:2:attack:0,2");
		});

		it("a single matching slot sends at once", () => {
			const out = press(inSacrifice().state, "right", "enter", "right", "enter");
			expect(out.send).toBe("summon:0:1:attack:1,2");
			expect(out.state).toEqual(hand0);
		});

		it("toggling a chosen candidate removes it", () => {
			const out = press(inSacrifice().state, "enter", "enter");
			expect(out.state.mode.kind === "sacrifice" && out.state.mode.chosen).toEqual([]);
		});

		it("Esc in the sacrifice step returns to the stance menu and sends nothing", () => {
			const out = press(inSacrifice().state, "enter", "esc");
			expect(out.send).toBeUndefined();
			expect(out.state.mode.kind).toBe("menu");
		});

		it("Esc in the slot step returns to the sacrifice step with the choice kept", () => {
			const slotStep = press(inSacrifice().state, "enter", "right", "right", "enter").state;
			const out = press(slotStep, "esc");
			expect(out.send).toBeUndefined();
			expect(out.state.mode.kind === "sacrifice" && out.state.mode.chosen).toEqual([0, 2]);
		});

		it("only offers candidates that keep the choice extendable to a legal set", () => {
			// Presence at slot 0: every legal set contains slot 0, so {1,2} is never a legal pick.
			const narrow = { view: base.view, legal: legal.filter((a) => a.sacrifice?.join() !== "1,2") };
			const run = (...events: CursorEvent[]) =>
				events.reduce(
					(acc, e) => cursorReducer(acc.state, e, narrow),
					{ state: cursorReducer(cursorReducer(hand0, "enter", narrow).state, "enter", narrow).state } as { state: CursorState; send?: string },
				);
			// Picking 1 first leaves only 0 (and 1 itself) to go on with; 2 is no longer offered.
			const afterOne = run("right", "enter");
			const mode = afterOne.state.mode;
			expect(mode.kind === "sacrifice" && mode.candidates).toEqual([0, 1]);
			expect(mode.kind === "sacrifice" && mode.chosen).toEqual([1]);
			// A full choice is therefore always a legal set.
			const legalPick = run("right", "enter", "left", "enter");
			expect(legalPick.state.mode.kind).toBe("slot");
			// Unpicking widens the offer again.
			const back = run("right", "enter", "enter");
			expect(back.state.mode.kind === "sacrifice" && back.state.mode.candidates).toEqual([0, 1, 2]);
		});

		it("a weighted unit completes the choice alone (RUL-014)", () => {
			// Slot 1 counts as 2 sacrifices: {1} alone and {0,2} are the legal sets.
			const weighted = { view: base.view, legal: [summon(1, [1]), summon(0, [0, 2]), summon(2, [0, 2])] };
			const run = (...events: CursorEvent[]) =>
				events.reduce(
					(acc, e) => cursorReducer(acc.state, e, weighted),
					{ state: cursorReducer(cursorReducer(hand0, "enter", weighted).state, "enter", weighted).state } as { state: CursorState; send?: string },
				);
			const start = run().state.mode;
			expect(start.kind === "sacrifice" && start.candidates).toEqual([0, 1, 2]);
			expect(run("right", "enter").send).toBe("summon:0:1:attack:1");
			// Picking slot 0 rules the weighted unit out and waits for slot 2.
			const afterZero = run("enter");
			expect(afterZero.send).toBeUndefined();
			expect(afterZero.state.mode.kind === "sacrifice" && afterZero.state.mode.candidates).toEqual([0, 2]);
			expect(run("enter", "right", "enter").state.mode.kind).toBe("slot");
		});

		it("a summon with no sacrifice keeps the old flow", () => {
			const plainCtx = { view: base.view, legal: base.legal };
			const out = cursorReducer(cursorReducer(hand0, "enter", plainCtx).state, "enter", plainCtx);
			expect(out.state.mode.kind).toBe("slot");
		});
	});

	describe("summon onto the opponent's field (RUL-031)", () => {
		const base = SCENARIOS.fieldGap;
		const opp = (slot: number, stance: Stance, sacrifice: number[]): Action => ({
			id: `summon_opp:0:${slot}:${stance}:${sacrifice.join(",")}`,
			type: "summon_opp",
			hand_idx: 0,
			field_idx: slot,
			attacker_idx: -1,
			target_idx: -1,
			grave_idx: -1,
			direct: false,
			stance,
			sacrifice,
		});
		// Their slots 0 and 2 hold monsters, slot 1 is free: sacrifice one of them.
		const legal = [
			...base.legal.filter((a) => a.type === "summon" && a.hand_idx === 0),
			opp(0, "attack", [0]),
			opp(0, "defense", [0]),
			opp(1, "attack", [0]),
			opp(1, "defense", [0]),
			opp(1, "attack", [2]),
			opp(1, "defense", [2]),
			opp(2, "attack", [2]),
			opp(2, "defense", [2]),
		];
		const ctx = { view: base.view, legal };
		const hand0: CursorState = { pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } };
		const press = (state: CursorState, ...events: CursorEvent[]) => events.reduce((acc, e) => cursorReducer(acc.state, e, ctx), { state } as { state: CursorState; send?: string });

		it("the hand card's menu has one summon entry and one summon_opp entry", () => {
			const types = actionsAt({ row: "hand", idx: 0 }, legal).map((a) => a.type);
			expect(types.filter((t) => t === "summon_opp")).toHaveLength(1);
			expect(types.filter((t) => t === "summon")).toHaveLength(1);
			expect(cursorStops(base.view, legal.filter((a) => a.type === "summon_opp")).hand).toEqual([0]);
		});

		it("its sacrifice step walks the opponent's row", () => {
			const menu = cursorReducer(hand0, "enter", ctx).state;
			const at = menu.mode.kind === "menu" ? menu.mode.actions.findIndex((a) => a.type === "summon_opp") : -1;
			const out = press(menu, ...Array<CursorEvent>(at).fill("down"), "enter");
			expect(out.state.pos).toEqual({ row: "oppField", idx: 0 });
			expect(out.state.mode).toMatchObject({ kind: "sacrifice", need: 1, candidates: [0, 2], chosen: [], opp: true });
			expect(toTableProps(out.state).sacrificing).toMatchObject({ candidates: [0, 2], opponent: true });
			// Slot 2 sacrificed: it may land in slot 1 or 2, on their row, then the stance.
			const slotStep = press(out.state, "right", "enter").state;
			expect(slotStep.pos).toEqual({ row: "oppField", idx: 1 });
			expect(slotStep.mode).toMatchObject({ kind: "slot", slots: [1, 2], chosen: [2], opp: true });
			expect(toTableProps(slotStep).slotPicking).toMatchObject({ slots: [1, 2], opponent: true });
			const pick = press(slotStep, "right", "enter").state;
			expect(pick.mode.kind === "menu" && pick.mode.actions.map((a) => a.id)).toEqual(["summon_opp:0:2:attack:2", "summon_opp:0:2:defense:2"]);
			expect(press(pick, "down", "enter").send).toBe("summon_opp:0:2:defense:2");
		});

		it("Esc from its slot step goes back to its sacrifice step on the opponent's row", () => {
			const menu = cursorReducer(hand0, "enter", ctx).state;
			const at = menu.mode.kind === "menu" ? menu.mode.actions.findIndex((a) => a.type === "summon_opp") : -1;
			const slotStep = press(menu, ...Array<CursorEvent>(at).fill("down"), "enter", "right", "enter").state;
			const back = press(slotStep, "esc").state;
			expect(back.pos.row).toBe("oppField");
			expect(back.mode).toMatchObject({ kind: "sacrifice", chosen: [2], opp: true });
		});
	});

	describe("summon_to: opponent picks its slot on the opponent's row (WEB-028)", () => {
		const base = SCENARIOS.fieldGap;
		const hand = (base.view.me.hand ?? []).map((c, i) => (i === 0 ? { ...c, summon_to: "opponent" as const } : c));
		// Their slots 0 and 2 are free, slot 1 holds a monster; your own slot 0 is free too.
		const view: PlayerView = {
			...base.view,
			me: { ...base.view.me, hand },
			opponent: { ...base.view.opponent, field: [null, base.view.opponent.field[0], null] },
		};
		const summon = (slot: number, stance: Stance): Action => ({
			id: `summon:0:${slot}:${stance}`,
			type: "summon",
			hand_idx: 0,
			field_idx: slot,
			attacker_idx: -1,
			target_idx: -1,
			grave_idx: -1,
			direct: false,
			stance,
		});
		const legal = [summon(0, "attack"), summon(0, "defense"), summon(2, "attack"), summon(2, "defense")];
		const ctx = { view, legal };
		const hand0: CursorState = { pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } };
		const press = (state: CursorState, ...events: CursorEvent[]) => events.reduce((acc, e) => cursorReducer(acc.state, e, ctx), { state } as { state: CursorState; send?: string });

		it("walks the opponent's row and highlights it", () => {
			const slotStep = press(hand0, "enter", "enter").state;
			expect(slotStep.pos).toEqual({ row: "oppField", idx: 0 });
			expect(slotStep.mode).toMatchObject({ kind: "slot", slots: [0, 2], opp: true });
			expect(toTableProps(slotStep).slotPicking).toMatchObject({ slots: [0, 2], opponent: true });
			expect(press(slotStep, "right").state.pos).toEqual({ row: "oppField", idx: 2 });
			const pick = press(slotStep, "right", "enter").state;
			expect(pick.mode.kind === "menu" && pick.mode.actions.map((a) => a.id)).toEqual(["summon:0:2:attack", "summon:0:2:defense"]);
			expect(press(pick, "esc").state.pos).toEqual({ row: "oppField", idx: 2 });
			expect(press(pick, "enter").send).toBe("summon:0:2:attack");
		});
	});

	describe("summon_free onto your own field (EFX-076)", () => {
		const base = SCENARIOS.fieldGap;
		const free = (slot: number, stance: Stance): Action => ({
			id: `summon_free:0:${slot}:${stance}`,
			type: "summon_free",
			hand_idx: 0,
			field_idx: slot,
			attacker_idx: -1,
			target_idx: -1,
			grave_idx: -1,
			direct: false,
			stance,
		});
		// Your slots 0 and 2 are free.
		const legal = [...base.legal.filter((a) => a.type === "summon" && a.hand_idx === 0), free(0, "attack"), free(0, "defense"), free(2, "attack"), free(2, "defense")];
		const ctx = { view: base.view, legal };
		const hand0: CursorState = { pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } };
		const press = (state: CursorState, ...events: CursorEvent[]) => events.reduce((acc, e) => cursorReducer(acc.state, e, ctx), { state } as { state: CursorState; send?: string });

		it("has its own entry and walks your row, then the stance", () => {
			const types = actionsAt({ row: "hand", idx: 0 }, legal).map((a) => a.type);
			expect(types.filter((t) => t === "summon_free")).toHaveLength(1);
			expect(cursorStops(base.view, legal.filter((a) => a.type === "summon_free")).hand).toEqual([0]);
			const menu = cursorReducer(hand0, "enter", ctx).state;
			const at = menu.mode.kind === "menu" ? menu.mode.actions.findIndex((a) => a.type === "summon_free") : -1;
			const slotStep = press(menu, ...Array<CursorEvent>(at).fill("down"), "enter").state;
			expect(slotStep.pos).toEqual({ row: "myField", idx: 0 });
			expect(slotStep.mode).toMatchObject({ kind: "slot", slots: [0, 2], via: "summon_free" });
			expect(toTableProps(slotStep).slotPicking?.opponent).toBeUndefined();
			const pick = press(slotStep, "right", "enter").state;
			expect(pick.mode.kind === "menu" && pick.mode.actions.map((a) => a.id)).toEqual(["summon_free:0:2:attack", "summon_free:0:2:defense"]);
			expect(press(pick, "down", "enter").send).toBe("summon_free:0:2:defense");
			expect(press(pick, "esc").state.mode).toMatchObject({ kind: "slot", via: "summon_free" });
		});
	});

	describe("view mode", () => {
		const own = SCENARIOS.myMain1;
		const ctx = { view: own.view, legal: own.legal };
		const browseAt = (row: "hand" | "myField" | "oppField" | "buttons", idx: number): CursorState => ({
			pos: { row, idx },
			mode: { kind: "browse" },
		});

		it("view mode reaches the opponent field on your turn", () => {
			expect(own.view.opponent.field.length).toBeGreaterThan(0);
			expect(cursorStops(own.view, own.legal).oppField).toEqual([]);
			const viewing = cursorReducer(browseAt("myField", 0), "view", ctx).state;
			expect(viewing.mode.kind).toBe("view");
			expect(cursorReducer(viewing, "up", ctx).state.pos.row).toBe("oppField");
			expect(toTableProps(viewing).viewing).toBe(true);
		});

		it("enter does nothing in view mode", () => {
			for (const legal of [own.legal, []]) {
				const c = { view: own.view, legal };
				const viewing = cursorReducer(browseAt("hand", 0), "view", c).state;
				const out = cursorReducer(viewing, "enter", c);
				expect(out.send).toBeUndefined();
				expect(out.state).toEqual(viewing);
			}
		});

		it("esc returns to the play position", () => {
			const start = browseAt("hand", 1);
			let state = cursorReducer(start, "view", ctx).state;
			state = cursorReducer(state, "up", ctx).state;
			expect(cursorReducer(state, "esc", ctx).state).toEqual(start);
			expect(cursorReducer(state, "view", ctx).state).toEqual(start);
		});

		it("v from menu cancels the menu and remembers its card", () => {
			const menu = cursorReducer(browseAt("hand", 2), "enter", ctx).state;
			expect(menu.mode.kind).toBe("menu");
			const viewing = cursorReducer(menu, "view", ctx).state;
			expect(viewing.mode).toEqual({ kind: "view", back: { row: "hand", idx: 2 } });
			expect(cursorReducer(viewing, "esc", ctx).state).toEqual(browseAt("hand", 2));
		});

		it("legal change keeps view mode", () => {
			const viewing = cursorReducer(browseAt("hand", 2), "view", ctx).state;
			const legal = own.legal.filter((a) => a.hand_idx !== 2);
			const out = cursorReducer(viewing, { legalChanged: true }, { view: own.view, legal }).state;
			expect(out.mode).toEqual(viewing.mode);
			expect(out.pos).toEqual(viewing.pos);
		});

		it("view stops never include the opponent hand", () => {
			const stops = cursorStops(own.view, []);
			expect(stops.oppHp).toEqual([]);
			expect(stops.buttons).toEqual([]);
			expect(Object.keys(stops).sort()).toEqual(["buttons", "hand", "myEnv", "myField", "mySpells", "oppEnv", "oppField", "oppHp", "oppSpells"]);
			let state = cursorReducer(browseAt("hand", 0), "view", ctx).state;
			const rows = new Set<string>();
			for (const e of ["up", "up", "down", "down", "left", "right"] as const) {
				state = cursorReducer(state, e, ctx).state;
				rows.add(state.pos.row);
			}
			expect([...rows].every((r) => ["hand", "myField", "oppField"].includes(r))).toBe(true);
		});
	});

	describe("spell zones", () => {
		const base = SCENARIOS.myMain1;
		const sword = card("iron_sword");
		const forest = card("ancient_forest");
		/** main1 with a sword on your zone 1 (on your monster 0), a forest in Claude's environment and a sword in Claude's zone 0. */
		const spellView: PlayerView = {
			...base.view,
			me: { ...base.view.me, spells: [null, { card: sword, equip_to: 0 }, null] },
			opponent: { ...base.view.opponent, spells: [{ card: sword, equip_to: 1 }, null, null], env: forest },
		};
		const castAt = (handIdx: number, slot: number): Action => ({ ...castHand(handIdx), id: `cast:${handIdx}:${slot}`, field_idx: slot });
		const endTurn = base.legal.filter((a) => a.type === "end_turn");

		it("filled spell and environment zones are stops when nothing is legal, empty ones never", () => {
			const stops = cursorStops(spellView, []);
			expect(stops.mySpells).toEqual([1]);
			expect(stops.oppSpells).toEqual([0]);
			expect(stops.oppEnv).toEqual([0]);
			expect(stops.myEnv).toEqual([]);
		});

		it("view mode reaches the spell zones and the environment beside the monsters", () => {
			const ctx = { view: spellView, legal: base.legal };
			let state = cursorReducer({ pos: { row: "oppField", idx: 0 }, mode: { kind: "browse" } }, "view", ctx).state;
			expect(state.mode.kind).toBe("view");
			// Left of Claude's first monster is its environment zone.
			state = cursorReducer(state, "left", ctx).state;
			expect(state.pos).toEqual({ row: "oppEnv", idx: 0 });
			// Above Claude's monsters is its Phép/Bẫy row.
			state = cursorReducer(state, "up", ctx).state;
			expect(state.pos.row).toBe("oppSpells");
			// Under your monsters is yours.
			state = cursorReducer({ pos: { row: "myField", idx: 0 }, mode: state.mode }, "down", ctx).state;
			expect(state.pos).toEqual({ row: "mySpells", idx: 1 });
			expect(cursorReducer(state, "down", ctx).state.pos.row).toBe("hand");
		});

		it("an equip's menu has one Dùng entry; Enter opens the target step over the legal targets only", () => {
			// Three monsters of yours; only slots 0 and 2 are legal targets, so the walk skips slot 1.
			const third = { ...(base.view.me.field[0] as NonNullable<PlayerView["me"]["field"][number]>), card: card("knight") };
			const view: PlayerView = { ...spellView, me: { ...spellView.me, field: [base.view.me.field[0], base.view.me.field[1], third], hand: [card("knight"), sword] } };
			const legal = [castAt(1, 0), castAt(1, 2), ...endTurn];
			const ctx = { view, legal };
			expect(actionsAt({ row: "hand", idx: 1 }, legal).map((a) => a.id)).toEqual(["cast:1:0"]);
			const menu = cursorReducer({ pos: { row: "hand", idx: 1 }, mode: { kind: "browse" } }, "enter", ctx).state;
			const step = cursorReducer(menu, "enter", ctx);
			expect(step.send).toBeUndefined();
			expect(step.state.mode).toMatchObject({ kind: "equip", handIdx: 1, slots: [0, 2] });
			expect(step.state.pos).toEqual({ row: "myField", idx: 0 });
			expect(toTableProps(step.state).equipping).toEqual({ handIdx: 1, slots: [0, 2] });
			const right = cursorReducer(step.state, "right", ctx).state;
			expect(right.pos).toEqual({ row: "myField", idx: 2 });
			// The walk stops at the last legal target.
			expect(cursorReducer(right, "right", ctx).state.pos).toEqual({ row: "myField", idx: 2 });
			expect(cursorReducer(right, "enter", ctx).send).toBe("cast:1:2");
			// Esc goes back to the card's menu.
			const back = cursorReducer(right, "esc", ctx).state;
			expect(back.mode).toMatchObject({ kind: "menu", at: { row: "hand", idx: 1 } });
		});

		it("an opponent equip's target step walks the opponent's row (EFX-068)", () => {
			const headband = { ...sword, id: "golden_headband", name: "Golden Headband", equip: { atk: -2, opponent: true } };
			const legal = [castAt(0, 0), castAt(0, 1), ...endTurn];
			const ctx = { view: { ...spellView, me: { ...spellView.me, hand: [headband] } }, legal };
			const menu = cursorReducer({ pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } }, "enter", ctx).state;
			const step = cursorReducer(menu, "enter", ctx);
			expect(step.state.pos).toEqual({ row: "oppField", idx: 0 });
			expect(toTableProps(step.state).equipping).toEqual({ handIdx: 0, slots: [0, 1], opponent: true });
			const right = cursorReducer(step.state, "right", ctx).state;
			expect(right.pos).toEqual({ row: "oppField", idx: 1 });
			expect(cursorReducer(right, "enter", ctx).send).toBe("cast:0:1");
		});

		it("an equip with one legal target sends at once", () => {
			const legal = [castAt(0, 2), ...endTurn];
			const ctx = { view: { ...spellView, me: { ...spellView.me, hand: [sword] } }, legal };
			const menu = cursorReducer({ pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } }, "enter", ctx).state;
			const out = cursorReducer(menu, "enter", ctx);
			expect(out.send).toBe("cast:0:2");
			expect(out.state.mode.kind).toBe("browse");
		});

		it("an environment spell sends on Dùng", () => {
			const legal = [castHand(0), ...endTurn];
			const ctx = { view: { ...spellView, me: { ...spellView.me, hand: [forest] } }, legal };
			const menu = cursorReducer({ pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } }, "enter", ctx).state;
			expect(cursorReducer(menu, "enter", ctx).send).toBe("cast:0");
		});

		it("a target step whose cast left legal is dropped instead of sent", () => {
			const legal = [castAt(0, 0), castAt(0, 1), ...endTurn];
			const view = { ...spellView, me: { ...spellView.me, hand: [sword] } };
			const menu = cursorReducer({ pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } }, "enter", { view, legal }).state;
			const step = cursorReducer(menu, "enter", { view, legal }).state;
			const out = cursorReducer(step, "enter", { view, legal: endTurn });
			expect(out.send).toBeUndefined();
			expect(out.state.mode.kind).toBe("browse");
		});
	});
});
