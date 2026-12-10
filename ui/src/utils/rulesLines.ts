import type { Card, Faction, Keyword, Tag } from "@/types";
import { FALLBACK_CONDITION, FALLBACK_LABEL } from "@/consts";
import { i18n } from "@/i18n";
import type { Lang } from "./settingsStorage";
import { factionLabel } from "./faction";
import { effectLine } from "./effectLine";
import { tagLabel } from "./tag";

/** A keyword's served label (it follows the text language); without the catalogue only Vietnamese has built-in ones, other languages show the id. */
export function keywordLabel(id: string, keywords: Keyword[] | undefined, lang: Lang = "vi"): string {
	return keywords?.find((keyword) => keyword.id === id)?.label ?? (lang === "vi" ? (FALLBACK_LABEL[id] ?? id) : id);
}

export function conditionLabel(id: string, keywords: Keyword[] | undefined, lang: Lang = "vi"): string {
	const known = keywords?.find((keyword) => keyword.id === "self_destruct")?.conditions?.find((condition) => condition.id === id);
	return known?.label ?? (lang === "vi" ? (FALLBACK_CONDITION[id] ?? id) : id);
}

/** A card-level sacrifice weight (RUL-019): the matched monster, worded in the card text language, and what it counts. */
export type CostWeight = { text: string; weight: number };

/** One cost part: `presence` carries its already formatted condition text, the others an amount. */
export type CostPart =
	| { id: "presence"; text: string }
	| { id: "sacrifice"; amount: number; match?: string; all?: string[]; weight?: CostWeight }
	| { id: "blood"; amount: number };

type Match = { name?: string; contains?: string; faction?: string };

/** How a sacrifice filter reads after its count: `"X"` (the exact name), a name part or a faction, worded in `lang`. */
function matchText(match: Match | undefined, factions: Faction[] | undefined, lang: Lang): string | undefined {
	const t = i18n.getFixedT(lang);
	if (match?.name) return `"${match.name}"`;
	if (match?.contains) return t("rules.nameContains", { name: match.contains });
	if (match?.faction) return t("rules.factionOf", { faction: factionLabel(match.faction, factions) });
	return undefined;
}

/** The monster a sacrifice weight names, worded in `lang`: `quái "X"` / `a "X" monster`, and the name-part and faction forms. */
function weightText(match: Match, factions: Faction[] | undefined, lang: Lang): string {
	const t = i18n.getFixedT(lang);
	if (match.name) return t("rules.weightName", { name: match.name });
	if (match.contains) return t("rules.weightContains", { name: match.contains });
	return t("rules.weightFaction", { faction: factionLabel(match.faction ?? "", factions) });
}

/** The cost parts of a card, in display order: presence first, then sacrifice, then blood. */
export function costParts(card: Card, factions?: Faction[], lang: Lang = "vi"): CostPart[] {
	const parts: CostPart[] = [];
	const presence = card.cost?.presence;
	const presenceText = matchText(presence, factions, lang);
	if (presenceText) parts.push({ id: "presence", text: `(${presenceText})` });
	const all = card.cost?.sacrifice_all;
	if (all && all.length > 0) {
		parts.push({ id: "sacrifice", amount: all.length, all: all.map((req) => matchText(req, factions, lang) ?? "") });
	} else if (card.cost?.sacrifice) {
		const text = matchText(card.cost.sacrifice_match, factions, lang);
		const sw = card.cost.sacrifice_weight;
		const weight = sw && { text: weightText(sw.match, factions, lang), weight: sw.weight };
		parts.push({ id: "sacrifice", amount: card.cost.sacrifice, ...(text && { match: text }), ...(weight && { weight }) });
	}
	if (card.cost?.hp) parts.push({ id: "blood", amount: card.cost.hp });
	return parts;
}

/**
 * The text after a cost keyword: `(2)` for an amount (`(1 "Goblin")` when sacrifice names its victims), the condition for presence,
 * and `(2; quái Phe X tính 2)` for a card-level sacrifice weight (RUL-019). The connectives follow `lang`, the card text language.
 */
export function costSuffix(part: CostPart, lang: Lang = "vi"): string {
	if (part.id === "presence") return part.text;
	if (part.id === "sacrifice" && part.weight) {
		return i18n.getFixedT(lang)("rules.weight", { amount: part.amount, what: part.weight.text, weight: part.weight.weight });
	}
	if (part.id === "sacrifice" && part.all) return `(${part.all.map((text) => `1 ${text}`).join(" + ")})`;
	return part.id === "sacrifice" && part.match ? `(${part.amount} ${part.match})` : `(${part.amount})`;
}

/** The label of a tag id (Nhóm) from the /api/tags catalogue in `lang`; undefined without it, never the raw id. */
const knownTagLabel = (id: string, tags: Tag[] | undefined, lang: Lang): string | undefined =>
	tags?.some((tag) => tag.id === id) ? tagLabel(id, tags, lang) : undefined;

/** The engine-rule keywords a card carries as data, in display order: Khiêu khích, Bất tử (N), Thu hồi. */
export function flagLines(card: Card, keywords: Keyword[] | undefined, factions?: Faction[], tags?: Tag[], lang: Lang = "vi"): { id: string; text: string }[] {
	const t = i18n.getFixedT(lang);
	const out: { id: string; text: string }[] = [];
	if (card.taunt) out.push({ id: "taunt", text: keywordLabel("taunt", keywords, lang) });
	if (card.flying) out.push({ id: "flying", text: keywordLabel("flying", keywords, lang) });
	if (card.undying) out.push({ id: "undying", text: `${keywordLabel("undying", keywords, lang)} (${card.undying})` });
	if (card.recall) out.push({ id: "recall", text: t("rules.afterAttack", { recall: keywordLabel("recall", keywords, lang) }) });
	// RUL-016: no keyword of its own; the Triệu hồi thường term explains it.
	// RUL-021: a summon-to-opponent card names where it lands and who controls it.
	if (card.summon_to === "opponent") {
		out.push({ id: "normal_summon", text: t("rules.summonOnlyOpponent", { summon: keywordLabel("normal_summon", keywords, lang) }) });
	} else if (card.no_special_summon && card.special_by_tag) {
		// EFX-093: one tag's cards may still Special Summon it.
		const label = tagLabel(card.special_by_tag, tags, lang);
		out.push({ id: "normal_summon", text: t("rules.summonOnlyOrTag", { summon: keywordLabel("normal_summon", keywords, lang), special: keywordLabel("special_summon", keywords, lang), tag: label }) });
	} else if (card.no_special_summon) {
		out.push({ id: "normal_summon", text: t("rules.summonOnly", { summon: keywordLabel("normal_summon", keywords, lang) }) });
	}
	// RUL-031: a Special-Summon-only card, and the summon onto the opponent's field by sacrificing theirs.
	if (card.special_only) out.push({ id: "special_summon", text: t("rules.specialOnly", { special: keywordLabel("special_summon", keywords, lang) }) });
	// EFX-076: the Cự Thú group.
	const tagName = (id: string) => tagLabel(id, tags, lang);
	if (card.tag_limit) out.push({ id: "special_summon", text: t("rules.tagLimit", { tag: tagName(card.tag_limit) }) });
	if (card.summon_free) {
		out.push({
			id: "special_summon",
			text: t("rules.summonFree", { tag: tagName(card.summon_free.opp_tag), special: keywordLabel("special_summon", keywords, lang) }),
		});
	}
	// CRD-040: Xuống theo quân.
	if (card.follow_summon) {
		out.push({
			id: "follow_summon",
			text: t("rules.followSummon", { follow: keywordLabel("follow_summon", keywords, lang), faction: factionLabel(card.follow_summon.faction, factions), name: card.name, special: keywordLabel("special_summon", keywords, lang) }),
		});
	}
	if (card.summon_opp) {
		out.push({
			id: "special_summon",
			text: t("rules.summonOpp", { special: keywordLabel("special_summon", keywords, lang), amount: card.summon_opp.sacrifice }),
		});
	}
	// EFX-072: no keyword of its own.
	const needs = card.attack_needs;
	if (needs?.name) out.push({ id: "attack_needs", text: t("rules.attackNeedsName", { name: needs.name }) });
	else if (needs?.contains) out.push({ id: "attack_needs", text: t("rules.attackNeedsContains", { name: needs.contains }) });
	else if (needs?.faction) out.push({ id: "attack_needs", text: t("rules.attackNeedsFaction", { faction: factionLabel(needs.faction, factions) }) });
	// EFX-067 / EFX-057: engine rules in the card data, no keyword of their own.
	if (card.deflect) out.push({ id: "deflect", text: t("rules.deflect") });
	if (card.hatch) out.push({ id: "hatch", text: t("rules.hatch", { count: card.hatch.at, amount: card.hatch.count, name: card.hatch.into.name }) });
	// EFX-061: a monster that enters only through a tagged card's effect, and one copy per field.
	if (card.summon_by_tag) {
		const label = knownTagLabel(card.summon_by_tag, tags, lang);
		out.push({ id: "summon_by_tag", text: label ? t("rules.summonByTag", { tag: label }) : t("rules.summonByTagAny") });
	}
	if (card.one_per_field) out.push({ id: "one_per_field", text: t("rules.onePerField") });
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
export function equipLimitLine(card: Card, factions: Faction[] | undefined, lang: Lang = "vi"): string | undefined {
	if (card.spell !== "equip" || !card.equip?.faction || !hasEffectBody(card)) return undefined;
	const t = i18n.getFixedT(lang);
	return t("rules.equipLimit", { faction: t("rules.factionOf", { faction: factionLabel(card.equip.faction, factions) }) });
}

/**
 * What an equip whose rules are an effect grants (CRD-022): its `text` is replaced by the effect body, so the stats and
 * the protections are drawn from `equip` instead ("+2 ATK / +2 DEF; không bị phá huỷ bởi hiệu ứng"). Undefined for every
 * other card, for an equip that grants nothing (Seed of Life), and for one whose `text` is drawn.
 */
export function equipGrantLine(card: Card, lang: Lang = "vi", keywords?: Keyword[]): string | undefined {
	const t = i18n.getFixedT(lang);
	if (card.spell !== "equip" || !card.equip || !hasEffectBody(card)) return undefined;
	// The served keyword label (text language) wins; the `rules` word only stands in when no catalogue is given.
	const word = (id: string, key: "rules.undying" | "rules.taunt" | "rules.flying"): string => keywords?.find((keyword) => keyword.id === id)?.label ?? t(key);
	const { atk, def, undying, taunt, flying, immune_effect_destroy, water_immune } = card.equip;
	const stats = [atk ? `+${atk} ATK` : "", def ? `+${def} DEF` : ""].filter(Boolean).join(" / ");
	const parts = [
		stats,
		undying ? `${word("undying", "rules.undying")} (${undying})` : "",
		taunt ? word("taunt", "rules.taunt") : "",
		flying ? word("flying", "rules.flying") : "",
		immune_effect_destroy ? t("rules.immuneEffectDestroy") : "",
		water_immune ? t("rules.waterImmune") : "",
	].filter(Boolean);
	return parts.length > 0 ? t("rules.equipGrant", { parts: parts.join("; ") }) : undefined;
}

/**
 * The ATK / DEF bonus of an environment whose rules are an effect (CRD-016, EFX-066): its `text` ("+N ATK cho quái Phe X. …")
 * is replaced by the effect body, so the bonus is drawn from `environment` instead. Undefined for every other card, for an
 * environment without a bonus, and for one whose `text` is drawn (that sentence already names the bonus).
 */
export function envBonusLine(card: Card, factions: Faction[] | undefined, lang: Lang = "vi"): string | undefined {
	const t = i18n.getFixedT(lang);
	if (card.spell !== "environment" || !card.environment || !hasEffectBody(card)) return undefined;
	const { atk, def, faction, stance, own_only } = card.environment;
	const stats = [atk ? `+${atk} ATK` : "", def ? `+${def} DEF` : ""].filter(Boolean);
	if (stats.length === 0) return undefined;
	// CRD-011: a stance filter and an own-side filter narrow who gets it.
	const stanceText = stance === "defense" ? t("rules.stanceDefense") : stance === "attack" ? t("rules.stanceAttack") : "";
	const factionText = faction ? t("rules.factionOf", { faction: factionLabel(faction, factions) }) : "";
	const ownText = own_only ? t("rules.ownOnly") : "";
	const who =
		stanceText || factionText || ownText
			? t("rules.envWho", { stance: stanceText, faction: factionText, own: ownText }).replace(/\s+/g, " ").trim()
			: t("rules.envAll");
	return t("rules.envBonus", { stats: stats.join(", "), who });
}

/** Plain-text rules of a card, one entry per item RulesText draws (it joins them with " · " inline): cost, taunt, Bay, Bất tử, Thu hồi, self-destruct, one per effect, then a field spell's `text`. */
export function rulesLines(card: Card, keywords: Keyword[] | undefined, factions?: Faction[], tags?: Tag[], lang: Lang = "vi"): string[] {
	const lines: string[] = [];
	const parts = costParts(card, factions, lang);
	if (parts.length > 0) {
		lines.push(
			parts
				.map((part) => `${keywordLabel(part.id, keywords, lang)} ${costSuffix(part, lang)}`)
				.join(" · "),
		);
	}
	lines.push(...flagLines(card, keywords, factions, tags, lang).map((flag) => flag.text));
	if (card.self_destruct && card.self_destruct.length > 0) {
		const conditions = card.self_destruct.map((id) => conditionLabel(id, keywords, lang)).join(", ");
		lines.push(`${keywordLabel("self_destruct", keywords, lang)}: ${conditions}`);
	}
	const limit = equipLimitLine(card, factions, lang);
	if (limit) lines.push(limit);
	const grant = equipGrantLine(card, lang, keywords);
	if (grant) lines.push(grant);
	const bonus = envBonusLine(card, factions, lang);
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
