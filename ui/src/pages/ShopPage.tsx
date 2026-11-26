"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { OddsTable, PackCardList, PackOpening, PackTile } from "@/components/shop";
import { getCards, getCollection, getFactions, getKeywords, getPacks, openPack } from "@/apis";
import type { CardInfo, Collection, Faction, Keyword, PackInfo, PackOpenResult, PackPull } from "@/types";

export interface ShopPageApi {
	getPacks: () => Promise<PackInfo[]>;
	/** The card catalogue, for names and art; when absent or failing, cards show their ids. */
	getCards?: () => Promise<Record<string, CardInfo>>;
	/** Effect keywords for the card detail; when absent or failing, effects show their body only. */
	getKeywords?: () => Promise<Keyword[]>;
	getFactions?: () => Promise<Faction[]>;
	/** Opens a pack on the server; absent: the real `openPack`. */
	openPack?: (id: string) => Promise<PackOpenResult | PackPull[]>;
	/** The account's wallet; its balance shows beside the price. When absent or failing, no balance shows. */
	getCollection?: () => Promise<Collection>;
}

export interface ShopPageProps {
	/** Back to the start screen (`Về màn hình chính`, or `Esc`). */
	onBack: () => void;
	/**
	 * The opening of the selected pack, shown after `Mở gói`; `back` returns to the shop.
	 * Absent: `PackOpening`.
	 */
	renderOpening?: (pack: PackInfo, back: () => void) => ReactNode;
	/** Swapped for a fake in stories. Read once per load, so an inline object does not refetch. */
	api?: ShopPageApi;
}

const REAL_API: ShopPageApi = { getPacks, getCards, getKeywords, getFactions, openPack, getCollection };

const message = (error: unknown) => (error instanceof Error ? error.message : String(error));

type Load = { state: "loading" } | { state: "error"; message: string } | { state: "ready"; packs: PackInfo[] };

/** The shop: one tile per pack; the selected pack shows its published odds, its cards and `Mở gói`. */
export function ShopPage({ onBack, renderOpening, api = REAL_API }: ShopPageProps) {
	const [load, setLoad] = useState<Load>({ state: "loading" });
	const [attempt, setAttempt] = useState(0);
	const [selectedId, setSelectedId] = useState<string>();
	const [opening, setOpening] = useState(false);
	const [catalog, setCatalog] = useState<Record<string, CardInfo>>({});
	const [keywords, setKeywords] = useState<Keyword[]>();
	const [factions, setFactions] = useState<Faction[]>();
	const [balance, setBalance] = useState<number>();
	const names = useMemo(() => Object.fromEntries(Object.values(catalog).map((card) => [card.id, card.name])), [catalog]);
	// The latest api, read by the loads below: an `api` object rebuilt on every render must not refetch.
	const apiRef = useRef(api);
	useEffect(() => {
		apiRef.current = api;
	});

	useEffect(() => {
		let alive = true;
		// The catalogue is optional: a missing, throwing or malformed one leaves ids as names and no art.
		Promise.resolve()
			.then(() => apiRef.current.getCards?.())
			.then(
				(catalogue) => {
					if (!alive || typeof catalogue !== "object" || catalogue === null) return;
					const cards = Object.values(catalogue).filter((card): card is CardInfo => !!card && typeof card.id === "string");
					setCatalog(Object.fromEntries(cards.map((card) => [card.id, card])));
				},
				() => undefined,
			);
		return () => {
			alive = false;
		};
	}, []);

	useEffect(() => {
		let alive = true;
		// Optional like the catalogue: a failure leaves effects without chips.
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
		// Optional: a failure leaves the detail's `Phe` line with the faction id.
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
		// Optional: the balance only gates the button; the server still refuses an open it cannot pay.
		Promise.resolve()
			.then(() => apiRef.current.getCollection?.())
			.then(
				(collection) => alive && typeof collection?.balance === "number" && setBalance((current) => current ?? collection.balance),
				() => undefined,
			);
		return () => {
			alive = false;
		};
	}, []);

	useEffect(() => {
		let alive = true;
		Promise.resolve()
			.then(() => apiRef.current.getPacks())
			.then(
				(packs) => alive && setLoad({ state: "ready", packs }),
				(failure) => alive && setLoad({ state: "error", message: message(failure) }),
			);
		return () => {
			alive = false;
		};
	}, [attempt]);

	const packs = load.state === "ready" ? load.packs : [];
	const selected = packs.find((pack) => pack.id === selectedId) ?? packs[0];

	// Esc leaves the shop; while a pack is opening, the opening owns Esc.
	useEffect(() => {
		if (opening) return;
		const onKey = (event: KeyboardEvent) => {
			// A held Esc from the opening's `Về shop` must not also leave the shop.
			if (event.key === "Escape" && !event.repeat) onBack();
		};
		window.addEventListener("keydown", onKey);
		return () => window.removeEventListener("keydown", onKey);
	}, [opening, onBack]);

	if (opening && selected) {
		const back = () => setOpening(false);
		if (renderOpening) return <>{renderOpening(selected, back)}</>;
		return (
			<PackOpening
				pack={selected}
				catalog={catalog}
				keywords={keywords}
				factions={factions}
				onBack={back}
				open={api.openPack}
				onOpened={setBalance}
				canOpenAgain={balance === undefined || balance >= selected.price}
			/>
		);
	}

	return (
		<Flex as="main" aria-label="Cửa hàng" minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="6" w="full" maxW="4xl">
				<HStack justify="space-between">
					<Heading as="h1" size="2xl" fontWeight="800">
						Cửa hàng
					</Heading>
					<Button variant="outline" onClick={onBack}>
						Về màn hình chính
					</Button>
				</HStack>

				{load.state === "loading" && (
					<Text role="status" color="panel.muted">
						Đang tải gói bài…
					</Text>
				)}
				{load.state === "error" && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							Không tải được gói bài
						</Text>
						<Text fontSize="sm" mb="2">
							{load.message}
						</Text>
						<Button size="sm" onClick={() => {
							setLoad({ state: "loading" });
							setAttempt((count) => count + 1);
						}}>
							Thử lại
						</Button>
					</Box>
				)}
				{load.state === "ready" && packs.length === 0 && <Text color="panel.muted">Chưa có gói bài nào.</Text>}

				{selected && (
					<>
						<HStack gap="4" wrap="wrap" role="group" aria-label="Các gói bài">
							{packs.map((pack) => (
								<PackTile
									key={pack.id}
									pack={pack}
									selected={pack.id === selected.id}
									onSelect={() => setSelectedId(pack.id)}
									onOpen={() => {
										setSelectedId(pack.id);
										setOpening(true);
									}}
								/>
							))}
						</HStack>

						<Stack gap="4" p="5" rounded="xl" bg="panel.bg" borderWidth="1px" borderColor="table.zoneLine">
							<Heading as="h2" size="lg">
								{selected.name}
							</Heading>
							<Text fontSize="sm" color="panel.muted">
								{selected.series.name} ({selected.series.code}) · {selected.size} lá mỗi gói
							</Text>
							<HStack gap="6" fontWeight="700">
								<Text>Giá: {selected.price} vàng</Text>
								{balance !== undefined && <Text>Số dư: {balance} vàng</Text>}
							</HStack>
							<Flex gap="8" wrap="wrap">
								<Box flex="1" minW="56">
									<OddsTable pack={selected} />
								</Box>
								<Box flex="1" minW="56">
									<PackCardList cards={selected.cards} names={names} />
								</Box>
							</Flex>
							<Button alignSelf="start" size="lg" bg="cursor.ring" color="cursor.ink" fontWeight="700" _hover={{ bg: "cursor.ring" }} disabled={balance !== undefined && balance < selected.price} onClick={() => setOpening(true)}>
								Mở gói
							</Button>
						</Stack>
					</>
				)}

				<Text fontSize="xs" color="panel.muted">
					<Kbd size="sm">Tab</Kbd> chọn gói · <Kbd size="sm">Enter</Kbd> mở gói · <Kbd size="sm">Esc</Kbd> về màn hình chính
				</Text>
			</Stack>
		</Flex>
	);
}
