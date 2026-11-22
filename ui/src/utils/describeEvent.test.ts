import { describe, expect, it } from "vitest";
import type { Card, GameEvent } from "@/types";
import { describeEvent } from "@/utils/describeEvent";

const slime: Card = { id: "slime", name: "Slime", atk: 1, def: 2 };
const wolf: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2 };

function ev(over: Partial<GameEvent>): GameEvent {
	return { seq: 1, turn: 1, player: 0, type: "turn_start", ...over };
}

describe("describeEvent", () => {
	it.each<[string, GameEvent, 0 | 1, string]>([
		["summon, mine", ev({ type: "summon", card: slime, detail: "attack" }), 0, "Bạn summon Slime (attack)"],
		["summon, theirs", ev({ type: "summon", player: 1, card: slime, detail: "defense" }), 0, "Claude summon Slime (defense)"],
		["summon without detail", ev({ type: "summon", card: slime }), 0, "Bạn summon Slime"],
		["summon into a slot", ev({ type: "summon", card: slime, detail: "attack", slot: 1 }), 0, "Bạn summon Slime vào ô 2 (attack)"],
		["summon into slot 0", ev({ type: "summon", player: 1, card: slime, slot: 0 }), 0, "Claude summon Slime vào ô 1"],
		["draw without card", ev({ type: "draw", player: 1 }), 0, "Claude rút 1 lá"],
		["draw with card", ev({ type: "draw", card: slime }), 0, "Bạn rút Slime"],
		["discard", ev({ type: "discard", card: slime }), 0, "Bạn bỏ Slime"],
		["discard hidden card", ev({ type: "discard", player: 1 }), 0, "Claude bỏ 1 lá"],
		["game_start", ev({ type: "game_start" }), 0, "Bắt đầu ván"],
		["first_player", ev({ type: "first_player", player: 1 }), 0, "Claude đi trước"],
		["turn_start", ev({ type: "turn_start", turn: 3 }), 0, "Lượt 3 - Bạn"],
		["change_stance", ev({ type: "change_stance", card: slime, detail: "defense" }), 0, "Bạn đổi Slime sang defense"],
		["attack unit", ev({ type: "attack", card: slime, target: wolf }), 0, "Bạn: Slime tấn công Wolf Pup"],
		["attack direct", ev({ type: "attack", card: slime }), 0, "Bạn: Slime tấn công trực tiếp"],
		["damage", ev({ type: "damage", amount: 3 }), 0, "Bạn nhận 3 sát thương"],
		["damage with detail", ev({ type: "damage", amount: 3, detail: "direct" }), 0, "Bạn nhận 3 sát thương (direct)"],
		["destroy", ev({ type: "destroy", card: slime }), 0, "Slime bị tiêu diệt"],
		["destroy unknown", ev({ type: "destroy" }), 0, "? bị tiêu diệt"],
		["effect line names the card and its text", ev({ type: "effect", detail: "destroyed", card: { ...slime, text: "Khi bị phá: rút 1 lá." } }), 0, "Hiệu ứng Slime: Khi bị phá: rút 1 lá."],
		["effect without text", ev({ type: "effect", detail: "destroyed", card: slime }), 0, "Hiệu ứng Slime"],
		["to_battle", ev({ type: "to_battle" }), 0, "Bạn vào battle"],
		["end_battle", ev({ type: "end_battle", player: 1 }), 0, "Claude kết thúc battle"],
		["end_turn", ev({ type: "end_turn" }), 0, "Bạn kết thúc lượt"],
		["game_over", ev({ type: "game_over" }), 0, "Hết ván"],
		["game_over detail", ev({ type: "game_over", detail: "hp" }), 0, "Hết ván: hp"],
		["unknown type", ev({ type: "foo", detail: "x" }), 0, "foo x"],
		["unknown type no detail", ev({ type: "foo" }), 0, "foo"],
	])("%s", (_, event, you, want) => {
		const got = describeEvent(event, you);
		expect(got).toMatchObject({ text: want, kind: "line" });
		expect(got.segments.map((segment) => segment.text).join("")).toBe(want);
	});

	it("summon highlights the seat and the card", () => {
		const { segments } = describeEvent(ev({ type: "summon", card: slime, detail: "attack" }), 0);
		expect(segments).toContainEqual({ kind: "me", text: "Bạn" });
		expect(segments).toContainEqual({ kind: "card", text: "Slime" });
		expect(describeEvent(ev({ type: "summon", player: 1, card: slime }), 0).segments[0]).toEqual({ kind: "opponent", text: "Claude" });
	});

	it("damage has a damage segment holding the number", () => {
		const { segments } = describeEvent(ev({ type: "damage", amount: 3 }), 0);
		const hit = segments.find((segment) => segment.kind === "damage");
		expect(hit?.text).toContain("3");
	});

	it("a hidden draw of Claude has no card segment", () => {
		const { segments } = describeEvent(ev({ type: "draw", player: 1 }), 0);
		expect(segments.some((segment) => segment.kind === "card")).toBe(false);
	});

	it("names the viewer by seat, not by player 0", () => {
		expect(describeEvent(ev({ type: "end_turn", player: 1 }), 1).text).toBe("Bạn kết thúc lượt");
		expect(describeEvent(ev({ type: "end_turn", player: 0 }), 1).text).toBe("Claude kết thúc lượt");
	});

	it("phase_start is a phase separator with the PhaseBar label", () => {
		expect(describeEvent(ev({ type: "phase_start", detail: "main2" }), 0)).toMatchObject({ text: "— Main 2 —", kind: "phase" });
	});

	it("phase_start with an unknown phase falls back to the raw detail", () => {
		expect(describeEvent(ev({ type: "phase_start", detail: "weird" }), 0).text).toBe("— weird —");
	});

	it("phase_end is hidden", () => {
		expect(describeEvent(ev({ type: "phase_end", detail: "main2" }), 0).kind).toBe("hidden");
	});
});
