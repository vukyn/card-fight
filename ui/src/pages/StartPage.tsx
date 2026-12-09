"use client";

import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { ConfirmDialog, StartScreen, type DeckOption, type DeckSeat, type StartFocus } from "@/components/duel";
import { HowToPlayDialog } from "@/components/help";
import { createMatch, getCards, getDecks, getKeywords, type ApiError, type CreateMatchRequest } from "@/apis";
import { errorText } from "@/i18n/errors";
import type { CardInfo, Keyword } from "@/types";

export interface StartPageApi {
	getDecks: () => Promise<DeckOption[]>;
	createMatch: (request: CreateMatchRequest) => Promise<{ id: string } | { conflict: ApiError }>;
	/** Lends the rules guide's example cards their art; without it they render art-less. */
	getCards?: () => Promise<Record<string, CardInfo>>;
	/** Names the keywords in the guide's effect examples; without it the effects show their body only. */
	getKeywords?: () => Promise<Keyword[]>;
}

export interface StartPageProps {
	/** The player already agreed to drop the unfinished match ("Ván mới"): start with `force`. */
	force?: boolean;
	/** A match was created; the app moves to it (`location.hash = id`). */
	onStarted: (id: string) => void;
	/** The `Cửa hàng` entry was chosen; the app moves to the shop (`location.hash = "shop"`). */
	onShop?: () => void;
	/** The `Tra cứu bài` entry was chosen; the app moves to the catalogue (`location.hash = "cards"`). */
	onCards?: () => void;
	/** The `Bộ deck` entry was chosen; the app moves to the deck builder (`location.hash = "decks"`). */
	onDecks?: () => void;
	/** The `Cài đặt` entry was chosen; the app moves to the settings page (`location.hash = "settings"`). */
	onSettings?: () => void;
	/** The signed-in name, shown on the start screen. */
	username?: string;
	/** `Đăng xuất` was chosen; the app ends the session. */
	onLogout?: () => void;
	/** Swapped for fakes in stories. */
	api?: StartPageApi;
}

const REAL_API: StartPageApi = { getDecks, createMatch, getCards, getKeywords };

/** Deck choice and match creation; a 409 asks before stopping the unfinished match. */
export function StartPage({ force = false, onStarted, onShop, onCards, onDecks, onSettings, username, onLogout, api = REAL_API }: StartPageProps) {
	useTranslation();
	const [decks, setDecks] = useState<DeckOption[]>([]);
	const [picked, setPicked] = useState<Record<DeckSeat, string>>({ human: "", agent: "" });
	const [focused, setFocused] = useState<StartFocus>("human");
	const [error, setError] = useState<unknown>();
	const [busy, setBusy] = useState(false);
	const [conflict, setConflict] = useState<ApiError>();
	const [help, setHelp] = useState(false);
	const [catalog, setCatalog] = useState<Record<string, CardInfo>>();
	const [keywords, setKeywords] = useState<Keyword[]>();

	useEffect(() => {
		let alive = true;
		api.getDecks().then(
			(list) => {
				if (!alive) return;
				setDecks(list);
				// As the legacy client: your deck is the first, Claude's the last shipped one (Claude never plays an account deck).
				const shipped = list.filter((deck) => !deck.mine);
				setPicked({ human: list[0]?.key ?? "", agent: shipped[shipped.length - 1]?.key ?? "" });
			},
			(failure) => alive && setError(failure),
		);
		return () => {
			alive = false;
		};
	}, [api]);

	// The catalogue only lends art to the guide, so it is fetched the first time the guide opens
	// and a failure leaves the cards art-less.
	useEffect(() => {
		if (!help || catalog || !api.getCards) return;
		let alive = true;
		api.getCards().then((cards) => alive && setCatalog(cards), () => undefined);
		return () => {
			alive = false;
		};
	}, [help, catalog, api]);

	useEffect(() => {
		if (!help || keywords || !api.getKeywords) return;
		let alive = true;
		api.getKeywords().then((list) => alive && setKeywords(list), () => undefined);
		return () => {
			alive = false;
		};
	}, [help, keywords, api]);

	const start = async (withForce: boolean) => {
		if (busy || !picked.human || !picked.agent) return;
		setBusy(true);
		setError(undefined);
		try {
			const result = await api.createMatch({ human_deck: picked.human, agent_deck: picked.agent, force: withForce });
			if ("conflict" in result) setConflict(result.conflict);
			else onStarted(result.id);
		} catch (failure) {
			setError(failure);
		} finally {
			setBusy(false);
		}
	};

	return (
		<>
			<StartScreen
				decks={decks}
				humanDeck={picked.human}
				agentDeck={picked.agent}
				focused={focused}
				error={error === undefined ? undefined : errorText(error)}
				busy={busy}
				onPick={(seat, key) => setPicked((previous) => ({ ...previous, [seat]: key }))}
				onFocusChange={setFocused}
				onStart={() => void start(force)}
				onShop={onShop}
				onCards={onCards}
				onDecks={onDecks}
				onSettings={onSettings}
				onHelp={() => setHelp(true)}
				username={username}
				onLogout={onLogout}
			/>
			<HowToPlayDialog open={help} onClose={() => setHelp(false)} catalog={catalog} keywords={keywords} />
			<ConfirmDialog
				open={conflict !== undefined}
				title="Ván trước chưa xong"
				body={`${conflict ? errorText(conflict) : ""}. Dừng ván/agent cũ và tạo ván mới? Xác nhận sẽ dừng agent và review đang chạy — bài học của ván trước sẽ không được lưu.`}
				confirmLabel="Dừng và tạo ván mới"
				onConfirm={() => {
					setConflict(undefined);
					void start(true);
				}}
				onCancel={() => setConflict(undefined)}
			/>
		</>
	);
}
