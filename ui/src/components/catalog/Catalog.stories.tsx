import { createRef } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import type { CardInfo } from "@/types";
import { CATALOG } from "@/fixtures";
import { setUiLanguage } from "@/i18n";
import { KEYWORDS } from "@/fixtures/keywords";
import { DEFAULT_FILTER, sortCatalog, type CatalogFilter } from "@/utils";
import { CatalogDetail, CatalogFilters, CatalogGrid } from ".";

// Story-local catalogue: existing fixtures with the catalog fields (`script`, `art_record`) laid on.
const base = (id: string): CardInfo => CATALOG[id];
const POOL: CardInfo[] = sortCatalog([
	{ ...base("goblin_scout"), script: "goblin_scout.lua", art_record: true },
	{ ...base("slime"), script: "slime.lua" },
	base("wolf_pup"),
	base("bat_swarm"),
	base("goblin_warrior"),
	base("stone_golem"),
	base("knight"),
	base("dragon_whelp"),
	base("slime_token"),
]);

/** Mixed printings: the normal printing has art, the manga one does not. */
const MIXED: CardInfo = {
	...base("knight"),
	printings: [
		{ style: "normal", image: "/fixtures/knight.svg" },
		{ style: "manga" },
	],
};

const meta = { title: "Components/Catalog" } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Grid: Story = {
	render: () => (
		<Box p="4" maxW="960px">
			<CatalogGrid cards={POOL} cursor={1} onPick={() => {}} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(canvasElement.querySelectorAll("[data-catalog-tile]")).toHaveLength(POOL.length));
		// Bat Swarm has no image and no effect; Goblin Scout has both.
		const bat = canvasElement.querySelector<HTMLElement>("[data-catalog-tile='bat_swarm']")!;
		expect(within(bat).getByText("thiếu art")).toBeInTheDocument();
		expect(within(bat).getByText("thiếu eff")).toBeInTheDocument();
		const goblin = canvasElement.querySelector<HTMLElement>("[data-catalog-tile='goblin_scout']")!;
		expect(within(goblin).queryByText("thiếu art")).toBeNull();
		expect(within(goblin).queryByText("thiếu eff")).toBeNull();
		expect(canvas.getByText("Token")).toBeInTheDocument();
		expect(canvasElement.querySelectorAll("[aria-current='true']")).toHaveLength(1);
	},
};

export const GridEmpty: Story = {
	render: () => <CatalogGrid cards={[]} cursor={-1} onPick={() => {}} />,
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(within(canvasElement).getByText("Không có lá nào khớp")).toBeInTheDocument());
	},
};

export const GridPick: StoryObj<{ onPick(index: number): void }> = {
	args: { onPick: fn() },
	render: (args) => (
		<Box p="4" maxW="960px">
			<CatalogGrid cards={POOL} cursor={0} onPick={args.onPick} />
		</Box>
	),
	play: async ({ canvasElement, args }) => {
		const tiles = canvasElement.querySelectorAll<HTMLElement>("[data-catalog-tile]");
		await userEvent.click(tiles[2]);
		await waitFor(() => expect(args.onPick).toHaveBeenCalledWith(2));
	},
};

export const DetailMixedPrintings: Story = {
	render: () => (
		<Box p="4" maxW="720px">
			<CatalogDetail card={MIXED} keywords={KEYWORDS} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => expect(canvas.getAllByText("chưa có ảnh")).toHaveLength(1));
	},
};

export const DetailNoEffect: Story = {
	render: () => (
		<Box p="4" maxW="720px">
			<CatalogDetail card={base("bat_swarm")} keywords={KEYWORDS} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			expect(within(canvasElement).getByText("Chưa có hiệu ứng")).toBeInTheDocument();
			expect(within(canvasElement).getByText("Chưa có ghi chép prompt")).toBeInTheDocument();
		});
	},
};

/** A presence-only cost is rules text: the detail prints it instead of "Chưa có hiệu ứng". */
export const DetailPresenceOnly: Story = {
	render: () => (
		<Box p="6" bg="panel.bg" w="2xl">
			<CatalogDetail card={base("goblin_king")} keywords={KEYWORDS} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.queryByText("Chưa có hiệu ứng")).toBeNull();
		await expect(canvasElement.querySelector("[data-rules]")?.textContent).toBe('Hiện diện ("Goblin Queen")');
	},
};

/** A two-effect card: the detail prints both effects, not only the first. */
export const DetailTwoEffects: Story = {
	render: () => (
		<Box p="6" bg="panel.bg" w="2xl">
			<CatalogDetail
				card={{
					...base("slime"),
					effects: [
						{ trigger: "destroyed", text: "có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1)." },
						{ trigger: "graveyard", text: "rút 1 lá." },
					],
				}}
				keywords={KEYWORDS}
			/>
		</Box>
	),
	play: async ({ canvasElement }) => {
		const rules = canvasElement.querySelector("[data-rules]");
		await expect(rules?.textContent).toBe("Bị phá: có thể Triệu hồi ĐB 1 Baby Slime (ATK 1 / DEF 1). · Xuống mộ: rút 1 lá.");
		await expect(rules?.querySelectorAll("[data-effect]").length).toBe(2);
	},
};

export const DetailWithScript: Story = {
	render: () => (
		<Box p="4" maxW="720px">
			<CatalogDetail card={POOL.find((c) => c.id === "goblin_scout")!} keywords={KEYWORDS} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await waitFor(() => {
			expect(canvas.getByText("goblin_scout.lua")).toBeInTheDocument();
			expect(canvas.getByText("Có ghi chép prompt")).toBeInTheDocument();
			// The keyword chip is on every printing's face and on the rules line below them.
			const printings = POOL.find((c) => c.id === "goblin_scout")!.printings.length;
			expect(canvas.getAllByText("Xuống mộ:").length).toBe(printings + 1);
		});
		await expect(canvasElement.querySelector("[data-name-vi]")).toBeNull();
	},
};

/** The Vietnamese name (`name_vi`) sits under the English name in the detail, and only there; a card without one shows no line. */
export const DetailNameVI: Story = {
	render: () => (
		<Box p="4" maxW="720px">
			<CatalogDetail card={{ ...base("wolf_pup"), name_vi: "Sói con" }} keywords={KEYWORDS} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const line = canvasElement.querySelector<HTMLElement>("[data-name-vi]");
		await expect(line).toHaveTextContent("Sói con");
		await expect(line).toHaveAttribute("lang", "vi");
	},
};

export const Filters: StoryObj<{ onChange(filter: CatalogFilter): void }> = {
	args: { onChange: fn() },
	render: (args) => (
		<Box p="4" maxW="960px">
			<CatalogFilters
				filter={DEFAULT_FILTER}
				onChange={args.onChange}
				total={POOL.length}
				shown={POOL.length}
				searchRef={createRef<HTMLInputElement>()}
			/>
		</Box>
	),
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await userEvent.type(canvas.getByRole("searchbox"), "g");
		await waitFor(() => expect(args.onChange).toHaveBeenCalledWith({ ...DEFAULT_FILTER, query: "g" }));
		expect(canvas.getByText(`${POOL.length} / ${POOL.length} lá`)).toBeInTheDocument();
	},
};

/** A rarity label on screen flips with the interface language, without a remount. */
export const FiltersFollowUiLanguage: Story = {
	render: () => (
		<Box p="4" maxW="960px">
			<CatalogFilters filter={DEFAULT_FILTER} onChange={() => {}} total={POOL.length} shown={POOL.length} searchRef={createRef<HTMLInputElement>()} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Huyền thoại")).toBeInTheDocument();
		setUiLanguage("en");
		await waitFor(() => expect(canvas.getByText("Legendary")).toBeInTheDocument());
		await expect(canvas.queryByText("Huyền thoại")).toBeNull();
	},
};

/** `×N` joins the gap chips on one row. */
export const GridOwned: Story = {
	render: () => (
		<Box p="4" maxW="960px">
			<CatalogGrid cards={POOL} cursor={0} onPick={() => {}} owned={{ bat_swarm: { normal: 3 }, goblin_scout: { normal: 1, foil: 1 } }} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const bat = canvasElement.querySelector<HTMLElement>("[data-catalog-tile='bat_swarm']")!;
		const count = within(bat).getByText("×3");
		await expect(count.parentElement).toBe(within(bat).getByText("thiếu art").parentElement);
		await expect(within(canvasElement.querySelector<HTMLElement>("[data-catalog-tile='goblin_scout']")!).getByText("×2")).toBeInTheDocument();
		await expect(within(canvasElement.querySelector<HTMLElement>("[data-catalog-tile='knight']")!).queryByText(/×/)).toBeNull();
	},
};

/** Per printing: `Đang có: 2` under normal, `Chưa có` under foil. */
export const DetailOwned: Story = {
	render: () => (
		<Box p="4" maxW="720px">
			<CatalogDetail
				card={{ ...base("goblin_scout"), printings: [{ style: "normal", image: "/fixtures/goblin.svg" }, { style: "foil", image: "/fixtures/goblin.svg" }] }}
				keywords={KEYWORDS}
				owned={{ goblin_scout: { normal: 2 } }}
			/>
		</Box>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Đang có: 2")).toBeVisible();
		await expect(canvas.getByText("Chưa có")).toBeVisible();
	},
};
