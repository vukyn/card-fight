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
});
