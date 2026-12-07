import { describe, expect, it } from "vitest";
import { card } from "@/fixtures";
import type { ChoiceOption, Decision } from "@/types";
import { isSkipOnlyChainWindow } from "./autoSkip";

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
