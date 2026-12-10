import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, waitFor, within } from "storybook/test";
import { page } from "vitest/browser";
import { CATALOG, card, uiLangStory } from "@/fixtures";
import { DecisionDialog, RevealOverlay } from "@/components/duel";
import { updateSettings } from "@/hooks";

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
		await expect(body.getByText("Bạn lật lá đầu deck")).toBeInTheDocument();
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
		await expect(overlay(canvasElement)).toHaveTextContent("Claude lật lá đầu deck");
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

/** Two cards shown (e.g. one taken): the title carries no count, so it still reads right. */
export const TwoCardsOnly: Story = {
	args: { me: { revealed: reveal("slime", "wolf_pup") } },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
		await expect(overlay(canvasElement)).toHaveAttribute("data-reveal-count", "2");
		await expect(overlay(canvasElement)).toHaveTextContent("Bạn lật lá đầu deck");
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

/** The z-index of the nearest element at or above el that carries one (not `auto`), or null. */
const stackingZ = (el: Element | null): number | null => {
	for (let node = el; node; node = node.parentElement) {
		const z = getComputedStyle(node).zIndex;
		if (z !== "auto") return Number(z);
	}
	return null;
};

/**
 * You are the caster and the pick dialog is open, on a short window (1024x600): every option is visible, and the
 * overlay sits on a lower stacking layer than the dialog (its positioner and its backdrop), so the dialog is
 * drawn on top. A hit test cannot prove that: the overlay is `pointer-events: none`, so it never wins one.
 */
export const BesideDecisionDialog: Story = {
	args: { me: { revealed: reveal("slime", "wolf_pup", "knight") } },
	render: (args) => (
		<>
			<RevealOverlay {...args} />
			<DecisionDialog
				decision={{
					decider: 0,
					card: card("slime"),
					trigger: "cast",
					options: [
						{ id: "top:0", label: "Slime" },
						{ id: "top:1", label: "Wolf Pup" },
						{ id: "top:2", label: "Knight" },
						{ id: "skip", label: "Bỏ qua" },
					],
				}}
				catalog={CATALOG}
				onChoose={() => undefined}
			/>
		</>
	),
	play: async ({ canvasElement }) => {
		const view = canvasElement.ownerDocument.defaultView ?? window;
		const before = { width: view.innerWidth, height: view.innerHeight };
		await page.viewport(1024, 600);
		try {
			const doc = canvasElement.ownerDocument;
			const dialog = await within(doc.body).findByRole("dialog");
			await waitFor(() => expect(overlay(canvasElement)).not.toBeNull());
			for (const button of within(dialog).getAllByRole("button")) {
				await expect(button.getBoundingClientRect().height).toBeGreaterThan(0);
			}
			const overlayZ = Number(getComputedStyle(overlay(canvasElement)!).zIndex);
			await expect(Number.isFinite(overlayZ)).toBe(true);
			const dialogZ = stackingZ(dialog);
			await expect(dialogZ).not.toBeNull();
			await expect(overlayZ).toBeLessThan(dialogZ!);
			const backdrop = doc.querySelector('[data-scope="dialog"][data-part="backdrop"]');
			await expect(backdrop).not.toBeNull();
			await expect(overlayZ).toBeLessThan(stackingZ(backdrop)!);
		} finally {
			await page.viewport(before.width, before.height);
		}
	},
};

/** Claude cast it: the line names Claude in English; a live switch re-renders it. */
export const English: Story = {
	args: { opponent: { revealed: reveal("slime") } },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const body = within(canvasElement.ownerDocument.body);
		await expect(await body.findByText("Claude revealed the top card of the deck")).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(body.getByText("Claude lật lá đầu deck")).toBeInTheDocument());
	},
};
