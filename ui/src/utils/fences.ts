export interface FencePart {
	kind: "text" | "code";
	body: string;
}

const FENCE = /^\s*```/;

/** Trim blank lines off both ends, keeping inner indentation. */
const trimBlank = (lines: string[]): string => lines.join("\n").replace(/^\s*\n/, "").replace(/\s+$/, "");

/**
 * Split text into prose and fenced code blocks. The language tag after an opening fence is dropped.
 * A fence that never closes is not code: it and everything after it stay text.
 */
export function splitFences(text: string): FencePart[] {
	const lines = text.split("\n");
	const parts: FencePart[] = [];
	let prose: string[] = [];
	const flush = () => {
		const body = trimBlank(prose);
		if (body !== "") parts.push({ kind: "text", body });
		prose = [];
	};
	let index = 0;
	while (index < lines.length) {
		if (!FENCE.test(lines[index])) {
			prose.push(lines[index++]);
			continue;
		}
		let close = index + 1;
		while (close < lines.length && !/^\s*```\s*$/.test(lines[close])) close++;
		if (close >= lines.length) {
			// Unclosed: the rest is prose.
			prose.push(...lines.slice(index));
			break;
		}
		flush();
		parts.push({ kind: "code", body: lines.slice(index + 1, close).join("\n") });
		index = close + 1;
	}
	flush();
	return parts;
}
