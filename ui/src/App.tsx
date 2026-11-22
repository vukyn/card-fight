import { useEffect, useState } from "react";
import { DuelPage, ShopPage, StartPage } from "@/pages";
import { isShopHash, parseMatchHash } from "@/utils";

/** The match id in the hash; a malformed hash is cleared and shows the start screen. */
const hashId = () => {
	const id = parseMatchHash(location.hash);
	if (!id && location.hash && !isShopHash(location.hash)) history.replaceState(null, "", location.pathname + location.search);
	return id;
};

/** `#shop` shows the card shop, `#<matchId>` that match (a reload resumes it), no hash the start screen. */
export function App() {
	const [matchId, setMatchId] = useState(hashId);
	const [shop, setShop] = useState(() => isShopHash(location.hash));
	// Set by "Ván mới" after the player agreed to drop an unfinished match.
	const [force, setForce] = useState(false);

	useEffect(() => {
		const onHash = () => {
			setShop(isShopHash(location.hash));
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
			onStarted={(id) => {
				setForce(false);
				location.hash = encodeURIComponent(id);
			}}
		/>
	);
}
