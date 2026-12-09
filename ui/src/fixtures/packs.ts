import type { PackInfo } from "@/types";

/** A pack shaped like GET /api/packs; the odds are deliberately not round so a story proves they come from data. */
export const PACK_BASE: PackInfo = {
	id: "base",
	name: "Gói Khởi Đầu",
	name_en: "Starter Pack",
	series: { code: "BAS", name: "Bộ cơ bản" },
	size: 5,
	price: 0,
	slots: [
		{ count: 4, rarity: { common: 61, rare: 29, epic: 8, legendary: 2 } },
		{ count: 1, rarity: { rare: 70, epic: 25, legendary: 5 } },
	],
	printing: { normal: 54, foil: 34, fullart: 11, manga: 1 },
	cards: {
		common: [
			{ id: "bas-001", printings: ["normal"] },
			{ id: "bas-002", printings: ["normal", "foil"] },
		],
		rare: [{ id: "bas-010", printings: ["normal", "fullart", "foil"] }],
		epic: [{ id: "bas-020", printings: ["normal", "manga"] }],
		legendary: [{ id: "bas-030", printings: ["normal", "foil"] }],
	},
};

export const PACK_SECOND: PackInfo = {
	id: "ember",
	name: "Gói Tàn Lửa",
	series: { code: "EMB", name: "Tàn lửa" },
	size: 3,
	price: 0,
	image: "/cards/img/ember-pack.png",
	slots: [{ count: 3, rarity: { common: 80, rare: 20 } }],
	printing: { normal: 90, colorless: 10 },
	cards: { common: [{ id: "emb-001", printings: ["normal"] }], rare: [{ id: "emb-002", printings: ["normal", "colorless"] }] },
};
