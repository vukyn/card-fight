import { describe, expect, it } from "vitest";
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

	it("says a token is a token, so it is never heard as a real card", () => {
		const token = { id: "slime_token", name: "Slime con", atk: 1, def: 1, token: true };
		expect(cardLabel(token, "attack")).toBe("Slime con (token), ATK 1 DEF 1, tấn công");
	});

	it("reads a spell's type line, never its zero stats", () => {
		const rummage = { id: "lucky_rummage", name: "Lục túi", atk: 0, def: 0, type: "spell" as const, spell: "instant" as const };
		expect(cardLabel(rummage)).toBe("Lục túi, PHÉP · Dùng ngay");
	});
});
