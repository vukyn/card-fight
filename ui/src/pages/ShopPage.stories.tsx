import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import type { CardInfo } from "@/types";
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
		await expect(canvas.getByText("Mỗi bản in đặc biệt 5%, còn lại là bản thường")).toBeVisible();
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

/** Tab reaches `Mở gói` and Enter opens (here: the placeholder). */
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
