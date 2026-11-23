import { chakra } from "@chakra-ui/react";
import type { Keyword } from "@/types";
import { KeywordChip } from "./KeywordChip";
import { KeywordToneContext, type KeywordTone } from "./keywordTone";

export interface EffectTextProps {
	trigger?: string;
	text: string;
	keywords?: Keyword[];
	/** Surface the text sits on; inherited from the enclosing RulesText when absent (dark by default). */
	tone?: KeywordTone;
}

/**
 * A card's effect, inline: the trigger keyword as coloured text with a colon (hover shows what it
 * means), then the body. Without a matching keyword only the body is drawn.
 */
export function EffectText({ trigger, text, keywords, tone }: EffectTextProps) {
	const keyword = trigger ? keywords?.find((candidate) => candidate.id === trigger) : undefined;

	const content = (
		<chakra.span data-effect>
			{keyword && (
				<>
					<KeywordChip keyword={keyword}>{keyword.label}:</KeywordChip>{" "}
				</>
			)}
			<chakra.span>{text}</chakra.span>
		</chakra.span>
	);

	return tone ? <KeywordToneContext.Provider value={tone}>{content}</KeywordToneContext.Provider> : content;
}
