import { describe, expect, it } from "vitest";
import type { CardInfo } from "../types/game";
import {
	catalogSeries,
	clampCursor,
	DEFAULT_FILTER,
	FACTIONLESS,
	filterCatalog,
	foldText,
	missingArt,
	missingEffect,
	ownedCounts,
	sortCatalog,
} from "./catalog";

const series = { code: "BAS", name: "Base" };
const art = (style: "normal" | "manga" = "normal") => ({ style, image: `/cards/img/${style}.png` });

const goblin: CardInfo = {
	id: "goblin_scout", name: "Goblin Scout", atk: 1, def: 1, effects: [{ trigger: "graveyard", text: "Rút 1 lá" }],
	series, no: 2, rarity: "common", printings: [art()],
};
const knight: CardInfo = {
	id: "knight", name: "Hiệp sĩ", atk: 3, def: 3,
	series, no: 1, rarity: "rare", printings: [art(), { style: "manga" }],
};
const slime: CardInfo = {
	id: "slime_token", name: "Baby Slime", atk: 1, def: 1, token: true, printings: [art()],
};
const another: CardInfo = {
	id: "a_token", name: "A token", atk: 1, def: 1, token: true, effects: [{ trigger: "kill", text: "x" }], printings: [art()],
};
const other: CardInfo = {
	id: "zed", name: "Zed", atk: 1, def: 1, series: { code: "EXP", name: "Exp" }, no: 1, rarity: "epic", printings: [],
};

describe("foldText", () => {
	it("lowercases and strips marks", () => {
		expect(foldText("Đá Cổ")).toBe("da co");
	});
});

describe("missingArt / missingEffect", () => {
	it("flags a printing without image", () => {
		expect(missingArt(knight)).toBe(true);
		expect(missingArt(goblin)).toBe(false);
		expect(missingArt({ ...goblin, printings: [{ style: "normal" }] })).toBe(true);
	});
	it("a token without text is not missing an effect", () => {
		expect(missingEffect(slime)).toBe(false);
		expect(missingEffect(knight)).toBe(true);
		expect(missingEffect(goblin)).toBe(false);
	});
	it("a keyword alone counts as an effect", () => {
		expect(missingEffect({ ...knight, taunt: true })).toBe(false);
		expect(missingEffect({ ...knight, undying: 1 })).toBe(false);
		expect(missingEffect({ ...knight, recall: true })).toBe(false);
		expect(missingEffect({ ...knight, cost: { sacrifice: 1 } })).toBe(false);
		expect(missingEffect({ ...knight, self_destruct: ["after_attack"] })).toBe(false);
	});
});

describe("sortCatalog", () => {
	it("series keeps one series and hides tokens; catalogSeries lists each series once, by code", () => {
		const cards = [other, goblin, knight, slime];
		expect(filterCatalog(cards, { ...DEFAULT_FILTER, token: "all", series: "BAS" }).map((c) => c.id).sort()).toEqual(["goblin_scout", "knight"]);
		expect(filterCatalog(cards, { ...DEFAULT_FILTER, token: "all", series: "EXP" }).map((c) => c.id)).toEqual(["zed"]);
		expect(filterCatalog(cards, { ...DEFAULT_FILTER, token: "all" })).toHaveLength(4);
		expect(catalogSeries(cards)).toEqual([{ code: "BAS", name: "Base" }, { code: "EXP", name: "Exp" }]);
	});

	it("orders series by code then no, tokens last by id", () => {
		const input = [slime, other, goblin, another, knight];
		const sorted = sortCatalog(input);
		expect(sorted.map((c) => c.id)).toEqual(["knight", "goblin_scout", "zed", "a_token", "slime_token"]);
		expect(input[0]).toBe(slime);
	});
});

describe("sortCatalog token flag", () => {
	it("treats token undefined and false alike", () => {
		const plainA: CardInfo = { ...goblin, id: "a", series, no: 1, token: false };
		const plainB: CardInfo = { ...goblin, id: "b", series, no: 2 };
		expect(sortCatalog([plainB, plainA]).map((c) => c.id)).toEqual(["a", "b"]);
		expect(sortCatalog([plainA, plainB]).map((c) => c.id)).toEqual(["a", "b"]);
	});
});

describe("filterCatalog", () => {
	const all = [goblin, knight, slime, another, other];
	it("default keeps everything", () => {
		expect(filterCatalog(all, DEFAULT_FILTER)).toHaveLength(5);
	});
	it("searches name and id, folded", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, query: "goblin" })).toEqual([goblin]);
		expect(filterCatalog(all, { ...DEFAULT_FILTER, query: "GOBLIN_S" })).toEqual([goblin]);
		expect(filterCatalog(all, { ...DEFAULT_FILTER, query: "baby slime" })).toEqual([slime]);
		expect(filterCatalog(all, { ...DEFAULT_FILTER, query: "hiep si" })).toEqual([knight]);
	});
	it("filterCatalog matches the Vietnamese name", () => {
		const wolf: CardInfo = { id: "wolf_pup", name: "Wolf Pup", name_vi: "Sói Con", atk: 2, def: 2, series, no: 3, rarity: "common", printings: [art()] };
		expect(filterCatalog([...all, wolf], { ...DEFAULT_FILTER, query: "Sói" })).toEqual([wolf]);
		expect(filterCatalog([...all, wolf], { ...DEFAULT_FILTER, query: "soi con" })).toEqual([wolf]);
		expect(filterCatalog([...all, wolf], { ...DEFAULT_FILTER, query: "wolf pup" })).toEqual([wolf]);
	});
	it("rarity excludes tokens", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, rarity: "common" })).toEqual([goblin]);
	});
	it("art yes/no", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, art: "no" }).map((c) => c.id)).toEqual(["knight", "zed"]);
		expect(filterCatalog(all, { ...DEFAULT_FILTER, art: "yes" }).map((c) => c.id)).toEqual(["goblin_scout", "slime_token", "a_token"]);
	});
	it("effect no + token hide gives real cards without text", () => {
		const r = filterCatalog(all, { ...DEFAULT_FILTER, effect: "no", token: "hide" });
		expect(r.map((c) => c.id)).toEqual(["knight", "zed"]);
	});
	it("effect yes includes a token only with text", () => {
		const r = filterCatalog(all, { ...DEFAULT_FILTER, effect: "yes" });
		expect(r.map((c) => c.id)).toEqual(["goblin_scout", "a_token"]);
	});
	it("effect yes/no counts a keyword-only card as having an effect", () => {
		const recaller: CardInfo = { ...knight, id: "recaller", recall: true };
		expect(filterCatalog([recaller], { ...DEFAULT_FILTER, effect: "yes" })).toEqual([recaller]);
		expect(filterCatalog([recaller], { ...DEFAULT_FILTER, effect: "no" })).toEqual([]);
	});
	it("faction keeps one faction; all keeps cards without one too", () => {
		const members = [{ ...goblin, faction: "goblin" }, { ...knight, faction: "knight" }, slime, other];
		expect(filterCatalog(members, { ...DEFAULT_FILTER, faction: "goblin" }).map((c) => c.id)).toEqual(["goblin_scout"]);
		expect(filterCatalog(members, { ...DEFAULT_FILTER, faction: "knight" }).map((c) => c.id)).toEqual(["knight"]);
		expect(filterCatalog(members, { ...DEFAULT_FILTER, faction: "all" })).toHaveLength(4);
		// "none": only the cards without a faction (mercenaries).
		expect(filterCatalog(members, { ...DEFAULT_FILTER, faction: FACTIONLESS }).map((c) => c.id)).toEqual([slime.id, other.id]);
	});
	it("token only", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, token: "only" }).map((c) => c.id)).toEqual(["slime_token", "a_token"]);
	});
});

describe("clampCursor", () => {
	it("clamps", () => {
		expect(clampCursor(5, 3)).toBe(2);
		expect(clampCursor(0, 0)).toBe(-1);
		expect(clampCursor(-1, 4)).toBe(0);
	});
});

describe("ownedCounts / owned filter", () => {
	const entries = [
		{ card_id: "goblin_scout", printing: "normal" as const, count: 2 },
		{ card_id: "goblin_scout", printing: "manga" as const, count: 1 },
		{ card_id: "knight", printing: "normal" as const, count: 0 },
	];
	const owned = ownedCounts(entries);
	const all = [goblin, knight, slime, other];

	it("groups counts per card and printing", () => {
		expect(owned.goblin_scout).toEqual({ normal: 2, manga: 1 });
	});
	it("yes keeps cards with any count of 1 or more and drops tokens", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, owned: "yes" }, owned)).toEqual([goblin]);
	});
	it("no keeps the rest", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, owned: "no" }, owned)).toEqual([knight, slime, other]);
	});
	it("is ignored without an owned map", () => {
		expect(filterCatalog(all, { ...DEFAULT_FILTER, owned: "yes" })).toEqual(all);
	});
});
