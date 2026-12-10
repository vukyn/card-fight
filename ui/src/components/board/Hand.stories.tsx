import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { card, CATALOG, uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";
import { Hand } from "@/components/board";

const three = ["goblin_scout", "knight", "long_name_hero"].map((id) => card(id));
const six = ["goblin_scout", "slime", "knight", "dragon_whelp", "legendary_dragon", "long_name_hero"].map((id) => card(id));

const meta = {
	title: "Board/Hand",
	component: Hand,
	args: { cards: three, catalog: CATALOG },
	render: (args) => (
		<Flex p="8" justify="center">
			<Hand {...args} />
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

/**
 * The last two cards were just drawn: they stay hidden while their copies fly from the deck
 * (the second one staggered), then fade in as each lands. The first card is already in hand.
 */
export const Arriving: Story = {
	args: { arriving: [{ idx: 1, delay: 0 }, { idx: 2, delay: 160 }] },
	play: async ({ canvasElement }) => {
		const items = within(canvasElement).getAllByRole("listitem");
		await expect(items[0]).not.toHaveAttribute("data-arriving");
		await expect(items[1]).toHaveAttribute("data-arriving", "true");
		await expect(items[2]).toHaveAttribute("data-arriving", "true");
		// Not on screen before its copy lands.
		await expect(getComputedStyle(items[2]).opacity).toBe("0");
		await expect(getComputedStyle(items[0]).opacity).toBe("1");
	},
};

export const Empty: Story = {
	args: { cards: [] },
};

const printed = (["normal", "fullart", "foil", "colorless", "manga"] as const).map((style) => card("knight", style));

/** One Knight in each printing: the hand shows every card in its own face. */
export const EveryPrinting: Story = {
	args: { cards: printed },
	play: async ({ canvasElement }) => {
		const styles = [...canvasElement.querySelectorAll("[data-printing]")].map((face) => face.getAttribute("data-printing"));
		await expect(styles).toEqual(["normal", "fullart", "foil", "colorless", "manga"]);
	},
};

/** EFX-065: a card an effect created carries a "Tạo ra" badge, and a screen reader hears it. */
export const CreatedCard: Story = {
	args: { cards: [card("knight"), { ...card("slime"), created: true }, card("goblin_scout")] },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-created]")).toHaveLength(1);
		await expect(canvasElement.querySelector('[data-hand-idx="1"] [data-created]')).not.toBeNull();
		await expect(canvas.getByText(/Slime.*lá tạo ra, biến mất khi rời tay/)).toBeInTheDocument();
	},
};

/** The hand list is named in English, then a live switch to Vietnamese. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("list", { name: "Hand" })).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await expect(await canvas.findByRole("list", { name: "Tay bài" })).toBeInTheDocument();
	},
};
