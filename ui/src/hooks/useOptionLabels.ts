import { useState } from "react";
import type { Decision } from "@/types";
import { mergeOptionLabels, type Lang, type OptionLabels } from "@/utils";

/**
 * Remembers the option labels of every decision the view has shown, so the log can name the
 * answer after the decision closed. A reload starts empty: older answers then show their raw id.
 */
export function useOptionLabels(decision: Decision | undefined, lang: Lang = "vi"): OptionLabels {
	const [labels, setLabels] = useState<OptionLabels>({});
	const merged = mergeOptionLabels(labels, decision, lang);
	// Adjusting state while rendering: React re-renders at once, before anything is painted.
	if (merged !== labels) setLabels(merged);
	return merged;
}
