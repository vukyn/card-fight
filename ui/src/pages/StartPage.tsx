"use client";

import { useEffect, useState } from "react";
import { ConfirmDialog, StartScreen, type DeckOption, type DeckSeat, type StartFocus } from "@/components/duel";
import { createMatch, getDecks, type CreateMatchRequest } from "@/apis";

export interface StartPageApi {
	getDecks: () => Promise<DeckOption[]>;
	createMatch: (request: CreateMatchRequest) => Promise<{ id: string } | { conflict: string }>;
}

export interface StartPageProps {
	/** The player already agreed to drop the unfinished match ("Ván mới"): start with `force`. */
	force?: boolean;
	/** A match was created; the app moves to it (`location.hash = id`). */
	onStarted: (id: string) => void;
	/** The `Cửa hàng` entry was chosen; the app moves to the shop (`location.hash = "shop"`). */
	onShop?: () => void;
	/** Swapped for fakes in stories. */
	api?: StartPageApi;
}

const REAL_API: StartPageApi = { getDecks, createMatch };

const message = (error: unknown) => (error instanceof Error ? error.message : String(error));

/** Deck choice and match creation; a 409 asks before stopping the unfinished match. */
export function StartPage({ force = false, onStarted, onShop, api = REAL_API }: StartPageProps) {
	const [decks, setDecks] = useState<DeckOption[]>([]);
	const [picked, setPicked] = useState<Record<DeckSeat, string>>({ human: "", agent: "" });
	const [focused, setFocused] = useState<StartFocus>("human");
	const [error, setError] = useState<string>();
	const [busy, setBusy] = useState(false);
	const [conflict, setConflict] = useState<string>();

	useEffect(() => {
		let alive = true;
		api.getDecks().then(
			(list) => {
				if (!alive) return;
				setDecks(list);
				// As the legacy client: your deck is the first, Claude's the last.
				setPicked({ human: list[0]?.key ?? "", agent: list[list.length - 1]?.key ?? "" });
			},
			(failure) => alive && setError(message(failure)),
		);
		return () => {
			alive = false;
		};
	}, [api]);

	const start = async (withForce: boolean) => {
		if (busy || !picked.human || !picked.agent) return;
		setBusy(true);
		setError(undefined);
		try {
			const result = await api.createMatch({ human_deck: picked.human, agent_deck: picked.agent, force: withForce });
			if ("conflict" in result) setConflict(result.conflict);
			else onStarted(result.id);
		} catch (failure) {
			setError(message(failure));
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
				error={error}
				busy={busy}
				onPick={(seat, key) => setPicked((previous) => ({ ...previous, [seat]: key }))}
				onFocusChange={setFocused}
				onStart={() => void start(force)}
				onShop={onShop}
			/>
			<ConfirmDialog
				open={conflict !== undefined}
				title="Ván trước chưa xong"
				body={`${conflict ?? ""}. Dừng ván/agent cũ và tạo ván mới? Xác nhận sẽ dừng agent và review đang chạy — bài học của ván trước sẽ không được lưu.`}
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
