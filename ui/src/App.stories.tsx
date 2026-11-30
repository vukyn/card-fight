import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { PACK_BASE } from "@/fixtures/packs";
import { App } from "./App";

const meta = { title: "App/Routing", component: App } satisfies Meta<typeof App>;

/** Fakes the server and starts at `hash`; restores both after the story. */
const serve = (hash: string, signedIn = true) => {
	const originalFetch = window.fetch;
	const originalHash = location.hash;
	window.fetch = (async (input: RequestInfo | URL) => {
		const url = String(input);
		if (url.includes("/api/auth/me") && !signedIn) return new Response(JSON.stringify({ error: "Chưa đăng nhập" }), { status: 401, headers: { "Content-Type": "application/json" } });
		const body = url.includes("/api/auth/me") ? { username: "vu" } : url.includes("/api/packs") ? [PACK_BASE] : [];
		return new Response(JSON.stringify(body), { status: 200, headers: { "Content-Type": "application/json" } });
	}) as typeof fetch;
	history.replaceState(null, "", hash || location.pathname + location.search);
	return () => {
		window.fetch = originalFetch;
		history.replaceState(null, "", originalHash || location.pathname + location.search);
	};
};

export default meta;
type Story = StoryObj<typeof meta>;

/** `#shop` is the shop, never a match id. */
export const ShopHash: Story = {
	beforeEach: () => serve("#shop"),
	render: () => <App key="shop" />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("main", { name: "Cửa hàng" })).toBeVisible();
		await expect(await canvas.findByRole("button", { name: "Mở gói" })).toBeVisible();
		await expect(location.hash).toBe("#shop");
	},
};

/** The start screen's `Cửa hàng` button is wired in the real App: click it, land on the shop. */
export const StartToShop: Story = {
	beforeEach: () => serve(""),
	render: () => <App key="start" />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Cửa hàng" }));
		await expect(await canvas.findByRole("main", { name: "Cửa hàng" })).toBeVisible();
		await waitFor(() => expect(location.hash).toBe("#shop"));
	},
};

/** The start screen's `Cài đặt` button is wired in the real App: click it, land on `#settings`; Esc goes back. */
export const StartToSettings: Story = {
	beforeEach: () => serve(""),
	render: () => <App key="start-settings" />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Cài đặt" }));
		await expect(await canvas.findByRole("main", { name: "Cài đặt" })).toBeVisible();
		await waitFor(() => expect(location.hash).toBe("#settings"));
		await userEvent.keyboard("{Escape}");
		await expect(await canvas.findByRole("button", { name: "Cài đặt" })).toBeVisible();
		await expect(location.hash).toBe("");
	},
};

/** `#settings` is the settings page, never a match id, and a reload keeps it. */
export const SettingsHash: Story = {
	beforeEach: () => serve("#settings"),
	render: () => <App key="settings" />,
	play: async ({ canvasElement }) => {
		await expect(await within(canvasElement).findByRole("main", { name: "Cài đặt" })).toBeVisible();
		await expect(location.hash).toBe("#settings");
	},
};

/** No session: the login screen, not the start screen. */
export const LoggedOut: Story = {
	beforeEach: () => serve("", false),
	render: () => <App key="loggedout" />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("main", { name: "Đăng nhập" })).toBeVisible();
		await expect(canvas.queryByRole("button", { name: "Cửa hàng" })).toBeNull();
	},
};
