import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, fn, userEvent, within } from "storybook/test";
import { card, CATALOG } from "@/fixtures";
import { PileZone } from "@/components/board";
import { cardArt } from "@/utils";

const meta = {
	title: "Board/PileZone",
	component: PileZone,
	args: { kind: "deck", count: 22 },
	render: (args) => (
		<Flex p="8" gap="8" justify="center">
			<PileZone {...args} />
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
	args: { kind: "discard", count: 4, top: card("knight"), art: cardArt(CATALOG, card("knight")) },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Mộ: 4 lá, trên cùng Knight, ATK 5 DEF 4")).toBeInTheDocument();
	},
};

export const AllStates: Story = {
	render: () => (
		<Flex p="8" gap="8" justify="center" align="flex-start">
			<PileZone kind="deck" count={22} />
			<PileZone kind="deck" count={0} />
			<PileZone kind="discard" count={0} />
			<PileZone kind="discard" count={1} top={card("long_name_hero")} art={cardArt(CATALOG, card("long_name_hero"))} />
			<PileZone kind="discard" count={12} top={card("dragon_whelp", "foil")} art={cardArt(CATALOG, card("dragon_whelp", "foil"))} />
		</Flex>
	),
};

export const Openable: Story = {
	args: { kind: "discard", count: 2, top: card("knight"), art: cardArt(CATALOG, card("knight")), onOpen: fn() },
	play: async ({ canvasElement, args }) => {
		await userEvent.click(within(canvasElement).getByRole("button", { name: "Mở mộ" }));
		await expect(args.onOpen).toHaveBeenCalledOnce();
	},
};
