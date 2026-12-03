import type { CursorPos, TablePointer } from "@/components/duel";
import { cursorReducer, cursorStops, type CursorCtx, type CursorState } from "./cursor";

const same = (a: CursorPos, b: CursorPos) => a.row === b.row && a.idx === b.idx;

/**
 * A click on the table: move the cursor there, then `Enter` (spec 5.3). Built from the keyboard
 * reducer, so a click can never do what a key could not. A click on a menu row picks that row;
 * on a legal target, attacks it; on a highlighted empty slot while picking one, summons there; on
 * the card whose menu is open, closes the menu; on anything
 * that is not a stop, leaves a menu or target pick and otherwise does nothing.
 */
export function pointerStep(s: CursorState, target: TablePointer, ctx: CursorCtx): { state: CursorState; send?: string } {
	const mode = s.mode;
	// View mode only inspects: a click on a visible card moves the cursor and never acts. Any other
	// click (a phase button, ...) leaves view mode and is handled as a normal play-mode click.
	if (mode.kind === "view") {
		if (target.row !== "menu" && cursorStops(ctx.view, [])[target.row].includes(target.idx)) return { state: { pos: target, mode } };
		return pointerStep(cursorReducer(s, "view", ctx).state, target, ctx);
	}
	// Picking a summon slot: a highlighted empty slot summons there; anything else cancels the
	// step and is then handled as a normal click.
	if (mode.kind === "sacrifice") {
		// Choosing sacrifices: an offered monster toggles; anything else cancels and is handled as a normal click.
		const idx = target.row === "myField" ? mode.candidates.indexOf(target.idx) : -1;
		if (idx >= 0) return cursorReducer({ pos: { row: "myField", idx: target.idx }, mode: { ...mode, idx } }, "enter", ctx);
		return pointerStep({ pos: mode.menuAt, mode: { kind: "browse" } }, target, ctx);
	}
	if (mode.kind === "equip") {
		// Picking an equip's monster: a lit target casts on it; anything else cancels and is handled as a normal click.
		// An opponent equip (EFX-068) lights the opponent's row instead.
		const idx = target.row === mode.row ? mode.slots.indexOf(target.idx) : -1;
		if (idx >= 0) return cursorReducer({ pos: { row: mode.row, idx: target.idx }, mode: { ...mode, idx } }, "enter", ctx);
		return pointerStep({ pos: mode.menuAt, mode: { kind: "browse" } }, target, ctx);
	}
	if (mode.kind === "slot") {
		const idx = target.row === "myField" ? mode.slots.indexOf(target.idx) : -1;
		if (idx >= 0) return cursorReducer({ pos: { row: "myField", idx: target.idx }, mode: { ...mode, idx } }, "enter", ctx);
		return pointerStep({ pos: mode.menuAt, mode: { kind: "browse" } }, target, ctx);
	}
	if (target.row === "menu") {
		if (mode.kind !== "menu" || target.idx < 0 || target.idx >= mode.actions.length) return { state: s };
		return cursorReducer({ ...s, mode: { ...mode, focusedIdx: target.idx } }, "enter", ctx);
	}
	if (mode.kind === "target") {
		const idx = mode.targets.findIndex((t) => same(t, target));
		if (idx >= 0) return cursorReducer({ pos: target, mode: { ...mode, idx } }, "enter", ctx);
	}
	if (mode.kind === "menu" && same(mode.at, target)) return cursorReducer(s, "esc", ctx);

	const stops = cursorStops(ctx.view, ctx.legal);
	if (!stops[target.row].includes(target.idx)) {
		if (mode.kind === "menu") return { state: { pos: mode.at, mode: { kind: "browse" } } };
		if (mode.kind === "target") return { state: { pos: { row: "myField", idx: mode.attackerIdx }, mode: { kind: "browse" } } };
		return { state: s };
	}
	return cursorReducer({ pos: target, mode: { kind: "browse" } }, "enter", ctx);
}
