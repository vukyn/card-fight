import { describe, expect, it } from "vitest";
import type { CardInfo } from "@/types";
import { cardOf } from "./cardOf";

const base = { atk: 0, def: 0, printings: [{ style: "normal" as const }], series: { code: "BAS", name: "Basic" }, no: 1, rarity: "common" as const };

describe("cardOf", () => {
	it("keeps a spell's type and kind, so the face draws its frame", () => {
		const sword: CardInfo = { ...base, id: "iron_sword", name: "Kiếm sắt", type: "spell", spell: "equip" };
		expect(cardOf(sword)).toMatchObject({ type: "spell", spell: "equip" });
	});

	it("keeps a trap's type", () => {
		const net: CardInfo = { ...base, id: "thorn_net", name: "Lưới gai", type: "trap" };
		expect(cardOf(net).type).toBe("trap");
	});

	it("leaves a monster without a type, as in a live view", () => {
		const knight: CardInfo = { ...base, id: "knight", name: "Knight", atk: 4, def: 4, type: "monster" };
		expect(cardOf(knight).type).toBeUndefined();
	});
});
