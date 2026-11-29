import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, waitFor, within } from "storybook/test";
import { CATALOG, card } from "@/fixtures";
import { RevealOverlay } from "@/components/duel";

const reveal = (...ids: string[]) => ids.map((id, pos) => ({ pos, card: card(id) }));

const meta = {
	title: "Duel/RevealOverlay",
	component: RevealOverlay,
	args: { me: {}, opponent: {}, catalog: CATALOG, reducedMotion: false },
} satisfies Meta<typeof RevealOverlay>;

export default meta;
type Story = StoryObj<typeof meta>;

const overlay = (canvasElement: HTMLElement) => canvasElement.ownerDocument.querySelector<HTMLElement>("[data-reveal-overlay]");

/** You cast it: your three top cards, top first. Nothing in it can take focus or be clicked. */
export const CasterYou: Story = {
	args: { me: { revealed: reveal("slime", "wolf_pup", "knight") } },
	play: async ({ canvasElement }) => {
		const body = within(canvasElement.ownerDocument.body);
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		await expect(overlay(canvasElement)).toHaveAttribute("data-reveal-who", "me");
		await expect(overlay(canvasElement)).toHaveAttribute("data-reveal-count", "3");
		await expect(body.getByText("Bạn lật 3 lá đầu deck")).toBeInTheDocument();
		await expect(overlay(canvasElement)!.querySelectorAll("[data-reveal-pos]")).toHaveLength(3);
		await expect(body.queryByRole("button")).toBeNull();
		await expect(getComputedStyle(overlay(canvasElement)!).pointerEvents).toBe("none");
	},
};

/** Claude casts it: the same overlay, titled with Claude. */
export const CasterClaude: Story = {
	args: { opponent: { revealed: reveal("slime", "wolf_pup", "knight") } },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		await expect(overlay(canvasElement)).toHaveAttribute("data-reveal-who", "opponent");
		await expect(overlay(canvasElement)).toHaveTextContent("Claude lật 3 lá đầu deck");
	},
};

/** Two copies of one card sit side by side, each at its own position. */
export const TwoCopies: Story = {
	args: { me: { revealed: reveal("slime", "slime", "wolf_pup") } },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		await expect(overlay(canvasElement)!.querySelectorAll('[data-card="slime"]')).toHaveLength(2);
		await expect(overlay(canvasElement)!.querySelectorAll("[data-reveal-pos]")).toHaveLength(3);
	},
};

/** A deck of two cards reveals only two; the title counts what is shown. */
export const TwoCardsOnly: Story = {
	args: { me: { revealed: reveal("slime", "wolf_pup") } },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		await expect(overlay(canvasElement)).toHaveAttribute("data-reveal-count", "2");
		await expect(overlay(canvasElement)).toHaveTextContent("Bạn lật 2 lá đầu deck");
	},
};

/** Reduced motion: fade only, so the last card has no stagger delay (it has one otherwise). */
export const ReducedMotion: Story = {
	args: { me: { revealed: reveal("slime", "wolf_pup", "knight") }, reducedMotion: true },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		const last = overlay(canvasElement)!.querySelector<HTMLElement>('[data-reveal-pos="2"]')!;
		await expect(getComputedStyle(last).animationDelay).toBe("0s");
	},
};

/** Full motion staggers the cards in, top card first. */
export const FullMotionStagger: Story = {
	args: { me: { revealed: reveal("slime", "wolf_pup", "knight") } },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		const last = overlay(canvasElement)!.querySelector<HTMLElement>('[data-reveal-pos="2"]')!;
		await expect(getComputedStyle(last).animationDelay).not.toBe("0s");
	},
};

/** Nothing revealed: nothing rendered. */
export const NothingRevealed: Story = {
	play: async ({ canvasElement }) => {
		await expect(overlay(canvasElement)).toBeNull();
	},
};
