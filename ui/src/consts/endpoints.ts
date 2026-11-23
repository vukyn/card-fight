export const ENDPOINTS = {
	decks: "/api/decks",
	packs: "/api/packs",
	cards: "/api/cards",
	keywords: "/api/keywords",
	matches: "/api/matches",
	matchSocket: (id: string) => `/ws/matches/${encodeURIComponent(id)}`,
} as const;
