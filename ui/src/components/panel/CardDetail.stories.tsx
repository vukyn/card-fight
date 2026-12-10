import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, waitFor, within } from "storybook/test";
import { card, CATALOG, FACTIONS, KEYWORDS, SLIME_TOKEN, TAGS } from "@/fixtures";
import { CardDetail } from "@/components/panel";
import { cardArt } from "@/utils";
import { uiLangStory } from "@/fixtures/uiLang";
import { updateSettings } from "@/hooks/useSettings";

const meta = {
	title: "Panel/CardDetail",
	component: CardDetail,
	args: { keywords: KEYWORDS, factions: FACTIONS },
	render: (args) => (
		<Box w="72" p="3" bg="blackAlpha.500">
			<CardDetail {...args} />
		</Box>
	),
} satisfies Meta<typeof CardDetail>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithImage: Story = {
	args: { card: card("knight"), art: cardArt(CATALOG, card("knight")), note: "Thế tấn công" },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Thế tấn công")).toBeInTheDocument();
	},
};

/** A unit with a bonus reads the effective ATK, then base+bonus in parentheses, at detail size. */
export const WithAtkBonus: Story = {
	args: { card: { ...card("knight"), atk: 9 }, art: cardArt(CATALOG, card("knight")), atkBonus: 2 },
	play: async ({ canvasElement }) => {
		const value = canvasElement.querySelector("[data-atk-value]");
		await expect(value?.textContent).toContain("ATK 11(9+2)");
		await expect(within(canvasElement).getByText("(9+2)")).toBeInTheDocument();
		await expect(value?.textContent).toContain("cộng 2 ATK");
	},
};

/** Dark Knight with an extra attack: the pill shows its count, and its Khi tấn công effect reads in the keyword colour. */
export const WithExtraAttack: Story = {
	args: { card: card("dark_knight"), art: cardArt(CATALOG, card("dark_knight")), extraAttacks: 2 },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("+2 lượt đánh")).toBeInTheDocument();
		await expect(within(canvasElement).getAllByText("Khi tấn công:").length).toBeGreaterThan(0);
	},
};

/** The collector's line: series code and number, rarity, printing name. */
export const CollectorLine: Story = {
	args: { card: card("goblin_scout", "foil"), art: cardArt(CATALOG, card("goblin_scout", "foil")) },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("BAS-001 · Thường · Foil")).toBeInTheDocument();
	},
};

/** A card with an effect shows its text at detail size. */
export const WithEffectText: Story = {
	args: { card: card("goblin_scout"), art: cardArt(CATALOG, card("goblin_scout")) },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Xuống mộ:")).toBeInTheDocument();
		await expect(within(canvasElement).getByText("rút 1 lá.")).toBeInTheDocument();
	},
};

/** The rarest gem and a printing with no art of its own: the collector's line still reads. */
export const LegendaryManga: Story = {
	args: { card: card("legendary_dragon", "manga"), art: cardArt(CATALOG, card("legendary_dragon", "manga")) },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("BAS-012 · Huyền thoại · Manga")).toBeInTheDocument();
		await expect(canvas.getByRole("img", { name: "Độ hiếm: Huyền thoại" })).toBeInTheDocument();
	},
};

/** A token has no collector's code and no rarity: the line under it reads `Token`. */
export const Token: Story = {
	args: { card: card("slime_token", "manga"), art: cardArt(CATALOG, card("slime_token", "manga")), note: "Thế tấn công" },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Token · Manga")).toBeInTheDocument();
		await expect(canvasElement).not.toHaveTextContent(/BAS-/);
		await expect(canvas.queryByRole("img", { name: /Độ hiếm/ })).toBeNull();
		await expect(canvas.getByRole("img", { name: "Token" })).toBeInTheDocument();
	},
};

export const NoImage: Story = { args: { card: card("berserker") } };

export const LongName: Story = { args: { card: card("long_name_hero") } };

export const Empty: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Di chuyển con trỏ tới một lá để xem")).toBeInTheDocument();
	},
};

const pheLine = (root: HTMLElement) => root.querySelector("[data-faction]")?.textContent;

/** The detail names the card's faction (Phe) under the face. */
export const FactionGoblin: Story = {
	args: { card: card("goblin_scout"), art: cardArt(CATALOG, card("goblin_scout")) },
	play: async ({ canvasElement }) => {
		await expect(pheLine(canvasElement)).toBe("Phe: Goblin");
	},
};

/** A card with no faction has no Phe line. */
export const FactionNone: Story = {
	args: { card: card("slime"), art: cardArt(CATALOG, card("slime")) },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-faction]")).toBeNull();
	},
};

/** A tagged card names its tag (Nhóm) under the Phe line, in the detail only; an untagged card has no line. */
export const TagLineShown: Story = {
	args: { card: { ...card("goblin_scout"), tags: ["offering"] }, art: cardArt(CATALOG, card("goblin_scout")), tags: TAGS },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-tags]")?.textContent).toBe("Nhóm: Lễ vật");
	},
};

/** Without the catalogue the line is skipped: a raw tag id is never printed. */
export const TagLineWithoutCatalogue: Story = {
	args: { card: { ...card("goblin_scout"), tags: ["offering"] }, art: cardArt(CATALOG, card("goblin_scout")) },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-tags]")).toBeNull();
	},
};

export const TagLineNone: Story = {
	args: { card: card("slime"), art: cardArt(CATALOG, card("slime")), tags: TAGS },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-tags]")).toBeNull();
	},
};

/** A token has no faction line. */
export const FactionNoneOnToken: Story = {
	args: { card: SLIME_TOKEN, art: cardArt(CATALOG, SLIME_TOKEN) },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-faction]")).toBeNull();
	},
};

/** The cost on the face names the faction by its label, not its id. */
export const FactionLabelInCost: Story = {
	args: { card: card("goblin_queen"), art: cardArt(CATALOG, card("goblin_queen")) },
	play: async ({ canvasElement }) => {
		await expect(canvasElement).toHaveTextContent("Phe Goblin");
		await expect(canvasElement).not.toHaveTextContent("Phe goblin");
	},
};

/** No catalogue entry (the cards list failed to load): the card's own faction still shows. */
export const FactionWithoutCatalogue: Story = {
	args: { card: card("goblin_scout") },
	play: async ({ canvasElement }) => {
		await expect(pheLine(canvasElement)).toBe("Phe: Goblin");
	},
};

/** A spell's face shows its kind only as the emblem's icon; the panel names type and kind in words. A monster gets no type line. */
export const SpellTypeInWords: Story = {
	args: { card: card("lucky_rummage"), art: cardArt(CATALOG, card("lucky_rummage")) },
	play: async ({ canvasElement }) => {
		const line = canvasElement.querySelector<HTMLElement>("[data-card-type]");
		await expect(line?.textContent).toBe("PHÉP · Dùng ngay");
		// Outside the face, never on it.
		await expect(line?.closest("[data-card]")).toBeNull();
		await expect(within(canvasElement).getByRole("img", { name: "Lá Phép" })).toBeInTheDocument();
	},
};

export const MonsterHasNoTypeLine: Story = {
	args: { card: card("knight"), art: cardArt(CATALOG, card("knight")) },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-card-type]")).toBeNull();
	},
};

/** English: the empty hint; a live switch to vi reads the Vietnamese one. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Move the cursor over a card to see it")).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvas.getByText("Di chuyển con trỏ tới một lá để xem")).toBeInTheDocument());
	},
};
