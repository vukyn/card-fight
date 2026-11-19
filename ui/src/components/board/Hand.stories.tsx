import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import type { Skin } from "@/types";
import { card, CATALOG } from "@/fixtures";
import { Hand } from "@/components/board";

function skinOf(context: Pick<StoryContext, "globals">): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

const three = ["goblin_scout", "knight", "long_name_hero"].map(card);
const six = ["goblin_scout", "slime", "knight", "dragon_whelp", "legendary_dragon", "long_name_hero"].map(card);

const meta = {
	title: "Board/Hand",
	component: Hand,
	args: { cards: three, skin: "parchment", catalog: CATALOG },
	render: (args, context) => (
		<Flex p="8" justify="center">
			<Hand {...args} skin={skinOf(context)} />
		</Flex>
	),
} satisfies Meta<typeof Hand>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Three: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getAllByRole("listitem")).toHaveLength(3);
	},
};

export const Six: Story = {
	args: { cards: six },
};

/** Cursor on the 3rd card; only cards with a legal action are bright. */
export const Cursor: Story = {
	args: { cards: six, cursorIdx: 2, actionableIdxs: [0, 2, 3] },
	play: async ({ canvasElement }) => {
		const items = within(canvasElement).getAllByRole("listitem");
		await expect(items[2]).toHaveAttribute("aria-current", "true");
		await expect(items[1]).toHaveAttribute("aria-disabled", "true");
		await expect(items[0]).not.toHaveAttribute("aria-disabled");
		// The cursor card is lifted above its neighbours.
		await expect(items[2].getBoundingClientRect().top).toBeLessThan(items[3].getBoundingClientRect().top);
		await expect(within(items[2]).getByText("Knight, ATK 5 DEF 4")).toBeInTheDocument();
	},
};

export const Empty: Story = {
	args: { cards: [] },
};
