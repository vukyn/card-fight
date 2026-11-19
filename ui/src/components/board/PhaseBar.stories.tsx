import type { Meta, StoryObj } from "@storybook/react-vite";
import { Stack } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import type { Phase } from "@/types";
import { PhaseBar } from "@/components/board";

const meta = {
	title: "Board/PhaseBar",
	component: PhaseBar,
	args: { phase: "main1", over: false },
	render: (args) => (
		<Stack p="8">
			<PhaseBar {...args} />
		</Stack>
	),
} satisfies Meta<typeof PhaseBar>;

export default meta;
type Story = StoryObj<typeof meta>;

const ALL: Phase[] = ["draw", "main1", "battle", "main2", "end"];

export const EveryPhase: Story = {
	render: () => (
		<Stack p="8" gap="4">
			{ALL.map((phase) => (
				<PhaseBar key={phase} phase={phase} over={false} />
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		const current = [...canvasElement.querySelectorAll('[aria-current="step"]')].map((el) => el.textContent);
		await expect(current).toEqual(["Draw", "Main 1", "Battle", "Main 2", "End"]);
	},
};

export const Draw: Story = { args: { phase: "draw" } };
export const Main1: Story = { args: { phase: "main1" } };
export const Battle: Story = { args: { phase: "battle" } };
export const Main2: Story = { args: { phase: "main2" } };
export const End: Story = { args: { phase: "end" } };

export const Over: Story = {
	args: { phase: "battle", over: true },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Ván đã kết thúc")).toBeInTheDocument();
	},
};
