import { describe, expect, it } from "vitest";
import { card } from "@/fixtures";
import type { ChoiceOption, Decision, GameEvent } from "@/types";
import { isSkipOnlyChainWindow, skippedChainWindowSeqs } from "./autoSkip";

const skip: ChoiceOption = { id: "skip", label: "Bỏ qua" };
const window = (kind: Decision["window"], options: ChoiceOption[]): Decision => ({ decider: 0, card: card("battle_mage"), trigger: "opp_effect", private: true, window: kind, options });

describe("isSkipOnlyChainWindow (RUL-030)", () => {
	it("answers a chain window that offers only Bỏ qua", () => {
		expect(isSkipOnlyChainWindow(window("chain", [skip]))).toBe(true);
	});
	it("never answers a window with a trap, a hand card or anything else", () => {
		expect(isSkipOnlyChainWindow(window("chain", [{ id: "trap:0", label: "Sealing Rune" }, skip]))).toBe(false);
		expect(isSkipOnlyChainWindow(window("chain", [{ id: "hand:2", label: "Moth Spirit", card: "moth_spirit" }, skip]))).toBe(false);
		expect(isSkipOnlyChainWindow(window("chain", [{ id: "hand:2", label: "Moth Spirit" }]))).toBe(false);
	});
	it("leaves other windows and no options alone", () => {
		expect(isSkipOnlyChainWindow(window("trap", [skip]))).toBe(false);
		expect(isSkipOnlyChainWindow(window(undefined, [skip]))).toBe(false);
		expect(isSkipOnlyChainWindow(window("chain", []))).toBe(false);
		expect(isSkipOnlyChainWindow(undefined)).toBe(false);
	});
});

describe("skippedChainWindowSeqs (RUL-030)", () => {
	const ev = (seq: number, e: Partial<GameEvent>): GameEvent => ({ seq, turn: 4, player: 1, type: "effect", ...e }) as GameEvent;
	const link1 = ev(2, { type: "chain", card: card("battle_mage"), link: 1, trigger: "per_turn" });
	const open = ev(3, { type: "decision", player: 0, detail: "open", trigger: "opp_effect", card: card("battle_mage") });
	const skipped = ev(4, { type: "decision", player: 0, detail: "skip", trigger: "opp_effect", card: card("battle_mage") });
	it("hides the open, the reasonless skip and the mắt 1 line", () => {
		expect([...skippedChainWindowSeqs([ev(1, { type: "activate" }), link1, open, skipped, ev(5, {})])]).toEqual([3, 4, 2]);
	});
	it("keeps a timed-out or reasoned skip, another answer, a trap window and a deeper link", () => {
		expect(skippedChainWindowSeqs([link1, open, { ...skipped, reason: "timeout" }]).size).toBe(0);
		expect(skippedChainWindowSeqs([link1, open, { ...skipped, detail: "hand" }]).size).toBe(0);
		expect(skippedChainWindowSeqs([link1, { ...open, trigger: "attacked" }, skipped]).size).toBe(0);
		expect(skippedChainWindowSeqs([link1, open, { ...skipped, player: 1 }]).size).toBe(0);
		expect([...skippedChainWindowSeqs([{ ...link1, link: 2 }, open, skipped])]).toEqual([3, 4]);
	});
});
