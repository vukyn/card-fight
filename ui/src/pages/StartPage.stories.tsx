import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import type { DeckOption } from "@/components/duel";
import { ApiError, type CreateMatchRequest } from "@/apis";
import { StartPage } from "@/pages";
import { CATALOG, uiLangStory } from "@/fixtures";

const DECKS: DeckOption[] = [
	{ key: "aggro", name: "Aggro" },
	{ key: "balanced", name: "Balanced" },
	{ key: "control", name: "Control" },
];

const onStarted = fn();
/** First call: a match is unfinished (409). With `force`: created. */
const createMatch = fn(async (request: CreateMatchRequest) =>
	request.force ? { id: "m2" } : { conflict: new ApiError("Một ván khác đang chạy", 409) },
);
const api = { getDecks: () => Promise.resolve(DECKS), createMatch };

const meta = {
	title: "Pages/StartPage",
	component: StartPage,
	args: { onStarted, api },
	beforeEach: () => {
		onStarted.mockClear();
		createMatch.mockClear();
	},
} satisfies Meta<typeof StartPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Decks by keyboard: ←→ changes a deck, ↓ moves on, Enter on the button starts. */
export const Keyboard: Story = {
	args: { api: { ...api, createMatch: fn(async () => ({ id: "m1" })) } },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const mine = await canvas.findByRole("radiogroup", { name: "Deck của bạn" });
		await waitFor(() => expect(within(mine).getByRole("radio", { checked: true })).toHaveFocus());
		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(within(mine).getByRole("radio", { checked: true })).toHaveTextContent("Balanced"));
		await userEvent.keyboard("{ArrowDown}{ArrowLeft}{ArrowDown}");
		await waitFor(() => expect(canvas.getByRole("button", { name: /Bắt đầu/ })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(args.api!.createMatch).toHaveBeenCalledWith({ human_deck: "balanced", agent_deck: "balanced", force: false }));
		await expect(onStarted).toHaveBeenCalledWith("m1");
	},
};

/** A 409 asks before stopping the old match; Enter confirms and retries with `force`. */
export const Conflict: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const body = within(document.body);
		await canvas.findByRole("radio", { name: "Aggro", checked: true });
		await userEvent.click(canvas.getByRole("button", { name: /Bắt đầu/ }));
		const dialog = await body.findByRole("alertdialog");
		await expect(dialog).toHaveTextContent("Một ván khác đang chạy. Dừng ván/agent cũ và tạo ván mới?");
		// Confirming kills a running post-game review too: say so, and never make it one keystroke.
		await expect(dialog).toHaveTextContent("Xác nhận sẽ dừng agent và review đang chạy — bài học của ván trước sẽ không được lưu.");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		const confirm = within(dialog).getByRole("button", { name: "Dừng và tạo ván mới" });
		await userEvent.tab();
		await expect(confirm).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(createMatch).toHaveBeenCalledTimes(2));
		await expect(createMatch).toHaveBeenLastCalledWith({ human_deck: "aggro", agent_deck: "control", force: true });
		await expect(onStarted).toHaveBeenCalledWith("m2");
	},
};

/** Esc on the conflict question keeps the old match: nothing is retried. */
export const ConflictCancel: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const body = within(document.body);
		await canvas.findByRole("radio", { name: "Aggro", checked: true });
		await userEvent.click(canvas.getByRole("button", { name: /Bắt đầu/ }));
		await body.findByRole("alertdialog");
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(body.queryByRole("alertdialog")).toBeNull());
		await expect(createMatch).toHaveBeenCalledTimes(1);
		await expect(onStarted).not.toHaveBeenCalled();
	},
};

/** After "Ván mới" on an unfinished match the player already agreed: start goes straight to `force`. */
export const Forced: Story = {
	args: { force: true },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("radio", { name: "Aggro", checked: true });
		await userEvent.click(canvas.getByRole("button", { name: /Bắt đầu/ }));
		await waitFor(() => expect(onStarted).toHaveBeenCalledWith("m2"));
		await expect(createMatch).toHaveBeenCalledTimes(1);
	},
};

/** The shop entry asks the app to move to `#shop`. */
export const ShopEntry: Story = {
	args: { onShop: fn() },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Cửa hàng" }));
		await expect(args.onShop).toHaveBeenCalledTimes(1);
	},
};

/** The catalogue entry asks the app to move to `#cards`. */
export const CardsEntry: Story = {
	args: { onCards: fn() },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Tra cứu bài" }));
		await expect(args.onCards).toHaveBeenCalledTimes(1);
	},
};

/** The settings entry asks the app to move to `#settings`; with all five entries the fifth wraps onto its own row. */
export const SettingsEntry: Story = {
	args: { onShop: fn(), onDecks: fn(), onCards: fn(), onSettings: fn() },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Cài đặt" }));
		await expect(args.onSettings).toHaveBeenCalledTimes(1);
		// No entry squeezes its label: each keeps at least its own width.
		for (const name of ["Cách chơi", "Cửa hàng", "Bộ deck", "Tra cứu bài", "Cài đặt"]) {
			const button = canvas.getByRole("button", { name });
			await expect(button.scrollWidth).toBeLessThanOrEqual(button.clientWidth);
		}
	},
};

/** `Cách chơi` opens the rules guide; its example cards borrow art from the catalogue. */
export const HowToPlay: Story = {
	args: { api: { ...api, getCards: () => Promise.resolve(CATALOG) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Cách chơi" }));
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await waitFor(() => expect(dialog.querySelector('[data-card="elite_swordsman"] img')).not.toBeNull());
		await userEvent.click(within(dialog).getByRole("button", { name: "Đã hiểu" }));
		await waitFor(() => expect(screen.queryByRole("dialog", { name: "Cách chơi" })).toBeNull());
	},
};

/** The signed-in name shows with `Đăng xuất`, which asks the app to log out. */
export const Account: Story = {
	args: { username: "vu", onLogout: fn() },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("vu")).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Đăng xuất" }));
		await expect(args.onLogout).toHaveBeenCalledTimes(1);
	},
};

/** Your own decks follow the shipped ones in your picker, marked `của tôi`; Claude's picker lists shipped decks only. */
export const MyDecks: Story = {
	args: {
		onDecks: fn(),
		api: {
			...api,
			createMatch: fn(async () => ({ id: "m3" })),
			getDecks: () => Promise.resolve([...DECKS, { key: "my:7", name: "Bầy Goblin", mine: true }]),
		},
	},
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const mine = await canvas.findByRole("radiogroup", { name: "Deck của bạn" });
		const claude = canvas.getByRole("radiogroup", { name: "Deck của Claude" });
		await waitFor(() => expect(within(mine).getAllByRole("radio")).toHaveLength(4));
		const own = within(mine).getByRole("radio", { name: /Bầy Goblin/ });
		await expect(own.querySelector("[data-mine]")).toHaveTextContent("của tôi");
		await expect(within(claude).getAllByRole("radio")).toHaveLength(3);
		await expect(within(claude).queryByRole("radio", { name: /Bầy Goblin/ })).toBeNull();
		// Claude's default is the last shipped deck, never yours.
		await expect(within(claude).getByRole("radio", { checked: true })).toHaveTextContent("Control");
		await userEvent.click(own);
		await userEvent.click(canvas.getByRole("button", { name: "Bắt đầu đấu với Claude" }));
		await waitFor(() => expect(args.api?.createMatch).toHaveBeenCalledWith({ human_deck: "my:7", agent_deck: "control", force: false }));
		await userEvent.click(canvas.getByRole("button", { name: "Bộ deck" }));
		await expect(args.onDecks).toHaveBeenCalledTimes(1);
	},
};

/** The menu and the unfinished-match question in English. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	args: {
		username: "vu",
		onShop: fn(),
		onCards: fn(),
		onDecks: fn(),
		onSettings: fn(),
		onLogout: fn(),
		api: {
			getDecks: () => Promise.resolve(DECKS),
			createMatch: fn(async (request: CreateMatchRequest) => (request.force ? { id: "m2" } : { conflict: new ApiError("Một ván khác đang chạy", 409, "match_running") })),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const body = within(document.body);
		await canvas.findByRole("radio", { name: "Aggro", checked: true });
		for (const name of ["Shop", "Card Catalog", "Decks", "Settings", "How to Play", "Log out"]) {
			await expect(canvas.getByRole("button", { name })).toBeVisible();
		}
		await userEvent.click(canvas.getByRole("button", { name: /Start a match/ }));
		const dialog = await body.findByRole("alertdialog");
		await expect(dialog).toHaveTextContent("The previous match is not finished");
		await expect(dialog).toHaveTextContent("A match is already running. Stop the old match and agent, and start a new match?");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Cancel" })).toBeVisible());
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Stop and start a new match" })).toBeVisible());
	},
};

/** A refused account-deck start names the card, never its id (the catalogue loads for the error). */
export const DeckRefusedNamesCard: Story = {
	args: {
		api: {
			...api,
			getCards: () => Promise.resolve(CATALOG),
			createMatch: fn(async () => {
				throw new ApiError("Squire bị cấm", 400, "deck_banned", { card: "squire" });
			}),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("radio", { name: "Aggro", checked: true });
		await userEvent.click(canvas.getByRole("button", { name: /Bắt đầu/ }));
		await waitFor(() => expect(canvas.getByText(/bị cấm/)).toHaveTextContent("Squire bị cấm"));
		await expect(canvas.queryByText(/squire bị cấm/)).toBeNull();
	},
};
