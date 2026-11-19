import { describe, expect, it } from "vitest";
import type { Action, ActionType } from "@/types";
import { actionLabel } from "@/utils/actionLabel";

function act(type: ActionType, over: Partial<Action> = {}): Action {
	return {
		id: type,
		type,
		hand_idx: -1,
		field_idx: -1,
		attacker_idx: -1,
		target_idx: -1,
		direct: false,
		stance: "",
		...over,
	};
}

describe("actionLabel", () => {
	it.each<[string, Action, string]>([
		["summon attack", act("summon", { hand_idx: 0, stance: "attack" }), "Summon (tấn công)"],
		["summon defense", act("summon", { hand_idx: 0, stance: "defense" }), "Summon (phòng thủ)"],
		["change_stance", act("change_stance", { field_idx: 0, stance: "defense" }), "Đổi thế"],
		["attack direct", act("attack", { attacker_idx: 0, direct: true }), "Đánh trực tiếp"],
		["attack unit", act("attack", { attacker_idx: 0, target_idx: 1 }), "Tấn công"],
		["to_battle", act("to_battle"), "Vào battle"],
		["end_battle", act("end_battle"), "Kết thúc battle"],
		["end_turn", act("end_turn"), "Kết thúc lượt"],
		["discard", act("discard", { hand_idx: 2 }), "Bỏ lá này"],
	])("%s", (_, action, want) => {
		expect(actionLabel(action)).toBe(want);
	});

	it("labels from the structured fields, never the id", () => {
		expect(actionLabel(act("summon", { id: "attack:0:0", stance: "defense" }))).toBe("Summon (phòng thủ)");
	});
});
