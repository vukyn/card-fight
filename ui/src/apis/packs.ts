import type { PackInfo, PackOpenResult } from "@/types";
import { ENDPOINTS } from "@/consts";
import { errorMessage, getJson, requestJson } from "./http";

export const getPacks = (): Promise<PackInfo[]> => getJson<PackInfo[]>(ENDPOINTS.packs);

/** Opens a pack on the server; the cards come back in reveal order, with the balance left. Throws Error(message) on non-2xx (402: not enough coins). */
export async function openPack(id: string): Promise<PackOpenResult> {
	const response = await requestJson<PackOpenResult>(`${ENDPOINTS.packs}/${encodeURIComponent(id)}/open`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: "{}",
	});
	if (!response.ok) throw new Error(errorMessage(response));
	return response.data;
}
