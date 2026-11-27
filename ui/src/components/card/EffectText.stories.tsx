import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, screen, userEvent, waitFor, within } from "storybook/test";
import { KEYWORDS } from "@/fixtures";
import { EffectText } from "./EffectText";

const meta = {
	title: "Card/EffectText",
	component: EffectText,
	args: { trigger: "destroyed", text: "rút 1 lá.", keywords: KEYWORDS },
	render: (args) => (
		<Box p="10" bg="parchment.bg" color="parchment.ink" w="64" fontFamily="parchment">
			<EffectText tone="light" {...args} />
		</Box>
	),
} satisfies Meta<typeof EffectText>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Destroyed: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const chip = canvas.getByText("Bị phá:");
		await expect(canvas.getByText("rút 1 lá.")).toBeInTheDocument();
		await userEvent.hover(chip);
		await waitFor(() => expect(screen.getByText(KEYWORDS[0].explain)).toBeVisible());
	},
};

export const Graveyard: Story = {
	args: { trigger: "graveyard" },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Xuống mộ:")).toBeInTheDocument();
		await expect(canvas.getByText("rút 1 lá.")).toBeInTheDocument();
		await userEvent.hover(canvas.getByText("Xuống mộ:"));
		await waitFor(() => expect(screen.getByText(KEYWORDS[1].explain)).toBeVisible());
	},
};

/** Tiêu diệt text on parchment and (below) on the dark panel; axe checks its contrast. */
export const Kill: Story = {
	args: { trigger: "kill", text: "+1 ATK." },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.hover(canvas.getByText("Tiêu diệt:"));
		await waitFor(() => expect(screen.getByText(KEYWORDS.find((keyword) => keyword.id === "kill")!.explain)).toBeVisible());
	},
};

export const KillOnDarkPanel: Story = {
	...Kill,
	render: (args) => (
		<Box p="10" bg="panel.bg" color="panel.fg" w="64">
			<EffectText {...args} />
		</Box>
	),
};

export const OnDarkPanel: Story = {
	render: (args) => (
		<Box p="10" bg="panel.bg" color="panel.fg" w="64">
			<EffectText {...args} />
		</Box>
	),
};

const SPECIAL = KEYWORDS.find((keyword) => keyword.id === "special_summon")!;
const NORMAL = KEYWORDS.find((keyword) => keyword.id === "normal_summon")!;

/** Both summon terms in one body: each coloured on its own, each with its own tooltip. */
export const NormalAndSpecialSummon: Story = {
	args: { trigger: "destroyed", text: "Khi Triệu hồi thường, có thể Triệu hồi ĐB 1 Baby Slime." },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const normal = canvas.getByText("Triệu hồi thường");
		const special = canvas.getByText("Triệu hồi ĐB");
		await expect(normal).toHaveAttribute("data-keyword", "normal_summon");
		await expect(special).toHaveAttribute("data-keyword", "special_summon");
		await userEvent.hover(normal);
		await waitFor(() => expect(screen.getByText(NORMAL.explain)).toBeVisible());
		await userEvent.unhover(normal);
		await userEvent.hover(special);
		await waitFor(() => expect(screen.getByText(SPECIAL.explain)).toBeVisible());
	},
};

/** "Triệu hồi ĐB" inside the body is a keyword too: coloured, with the same tooltip; axe checks its contrast. */
export const SpecialSummonInText: Story = {
	args: { trigger: "destroyed", text: "có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1)." },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const term = canvas.getByText("Triệu hồi ĐB");
		await expect(term.closest("[data-effect]")?.textContent).toBe("Bị phá: có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1).");
		await userEvent.hover(term);
		await waitFor(() => expect(screen.getByText(SPECIAL.explain)).toBeVisible());
	},
};

export const SpecialSummonOnDarkPanel: Story = {
	...SpecialSummonInText,
	render: (args) => (
		<Box p="10" bg="panel.bg" color="panel.fg" w="64">
			<EffectText {...args} />
		</Box>
	),
};

export const NoKeywords: Story = {
	args: { keywords: undefined },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("rút 1 lá.")).toBeInTheDocument();
		await expect(canvas.queryByText(/Bị phá/)).toBeNull();
	},
};

export const KeyClosesTooltip: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const chip = canvas.getByText("Bị phá:");
		await userEvent.hover(chip);
		await waitFor(() => expect(screen.getByText(KEYWORDS[0].explain)).toBeVisible());
		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(screen.queryByText(KEYWORDS[0].explain)).toBeNull());
		await expect(chip).not.toHaveFocus();
		await expect(document.activeElement === chip || chip.contains(document.activeElement)).toBe(false);
	},
};
