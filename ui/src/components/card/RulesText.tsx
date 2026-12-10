import { Fragment, type ReactNode } from "react";
import { chakra } from "@chakra-ui/react";
import type { Card, Faction, Keyword, Tag } from "@/types";
import { useSettings } from "@/hooks";
import { conditionLabel, costParts, costSuffix, envBonusLine, equipGrantLine, equipLimitLine, flagLines, hasEffectBody, keywordLabel } from "@/utils";
import { EffectText } from "./EffectText";
import { KeywordChip } from "./KeywordChip";
import { KeywordToneContext, type KeywordTone } from "./keywordTone";

export interface RulesTextProps {
	card: Card;
	keywords?: Keyword[];
	/** Faction catalogue the faction names in the cost are looked up in; without it the faction id shows. */
	factions?: Faction[];
	/** Tag catalogue (`/api/tags`) the Nhóm in a summon restriction is looked up in; without it the line has no label. */
	tags?: Tag[];
	/** The surface the text sits on; `light` for parchment-like faces, `dark` (default) for panels and full art. */
	tone?: KeywordTone;
}

/** The longest flag line kept whole in its no-wrap chip ("Sau khi tấn công: Thu hồi"); a longer one must wrap. */
const FLAG_CHIP_MAX = 28;

/** A flag line: whole in the chip when short; when long, only its keyword label is the chip and the rest wraps around it. */
function flagItem(text: string, keyword: Keyword): ReactNode {
	if (text.length <= FLAG_CHIP_MAX) return <KeywordChip keyword={keyword}>{text}</KeywordChip>;
	const at = text.indexOf(keyword.label);
	if (at < 0) return <KeywordChip keyword={keyword} wrap>{text}</KeywordChip>;
	return (
		<>
			{text.slice(0, at)}
			<KeywordChip keyword={keyword}>{keyword.label}</KeywordChip>
			{text.slice(at + keyword.label.length)}
		</>
	);
}

/**
 * A card's rules as one flowing paragraph, items separated by " · " in order: summon cost, taunt, Bay, Bất tử, Thu hồi,
 * self-destruct conditions, one item per effect, then a field spell's `text` (plain: an equip or environment has no effects). Each keyword is coloured bold text with its tooltip; without the
 * keyword catalogue the same labels are plain text, and the effect body is always drawn.
 */
export function RulesText({ card, keywords, factions, tags, tone = "dark" }: RulesTextProps) {
	// The rules are card text, so their connectives follow the text language.
	const lang = useSettings().settings.cardTextLang;
	const find = (id: string) => keywords?.find((keyword) => keyword.id === id);
	const parts = costParts(card, factions, lang);
	const selfDestruct = find("self_destruct");
	const items: ReactNode[] = [];

	for (const part of parts) {
		const keyword = find(part.id);
		// A long condition (Hiện diện, a named or weighted Hiến tế) stays outside the no-wrap chip so it can wrap.
		if (part.id === "presence" || (part.id === "sacrifice" && (part.all || part.weight))) {
			const label = keywordLabel(part.id, keywords, lang);
			items.push(
				<>
					{keyword ? <KeywordChip keyword={keyword}>{label}</KeywordChip> : label} {costSuffix(part, lang)}
				</>,
			);
			continue;
		}
		const label = `${keywordLabel(part.id, keywords, lang)} ${costSuffix(part, lang)}`;
		items.push(keyword ? <KeywordChip keyword={keyword}>{label}</KeywordChip> : label);
	}
	for (const flag of flagLines(card, keywords, factions, tags, lang)) {
		const keyword = find(flag.id);
		items.push(keyword ? flagItem(flag.text, keyword) : flag.text);
	}
	if (card.self_destruct?.length) {
		const label = `${keywordLabel("self_destruct", keywords, lang)}:`;
		items.push(
			<>
				{selfDestruct ? <KeywordChip keyword={selfDestruct}>{label}</KeywordChip> : label}{" "}
				{card.self_destruct.map((id) => conditionLabel(id, keywords, lang)).join(", ")}
			</>,
		);
	}
	// An equip whose rules are an effect still prints its faction limit (EFX-048).
	const limit = equipLimitLine(card, factions, lang);
	if (limit) items.push(limit);
	// ...and what it grants (CRD-022): the stats and protections its hidden `text` names.
	const grant = equipGrantLine(card, lang, keywords);
	if (grant) items.push(grant);
	// Likewise an environment with an effect still prints its ATK bonus (CRD-016).
	const bonus = envBonusLine(card, factions, lang);
	if (bonus) items.push(bonus);
	for (const effect of card.effects ?? []) {
		const body = effect.text.trim();
		if (body) items.push(<EffectText trigger={effect.trigger} text={body} keywords={keywords} />);
	}
	// An environment with an effect carries its sentence in both `text` (the loader requires it) and the effect: show it once.
	const text = card.text?.trim();
	if (text && !hasEffectBody(card)) items.push(text);

	return (
		<KeywordToneContext.Provider value={tone}>
			<chakra.span display="block" data-rules>
				{items.map((item, index) => (
					<Fragment key={index}>
						{index > 0 && " · "}
						{item}
					</Fragment>
				))}
			</chakra.span>
		</KeywordToneContext.Provider>
	);
}
