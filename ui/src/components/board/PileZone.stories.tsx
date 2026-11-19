import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import type { Skin } from "@/types";
import { card, CATALOG } from "@/fixtures";
import { PileZone } from "@/components/board";

function skinOf(context: Pick<StoryContext, "globals">): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

const meta = {
	title: "Board/PileZone",
	component: PileZone,
	args: { kind: "deck", count: 22 },
	render: (args, context) => (
		<Flex p="8" gap="8" justify="center">
			<PileZone {...args} skin={skinOf(context)} />
		</Flex>
	),
} satisfies Meta<typeof PileZone>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Deck: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Deck: 22 lá")).toBeInTheDocument();
	},
};

export const DiscardWithTop: Story = {
	args: { kind: "discard", count: 4, top: card("knight"), image: CATALOG.knight.image },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Mộ: 4 lá, trên cùng Knight, ATK 5 DEF 4")).toBeInTheDocument();
	},
};

export const AllStates: Story = {
	render: (_args, context) => (
		<Flex p="8" gap="8" justify="center" align="flex-start">
			<PileZone kind="deck" count={22} />
			<PileZone kind="deck" count={0} />
			<PileZone kind="discard" count={0} />
			<PileZone kind="discard" count={1} top={card("long_name_hero")} skin={skinOf(context)} />
			<PileZone kind="discard" count={12} top={card("dragon_whelp")} image={CATALOG.dragon_whelp.image} skin={skinOf(context)} />
		</Flex>
	),
};
