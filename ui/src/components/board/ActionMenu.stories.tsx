import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { SCENARIOS, KEYWORDS, uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";
import { localizeKeywords } from "@/utils";
import { ActionMenu } from "@/components/board";

// Menus are built from fixture `legal` lists, the way the table will filter them per card.
const summonForCard0 = SCENARIOS.myMain1.legal.filter((a) => a.type === "summon" && a.hand_idx === 0);
const attackForUnit0 = SCENARIOS.myBattle.legal.filter((a) => a.type === "attack" && a.attacker_idx === 0);
const discard = SCENARIOS.myEndDiscard.legal.filter((a) => a.hand_idx === 5);

const meta = {
	title: "Board/ActionMenu",
	component: ActionMenu,
	args: { actions: summonForCard0, focusedIdx: 0, title: "Goblin Scout" },
	render: (args) => (
		<Flex p="8">
			<ActionMenu {...args} />
		</Flex>
	),
} satisfies Meta<typeof ActionMenu>;

export default meta;
type Story = StoryObj<typeof meta>;

/** A summon's stance pick (WEB-023: after the slot), its rows are the stances. */
export const Summon: Story = {
	args: { focusedIdx: 1, stancePick: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const listbox = canvas.getByRole("listbox", { name: "Hành động: Goblin Scout" });
		const options = canvas.getAllByRole("option");
		await expect(options.map((option) => option.textContent)).toEqual(["Tấn công", "▸Phòng thủ"]);
		await expect(options[1]).toHaveAttribute("aria-selected", "true");
		await expect(options[0]).toHaveAttribute("aria-selected", "false");
		await expect(listbox).toHaveAttribute("aria-activedescendant", options[1].id);
	},
};

export const Attack: Story = {
	args: {
		title: "Wolf Pup",
		actions: [
			...attackForUnit0,
			{ ...attackForUnit0[0], id: "attack:0:direct", target_idx: -1, direct: true },
		],
	},
	play: async ({ canvasElement }) => {
		const options = within(canvasElement).getAllByRole("option");
		const labels = options.map((option) => option.textContent?.replace("▸", ""));
		await expect(labels).toEqual(["Tấn công", "Tấn công", "Đánh trực tiếp"]);
		await expect(options[0]).toHaveAttribute("aria-selected", "true");
	},
};

export const Discard: Story = {
	args: { title: "Hiệp Sĩ Rồng Lửa Bất Khuất Của Vùng Núi Phương Bắc", actions: discard },
};

/** The menu in English: the options and the hint, then a live switch to Vietnamese. */
export const English: Story = {
	args: {
		title: "Wolf Pup",
		keywords: localizeKeywords(KEYWORDS, "en"),
		actions: [...attackForUnit0.slice(0, 1), { ...attackForUnit0[0], id: "attack:0:direct", target_idx: -1, direct: true }],
	},
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("listbox", { name: "Actions: Wolf Pup" })).toBeInTheDocument();
		await expect(canvas.getAllByRole("option").map((option) => option.textContent?.replace("▸", ""))).toEqual(["Attack", "Direct attack"]);
		await expect(canvasElement).toHaveTextContent("Enter select · Esc cancel");
		updateSettings({ uiLang: "vi" });
		await expect(await canvas.findByText("Đánh trực tiếp")).toBeInTheDocument();
		await expect(canvasElement).toHaveTextContent("Enter chọn · Esc huỷ");
	},
};
