import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import { DeckEditor } from "@/components/decks";
import { updateSettings, useLocale } from "@/hooks";
import { CATALOG, CATALOG_VI } from "@/fixtures/cards";
import { FACTIONS } from "@/fixtures/factions";
import { KEYWORDS } from "@/fixtures/keywords";
import type { DeckCard, MyDeck } from "@/types";
import type { OwnedCounts } from "@/utils";

/** A fresh in-memory draft store per story, so no story sees another's draft. */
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

// Ten cards owned three times in every printing: enough for any legal deck.
const IDS = ["goblin_scout", "slime", "wolf_pup", "bat_swarm", "goblin_warrior", "shield_bearer", "archer", "stone_golem", "knight", "berserker"];
const PLENTY: OwnedCounts = Object.fromEntries(IDS.map((id) => [id, { normal: 3, foil: 3, fullart: 3, colorless: 3, manga: 3 }]));
const FULL: DeckCard[] = IDS.map((id) => ({ card_id: id, printing: "normal", count: 3 }));
const LEGAL: MyDeck = { id: 4, name: "Bầy Goblin", cards: FULL };

const onSave = fn(async (_body: unknown, id: number | undefined) => ({ id: id ?? 9 }));
const onLeave = fn();

const meta = {
	title: "Decks/Editor",
	component: DeckEditor,
	args: { cards: CATALOG, owned: PLENTY, keywords: KEYWORDS, onSave, onLeave },
	beforeEach: () => {
		onSave.mockClear();
		onLeave.mockClear();
	},
} satisfies Meta<typeof DeckEditor>;

export default meta;
type Story = StoryObj<typeof meta>;

const tiles = (root: HTMLElement) => Array.from(root.querySelectorAll<HTMLElement>("[data-catalog-tile]"));
const lines = (root: HTMLElement) => Array.from(root.querySelectorAll<HTMLElement>("[data-deck-line]"));
const count = (root: HTMLElement) => root.querySelector("[data-deck-count]")?.textContent;

/** The shared `Phe` filter narrows the owned grid: two of the ten owned cards are Rừng. */
export const FactionFilter: Story = {
	args: { factions: FACTIONS },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.selectOptions(within(canvasElement).getByLabelText("Phe"), "forest");
		await waitFor(() => expect(tiles(canvasElement).map((tile) => tile.getAttribute("data-catalog-tile"))).toEqual(["wolf_pup", "stone_golem"]));
	},
};

/** The detail panel names the highlighted card's faction: `Phe: Goblin`; a card with none has no Phe line. */
export const FactionLineInDetail: Story = {
	args: { factions: FACTIONS },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		const phe = () => canvasElement.querySelector("[data-faction]")?.textContent;
		const ids = tiles(canvasElement).map((tile) => tile.getAttribute("data-catalog-tile"));
		const goblin = ids.indexOf("goblin_scout");
		const slime = ids.indexOf("slime");
		const walk = async (from: number, to: number) => {
			for (let i = from; i !== to; i += Math.sign(to - from)) await userEvent.keyboard(to > from ? "{ArrowRight}" : "{ArrowLeft}");
		};
		await walk(0, goblin);
		await waitFor(() => expect(phe()).toBe("Phe: Goblin"));
		await walk(goblin, slime);
		await waitFor(() => expect(phe()).toBeUndefined());
	},
};

/** Enter adds the highlighted card in its default printing; Tab hands the keys to the deck column, where ⌫ removes one copy. */
export const AddByEnter: Story = {
	args: { storage: memoryStorage(), draftOwner: "vu" },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		const first = tiles(canvasElement)[0].getAttribute("data-catalog-tile")!;
		await userEvent.keyboard("{Enter}{Enter}");
		await waitFor(() => expect(count(canvasElement)).toBe("2 / 30"));
		await expect(lines(canvasElement).map((line) => line.getAttribute("data-deck-line"))).toEqual([`${first}:normal`]);
		await userEvent.keyboard("{ArrowRight}{Enter}");
		await waitFor(() => expect(count(canvasElement)).toBe("3 / 30"));
		await userEvent.keyboard("{Tab}");
		await waitFor(() => expect(canvasElement.querySelector('[aria-label="Deck đang sửa"]')).toHaveAttribute("data-active", "true"));
		await userEvent.keyboard("{Backspace}");
		await waitFor(() => expect(count(canvasElement)).toBe("2 / 30"));
	},
};

/** Only one Goblin Scout owned: after one copy the `+` is disabled, the detail says why, and Enter does nothing. */
export const CapByOwnership: Story = {
	args: { owned: { goblin_scout: { normal: 1 } } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(1));
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(count(canvasElement)).toBe("1 / 30"));
		await userEvent.keyboard("{Enter}");
		await expect(count(canvasElement)).toBe("1 / 30");
		await expect(canvas.getByRole("button", { name: "Thêm một Goblin Scout (Thường)" })).toBeDisabled();
		await expect(canvas.getByRole("button", { name: /Thêm vào deck/ })).toBeDisabled();
		await expect(canvas.getByText("Goblin Scout (Thường): bạn chỉ có 1 bản")).toBeVisible();
	},
};

/** Three Archers already in (foil + normal): another printing is still capped at 3, by the copy limit. */
export const CapByLimit: Story = {
	args: {
		owned: { archer: { normal: 3, foil: 3 } },
		deck: {
			id: 2,
			name: "Cung",
			cards: [
				{ card_id: "archer", printing: "foil", count: 2 },
				{ card_id: "archer", printing: "normal", count: 1 },
			],
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(1));
		await expect(count(canvasElement)).toBe("3 / 30");
		await userEvent.keyboard("{Enter}");
		await expect(count(canvasElement)).toBe("3 / 30");
		await expect(canvas.getByRole("button", { name: "Thêm một Archer (Thường)" })).toBeDisabled();
		await expect(canvas.getByRole("button", { name: "Thêm một Archer (Foil)" })).toBeDisabled();
		await expect(canvas.getByText("Archer: tối đa 3 bản")).toBeVisible();
	},
};

/** A card the server limits to 1 (`limit` from data/limits.yaml, RUL-015): one copy in, `+` stops with "tối đa 1 bản". */
export const CapByServerLimit: Story = {
	args: {
		cards: { ...CATALOG, archer: { ...CATALOG.archer, limit: 1 } },
		owned: { archer: { normal: 3 } },
		deck: { id: 3, name: "Một cung", cards: [{ card_id: "archer", printing: "normal", count: 1 }] },
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(1));
		await expect(count(canvasElement)).toBe("1 / 30");
		await userEvent.keyboard("{Enter}");
		await expect(count(canvasElement)).toBe("1 / 30");
		await expect(canvas.getByRole("button", { name: "Thêm một Archer (Thường)" })).toBeDisabled();
		await expect(canvas.getByText("Archer: tối đa 1 bản")).toBeVisible();
	},
};

/** Fewer than 20 cards: `Lưu` stays disabled and the first broken rule shows; Ctrl+S does nothing. */
export const IncompleteNoSave: Story = {
	args: { deck: { id: 3, name: "Dở dang", cards: FULL.slice(4) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("button", { name: "Lưu" })).toBeDisabled();
		await expect(canvas.getByText("Deck cần ít nhất 20 lá (đang có 18)")).toBeVisible();
		await userEvent.keyboard("{Control>}s{/Control}");
		await expect(onSave).not.toHaveBeenCalled();
	},
};

/** The server refuses a legal-looking deck: its 400 message shows and the deck stays as it was. */
export const SaveError: Story = {
	args: {
		deck: LEGAL,
		onSave: fn(async () => {
			throw new Error("Archer (Foil): bạn chỉ có 1 bản");
		}) as unknown as typeof onSave,
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const save = await canvas.findByRole("button", { name: "Lưu" });
		await expect(save).toBeEnabled();
		await userEvent.click(save);
		const alert = await canvas.findByRole("alert");
		await expect(alert).toHaveTextContent("Archer (Foil): bạn chỉ có 1 bản");
		await expect(count(canvasElement)).toBe("30 / 30");
	},
};

/** A legal deck saves with Ctrl+S (the lines and the trimmed name). */
export const SaveByKey: Story = {
	args: { deck: LEGAL },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("button", { name: "Lưu" });
		await userEvent.keyboard("{Control>}s{/Control}");
		await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
		await expect(onSave.mock.calls[0][1]).toBe(4);
		await expect(await canvas.findByText("Đã lưu")).toBeVisible();
	},
};

/** Esc with unsaved changes asks first: `Ở lại` keeps the editor, `Bỏ thay đổi` leaves. */
export const UnsavedLeave: Story = {
	args: { storage: memoryStorage(), draftOwner: "vu" },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(count(canvasElement)).toBe("1 / 30"));
		await userEvent.keyboard("{Escape}");
		const dialog = await screen.findByRole("alertdialog", { name: "Bỏ thay đổi chưa lưu?" });
		await userEvent.click(within(dialog).getByRole("button", { name: "Ở lại" }));
		await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
		await expect(onLeave).not.toHaveBeenCalled();
		await userEvent.keyboard("{Escape}");
		const again = await screen.findByRole("alertdialog", { name: "Bỏ thay đổi chưa lưu?" });
		await userEvent.click(within(again).getByRole("button", { name: "Bỏ thay đổi" }));
		await waitFor(() => expect(onLeave).toHaveBeenCalledTimes(1));
	},
};

/** A draft left for this deck is restored with a notice; `Bỏ bản nháp` goes back to the saved lines. */
export const DraftRestored: Story = {
	args: {
		deck: LEGAL,
		draftOwner: "vu",
		storage: memoryStorage({ "cf:deck-draft:vu:4": JSON.stringify({ name: "Bầy Goblin", cards: FULL.slice(2) }) }),
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Đã khôi phục bản nháp chưa lưu.")).toBeVisible();
		await expect(count(canvasElement)).toBe("24 / 30");
		await userEvent.click(canvas.getByRole("button", { name: "Bỏ bản nháp" }));
		await waitFor(() => expect(count(canvasElement)).toBe("30 / 30"));
	},
};

/** The page's catalogue path: names follow the card-name setting, so a switch re-sorts the lines. */
function LocalizedEditor(props: Parameters<typeof DeckEditor>[0]) {
	const { cards } = useLocale(props.cards);
	return <DeckEditor {...props} cards={cards} />;
}

/** A language switch re-sorts the lines and re-labels the editor, but never makes the saved deck look edited or writes a draft. */
export const LanguageSwitchStaysClean: Story = {
	args: { deck: LEGAL, cards: CATALOG_VI, draftOwner: "vu", storage: memoryStorage() },
	render: (args) => <LocalizedEditor {...args} />,
	beforeEach: () => () => updateSettings({ cardNameLang: "en", uiLang: "vi" }),
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await canvas.findByRole("button", { name: "Lưu" });
		await userEvent.keyboard("{Control>}s{/Control}");
		await expect(await canvas.findByText("Đã lưu")).toBeVisible();
		await expect(args.storage?.length).toBe(0);
		const order = () => lines(canvasElement).map((line) => line.getAttribute("data-deck-line"));
		const before = order();
		updateSettings({ cardNameLang: "vi" });
		await waitFor(() => expect(order()).not.toEqual(before));
		await expect(canvas.getByText("Đã lưu")).toBeVisible();
		updateSettings({ uiLang: "en" });
		await waitFor(() => expect(canvas.getByText("Saved")).toBeVisible());
		await expect(canvas.queryByText("Đã khôi phục bản nháp chưa lưu.")).toBeNull();
		await expect(canvas.queryByText("Unsaved draft restored.")).toBeNull();
		await expect(args.storage?.length).toBe(0);
		await expect(onSave).toHaveBeenCalledTimes(1);
	},
};
