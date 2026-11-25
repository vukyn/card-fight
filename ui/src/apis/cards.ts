import { ENDPOINTS } from "@/consts";
import type { CardInfo } from "@/types";
import { getJson, getText } from "./http";

/** Card catalogue keyed by card id. */
export async function getCards(): Promise<Record<string, CardInfo>> {
	const cards = await getJson<CardInfo[]>(ENDPOINTS.cards);
	return Object.fromEntries(cards.map((card) => [card.id, card]));
}

/** The card's Lua script as plain text; throws when the card has none. */
export function fetchCardScript(id: string): Promise<string> {
	return getText(`${ENDPOINTS.cards}/${encodeURIComponent(id)}/script`);
}

/** The card's art prompt record as plain text; throws when there is none. */
export function fetchCardArt(id: string): Promise<string> {
	return getText(`${ENDPOINTS.cards}/${encodeURIComponent(id)}/art`);
}
