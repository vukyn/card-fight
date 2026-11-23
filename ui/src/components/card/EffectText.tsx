import { chakra } from "@chakra-ui/react";
import type { Keyword } from "@/types";
import { KeywordChip } from "./KeywordChip";

export interface EffectTextProps {
	trigger?: string;
	text: string;
	keywords?: Keyword[];
}

/**
 * A card's effect: a coloured keyword chip (hover shows what the keyword means), then the body.
 * Without a matching keyword only the body is drawn.
 */
export function EffectText({ trigger, text, keywords }: EffectTextProps) {
	const keyword = trigger ? keywords?.find((candidate) => candidate.id === trigger) : undefined;

	return (
		<chakra.span data-effect>
			{keyword && (
				<>
					<KeywordChip keyword={keyword} />{" "}
				</>
			)}
			<chakra.span>{text}</chakra.span>
		</chakra.span>
	);
}
