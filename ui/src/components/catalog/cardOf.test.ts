import { describe, expect, it } from "vitest";
import type { CardInfo } from "@/types";
import { hasRules } from "@/utils";
import { cardOf } from "./cardOf";

const base = { atk: 0, def: 0, printings: [{ style: "normal" as const }], series: { code: "BAS", name: "Basic" }, no: 1, rarity: "common" as const };

describe("cardOf", () => {
	it("keeps a spell's type and kind, so the face draws its frame", () => {
		const sword: CardInfo = { ...base, id: "iron_sword", name: "Iron Sword", type: "spell", spell: "equip" };
		expect(cardOf(sword)).toMatchObject({ type: "spell", spell: "equip" });
	});

	it("keeps a field spell's text, its only rules", () => {
		const forest: CardInfo = { ...base, id: "ancient_forest", name: "Ancient Forest", type: "spell", spell: "environment", text: "Mọi quái Phe Rừng trên sân +1 ATK." };
		expect(cardOf(forest).text).toBe("Mọi quái Phe Rừng trên sân +1 ATK.");
		expect(hasRules(cardOf(forest))).toBe(true);
		expect(cardOf({ ...base, id: "knight", name: "Knight" }).text).toBeUndefined();
	});

	it("keeps an equip's data, so an equip with an effect still prints its faction limit (EFX-048)", () => {
		const seed: CardInfo = {
			...base,
			id: "seed_of_life",
			name: "Seed of Life",
			type: "spell",
			spell: "equip",
			equip: { faction: "forest" },
			text: "x",
			effects: [{ trigger: "equip_destroyed", text: "hồi 4 HP." }],
		};
		expect(cardOf(seed).equip).toEqual({ faction: "forest" });
		expect(cardOf({ ...base, id: "knight", name: "Knight" }).equip).toBeUndefined();
	});

	it("keeps an environment's data, so an environment with an effect still prints its ATK line (CRD-016)", () => {
		const palace: CardInfo = {
			...base,
			id: "heavenly_palace",
			name: "Heavenly Palace",
			type: "spell",
			spell: "environment",
			environment: { atk: 1, faction: "tay_du" },
			text: "x",
			effects: [{ trigger: "per_turn", text: "làm gì đó." }],
		};
		expect(cardOf(palace).environment).toEqual({ atk: 1, faction: "tay_du" });
		expect(cardOf({ ...base, id: "knight", name: "Knight" }).environment).toBeUndefined();
	});

	it("keeps a trap's type", () => {
		const net: CardInfo = { ...base, id: "thorn_net", name: "Lưới gai", type: "trap" };
		expect(cardOf(net).type).toBe("trap");
	});

	it("leaves a monster without a type, as in a live view", () => {
		const knight: CardInfo = { ...base, id: "knight", name: "Knight", atk: 4, def: 4, type: "monster" };
		expect(cardOf(knight).type).toBeUndefined();
	});

	it("keeps every summon and attack rule the rules block prints, so a monster with no effect still shows its text", () => {
		const serpent: CardInfo = {
			...base,
			id: "river_serpent",
			name: "River Serpent",
			tags: ["kaiju"],
			tag_limit: "kaiju",
			summon_opp: { sacrifice: 1 },
			summon_free: { opp_tag: "kaiju" },
		};
		expect(cardOf(serpent)).toMatchObject({ tag_limit: "kaiju", summon_opp: { sacrifice: 1 }, summon_free: { opp_tag: "kaiju" } });
		expect(hasRules(cardOf(serpent))).toBe(true);
		const rules = {
			no_special_summon: true,
			summon_to: "opponent" as const,
			special_only: true,
			summon_by_tag: "nine_gifts",
			one_per_field: true,
			attack_needs: { faction: "forest" },
			deflect: true,
			hatch: { at: 2, count: 1, into: { id: "chick", name: "Chick", atk: 1, def: 1 } },
		};
		for (const [key, value] of Object.entries(rules)) {
			const card = cardOf({ ...base, id: "x", name: "X", [key]: value });
			expect(card, key).toMatchObject({ [key]: value });
			expect(hasRules(card), key).toBe(key !== "summon_to");
		}
	});
});
