import type { GameEvent, PlayerId } from "@/types";
import { PHASE_LABEL } from "@/consts";

export interface EventLine {
	text: string;
	/** `phase` is a separator, `hidden` is not shown at all. */
	kind: "line" | "phase" | "hidden";
}

/** Vietnamese log text for one event, seen from seat `you`. Pure display; no rules. */
export function describeEvent(e: GameEvent, you: PlayerId): EventLine {
	const who = e.player === you ? "Bạn" : "Claude";
	const name = e.card?.name ?? "?";
	const line = (text: string): EventLine => ({ text, kind: "line" });
	switch (e.type) {
		case "game_start":
			return line("Bắt đầu ván");
		case "first_player":
			return line(`${who} đi trước`);
		case "draw":
			return line(`${who} rút ${e.card ? e.card.name : "1 lá"}`);
		case "turn_start":
			return line(`Lượt ${e.turn} - ${who}`);
		case "summon":
			return line(`${who} summon ${name}${e.detail ? ` (${e.detail})` : ""}`);
		case "change_stance":
			return line(`${who} đổi ${name} sang ${e.detail ?? ""}`);
		case "attack":
			return line(`${who}: ${name} tấn công ${e.target ? e.target.name : "trực tiếp"}`);
		case "damage":
			// e.player is the victim.
			return line(`${who} nhận ${e.amount ?? 0} sát thương${e.detail ? ` (${e.detail})` : ""}`);
		case "destroy":
			return line(`${name} bị tiêu diệt`);
		case "to_battle":
			return line(`${who} vào battle`);
		case "discard":
			return line(`${who} bỏ ${e.card ? e.card.name : "1 lá"}`);
		case "phase_start":
			return { text: `— ${PHASE_LABEL[e.detail ?? ""] ?? e.detail ?? ""} —`, kind: "phase" };
		case "phase_end":
			return { text: "", kind: "hidden" };
		case "end_battle":
			return line(`${who} kết thúc battle`);
		case "end_turn":
			return line(`${who} kết thúc lượt`);
		case "game_over":
			return line("Hết ván" + (e.detail ? `: ${e.detail}` : ""));
		default:
			return line(e.type + (e.detail ? ` ${e.detail}` : ""));
	}
}
