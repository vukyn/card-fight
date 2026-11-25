import type { DeckOption } from "@/components/duel";
import { ENDPOINTS } from "@/consts";
import type { MyDeck, MyDeckSummary, SaveDeckRequest } from "@/types";
import { errorMessage, getJson, requestJson } from "./http";

/** Shipped decks, then the account's own (`my:<id>`, `mine: true`). */
export const getDecks = (): Promise<DeckOption[]> => getJson<DeckOption[]>(ENDPOINTS.decks);

/** The account's decks (`[]` when none). */
export const getMyDecks = (): Promise<MyDeckSummary[]> => getJson<MyDeckSummary[]>(ENDPOINTS.myDecks);

/** One account deck with its lines. */
export const getMyDeck = (id: number): Promise<MyDeck> => getJson<MyDeck>(ENDPOINTS.myDeck(id));

/** Sends JSON (the server's content-type guard needs it on every write); throws the server's message on failure. */
async function send<T>(url: string, method: string, body: unknown): Promise<T> {
	const response = await requestJson<T>(url, { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
	if (!response.ok) throw new Error(errorMessage(response));
	return response.data;
}

/** Saves a new deck; a broken rule, a name taken (409) or a card not owned rejects with the server's message. */
export const createMyDeck = (deck: SaveDeckRequest): Promise<{ id: number }> => send<{ id: number }>(ENDPOINTS.myDecks, "POST", deck);

/** Replaces a deck's name and lines; refusals as `createMyDeck`. */
export const updateMyDeck = (id: number, deck: SaveDeckRequest): Promise<{ id: number }> => send<{ id: number }>(ENDPOINTS.myDeck(id), "PUT", deck);

/** Deletes a deck (204). The body is `{}` only because the server's JSON content-type guard covers DELETE too. */
export async function deleteMyDeck(id: number): Promise<void> {
	await send<unknown>(ENDPOINTS.myDeck(id), "DELETE", {});
}
