import type { Meta, StoryObj } from "@storybook/react-vite";
import { Stack } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { PlayerStrip, type PhaseButton } from "@/components/board";
import { uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";

function buttons(enabled: string[], focused?: string): PhaseButton[] {
	return [
		{ key: "B", label: "Vào battle" },
		{ key: "E", label: "Kết thúc battle" },
		{ key: "T", label: "Kết thúc lượt" },
	].map((button) => ({ ...button, enabled: enabled.includes(button.key), focused: button.key === focused }));
}

const meta = {
	title: "Board/PlayerStrip",
	component: PlayerStrip,
	args: { who: "me", label: "Bạn", hp: 27, isTurn: true, buttons: buttons(["B", "T"]) },
	render: (args) => (
		<Stack p="8">
			<PlayerStrip {...args} />
		</Stack>
	),
} satisfies Meta<typeof PlayerStrip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const MyTurn: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("button", { name: "Vào battle (B)" })).toBeEnabled();
		await expect(canvas.getByRole("button", { name: "Kết thúc battle (E)" })).toBeDisabled();
		await expect(canvas.getByText("Đang tới lượt")).toBeInTheDocument();
	},
};

export const ButtonFocused: Story = {
	args: { buttons: buttons(["E", "T"], "T") },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("button", { name: "Kết thúc lượt (T)" })).toHaveAttribute("aria-current", "true");
	},
};

export const OpponentTurnForMe: Story = {
	args: { isTurn: false, buttons: buttons([]) },
};

export const Opponent: Story = {
	args: { who: "opponent", label: "Claude", hp: 30, handCount: 4, isTurn: false, buttons: undefined },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("region", { name: "Claude" })).toBeInTheDocument();
		await expect(canvas.getByText("Tay: 4 lá")).toBeInTheDocument();
		await expect(canvas.queryAllByRole("button")).toHaveLength(0);
	},
};

export const OpponentTurn: Story = {
	args: { who: "opponent", label: "Claude", hp: 8, handCount: 7, isTurn: true, buttons: undefined },
};

/** Table order: Claude on top, you at the bottom. */
export const BothSides: Story = {
	render: () => (
		<Stack p="8" gap="4">
			<PlayerStrip who="opponent" label="Claude" hp={30} handCount={4} isTurn={false} />
			<PlayerStrip who="me" label="Bạn" hp={27} isTurn buttons={buttons(["E", "T"], "E")} />
		</Stack>
	),
};

export const Wards: Story = {
	args: { wards: ["destroy", "damage"] },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Không bị phá")).toBeInTheDocument();
		await expect(canvas.getByText("Không nhận sát thương")).toBeInTheDocument();
		await expect(canvas.getByText(": Lượt này quái không bị phá")).toBeInTheDocument();
		await expect(canvas.getByText(": Lượt này không nhận sát thương")).toBeInTheDocument();
	},
};

/** The opponent's strip in English: hand count, turn marker and ward pills, then a live switch to Vietnamese. */
export const English: Story = {
	args: { who: "opponent", label: "Claude", handCount: 3, buttons: [], wards: ["destroy", "damage"], noBattleDamage: true },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Hand: 3 cards")).toBeInTheDocument();
		await expect(canvas.getByText("Current turn")).toBeInTheDocument();
		await expect(canvasElement.querySelector('[data-ward="destroy"]')).toHaveTextContent("Cannot be destroyed");
		await expect(canvasElement.querySelector('[data-ward="damage"]')).toHaveTextContent("No damage taken");
		await expect(canvasElement.querySelector('[data-ward="battle"]')).toHaveTextContent("No battle damage taken");
		updateSettings({ uiLang: "vi" });
		await expect(await canvas.findByText("Tay: 3 lá")).toBeInTheDocument();
		await expect(canvas.getByText("Đang tới lượt")).toBeInTheDocument();
	},
};
