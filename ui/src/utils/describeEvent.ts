import type { GameEvent, PlayerId } from "@/types";
import { PHASE_LABEL } from "@/consts";

export type SegmentKind = "plain" | "card" | "me" | "opponent" | "damage";

/** A run of log text the UI may style by `kind`. */
export interface Segment {
	text: string;
	kind: SegmentKind;
}

export interface EventLine {
	text: string;
	/** Same characters as `text`, split into styled runs: `segments.map(s => s.text).join("") === text`. */
	segments: Segment[];
	/** `phase` is a separator, `hidden` is not shown at all. */
	kind: "line" | "phase" | "hidden";
}

const plain = (text: string): Segment => ({ text, kind: "plain" });
const card = (text: string): Segment => ({ text, kind: "card" });
const damage = (text: string): Segment => ({ text, kind: "damage" });

/** Vietnamese log text for one event, seen from seat `you`. Pure display; no rules. */
export function describeEvent(e: GameEvent, you: PlayerId): EventLine {
	const mine = e.player === you;
	const who: Segment = { text: mine ? "Bạn" : "Claude", kind: mine ? "me" : "opponent" };
	const name = card(e.card?.name ?? "?");
	const detail = (open: string) => (e.detail ? [plain(`${open}${e.detail})`)] : []);
	const line = (...segments: Segment[]): EventLine => ({
		text: segments.map((segment) => segment.text).join(""),
		segments,
		kind: "line",
	});
	switch (e.type) {
		case "game_start":
			return line(plain("Bắt đầu ván"));
		case "first_player":
			return line(who, plain(" đi trước"));
		case "draw":
			return line(who, plain(" rút "), e.card ? card(e.card.name) : plain("1 lá"));
		case "turn_start":
			return line(plain(`Lượt ${e.turn} - `), who);
		case "summon":
			// Slots are shown 1-based.
			return line(who, plain(" summon "), name, ...(e.slot !== undefined ? [plain(` vào ô ${e.slot + 1}`)] : []), ...detail(" ("));
		case "change_stance":
			return line(who, plain(" đổi "), name, plain(` sang ${e.detail ?? ""}`));
		case "attack":
			return line(who, plain(": "), name, plain(" tấn công "), e.target ? card(e.target.name) : plain("trực tiếp"));
		case "damage":
			// e.player is the victim.
			return line(who, plain(" nhận "), damage(`${e.amount ?? 0} sát thương`), ...detail(" ("));
		case "destroy":
			return line(name, plain(" bị tiêu diệt"));
		case "effect":
			return line(plain("Hiệu ứng "), name, ...(e.card?.text ? [plain(`: ${e.card.text}`)] : []));
		case "to_battle":
			return line(who, plain(" vào battle"));
		case "discard":
			return line(who, plain(" bỏ "), e.card ? card(e.card.name) : plain("1 lá"));
		case "phase_start": {
			const text = `— ${PHASE_LABEL[e.detail ?? ""] ?? e.detail ?? ""} —`;
			return { text, segments: [plain(text)], kind: "phase" };
		}
		case "phase_end":
			return { text: "", segments: [], kind: "hidden" };
		case "end_battle":
			return line(who, plain(" kết thúc battle"));
		case "end_turn":
			return line(who, plain(" kết thúc lượt"));
		case "game_over":
			return line(plain("Hết ván" + (e.detail ? `: ${e.detail}` : "")));
		default:
			return line(plain(e.type + (e.detail ? ` ${e.detail}` : "")));
	}
}
