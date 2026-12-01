import type { Meta, StoryObj } from "@storybook/react-vite";
import { Stack } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { WaterLevel } from "@/components/board";

const meta = {
	title: "Board/WaterLevel",
	component: WaterLevel,
	args: { level: 0 },
	render: (args) => (
		<Stack p="8" align="center">
			<WaterLevel {...args} />
		</Stack>
	),
} satisfies Meta<typeof WaterLevel>;

export default meta;
type Story = StoryObj<typeof meta>;

const lit = (root: HTMLElement) => root.querySelectorAll('[data-pip="on"]').length;

/** The server omits the level at 0, so a missing level reads as 0. */
export const Empty: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("img", { name: "Mực nước 0/5" })).toBeInTheDocument();
		await expect(lit(canvasElement)).toBe(0);
	},
};

export const Rising: Story = {
	args: { level: 3 },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("img", { name: "Mực nước 3/5" })).toBeInTheDocument();
		await expect(lit(canvasElement)).toBe(3);
	},
};

export const Full: Story = {
	args: { level: 5 },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("img", { name: "Mực nước 5/5" })).toBeInTheDocument();
		await expect(lit(canvasElement)).toBe(5);
	},
};

export const MissingLevel: Story = {
	args: { level: undefined },
	play: async ({ canvasElement }) => {
		await expect(lit(canvasElement)).toBe(0);
	},
};
