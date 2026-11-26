import { ENDPOINTS } from "@/consts";
import type { Faction } from "@/types";
import { getJson } from "./http";

/** The factions (Phe) in display order: id, label and colour token. */
export function getFactions(): Promise<Faction[]> {
	return getJson<Faction[]>(ENDPOINTS.factions);
}
