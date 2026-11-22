import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, within } from "storybook/test";
import { PACK_BASE } from "@/fixtures/packs";
import { App } from "./App";

const meta = { title: "App/Routing", component: App } satisfies Meta<typeof App>;

export default meta;
type Story = StoryObj<typeof meta>;

/** `#shop` is the shop, never a match id. */
export const ShopHash: Story = {
	beforeEach: () => {
		const originalFetch = window.fetch;
		const originalHash = location.hash;
		window.fetch = (async () => new Response(JSON.stringify([PACK_BASE]), { status: 200, headers: { "Content-Type": "application/json" } })) as typeof fetch;
		history.replaceState(null, "", "#shop");
		return () => {
			window.fetch = originalFetch;
			history.replaceState(null, "", originalHash || location.pathname + location.search);
		};
	},
	render: () => <App key="shop" />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("main", { name: "Cửa hàng" })).toBeVisible();
		await expect(await canvas.findByRole("button", { name: "Mở gói" })).toBeVisible();
		await expect(location.hash).toBe("#shop");
	},
};
