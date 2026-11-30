"use client";

import { useCallback, useMemo } from "react";
import type { Card, CardInfo, CounterKindInfo, Faction, Keyword } from "@/types";
import { localizeCard, localizeCatalog, localizeFactions, localizeKeywords, type LocaleContext } from "@/utils";
import { useSettings } from "./useSettings";

/**
 * The language settings applied to a page's card data: the localizer context, the keywords and factions in the text
 * language (still `undefined` while they load), the catalogue with every entry localized, and `card` for one card.
 * Every value keeps its reference until an input or a language setting changes.
 */
export function useLocale(
	catalog: Record<string, CardInfo>,
	keywords?: Keyword[],
	factions?: Faction[],
	counters?: CounterKindInfo[],
): {
	ctx: LocaleContext;
	keywords: Keyword[] | undefined;
	factions: Faction[] | undefined;
	cards: Record<string, CardInfo>;
	card<T extends Card>(card: T): T;
} {
	const { settings } = useSettings();
	const nameLang = settings.cardNameLang;
	const textLang = settings.cardTextLang;
	const ctx = useMemo<LocaleContext>(() => ({ catalog, nameLang, textLang, ...(counters && { counters }) }), [catalog, nameLang, textLang, counters]);
	const localKeywords = useMemo(() => keywords && localizeKeywords(keywords, textLang), [keywords, textLang]);
	const localFactions = useMemo(() => factions && localizeFactions(factions, textLang), [factions, textLang]);
	const cards = useMemo(() => localizeCatalog(catalog, ctx), [catalog, ctx]);
	const card = useCallback(<T extends Card>(input: T): T => localizeCard(input, ctx), [ctx]);
	return useMemo(() => ({ ctx, keywords: localKeywords, factions: localFactions, cards, card }), [ctx, localKeywords, localFactions, cards, card]);
}
