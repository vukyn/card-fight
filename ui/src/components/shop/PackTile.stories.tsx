import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, within } from "storybook/test";
import { PACK_BASE, PACK_SECOND } from "@/fixtures/packs";
import { PackTile } from "./PackTile";

const meta = {
	title: "Shop/PackTile",
	component: PackTile,
	args: { pack: PACK_BASE },
	decorators: [
		(Story) => (
			<div style={{ padding: 32 }}>
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof PackTile>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Drawn from tokens: series code and name. Hover and focus run the theme's `packBob` keyframes. */
export const Plain: Story = {
	play: async ({ canvasElement }) => {
		const tile = within(canvasElement).getByRole("button", { name: /Gói Khởi Đầu/ });
		await expect(tile).toHaveTextContent("BAS");
		// userEvent cannot drive the CSS :hover state, so keyboard focus stands in for it (same keyframes).
		await userEvent.tab();
		await expect(tile).toHaveFocus();
		await expect(getComputedStyle(tile).animationName).toBe("packBob");
	},
};

/** A pack with art shows the image instead of the pattern. */
export const WithImage: Story = {
	args: { pack: PACK_SECOND, selected: true },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("img")).toHaveAttribute("src", "/cards/img/ember-pack.png");
	},
};

/** Under reduced motion the tile does not bob, hovered or focused. */
export const ReducedMotion: Story = {
	beforeEach: () => {
		const original = window.matchMedia;
		window.matchMedia = ((query: string) => ({
			matches: query.includes("reduce"),
			media: query,
			addEventListener: () => undefined,
			removeEventListener: () => undefined,
			addListener: () => undefined,
			removeListener: () => undefined,
		})) as unknown as typeof window.matchMedia;
		return () => {
			window.matchMedia = original;
		};
	},
	play: async ({ canvasElement }) => {
		const tile = within(canvasElement).getByRole("button", { name: /Gói Khởi Đầu/ });
		await userEvent.tab();
		await expect(tile).toHaveFocus();
		await expect(tile).toHaveAttribute("data-bob", "off");
		await expect(getComputedStyle(tile).animationName).toBe("none");
	},
};
