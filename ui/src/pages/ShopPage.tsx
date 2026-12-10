"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Heading, HStack, Kbd, Stack, Text } from "@chakra-ui/react";
import { LuInfo } from "react-icons/lu";
import { ComingSoonBadge, PackDetailDialog, PackOpening, PackShelf } from "@/components/shop";
import { useLocale } from "@/hooks";
import { errorText } from "@/i18n/errors";
import { localName, packShowcase, wrapIndex, type Lang } from "@/utils";
import { getCards, getCollection, getFactions, getKeywords, getPacks, getTags, openPack } from "@/apis";
import type { CardInfo, Collection, Faction, Keyword, PackInfo, PackOpenResult, PackPull, Tag } from "@/types";

export interface ShopPageApi {
	getPacks: () => Promise<PackInfo[]>;
	/** The card catalogue, for names and art; when absent or failing, cards show their ids. */
	getCards?: () => Promise<Record<string, CardInfo>>;
	/** Effect keywords for the card detail; when absent or failing, effects show their body only. */
	getKeywords?: () => Promise<Keyword[]>;
	getFactions?: () => Promise<Faction[]>;
	/** Tags for the detail's `Nhóm` line; when absent or failing the line is skipped. */
	getTags?: () => Promise<Tag[]>;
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

const REAL_API: ShopPageApi = { getPacks, getCards, getKeywords, getFactions, getTags, openPack, getCollection };

type Load = { state: "loading" } | { state: "error"; error: unknown } | { state: "ready"; packs: PackInfo[] };

/**
 * The shop: the packs on a shelf (the selected one large, its best cards fanned out behind it), its
 * name, price and `Mở gói`; the odds and the card list wait in a details dialog (`Chi tiết`, `I`).
 */
export function ShopPage({ onBack, renderOpening, api = REAL_API }: ShopPageProps) {
	const { t, i18n } = useTranslation();
	const [load, setLoad] = useState<Load>({ state: "loading" });
	const [attempt, setAttempt] = useState(0);
	const [selectedId, setSelectedId] = useState<string>();
	const [opening, setOpening] = useState(false);
	const [detailOpen, setDetailOpen] = useState(false);
	const [rawCatalog, setCatalog] = useState<Record<string, CardInfo>>({});
	const [rawKeywords, setKeywords] = useState<Keyword[]>();
	const [rawFactions, setFactions] = useState<Faction[]>();
	const [rawTags, setTags] = useState<Tag[]>();
	const [balance, setBalance] = useState<number>();
	// Names, texts, keywords and factions follow the language settings.
	const { keywords, factions, tags, cards: catalog } = useLocale(rawCatalog, rawKeywords, rawFactions, undefined, rawTags);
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
		// Optional: a failure leaves the detail without its `Nhóm` line.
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
				(failure) => alive && setLoad({ state: "error", error: failure }),
			);
		return () => {
			alive = false;
		};
	}, [attempt]);

	const packs = load.state === "ready" ? load.packs : [];
	const index = Math.max(0, packs.findIndex((pack) => pack.id === selectedId));
	const selected = packs[index];
	const showcase = useMemo(() => (selected ? packShowcase(selected, catalog) : []), [selected, catalog]);
	const short = selected && balance !== undefined ? selected.price - balance : 0;
	const canOpen = !!selected && short <= 0 && !selected.coming_soon;

	// The shop's keys: ←/→ change the pack (wrapping), ↑/↓ and PageUp/PageDown scroll the page, Enter opens
	// the pack, I shows its details, Esc leaves.
	// While a pack is opening, the opening owns the keys; while the details are open, the dialog does.
	// Refreshed after every render, so the listener below reads the latest values without re-binding.
	const keys = useRef({ packs, index, canOpen, onBack });
	useEffect(() => {
		keys.current = { packs, index, canOpen, onBack };
	});
	useEffect(() => {
		if (opening || detailOpen) return;
		const onKey = (event: KeyboardEvent) => {
			const { packs: list, index: at, canOpen: open, onBack: back } = keys.current;
			const target = event.target instanceof HTMLElement ? event.target : null;
			// Typing in a field never acts; Enter on a button or link keeps its own click.
			if (target?.closest("input, textarea, select, [contenteditable='true']")) return;
			const native = !!target?.closest("button, a, [data-native-keys]");
			switch (event.key) {
				case "Escape":
					// A held Esc from the opening's `Về shop` must not also leave the shop.
					if (!event.repeat) back();
					return;
				case "ArrowLeft":
				case "ArrowRight":
					if (list.length < 2) return;
					event.preventDefault();
					setSelectedId(list[wrapIndex(at + (event.key === "ArrowLeft" ? -1 : 1), list.length)].id);
					return;
				case "ArrowUp":
				case "ArrowDown":
				case "PageUp":
				case "PageDown": {
					// Scrolled here so a short window reaches the info and buttons from the keyboard alone, wherever focus is.
					event.preventDefault();
					const page = event.key.startsWith("Page") ? window.innerHeight * 0.9 : 80;
					window.scrollBy({ top: event.key === "ArrowUp" || event.key === "PageUp" ? -page : page, behavior: "smooth" });
					return;
				}
				case "Enter":
					if (native || event.repeat || !open) return;
					event.preventDefault();
					setOpening(true);
					return;
				case "i":
				case "I":
					if (event.repeat || !list.length) return;
					event.preventDefault();
					setDetailOpen(true);
					return;
			}
		};
		window.addEventListener("keydown", onKey);
		return () => window.removeEventListener("keydown", onKey);
	}, [opening, detailOpen]);

	if (opening && selected) {
		const back = () => setOpening(false);
		if (renderOpening) return <>{renderOpening(selected, back)}</>;
		return (
			<PackOpening
				pack={selected}
				catalog={catalog}
				keywords={keywords}
				factions={factions}
				tags={tags}
				onBack={back}
				open={api.openPack}
				onOpened={setBalance}
				canOpenAgain={balance === undefined || balance >= selected.price}
			/>
		);
	}

	return (
		<Flex
			as="main"
			aria-label={t("shop.title")}
			minH="100dvh"
			direction="column"
			align="center"
			gap="6"
			px="4"
			pt="8"
			pb="6"
			color="panel.fg"
			bg="radial-gradient(ellipse 620px 420px at 50% 38%, rgba(255, 210, 63, 0.08), transparent 70%), #0b0c11"
		>
			<HStack justify="space-between" w="full" maxW="6xl" wrap="wrap" gap="4">
				<Heading as="h1" size="2xl" fontWeight="800">
					{t("shop.title")}
				</Heading>
				<HStack gap="3" wrap="wrap">
					{balance !== undefined && (
						<HStack
							aria-label={t("shop.balanceAria", { balance })}
							role="status"
							gap="2"
							h="11"
							px="4"
							rounded="full"
							bg="panel.bg"
							borderWidth="1px"
							borderColor={short > 0 ? "stat.atk" : "table.zoneLine"}
						>
							<Coin size={18} />
							<Text as="span" fontWeight="800">
								{balance}
							</Text>
							<Text as="span" fontSize="sm" color="panel.muted">
								{t("shop.gold")}
							</Text>
						</HStack>
					)}
					<Button variant="outline" h="11" borderColor="table.zoneLine" onClick={onBack}>
						{t("common.backHome")}
					</Button>
				</HStack>
			</HStack>

			{load.state === "loading" && (
				<Text role="status" color="panel.muted" mt="16">
					{t("shop.loading")}
				</Text>
			)}
			{load.state === "error" && (
				<Box role="alert" mt="16" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
					<Text fontSize="sm" color="stat.atk" fontWeight="600">
						{t("shop.loadFailed")}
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
						{t("common.retry")}
					</Button>
				</Box>
			)}
			{load.state === "ready" && packs.length === 0 && (
				<Text color="panel.muted" mt="16">
					{t("shop.empty")}
				</Text>
			)}

			{selected && (
				<>
					<PackShelf packs={packs} index={index} onIndex={(at) => setSelectedId(packs[at].id)} showcase={showcase} />

					<Stack as="section" aria-label={t("shop.selectedAria")} align="center" gap="3" textAlign="center">
						<HStack gap="2.5">
							<Text as="span" px="2.5" py="0.5" rounded="full" borderWidth="1px" borderColor="cardBack.edge" color="cardBack.edge" fontSize="xs" fontWeight="800" letterSpacing="widest">
								{selected.series.code}
							</Text>
							<Text as="span" fontSize="sm" color="panel.muted">
								{selected.series.name}
							</Text>
						</HStack>
						<Heading as="h2" size="3xl" fontWeight="800">
							{localName(selected, i18n.language as Lang)}
						</Heading>
						{selected.coming_soon && <ComingSoonBadge />}
						<Text color="panel.muted">{t("shop.perPack", { size: selected.size })}</Text>
						<HStack aria-label={t("shop.priceAria", { price: selected.price })} gap="2" align="center">
							<Coin size={26} />
							<Text as="span" fontSize="4xl" fontWeight="800" color={canOpen ? "cursor.ring" : "panel.muted"} lineHeight="1">
								{selected.price}
							</Text>
							<Text as="span" color="panel.muted">
								{t("shop.gold")}
							</Text>
						</HStack>
						<HStack gap="3" wrap="wrap" justify="center" mt="1">
							<Button
								size="xl"
								px="7"
								bg="cursor.ring"
								color="cursor.ink"
								fontWeight="800"
								_hover={{ filter: "brightness(1.06)" }}
								disabled={!canOpen}
								onClick={() => setOpening(true)}
							>
								{t("shop.open")}
							</Button>
							<Button size="xl" variant="outline" borderColor="table.zoneLine" onClick={() => setDetailOpen(true)}>
								<LuInfo /> {t("shop.details")}
							</Button>
						</HStack>
					</Stack>

					<PackDetailDialog pack={selected} open={detailOpen} onClose={() => setDetailOpen(false)} names={names} catalog={catalog} />
				</>
			)}

			<HStack mt="auto" gap="5" wrap="wrap" justify="center" fontSize="xs" color="panel.muted">
				<Text as="span">
					<Kbd size="sm">←</Kbd> <Kbd size="sm">→</Kbd> {t("shop.keyPick")}
				</Text>
				<Text as="span">
					<Kbd size="sm">Enter</Kbd> {t("shop.keyOpen")}
				</Text>
				<Text as="span">
					<Kbd size="sm">↑</Kbd> <Kbd size="sm">↓</Kbd> {t("shop.keyScroll")}
				</Text>
				<Text as="span">
					<Kbd size="sm">I</Kbd> {t("shop.keyDetails")}
				</Text>
				<Text as="span">
					<Kbd size="sm">Esc</Kbd> {t("shop.keyBack")}
				</Text>
			</HStack>
		</Flex>
	);
}

/** The gold coin beside every amount. */
function Coin({ size }: { size: number }) {
	return (
		<svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
			<circle cx="12" cy="12" r="9" fill="#f2b705" />
			<circle cx="12" cy="12" r="6" fill="none" stroke="#8a6500" strokeWidth="1.6" />
		</svg>
	);
}
