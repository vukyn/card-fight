import type { TFunction } from "i18next";
import type { Action, Card, Keyword } from "@/types";
import { i18n } from "@/i18n";
import type { Lang } from "./settingsStorage";
import { keywordLabel } from "./rulesLines";

const globalT = (): TFunction => i18n.t.bind(i18n);

/**
 * The menu label for one legal action, read from its structured fields (never from `id`), in the
 * interface language. A summon also shows its cost: the sacrifice count from the action, the HP
 * from `card` (the hand card; display only, `legal` still decides what can be played). The cost
 * words are served keyword labels (`keywords`), so they follow the card text language.
 */
export function actionLabel(a: Action, card?: Card, keywords?: Keyword[], t: TFunction = globalT(), textLang: Lang = "vi"): string {
	switch (a.type) {
		case "summon":
			return `${t("duel.action.summon")} (${stanceWord(a, t)})${costSuffix(a, card, keywords, textLang)}`;
		case "summon_free":
			return `${freeSummon(keywords, t, textLang)} (${stanceWord(a, t)})`;
		case "summon_opp":
			return `${t("duel.action.summonOpp")} (${stanceWord(a, t)})${oppCostSuffix(a, keywords, t, textLang)}`;
		case "change_stance":
			return t("duel.action.changeStance");
		case "attack":
			return a.direct ? t("duel.action.directAttack") : t("duel.action.attack");
		case "to_battle":
			return t("duel.action.toBattle");
		case "end_battle":
			return t("duel.action.endBattle");
		case "end_turn":
			return t("duel.action.endTurn");
		case "discard":
			return t("duel.action.discard");
		case "activate":
			return t("duel.action.activate");
		case "cast":
			return t("duel.action.cast");
		case "set":
			return t("duel.action.set");
		case "choose":
			// Answered in the decision dialog, never from a card's menu.
			return t("duel.action.choose");
		case "order":
			// The setup choice carries no structured field; its two ids are fixed by the engine.
			return a.id === "order:second" ? t("duel.action.goSecond") : t("duel.action.goFirst");
		case "opening":
			// Answered in the opening dialog, never from a card's menu.
			return a.id === "redraw" ? t("duel.action.redraw") : t("duel.action.keep");
	}
}

/**
 * The label of a summon in a hand card's menu, which stands for every summon of the card: the stance
 * comes last (WEB-023), so it shows only the cost.
 */
export function summonEntryLabel(a: Action, card?: Card, keywords?: Keyword[], t: TFunction = globalT(), textLang: Lang = "vi"): string {
	if (a.type === "summon_opp") return `${t("duel.action.summonOpp")}${oppCostSuffix(a, keywords, t, textLang)}`;
	if (a.type === "summon_free") return freeSummon(keywords, t, textLang);
	return `${t("duel.action.summon")}${costSuffix(a, card, keywords, textLang)}`;
}

/** The label of one entry of a summon's stance pick (WEB-023). */
export function stancePickLabel(a: Action, t: TFunction = globalT()): string {
	return a.stance === "defense" ? t("duel.action.defense") : t("duel.action.attack");
}

function stanceWord(a: Action, t: TFunction): string {
	return t(a.stance === "defense" ? "spoken.stanceDefense" : "spoken.stanceAttack");
}

/** EFX-076: a free Special Summon to your own field while the opponent holds the card's tag. */
function freeSummon(keywords: Keyword[] | undefined, t: TFunction, textLang: Lang): string {
	return t("duel.action.summonFree", { specialSummon: keywordLabel("special_summon", keywords, textLang) });
}

/** RUL-031: a summon onto the opponent's field, paid with their monsters. */
function oppCostSuffix(a: Action, keywords: Keyword[] | undefined, t: TFunction, textLang: Lang): string {
	return ` ${t("duel.action.oppCost", { sacrifice: keywordLabel("sacrifice", keywords, textLang), amount: a.sacrifice?.length ?? 0 })}`;
}

function costSuffix(a: Action, card: Card | undefined, keywords: Keyword[] | undefined, textLang: Lang): string {
	const parts: string[] = [];
	// The card's printed cost wins: a weighted unit (RUL-014) may pay it with fewer slots.
	if (a.sacrifice && a.sacrifice.length > 0) parts.push(`${keywordLabel("sacrifice", keywords, textLang)} ${card?.cost?.sacrifice ?? a.sacrifice.length}`);
	if (card?.cost?.hp) parts.push(`${keywordLabel("blood", keywords, textLang)} ${card.cost.hp}`);
	return parts.length > 0 ? ` (${parts.join(" · ")})` : "";
}
