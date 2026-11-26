import hljs from "highlight.js/lib/core";
import lua from "highlight.js/lib/languages/lua";

hljs.registerLanguage("lua", lua);

/** Languages the source viewer colours; any other fence stays plain text. */
export const HIGHLIGHT_LANGUAGES = ["lua"] as const;

/**
 * Highlighted HTML for `code` in `language`, or null when the language is not registered.
 * highlight.js escapes the input, so the result holds only its own `<span class="hljs-…">` markup.
 */
export function highlightCode(code: string, language: string | undefined): string | null {
	if (!language || !hljs.getLanguage(language)) return null;
	return hljs.highlight(code, { language, ignoreIllegals: true }).value;
}
