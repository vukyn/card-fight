import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import type { CardInfo } from "@/types";
import { CATALOG } from "@/fixtures/cards";
import { PACK_BASE, PACK_SECOND } from "@/fixtures/packs";
import { ShopPage } from "@/pages";

const onBack = fn();
const CATALOGUE = Object.fromEntries(
	[["bas-030", "Rồng Lửa"], ["bas-001", "Chuột Đồng"]].map(([id, name]) => [id, { id, name }]),
) as unknown as Record<string, CardInfo>;

const meta = {
	title: "Pages/ShopPage",
	component: ShopPage,
	args: { onBack, api: { getPacks: () => Promise.resolve([PACK_BASE]), getCards: () => Promise.resolve(CATALOGUE) } },
	beforeEach: () => onBack.mockClear(),
} satisfies Meta<typeof ShopPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** One pack: odds, card list and the open button. Esc goes back to the start screen. */
export const OnePack: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("heading", { name: "Gói Khởi Đầu" });
		await expect(canvas.getByRole("button", { name: "Mở gói" })).toBeVisible();
		await expect(canvas.getByText(/chia đều cho các bản in đặc biệt/)).toBeVisible();
		// Names come from the catalogue; a card it lacks (bas-002) falls back to its id.
		await expect(await canvas.findByText("Rồng Lửa")).toBeVisible();
		await expect(canvas.queryByText("bas-030")).toBeNull();
		await expect(canvas.getByText("bas-002")).toBeVisible();
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** The odds shown are the fixture's numbers (common 61), not constants in the component. */
export const OddsFromApi: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const table = await canvas.findByRole("table", { name: /4 lá/ });
		await expect(within(table).getByRole("row", { name: /Thường/ })).toHaveTextContent("61%");
		await expect(within(table).getByRole("row", { name: /Huyền thoại/ })).toHaveTextContent("2%");
		// The printing table is the fixture's too (foil 34), in the server's order.
		const printing = canvas.getByRole("table", { name: "Bản in" });
		await expect(within(printing).getByRole("row", { name: /Foil/ })).toHaveTextContent("34%");
		await expect(within(printing).getAllByRole("row").map((row) => row.textContent)).toEqual(["Thường54%", "Foil34%", "Tràn viền11%", "Manga1%"]);
	},
};

/** Two packs: choosing another swaps the odds. */
export const TwoPacks: Story = {
	args: { api: { getPacks: () => Promise.resolve([PACK_BASE, PACK_SECOND]) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: /Gói Tàn Lửa/ }));
		await canvas.findByRole("heading", { name: "Gói Tàn Lửa" });
		await expect(canvas.getByRole("table", { name: /3 lá/ })).toHaveTextContent("80%");
	},
};

export const Loading: Story = {
	args: { api: { getPacks: () => new Promise(() => undefined) } },
	play: async ({ canvasElement }) => {
		await expect(await within(canvasElement).findByRole("status")).toHaveTextContent("Đang tải");
	},
};

export const LoadError: Story = {
	args: { api: { getPacks: () => Promise.reject(new Error("Mất kết nối")) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("alert")).toHaveTextContent("Mất kết nối");
		await expect(canvas.getByRole("button", { name: "Thử lại" })).toBeVisible();
	},
};

/** Tab reaches `Mở gói` and Enter opens the pack (the opening, waiting for its tear). */
export const KeyboardOnly: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("button", { name: "Mở gói" });
		const open = canvas.getByRole("button", { name: "Mở gói" });
		for (let step = 0; step < 6 && document.activeElement !== open; step++) await userEvent.tab();
		await expect(open).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvas.getByRole("main", { name: "Mở gói" })).toHaveTextContent("Gói Khởi Đầu"));
		await expect(onBack).not.toHaveBeenCalled();
	},
};

/** Enter on a pack tile picks that pack and opens it at once; a click on a tile only picks it. */
export const EnterOnTileOpens: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const group = await canvas.findByRole("group", { name: "Các gói bài" });
		const tile = within(group).getAllByRole("button")[0];
		await userEvent.click(tile);
		await expect(canvas.getByRole("main", { name: "Cửa hàng" })).toBeVisible();
		await expect(tile).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvas.getByRole("main", { name: "Mở gói" })).toHaveTextContent("Gói Khởi Đầu"));
		await expect(onBack).not.toHaveBeenCalled();
	},
};

/** `renderOpening` takes over the page once a pack is opened. */
export const CustomOpening: Story = {
	args: { renderOpening: (pack, back) => <button onClick={back}>opening {pack.id}</button> },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Mở gói" }));
		await userEvent.click(await canvas.findByRole("button", { name: "opening base" }));
		await canvas.findByRole("button", { name: "Mở gói" });
	},
};

/** The whole loop from the shop with the keyboard: open, tear, flip all, back to the shop. Art comes from the catalogue. */
export const OpenAndReturn: Story = {
	args: {
		api: {
			getPacks: () => Promise.resolve([PACK_BASE]),
			getCards: () => Promise.resolve(CATALOG),
			openPack: () =>
				Promise.resolve([
					{ id: "goblin_scout", printing: "normal" as const, rarity: "common" as const },
					{ id: "knight", printing: "manga" as const, rarity: "epic" as const },
				]),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Mở gói" }));
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvasElement.querySelector("main")).toHaveAttribute("data-step", "revealing"), { timeout: 3000 });
		await userEvent.keyboard("a");
		await expect(canvas.getByRole("button", { name: /Goblin Scout/ })).toBeVisible();
		await expect(canvasElement.querySelector('img[src="/fixtures/goblin.svg"]')).not.toBeNull();
		await userEvent.click(canvas.getByRole("button", { name: "Về shop" }));
		await canvas.findByRole("main", { name: "Cửa hàng" });
		await expect(onBack).not.toHaveBeenCalled();
	},
};

/** The pack shows its price and the account's balance; an open's answer carries the new balance. */
export const PriceAndBalance: Story = {
	args: {
		api: {
			getPacks: () => Promise.resolve([PACK_BASE]),
			getCards: () => Promise.resolve(CATALOG),
			getCollection: () => Promise.resolve({ balance: 0, cards: [] }),
			openPack: () =>
				Promise.resolve({
					cards: [{ id: "goblin_scout", printing: "normal" as const, rarity: "common" as const }],
					balance: 5,
				}),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Giá: 0 vàng")).toBeVisible();
		await expect(await canvas.findByText("Số dư: 0 vàng")).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Mở gói" }));
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvasElement.querySelector("main")).toHaveAttribute("data-step", "revealing"), { timeout: 3000 });
		await userEvent.keyboard("a");
		await userEvent.click(canvas.getByRole("button", { name: "Về shop" }));
		await expect(await canvas.findByText("Số dư: 5 vàng")).toBeVisible();
	},
};
