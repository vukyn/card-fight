import type { Action } from "@/types";

/** Vietnamese menu label for one legal action, read from its structured fields (never from `id`). */
export function actionLabel(a: Action): string {
	switch (a.type) {
		case "summon":
			return a.stance === "defense" ? "Summon (phòng thủ)" : "Summon (tấn công)";
		case "change_stance":
			return "Đổi thế";
		case "attack":
			return a.direct ? "Đánh trực tiếp" : "Tấn công";
		case "to_battle":
			return "Vào battle";
		case "end_battle":
			return "Kết thúc battle";
		case "end_turn":
			return "Kết thúc lượt";
		case "discard":
			return "Bỏ lá này";
		case "choose":
			// Answered in the decision dialog, never from a card's menu.
			return "Chọn";
	}
}
