import { ENDPOINTS } from "@/consts";
import type { CardInfo } from "@/types";
import { getJson } from "./http";

/** Card catalogue keyed by card id. */
export async function getCards(): Promise<Record<string, CardInfo>> {
	const cards = await getJson<CardInfo[]>(ENDPOINTS.cards);
	return Object.fromEntries(cards.map((card) => [card.id, card]));
}
