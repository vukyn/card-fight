import type { PackInfo, PackPull } from "@/types";
import { ENDPOINTS } from "@/consts";
import { errorMessage, getJson, requestJson } from "./http";

export const getPacks = (): Promise<PackInfo[]> => getJson<PackInfo[]>(ENDPOINTS.packs);

/** Opens a pack on the server; the cards come back in reveal order. Throws Error(message) on non-2xx. */
export async function openPack(id: string): Promise<PackPull[]> {
	const response = await requestJson<{ cards: PackPull[] }>(`${ENDPOINTS.packs}/${encodeURIComponent(id)}/open`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: "{}",
	});
	if (!response.ok) throw new Error(errorMessage(response));
	return response.data.cards;
}
