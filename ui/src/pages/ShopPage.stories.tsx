import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import type { CardInfo } from "@/types";
import { CATALOG } from "@/fixtures/cards";
import { uiLangStory } from "@/fixtures";
import { PACK_BASE, PACK_SECOND } from "@/fixtures/packs";
import { ApiError } from "@/apis";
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

/**
 * One pack: the screen shows only its name, size, price and the two buttons; the odds and the card
 * list wait in the details dialog. Esc closes the dialog first, then goes back to the start screen.
 */
export const OnePack: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("heading", { name: "Gói Khởi Đầu" });
		await expect(canvas.getByRole("button", { name: "Mở gói" })).toBeVisible();
		await expect(canvas.queryByRole("table", { name: /4 lá/ })).toBeNull();
		await expect(canvas.queryByRole("button", { name: "Gói sau" })).toBeNull();
		await userEvent.click(canvas.getByRole("button", { name: "Chi tiết" }));
		const dialog = await screen.findByRole("dialog", { name: "Gói Khởi Đầu" });
		await waitFor(() => expect(within(dialog).getByRole("table", { name: /4 lá/ })).toBeVisible());
		// The printing rule line was dropped (owner, 2026-11-28).
		await expect(within(dialog).queryByText(/chia đều cho các bản in đặc biệt/)).toBeNull();
		// Names come from the catalogue; a card it lacks (bas-002) falls back to its id.
		await userEvent.click(within(dialog).getByRole("tab", { name: /Lá trong gói/ }));
		await waitFor(() => expect(within(dialog).getByText("Rồng Lửa")).toBeVisible());
		await expect(within(dialog).queryByText("bas-030")).toBeNull();
		await expect(within(dialog).getByText("bas-002")).toBeVisible();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		await expect(onBack).not.toHaveBeenCalled();
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** `I` opens the details and `I` closes them again, without leaving the shop. */
export const DetailsByKey: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("heading", { name: "Gói Khởi Đầu" });
		await userEvent.keyboard("i");
		const dialog = await screen.findByRole("dialog", { name: "Gói Khởi Đầu" });
		await waitFor(() => expect(within(dialog).getByRole("table", { name: /4 lá/ })).toBeVisible());
		await userEvent.keyboard("i");
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		await expect(onBack).not.toHaveBeenCalled();
	},
};

/** The odds shown are the fixture's numbers (common 61), not constants in the component. */
export const OddsFromApi: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Chi tiết" }));
		const dialog = await screen.findByRole("dialog");
		const table = await within(dialog).findByRole("table", { name: /4 lá/ });
		await expect(within(table).getByRole("row", { name: /Thường/ })).toHaveTextContent("61%");
		await expect(within(table).getByRole("row", { name: /Huyền thoại/ })).toHaveTextContent("2%");
		// The printing table is the fixture's too (foil 34), in the server's order.
		const printing = within(dialog).getByRole("table", { name: "Bản in" });
		await expect(within(printing).getByRole("row", { name: /Foil/ })).toHaveTextContent("34%");
		await expect(within(printing).getAllByRole("row").map((row) => row.textContent)).toEqual(["Thường54%", "Foil34%", "Tràn viền11%", "Manga1%"]);
	},
};

/** Two packs: a dot picks one, the arrows step (and wrap); the details follow the selected pack. */
export const TwoPacks: Story = {
	args: { api: { getPacks: () => Promise.resolve([PACK_BASE, PACK_SECOND]) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: /Gói Tàn Lửa/ }));
		await canvas.findByRole("heading", { name: "Gói Tàn Lửa" });
		await userEvent.click(canvas.getByRole("button", { name: "Gói sau" }));
		await canvas.findByRole("heading", { name: "Gói Khởi Đầu" });
		await userEvent.click(canvas.getByRole("button", { name: "Gói trước" }));
		await canvas.findByRole("heading", { name: "Gói Tàn Lửa" });
		await userEvent.click(canvas.getByRole("button", { name: "Chi tiết" }));
		await expect(within(await screen.findByRole("dialog")).getByRole("table", { name: /3 lá/ })).toHaveTextContent("80%");
	},
};

/** ←/→ change the pack from anywhere on the page, wrapping; Enter then opens the one shown. */
export const ArrowsAndEnter: Story = {
	args: { api: { getPacks: () => Promise.resolve([PACK_BASE, PACK_SECOND]) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("heading", { name: "Gói Khởi Đầu" });
		await userEvent.keyboard("{ArrowLeft}");
		await canvas.findByRole("heading", { name: "Gói Tàn Lửa" });
		await userEvent.keyboard("{ArrowRight}");
		await canvas.findByRole("heading", { name: "Gói Khởi Đầu" });
		await userEvent.keyboard("{ArrowRight}");
		await canvas.findByRole("heading", { name: "Gói Tàn Lửa" });
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvas.getByRole("main", { name: "Mở gói" })).toHaveTextContent("Gói Tàn Lửa"));
		await expect(onBack).not.toHaveBeenCalled();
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

/** Enter on the `Chi tiết` button opens the details, not the pack: a focused button keeps its own Enter. */
export const EnterOnButtonKeepsItsClick: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const details = await canvas.findByRole("button", { name: "Chi tiết" });
		details.focus();
		await userEvent.keyboard("{Enter}");
		await screen.findByRole("dialog", { name: "Gói Khởi Đầu" });
		// The dialog hides the page from assistive tech, so look the shop up by its attribute.
		await expect(canvasElement.querySelector('main[aria-label="Cửa hàng"]')).not.toBeNull();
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
		await expect(await canvas.findByLabelText("Giá: 0 vàng")).toBeVisible();
		await expect(await canvas.findByLabelText("Số dư: 0 vàng")).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Mở gói" }));
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvasElement.querySelector("main")).toHaveAttribute("data-step", "revealing"), { timeout: 3000 });
		await userEvent.keyboard("a");
		await userEvent.click(canvas.getByRole("button", { name: "Về shop" }));
		await expect(await canvas.findByLabelText("Số dư: 5 vàng")).toBeVisible();
	},
};

/** A balance below the price: the button is disabled (no shortfall line: owner, 2026-11-28), and Enter opens nothing. */
export const NotEnoughGold: Story = {
	args: {
		api: {
			getPacks: () => Promise.resolve([{ ...PACK_BASE, price: 100 }]),
			getCollection: () => Promise.resolve({ balance: 60, cards: [] }),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(canvas.getByRole("button", { name: "Mở gói" })).toBeDisabled());
		await expect(canvas.queryByText(/Thiếu .* vàng/)).toBeNull();
		await userEvent.keyboard("{Enter}");
		await expect(canvas.getByRole("main", { name: "Cửa hàng" })).toBeInTheDocument();
	},
};

// A made-up future pack: no shipped pack is coming soon since the MYT pack went on sale (CRD-014).
const COMING_SOON = { ...PACK_BASE, id: "next_booster", name: "Gói Mùa Sau", series: { code: "NXT", name: "Mùa Sau" }, image: undefined, price: 100, cards: {}, coming_soon: true };

/**
 * A coming-soon pack (CRD-006): on the shelf with a "Sắp ra mắt" badge, its price shown, `Mở gói`
 * disabled even with gold to spare, Enter opens nothing, and its card list says it has no card yet.
 */
export const ComingSoon: Story = {
	args: {
		api: {
			getPacks: () => Promise.resolve([COMING_SOON]),
			getCollection: () => Promise.resolve({ balance: 1000, cards: [] }),
		},
		renderOpening: (pack) => <p>opening {pack.id}</p>,
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(canvas.getByRole("button", { name: "Mở gói" })).toBeDisabled());
		await expect(canvas.getAllByText("Sắp ra mắt").length).toBeGreaterThan(0);
		await expect(canvasElement.querySelector("[data-coming-soon]")).not.toBeNull();
		await expect(canvas.getByLabelText("Giá: 100 vàng")).toBeInTheDocument();
		await userEvent.keyboard("{Enter}");
		await expect(canvas.queryByText("opening next_booster")).toBeNull();
		await userEvent.keyboard("i");
		const dialog = await screen.findByRole("dialog");
		await userEvent.click(within(dialog).getByRole("tab", { name: /Lá trong gói/ }));
		await waitFor(() => expect(within(dialog).getByText("Chưa có lá nào")).toBeVisible());
	},
};

/** With the catalogue, the pack's rarest cards with art fan out behind it. */
export const Showcase: Story = {
	args: {
		api: {
			getPacks: () => Promise.resolve([PACK_BASE]),
			getCards: () =>
				Promise.resolve({
					"bas-030": { ...CATALOG.goblin_scout, id: "bas-030", name: "Rồng Lửa", printings: [{ style: "normal" as const, image: "/fixtures/goblin.svg" }] },
				} as Record<string, CardInfo>),
		},
	},
	play: async ({ canvasElement }) => {
		await within(canvasElement).findByRole("heading", { name: "Gói Khởi Đầu" });
		await waitFor(() => expect(canvasElement.querySelectorAll('[data-part="showcase-card"]').length).toBeGreaterThan(0));
	},
};

const BAS_LEGENDS = ["legendary_dragon", "goblin_king", "knight_commander", "sylvan_sovereign"];

/** The shipped BAS pack with its own art and its four legendaries fanned out (art from `data/cards/images`), beside a pack with no art. */
export const BasPackLook: Story = {
	args: {
		api: {
			getPacks: () =>
				Promise.resolve([
					{
						...PACK_BASE,
						id: "bas_booster",
						name: "Gói Thế giới Huyền ảo",
						series: { code: "BAS", name: "Thế giới Huyền ảo" },
						price: 100,
						image: "/cards/img/pack_bas_booster.webp",
						cards: { ...PACK_BASE.cards, legendary: BAS_LEGENDS.map((id) => ({ id, printings: ["normal" as const] })) },
					},
					PACK_SECOND,
				]),
			getCards: () =>
				Promise.resolve(
					Object.fromEntries(
						BAS_LEGENDS.map((id) => [id, { ...CATALOG.goblin_scout, id, name: id, printings: [{ style: "normal" as const, image: `/cards/img/${id}.webp` }] }]),
					) as Record<string, CardInfo>,
				),
			getCollection: () => Promise.resolve({ balance: 1000, cards: [] }),
		},
	},
	play: async ({ canvasElement }) => {
		await within(canvasElement).findByRole("heading", { name: "Gói Thế giới Huyền ảo" });
		await waitFor(() => expect(canvasElement.querySelectorAll('[data-part="showcase-card"]')).toHaveLength(4));
	},
};

/** In the details, hovering (or focusing) a card in the list shows its face; the odds rows carry a bar. */
export const CardPreviewInDetails: Story = {
	args: {
		api: {
			getPacks: () => Promise.resolve([PACK_BASE]),
			getCards: () =>
				Promise.resolve({
					"bas-030": { ...CATALOG.goblin_scout, id: "bas-030", name: "Rồng Lửa", printings: [{ style: "normal" as const, image: "/fixtures/goblin.svg" }] },
				} as Record<string, CardInfo>),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Chi tiết" }));
		const dialog = await screen.findByRole("dialog");
		await waitFor(() => expect(dialog.querySelectorAll("[data-odds-bar]").length).toBeGreaterThan(0));
		await userEvent.click(within(dialog).getByRole("tab", { name: /Lá trong gói/ }));
		const name = await within(dialog).findByText("Rồng Lửa");
		await userEvent.hover(name);
		await waitFor(() => expect(document.querySelector("[data-card-preview] img")).not.toBeNull());
		// Closing on pointer leave is Ark's HoverCard: user-event's synthetic hover does not trigger it inside a modal, so
		// it was checked with a real mouse (Playwright, 2026-11-28: open on hover, closed after moving away).
		// A card the catalogue lacks (bas-002) has no preview to show: plain text, nothing to focus.
		await expect(within(dialog).getByText("bas-002")).not.toHaveAttribute("tabindex");
		await expect(name).toHaveAttribute("tabindex", "0");
	},
};

const MANY_CARDS = Array.from({ length: 48 }, (_, at) => ({ id: `long-${at}`, printings: ["normal" as const] }));

/** A long card list scrolls with ↓ / ↑ and PageDown while focus is on the tab, not only with the mouse wheel. */
export const DetailsScrollByKeys: Story = {
	args: { api: { getPacks: () => Promise.resolve([{ ...PACK_BASE, cards: { common: MANY_CARDS } }]) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Chi tiết" }));
		const dialog = await screen.findByRole("dialog");
		const tab = within(dialog).getByRole("tab", { name: /Lá trong gói/ });
		await userEvent.click(tab);
		await within(dialog).findByText("long-47");
		const body = dialog.querySelector<HTMLElement>(".chakra-dialog__body") ?? within(dialog).getByText("long-0").closest<HTMLElement>("[data-scope=dialog][data-part=body]");
		await expect(body).not.toBeNull();
		await expect(body!.scrollTop).toBe(0);
		tab.focus();
		await userEvent.keyboard("{PageDown}");
		await waitFor(() => expect(body!.scrollTop).toBeGreaterThan(0));
		const after = body!.scrollTop;
		await userEvent.keyboard("{ArrowUp}");
		await waitFor(() => expect(body!.scrollTop).toBeLessThan(after));
	},
};

/** The shop in English: wallet, buy button, price, the details dialog; a refused open shows the English text. The pack shows its English name. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	args: {
		api: {
			getPacks: () => Promise.resolve([PACK_BASE]),
			getCards: () => Promise.resolve(CATALOGUE),
			getCollection: () => Promise.resolve({ balance: 250, cards: [] }),
			openPack: () => Promise.reject(new ApiError("Không đủ tiền để mở gói", 402, "insufficient_funds")),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("heading", { name: "Starter Pack" });
		await expect(await canvas.findByRole("status", { name: "Balance: 250 gold" })).toHaveTextContent("Gold");
		await expect(canvas.getByText("5 cards per pack")).toBeVisible();
		await expect(canvas.getByLabelText("Price: 0 gold")).toHaveTextContent("Gold");
		await userEvent.click(canvas.getByRole("button", { name: "Details" }));
		const dialog = await screen.findByRole("dialog", { name: "Starter Pack" });
		await waitFor(() => expect(within(dialog).getByRole("table", { name: /4 cards/ })).toBeVisible());
		await expect(within(dialog).getByRole("table", { name: "Printings" })).toBeVisible();
		await expect(within(dialog).getByRole("tab", { name: "Odds" })).toBeVisible();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
		await userEvent.click(canvas.getByRole("button", { name: "Open pack" }));
		await userEvent.keyboard("{Enter}");
		await expect(await canvas.findByRole("alert", undefined, { timeout: 4000 })).toHaveTextContent("Not enough gold to open the pack");
	},
};
