import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import type { DecksPageApi } from "@/pages";
import { DecksPage } from "@/pages";
import { CATALOG, CATALOG_VI } from "@/fixtures/cards";
import { ApiError } from "@/apis";
import { uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks";
import { KEYWORDS } from "@/fixtures/keywords";
import type { MyDeckSummary } from "@/types";

const DECKS: MyDeckSummary[] = [
	{ id: 1, name: "Bầy Goblin", updated_at: "2026-11-25T08:00:00Z", size: 30 },
	{ id: 2, name: "Rồng lửa", updated_at: "2026-11-24T08:00:00Z", size: 30 },
];

/** An in-memory draft store, so the story can see what the page left behind. */
function memoryStorage(seed: Record<string, string> = {}): Storage {
	const items = new Map(Object.entries(seed));
	return {
		get length() {
			return items.size;
		},
		clear: () => items.clear(),
		getItem: (key) => items.get(key) ?? null,
		key: (index) => [...items.keys()][index] ?? null,
		removeItem: (key) => void items.delete(key),
		setItem: (key, value) => void items.set(key, value),
	};
}

const onBack = fn();
const deleteMyDeck = fn(async () => undefined);

const api = (decks: MyDeckSummary[]): DecksPageApi => ({
	getCards: () => Promise.resolve(CATALOG),
	getKeywords: () => Promise.resolve(KEYWORDS),
	getCollection: () => Promise.resolve({ balance: 5, cards: [{ card_id: "archer", printing: "normal", count: 3 }] }),
	getMyDecks: () => Promise.resolve(decks),
	getMyDeck: (id) => Promise.resolve({ id, name: decks.find((deck) => deck.id === id)?.name ?? "", cards: [{ card_id: "archer", printing: "normal", count: 3 }] }),
	createMyDeck: () => Promise.resolve({ id: 9 }),
	updateMyDeck: (id) => Promise.resolve({ id }),
	deleteMyDeck,
});

const meta = {
	title: "Pages/DecksPage",
	component: DecksPage,
	args: { onBack, api: api(DECKS) },
	beforeEach: () => {
		onBack.mockClear();
		deleteMyDeck.mockClear();
		// The settings store is shared by every story: each one starts, and leaves, at the defaults.
		updateSettings({ cardNameLang: "en", cardTextLang: "vi" });
		return () => updateSettings({ cardNameLang: "en", cardTextLang: "vi" });
	},
} satisfies Meta<typeof DecksPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** The account's decks with their size; `Sửa` opens one in the editor, Esc on the list leaves the page. */
export const List: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const list = await canvas.findByRole("list", { name: "Deck của tôi" });
		await expect(within(list).getAllByRole("listitem")).toHaveLength(2);
		await expect(within(list).getByText("Bầy Goblin")).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Sửa Rồng lửa" }));
		await expect(await canvas.findByRole("heading", { name: "Sửa deck: Rồng lửa" })).toBeVisible();
		await expect(canvas.getByText("3 / 30")).toBeVisible();
		// The editor is clean: Esc goes straight back to the list, and a second Esc leaves the page.
		await userEvent.keyboard("{Escape}");
		await canvas.findByRole("list", { name: "Deck của tôi" });
		await expect(onBack).not.toHaveBeenCalled();
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** No deck yet: a hint and `Tạo deck`, which opens an empty editor. */
export const Empty: Story = {
	args: { api: api([]) },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText(/Bạn chưa có deck nào/)).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Tạo deck" }));
		await expect(await canvas.findByRole("heading", { name: "Tạo deck" })).toBeVisible();
		await expect(canvas.getByText("0 / 30")).toBeVisible();
	},
};

/**
 * Card names in Vietnamese: the editor's tiles show `name_vi`, and its search still finds a card by its English name
 * ("wolf pup") as well as by its Vietnamese one.
 */
export const VietnameseNamesSearch: Story = {
	// The editor lists owned cards only, so the collection holds the wolf pup.
	args: {
		api: {
			...api([]),
			getCards: () => Promise.resolve(CATALOG_VI),
			getCollection: () => Promise.resolve({ balance: 5, cards: [{ card_id: "archer", printing: "normal", count: 3 }, { card_id: "wolf_pup", printing: "normal", count: 2 }] }),
		},
	},
	beforeEach: () => {
		updateSettings({ cardNameLang: "vi" });
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Tạo deck" }));
		const tileIds = () => Array.from(canvasElement.querySelectorAll<HTMLElement>("[data-catalog-tile]")).map((tile) => tile.getAttribute("data-catalog-tile"));
		const search = await canvas.findByLabelText("Tìm lá bài");
		await userEvent.type(search, "wolf pup");
		await waitFor(() => expect(tileIds()).toEqual(["wolf_pup"]));
		await expect(canvasElement.querySelector('[data-catalog-tile="wolf_pup"]')).toHaveTextContent("Sói Con");
		await userEvent.clear(search);
		await userEvent.type(search, "sói con");
		await waitFor(() => expect(tileIds()).toEqual(["wolf_pup"]));
	},
};

const DELETE_DRAFTS = memoryStorage({ "cf:deck-draft:vu:1": JSON.stringify({ name: "Bầy Goblin", cards: [] }), "cf:deck-draft:vu:2": "{}" });

/** `Xoá` asks `Xoá deck "<tên>"?`; Huỷ keeps the deck, Xoá deletes it and drops that deck's draft only. */
export const DeleteConfirm: Story = {
	args: { username: "vu", draftStorage: DELETE_DRAFTS },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(await canvas.findByRole("button", { name: "Xoá Bầy Goblin" }));
		const dialog = await screen.findByRole("alertdialog", { name: 'Xoá deck "Bầy Goblin"?' });
		await userEvent.click(within(dialog).getByRole("button", { name: "Huỷ" }));
		await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
		await expect(deleteMyDeck).not.toHaveBeenCalled();
		await userEvent.click(canvas.getByRole("button", { name: "Xoá Bầy Goblin" }));
		const again = await screen.findByRole("alertdialog", { name: 'Xoá deck "Bầy Goblin"?' });
		await userEvent.click(within(again).getByRole("button", { name: "Xoá" }));
		await waitFor(() => expect(deleteMyDeck).toHaveBeenCalledWith(1));
		await waitFor(() => expect(DELETE_DRAFTS.getItem("cf:deck-draft:vu:1")).toBeNull());
		await expect(DELETE_DRAFTS.getItem("cf:deck-draft:vu:2")).not.toBeNull();
	},
};

/** The page cannot load (collection down): the error and `Thử lại`. */
export const LoadError: Story = {
	args: { api: { ...api(DECKS), getCollection: () => Promise.reject(new Error("Error 500")) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const alert = await canvas.findByRole("alert");
		await expect(alert).toHaveTextContent("Không tải được bộ deck");
		await expect(within(alert).getByRole("button", { name: "Thử lại" })).toBeVisible();
	},
};

const TWENTY = ["goblin_scout", "slime", "wolf_pup", "bat_swarm", "goblin_warrior", "shield_bearer", "archer"].flatMap((id, at) => (at < 6 ? [{ card_id: id, printing: "normal" as const, count: 3 }] : [{ card_id: id, printing: "normal" as const, count: 2 }]));

/** List and editor chrome in English; a save the server refuses shows the English text of its code. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	args: {
		api: {
			...api(DECKS),
			getCollection: () => Promise.resolve({ balance: 5, cards: TWENTY.map((line) => ({ card_id: line.card_id, printing: "normal" as const, count: 3 })) }),
			getMyDeck: (id) => Promise.resolve({ id, name: "Bầy Goblin", cards: TWENTY }),
			updateMyDeck: () => Promise.reject(new ApiError("Deck cần ít nhất 20 lá (đang có 19)", 400, "deck_too_small", { min: 20, count: 19 })),
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("heading", { name: "Decks" })).toBeVisible();
		const list = await canvas.findByRole("list", { name: "My decks" });
		await expect(within(list).getAllByText("30 cards")).toHaveLength(2);
		await expect(canvas.getByRole("button", { name: "New deck" })).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Edit Bầy Goblin" }));
		await expect(await canvas.findByRole("heading", { name: "Edit deck: Bầy Goblin" })).toBeVisible();
		await expect(canvas.getByRole("button", { name: "Back to the list" })).toBeVisible();
		await expect(canvas.getByLabelText("Deck name")).toBeVisible();
		await userEvent.click(await canvas.findByRole("button", { name: "Save" }));
		await expect(await canvas.findByText("A deck needs at least 20 cards (it has 19)")).toBeVisible();
		await expect(canvas.getByText("Could not save the deck")).toBeVisible();
	},
};
