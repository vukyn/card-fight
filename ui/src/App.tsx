import { StartScreen } from "@/components/duel";

// Static shell until phase 2 wires the data layer: the duel screens are reviewed in Storybook.
export function App() {
	return (
		<StartScreen
			decks={[
				{ key: "aggro", name: "Aggro" },
				{ key: "balanced", name: "Balanced" },
			]}
			humanDeck="balanced"
			agentDeck="aggro"
			focused="start"
		/>
	);
}
