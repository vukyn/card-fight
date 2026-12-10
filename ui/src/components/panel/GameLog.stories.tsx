import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, waitFor, within } from "storybook/test";
import type { GameEvent } from "@/types";
import { card, SCENARIOS, uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";
import { GameLog } from "@/components/panel";

const meta = {
	title: "Panel/GameLog",
	component: GameLog,
	args: { events: SCENARIOS.myMain1.log, you: 0, focused: false },
	render: (args) => (
		<Box w="72" p="3" bg="blackAlpha.500">
			<GameLog {...args} />
		</Box>
	),
} satisfies Meta<typeof GameLog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Short: Story = {
	play: async ({ canvasElement }) => {
		const log = within(canvasElement).getByRole("log");
		await expect(log).toHaveAttribute("aria-live", "polite");
		await expect(log).toHaveTextContent("Bạn summon Wolf Pup");
	},
};

const detailed: GameEvent[] = [
	{ seq: 1, turn: 3, player: 0, type: "turn_start" },
	{ seq: 2, turn: 3, player: 0, type: "phase_start", detail: "main2" },
	{ seq: 3, turn: 3, player: 0, type: "summon", card: card("slime"), detail: "attack" },
	{ seq: 4, turn: 3, player: 0, type: "phase_end", detail: "main2" },
	{ seq: 5, turn: 4, player: 1, type: "draw" },
	{ seq: 6, turn: 4, player: 1, type: "attack", card: card("archer"), target: card("slime"), reason: "Slime yếu, đánh nó trước." },
	{ seq: 7, turn: 4, player: 0, type: "damage", amount: 2, detail: "overflow" },
	{ seq: 8, turn: 4, player: 0, type: "destroy", card: card("slime") },
];

export const PhasesAndReasons: Story = {
	args: { events: detailed },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("— Main 2 —")).toBeInTheDocument();
		await expect(canvas.getByRole("log")).toHaveTextContent("Claude rút 1 lá");
		await expect(canvas.getByText(/Slime yếu, đánh nó trước/)).toBeInTheDocument();
	},
};

const long: GameEvent[] = Array.from({ length: 60 }, (_, index) => ({
	seq: index + 1,
	turn: Math.floor(index / 3) + 1,
	player: (index % 2) as 0 | 1,
	type: "end_turn",
}));

export const LongMatch: Story = {
	args: { events: long },
	play: async ({ canvasElement }) => {
		const log = within(canvasElement).getByRole("log");
		await expect(log.scrollHeight).toBeGreaterThan(log.clientHeight);
		// Newest line stays in view.
		await expect(log.scrollTop + log.clientHeight).toBeGreaterThanOrEqual(log.scrollHeight - 1);
	},
};

export const Highlighted: Story = {
	args: { events: detailed },
	play: async ({ canvasElement }) => {
		const log = within(canvasElement).getByRole("log");
		const cards = Array.from(log.querySelectorAll('[data-kind="card"]'));
		await expect(cards.length).toBeGreaterThan(0);
		for (const node of cards) {
			await expect(Number(getComputedStyle(node).fontWeight)).toBeGreaterThanOrEqual(600);
		}
		await expect(cards.some((node) => node.textContent === "Slime")).toBe(true);
		await expect(log.querySelector('[data-kind="me"]')).toHaveTextContent("Bạn");
		await expect(log.querySelector('[data-kind="opponent"]')).toHaveTextContent("Claude");
		await expect(log.querySelector('[data-kind="damage"]')).toHaveTextContent("2 sát thương");
		const damageNode = log.querySelector('[data-kind="damage"]') as Element;
		await expect(Number(getComputedStyle(damageNode).fontWeight)).toBeGreaterThanOrEqual(600);
		// Each seat has its own colour.
		const meColor = getComputedStyle(log.querySelector('[data-kind="me"]') as Element).color;
		const opponentColor = getComputedStyle(log.querySelector('[data-kind="opponent"]') as Element).color;
		await expect(meColor).not.toBe(opponentColor);
		// A move's reason follows its line, italic.
		const reason = within(log).getByText(/Slime yếu, đánh nó trước/);
		await expect(getComputedStyle(reason).fontStyle).toBe("italic");
		// ...and muted: same colour as the phase separator, unlike plain text.
		const separatorColor = getComputedStyle(within(log).getByText("— Main 2 —")).color;
		await expect(getComputedStyle(reason).color).toBe(separatorColor);
		await expect(getComputedStyle(log.querySelector('[data-kind="plain"]') as Element).color).not.toBe(separatorColor);
	},
};

/** A heal line: the player and card are highlighted like other lines, the amount has its own green. */
export const Heal: Story = {
	args: { events: [{ seq: 1, turn: 3, player: 0, type: "heal", amount: 4, card: card("slime") }] },
	play: async ({ canvasElement }) => {
		const log = within(canvasElement).getByRole("log");
		await expect(log).toHaveTextContent("Bạn hồi 4 HP (Slime)");
		const amount = log.querySelector('[data-kind="heal"]') as Element;
		await expect(amount).toHaveTextContent("4 HP");
		await expect(Number(getComputedStyle(amount).fontWeight)).toBeGreaterThanOrEqual(600);
		await expect(getComputedStyle(amount).color).not.toBe(getComputedStyle(log.querySelector('[data-kind="me"]') as Element).color);
		await expect(log.querySelector('[data-kind="card"]')).toHaveTextContent("Slime");
	},
};

export const Focused: Story = { args: { focused: true } };

export const Empty: Story = { args: { events: [] } };

const englishLines: GameEvent[] = [
	{ seq: 1, turn: 3, player: 0, type: "draw", card: card("slime") },
	{ seq: 2, turn: 3, player: 0, type: "summon", card: card("slime"), detail: "attack", slot: 1 },
	{ seq: 3, turn: 4, player: 1, type: "attack", card: card("archer"), target: card("slime") },
];

/** The interface language is English: the sentences read English; a live switch back rewrites them in Vietnamese. */
export const English: Story = {
	args: { events: englishLines },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("heading", { name: "Match log" })).toBeInTheDocument();
		const log = canvas.getByRole("log");
		await expect(log).toHaveTextContent("You drew Slime");
		await expect(log).toHaveTextContent("You summoned Slime to slot 2 (attack)");
		await expect(log).toHaveTextContent("Claude: Archer attacked Slime");
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(log).toHaveTextContent("Bạn rút Slime"));
		await expect(canvas.getByRole("heading", { name: "Log ván" })).toBeInTheDocument();
	},
};
