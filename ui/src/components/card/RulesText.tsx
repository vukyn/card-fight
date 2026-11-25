import { Fragment, type ReactNode } from "react";
import { chakra } from "@chakra-ui/react";
import type { Card, Keyword } from "@/types";
import { conditionLabel, costParts, costSuffix, flagLines, keywordLabel } from "@/utils";
import { EffectText } from "./EffectText";
import { KeywordChip } from "./KeywordChip";
import { KeywordToneContext, type KeywordTone } from "./keywordTone";

export interface RulesTextProps {
	card: Card;
	keywords?: Keyword[];
	/** The surface the text sits on; `light` for parchment-like faces, `dark` (default) for panels and full art. */
	tone?: KeywordTone;
}

/**
 * A card's rules as one flowing paragraph, items separated by " · " in order: taunt, Bất tử, Thu hồi, summon cost,
 * self-destruct conditions, then one item per effect. Each keyword is coloured bold text with its tooltip; without the
 * keyword catalogue the same labels are plain text, and the effect body is always drawn.
 */
export function RulesText({ card, keywords, tone = "dark" }: RulesTextProps) {
	const find = (id: string) => keywords?.find((keyword) => keyword.id === id);
	const parts = costParts(card);
	const selfDestruct = find("self_destruct");
	const items: ReactNode[] = [];

	for (const flag of flagLines(card, keywords)) {
		const keyword = find(flag.id);
		items.push(keyword ? <KeywordChip keyword={keyword}>{flag.text}</KeywordChip> : flag.text);
	}
	for (const part of parts) {
		const keyword = find(part.id);
		if (part.id === "presence") {
			const label = keywordLabel(part.id, keywords);
			items.push(
				<>
					{keyword ? <KeywordChip keyword={keyword}>{label}</KeywordChip> : label} {costSuffix(part)}
				</>,
			);
			continue;
		}
		const label = `${keywordLabel(part.id, keywords)} ${costSuffix(part)}`;
		items.push(keyword ? <KeywordChip keyword={keyword}>{label}</KeywordChip> : label);
	}
	if (card.self_destruct?.length) {
		const label = `${keywordLabel("self_destruct", keywords)}:`;
		items.push(
			<>
				{selfDestruct ? <KeywordChip keyword={selfDestruct}>{label}</KeywordChip> : label}{" "}
				{card.self_destruct.map((id) => conditionLabel(id, keywords)).join(", ")}
			</>,
		);
	}
	for (const effect of card.effects ?? []) {
		const body = effect.text.trim();
		if (body) items.push(<EffectText trigger={effect.trigger} text={body} keywords={keywords} />);
	}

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
