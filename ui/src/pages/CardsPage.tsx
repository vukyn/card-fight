"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { CATALOG_COLUMNS, CatalogDetail, CatalogFilters, CatalogGrid, SourceDialog, type ClipboardLike } from "@/components/catalog";
import { fetchCardArt, fetchCardScript, getCards, getCollection, getFactions, getKeywords, getTags } from "@/apis";
import { useCatalogKeys, useLocale } from "@/hooks";
import { errorText } from "@/i18n/errors";
import { catalogSeries, clampCursor, DEFAULT_FILTER, filterCatalog, ownedCounts, sortCatalog, type CatalogFilter, type OwnedCounts } from "@/utils";
import type { CardInfo, Collection, Faction, Keyword, Tag } from "@/types";

export interface CardsPageApi {
	getCards: () => Promise<Record<string, CardInfo>>;
	/** Effect keywords for the detail; when absent or failing, effects show their body only. */
	getKeywords?: () => Promise<Keyword[]>;
	/** Factions for the filter and the `Phe` line; when absent or failing, the filter offers only `Tất cả`. */
	getFactions?: () => Promise<Faction[]>;
	/** Tags for the detail's `Nhóm` line; when absent or failing the ids show. */
	getTags?: () => Promise<Tag[]>;
	/** The account's owned printings; when absent or failing, counts are hidden and the `Sở hữu` filter is off. */
	getCollection?: () => Promise<Collection>;
	/** A card's Lua script / art prompt record as text; rejects when missing. */
	getCardScript?: (id: string) => Promise<string>;
	getCardArt?: (id: string) => Promise<string>;
	/** Stories only: `null` = no clipboard API. */
	clipboard?: ClipboardLike | null;
}

export interface CardsPageProps {
	/** Back to the start screen (`Về màn hình chính`, or `Esc`). */
	onBack: () => void;
	/** Swapped for a fake in stories. Read once per load, so an inline object does not refetch. */
	api?: CardsPageApi;
}

const REAL_API: CardsPageApi = { getCards, getKeywords, getFactions, getTags, getCollection, getCardScript: fetchCardScript, getCardArt: fetchCardArt };

type Load = { state: "loading" } | { state: "error"; error: unknown } | { state: "ready"; cards: CardInfo[] };

/** The card catalogue: every card (tokens too) as a filterable grid; the highlighted card opens in a detail panel. */
export function CardsPage({ onBack, api = REAL_API }: CardsPageProps) {
	const { t } = useTranslation();
	const [load, setLoad] = useState<Load>({ state: "loading" });
	const [attempt, setAttempt] = useState(0);
	const [rawKeywords, setKeywords] = useState<Keyword[]>();
	const [rawFactions, setFactions] = useState<Faction[]>();
	const [rawTags, setTags] = useState<Tag[]>();
	const [owned, setOwned] = useState<OwnedCounts>();
	const [collectionFailed, setCollectionFailed] = useState(false);
	const [filter, setFilter] = useState<CatalogFilter>(DEFAULT_FILTER);
	const [cursor, setCursor] = useState(0);
	const [detailOpen, setDetailOpen] = useState(false);
	// The last source asked for stays put while the dialog animates out, so closing never changes what it shows or fetches.
	const [source, setSource] = useState<{ kind: "script" | "record"; id: string } | null>(null);
	const [sourceShown, setSourceShown] = useState(false);
	// Page-lifetime cache of source fetches, keyed `script:<id>` / `art:<id>`; a rejection drops its entry so the next open retries.
	const sourceCache = useRef(new Map<string, Promise<string>>());
	const searchRef = useRef<HTMLInputElement | null>(null);
	// The latest api, read by the loads below: an `api` object rebuilt on every render must not refetch.
	const apiRef = useRef(api);
	useEffect(() => {
		apiRef.current = api;
	});

	useEffect(() => {
		let alive = true;
		Promise.resolve()
			.then(() => apiRef.current.getCards())
			.then(
				(catalogue) =>
					alive &&
					setLoad({
						state: "ready",
						cards: Object.values(catalogue ?? {}).filter((card) => !!card && typeof card.id === "string"),
					}),
				(failure) => alive && setLoad({ state: "error", error: failure }),
			);
		return () => {
			alive = false;
		};
	}, [attempt]);

	useEffect(() => {
		let alive = true;
		// Optional: a failure leaves effects without chips.
		Promise.resolve()
			.then(() => apiRef.current.getKeywords?.())
			.then(
				(list) => alive && Array.isArray(list) && setKeywords(list),
				() => undefined,
			);
		return () => {
			alive = false;
		};
	}, []);

	useEffect(() => {
		let alive = true;
		// Optional: a failure leaves the `Phe` select with its two fixed choices.
		Promise.resolve()
			.then(() => apiRef.current.getFactions?.())
			.then(
				(list) => alive && Array.isArray(list) && setFactions(list),
				() => undefined,
			);
		return () => {
			alive = false;
		};
	}, []);

	useEffect(() => {
		let alive = true;
		// Optional: a failure leaves the detail's `Nhóm` line showing the tag ids.
		Promise.resolve()
			.then(() => apiRef.current.getTags?.())
			.then(
				(list) => alive && Array.isArray(list) && setTags(list),
				() => undefined,
			);
		return () => {
			alive = false;
		};
	}, []);

	// A failed collection also drops the `Sở hữu` choice, so the disabled select never shows a stale value.
	const failCollection = () => {
		setCollectionFailed(true);
		setFilter((current) => ({ ...current, owned: "all" }));
	};

	useEffect(() => {
		let alive = true;
		Promise.resolve()
			.then(() => apiRef.current.getCollection?.())
			.then(
				(collection) => {
					if (!alive || !collection) return;
					if (!Array.isArray(collection.cards)) return failCollection();
					setOwned(ownedCounts(collection.cards));
				},
				() => alive && failCollection(),
			);
		return () => {
			alive = false;
		};
	}, []);

	const all = useMemo(() => (load.state === "ready" ? load.cards : []), [load]);
	const catalog = useMemo(() => Object.fromEntries(all.map((info) => [info.id, info])), [all]);
	// The search reads the server's cards (both names); what is drawn follows the language settings.
	const { keywords, factions, tags, cards: shownCatalog, ctx } = useLocale(catalog, rawKeywords, rawFactions, undefined, rawTags);
	const visible = useMemo(() => sortCatalog(filterCatalog(all, filter, owned)).map((info) => shownCatalog[info.id] ?? info), [all, filter, owned, shownCatalog]);
	const index = clampCursor(cursor, visible.length);
	// The detail follows the cursor; an empty result closes it.
	const shown = detailOpen && index >= 0 ? visible[index] : undefined;
	// With Vietnamese names the detail's name already is `name_vi`, so its second-name line would repeat it.
	const selected = useMemo(() => (shown && ctx.nameLang === "vi" ? { ...shown, name_vi: undefined } : shown), [shown, ctx.nameLang]);

	const changeFilter = (next: CatalogFilter) => {
		setFilter(next);
		const length = filterCatalog(all, next, owned).length;
		setCursor((current) => clampCursor(current, length));
		// An empty result closes the detail for good: clearing the search must not reopen it.
		if (length === 0) setDetailOpen(false);
	};

	// Script and prompt exist only for a card that lists them; a key on a card without one does nothing.
	const showSource = (next: { kind: "script" | "record"; id: string }) => {
		setSource(next);
		setSourceShown(true);
	};
	const openScript = () => selected?.script && showSource({ kind: "script", id: selected.id });
	const openPrompt = () => selected?.art_record && showSource({ kind: "record", id: selected.id });
	const sourceCard = source ? shownCatalog[source.id] : undefined;
	const sourceId = source?.id;
	const sourceKind = source?.kind;
	const loadSource = useCallback(() => {
		const key = `${sourceKind === "script" ? "script" : "art"}:${sourceId ?? ""}`;
		const cached = sourceCache.current.get(key);
		if (cached) return cached;
		const fetcher = sourceKind === "script" ? (apiRef.current.getCardScript ?? fetchCardScript) : (apiRef.current.getCardArt ?? fetchCardArt);
		const pending = Promise.resolve()
			.then(() => fetcher(sourceId ?? ""))
			.catch((failure) => {
				sourceCache.current.delete(key);
				throw failure;
			});
		sourceCache.current.set(key, pending);
		return pending;
	}, [sourceKind, sourceId]);

	useCatalogKeys({
		count: visible.length,
		columns: CATALOG_COLUMNS,
		cursor: index,
		setCursor,
		detailOpen: selected !== undefined,
		openDetail: () => setDetailOpen(true),
		closeDetail: () => setDetailOpen(false),
		openScript,
		openPrompt,
		sourceOpen: sourceShown,
		searchRef,
		onBack,
	});

	// Keep the highlighted tile on screen while arrows walk the grid.
	const cursorId = index >= 0 ? visible[index].id : undefined;
	useEffect(() => {
		if (cursorId === undefined) return;
		const tile = document.querySelector<HTMLElement>(`[data-catalog-tile="${CSS.escape(cursorId)}"]`);
		tile?.scrollIntoView?.({ block: "nearest" });
	}, [cursorId]);

	return (
		<Flex as="main" aria-label={t("catalog.title")} minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="5" w="full" maxW="8xl">
				<HStack justify="space-between" data-native-keys>
					<Heading as="h1" size="2xl" fontWeight="800">
						{t("catalog.title")}
					</Heading>
					<Button variant="outline" onClick={onBack}>
						{t("catalog.back")}
					</Button>
				</HStack>

				{load.state === "loading" && (
					<Text role="status" color="panel.muted">
						{t("catalog.loading")}
					</Text>
				)}
				{load.state === "error" && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							{t("catalog.loadFailed")}
						</Text>
						<Text fontSize="sm" mb="2">
							{errorText(load.error)}
						</Text>
						<Button
							size="sm"
							onClick={() => {
								setLoad({ state: "loading" });
								setAttempt((count) => count + 1);
							}}
						>
							{t("catalog.retry")}
						</Button>
					</Box>
				)}

				{load.state === "ready" && (
					// Three columns: search and filters, the grid, the detail of the highlighted card.
					<Flex gap="6" align="start">
						<Box as="section" aria-label={t("catalog.filterRegion")} w="56" flexShrink={0} position="sticky" top="4">
							<CatalogFilters filter={filter} onChange={changeFilter} total={all.length} shown={visible.length} searchRef={searchRef} collectionFailed={collectionFailed} factions={factions} series={catalogSeries(all)} />
						</Box>
						<Box flex="1" minW="0">
							<CatalogGrid
								cards={visible}
								owned={owned}
								cursor={index}
								onPick={(picked) => {
									setCursor(picked);
									setDetailOpen(true);
								}}
							/>
						</Box>
						{/* 28rem: room for two detail cards (w 52) side by side. */}
						<Box w="28rem" flexShrink={0} position="sticky" top="4">
							{selected ? (
								<Box as="aside" aria-label={t("catalog.detailRegion")}>
									<CatalogDetail card={selected} keywords={keywords} factions={factions} tags={tags} owned={owned} onOpenScript={openScript} onOpenPrompt={openPrompt} />
								</Box>
							) : (
								<Flex align="center" justify="center" minH="40" px="4" textAlign="center" borderWidth="1px" borderStyle="dashed" borderColor="whiteAlpha.300" rounded="md">
									<Text fontSize="sm" color="panel.muted">
										{t("catalog.pickPrompt")}
									</Text>
								</Flex>
							)}
						</Box>
					</Flex>
				)}

				<SourceDialog
					open={sourceShown && sourceCard !== undefined}
					kind={source?.kind ?? "script"}
					title={sourceCard ? `${sourceCard.name} · ${source?.kind === "script" ? (sourceCard.script ?? "") : `${sourceCard.id}.md`}` : ""}
					load={loadSource}
					onClose={() => setSourceShown(false)}
					finalFocusEl={() => document.querySelector<HTMLElement>(`[data-source='${source?.kind === "script" ? "script" : "prompt"}']`)}
					clipboard={api.clipboard}
				/>

				<Text fontSize="xs" color="panel.muted">
					<Kbd size="sm">/</Kbd> {t("catalog.keySearch")} · <Kbd size="sm">←↑↓→</Kbd> {t("catalog.keyMove")} · <Kbd size="sm">Enter</Kbd> {t("catalog.keyDetail")} · <Kbd size="sm">S</Kbd> {t("catalog.keyScript")} · <Kbd size="sm">P</Kbd> {t("catalog.keyPrompt")} · <Kbd size="sm">Esc</Kbd> {t("catalog.keyBack")}
				</Text>
			</Stack>
		</Flex>
	);
}
