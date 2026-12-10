import type { Card, CardInfo, Counter, CounterKindInfo, Decision, Faction, GameEvent, Keyword, PlayerView, SideView, SpellSlot, Tag, Unit } from "@/types";
import { COUNTER_LABEL } from "@/consts";
import type { Lang } from "./settingsStorage";

/** What the localizer reads: the card catalogue (GET /api/cards), the two language settings and the counter kinds. */
export interface LocaleContext {
	catalog: Record<string, CardInfo>;
	nameLang: Lang;
	textLang: Lang;
	counters?: CounterKindInfo[];
}

type NamePart = { name?: string; contains?: string; faction?: string };

const CARD_REF = /\{card:([a-z0-9_]+)\}/g;

/** English name -> card id, built once per catalogue object; assumes English card names are unique (the first wins). */
const nameIndexes = new WeakMap<Record<string, CardInfo>, Map<string, string>>();

function nameIndex(catalog: Record<string, CardInfo>): Map<string, string> {
	let index = nameIndexes.get(catalog);
	if (!index) {
		index = new Map();
		for (const info of Object.values(catalog)) {
			if (!index.has(info.name)) index.set(info.name, info.id);
		}
		nameIndexes.set(catalog, index);
	}
	return index;
}

/** Maps every item, returning the same array when no item changed. */
function mapSame<T>(list: T[], map: (item: T, index: number) => T): T[] {
	let out: T[] | undefined;
	list.forEach((item, index) => {
		const next = map(item, index);
		if (next !== item && !out) out = list.slice(0, index);
		if (out) out.push(next);
	});
	return out ?? list;
}

/** A card's display name in the name language; `fallback` when the id is missing or not in the catalogue. */
export function cardName(id: string | undefined, fallback: string, ctx: LocaleContext): string {
	const info = id ? ctx.catalog[id] : undefined;
	if (!info) return fallback;
	return ctx.nameLang === "vi" ? (info.name_vi ?? info.name) : info.name;
}

/** Replaces every `{card:<id>}` placeholder with that card's name in the name language (the id itself when unknown). */
export function resolveCardRefs(template: string, ctx: LocaleContext): string {
	return template.replace(CARD_REF, (_, id: string) => cardName(id, id, ctx));
}

function localizeNamePart<T extends NamePart>(part: T, ctx: LocaleContext): T {
	if (part.name === undefined) return part;
	const id = nameIndex(ctx.catalog).get(part.name);
	const name = cardName(id, part.name, ctx);
	return name === part.name ? part : { ...part, name };
}

function localizeCost(cost: NonNullable<Card["cost"]>, ctx: LocaleContext): NonNullable<Card["cost"]> {
	const presence = cost.presence && localizeNamePart(cost.presence, ctx);
	const match = cost.sacrifice_match && localizeNamePart(cost.sacrifice_match, ctx);
	const all = cost.sacrifice_all && mapSame(cost.sacrifice_all, (part) => localizeNamePart(part, ctx));
	const weightMatch = cost.sacrifice_weight && localizeNamePart(cost.sacrifice_weight.match, ctx);
	const weight = weightMatch && weightMatch !== cost.sacrifice_weight?.match ? { ...cost.sacrifice_weight!, match: weightMatch } : cost.sacrifice_weight;
	if (presence === cost.presence && match === cost.sacrifice_match && all === cost.sacrifice_all && weight === cost.sacrifice_weight) return cost;
	return {
		...cost,
		...(presence && { presence }),
		...(match && { sacrifice_match: match }),
		...(all && { sacrifice_all: all }),
		...(weight && { sacrifice_weight: weight }),
	};
}

/**
 * Renders a card in the language settings: its name, its effect texts and field-spell text (from the catalogue's `loc`
 * templates) and the name parts of its cost. A hidden card (no id), a card outside the catalogue or one with nothing
 * to change is returned as the same object; the input is never mutated.
 */
export function localizeCard<T extends Card>(card: T, ctx: LocaleContext): T {
	const info = card.id ? ctx.catalog[card.id] : undefined;
	if (!info) return card;
	const name = cardName(card.id, card.name, ctx);
	const loc = info.loc;
	let effects = card.effects;
	if (effects && loc?.effects && loc.effects.length === effects.length) {
		const templates = loc.effects;
		effects = mapSame(effects, (effect, index) => {
			const text = resolveCardRefs(templates[index][ctx.textLang], ctx);
			return text === effect.text ? effect : { ...effect, text };
		});
	}
	let text = card.text;
	if (text !== undefined && loc?.text) text = resolveCardRefs(loc.text[ctx.textLang], ctx);
	const cost = card.cost && localizeCost(card.cost, ctx);
	if (name === card.name && effects === card.effects && text === card.text && cost === card.cost) return card;
	return { ...card, name, ...(effects && { effects }), ...(text !== undefined && { text }), ...(cost && { cost }) };
}

/** Renders every entry of a catalogue through `localizeCard`; the same record when no entry changes. */
export function localizeCatalog(catalog: Record<string, CardInfo>, ctx: LocaleContext): Record<string, CardInfo> {
	let out: Record<string, CardInfo> | undefined;
	for (const [id, info] of Object.entries(catalog)) {
		const next = localizeCard(info, ctx);
		if (next !== info) (out ??= { ...catalog })[id] = next;
	}
	return out ?? catalog;
}

/**
 * A localized catalogue that a name search (`filterCatalog`, which reads `name` and `name_vi`) still finds by the
 * server's name: an entry whose display name differs from the raw one carries the raw name in `name_vi`. For search
 * only (a component that shows `name_vi` would show it); the same record when no name changed.
 */
export function searchableCatalog(localized: Record<string, CardInfo>, raw: Record<string, CardInfo>): Record<string, CardInfo> {
	let out: Record<string, CardInfo> | undefined;
	for (const [id, info] of Object.entries(localized)) {
		const rawName = raw[id]?.name;
		if (rawName === undefined || rawName === info.name || info.name_vi === rawName) continue;
		(out ??= { ...localized })[id] = { ...info, name_vi: rawName };
	}
	return out ?? localized;
}

/** Keyword labels, explanations and condition labels in `lang`; the same array in Vietnamese (the server's language). */
export function localizeKeywords(list: Keyword[], lang: Lang): Keyword[] {
	if (lang === "vi") return list;
	return mapSame(list, (keyword) => {
		const label = keyword.label_en ?? keyword.label;
		const explain = keyword.explain_en ?? keyword.explain;
		const conditions =
			keyword.conditions &&
			mapSame(keyword.conditions, (condition) => {
				const conditionLabel = condition.label_en ?? condition.label;
				return conditionLabel === condition.label ? condition : { ...condition, label: conditionLabel };
			});
		if (label === keyword.label && explain === keyword.explain && conditions === keyword.conditions) return keyword;
		return { ...keyword, label, explain, ...(conditions && { conditions }) };
	});
}

/** Faction labels in `lang`; the same array in Vietnamese. */
export function localizeFactions(list: Faction[], lang: Lang): Faction[] {
	if (lang === "vi") return list;
	return mapSame(list, (faction) => {
		const label = faction.label_en ?? faction.label;
		return label === faction.label ? faction : { ...faction, label };
	});
}

/** Tag labels in `lang`; the same array in Vietnamese. */
export function localizeTags(list: Tag[], lang: Lang): Tag[] {
	if (lang === "vi") return list;
	return mapSame(list, (tag) => {
		const label = tag.label_en ?? tag.label;
		return label === tag.label ? tag : { ...tag, label };
	});
}

/**
 * The label of counter `kind` in the text language, by the served kinds: `label_en` for English, else the Vietnamese
 * label (or the built-in one). `fallback` (the kind id by default) shows when the kind is unknown.
 */
export function counterLabel(kind: string, counters: CounterKindInfo[] | undefined, lang: Lang, fallback: string = kind): string {
	const info = counters?.find((item) => item.id === kind);
	return lang === "en" ? (info?.label_en ?? fallback) : (info?.label ?? COUNTER_LABEL[kind] ?? fallback);
}

/** The server sends the English label (the agent reads English); the text language picks the label to show, by kind id. */
function localizeCounter(counter: Counter, ctx: LocaleContext): Counter {
	const label = counterLabel(counter.kind, ctx.counters, ctx.textLang, counter.label);
	return label === counter.label ? counter : { ...counter, label };
}

function localizeUnit(unit: Unit | null, ctx: LocaleContext): Unit | null {
	if (!unit) return unit;
	const card = localizeCard(unit.card, ctx);
	const counters = unit.counters && mapSame(unit.counters, (counter) => localizeCounter(counter, ctx));
	if (card === unit.card && counters === unit.counters) return unit;
	return { ...unit, card, ...(counters && { counters }) };
}

function localizeSpellSlot(slot: SpellSlot | null, ctx: LocaleContext): SpellSlot | null {
	if (!slot) return slot;
	const card = localizeCard(slot.card, ctx);
	// A continuous spell's zone counters (EFX-062) come English like a unit's.
	const counters = slot.counters && mapSame(slot.counters, (counter) => localizeCounter(counter, ctx));
	if (card === slot.card && counters === slot.counters) return slot;
	return { ...slot, card, ...(counters && { counters }) };
}

function localizeSide(side: SideView, ctx: LocaleContext): SideView {
	const field = mapSame(side.field, (unit) => localizeUnit(unit, ctx));
	const discard = mapSame(side.discard, (card) => localizeCard(card, ctx));
	const spells = mapSame(side.spells, (slot) => localizeSpellSlot(slot, ctx));
	const env = side.env && localizeCard(side.env, ctx);
	const hand = side.hand && mapSame(side.hand, (card) => localizeCard(card, ctx));
	if (field === side.field && discard === side.discard && spells === side.spells && env === side.env && hand === side.hand) return side;
	return { ...side, field, discard, spells, ...(env && { env }), ...(hand && { hand }) };
}

function localizeDecision(decision: Decision | undefined, ctx: LocaleContext): Decision | undefined {
	if (!decision) return decision;
	const card = localizeCard(decision.card, ctx);
	return card === decision.card ? decision : { ...decision, card };
}

/**
 * Renders every card of a match view (hands, fields, Phép/Bẫy zones, environments, graveyards, the open decision's card)
 * and the counter labels in the language settings. Every other field keeps its reference; the same view comes back when
 * nothing changes.
 */
export function localizeView(view: PlayerView, ctx: LocaleContext): PlayerView {
	const me = localizeSide(view.me, ctx);
	const opponent = localizeSide(view.opponent, ctx);
	const decision = localizeDecision(view.decision, ctx);
	if (me === view.me && opponent === view.opponent && decision === view.decision) return view;
	return { ...view, me, opponent, ...(decision && { decision }) };
}

/** Renders the `card` and `target` of each event; the same list (and the same events) when nothing changes. */
export function localizeEvents(events: GameEvent[], ctx: LocaleContext): GameEvent[] {
	return mapSame(events, (event) => {
		const card = event.card && localizeCard(event.card, ctx);
		const target = event.target && localizeCard(event.target, ctx);
		if (card === event.card && target === event.target) return event;
		return { ...event, ...(card && { card }), ...(target && { target }) };
	});
}

/** A shipped pack or deck's display name: `name_en` in English when it has one, else `name`. */
export function localName(item: { name: string; name_en?: string }, lang: Lang): string {
	return lang === "en" && item.name_en ? item.name_en : item.name;
}
