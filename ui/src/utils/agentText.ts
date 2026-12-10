import type { TFunction } from "i18next";
import { i18n } from "@/i18n";

/** Mirror of `match.HiddenMark`: the server's mask for a hidden card inside agent text. The wire stays Vietnamese. */
export const HIDDEN_MARK = "[lá ẩn]";

/** Mirror of `match.OpeningSealText`: the agent panel item shown while Claude's opening choice is sealed. */
export const OPENING_SEAL_TEXT = "[Claude đang chọn ở bước mở màn]";

/**
 * Agent text as the panel, the log's reason line and the bubble show it. The server's two marks read in the
 * interface language; everything else is the agent's own text, untouched. Render only: never applied to state,
 * the wire or the chat. In vi the translated marks equal the wire text, so it is the identity.
 */
export function agentText(text: string, t: TFunction = i18n.t.bind(i18n)): string {
	if (text === OPENING_SEAL_TEXT) return t("duel.agent.openingSeal");
	return text.replaceAll(HIDDEN_MARK, t("duel.agent.hiddenCard"));
}
