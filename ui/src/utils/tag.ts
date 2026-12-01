import type { Tag } from "@/types";

/** A tag's display label from the catalogue; the id itself when the catalogue is missing or lacks it. */
export function tagLabel(id: string, tags: Tag[] | undefined): string {
	return tags?.find((tag) => tag.id === id)?.label ?? id;
}
