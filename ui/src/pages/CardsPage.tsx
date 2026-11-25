"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { CATALOG_COLUMNS, CatalogDetail, CatalogFilters, CatalogGrid } from "@/components/catalog";
import { getCards, getCollection, getKeywords } from "@/apis";
import { useCatalogKeys } from "@/hooks";
import { clampCursor, DEFAULT_FILTER, filterCatalog, ownedCounts, sortCatalog, type CatalogFilter, type OwnedCounts } from "@/utils";
import type { CardInfo, Collection, Keyword } from "@/types";

export interface CardsPageApi {
	getCards: () => Promise<Record<string, CardInfo>>;
	/** Effect keywords for the detail; when absent or failing, effects show their body only. */
	getKeywords?: () => Promise<Keyword[]>;
	/** The account's owned printings; when absent or failing, counts are hidden and the `Sở hữu` filter is off. */
	getCollection?: () => Promise<Collection>;
}

export interface CardsPageProps {
	/** Back to the start screen (`Về màn hình chính`, or `Esc`). */
	onBack: () => void;
	/** Swapped for a fake in stories. Read once per load, so an inline object does not refetch. */
	api?: CardsPageApi;
}

const REAL_API: CardsPageApi = { getCards, getKeywords, getCollection };

const message = (error: unknown) => (error instanceof Error ? error.message : String(error));

type Load = { state: "loading" } | { state: "error"; message: string } | { state: "ready"; cards: CardInfo[] };

/** The card catalogue: every card (tokens too) as a filterable grid; the highlighted card opens in a detail panel. */
export function CardsPage({ onBack, api = REAL_API }: CardsPageProps) {
	const [load, setLoad] = useState<Load>({ state: "loading" });
	const [attempt, setAttempt] = useState(0);
	const [keywords, setKeywords] = useState<Keyword[]>();
	const [owned, setOwned] = useState<OwnedCounts>();
	const [collectionFailed, setCollectionFailed] = useState(false);
	const [filter, setFilter] = useState<CatalogFilter>(DEFAULT_FILTER);
	const [cursor, setCursor] = useState(0);
	const [detailOpen, setDetailOpen] = useState(false);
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
				(failure) => alive && setLoad({ state: "error", message: message(failure) }),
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
	const visible = useMemo(() => sortCatalog(filterCatalog(all, filter, owned)), [all, filter, owned]);
	const index = clampCursor(cursor, visible.length);
	// The detail follows the cursor; an empty result closes it.
	const selected = detailOpen && index >= 0 ? visible[index] : undefined;

	const changeFilter = (next: CatalogFilter) => {
		setFilter(next);
		const length = filterCatalog(all, next, owned).length;
		setCursor((current) => clampCursor(current, length));
		// An empty result closes the detail for good: clearing the search must not reopen it.
		if (length === 0) setDetailOpen(false);
	};

	useCatalogKeys({
		count: visible.length,
		columns: CATALOG_COLUMNS,
		cursor: index,
		setCursor,
		detailOpen: selected !== undefined,
		openDetail: () => setDetailOpen(true),
		closeDetail: () => setDetailOpen(false),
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
		<Flex as="main" aria-label="Tra cứu bài" minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="5" w="full" maxW="8xl">
				<HStack justify="space-between" data-native-keys>
					<Heading as="h1" size="2xl" fontWeight="800">
						Tra cứu bài
					</Heading>
					<Button variant="outline" onClick={onBack}>
						Về màn hình chính
					</Button>
				</HStack>

				{load.state === "loading" && (
					<Text role="status" color="panel.muted">
						Đang tải danh sách bài…
					</Text>
				)}
				{load.state === "error" && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							Không tải được danh sách bài
						</Text>
						<Text fontSize="sm" mb="2">
							{load.message}
						</Text>
						<Button
							size="sm"
							onClick={() => {
								setLoad({ state: "loading" });
								setAttempt((count) => count + 1);
							}}
						>
							Thử lại
						</Button>
					</Box>
				)}

				{load.state === "ready" && (
					// Three columns: search and filters, the grid, the detail of the highlighted card.
					<Flex gap="6" align="start">
						<Box as="section" aria-label="Tìm và lọc" w="56" flexShrink={0} position="sticky" top="4">
							<CatalogFilters filter={filter} onChange={changeFilter} total={all.length} shown={visible.length} searchRef={searchRef} collectionFailed={collectionFailed} />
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
						<Box w="96" flexShrink={0} position="sticky" top="4">
							{selected ? (
								<Box as="aside" aria-label="Chi tiết lá bài">
									<CatalogDetail card={selected} keywords={keywords} owned={owned} />
								</Box>
							) : (
								<Flex align="center" justify="center" minH="40" px="4" textAlign="center" borderWidth="1px" borderStyle="dashed" borderColor="whiteAlpha.300" rounded="md">
									<Text fontSize="sm" color="panel.muted">
										Chọn một lá (Enter hoặc click) để xem chi tiết
									</Text>
								</Flex>
							)}
						</Box>
					</Flex>
				)}

				<Text fontSize="xs" color="panel.muted">
					<Kbd size="sm">/</Kbd> tìm · <Kbd size="sm">←↑↓→</Kbd> di chuyển · <Kbd size="sm">Enter</Kbd> chi tiết · <Kbd size="sm">Esc</Kbd> quay lại
				</Text>
			</Stack>
		</Flex>
	);
}
