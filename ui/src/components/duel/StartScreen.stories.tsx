import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, within } from "storybook/test";
import { StartScreen } from "@/components/duel";

const meta = {
	title: "Duel/StartScreen",
	component: StartScreen,
	args: { decks: ["aggro", "balanced"], humanDeck: "balanced", agentDeck: "aggro", focused: "human" },
} satisfies Meta<typeof StartScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

/** First paint: the cursor on your deck. */
export const Default: Story = {
	play: async ({ canvasElement }) => {
		const mine = within(canvasElement).getByRole("radiogroup", { name: "Deck của bạn" });
		await expect(within(mine).getByRole("radio", { checked: true })).toHaveTextContent("balanced");
	},
};

export const FocusAgentDeck: Story = { args: { focused: "agent" } };

export const FocusStart: Story = { args: { focused: "start" } };

/** Several decks wrap onto a second row instead of overflowing. */
export const ManyDecks: Story = {
	args: { decks: ["aggro", "balanced", "control", "swarm", "dragons"], humanDeck: "control", agentDeck: "dragons" },
};

/** The server refused the match (e.g. one is still running). */
export const StartError: Story = {
	args: { focused: "start", error: "Một ván khác đang chạy. Dừng ván đó trước khi tạo ván mới." },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("alert")).toHaveTextContent("Một ván khác đang chạy");
	},
};
