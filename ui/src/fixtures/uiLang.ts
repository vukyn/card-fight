import { updateSettings } from "@/hooks/useSettings";
import type { Lang } from "@/utils/settingsStorage";

/** A story `beforeEach` that sets the interface language and restores Vietnamese on cleanup. */
export function uiLangStory(lang: Lang): () => () => void {
	return () => {
		updateSettings({ uiLang: lang });
		return () => updateSettings({ uiLang: "vi" });
	};
}
