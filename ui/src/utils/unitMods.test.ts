import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import { modDuration, modNotes, unitDefBonus } from "./unitMods";

describe("unitDefBonus", () => {
	it("adds the stored DEF bonus and the active timed DEF", () => {
		expect(unitDefBonus({ def_bonus: 4, def_aura: 3 })).toBe(7);
		expect(unitDefBonus({ def_aura: 1 })).toBe(1);
		expect(unitDefBonus({})).toBe(0);
	});
});

describe("modNotes", () => {
	it("says this turn when the mod ends this turn", () => {
		expect(modNotes({ mods: [{ atk: 2, until_turn: 5 }] }, 5)).toEqual(["+2 ATK (lượt này)"]);
	});
	it("says through the opponent's turn when it ends later", () => {
		expect(modNotes({ mods: [{ def: 3, until_turn: 6 }] }, 5)).toEqual(["+3 DEF (đến hết lượt đối thủ)"]);
	});
	it("lists each stat of a mod with both", () => {
		expect(modNotes({ mods: [{ atk: 1, def: 2, until_turn: 5 }] }, 5)).toEqual(["+1 ATK (lượt này)", "+2 DEF (lượt này)"]);
	});
	it("is empty without mods", () => {
		expect(modNotes({}, 5)).toEqual([]);
	});
});

describe("English", () => {
	const en = i18n.getFixedT("en");
	it("both durations", () => {
		expect(modDuration(5, 5, en)).toBe("this turn");
		expect(modDuration(6, 5, en)).toBe("until the end of the opponent's turn");
		expect(modNotes({ mods: [{ atk: 2, def: 1, until_turn: 6 }] }, 5, en)).toEqual(["+2 ATK (until the end of the opponent's turn)", "+1 DEF (until the end of the opponent's turn)"]);
	});
});
