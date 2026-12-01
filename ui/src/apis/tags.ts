import { ENDPOINTS } from "@/consts";
import type { Tag } from "@/types";
import { getJson } from "./http";

/** The card tags (Nhóm) in display order: id and both labels. */
export function getTags(): Promise<Tag[]> {
	return getJson<Tag[]>(ENDPOINTS.tags);
}
