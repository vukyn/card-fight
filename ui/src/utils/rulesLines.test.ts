import { describe, expect, it } from "vitest";
import type { Card } from "@/types";
import { KEYWORDS } from "@/fixtures";
import { rulesLines } from "./rulesLines";

const vanilla: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2 };
const full: Card = {
	...vanilla,
	cost: { sacrifice: 2, hp: 3 },
	self_destruct: ["after_attack", "targeted"],
	trigger: "graveyard",
	text: "rút 1 lá.",
};

describe("rulesLines", () => {
	it("gives cost, self-destruct and effect lines in order", () => {
		expect(rulesLines(full, KEYWORDS)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"Xuống mộ: rút 1 lá.",
		]);
	});
	it("puts the taunt line first", () => {
		expect(rulesLines({ ...full, taunt: true }, KEYWORDS)).toEqual([
			"Khiêu khích",
			"Hiến tế (2) · Trả máu (3)",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"Xuống mộ: rút 1 lá.",
		]);
		expect(rulesLines({ ...vanilla, taunt: true }, undefined)).toEqual(["Khiêu khích"]);
	});
	it("gives nothing for a vanilla card", () => {
		expect(rulesLines(vanilla, KEYWORDS)).toEqual([]);
		expect(rulesLines(vanilla, undefined)).toEqual([]);
	});
	it("gives only the cost that is set", () => {
		expect(rulesLines({ ...vanilla, cost: { hp: 4 } }, KEYWORDS)).toEqual(["Trả máu (4)"]);
		expect(rulesLines({ ...vanilla, cost: { sacrifice: 1 } }, KEYWORDS)).toEqual(["Hiến tế (1)"]);
	});
	it("keeps the known labels without a keyword catalogue", () => {
		expect(rulesLines(full, undefined)).toEqual([
			"Hiến tế (2) · Trả máu (3)",
			"Tự huỷ: sau khi đánh, khi bị nhắm đến",
			"rút 1 lá.",
		]);
	});
	it("shows an unknown condition id as it is", () => {
		expect(rulesLines({ ...vanilla, self_destruct: ["mystery"] }, KEYWORDS)).toEqual(["Tự huỷ: mystery"]);
	});
});
