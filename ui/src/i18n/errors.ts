import { ApiError } from "@/apis/http";
import { i18n } from "./index";

/** A deck rule the UI checks live: the same `code` and `params` the server's 400 would carry. */
export type DeckProblem = { code: string; params: Record<string, string | number> };

const isProblem = (error: unknown): error is DeckProblem =>
	typeof error === "object" && error !== null && !(error instanceof Error) && typeof (error as DeckProblem).code === "string";

/** Codes whose server text carries a dynamic detail: Vietnamese keeps that text, other languages the generic one. */
const DYNAMIC_CODES = new Set(["pack_open_failed", "match_start_failed", "agent_start_failed"]);

/**
 * The text of a failure in the interface language. A known `code` (an `ApiError` or a `DeckProblem`) is
 * translated with its params, a card id resolving through `nameOf` and a printing style to its label;
 * an unknown code keeps the server's `error` text (a `DeckProblem` has none: a generic text); any other
 * value reads as its message.
 */
export function errorText(error: unknown, nameOf?: (cardId: string) => string): string {
	const code = error instanceof ApiError || isProblem(error) ? error.code : undefined;
	if (code) {
		if (error instanceof ApiError && DYNAMIC_CODES.has(code) && i18n.language === "vi") return error.message;
		if (i18n.exists(`errors.${code}`)) {
			// `count` would select a plural form in i18next; the texts name it `size`.
			const { count, ...rest } = { ...(error as { params?: Record<string, string | number> }).params };
			const params: Record<string, string | number> = count === undefined ? rest : { ...rest, size: count };
			if (typeof params.card === "string") params.card = nameOf?.(params.card) ?? params.card;
			if (typeof params.printing === "string") params.printing = i18n.t(`cards.printing.${params.printing}` as never, { defaultValue: params.printing });
			return i18n.t(`errors.${code}` as never, params);
		}
		if (isProblem(error)) return i18n.t("errors.unknown");
	}
	if (error instanceof Error) return error.message;
	return String(error);
}
