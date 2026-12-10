import { describe, expect, it } from "vitest";
import { i18n } from "@/i18n";
import { cardLabel } from "@/utils/cardLabel";

const wolf = { id: "wolf", name: "Wolf", atk: 5, def: 2 };

describe("cardLabel", () => {
	it("names the card and its stats", () => {
		expect(cardLabel(wolf)).toBe("Wolf, ATK 5 DEF 2");
	});

	it("adds the stance when given", () => {
		expect(cardLabel(wolf, "defense")).toBe("Wolf, ATK 5 DEF 2, phòng thủ");
		expect(cardLabel(wolf, "attack")).toBe("Wolf, ATK 5 DEF 2, tấn công");
	});

	it("reads the effective ATK and the bonus", () => {
		expect(cardLabel(wolf, "attack", 2)).toBe("Wolf, ATK 7, cộng 2 ATK DEF 2, tấn công");
		expect(cardLabel(wolf, undefined, 0)).toBe("Wolf, ATK 5 DEF 2");
	});

	it("reads the effective DEF and the bonus", () => {
		expect(cardLabel(wolf, "defense", 0, 3)).toBe("Wolf, ATK 5 DEF 5, cộng 3 DEF, phòng thủ");
	});

	it("says a token is a token, so it is never heard as a real card", () => {
		const token = { id: "slime_token", name: "Baby Slime", atk: 1, def: 1, token: true };
		expect(cardLabel(token, "attack")).toBe("Baby Slime (token), ATK 1 DEF 1, tấn công");
	});

	it("reads a spell's or trap's type name, never its zero stats", () => {
		const rummage = { id: "lucky_rummage", name: "Lucky Rummage", atk: 0, def: 0, type: "spell" as const, spell: "instant" as const };
		expect(cardLabel(rummage)).toBe("Lucky Rummage, Lá Phép");
		const sword = { id: "iron_sword", name: "Iron Sword", atk: 0, def: 0, type: "spell" as const, spell: "equip" as const };
		expect(cardLabel(sword, "attack")).toBe("Iron Sword, Lá Phép Trang bị");
		const forest = { id: "ancient_forest", name: "Ancient Forest", atk: 0, def: 0, type: "spell" as const, spell: "environment" as const };
		expect(cardLabel(forest)).toBe("Ancient Forest, Lá Phép Môi trường");
		const net = { id: "thorn_net", name: "Lưới gai", atk: 0, def: 0, type: "trap" as const };
		expect(cardLabel(net)).toBe("Lưới gai, Lá Bẫy");
	});
});

describe("cardLabel in English", () => {
	const en = i18n.getFixedT("en");
	it("the spoken stance and bonus", () => {
		expect(cardLabel(wolf, "defense", 0, 3, en)).toBe("Wolf, ATK 5 DEF 5, plus 3 DEF, defense");
		expect(cardLabel(wolf, "attack", 2, 0, en)).toBe("Wolf, ATK 7, plus 2 ATK DEF 2, attack");
		expect(cardLabel(wolf, "attack", -1, 0, en)).toBe("Wolf, ATK 4, minus 1 ATK DEF 2, attack");
	});
	it("a spell reads its English type name", () => {
		const sword = { id: "iron_sword", name: "Iron Sword", atk: 0, def: 0, type: "spell" as const, spell: "equip" as const };
		expect(cardLabel(sword, undefined, 0, 0, en)).toBe("Iron Sword, Equip Spell");
	});
});
