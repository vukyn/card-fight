import { useRef, useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, userEvent, waitFor, within } from "storybook/test";
import type { CardInfo } from "@/types";
import { CATALOG } from "@/fixtures";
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
		// Slime has an image-less printing and no effect shown missing art; Bat Swarm lacks both.
		expect(canvas.getAllByText("thiếu art").length).toBeGreaterThan(0);
		expect(canvas.getAllByText("thiếu eff").length).toBeGreaterThan(0);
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

export const GridPick: Story = {
	render: () => (
		<Box p="4" maxW="960px">
			<CatalogGrid cards={POOL} cursor={0} onPick={(index: number) => { (window as unknown as { __picked?: number }).__picked = index; }} />
		</Box>
	),
	play: async ({ canvasElement }) => {
		const tiles = canvasElement.querySelectorAll<HTMLElement>("[data-catalog-tile]");
		await userEvent.click(tiles[2]);
		await waitFor(() => expect((window as unknown as { __picked?: number }).__picked).toBe(2));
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
		await waitFor(() => expect(within(canvasElement).getByText("Chưa có hiệu ứng")).toBeInTheDocument());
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
		await waitFor(() => expect(canvas.getByText("goblin_scout.lua")).toBeInTheDocument());
	},
};

export const Filters: Story = {
	render: () => {
		const Host = () => {
			const [filter, setFilter] = useState<CatalogFilter>(DEFAULT_FILTER);
			const ref = useRef<HTMLInputElement | null>(null);
			(window as unknown as { __filter?: CatalogFilter }).__filter = filter;
			return (
				<Box p="4" maxW="960px">
					<CatalogFilters filter={filter} onChange={setFilter} total={POOL.length} shown={POOL.length} searchRef={ref} />
				</Box>
			);
		};
		return <Host />;
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const search = canvas.getByRole("searchbox");
		await userEvent.type(search, "gob");
		await waitFor(() => expect((window as unknown as { __filter: CatalogFilter }).__filter.query).toBe("gob"));
		expect(canvas.getByText(`${POOL.length} / ${POOL.length} lá`)).toBeInTheDocument();
	},
};
