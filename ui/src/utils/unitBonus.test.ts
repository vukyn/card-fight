import { describe, expect, it } from "vitest";
import { unitBonus } from "./unitBonus";

describe("unitBonus", () => {
	it("adds the stored bonus and the Trên sân aura", () => {
		expect(unitBonus({ atk_bonus: 2, atk_aura: 3 })).toBe(5);
	});
	it("is 0 with neither", () => {
		expect(unitBonus({})).toBe(0);
	});
	it("keeps one side when the other is missing", () => {
		expect(unitBonus({ atk_aura: 1 })).toBe(1);
		expect(unitBonus({ atk_bonus: 4 })).toBe(4);
	});
});
