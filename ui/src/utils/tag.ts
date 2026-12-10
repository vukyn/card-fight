import type { Tag } from "@/types";
import type { Lang } from "./settingsStorage";

/**
 * A tag's display label from the catalogue in `lang`: `label_en` for English (the Vietnamese label when it has none), else
 * the Vietnamese label; the id itself when the catalogue is missing or lacks it. A catalogue already in the text language
 * (`localizeTags`) reads the same.
 */
export function tagLabel(id: string, tags: Tag[] | undefined, lang: Lang = "vi"): string {
	const tag = tags?.find((item) => item.id === id);
	if (!tag) return id;
	return lang === "en" ? (tag.label_en ?? tag.label) : tag.label;
}
