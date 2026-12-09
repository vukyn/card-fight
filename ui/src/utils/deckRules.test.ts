import { describe, expect, it } from "vitest";
import { CATALOG } from "@/fixtures/cards";
import type { DeckProblem } from "@/i18n/errors";
import { errorText } from "@/i18n/errors";
import type { CardInfo, DeckCard } from "@/types";
import { addBlock, addCopy, catalogLimit, copiesOf, DEFAULT_COPY_LIMIT, deckProblem, deckSize, defaultPrinting, removeCopy, sortLines, type DeckRuleContext } from "./deckRules";
import type { OwnedCounts } from "./catalog";

const nameOf = (id: string) => (CATALOG[id] && !CATALOG[id].token ? CATALOG[id].name : id);
const text = (problem: DeckProblem | undefined) => (problem ? errorText(problem, nameOf) : undefined);

// Ten real cards owning three of every printing: enough to build any 30-card deck.
const IDS = ["goblin_scout", "slime", "wolf_pup", "bat_swarm", "goblin_warrior", "shield_bearer", "archer", "stone_golem", "knight", "berserker"];
const plenty: OwnedCounts = Object.fromEntries(IDS.map((id) => [id, { normal: 3, foil: 3, fullart: 3, colorless: 3, manga: 3 }]));
const ctx = (owned: OwnedCounts = plenty, limit?: (id: string) => number): DeckRuleContext => ({ cards: CATALOG, owned, limit });
const full = (): DeckCard[] => IDS.map((id) => ({ card_id: id, printing: "normal", count: 3 }));

describe("catalogLimit", () => {
	it("reads the server's `limit` (0 = banned) and falls back to 3", () => {
		const cards: Record<string, CardInfo> = { ...CATALOG, slime: { ...CATALOG.slime, limit: 1 }, archer: { ...CATALOG.archer, limit: 0 } };
		const limit = catalogLimit(cards);
		expect(limit("slime")).toBe(1);
		expect(limit("archer")).toBe(0);
		expect(limit("knight")).toBe(DEFAULT_COPY_LIMIT);
		const lines: DeckCard[] = [{ card_id: "slime", printing: "normal", count: 1 }];
		expect(text(addBlock(lines, "slime", "normal", ctx(plenty, limit)))).toBe("Slime: tối đa 1 bản");
		expect(text(addBlock([], "archer", "normal", ctx(plenty, limit)))).toBe("Archer bị cấm");
	});
});

describe("deckSize / copiesOf", () => {
	it("adds counts, and a card's printings together", () => {
		const lines: DeckCard[] = [
			{ card_id: "slime", printing: "foil", count: 2 },
			{ card_id: "slime", printing: "normal", count: 1 },
			{ card_id: "archer", printing: "normal", count: 3 },
		];
		expect(deckSize(lines)).toBe(6);
		expect(copiesOf(lines, "slime")).toBe(3);
		expect(copiesOf(lines, "knight")).toBe(0);
	});
});

describe("deckProblem", () => {
	it("is undefined for a legal deck", () => {
		expect(deckProblem(full(), ctx())).toBeUndefined();
	});
	it("2 foil + 1 normal of a 3-limit card is legal; 2 + 2 is over the limit", () => {
		const lines = full().filter((line) => line.card_id !== "slime");
		const legal = [...lines, { card_id: "slime", printing: "foil", count: 2 }, { card_id: "slime", printing: "normal", count: 1 }] as DeckCard[];
		expect(deckProblem(legal, ctx())).toBeUndefined();
		// 31 cards breaks size first, so drop one archer to keep the size at 30 and the slime at 4.
		const over = legal.map((line) => (line.card_id === "archer" ? { ...line, count: 2 } : line.card_id === "slime" && line.printing === "normal" ? { ...line, count: 2 } : line));
		expect(text(deckProblem(over, ctx()))).toBe("Slime: tối đa 3 bản");
	});
	it("accepts 20 to 30 cards (RUL-033) and names a size outside it with the current count", () => {
		expect(deckProblem(full().slice(3), ctx())).toBeUndefined();
		expect(deckProblem(full().slice(1), ctx())).toBeUndefined();
		const twenty = [...full().slice(4), { card_id: "slime", printing: "normal", count: 2 }] as DeckCard[];
		expect(deckSize(twenty)).toBe(20);
		expect(deckProblem(twenty, ctx())).toBeUndefined();
		expect(text(deckProblem(full().slice(4), ctx()))).toBe("Deck cần ít nhất 20 lá (đang có 18)");
		expect(text(deckProblem([], ctx()))).toBe("Deck cần ít nhất 20 lá (đang có 0)");
		const over = full().map((line) => (line.card_id === "slime" ? { ...line, count: 4 } : line));
		expect(text(deckProblem(over, ctx()))).toBe("Deck tối đa 30 lá (đang có 31)");
	});
	it("refuses a ban and a lower limit by name", () => {
		expect(text(deckProblem(full(), ctx(plenty, (id) => (id === "knight" ? 0 : 3))))).toBe("Knight bị cấm");
		expect(text(deckProblem(full(), ctx(plenty, (id) => (id === "archer" ? 2 : 3))))).toBe("Archer: tối đa 2 bản");
	});
	it("refuses a printing beyond what the account owns, with the printing label", () => {
		const owned = { ...plenty, knight: { normal: 1 } };
		expect(text(deckProblem(full(), ctx(owned)))).toBe("Knight (Thường): bạn chỉ có 1 bản");
		const foil = full().map((line) => (line.card_id === "archer" ? { ...line, printing: "foil" as const } : line));
		expect(text(deckProblem(foil, ctx({ ...plenty, archer: { normal: 3 } })))).toBe("Archer (Foil): bạn chỉ có 0 bản");
	});
	it("keeps the server's order: unknown, count, printing, size, ban/limit, ownership", () => {
		const token: DeckCard[] = [...full(), { card_id: "slime_token", printing: "normal", count: 1 }];
		expect(text(deckProblem(token, ctx()))).toBe("Lá không tồn tại: slime_token");
		expect(text(deckProblem([{ card_id: "nope", printing: "normal", count: 1 }], ctx()))).toBe("Lá không tồn tại: nope");
		expect(text(deckProblem([...full(), { card_id: "knight", printing: "foil", count: 0 }], ctx()))).toBe("Knight: số lượng phải ≥ 1");
		const noManga: Record<string, CardInfo> = { ...CATALOG, archer: { ...CATALOG.archer, printings: [{ style: "normal" }] } };
		const manga = full().map((line) => (line.card_id === "archer" ? { ...line, printing: "manga" as const } : line));
		expect(text(deckProblem(manga, { cards: noManga, owned: plenty }))).toBe("Archer không có bản in Manga");
		// Size before ban, ban before ownership.
		expect(text(deckProblem(full().slice(4), ctx({}, () => 0)))).toBe("Deck cần ít nhất 20 lá (đang có 18)");
		expect(text(deckProblem(full(), ctx({}, (id) => (id === "archer" ? 0 : 3))))).toBe("Archer bị cấm");
		expect(text(deckProblem(full(), ctx({})))).toBe("Goblin Scout (Thường): bạn chỉ có 0 bản");
	});
});

describe("addBlock", () => {
	it("blocks at the copy limit, printings counted together", () => {
		const lines: DeckCard[] = [
			{ card_id: "slime", printing: "foil", count: 2 },
			{ card_id: "slime", printing: "normal", count: 1 },
		];
		expect(text(addBlock(lines, "slime", "manga", ctx()))).toBe("Slime: tối đa 3 bản");
		expect(addBlock(lines, "archer", "normal", ctx())).toBeUndefined();
	});
	it("blocks at the owned count of that printing", () => {
		const lines: DeckCard[] = [{ card_id: "archer", printing: "foil", count: 1 }];
		const owned = { archer: { foil: 1, normal: 2 } };
		expect(text(addBlock(lines, "archer", "foil", ctx(owned)))).toBe("Archer (Foil): bạn chỉ có 1 bản");
		expect(addBlock(lines, "archer", "normal", ctx(owned))).toBeUndefined();
		expect(text(addBlock([], "knight", "normal", ctx(owned)))).toBe("Knight (Thường): bạn chỉ có 0 bản");
	});
	it("blocks a full deck, a ban and a token", () => {
		expect(text(addBlock(full(), "dragon_whelp", "normal", ctx({ dragon_whelp: { normal: 1 } })))).toBe("Deck đã đủ 30 lá");
		expect(text(addBlock([], "archer", "normal", ctx(plenty, () => 0)))).toBe("Archer bị cấm");
		expect(text(addBlock([], "slime_token", "normal", ctx()))).toBe("Lá không tồn tại: slime_token");
	});
});

describe("addCopy / removeCopy / sortLines", () => {
	it("adds to a line or opens one; removing the last copy drops the line", () => {
		let lines = addCopy([], "archer", "normal");
		lines = addCopy(lines, "archer", "normal");
		lines = addCopy(lines, "archer", "foil");
		expect(lines).toEqual([
			{ card_id: "archer", printing: "normal", count: 2 },
			{ card_id: "archer", printing: "foil", count: 1 },
		]);
		lines = removeCopy(lines, "archer", "foil");
		expect(lines).toEqual([{ card_id: "archer", printing: "normal", count: 2 }]);
		expect(removeCopy(lines, "knight", "normal")).toEqual(lines);
	});
	it("sorts by card name, then printing in the card's own order", () => {
		const lines: DeckCard[] = [
			{ card_id: "slime", printing: "foil", count: 1 },
			{ card_id: "archer", printing: "manga", count: 1 },
			{ card_id: "slime", printing: "normal", count: 1 },
		];
		expect(sortLines(lines, CATALOG).map((line) => `${line.card_id}:${line.printing}`)).toEqual(["archer:manga", "slime:normal", "slime:foil"]);
	});
});

describe("defaultPrinting", () => {
	it("is the first owned printing, else the card's first", () => {
		expect(defaultPrinting(CATALOG.archer, { archer: { foil: 1 } })).toBe("foil");
		expect(defaultPrinting(CATALOG.archer, {})).toBe(CATALOG.archer.printings[0].style);
	});
});

describe("structured problems", () => {
	it("deck_too_small carries min and count", () => {
		expect(deckProblem(full().slice(4), ctx())).toEqual({ code: "deck_too_small", params: { min: 20, count: 18 } });
	});

	it("deck_full when adding past the maximum", () => {
		expect(addBlock(full(), "dragon_whelp", "normal", ctx({ dragon_whelp: { normal: 1 } }))).toEqual({ code: "deck_full", params: { max: 30 } });
	});

	it("names a card by id and a printing by style", () => {
		expect(deckProblem(full(), ctx({}))).toEqual({ code: "deck_not_owned", params: { card: "goblin_scout", printing: "normal", have: 0 } });
	});
});
