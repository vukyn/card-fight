export const ENDPOINTS = {
	decks: "/api/decks",
	packs: "/api/packs",
	cards: "/api/cards",
	collection: "/api/collection",
	keywords: "/api/keywords",
	auth: "/api/auth",
	matches: "/api/matches",
	matchSocket: (id: string) => `/ws/matches/${encodeURIComponent(id)}`,
} as const;
