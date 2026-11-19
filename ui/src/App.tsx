import { useEffect, useState } from "react";
import { DuelPage, StartPage } from "@/pages";

const hashId = () => decodeURIComponent(location.hash.slice(1)) || undefined;

/** `#<matchId>` shows that match (a reload resumes it), no hash shows the start screen. */
export function App() {
	const [matchId, setMatchId] = useState(hashId);
	// Set by "Ván mới" after the player agreed to drop an unfinished match.
	const [force, setForce] = useState(false);

	useEffect(() => {
		const onHash = () => setMatchId(hashId());
		window.addEventListener("hashchange", onHash);
		return () => window.removeEventListener("hashchange", onHash);
	}, []);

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
			onStarted={(id) => {
				setForce(false);
				location.hash = encodeURIComponent(id);
			}}
		/>
	);
}
