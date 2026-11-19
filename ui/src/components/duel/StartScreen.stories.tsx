import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, within } from "storybook/test";
import { StartScreen, type DeckOption } from "@/components/duel";

/** Decks as GET /api/decks returns them (data/decks/*.yaml), sorted by key. */
const DECKS: DeckOption[] = [
	{ key: "aggro", name: "Aggro" },
	{ key: "balanced", name: "Balanced" },
];

const meta = {
	title: "Duel/StartScreen",
	component: StartScreen,
	args: { decks: DECKS, humanDeck: "balanced", agentDeck: "aggro", focused: "human" },
} satisfies Meta<typeof StartScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

/** First paint: the cursor on your deck. */
export const Default: Story = {
	play: async ({ canvasElement }) => {
		const mine = within(canvasElement).getByRole("radiogroup", { name: "Deck của bạn" });
		const chosen = within(mine).getByRole("radio", { checked: true });
		// Shows the deck's name, selected by its key.
		await expect(chosen).toHaveTextContent("Balanced");
		await expect(chosen).toHaveAttribute("data-deck", "balanced");
	},
};

export const FocusAgentDeck: Story = { args: { focused: "agent" } };

export const FocusStart: Story = { args: { focused: "start" } };

/** Several decks wrap onto a second row instead of overflowing. */
export const ManyDecks: Story = {
	args: {
		decks: [
			...DECKS,
			{ key: "control", name: "Control" },
			{ key: "dragons", name: "Rồng Lửa Phương Bắc" },
			{ key: "swarm", name: "Swarm" },
		],
		humanDeck: "control",
		agentDeck: "dragons",
	},
};

/** The server refused the match (e.g. one is still running). */
export const StartError: Story = {
	args: { focused: "start", error: "Một ván khác đang chạy. Dừng ván đó trước khi tạo ván mới." },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("alert")).toHaveTextContent("Một ván khác đang chạy");
	},
};
