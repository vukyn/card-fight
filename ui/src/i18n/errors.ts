import { ApiError } from "@/apis/http";
import { i18n } from "./index";

/** A deck rule the UI checks live: the same `code` and `params` the server's 400 would carry. */
export type DeckProblem = { code: string; params: Record<string, string | number> };

const isProblem = (error: unknown): error is DeckProblem =>
	typeof error === "object" && error !== null && !(error instanceof Error) && typeof (error as DeckProblem).code === "string";

/**
 * The text of a failure in the interface language. A known `code` (an `ApiError` or a `DeckProblem`) is
 * translated with its params, a card id resolving through `nameOf` and a printing style to its label;
 * an unknown code keeps the server's `error` text; any other value reads as its message.
 */
export function errorText(error: unknown, nameOf?: (cardId: string) => string): string {
	const code = error instanceof ApiError || isProblem(error) ? error.code : undefined;
	if (code && i18n.exists(`errors.${code}`)) {
		const params = { ...(error as { params?: Record<string, string | number> }).params };
		if (typeof params.card === "string") params.card = nameOf?.(params.card) ?? params.card;
		if (typeof params.printing === "string") params.printing = i18n.t(`cards.printing.${params.printing}` as never, { defaultValue: params.printing });
		return i18n.t(`errors.${code}` as never, params);
	}
	if (error instanceof Error) return error.message;
	return String(error);
}
