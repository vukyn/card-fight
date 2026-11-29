export const ENDPOINTS = {
	decks: "/api/decks",
	myDecks: "/api/my-decks",
	myDeck: (id: number) => `/api/my-decks/${id}`,
	packs: "/api/packs",
	cards: "/api/cards",
	collection: "/api/collection",
	keywords: "/api/keywords",
	factions: "/api/factions",
	counters: "/api/counters",
	auth: "/api/auth",
	matches: "/api/matches",
	matchSocket: (id: string) => `/ws/matches/${encodeURIComponent(id)}`,
} as const;
