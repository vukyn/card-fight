import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { CounterPills } from "@/components/board";
import { uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";

const meta = {
	title: "Board/CounterPills",
	component: CounterPills,
	// The pills sit on the dark duel table.
	decorators: [
		(Story) => (
			<Flex p="6" bg="table.felt" justify="center" w="56">
				<Story />
			</Flex>
		),
	],
} satisfies Meta<typeof CounterPills>;

export default meta;
type Story = StoryObj<typeof meta>;

/** One pill per kind, in the order the server sends; each reads as "label count" and stays on one row. */
export const Mixed: Story = {
	args: {
		counters: [
			{ kind: "good", label: "Thiện", count: 1 },
			{ kind: "evil", label: "Ác", count: 2 },
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Thiện 1")).toBeInTheDocument();
		await expect(canvas.getByText("Ác 2")).toBeInTheDocument();
		const tops = [...canvasElement.querySelectorAll<HTMLElement>("[data-counter]")].map((pill) => Math.round(pill.getBoundingClientRect().top));
		await expect(new Set(tops).size).toBe(1);
	},
};

export const Growth: Story = {
	args: { counters: [{ kind: "growth", label: "Trưởng thành", count: 2 }] },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Trưởng thành 2")).toBeInTheDocument();
	},
};

/** A unit with no counters draws nothing. */
export const Empty: Story = {
	args: { counters: [] },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-counters]")).toBeNull();
	},
};

/** Every fixed pill in English; the counter's own label is the served `label_en`. */
export const English: Story = {
	args: { counters: [{ kind: "good", label: "Good", count: 1 }], extraAttacks: 1, attackLocked: true, asleep: true, negated: true, merged: true, effectImmune: true },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		for (const text of ["Good 1", "+1 attack", "Bound", "Asleep", "Negated", "Merged", "Immune"]) await expect(canvas.getByText(text)).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await expect(await canvas.findByText("Bị trói")).toBeInTheDocument();
		await expect(canvas.getByText("+1 lượt đánh")).toBeInTheDocument();
	},
};
