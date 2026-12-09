"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Heading, HStack, Stack, Text } from "@chakra-ui/react";
import { DeckEditor, DeckList } from "@/components/decks";
import { ConfirmDialog } from "@/components/duel";
import { createMyDeck, deleteMyDeck, getCards, getCollection, getFactions, getKeywords, getTags, getMyDeck, getMyDecks, updateMyDeck } from "@/apis";
import { isTyping, useLocale } from "@/hooks";
import { errorText } from "@/i18n/errors";
import { clearDeckDraft, deckDraftKey, ownedCounts, searchableCatalog, type OwnedCounts } from "@/utils";
import type { CardInfo, Collection, Faction, Keyword, Tag, MyDeck, MyDeckSummary, SaveDeckRequest } from "@/types";

export interface DecksPageApi {
	getCards: () => Promise<Record<string, CardInfo>>;
	/** Effect keywords for the detail; when absent or failing, effects show their body only. */
	getKeywords?: () => Promise<Keyword[]>;
	/** Factions for the filter; when absent or failing, the filter offers only `Tất cả`. */
	getFactions?: () => Promise<Faction[]>;
	/** Tags for the detail's `Nhóm` line; when absent or failing the ids show. */
	getTags?: () => Promise<Tag[]>;
	getCollection: () => Promise<Collection>;
	getMyDecks: () => Promise<MyDeckSummary[]>;
	getMyDeck: (id: number) => Promise<MyDeck>;
	createMyDeck: (deck: SaveDeckRequest) => Promise<{ id: number }>;
	updateMyDeck: (id: number, deck: SaveDeckRequest) => Promise<{ id: number }>;
	deleteMyDeck: (id: number) => Promise<void>;
}

export interface DecksPageProps {
	/** Back to the start screen (`Về màn hình chính`, or `Esc` on the list). */
	onBack: () => void;
	/** The signed-in name: the editor keeps unsaved changes as a draft under it. */
	username?: string;
	/** Swapped for a fake in stories. Read once per load, so an inline object does not refetch. */
	api?: DecksPageApi;
	/** Stories only: where editor drafts live (defaults to `localStorage`). */
	draftStorage?: Storage;
}

const REAL_API: DecksPageApi = { getCards, getKeywords, getFactions, getTags, getCollection, getMyDecks, getMyDeck, createMyDeck, updateMyDeck, deleteMyDeck };

type Load = { state: "loading" } | { state: "error"; error: unknown } | { state: "ready"; decks: MyDeckSummary[]; cards: Record<string, CardInfo>; owned: OwnedCounts };
const NO_CARDS: Record<string, CardInfo> = {};

type View = { kind: "list" } | { kind: "opening"; id: number } | { kind: "edit"; deck?: MyDeck };

/** `Bộ deck`: the account's decks, and the editor for a new or an existing one. */
export function DecksPage({ onBack, username, api = REAL_API, draftStorage }: DecksPageProps) {
	const { t } = useTranslation();
	const [load, setLoad] = useState<Load>({ state: "loading" });
	const [attempt, setAttempt] = useState(0);
	const [rawKeywords, setKeywords] = useState<Keyword[]>();
	const [rawFactions, setFactions] = useState<Faction[]>();
	const [rawTags, setTags] = useState<Tag[]>();
	const [view, setView] = useState<View>({ kind: "list" });
	const [deleting, setDeleting] = useState<MyDeckSummary>();
	const [error, setError] = useState<unknown>();
	// The latest api, read by the loads below: an `api` object rebuilt on every render must not refetch.
	const apiRef = useRef(api);
	useEffect(() => {
		apiRef.current = api;
	});

	// The editor needs the catalogue and the collection, so the page loads all three together.
	useEffect(() => {
		let alive = true;
		Promise.resolve()
			.then(() => Promise.all([apiRef.current.getMyDecks(), apiRef.current.getCards(), apiRef.current.getCollection()]))
			.then(
				([decks, cards, collection]) =>
					alive &&
					setLoad({
						state: "ready",
						decks: Array.isArray(decks) ? decks : [],
						cards: cards ?? {},
						owned: ownedCounts(Array.isArray(collection?.cards) ? collection.cards : []),
					}),
				(failure) => alive && setLoad({ state: "error", error: failure }),
			);
		return () => {
			alive = false;
		};
	}, [attempt]);

	useEffect(() => {
		let alive = true;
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

	// The editor draws the catalogue in the language settings; its search still finds a card by its English name.
	const rawCards = load.state === "ready" ? load.cards : NO_CARDS;
	const { keywords, factions, tags, cards: shownCards } = useLocale(rawCards, rawKeywords, rawFactions, undefined, rawTags);
	const cards = useMemo(() => searchableCatalog(shownCards, rawCards), [shownCards, rawCards]);

	const nameOf = (id: string) => (cards[id] && !cards[id].token ? cards[id].name : id);

	const refreshList = () => {
		apiRef.current.getMyDecks().then(
			(decks) => setLoad((current) => (current.state === "ready" ? { ...current, decks: Array.isArray(decks) ? decks : [] } : current)),
			(failure) => setError(failure),
		);
	};

	const open = (deck: MyDeckSummary) => {
		setError(undefined);
		setView({ kind: "opening", id: deck.id });
		apiRef.current.getMyDeck(deck.id).then(
			(full) => setView((current) => (current.kind === "opening" && current.id === deck.id ? { kind: "edit", deck: full } : current)),
			(failure) => {
				setView({ kind: "list" });
				setError(failure);
			},
		);
	};

	const confirmDelete = async (deck: MyDeckSummary) => {
		setDeleting(undefined);
		setError(undefined);
		try {
			await apiRef.current.deleteMyDeck(deck.id);
			// A draft of a deleted deck would come back if the id were ever reused; storage failures are ignored inside.
			if (username !== undefined) clearDeckDraft(deckDraftKey(username, deck.id), draftStorage);
		} catch (failure) {
			setError(failure);
		}
		refreshList();
	};

	// On the list, Esc leaves the page; the editor has its own keys and dialogs keep theirs.
	const onList = load.state !== "ready" || view.kind === "list";
	const listKeys = useRef({ onList, dialog: deleting !== undefined, onBack });
	useEffect(() => {
		listKeys.current = { onList, dialog: deleting !== undefined, onBack };
	});
	useEffect(() => {
		const onKeyDown = (e: KeyboardEvent) => {
			const { onList: active, dialog, onBack: back } = listKeys.current;
			if (e.key !== "Escape" || e.repeat || e.defaultPrevented || !active || dialog || isTyping(e.target)) return;
			back();
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, []);

	return (
		<Flex as="main" aria-label={t("decks.title")} minH="100dvh" justify="center" px="4" py="8" color="panel.fg">
			<Stack gap="5" w="full" maxW={view.kind === "edit" ? "8xl" : "3xl"}>
				<HStack justify="space-between" data-native-keys>
					<Heading as="h1" size="2xl" fontWeight="800">
						{t("decks.title")}
					</Heading>
					<Button variant="outline" onClick={onBack}>
						{t("common.backHome")}
					</Button>
				</HStack>

				{load.state === "loading" && (
					<Text role="status" color="panel.muted">
						{t("decks.loading")}
					</Text>
				)}
				{load.state === "error" && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk" fontWeight="600">
							{t("decks.loadFailed")}
						</Text>
						<Text fontSize="sm" mb="2">
							{errorText(load.error, nameOf)}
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

				{error !== undefined && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="stat.atk">
							{errorText(error, nameOf)}
						</Text>
					</Box>
				)}

				{load.state === "ready" && view.kind === "list" && (
					<DeckList
						decks={load.decks}
						onCreate={() => {
							setError(undefined);
							setView({ kind: "edit" });
						}}
						onEdit={open}
						onDelete={setDeleting}
					/>
				)}
				{load.state === "ready" && view.kind === "opening" && (
					<Text role="status" color="panel.muted">
						{t("decks.opening")}
					</Text>
				)}
				{load.state === "ready" && view.kind === "edit" && (
					<DeckEditor
						key={view.deck?.id ?? "new"}
						cards={cards}
						owned={load.owned}
						keywords={keywords}
						factions={factions}
						tags={tags}
						deck={view.deck}
						draftOwner={username}
						storage={draftStorage}
						onSave={(body, id) => (id === undefined ? apiRef.current.createMyDeck(body) : apiRef.current.updateMyDeck(id, body))}
						onLeave={() => {
							setView({ kind: "list" });
							refreshList();
						}}
					/>
				)}

				<ConfirmDialog
					open={deleting !== undefined}
					title={t("decks.deleteTitle", { name: deleting?.name ?? "" })}
					body={t("decks.deleteBody")}
					confirmLabel={t("decks.delete")}
					onConfirm={() => deleting && void confirmDelete(deleting)}
					onCancel={() => setDeleting(undefined)}
				/>
			</Stack>
		</Flex>
	);
}
