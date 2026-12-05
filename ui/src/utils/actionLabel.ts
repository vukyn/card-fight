import type { Action, Card } from "@/types";

/**
 * Vietnamese menu label for one legal action, read from its structured fields (never from `id`).
 * A summon also shows its cost: the sacrifice count from the action, the HP from `card` (the hand
 * card; display only, `legal` still decides what can be played).
 */
export function actionLabel(a: Action, card?: Card): string {
	switch (a.type) {
		case "summon":
			return `${a.stance === "defense" ? "Summon (phòng thủ)" : "Summon (tấn công)"}${costSuffix(a, card)}`;
		case "summon_free":
			return `${FREE_SUMMON} (${a.stance === "defense" ? "phòng thủ" : "tấn công"})`;
		case "summon_opp":
			return `${OPP_SUMMON} (${a.stance === "defense" ? "phòng thủ" : "tấn công"})${oppCostSuffix(a)}`;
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
		case "activate":
			return "Kích hoạt";
		case "cast":
			return "Dùng";
		case "set":
			return "Úp";
		case "choose":
			// Answered in the decision dialog, never from a card's menu.
			return "Chọn";
		case "order":
			// The setup choice carries no structured field; its two ids are fixed by the engine.
			return a.id === "order:second" ? "Đi sau" : "Đi trước";
		case "opening":
			// Answered in the opening dialog, never from a card's menu.
			return a.id === "redraw" ? "Đổi bài" : "Giữ bài";
	}
}

/**
 * The label of a summon in a hand card's menu, which stands for every summon of the card: the stance
 * comes last (WEB-023), so it shows only the cost.
 */
export function summonEntryLabel(a: Action, card?: Card): string {
	if (a.type === "summon_opp") return `${OPP_SUMMON}${oppCostSuffix(a)}`;
	if (a.type === "summon_free") return FREE_SUMMON;
	return `Summon${costSuffix(a, card)}`;
}

/** RUL-031: a summon onto the opponent's field, paid with their monsters. */
const OPP_SUMMON = "Triệu hồi lên sân đối thủ";

/** EFX-076: a free Special Summon to your own field while the opponent holds the card's tag. */
const FREE_SUMMON = "Triệu hồi ĐB miễn phí";

function oppCostSuffix(a: Action): string {
	return ` (Hiến tế ${a.sacrifice?.length ?? 0} quái đối thủ)`;
}

/** The label of one entry of a summon's stance pick (WEB-023). */
export function stancePickLabel(a: Action): string {
	return a.stance === "defense" ? "Phòng thủ" : "Tấn công";
}

function costSuffix(a: Action, card?: Card): string {
	const parts: string[] = [];
	// The card's printed cost wins: a weighted unit (RUL-014) may pay it with fewer slots.
	if (a.sacrifice && a.sacrifice.length > 0) parts.push(`Hiến tế ${card?.cost?.sacrifice ?? a.sacrifice.length}`);
	if (card?.cost?.hp) parts.push(`Trả máu ${card.cost.hp}`);
	return parts.length > 0 ? ` (${parts.join(" · ")})` : "";
}
