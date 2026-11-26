import { describe, expect, it } from "vitest";
import type { Card } from "@/types";
import { isSpell, spellTypeLine } from "@/utils/spell";

const rummage: Card = { id: "lucky_rummage", name: "Lục túi", atk: 0, def: 0, type: "spell", spell: "instant" };
const slime: Card = { id: "slime", name: "Slime", atk: 1, def: 2 };

describe("spell", () => {
	it("an instant spell reads PHÉP · Dùng ngay", () => {
		expect(isSpell(rummage)).toBe(true);
		expect(spellTypeLine(rummage)).toBe("PHÉP · Dùng ngay");
	});

	it("a monster is no spell and has no type line", () => {
		expect(isSpell(slime)).toBe(false);
		expect(spellTypeLine(slime)).toBeUndefined();
	});
});
