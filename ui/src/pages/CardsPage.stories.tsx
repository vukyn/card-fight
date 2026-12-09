import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import type { CardInfo } from "@/types";
import { CATALOG, CATALOG_VI } from "@/fixtures/cards";
import { FACTIONS } from "@/fixtures/factions";
import { KEYWORDS } from "@/fixtures/keywords";
import { uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks";
import { CardsPage } from "@/pages";

const onBack = fn();

// Story-local catalogue: existing fixtures with the catalog fields (`script`, `art_record`) laid on.
const WITH_FIELDS: Record<string, CardInfo> = {
	...CATALOG,
	goblin_scout: { ...CATALOG.goblin_scout, script: "goblin_scout.lua", art_record: true },
	slime: { ...CATALOG.slime, script: "slime.lua" },
};

const meta = {
	title: "Pages/CardsPage",
	component: CardsPage,
	args: { onBack, api: { getCards: () => Promise.resolve(WITH_FIELDS), getKeywords: () => Promise.resolve(KEYWORDS), getFactions: () => Promise.resolve(FACTIONS) } },
	beforeEach: () => {
		onBack.mockClear();
		// The settings store is shared by every story: each one starts, and leaves, at the defaults.
		updateSettings({ cardNameLang: "en", cardTextLang: "vi" });
		return () => updateSettings({ cardNameLang: "en", cardTextLang: "vi" });
	},
} satisfies Meta<typeof CardsPage>;

export default meta;
type Story = StoryObj<typeof meta>;

const tiles = (root: HTMLElement) => Array.from(root.querySelectorAll<HTMLElement>("[data-catalog-tile]"));

/** Every card as a tile with the count over all cards; Esc leaves the page. */
export const Loaded: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await expect(canvas.getByText(new RegExp(`${tiles(canvasElement).length} / ${Object.keys(WITH_FIELDS).length} lá`))).toBeVisible();
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** Art = Thiếu art: every tile left carries the `thiếu art` chip. */
export const FilteredMissingArt: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.selectOptions(canvas.getByLabelText("Art"), "no");
		await waitFor(() => {
			const visible = tiles(canvasElement);
			expect(visible.length).toBeGreaterThan(0);
			expect(visible.length).toBeLessThan(Object.keys(WITH_FIELDS).length);
			for (const tile of visible) expect(within(tile).getByText("thiếu art")).toBeInTheDocument();
		});
	},
};

/** A search with no match shows the empty message and no detail. */
export const EmptyResult: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.type(await canvas.findByLabelText("Tìm lá bài"), "zzzz-không-có");
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(0));
		await expect(canvas.getByText(/0 \/ \d+ lá/)).toBeVisible();
		await expect(canvas.queryByRole("complementary")).toBeNull();
	},
};

/** An open detail closes when the result goes empty and stays closed after the search is cleared. */
export const DetailStaysClosed: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.keyboard("{Enter}");
		await canvas.findByRole("complementary", { name: "Chi tiết lá bài" });
		const search = canvas.getByLabelText("Tìm lá bài");
		await userEvent.type(search, "zzzz-không-có");
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(0));
		await userEvent.clear(search);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await expect(canvas.queryByRole("complementary")).toBeNull();
	},
};

/** Enter opens the detail of the highlighted card; Esc closes it first, then leaves. */
export const DetailOpen: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.keyboard("{ArrowRight}{Enter}");
		await canvas.findByRole("complementary", { name: "Chi tiết lá bài" });
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(canvas.queryByRole("complementary")).toBeNull());
		await expect(onBack).not.toHaveBeenCalled();
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** After a click the tile keeps focus, but Enter still opens the highlighted card, not the clicked one. */
export const EnterFollowsCursor: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		const [first, second] = tiles(canvasElement);
		await userEvent.click(first);
		await canvas.findByRole("complementary", { name: "Chi tiết lá bài" });
		await userEvent.keyboard("{ArrowRight}{Enter}");
		const detail = canvas.getByRole("complementary", { name: "Chi tiết lá bài" });
		const secondName = WITH_FIELDS[second.getAttribute("data-catalog-tile")!].name;
		await waitFor(() => expect(second).toHaveAttribute("aria-current", "true"));
		await expect(detail).toHaveTextContent(secondName);
	},
};

/** `/` focuses search without typing a slash; Esc blurs it without leaving. */
export const SearchKeys: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const search = await canvas.findByLabelText("Tìm lá bài");
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.keyboard("/");
		await expect(search).toHaveFocus();
		await expect(search).toHaveValue("");
		await userEvent.keyboard("{Escape}");
		await expect(search).not.toHaveFocus();
		await expect(onBack).not.toHaveBeenCalled();
	},
};

export const Loading: Story = {
	args: { api: { getCards: () => new Promise(() => {}) } },
	play: async ({ canvasElement }) => {
		await expect(await within(canvasElement).findByRole("status")).toHaveTextContent("Đang tải");
	},
};

const getCards = fn(() => Promise.reject(new Error("boom")));

/** The load failed: the message and `Thử lại`, which fetches again. */
export const LoadError: Story = {
	args: { api: { getCards } },
	beforeEach: () => {
		getCards.mockClear();
		getCards.mockImplementationOnce(() => Promise.reject(new Error("boom")));
		getCards.mockImplementation(() => Promise.resolve(WITH_FIELDS) as never);
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("alert")).toHaveTextContent("boom");
		await userEvent.click(canvas.getByRole("button", { name: "Thử lại" }));
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await expect(getCards).toHaveBeenCalledTimes(2);
	},
};

/** Keywords failing alone: cards still render, effects show their body only. */
export const KeywordsFail: Story = {
	args: { api: { getCards: () => Promise.resolve(WITH_FIELDS), getKeywords: () => Promise.reject(new Error("no keywords")) } },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.keyboard("{Enter}");
		await within(canvasElement).findByRole("complementary", { name: "Chi tiết lá bài" });
	},
};

const OWNED = {
	balance: 0,
	cards: [
		{ card_id: "goblin_scout", printing: "normal" as const, count: 2 },
		{ card_id: "knight", printing: "normal" as const, count: 1 },
	],
};

/** `Sở hữu` = Đã có keeps the owned cards (tokens go), each tile showing its `×N`. */
export const OwnedFilter: Story = {
	args: { api: { getCards: () => Promise.resolve(WITH_FIELDS), getKeywords: () => Promise.resolve(KEYWORDS), getCollection: () => Promise.resolve(OWNED) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.selectOptions(canvas.getByLabelText("Sở hữu"), "yes");
		await waitFor(() => expect(tiles(canvasElement).map((tile) => tile.dataset.catalogTile).sort()).toEqual(["goblin_scout", "knight"]));
		const goblin = canvasElement.querySelector<HTMLElement>("[data-catalog-tile='goblin_scout']")!;
		await expect(within(goblin).getByText("×2")).toBeVisible();
		await userEvent.click(goblin);
		await expect(await canvas.findByText("Đang có: 2")).toBeVisible();
	},
};

/** An empty collection: `Đã có` shows the empty state. */
export const OwnedEmpty: Story = {
	args: { api: { getCards: () => Promise.resolve(WITH_FIELDS), getKeywords: () => Promise.resolve(KEYWORDS), getCollection: () => Promise.resolve({ balance: 0, cards: [] }) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.selectOptions(canvas.getByLabelText("Sở hữu"), "yes");
		await expect(await canvas.findByText("Không có lá nào khớp")).toBeVisible();
	},
};

/** The collection fails to load: no counts, the filter is off and a note says why. */
export const CollectionFails: Story = {
	args: { api: { getCards: () => Promise.resolve(WITH_FIELDS), getKeywords: () => Promise.resolve(KEYWORDS), getCollection: () => Promise.reject(new Error("401")) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Không tải được bộ sưu tập")).toBeVisible();
		await expect(canvas.getByLabelText("Sở hữu")).toBeDisabled();
		await expect(canvas.getByLabelText("Sở hữu")).toHaveValue("all");
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await expect(canvasElement.textContent).not.toMatch(/×\d/);
	},
};

const SCRIPT = "function on_graveyard(ctx)\n  ctx.draw(ctx.owner, 1)\nend";
const SOURCE_API = {
	getCards: () => Promise.resolve(WITH_FIELDS),
	getKeywords: () => Promise.resolve(KEYWORDS),
	getCardScript: () => Promise.resolve(SCRIPT),
	getCardArt: () => Promise.resolve("```text\nprompt\n```"),
	clipboard: null,
};

/** Clicking the script name opens the viewer (file name in the title); Esc closes only the dialog, the detail stays. */
export const SourceViewer: Story = {
	args: { api: SOURCE_API },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.click(canvasElement.querySelector<HTMLElement>("[data-catalog-tile='goblin_scout']")!);
		await userEvent.click(await canvas.findByRole("button", { name: "goblin_scout.lua" }));
		const dialog = await within(document.body).findByRole("dialog");
		await expect(within(dialog).getByText(/Goblin Scout · goblin_scout\.lua/)).toBeInTheDocument();
		await waitFor(() => expect(dialog.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(document.querySelector("[role='dialog']")).toBeNull());
		await expect(canvas.getByRole("complementary", { name: "Chi tiết lá bài" })).toBeVisible();
		await expect(onBack).not.toHaveBeenCalled();
	},
};

/** `P` opens the art prompt record of the highlighted card. */
export const PromptKey: Story = {
	args: { api: SOURCE_API },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.click(canvasElement.querySelector<HTMLElement>("[data-catalog-tile='goblin_scout']")!);
		await userEvent.keyboard("p");
		const dialog = await within(document.body).findByRole("dialog");
		await expect(within(dialog).getByText(/Goblin Scout · goblin_scout\.md/)).toBeInTheDocument();
	},
};

const cachedScript = fn(() => Promise.resolve(SCRIPT));
let artAttempts = 0;
const cachedArt = fn(() => (artAttempts++ === 0 ? Promise.reject(new globalThis.Error("boom")) : Promise.resolve("```text\nprompt\n```")));

/** The same source opened twice is fetched once; a failed fetch is retried on the next open; closing never fetches or shows the error. */
export const SourceCacheAndClose: Story = {
	args: { api: { ...SOURCE_API, getCardScript: cachedScript, getCardArt: cachedArt } },
	beforeEach: () => {
		cachedScript.mockClear();
		cachedArt.mockClear();
		artAttempts = 0;
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const page = within(document.body);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await userEvent.click(canvasElement.querySelector<HTMLElement>("[data-catalog-tile='goblin_scout']")!);

		await userEvent.keyboard("s");
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await userEvent.keyboard("{Escape}");
		// Closing: no error text at any point, no extra fetch.
		expect(page.queryByText("Không tải được tệp")).toBeNull();
		await waitFor(() => expect(document.querySelector("[role='dialog']")).toBeNull());
		expect(page.queryByText("Không tải được tệp")).toBeNull();
		await userEvent.click(await canvas.findByRole("button", { name: "goblin_scout.lua" }));
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await expect(cachedScript).toHaveBeenCalledTimes(1);
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(document.querySelector("[role='dialog']")).toBeNull());

		// Failed art fetch: error shown, next open refetches.
		await userEvent.keyboard("p");
		await expect(await page.findByText("Không tải được tệp")).toBeInTheDocument();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(document.querySelector("[role='dialog']")).toBeNull());
		await userEvent.keyboard("p");
		await waitFor(() => expect(document.querySelectorAll("[data-source-code]")).toHaveLength(1));
		await expect(cachedArt).toHaveBeenCalledTimes(2);
		await expect(cachedScript).toHaveBeenCalledTimes(1);
	},
};

/** `Phe` lists Tất cả, the API's factions in order, then Không phe (đánh thuê); Rừng keeps its seven cards (Ancient Forest included); the detail names the Phe. */
export const FactionFilter: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		const select = canvas.getByLabelText("Phe");
		await waitFor(() => expect(Array.from(select.querySelectorAll("option")).map((option) => option.textContent)).toEqual(["Tất cả", "Rồng", "Goblin", "Rừng", "Hiệp sĩ", "Lạc Hồng", "Tây Du", "Cổ Tích", "Không phe (đánh thuê)"]));
		await userEvent.selectOptions(select, "forest");
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(7));
		await userEvent.selectOptions(select, "goblin");
		await waitFor(() => expect(tiles(canvasElement)).toHaveLength(4));
		await userEvent.click(tiles(canvasElement)[0]);
		const detail = await canvas.findByRole("complementary", { name: "Chi tiết lá bài" });
		await expect(detail.querySelector("[data-faction]")).toHaveTextContent("Phe: Goblin");
		// Không phe: only the faction-less cards (mercenaries); the detail names no Phe.
		await userEvent.selectOptions(select, "none");
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(0));
		await userEvent.click(tiles(canvasElement)[0]);
		await waitFor(() => expect(detail.querySelector("[data-faction]")).toBeNull());
			await userEvent.selectOptions(select, "all");
			await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(6));
	},
};

/** `Series` lists Tất cả and each series of the cards by code; picking one keeps only that series. */
export const SeriesFilter: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		const select = canvas.getByLabelText("Series");
		const values = Array.from(select.querySelectorAll("option")).map((option) => option.value);
		await expect(values[0]).toBe("all");
		await expect(values.length).toBeGreaterThan(1);
		const total = tiles(canvasElement).length;
		await userEvent.selectOptions(select, values[1]);
		await waitFor(() => expect(tiles(canvasElement).length).toBeLessThanOrEqual(total));
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(0));
	},
};

/** Without the factions API the select still offers `Tất cả` and `Không phe`. */
export const FactionsFail: Story = {
	args: { api: { getCards: () => Promise.resolve(WITH_FIELDS), getKeywords: () => Promise.resolve(KEYWORDS), getFactions: () => Promise.reject(new Error("no factions")) } },
	play: async ({ canvasElement }) => {
		const select = await within(canvasElement).findByLabelText("Phe");
		await expect(Array.from(select.querySelectorAll("option")).map((option) => option.textContent)).toEqual(["Tất cả", "Không phe (đánh thuê)"]);
	},
};

/**
 * Card names in Vietnamese (`cardNameLang: "vi"`): tiles and the detail show `name_vi` (a card without one keeps its
 * English name), the detail drops its second-name line, and the search still finds a card by its English name.
 */
export const VietnameseNames: Story = {
	args: { api: { getCards: () => Promise.resolve(CATALOG_VI), getKeywords: () => Promise.resolve(KEYWORDS), getFactions: () => Promise.resolve(FACTIONS) } },
	beforeEach: () => {
		updateSettings({ cardNameLang: "vi" });
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const tile = (id: string) => canvasElement.querySelector<HTMLElement>(`[data-catalog-tile="${id}"]`);
		await waitFor(() => expect(tile("wolf_pup")).toHaveTextContent("Sói Con"));
		await expect(tile("wolf_pup")).not.toHaveTextContent("Wolf Pup");
		await expect(tile("slime")).toHaveTextContent("Slime");

		await userEvent.type(canvas.getByLabelText("Tìm lá bài"), "Wolf");
		await waitFor(() => expect(tiles(canvasElement).map((entry) => entry.getAttribute("data-catalog-tile"))).toEqual(["wolf_pup"]));
		await userEvent.click(tile("wolf_pup")!);
		const detail = await canvas.findByRole("complementary", { name: "Chi tiết lá bài" });
		await expect(detail).toHaveTextContent("Sói Con");
		await expect(detail.querySelector("[data-name-vi]")).toBeNull();
	},
};

/** Filters, options and a card's type name in English; a live switch to Vietnamese re-renders them without a reload. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(tiles(canvasElement).length).toBeGreaterThan(5));
		await expect(canvas.getByRole("heading", { name: "Card Catalog" })).toBeVisible();
		for (const label of ["Rarity", "Faction", "Art", "Effect", "Token", "Owned"]) await expect(canvas.getByRole("combobox", { name: label })).toBeVisible();
		await expect(within(canvas.getByRole("combobox", { name: "Rarity" })).getByRole("option", { name: "Rare" })).toBeInTheDocument();
		const sword = canvasElement.querySelector<HTMLElement>("[data-catalog-tile='iron_sword']")!;
		await expect(within(sword).getByLabelText(/Equip Spell/)).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(within(sword).getByLabelText(/Lá Phép Trang bị/)).toBeInTheDocument());
		await expect(canvas.getByLabelText("Độ hiếm")).toBeVisible();
	},
};
