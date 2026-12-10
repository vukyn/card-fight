import { describe, expect, it } from "vitest";
import type { Action, ActionType } from "@/types";
import { KEYWORDS } from "@/fixtures";
import { i18n } from "@/i18n";
import { actionLabel, stancePickLabel, summonEntryLabel } from "@/utils/actionLabel";
import { localizeKeywords } from "@/utils/localize";

function act(type: ActionType, over: Partial<Action> = {}): Action {
	return {
		id: type,
		type,
		hand_idx: -1,
		field_idx: -1,
		attacker_idx: -1,
		target_idx: -1,
		grave_idx: -1,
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
		["cast", act("cast", { id: "cast:1", hand_idx: 1 }), "Dùng"],
		["set", act("set", { id: "set:2", hand_idx: 2 }), "Úp"],
		["order first", act("order", { id: "order:first" }), "Đi trước"],
		["order second", act("order", { id: "order:second" }), "Đi sau"],
	])("%s", (_, action, want) => {
		expect(actionLabel(action)).toBe(want);
	});

	it("labels a summon onto the opponent's field with its sacrifice of their monsters (RUL-031)", () => {
		const a = act("summon_opp", { hand_idx: 0, field_idx: 1, stance: "attack", sacrifice: [0, 2] });
		expect(actionLabel(a)).toBe("Triệu hồi lên sân đối thủ (tấn công) (Hiến tế 2 quái đối thủ)");
		expect(summonEntryLabel(a)).toBe("Triệu hồi lên sân đối thủ (Hiến tế 2 quái đối thủ)");
	});

	it("labels a free summon to your own field (EFX-076)", () => {
		const a = act("summon_free", { hand_idx: 0, field_idx: 1, stance: "defense" });
		expect(actionLabel(a)).toBe("Triệu hồi ĐB miễn phí (phòng thủ)");
		expect(summonEntryLabel(a)).toBe("Triệu hồi ĐB miễn phí");
	});

	it("labels from the structured fields, never the id", () => {
		expect(actionLabel(act("summon", { id: "attack:0:0", stance: "defense" }))).toBe("Summon (phòng thủ)");
	});

	it("a summon shows its cost: sacrifice count from the action, HP from the hand card", () => {
		const summon = act("summon", { hand_idx: 0, stance: "attack", sacrifice: [0, 2] });
		const card = { id: "dragon", name: "Dragon", atk: 5, def: 5, cost: { sacrifice: 2, hp: 3 } };
		expect(actionLabel(summon, card)).toBe("Summon (tấn công) (Hiến tế 2 · Trả máu 3)");
		expect(actionLabel(summon)).toBe("Summon (tấn công) (Hiến tế 2)");
		expect(actionLabel(act("summon", { stance: "defense" }), { ...card, cost: { hp: 4 } })).toBe("Summon (phòng thủ) (Trả máu 4)");
	});

	it("a weighted sacrifice (RUL-014) still shows the card's Hiến tế cost, not the slot count", () => {
		const summon = act("summon", { hand_idx: 0, stance: "attack", sacrifice: [1] });
		const card = { id: "dragon", name: "Dragon", atk: 5, def: 5, cost: { sacrifice: 2 } };
		expect(actionLabel(summon, card)).toBe("Summon (tấn công) (Hiến tế 2)");
	});
});

describe("English", () => {
	const t = i18n.getFixedT("en");
	const keywords = localizeKeywords(KEYWORDS, "en");
	const label = (action: Action, card?: Parameters<typeof actionLabel>[1]) => actionLabel(action, card, keywords, t);

	it.each<[string, Action, string]>([
		["summon attack", act("summon", { stance: "attack" }), "Summon (attack)"],
		["summon defense", act("summon", { stance: "defense" }), "Summon (defense)"],
		["summon_free", act("summon_free", { stance: "defense" }), "Free Special Summon (defense)"],
		["change_stance", act("change_stance"), "Change Stance"],
		["attack direct", act("attack", { direct: true }), "Direct attack"],
		["attack unit", act("attack"), "Attack"],
		["to_battle", act("to_battle"), "Enter Battle"],
		["end_battle", act("end_battle"), "End Battle"],
		["end_turn", act("end_turn"), "End Turn"],
		["discard", act("discard"), "Discard this card"],
		["activate", act("activate"), "Activate"],
		["cast", act("cast"), "Use"],
		["set", act("set"), "Set"],
		["choose", act("choose"), "Choose"],
		["order first", act("order", { id: "order:first" }), "Go first"],
		["order second", act("order", { id: "order:second" }), "Go second"],
		["redraw", act("opening", { id: "redraw" }), "Redraw"],
		["keep", act("opening", { id: "keep" }), "Keep"],
	])("%s", (_, action, want) => {
		expect(label(action)).toBe(want);
	});

	it("builds the cost suffix from the served keyword labels", () => {
		const summon = act("summon", { stance: "attack", sacrifice: [0, 2] });
		const card = { id: "dragon", name: "Dragon", atk: 5, def: 5, cost: { sacrifice: 2, hp: 1 } };
		expect(label(summon, card)).toBe("Summon (attack) (Sacrifice 2 · Pay Life 1)");
		expect(summonEntryLabel(summon, card, keywords, t)).toBe("Summon (Sacrifice 2 · Pay Life 1)");
	});

	it("labels a summon onto the opponent's field", () => {
		const a = act("summon_opp", { stance: "attack", sacrifice: [0, 2] });
		expect(label(a)).toBe("Summon onto the opponent's field (attack) (Sacrifice 2 of the opponent's monsters)");
		expect(summonEntryLabel(a, undefined, keywords, t)).toBe("Summon onto the opponent's field (Sacrifice 2 of the opponent's monsters)");
		expect(summonEntryLabel(act("summon_free"), undefined, keywords, t)).toBe("Free Special Summon");
	});

	it("labels the stance pick", () => {
		expect(stancePickLabel(act("summon", { stance: "defense" }), t)).toBe("Defense");
		expect(stancePickLabel(act("summon", { stance: "attack" }), t)).toBe("Attack");
	});

	it("keeps the served keyword words when the chrome is Vietnamese", () => {
		expect(actionLabel(act("summon", { stance: "attack", sacrifice: [0] }), undefined, keywords, i18n.getFixedT("vi"))).toBe("Summon (tấn công) (Sacrifice 1)");
	});
});
