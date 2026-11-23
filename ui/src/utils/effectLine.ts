import type { Keyword } from "@/types";

/** Plain-text effect line for the log: `<Label>: <body>`, or the body alone when the trigger has no keyword. */
export function effectLine(trigger: string | undefined, text: string, keywords: Keyword[] | undefined): string {
	const keyword = trigger ? keywords?.find((candidate) => candidate.id === trigger) : undefined;
	return keyword ? `${keyword.label}: ${text}` : text;
}
