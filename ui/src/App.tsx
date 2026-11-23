import { useEffect, useState } from "react";
import { CardsPage, DuelPage, ShopPage, StartPage } from "@/pages";
import { isCardsHash, isShopHash, parseMatchHash } from "@/utils";

/** The match id in the hash; a malformed hash is cleared and shows the start screen. */
const hashId = () => {
	const id = parseMatchHash(location.hash);
	if (!id && location.hash && !isShopHash(location.hash) && !isCardsHash(location.hash)) history.replaceState(null, "", location.pathname + location.search);
	return id;
};

/** `#shop` shows the card shop, `#cards` the card catalogue, `#<matchId>` that match (a reload resumes it), no hash the start screen. */
export function App() {
	const [matchId, setMatchId] = useState(hashId);
	const [shop, setShop] = useState(() => isShopHash(location.hash));
	const [cards, setCards] = useState(() => isCardsHash(location.hash));
	// Set by "Ván mới" after the player agreed to drop an unfinished match.
	const [force, setForce] = useState(false);

	useEffect(() => {
		const onHash = () => {
			setShop(isShopHash(location.hash));
			setCards(isCardsHash(location.hash));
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
			onShop={() => {
				location.hash = "shop";
			}}
			onCards={() => {
				location.hash = "cards";
			}}
			onStarted={(id) => {
				setForce(false);
				location.hash = encodeURIComponent(id);
			}}
		/>
	);
}
