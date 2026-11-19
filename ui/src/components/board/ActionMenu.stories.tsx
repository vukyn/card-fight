import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { SCENARIOS } from "@/fixtures";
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

export const Summon: Story = {
	args: { focusedIdx: 1 },
	play: async ({ canvasElement }) => {
		const items = within(canvasElement).getAllByRole("listitem");
		await expect(items.map((item) => item.textContent)).toEqual(["Summon (tấn công)", "▸Summon (phòng thủ)"]);
		await expect(items[1]).toHaveAttribute("aria-current", "true");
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
		const labels = within(canvasElement).getAllByRole("listitem").map((item) => item.textContent?.replace("▸", ""));
		await expect(labels).toEqual(["Tấn công", "Tấn công", "Đánh trực tiếp"]);
	},
};

export const Discard: Story = {
	args: { title: "Hiệp Sĩ Rồng Lửa Bất Khuất Của Vùng Núi Phương Bắc", actions: discard },
};
