import type { Card, Faction, Keyword, Tag } from "@/types";
import { factionLabel } from "./faction";
import { effectLine } from "./effectLine";

/** Labels used when the keyword catalogue is not loaded; the server's catalogue wins when present. */
const FALLBACK_LABEL: Record<string, string> = {
	presence: "Hiện diện",
	sacrifice: "Hiến tế",
	blood: "Trả máu",
	self_destruct: "Tự huỷ",
	taunt: "Khiêu khích",
	flying: "Bay",
	undying: "Bất tử",
	recall: "Thu hồi",
	normal_summon: "Triệu hồi thường",
	special_summon: "Triệu hồi ĐB",
};
const FALLBACK_CONDITION: Record<string, string> = {
	after_attack: "sau khi đánh",
	own_turn_end: "cuối lượt của mình",
	opponent_turn_end: "cuối lượt đối phương",
	hand_empty: "khi hết bài trên tay",
	targeted: "khi bị nhắm đến",
};

export function keywordLabel(id: string, keywords: Keyword[] | undefined): string {
	return keywords?.find((keyword) => keyword.id === id)?.label ?? FALLBACK_LABEL[id] ?? id;
}

export function conditionLabel(id: string, keywords: Keyword[] | undefined): string {
	const known = keywords?.find((keyword) => keyword.id === "self_destruct")?.conditions?.find((condition) => condition.id === id);
	return known?.label ?? FALLBACK_CONDITION[id] ?? id;
}

/** A card-level sacrifice weight (RUL-019): the matched monster in each text language, and what it counts. */
export type CostWeight = { vi: string; en: string; weight: number };

/** One cost part: `presence` carries its already formatted condition text, the others an amount. */
export type CostPart =
	| { id: "presence"; text: string }
	| { id: "sacrifice"; amount: number; match?: string; all?: string[]; weight?: CostWeight }
	| { id: "blood"; amount: number };

type Match = { name?: string; contains?: string; faction?: string };

/** How a sacrifice filter reads after its count: `"X"` (the exact name), `tên có "X"` (a name part, as Hiện diện) or `Phe X`. */
function matchText(match: Match | undefined, factions?: Faction[]): string | undefined {
	if (match?.name) return `"${match.name}"`;
	if (match?.contains) return `tên có "${match.contains}"`;
	if (match?.faction) return `Phe ${factionLabel(match.faction, factions)}`;
	return undefined;
}

/** The monster a sacrifice weight names, Vietnamese and English: `quái "X"` / `a "X" monster`, and the name-part and faction forms. */
function weightText(match: Match, factions?: Faction[]): Pick<CostWeight, "vi" | "en"> {
	if (match.name) return { vi: `quái "${match.name}"`, en: `a "${match.name}" monster` };
	if (match.contains) return { vi: `quái tên có "${match.contains}"`, en: `a monster with "${match.contains}" in its name` };
	const label = factionLabel(match.faction ?? "", factions);
	return { vi: `quái Phe ${label}`, en: `a ${label} faction monster` };
}

/** The cost parts of a card, in display order: presence first, then sacrifice, then blood. */
export function costParts(card: Card, factions?: Faction[]): CostPart[] {
	const parts: CostPart[] = [];
	const presence = card.cost?.presence;
	if (presence?.name) parts.push({ id: "presence", text: `("${presence.name}")` });
	else if (presence?.contains) parts.push({ id: "presence", text: `(tên có "${presence.contains}")` });
	else if (presence?.faction) parts.push({ id: "presence", text: `(Phe ${factionLabel(presence.faction, factions)})` });
	const all = card.cost?.sacrifice_all;
	if (all && all.length > 0) {
		parts.push({ id: "sacrifice", amount: all.length, all: all.map((req) => matchText(req, factions) ?? "") });
	} else if (card.cost?.sacrifice) {
		const text = matchText(card.cost.sacrifice_match, factions);
		const sw = card.cost.sacrifice_weight;
		const weight = sw && { ...weightText(sw.match, factions), weight: sw.weight };
		parts.push({ id: "sacrifice", amount: card.cost.sacrifice, ...(text && { match: text }), ...(weight && { weight }) });
	}
	if (card.cost?.hp) parts.push({ id: "blood", amount: card.cost.hp });
	return parts;
}

/**
 * The text after a cost keyword: `(2)` for an amount (`(1 "Goblin")` when sacrifice names its victims), the condition for presence,
 * and `(2; quái Phe X tính 2)` for a card-level sacrifice weight (RUL-019), in English when `label` is the English keyword label.
 */
export function costSuffix(part: CostPart, label?: string): string {
	if (part.id === "presence") return part.text;
	if (part.id === "sacrifice" && part.weight) {
		const { vi, en, weight } = part.weight;
		return label === "Sacrifice" ? `(${part.amount}; ${en} counts ${weight})` : `(${part.amount}; ${vi} tính ${weight})`;
	}
	if (part.id === "sacrifice" && part.all) return `(${part.all.map((text) => `1 ${text}`).join(" + ")})`;
	return part.id === "sacrifice" && part.match ? `(${part.amount} ${part.match})` : `(${part.amount})`;
}

/** The label of a tag id (Nhóm) from the /api/tags catalogue; undefined without it, never the raw id. */
const tagLabel = (id: string, tags?: Tag[]): string | undefined => tags?.find((tag) => tag.id === id)?.label;

/** "Sau khi tấn công: " in front of the Shadow Assassin chip (Thu hồi is also the general effect term); English when the catalogue is. */
const afterAttackPrefix = (label: string): string => (label === "Recall" ? "After attacking: " : "Sau khi tấn công: ");

/** The engine-rule keywords a card carries as data, in display order: Khiêu khích, Bất tử (N), Thu hồi. */
export function flagLines(card: Card, keywords: Keyword[] | undefined, factions?: Faction[], tags?: Tag[]): { id: string; text: string }[] {
	const out: { id: string; text: string }[] = [];
	if (card.taunt) out.push({ id: "taunt", text: keywordLabel("taunt", keywords) });
	if (card.flying) out.push({ id: "flying", text: keywordLabel("flying", keywords) });
	if (card.undying) out.push({ id: "undying", text: `${keywordLabel("undying", keywords)} (${card.undying})` });
	if (card.recall) out.push({ id: "recall", text: `${afterAttackPrefix(keywordLabel("recall", keywords))}${keywordLabel("recall", keywords)}` });
	// RUL-016: no keyword of its own; the Triệu hồi thường term explains it.
	// RUL-021: a summon-to-opponent card names where it lands and who controls it.
	if (card.summon_to === "opponent") {
		out.push({ id: "normal_summon", text: `Chỉ ${keywordLabel("normal_summon", keywords)} lên sân đối thủ; đối thủ điều khiển` });
	} else if (card.no_special_summon && card.special_by_tag) {
		// EFX-093: one tag's cards may still Special Summon it.
		const label = tagLabel(card.special_by_tag, tags) ?? card.special_by_tag;
		out.push({ id: "normal_summon", text: `Chỉ ${keywordLabel("normal_summon", keywords)}, hoặc ${keywordLabel("special_summon", keywords)} bằng lá ${label}` });
	} else if (card.no_special_summon) {
		out.push({ id: "normal_summon", text: `Chỉ ${keywordLabel("normal_summon", keywords)}` });
	}
	// RUL-031: a Special-Summon-only card, and the summon onto the opponent's field by sacrificing theirs.
	if (card.special_only) out.push({ id: "special_summon", text: `Chỉ ${keywordLabel("special_summon", keywords)}` });
	// EFX-076: the Cự Thú group.
	const tagName = (id: string) => tags?.find((tag) => tag.id === id)?.label ?? id;
	if (card.tag_limit) out.push({ id: "special_summon", text: `Mỗi sân chỉ 1 quái ${tagName(card.tag_limit)}` });
	if (card.summon_free) {
		out.push({
			id: "special_summon",
			text: `Nếu sân đối thủ có quái ${tagName(card.summon_free.opp_tag)}: có thể ${keywordLabel("special_summon", keywords)} lá này từ tay lên sân bạn, không tốn gì`,
		});
	}
	// CRD-040: Xuống theo quân.
	if (card.follow_summon) {
		out.push({
			id: "follow_summon",
			text: `${keywordLabel("follow_summon", keywords)}: khi một quái Phe ${factionLabel(card.follow_summon.faction, factions)} khác (không phải ${card.name}) được triệu hồi lên sân bạn, có thể ${keywordLabel("special_summon", keywords)} lá này từ tay`,
		});
	}
	if (card.summon_opp) {
		out.push({
			id: "special_summon",
			text: `${keywordLabel("special_summon", keywords)} từ tay lên sân đối thủ (đối thủ điều khiển) bằng cách hiến tế ${card.summon_opp.sacrifice} quái của đối thủ`,
		});
	}
	// EFX-072: no keyword of its own.
	const needs = matchText(card.attack_needs, factions);
	if (needs) out.push({ id: "attack_needs", text: `Chỉ tấn công khi có ${needs} trên sân của bạn` });
	// EFX-067 / EFX-057: engine rules in the card data, no keyword of their own.
	if (card.deflect) out.push({ id: "deflect", text: "Khi bị tấn công lần đầu mỗi lượt: có thể chuyển đòn sang 1 quái khác của bạn" });
	if (card.hatch) out.push({ id: "hatch", text: `Đầu lượt của bạn: +1 Trứng; đủ ${card.hatch.at} Trứng thì nở thành ${card.hatch.count} ${card.hatch.into.name}` });
	// EFX-061: a monster that enters only through a tagged card's effect, and one copy per field.
	if (card.summon_by_tag) {
		const label = tagLabel(card.summon_by_tag, tags);
		out.push({ id: "summon_by_tag", text: label ? `Chỉ lên sân bằng hiệu ứng của lá ${label}` : "Chỉ lên sân bằng hiệu ứng của một lá cùng nhóm" });
	}
	if (card.one_per_field) out.push({ id: "one_per_field", text: "Mỗi sân 1 lá" });
	return out;
}

/** Whether an effect carries a body: then the card's `text` repeats it (an environment's loader-required text) and is not drawn.
 * An environment's ATK / DEF bonus is therefore drawn from `environment` data (`envBonusLine`), not from the effect body. */
export const hasEffectBody = (card: Card): boolean => !!card.effects?.some((effect) => effect.text.trim());

/**
 * The faction limit of an equip whose rules are an effect (EFX-048): its `text` ("Chỉ gắn cho quái Phe X. …") is replaced by
 * the effect body, so the limit is drawn from `equip.faction` instead. Undefined for every other card, and for an equip whose
 * `text` is drawn (that sentence already names its limit).
 */
export function equipLimitLine(card: Card, factions: Faction[] | undefined): string | undefined {
	if (card.spell !== "equip" || !card.equip?.faction || !hasEffectBody(card)) return undefined;
	return `Chỉ gắn cho quái Phe ${factionLabel(card.equip.faction, factions)}.`;
}

/**
 * What an equip whose rules are an effect grants (CRD-022): its `text` is replaced by the effect body, so the stats and
 * the protections are drawn from `equip` instead ("+2 ATK / +2 DEF; không bị phá huỷ bởi hiệu ứng"). Undefined for every
 * other card, for an equip that grants nothing (Seed of Life), and for one whose `text` is drawn.
 */
export function equipGrantLine(card: Card): string | undefined {
	if (card.spell !== "equip" || !card.equip || !hasEffectBody(card)) return undefined;
	const { atk, def, undying, taunt, flying, immune_effect_destroy, water_immune } = card.equip;
	const stats = [atk ? `+${atk} ATK` : "", def ? `+${def} DEF` : ""].filter(Boolean).join(" / ");
	const parts = [
		stats,
		undying ? `Bất tử (${undying})` : "",
		taunt ? "Khiêu khích" : "",
		flying ? "Bay" : "",
		immune_effect_destroy ? "không bị phá huỷ bởi hiệu ứng" : "",
		water_immune ? "không bị Mực nước Thu hồi" : "",
	].filter(Boolean);
	return parts.length > 0 ? `Quái được gắn: ${parts.join("; ")}.` : undefined;
}

/**
 * The ATK / DEF bonus of an environment whose rules are an effect (CRD-016, EFX-066): its `text` ("+N ATK cho quái Phe X. …")
 * is replaced by the effect body, so the bonus is drawn from `environment` instead. Undefined for every other card, for an
 * environment without a bonus, and for one whose `text` is drawn (that sentence already names the bonus).
 */
export function envBonusLine(card: Card, factions: Faction[] | undefined): string | undefined {
	if (card.spell !== "environment" || !card.environment || !hasEffectBody(card)) return undefined;
	const { atk, def, faction, stance, own_only } = card.environment;
	const stats = [atk ? `+${atk} ATK` : "", def ? `+${def} DEF` : ""].filter(Boolean);
	if (stats.length === 0) return undefined;
	// CRD-011: a stance filter and an own-side filter narrow who gets it.
	const words = [
		stance === "defense" ? "Phòng thủ" : stance === "attack" ? "Tấn công" : "",
		faction ? `Phe ${factionLabel(faction, factions)}` : "",
		own_only ? "của bạn" : "",
	].filter(Boolean);
	return `${stats.join(", ")} cho ${words.length > 0 ? `quái ${words.join(" ")}` : "mọi quái"}.`;
}

/** Plain-text rules of a card, one entry per item RulesText draws (it joins them with " · " inline): cost, taunt, Bay, Bất tử, Thu hồi, self-destruct, one per effect, then a field spell's `text`. */
export function rulesLines(card: Card, keywords: Keyword[] | undefined, factions?: Faction[], tags?: Tag[]): string[] {
	const lines: string[] = [];
	const parts = costParts(card, factions);
	if (parts.length > 0) {
		lines.push(
			parts
				.map((part) => {
					const label = keywordLabel(part.id, keywords);
					return `${label} ${costSuffix(part, label)}`;
				})
				.join(" · "),
		);
	}
	lines.push(...flagLines(card, keywords, factions, tags).map((flag) => flag.text));
	if (card.self_destruct && card.self_destruct.length > 0) {
		const conditions = card.self_destruct.map((id) => conditionLabel(id, keywords)).join(", ");
		lines.push(`${keywordLabel("self_destruct", keywords)}: ${conditions}`);
	}
	const limit = equipLimitLine(card, factions);
	if (limit) lines.push(limit);
	const grant = equipGrantLine(card);
	if (grant) lines.push(grant);
	const bonus = envBonusLine(card, factions);
	if (bonus) lines.push(bonus);
	for (const effect of card.effects ?? []) {
		const body = effect.text.trim();
		if (body) lines.push(effectLine(effect.trigger, body, keywords));
	}
	const text = card.text?.trim();
	if (text && !hasEffectBody(card)) lines.push(text);
	return lines;
}

/** Whether a card has anything to print: a taunt, Bay, Bất tử, Thu hồi, a cost, a self-destruct condition, an effect body or a field spell's text. */
export function hasRules(card: Card): boolean {
	return (
		!!card.taunt ||
		!!card.flying ||
		!!card.undying ||
		!!card.recall ||
		!!card.no_special_summon ||
		!!card.special_only ||
		!!card.summon_opp ||
		!!card.tag_limit ||
		!!card.summon_free ||
		!!card.follow_summon ||
		!!card.summon_by_tag ||
		!!card.one_per_field ||
		!!card.attack_needs ||
		!!card.deflect ||
		!!card.hatch ||
		costParts(card).length > 0 ||
		!!card.self_destruct?.length ||
		hasEffectBody(card) ||
		!!card.text?.trim()
	);
}
