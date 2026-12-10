import { describe, expect, it } from "vitest";
import type { Card } from "../types/game";
import { effectiveFlying } from "./effectiveFlying";
import { effectiveTaunt } from "./effectiveTaunt";
import { effectiveUndying } from "./effectiveUndying";
import { i18n } from "@/i18n";
import { negatedCard, negatedNote } from "./negation";

const keyworded: Card = {
	id: "x",
	name: "X",
	atk: 3,
	def: 2,
	taunt: true,
	flying: true,
	undying: 2,
	recall: true,
	water_immune: true,
	self_destruct: ["after_attack"],
	attack_needs: { name: "Y" },
	deflect: true,
	effects: [{ trigger: "kill", text: "Rút 1 lá." }],
};

describe("negation (EFX-080)", () => {
	it("turns the printed keywords off in the effective reads", () => {
		const unit = { card: keyworded, negated: true as const };
		expect(effectiveTaunt(unit)).toBe(false);
		expect(effectiveFlying(unit)).toBe(false);
		expect(effectiveUndying(unit)).toBe(0);
	});
	it("keeps what an equip grants", () => {
		const unit = { card: keyworded, negated: true as const, taunt_granted: true, flying_granted: true, undying_bonus: 1 };
		expect(effectiveTaunt(unit)).toBe(true);
		expect(effectiveFlying(unit)).toBe(true);
		expect(effectiveUndying(unit)).toBe(1);
	});
	it("negatedCard drops every printed keyword and keeps stats and effect text", () => {
		const card = negatedCard(keyworded);
		for (const key of ["taunt", "flying", "undying", "recall", "water_immune", "self_destruct", "attack_needs", "deflect"] as const) {
			expect(card[key]).toBeUndefined();
		}
		expect(card.atk).toBe(3);
		expect(card.def).toBe(2);
		expect(card.effects).toEqual(keyworded.effects);
		expect(keyworded.taunt).toBe(true);
	});
	it("has one note for the slot and the detail", () => {
		expect(negatedNote()).toBe("Bị vô hiệu: hiệu ứng và từ khoá không có tác dụng khi còn trên sân");
	});
});

describe("negatedNote in English", () => {
	it("reads the note", () => {
		expect(negatedNote(i18n.getFixedT("en"))).toBe("Negated: effects and keywords do nothing while it stays on the field");
	});
});
