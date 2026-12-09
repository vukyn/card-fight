import { describe, expect, it } from "vitest";
import type { Card, CardInfo, CounterKindInfo, Faction, GameEvent, Keyword, PlayerView, SideView } from "@/types";
import type { Lang } from "./settingsStorage";
import { DEFAULT_FILTER, filterCatalog } from "./catalog";
import { cardName, localizeCard, localizeCatalog, localizeEvents, searchableCatalog, localizeFactions, localizeKeywords, localName, localizeView, resolveCardRefs, type LocaleContext } from "./localize";

const WOLF_PUP: CardInfo = {
	id: "wolf_pup",
	name: "Wolf Pup",
	name_vi: "Sói Con",
	atk: 1,
	def: 1,
	type: "monster",
	effects: [{ trigger: "destroyed", text: "Triệu hồi ĐB 1 Wolf Pup khác" }],
	loc: { effects: [{ vi: "Triệu hồi ĐB 1 {card:wolf_pup} khác", en: "Special Summon another {card:wolf_pup}" }] },
	printings: [{ style: "normal" }],
	series: { code: "BAS", name: "Thế giới Huyền ảo" },
	no: 1,
	rarity: "common",
};

const GOBLIN_QUEEN: CardInfo = {
	id: "goblin_queen",
	name: "Goblin Queen",
	name_vi: "Nữ Hoàng Goblin",
	atk: 3,
	def: 3,
	type: "monster",
	printings: [{ style: "normal" }],
	series: { code: "BAS", name: "Thế giới Huyền ảo" },
	no: 2,
	rarity: "rare",
};

const CATALOG: Record<string, CardInfo> = { wolf_pup: WOLF_PUP, goblin_queen: GOBLIN_QUEEN };

const COUNTERS: CounterKindInfo[] = [
	{ id: "growth", label: "Trưởng thành", label_en: "Growth" },
	{ id: "good", label: "Thiện", label_en: "Good" },
	{ id: "evil", label: "Ác", label_en: "Evil" },
];

function ctx(nameLang: Lang, textLang: Lang): LocaleContext {
	return { catalog: CATALOG, nameLang, textLang, counters: COUNTERS };
}

/** The wolf pup as a match view sends it: English name, resolved Vietnamese text, no catalogue fields. */
const viewPup = (): Card => ({ id: "wolf_pup", name: "Wolf Pup", atk: 1, def: 1, effects: [{ trigger: "destroyed", text: "Triệu hồi ĐB 1 Wolf Pup khác" }] });

describe("cardName and resolveCardRefs", () => {
	it("names a card in the chosen language and falls back for an unknown id", () => {
		expect(cardName("wolf_pup", "x", ctx("vi", "vi"))).toBe("Sói Con");
		expect(cardName("wolf_pup", "x", ctx("en", "vi"))).toBe("Wolf Pup");
		expect(cardName("nope", "Fallback", ctx("vi", "vi"))).toBe("Fallback");
		expect(cardName(undefined, "Fallback", ctx("vi", "vi"))).toBe("Fallback");
	});
	it("resolves every placeholder by the name language", () => {
		expect(resolveCardRefs("{card:wolf_pup} + {card:goblin_queen}", ctx("vi", "en"))).toBe("Sói Con + Nữ Hoàng Goblin");
		expect(resolveCardRefs("{card:wolf_pup}", ctx("en", "vi"))).toBe("Wolf Pup");
	});
});

describe("localizeCard", () => {
	it("renders a Vietnamese name and Vietnamese text", () => {
		const out = localizeCard(viewPup(), ctx("vi", "vi"));
		expect(out.name).toBe("Sói Con");
		expect(out.effects?.[0].text).toBe("Triệu hồi ĐB 1 Sói Con khác");
	});
	it("renders an English name and English text", () => {
		const out = localizeCard(viewPup(), ctx("en", "en"));
		expect(out.name).toBe("Wolf Pup");
		expect(out.effects?.[0].text).toBe("Special Summon another Wolf Pup");
	});
	it("renders Vietnamese names inside English text", () => {
		expect(localizeCard(viewPup(), ctx("vi", "en")).effects?.[0].text).toBe("Special Summon another Sói Con");
	});
	it("falls back when the id is not in the catalogue", () => {
		const card: Card = { id: "stranger", name: "Stranger", atk: 1, def: 1, effects: [{ trigger: "kill", text: "x" }] };
		expect(localizeCard(card, ctx("vi", "en"))).toBe(card);
	});
	it("returns a hidden card unchanged", () => {
		const blank = { type: "trap" } as Card;
		expect(localizeCard(blank, ctx("vi", "en"))).toBe(blank);
	});
	it("keeps today's look with English names and Vietnamese text, as the same object", () => {
		const card = viewPup();
		const out = localizeCard(card, ctx("en", "vi"));
		expect(out).toBe(card);
		expect({ name: out.name, effects: out.effects }).toEqual({ name: WOLF_PUP.name, effects: WOLF_PUP.effects });
		expect(localizeCard(WOLF_PUP, ctx("en", "vi"))).toBe(WOLF_PUP);
	});
	it("never mutates its input", () => {
		const card = viewPup();
		const before = structuredClone(card);
		localizeCard(card, ctx("vi", "en"));
		expect(card).toEqual(before);
	});
	it("localizes a field spell's text", () => {
		const spell: CardInfo = {
			...WOLF_PUP,
			id: "pup_banner",
			name: "Pup Banner",
			name_vi: "Cờ Sói",
			type: "spell",
			spell: "equip",
			effects: undefined,
			text: "Gắn cho Wolf Pup.",
			loc: { text: { vi: "Gắn cho {card:wolf_pup}.", en: "Equip to {card:wolf_pup}." } },
		};
		const context = { ...ctx("vi", "en"), catalog: { ...CATALOG, pup_banner: spell } };
		const out = localizeCard({ id: "pup_banner", name: "Pup Banner", atk: 0, def: 0, type: "spell", spell: "equip", text: "Gắn cho Wolf Pup." }, context);
		expect(out.name).toBe("Cờ Sói");
		expect(out.text).toBe("Equip to Sói Con.");
	});
	it("renames a presence name part by its English name and keeps a contains part", () => {
		const king: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 1, def: 1, cost: { presence: { name: "Goblin Queen" } } };
		expect(localizeCard(king, ctx("vi", "vi")).cost).toEqual({ presence: { name: "Nữ Hoàng Goblin" } });
		const contains: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 1, def: 1, cost: { presence: { contains: "Goblin" } } };
		expect(localizeCard(contains, ctx("vi", "vi")).cost).toBe(contains.cost);
	});
	it("renames sacrifice name parts", () => {
		const card: Card = {
			id: "wolf_pup",
			name: "Wolf Pup",
			atk: 1,
			def: 1,
			cost: { sacrifice: 2, sacrifice_all: [{ name: "Goblin Queen" }, { contains: "Goblin" }] },
		};
		expect(localizeCard(card, ctx("vi", "vi")).cost?.sacrifice_all).toEqual([{ name: "Nữ Hoàng Goblin" }, { contains: "Goblin" }]);
		const match: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 1, def: 1, cost: { sacrifice: 1, sacrifice_match: { name: "Wolf Pup" } } };
		expect(localizeCard(match, ctx("vi", "vi")).cost?.sacrifice_match).toEqual({ name: "Sói Con" });
		const weighted: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 1, def: 1, cost: { sacrifice: 2, sacrifice_weight: { match: { name: "Wolf Pup" }, weight: 2 } } };
		expect(localizeCard(weighted, ctx("vi", "vi")).cost?.sacrifice_weight).toEqual({ match: { name: "Sói Con" }, weight: 2 });
		const byFaction: Card = { ...weighted, cost: { sacrifice: 2, sacrifice_weight: { match: { faction: "lac_hong" }, weight: 2 } } };
		expect(localizeCard(byFaction, ctx("vi", "vi")).cost).toBe(byFaction.cost);
	});
});

const KEYWORDS: Keyword[] = [
	{
		id: "self_destruct",
		label: "Tự huỷ",
		label_en: "Self-destruct",
		color: "keyword.self_destruct",
		explain: "Lá tự phá",
		explain_en: "The card destroys itself",
		conditions: [{ id: "after_attack", label: "sau khi đánh", label_en: "after attacking" }],
	},
];

describe("localizeKeywords and localizeFactions", () => {
	it("swaps label and explain in English and returns the same array in Vietnamese", () => {
		const out = localizeKeywords(KEYWORDS, "en");
		expect(out[0].label).toBe(out[0].label_en);
		expect(out[0].explain).toBe("The card destroys itself");
		expect(out[0].conditions?.[0].label).toBe("after attacking");
		expect(KEYWORDS[0].label).toBe("Tự huỷ");
		expect(localizeKeywords(KEYWORDS, "vi")).toBe(KEYWORDS);
	});
	it("swaps a faction label in English", () => {
		const factions: Faction[] = [{ id: "goblin", label: "Goblin", label_en: "Goblin", color: "faction.goblin" }, { id: "forest", label: "Rừng", label_en: "Forest", color: "faction.forest" }];
		expect(localizeFactions(factions, "en").map((faction) => faction.label)).toEqual(["Goblin", "Forest"]);
		expect(localizeFactions(factions, "vi")).toBe(factions);
	});
});

function side(over: Partial<SideView>): SideView {
	return { hp: 30, deck_count: 20, hand_count: 0, field: [null, null, null], discard: [], spells: [null, null, null], ...over };
}

function view(): PlayerView {
	return {
		you: 0,
		turn: 3,
		current: 0,
		actor: 0,
		phase: "main1",
		me: side({
			hand: [viewPup()],
			hand_count: 1,
			field: [{ card: viewPup(), stance: "attack", summoned_turn: 1, attacked: false, stance_changed: false, counters: [{ kind: "good", label: "Good", count: 1 }] }, null, null],
			discard: [viewPup()],
		}),
		opponent: side({ spells: [{ card: { type: "trap" } as Card, equip_to: -1, face_down: true }, null, null] }),
		over: false,
	};
}

describe("localizeView", () => {
	it("renames hand, field and graveyard cards and counter labels, leaving the rest by reference", () => {
		const input = view();
		const before = structuredClone(input);
		const out = localizeView(input, ctx("vi", "en"));
		expect(out.me.hand?.[0].name).toBe("Sói Con");
		expect(out.me.field[0]?.card.name).toBe("Sói Con");
		expect(out.me.field[0]?.counters?.[0].label).toBe("Good");
		expect(out.me.discard[0].name).toBe("Sói Con");
		expect(out.opponent).toBe(input.opponent);
		expect(out.opponent.spells[0]?.card).toBe(input.opponent.spells[0]?.card);
		expect(input).toEqual(before);
	});
	it("maps the server's English counter labels back to Vietnamese by kind id", () => {
		const input = view();
		expect(localizeView(input, ctx("en", "vi")).me.field[0]?.counters?.[0].label).toBe("Thiện");
		// Before GET /api/counters answers, the built-in Vietnamese table still serves.
		expect(localizeView(input, { ...ctx("en", "vi"), counters: undefined }).me.field[0]?.counters?.[0].label).toBe("Thiện");
		// English text keeps what the server sent.
		expect(localizeView(input, ctx("en", "en")).me.field[0]?.counters?.[0].label).toBe("Good");
	});
	it("maps a continuous spell's zone counter labels back by kind id (EFX-062)", () => {
		const base = view();
		const zone = { card: { type: "spell" } as Card, equip_to: -1, counters: [{ kind: "bolt", label: "Bolt", count: 3 }] };
		const input: PlayerView = { ...base, me: { ...base.me, spells: [zone, null, null] } };
		const kinds = [...COUNTERS, { id: "bolt", label: "Lẫy", label_en: "Bolt" }];
		expect(localizeView(input, { ...ctx("en", "vi"), counters: kinds }).me.spells[0]?.counters?.[0].label).toBe("Lẫy");
		// Before GET /api/counters answers, the built-in Vietnamese table still serves.
		expect(localizeView(input, { ...ctx("en", "vi"), counters: undefined }).me.spells[0]?.counters?.[0].label).toBe("Lẫy");
		expect(localizeView(input, ctx("en", "en")).me.spells[0]).toBe(zone);
	});
	it("keeps absent fields absent when it rebuilds a view", () => {
		const input: PlayerView = {
			...view(),
			opponent: side({ field: [{ card: viewPup(), stance: "defense", summoned_turn: 1, attacked: false, stance_changed: false }, null, null] }),
		};
		const out = localizeView(input, ctx("vi", "vi"));
		expect(out.opponent).not.toBe(input.opponent);
		expect(out).toStrictEqual({
			...input,
			me: {
				...input.me,
				hand: [{ ...viewPup(), name: "Sói Con", effects: [{ trigger: "destroyed", text: "Triệu hồi ĐB 1 Sói Con khác" }] }],
				field: [{ ...input.me.field[0]!, counters: [{ kind: "good", label: "Thiện", count: 1 }], card: { ...viewPup(), name: "Sói Con", effects: [{ trigger: "destroyed", text: "Triệu hồi ĐB 1 Sói Con khác" }] } }, null, null],
				discard: [{ ...viewPup(), name: "Sói Con", effects: [{ trigger: "destroyed", text: "Triệu hồi ĐB 1 Sói Con khác" }] }],
			},
			opponent: side({
				field: [{ card: { ...viewPup(), name: "Sói Con", effects: [{ trigger: "destroyed", text: "Triệu hồi ĐB 1 Sói Con khác" }] }, stance: "defense", summoned_turn: 1, attacked: false, stance_changed: false }, null, null],
			}),
		});
		expect("hand" in out.opponent).toBe(false);
		expect("counters" in out.opponent.field[0]!).toBe(false);
		expect("decision" in out).toBe(false);
	});
	it("returns the same view in today's look", () => {
		// The server's counter labels are English, so a view with counters changes in Vietnamese; this one has none.
		const base = view();
		const input: PlayerView = { ...base, me: { ...base.me, field: [{ ...base.me.field[0]!, counters: undefined }, null, null] } };
		expect(localizeView(input, ctx("en", "vi"))).toBe(input);
	});
	it("renames the open decision's source card", () => {
		const input: PlayerView = { ...view(), decision: { decider: 0, card: viewPup(), options: [{ id: "skip", label: "Bỏ qua" }] } };
		const out = localizeView(input, ctx("vi", "vi"));
		expect(out.decision?.card.name).toBe("Sói Con");
		expect(out.decision?.options).toBe(input.decision?.options);
	});
});

describe("localizeEvents", () => {
	it("renames an event's card and keeps an unchanged list by reference", () => {
		const events: GameEvent[] = [
			{ seq: 1, turn: 1, player: 0, type: "summon", card: viewPup() },
			{ seq: 2, turn: 1, player: 0, type: "end_turn" },
		];
		const out = localizeEvents(events, ctx("vi", "vi"));
		expect(out[0].card?.name).toBe("Sói Con");
		expect(out[1]).toBe(events[1]);
		expect(events[0].card?.name).toBe("Wolf Pup");
		expect(localizeEvents(events, ctx("en", "vi"))).toBe(events);
	});
	it("renames an event's target and keeps absent fields absent", () => {
		const events: GameEvent[] = [{ seq: 3, turn: 2, player: 1, type: "attack", target: viewPup() }];
		const out = localizeEvents(events, ctx("vi", "vi"));
		expect(out[0].target?.name).toBe("Sói Con");
		expect("card" in out[0]).toBe(false);
	});
});

describe("localizeCatalog", () => {
	it("renders every entry and keeps the catalogue by reference when nothing changes", () => {
		expect(localizeCatalog(CATALOG, ctx("en", "vi"))).toBe(CATALOG);
		const out = localizeCatalog(CATALOG, ctx("vi", "en"));
		expect(out.wolf_pup.name).toBe("Sói Con");
		expect(out.wolf_pup.effects?.[0].text).toBe("Special Summon another Sói Con");
		expect(out.wolf_pup.printings).toBe(WOLF_PUP.printings);
		expect(out.goblin_queen.name).toBe("Nữ Hoàng Goblin");
		expect(CATALOG.wolf_pup.name).toBe("Wolf Pup");
	});
});

describe("searchableCatalog", () => {
	it("keeps the English name searchable while names are Vietnamese", () => {
		const shown = searchableCatalog(localizeCatalog(CATALOG, ctx("vi", "vi")), CATALOG);
		expect(shown.wolf_pup.name).toBe("Sói Con");
		const found = (query: string) => filterCatalog(Object.values(shown), { ...DEFAULT_FILTER, query }).map((info) => info.id);
		expect(found("wolf pup")).toEqual(["wolf_pup"]);
		expect(found("soi con")).toEqual(["wolf_pup"]);
		expect(found("goblin queen")).toEqual(["goblin_queen"]);
	});
	it("returns the same record when no name changed", () => {
		const shown = localizeCatalog(CATALOG, ctx("en", "en"));
		expect(searchableCatalog(shown, CATALOG)).toBe(shown);
	});
});

describe("localName", () => {
	it("localName picks name_en in en and falls back to name", () => {
		const item = { name: "Gói Khởi Đầu", name_en: "Starter Pack" };
		expect(localName(item, "vi")).toBe("Gói Khởi Đầu");
		expect(localName(item, "en")).toBe("Starter Pack");
		expect(localName({ name: "Mono Goblin" }, "en")).toBe("Mono Goblin");
	});
});
