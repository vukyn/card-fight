import type { ChoiceOption, Decision, GameEvent, Keyword, PlayerId } from "@/types";
import { COUNTER_LABEL, PHASE_LABEL } from "@/consts";
import { effectLine } from "./effectLine";
import type { Lang } from "./settingsStorage";
import { modDuration } from "./unitMods";

export type SegmentKind = "plain" | "card" | "me" | "opponent" | "damage" | "heal";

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

/**
 * Labels of decision options seen so far, keyed by source card, asking trigger and option id. A decision is
 * closed by the time its answer is logged, so the log keeps the labels the views showed.
 */
export type OptionLabels = Readonly<Record<string, string>>;

const labelKey = (cardId: string, trigger: string | undefined, optionId: string) => `${cardId}|${trigger ?? ""}|${optionId}`;

/** Adds the options of `decision` to `labels`; returns `labels` itself when nothing is new. */
export function mergeOptionLabels(labels: OptionLabels, decision: Decision | undefined, lang: Lang = "vi"): OptionLabels {
	if (!decision) return labels;
	const shown = (option: ChoiceOption) => optionLabel(option, lang);
	const fresh = decision.options.filter((option) => labels[labelKey(decision.card.id, decision.trigger, option.id)] !== shown(option));
	if (fresh.length === 0) return labels;
	return { ...labels, ...Object.fromEntries(fresh.map((option) => [labelKey(decision.card.id, decision.trigger, option.id), shown(option)])) };
}

/** The label of an option in the text language: `label_en` for English when the server sent it, else `label`. */
export function optionLabel(option: { label: string; label_en?: string }, lang: Lang): string {
	return lang === "en" && option.label_en ? option.label_en : option.label;
}

const OWN_SUFFIXES = ["(của bạn)", "(yours)"];
const OTHER_SUFFIXES = ["(đối thủ)", "(opponent)"];

/**
 * Option labels are written once, from the deciding seat's view ("(của bạn)" = the decider's own). Swaps those
 * two suffixes so the other seat reads them from its own side; a label without them is unchanged.
 */
export function swapSides(label: string): string {
	for (const [at, own] of OWN_SUFFIXES.entries()) {
		if (label.endsWith(own)) return label.slice(0, -own.length) + OTHER_SUFFIXES[at];
	}
	for (const [at, other] of OTHER_SUFFIXES.entries()) {
		if (label.endsWith(other)) return label.slice(0, -other.length) + OWN_SUFFIXES[at];
	}
	return label;
}

const plain = (text: string): Segment => ({ text, kind: "plain" });
const card = (text: string): Segment => ({ text, kind: "card" });

/** The log text of an `effect` event: the effect that fired (`detail` is its trigger), or every effect when none matches. */
function effectParts(e: GameEvent, keywords: Keyword[] | undefined): Segment[] {
	const effects = e.card?.effects ?? [];
	const fired = effects.filter((effect) => effect.trigger === e.detail);
	const shown = (fired.length > 0 ? fired : effects).filter((effect) => effect.text);
	if (shown.length === 0) return [];
	return [plain(`: ${shown.map((effect) => effectLine(effect.trigger, effect.text, keywords)).join(" · ")}`)];
}
const damage = (text: string): Segment => ({ text, kind: "damage" });
const heal = (text: string): Segment => ({ text, kind: "heal" });

/** How a game ended, from the `game_over` detail; an unknown detail shows as is. */
const GAME_OVER_DETAIL: Record<string, string> = { hp_zero: "hết HP", deck_out: "hết bài", concede: "đầu hàng" };

/**
 * Vietnamese log text for one event, seen from seat `you`. Pure display; no rules. `labels` names
 * the options of decision answers; an unknown option shows its raw id. `keywords` names an
 * effect line's trigger; without it the line shows the body alone.
 */
export function describeEvent(e: GameEvent, you: PlayerId, labels: OptionLabels = {}, keywords?: Keyword[], lang: Lang = "vi"): EventLine {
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
		case "shuffle":
			return line(who, plain(" xào bài"));
		case "coin_toss":
			return line(who, plain(" thắng tung đồng xu"));
		case "redraw":
			// The opening redraw (RUL-027); `opening_choice` only says who answered, never what.
			return line(who, plain(" đổi bài đầu trận"));
		case "opening_choice":
			return line(who, plain(" đã chọn"));
		case "order":
			return line(who, plain(e.detail === "second" ? " chọn đi sau" : " chọn đi trước"));
		case "draw":
			return line(who, plain(" rút "), e.card ? card(e.card.name) : plain("1 lá"));
		case "mill":
			// An effect sent a monster from the deck to the graveyard (EFX-055, Grave Calling); public.
			return line(who, plain(" đưa "), name, plain(" từ deck xuống mộ"));
		case "grave_to_deck":
			// An effect shuffled a monster from the graveyard into its owner's deck (EFX-066, Hung Temple); public.
			return line(who, plain(" xáo "), name, plain(" từ mộ vào deck"));
		case "grave_to_hand":
			// An effect took a card from its owner's graveyard into the hand (EFX-092); the card is public, the hand position is never shown.
			return line(who, plain(" lấy "), name, plain(" từ mộ lên tay"));
		case "search":
			// An effect put a card from the deck into the hand, shown to both seats (EFX-055, Wayfinding).
			return line(who, plain(" lấy "), name, plain(" từ deck lên tay"));
		case "steal": {
			// A unit's owner took a random card from its controller's hand (RUL-021); the card is public to both seats.
			const from: Segment = { text: mine ? "Claude" : "bạn", kind: mine ? "opponent" : "me" };
			return line(who, plain(" lấy "), name, plain(" từ tay "), from, ...(e.target ? [plain(" ("), card(e.target.name), plain(")")] : []));
		}
		case "hatch":
			// A hatching token left the field to hatch (EFX-057); the placements follow.
			return line(name, plain(" của "), who, plain(" nở"));
		case "retire":
			// A continuous spell left its zone for the graveyard on its own effect, not destroyed (EFX-069).
			return line(name, plain(" của "), who, plain(" vào mộ"));
		case "expose":
			// A face-down card became visible to the opponent (EFX-063); public.
			return line(name, plain(" của "), who, plain(" bị lộ"));
		case "create":
			// An effect created a card into the hand (EFX-065, Lang Liêu); the card is public.
			return line(who, plain(" tạo 1 lá "), name, plain(" trên tay"));
		case "reveal":
			// An effect turned a deck card face up for both seats (EFX-055, Fortune Reading); `detail` is its position.
			return line(who, plain(" lật lá đầu deck: "), name);
		case "turn_start":
			return line(plain(`Lượt ${e.turn} - `), who);
		case "summon":
			// A summon onto the opponent's field (RUL-021): `player` is the field's controller, the summoner the other seat.
			if (e.foreign) {
				const summoner: Segment = { text: mine ? "Claude" : "Bạn", kind: mine ? "opponent" : "me" };
				return line(summoner, plain(" summon "), name, plain(` lên sân ${mine ? "của bạn" : "đối thủ"}`), ...(e.slot !== undefined ? [plain(` vào ô ${e.slot + 1}`)] : []), ...detail(" ("));
			}
			// Slots are shown 1-based.
			return line(who, plain(" summon "), name, ...(e.from === "grave" ? [plain(" từ mộ")] : []), ...(e.slot !== undefined ? [plain(` vào ô ${e.slot + 1}`)] : []), ...detail(" ("));
		case "change_stance":
			// An effect's stance change (EFX-059) always goes to defense and carries no stance in `detail`.
			if (e.detail === "effect") return line(name, plain(" chuyển sang thế Phòng thủ (hiệu ứng)"));
			return line(who, plain(" đổi "), name, plain(` sang ${e.detail ?? ""}`));
		case "attack":
			return line(
				who,
				plain(": "),
				name,
				plain(" tấn công "),
				e.target ? card(e.target.name) : plain("trực tiếp"),
				...(e.attacker_mod ? [plain(` (ATK ${String(e.attacker_mod).replace("-", "−")} do bẫy)`)] : []),
			);
		case "declare":
			// The attack waits for the defender's trap window; the battle's own `attack` line follows if it goes on.
			return line(who, plain(": "), name, plain(" tuyên bố tấn công "), e.target ? card(e.target.name) : plain("trực tiếp"));
		case "set":
			// The other seat's copy carries a blank card: a set card is never named to the opponent.
			return line(who, plain(" úp "), mine && e.card?.name ? card(e.card.name) : plain("một lá"));
		case "trap":
			return line(who, plain(" kích hoạt bẫy "), name);
		case "attack_cancel":
			// A trap cancelled the declared attack (EFX-034): no `attack` line follows. `detail` "defense" = the
			// attacker was sent to Phòng thủ.
			return line(plain("Đòn tấn công của "), name, plain(" bị huỷ"), ...(e.detail === "defense" ? [plain("; "), name, plain(" chuyển sang thế Phòng thủ")] : []));
		case "hand_trap":
			// A Từ tay card answered from the hand (RUL-030); the card is named, never its hand position.
			return line(who, plain(" dùng "), name, plain(" từ tay"));
		case "deck_lock":
			// Hush Crow (RUL-030): `player` is the locked side.
			return line(who, plain(" không thêm được lá từ deck lên tay đến hết lượt"));
		case "negate_monsters":
			// Royal Edict (EFX-080): `player` is the caster; the other side's monsters are negated until the end of the turn.
			return line(who, plain(` vô hiệu hiệu ứng mọi quái của ${mine ? "Claude" : "bạn"} đến hết lượt`), ...(e.card ? [plain(" ("), name, plain(")")] : []));
		case "battle_skip":
			// A spell took away its caster's Battle phase for the turn (EFX-055, Blood Resurrection); public.
			return line(who, plain(" bỏ Battle phase lượt này"), ...(e.card ? [plain(" ("), name, plain(")")] : []));
		case "damage":
			// e.player is the victim. A `card` marks effect damage (battle damage has none): its owner, the other seat, deals it.
			if (e.card) {
				const dealt = e.player !== you;
				return line({ text: dealt ? "Bạn" : "Claude", kind: dealt ? "me" : "opponent" }, plain(" gây "), damage(`${e.amount ?? 0} sát thương`), plain(" ("), name, plain(")"));
			}
			return line(who, plain(" nhận "), damage(`${e.amount ?? 0} sát thương`), ...detail(" ("));
		case "heal":
			// e.player is the one healed; `card` is the source.
			return line(who, plain(" hồi "), heal(`${e.amount ?? 0} HP`), ...(e.card ? [plain(" ("), name, plain(")")] : []));
		case "destroy":
			// A negated or targetless field spell never took effect (RUL-018); a negated environment leaves the old one in place.
			// Both name the owner, like the zone destroy line below (WEB-027).
			if (e.detail === "negated") return line(name, plain(` ${mine ? "của bạn" : "của Claude"} bị vô hiệu`));
			if (e.detail === "no_target") return line(name, plain(` ${mine ? "của bạn" : "của Claude"} không còn mục tiêu`));
			// A continuous spell leaving at its owner's End phase (RUL-015): its lifetime ran out, or its upkeep was not paid.
			if (e.detail === "expired") return line(name, plain(" hết hạn"));
			if (e.detail === "upkeep") return line(name, plain(" bị phá: không đủ HP trả phí duy trì"));
			// An environment that locks the larger side destroyed itself at a turn end with equal monster counts (EFX-083).
			if (e.detail === "even") return line(name, plain(" bị phá: số quái hai bên bằng nhau"));
			// The material of a merged unit going to the graveyard with its top (RUL-022).
			if (e.detail === "material") return line(plain("Nguyên liệu "), name, plain(e.card?.token ? " biến mất" : " cùng bị tiêu diệt"));
			// A spell leaving its zone carries the zone; a token leaves no card behind.
			if (e.zone) return line(name, plain(` ${mine ? "của bạn" : "của Claude"} bị phá`));
			return line(name, plain(e.card?.token ? " biến mất" : " bị tiêu diệt"));
		case "buff":
			return line(name, plain(` được +${e.amount ?? 0} ${e.detail === "def" ? "DEF" : "ATK"}${e.until_turn !== undefined ? ` (${modDuration(e.until_turn, e.turn)})` : ""}`));
		case "counter":
			// `detail` is the counter kind, `amount` the new count. A spell zone's pile (`zone`) reads as its total.
			if (e.zone) return line(name, plain(`: ${COUNTER_LABEL[e.detail ?? ""] ?? e.detail ?? ""} ${e.amount ?? 0}`));
			return line(name, plain(`: +1 counter ${COUNTER_LABEL[e.detail ?? ""] ?? e.detail ?? ""} (${e.amount ?? 0})`));
		case "cost":
			// A continuous spell's upkeep carries the spell (RUL-015); a summon's HP cost carries none.
			return e.card ? line(who, plain(" trả "), damage(`${e.amount ?? 0} máu`), plain(` (${e.card.name})`)) : line(who, plain(" trả "), damage(`${e.amount ?? 0} máu`));
		case "sacrifice":
			// A foreign unit (RUL-021) is the controller's to sacrifice but the other player's card.
			return line(who, plain(" hiến tế "), name, ...(e.foreign ? [plain(` (lá của ${mine ? "đối thủ" : "bạn"})`)] : []));
		case "protect":
			return line(name, plain(" Bất tử: không bị phá"));
		case "ward":
			// A trap's turn ward (EFX-055): a unit kept from being destroyed, or damage kept off the player this turn.
			if (e.detail === "turn") return line(name, plain(" không bị phá (lượt này)"));
			if (e.detail === "damage") return line(who, plain(` không nhận ${e.amount ?? 0} sát thương`));
			// A Royal Edict on this side (EFX-080) kept a battle's damage off the player; `card` is the spell.
			if (e.detail === "battle") return line(who, plain(` không nhận ${e.amount ?? 0} sát thương chiến đấu lượt này`), ...(e.card ? [plain(" ("), name, plain(")")] : []));
			// An attached equip (Arcane Ward) kept the unit from an effect destroy (EFX-055); `player` is its owner.
			return line(name, plain(" miễn phá huỷ bởi hiệu ứng: không bị phá"));
		case "merge":
			// Khắc nhập (RUL-022): `card` is the top that stays, `target` the material that lies under it.
			return line(who, plain(" khắc nhập "), card(e.target?.name ?? "?"), plain(" vào "), name);
		case "lock":
			// An effect locked the unit out of attacking (EFX-046); `player` is its owner.
			return line(name, plain(" bị trói: không tấn công được lượt tới"));
		case "return":
			// Thu hồi to the deck or of a token (EFX-073); a plain return is the hand.
			if (e.detail === "deck") return line(name, plain(" bị Thu hồi về deck"));
			if (e.detail === "token") return line(name, plain(" bị Thu hồi và biến mất"));
			return line(name, plain(" trở về tay"));
		case "water": {
			// The Mực nước changed (RUL-020): `player` owns the effect, `amount` is the new level, `card` the source. The recalls it causes log as `return`.
			// The End-phase drop (detail "recede") has no card and no owner's effect.
			if (e.detail === "recede") return line(plain(`Nước rút: Mực nước xuống ${e.amount ?? 0}`));
			const lowered = e.detail === "lower";
			return line(who, plain(` ${lowered ? "hạ" : "nâng"} Mực nước ${lowered ? "xuống" : "lên"} ${e.amount ?? 0} (`), name, plain(")"));
		}
		case "self_destruct": {
			const id = e.detail ?? "";
			const label = keywords?.find((keyword) => keyword.id === "self_destruct")?.conditions?.find((condition) => condition.id === id)?.label;
			return line(name, plain(` tự huỷ (${label ?? id})`));
		}
		case "decision": {
			// A trap window's card is blank: the line names the window, never a card.
			if (e.detail === "open" && e.trigger === "attacked" && !e.card?.name) return line(plain("Chờ "), who, plain(" phản hồi đòn tấn công"));
			// A chain window (RUL-018) answers the newest link's effect.
			if (e.detail === "open" && e.trigger === "opp_effect") return line(plain("Chờ "), who, plain(" phản hồi hiệu ứng "), name);
			// The third-summon window (EFX-078) has a blank card too.
			if (e.detail === "open" && e.trigger === "opp_third_summon") return line(plain("Chờ "), who, plain(" phản hồi Triệu hồi lá thứ 3"));
			if (e.detail === "open") return line(plain("Hiệu ứng "), name, plain(": chờ "), who, plain(" quyết định"));
			const id = e.detail ?? "";
			const written = (lang === "en" && e.label_en) || e.label || (e.card && labels[labelKey(e.card.id, e.trigger, id)]) || id;
			// Labels are written from the decider's view; the other seat reads them flipped.
			const label = mine ? written : swapSides(written);
			return line(who, plain(` chọn: ${label}`));
		}
		case "activate":
			// Field activations carry the slot; graveyard ones `grave:<idx>`; an environment's `zone: "env"`.
			return line(who, plain(" kích hoạt "), name, ...(e.detail?.startsWith("grave:") ? [plain(" từ mộ")] : []));
		case "cast":
			// `detail` is the spell kind. A field spell names where it went (an equip's `target` is its monster);
			// an instant's effect line follows and shows what it does.
			if (e.detail === "equip") return line(who, plain(" trang bị "), name, plain(" cho "), card(e.target?.name ?? "?"), ...(e.foreign ? [plain(" của đối phương")] : []));
			if (e.detail === "environment") return line(who, plain(" đặt môi trường "), name);
			return line(who, plain(" dùng "), name);
		case "effect":
			// Khi tấn công's modifier rides on its own `effect` event (RUL-018).
			return line(plain("Hiệu ứng "), name, ...effectParts(e, keywords), ...(e.detail === "attack" && e.mod ? [plain(` (với ${e.mod.replaceAll("-", "−")})`)] : []));
		case "chain":
			// A link entered a chain a window opened on; `link` is its 1-based depth.
			return line(name, plain(` vào chuỗi (mắt ${e.link ?? "?"})`));
		case "negate":
			return line(plain(`Mắt ${e.link ?? "?"} (`), name, plain(") bị vô hiệu"));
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
		case "concede":
			// RUL-023: the game_over line that follows says who won.
			return line(who, plain(" đầu hàng"));
		case "game_over":
			return line(plain("Hết ván" + (e.detail ? `: ${GAME_OVER_DETAIL[e.detail] ?? e.detail}` : "")));
		default:
			return line(plain(e.type + (e.detail ? ` ${e.detail}` : "")));
	}
}
