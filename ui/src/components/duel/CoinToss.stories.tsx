import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { uiLangStory } from "@/fixtures";
import { CoinToss } from "@/components/duel";
import { updateSettings } from "@/hooks";

const onChoose = fn();
const onDone = fn();

const meta = {
	title: "Duel/CoinToss",
	component: CoinToss,
	args: { opening: { winner: "me" }, canChoose: true, skipFlip: false, onChoose, onDone },
	beforeEach: () => {
		onChoose.mockClear();
		onDone.mockClear();
	},
} satisfies Meta<typeof CoinToss>;

export default meta;
type Story = StoryObj<typeof meta>;

const coin = () => document.querySelector<HTMLElement>("[data-coin]");
const runs = (element: Element | null, keyframes: string) =>
	!!element?.getAnimations().some((animation) => animation instanceof CSSAnimation && animation.animationName === keyframes);

/** You win: the coin flips and lands on "Bạn", then the two choices appear; Enter on `Đi sau` sends it once and closes. */
export const HumanWins: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await waitFor(() => expect(runs(coin(), "coinFlip")).toBe(true));
		// The result is not told before the coin lands.
		await expect(canvas.queryByText("Bạn thắng tung đồng xu")).toBeNull();
		const first = await canvas.findByRole("button", { name: "Đi trước" }, { timeout: 4000 });
		await expect(canvas.getByText("Bạn thắng tung đồng xu")).toBeInTheDocument();
		await waitFor(() => expect(first).toHaveFocus());
		await userEvent.keyboard("{ArrowRight}");
		await expect(canvas.getByRole("button", { name: "Đi sau" })).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await expect(onChoose).toHaveBeenCalledWith("second");
		await expect(onDone).toHaveBeenCalledTimes(1);
	},
};

/** Snapshot taken mid-setup: no flip, the choices are there at once. A held Enter sends once; Esc does nothing. */
export const SnapshotInSetupOpensAtChoice: Story = {
	args: { skipFlip: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		const first = await canvas.findByRole("button", { name: "Đi trước" });
		await expect(runs(coin(), "coinFlip")).toBe(false);
		await waitFor(() => expect(first).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await expect(onDone).not.toHaveBeenCalled();
		await userEvent.keyboard("{Enter>3/}");
		await expect(onChoose).toHaveBeenCalledTimes(1);
		await expect(onChoose).toHaveBeenCalledWith("first");
	},
};

/** Claude won and is still choosing: no buttons, a waiting line. */
export const ClaudeDeciding: Story = {
	args: { opening: { winner: "opponent" }, canChoose: false, skipFlip: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await expect(await canvas.findByText("Claude thắng tung đồng xu")).toBeInTheDocument();
		await expect(await canvas.findByText("Claude đang chọn…")).toBeInTheDocument();
		await expect(canvas.queryByRole("button")).toBeNull();
		await new Promise((resolve) => setTimeout(resolve, 1500));
		await expect(onDone).not.toHaveBeenCalled();
	},
};

/** Claude chose: its choice shows for a beat, then the overlay is done. */
export const ClaudeChose: Story = {
	args: { opening: { winner: "opponent", order: "first" }, canChoose: false, skipFlip: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await expect(await canvas.findByText("Claude chọn đi trước")).toBeInTheDocument();
		await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1), { timeout: 3000 });
	},
};

/** Reduced motion: the coin fades in on the winner's face instead of flipping; the choice still appears. */
export const ReducedMotion: Story = {
	args: { reducedMotion: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await waitFor(() => expect(runs(coin(), "fadeIn")).toBe(true));
		await expect(runs(coin(), "coinFlip")).toBe(false);
		await expect(await canvas.findByRole("button", { name: "Đi sau" }, { timeout: 3000 })).toBeInTheDocument();
	},
};

/** Claude won: the English result line and the waiting line, then Claude's choice; a live switch re-renders them. */
export const English: Story = {
	args: { opening: { winner: "opponent" }, skipFlip: true, canChoose: false },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await expect(await canvas.findByText("Claude won the coin toss")).toBeInTheDocument();
		await expect(canvas.getByText("Claude is choosing…")).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvas.getByText("Claude thắng tung đồng xu")).toBeInTheDocument());
	},
};

/** You won: the two choices read Go first / Go second. */
export const EnglishChoice: Story = {
	args: { skipFlip: true },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement.ownerDocument.body);
		await expect(await canvas.findByRole("button", { name: "Go first" })).toBeInTheDocument();
		await expect(canvas.getByRole("button", { name: "Go second" })).toBeInTheDocument();
		await expect(canvas.getByText("You won the coin toss")).toBeInTheDocument();
	},
};
