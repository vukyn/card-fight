import { ENDPOINTS } from "@/consts";
import type { CounterKindInfo } from "@/types";
import { getJson } from "./http";

/** The counter kinds in catalogue order: id, Vietnamese label and English label. */
export function getCounters(): Promise<CounterKindInfo[]> {
	return getJson<CounterKindInfo[]>(ENDPOINTS.counters);
}
