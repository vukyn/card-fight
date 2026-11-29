import { describe, expect, it } from "vitest";
import { card, legalFor, SCENARIOS } from "@/fixtures";
import { cursorReducer, cursorStops, initialCursor, type CursorState } from "./cursor";
import { pointerStep } from "./pointer";

const main1 = SCENARIOS.myMain1;
const battle = SCENARIOS.myBattle;
const ctxOf = (s: typeof main1) => ({ view: s.view, legal: s.legal });

describe("pointerStep", () => {
	it("a click on a hand card moves there and opens its menu", () => {
		const r = pointerStep(initialCursor(main1.view, main1.legal), { row: "hand", idx: 2 }, ctxOf(main1));
		expect(r.send).toBeUndefined();
		expect(r.state.pos).toEqual({ row: "hand", idx: 2 });
		expect(r.state.mode.kind).toBe("menu");
	});

	it("a click on a menu row sends that row's action", () => {
		const open = pointerStep(initialCursor(main1.view, main1.legal), { row: "hand", idx: 1 }, ctxOf(main1)).state;
		// The summon entry (one empty slot) opens the stance pick; a click on its row sends that summon (WEB-023).
		const pick = pointerStep(open, { row: "menu", idx: 0 }, ctxOf(main1)).state;
		const r = pointerStep(pick, { row: "menu", idx: 1 }, ctxOf(main1));
		expect(r.send).toBe("summon:1:2:defense");
		expect(r.state.mode.kind).toBe("browse");
	});

	it("a click on the open card closes its menu; a non-stop is ignored in browse", () => {
		const open = pointerStep(initialCursor(main1.view, main1.legal), { row: "hand", idx: 0 }, ctxOf(main1)).state;
		expect(pointerStep(open, { row: "hand", idx: 0 }, ctxOf(main1)).state.mode.kind).toBe("browse");
		const browse = initialCursor(main1.view, main1.legal);
		// Stone Golem (slot 1) has no legal action this turn.
		expect(pointerStep(browse, { row: "myField", idx: 1 }, ctxOf(main1))).toEqual({ state: browse });
	});

	it("attack by mouse: attacker, menu row, then the target", () => {
		const ctx = ctxOf(battle);
		let s: CursorState = pointerStep(initialCursor(battle.view, battle.legal), { row: "myField", idx: 0 }, ctx).state;
		expect(s.mode.kind).toBe("menu");
		const attackRow = s.mode.kind === "menu" ? s.mode.actions.findIndex((a) => a.type === "attack") : -1;
		s = pointerStep(s, { row: "menu", idx: attackRow }, ctx).state;
		expect(s.mode.kind).toBe("target");
		const r = pointerStep(s, { row: "oppField", idx: 1 }, ctx);
		expect(r.send).toBe("attack:0:1");
	});

	it("a click off the targets cancels target picking", () => {
		const ctx = ctxOf(battle);
		let s = cursorReducer({ pos: { row: "myField", idx: 0 }, mode: { kind: "browse" } }, "enter", ctx).state;
		const attackRow = s.mode.kind === "menu" ? s.mode.actions.findIndex((a) => a.type === "attack") : -1;
		s = pointerStep(s, { row: "menu", idx: attackRow }, ctx).state;
		const r = pointerStep(s, { row: "oppHp", idx: 0 }, ctx);
		expect(r.send).toBeUndefined();
		expect(r.state).toEqual({ pos: { row: "myField", idx: 0 }, mode: { kind: "browse" } });
	});

	it("click an empty slot while picking summons there", () => {
		const gap = SCENARIOS.fieldGap;
		const ctx = ctxOf(gap);
		let s = pointerStep(initialCursor(gap.view, gap.legal), { row: "hand", idx: 0 }, ctx).state;
		// The summon entry by mouse enters the same slot step as the keyboard.
		s = pointerStep(s, { row: "menu", idx: 0 }, ctx).state;
		expect(s.mode.kind).toBe("slot");
		// The occupied middle slot is not a choice: it cancels the step and does what a normal click does.
		expect(pointerStep(s, { row: "myField", idx: 1 }, ctx)).toEqual(
			pointerStep({ pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } }, { row: "myField", idx: 1 }, ctx),
		);
		// A click on a lit slot opens its stance pick (WEB-023), then a row click summons.
		const pick = pointerStep(s, { row: "myField", idx: 2 }, ctx);
		expect(pick.send).toBeUndefined();
		const r = pointerStep(pick.state, { row: "menu", idx: 0 }, ctx);
		expect(r.send).toBe("summon:0:2:attack");
		expect(r.state).toEqual({ pos: { row: "hand", idx: 0 }, mode: { kind: "browse" } });
	});

	it("on Claude's turn a click only moves the cursor", () => {
		const claude = SCENARIOS.claudeTurnAttack;
		const r = pointerStep(initialCursor(claude.view, claude.legal), { row: "oppField", idx: 0 }, ctxOf(claude));
		expect(r).toEqual({ state: { pos: { row: "oppField", idx: 0 }, mode: { kind: "browse" } } });
	});

	describe("view mode", () => {
		const ctx = ctxOf(main1);
		const viewing = cursorReducer(initialCursor(main1.view, main1.legal), "view", ctx).state;

		it("a click on a card stop only moves the cursor and stays in view", () => {
			const r = pointerStep(viewing, { row: "hand", idx: 2 }, ctx);
			expect(r.send).toBeUndefined();
			expect(r.state.pos).toEqual({ row: "hand", idx: 2 });
			expect(r.state.mode.kind).toBe("view");
		});

		it("a click on a phase button leaves view and acts as in play mode", () => {
			const idx = cursorStops(main1.view, main1.legal).buttons[0];
			const target = { row: "buttons", idx } as const;
			const playMode = pointerStep(initialCursor(main1.view, main1.legal), target, ctx);
			expect(playMode.send ?? playMode.state.mode.kind).not.toBe("browse");
			const r = pointerStep(viewing, target, ctx);
			expect(r).toEqual(playMode);
			expect(r.state.mode.kind).not.toBe("view");
		});
	});

	it("in the equip target step, a click on a lit monster casts there; a click elsewhere cancels the step", () => {
		const view = { ...main1.view, me: { ...main1.view.me, hand: [card("iron_sword"), ...(main1.view.me.hand ?? [])], hand_count: 4 } };
		const ctx = { view, legal: legalFor(view) };
		const menu = pointerStep(initialCursor(view, ctx.legal), { row: "hand", idx: 0 }, ctx).state;
		const step = pointerStep(menu, { row: "menu", idx: 0 }, ctx).state;
		expect(step.mode.kind).toBe("equip");
		expect(pointerStep(step, { row: "myField", idx: 1 }, ctx).send).toBe("cast:0:1");
		const away = pointerStep(step, { row: "oppField", idx: 0 }, ctx);
		expect(away.send).toBeUndefined();
		expect(away.state.mode.kind).toBe("browse");
	});

	it("a click on a filled spell zone in view mode moves the cursor there", () => {
		const view = { ...main1.view, opponent: { ...main1.view.opponent, env: card("ancient_forest") } };
		const viewing = cursorReducer(initialCursor(view, main1.legal), "view", { view, legal: main1.legal }).state;
		const r = pointerStep(viewing, { row: "oppEnv", idx: 0 }, { view, legal: main1.legal });
		expect(r.state.pos).toEqual({ row: "oppEnv", idx: 0 });
		expect(r.state.mode.kind).toBe("view");
	});
});
