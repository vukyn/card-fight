import { Fragment } from "react";
import { chakra } from "@chakra-ui/react";
import type { Card, Keyword } from "@/types";
import { conditionLabel, costParts, keywordLabel } from "@/utils";
import { EffectText } from "./EffectText";
import { KeywordChip } from "./KeywordChip";

export interface RulesTextProps {
	card: Card;
	keywords?: Keyword[];
}

/**
 * A card's rules, up to four lines in order: taunt, summon cost, self-destruct conditions, effect.
 * Each keyword is a chip with its tooltip; without the keyword catalogue the same labels are plain
 * text, and the effect body is always drawn.
 */
export function RulesText({ card, keywords }: RulesTextProps) {
	const find = (id: string) => keywords?.find((keyword) => keyword.id === id);
	const parts = costParts(card);
	const body = card.text?.trim();
	const taunt = find("taunt");

	return (
		<chakra.span display="block" data-rules>
			{card.taunt && (
				<chakra.span display="block" data-rules-line="taunt">
					{taunt ? <KeywordChip keyword={taunt}>{keywordLabel("taunt", keywords)}</KeywordChip> : keywordLabel("taunt", keywords)}
				</chakra.span>
			)}
			{parts.length > 0 && (
				<chakra.span display="block" data-rules-line="cost">
					{parts.map((part, index) => {
						const keyword = find(part.id);
						const label = `${keywordLabel(part.id, keywords)} (${part.amount})`;
						return (
							<Fragment key={part.id}>
								{index > 0 && " · "}
								{keyword ? <KeywordChip keyword={keyword}>{label}</KeywordChip> : label}
							</Fragment>
						);
					})}
				</chakra.span>
			)}
			{!!card.self_destruct?.length && (
				<chakra.span display="block" data-rules-line="self_destruct">
					{find("self_destruct") ? (
						<KeywordChip keyword={find("self_destruct")!}>{keywordLabel("self_destruct", keywords)}:</KeywordChip>
					) : (
						`${keywordLabel("self_destruct", keywords)}:`
					)}{" "}
					{card.self_destruct.map((id) => conditionLabel(id, keywords)).join(", ")}
				</chakra.span>
			)}
			{body && (
				<chakra.span display="block" data-rules-line="effect">
					<EffectText trigger={card.trigger} text={body} keywords={keywords} />
				</chakra.span>
			)}
		</chakra.span>
	);
}
