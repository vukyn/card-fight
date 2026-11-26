import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { CATALOG, KEYWORDS, card, slimeDecision } from "@/fixtures";
import { DecisionDialog } from "@/components/duel";

const meta = {
	title: "Duel/DecisionDialog",
	component: DecisionDialog,
	args: {
		// Slots 1 and 3 are free: two slots × two stances, plus skip.
		decision: slimeDecision(0, [0, 2]),
		catalog: CATALOG,
		keywords: KEYWORDS,
		onChoose: fn(),
	},
} satisfies Meta<typeof DecisionDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

const options = (dialog: HTMLElement) => within(dialog).getAllByRole("button");

/** Slime's five options next to the card at detail size, its effect text readable; focus on the first. */
export const SlimeOptions: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual([
			"Tấn công, ô 1",
			"Phòng thủ, ô 1",
			"Tấn công, ô 3",
			"Phòng thủ, ô 3",
			"Bỏ qua",
		]);
		await expect(dialog.querySelector('[data-card="slime"]')).toHaveAttribute("data-size", "detail");
		await expect(dialog).toHaveTextContent("Bị phá: có thể Triệu hồi ĐB 1 Baby Slime");
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		// Arrows walk the buttons and wrap at both ends.
		await userEvent.keyboard("{ArrowDown}");
		await expect(options(dialog)[1]).toHaveFocus();
		await userEvent.keyboard("{ArrowRight}");
		await expect(options(dialog)[2]).toHaveFocus();
		await userEvent.keyboard("{ArrowUp}{ArrowUp}{ArrowUp}");
		await expect(options(dialog)[4]).toHaveFocus();
		await userEvent.keyboard("{ArrowLeft}");
		await expect(options(dialog)[3]).toHaveFocus();
		await expect(args.onChoose).not.toHaveBeenCalled();
	},
};

/** A decision that names its trigger puts that effect's keyword label in the title. */
export const TitleShowsTheKeyword: Story = {
	args: { decision: { ...slimeDecision(0, [0]), trigger: "destroyed" } },
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime · Bị phá" });
		await waitFor(() => expect(dialog).toBeVisible());
	},
};

/** Enter picks the highlighted option, once, even when held. */
export const EnterPicks: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}{ArrowDown}{ArrowDown}");
		await expect(options(dialog)[3]).toHaveFocus();
		await userEvent.keyboard("{Enter}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledOnce();
		await expect(args.onChoose).toHaveBeenCalledWith("defense:2");
	},
};

/** Esc and a click outside do nothing: declining is the explicit "Bỏ qua". */
export const DecisionEscDoesNothing: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await expect(dialog).toHaveAttribute("data-state", "open");
		await expect(options(dialog)[0]).toHaveFocus();
		// The positioner fills the screen around the dialog: a click on it lands outside the dialog.
		await userEvent.click(document.querySelector<HTMLElement>('[data-scope="dialog"][data-part="positioner"]')!);
		await expect(within(document.body).getByRole("dialog", { name: "Hiệu ứng Slime" })).toHaveAttribute("data-state", "open");
		// The click kept the focus on the option.
		await expect(options(dialog)[0]).toHaveFocus();
		await expect(args.onChoose).not.toHaveBeenCalled();
	},
};

/** Goblin Queen's first step: pick the Goblin to summon from the hand, or skip. Enter picks the focused one. */
export const GoblinQueenCardStep: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("goblin_queen"),
			trigger: "per_turn",
			private: true,
			options: [
				{ id: "card:goblin_scout", label: "Goblin Scout" },
				{ id: "card:goblin_warrior", label: "Goblin Warrior" },
				{ id: "skip", label: "Bỏ qua" },
			],
		},
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Goblin Queen/ });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Goblin Scout", "Goblin Warrior", "Bỏ qua"]);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}");
		await expect(options(dialog)[1]).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("card:goblin_warrior");
	},
};
