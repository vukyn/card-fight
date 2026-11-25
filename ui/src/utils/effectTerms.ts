import type { Keyword } from "@/types";

/** One run of an effect body: plain text, or a keyword term found in it. */
export type EffectTermPart = { text: string; keyword?: Keyword };

/**
 * Splits an effect body into plain runs and the in-text keyword terms it names (keywords with
 * `in_text`), matching each label exactly (case-sensitive); at one position the longest label wins.
 */
export function effectTerms(text: string, keywords: Keyword[] | undefined): EffectTermPart[] {
	const terms = (keywords ?? []).filter((keyword) => keyword.in_text && keyword.label.length > 0);
	const parts: EffectTermPart[] = [];
	let plain = "";
	let index = 0;
	while (index < text.length) {
		let match: Keyword | undefined;
		for (const term of terms) {
			if (text.startsWith(term.label, index) && (!match || term.label.length > match.label.length)) match = term;
		}
		if (match) {
			if (plain) parts.push({ text: plain });
			plain = "";
			parts.push({ text: match.label, keyword: match });
			index += match.label.length;
		} else {
			plain += text[index];
			index += 1;
		}
	}
	if (plain) parts.push({ text: plain });
	return parts;
}
