import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import type { Skin } from "@/types";
import { card, CATALOG } from "@/fixtures";
import { CardDetail } from "@/components/panel";

function skinOf(context: Pick<StoryContext, "globals">): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

const meta = {
	title: "Panel/CardDetail",
	component: CardDetail,
	args: { skin: "parchment" },
	render: (args, context) => (
		<Box w="72" p="3" bg="blackAlpha.500">
			<CardDetail {...args} skin={skinOf(context)} />
		</Box>
	),
} satisfies Meta<typeof CardDetail>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithImage: Story = {
	args: { card: card("knight"), image: CATALOG.knight.image, note: "Thế tấn công" },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Thế tấn công")).toBeInTheDocument();
	},
};

export const NoImage: Story = { args: { card: card("berserker") } };

export const LongName: Story = { args: { card: card("long_name_hero") } };

export const Empty: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Di chuyển con trỏ tới một lá để xem")).toBeInTheDocument();
	},
};
