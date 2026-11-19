import type { DeckOption } from "@/components/duel";
import { ENDPOINTS } from "@/consts";
import { getJson } from "./http";

export const getDecks = (): Promise<DeckOption[]> => getJson<DeckOption[]>(ENDPOINTS.decks);
