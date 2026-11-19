import { describe, expect, it } from "vitest";
import { SCENARIOS } from "@/fixtures";
import { cursorReducer, initialCursor, type CursorState } from "./cursor";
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
		const r = pointerStep(open, { row: "menu", idx: 1 }, ctxOf(main1));
		expect(r.send).toBe("summon:1:defense");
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

	it("on Claude's turn a click only moves the cursor", () => {
		const claude = SCENARIOS.claudeTurnAttack;
		const r = pointerStep(initialCursor(claude.view, claude.legal), { row: "oppField", idx: 0 }, ctxOf(claude));
		expect(r).toEqual({ state: { pos: { row: "oppField", idx: 0 }, mode: { kind: "browse" } } });
	});
});
