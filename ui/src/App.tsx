import { lazy, Suspense, useEffect, useState, type ReactNode } from "react";
import { getMe, logout, setUnauthorizedHandler, type AuthUser } from "@/apis";
import { LoginPage } from "@/pages/LoginPage";
import { StartPage } from "@/pages/StartPage";
import { isCardsHash, isDecksHash, isSettingsHash, isShopHash, parseMatchHash } from "@/utils";

// The start screen ships in the entry chunk; every other page is its own chunk, fetched when first shown.
const DuelPage = lazy(() => import("@/pages/DuelPage").then((module) => ({ default: module.DuelPage })));
const ShopPage = lazy(() => import("@/pages/ShopPage").then((module) => ({ default: module.ShopPage })));
const CardsPage = lazy(() => import("@/pages/CardsPage").then((module) => ({ default: module.CardsPage })));
const DecksPage = lazy(() => import("@/pages/DecksPage").then((module) => ({ default: module.DecksPage })));
const SettingsPage = lazy(() => import("@/pages/SettingsPage").then((module) => ({ default: module.SettingsPage })));

/** The match id in the hash; a malformed hash is cleared and shows the start screen. */
const hashId = () => {
	const id = parseMatchHash(location.hash);
	if (!id && location.hash && !isShopHash(location.hash) && !isCardsHash(location.hash) && !isDecksHash(location.hash) && !isSettingsHash(location.hash)) history.replaceState(null, "", location.pathname + location.search);
	return id;
};

/** `#shop` shows the card shop, `#cards` the card catalogue, `#decks` the deck builder, `#settings` the settings, `#<matchId>` that match (a reload resumes it), no hash the start screen. */
export function App() {
	// undefined = still asking the server, null = no session.
	const [user, setUser] = useState<AuthUser | null | undefined>(undefined);

	useEffect(() => {
		let alive = true;
		getMe().then(
			(me) => alive && setUser(me),
			() => alive && setUser(null),
		);
		// Any API answering 401 later means the session is gone: back to the login screen.
		setUnauthorizedHandler(() => setUser(null));
		return () => {
			alive = false;
			setUnauthorizedHandler(null);
		};
	}, []);

	if (user === undefined) return null;
	if (user === null) return <LoginPage onDone={setUser} />;
	return (
		<Suspense fallback={null}>
			<Route
				username={user.username}
				onLogout={() => {
					// Logout always ends on the login screen on purpose, even when the call fails.
					void logout()
						.catch(() => undefined)
						.finally(() => setUser(null));
				}}
			/>
		</Suspense>
	);
}

function Route({ username, onLogout }: { username: string; onLogout: () => void }): ReactNode {
	const [matchId, setMatchId] = useState(hashId);
	const [shop, setShop] = useState(() => isShopHash(location.hash));
	const [cards, setCards] = useState(() => isCardsHash(location.hash));
	const [decks, setDecks] = useState(() => isDecksHash(location.hash));
	const [settings, setSettings] = useState(() => isSettingsHash(location.hash));
	// Set by "Ván mới" after the player agreed to drop an unfinished match.
	const [force, setForce] = useState(false);

	useEffect(() => {
		const onHash = () => {
			setShop(isShopHash(location.hash));
			setCards(isCardsHash(location.hash));
			setDecks(isDecksHash(location.hash));
			setSettings(isSettingsHash(location.hash));
			setMatchId(hashId());
		};
		window.addEventListener("hashchange", onHash);
		return () => window.removeEventListener("hashchange", onHash);
	}, []);

	if (shop) {
		return (
			<ShopPage
				onBack={() => {
					history.replaceState(null, "", location.pathname + location.search);
					setShop(false);
				}}
			/>
		);
	}
	if (cards) {
		return (
			<CardsPage
				onBack={() => {
					history.replaceState(null, "", location.pathname + location.search);
					setCards(false);
				}}
			/>
		);
	}
	if (decks) {
		return (
			<DecksPage
				username={username}
				onBack={() => {
					history.replaceState(null, "", location.pathname + location.search);
					setDecks(false);
				}}
			/>
		);
	}
	if (settings) {
		return (
			<SettingsPage
				onBack={() => {
					history.replaceState(null, "", location.pathname + location.search);
					setSettings(false);
				}}
			/>
		);
	}
	if (matchId) {
		return (
			<DuelPage
				key={matchId}
				matchId={matchId}
				onLeave={({ force: dropUnfinished }) => {
					// Leaving keeps the match running on the server until a new one replaces it.
					history.replaceState(null, "", location.pathname + location.search);
					setForce(dropUnfinished);
					setMatchId(undefined);
				}}
			/>
		);
	}
	return (
		<StartPage
			force={force}
			username={username}
			onLogout={onLogout}
			onShop={() => {
				location.hash = "shop";
			}}
			onCards={() => {
				location.hash = "cards";
			}}
			onDecks={() => {
				location.hash = "decks";
			}}
			onSettings={() => {
				location.hash = "settings";
			}}
			onStarted={(id) => {
				setForce(false);
				location.hash = encodeURIComponent(id);
			}}
		/>
	);
}
