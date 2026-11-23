import { ENDPOINTS } from "@/consts";
import type { Keyword } from "@/types";
import { getJson } from "./http";

/** Live effect keywords (chip label, colour token and tooltip text). */
export function getKeywords(): Promise<Keyword[]> {
	return getJson<Keyword[]>(ENDPOINTS.keywords);
}
