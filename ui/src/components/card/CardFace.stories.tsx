import type { ReactNode } from "react";
import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { Box, Flex, Heading, Stack, Text } from "@chakra-ui/react";
import { expect, waitFor, within } from "storybook/test";
import type { Skin } from "@/types";
import { SKINS } from "@/consts";
import { card, CATALOG } from "@/fixtures";
import { CardBack, CardFace, type CardState } from "@/components/card";

// The toolbar's `skin` global picks the skin under review; every story also
// renders both skins side by side underneath, so a change to one skin is
// always seen next to the other.

function skinOf(context: StoryContext): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

function labelOf(skin: Skin): string {
	return SKINS.find((entry) => entry.id === skin)?.label ?? skin;
}

function Caption({ children }: { children: ReactNode }) {
	return (
		<Text fontSize="xs" color="panel.fg" textAlign="center" mt="1">
			{children}
		</Text>
	);
}

function Labeled({ caption, children }: { caption: string; children: ReactNode }) {
	return (
		<Flex direction="column" align="center">
			{children}
			<Caption>{caption}</Caption>
		</Flex>
	);
}

function Showcase({ skin, render }: { skin: Skin; render: (skin: Skin) => ReactNode }) {
	return (
		<Stack p="6" gap="8">
			<Stack gap="3">
				<Heading as="h2" size="md">
					Skin: {labelOf(skin)}
				</Heading>
				{render(skin)}
			</Stack>
			<Stack gap="3">
				<Heading as="h2" size="md">
					So sánh hai skin
				</Heading>
				<Flex gap="10" wrap="wrap" align="flex-start">
					{SKINS.map((entry) => (
						<Stack key={entry.id} gap="2">
							<Text fontSize="sm" fontWeight="600">
								{entry.label}
							</Text>
							{render(entry.id)}
						</Stack>
					))}
				</Flex>
			</Stack>
		</Stack>
	);
}

/** One card at every size, in a row. */
function AllSizes({ id, skin, effectText }: { id: string; skin: Skin; effectText?: string }) {
	const image = CATALOG[id].image;
	return (
		<Flex gap="5" align="flex-end" wrap="wrap">
			<Labeled caption="board">
				<CardFace card={card(id)} image={image} skin={skin} size="board" effectText={effectText} />
			</Labeled>
			<Labeled caption="hand">
				<CardFace card={card(id)} image={image} skin={skin} size="hand" effectText={effectText} />
			</Labeled>
			<Labeled caption="detail (240px)">
				<Box w="240px">
					<CardFace card={card(id)} image={image} skin={skin} size="detail" effectText={effectText} />
				</Box>
			</Labeled>
		</Flex>
	);
}

const meta = {
	title: "Card/CardFace",
	component: CardFace,
	args: { card: card("knight"), skin: "parchment", size: "hand" },
} satisfies Meta<typeof CardFace>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithImage: Story = {
	render: (_args, context) => <Showcase skin={skinOf(context)} render={(skin) => <AllSizes id="knight" skin={skin} />} />,
	play: async ({ canvasElement }) => {
		// The fixture art must actually load: a broken static path would silently show the pattern.
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images.length).toBeGreaterThan(0);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

export const NoImage: Story = {
	render: (_args, context) => <Showcase skin={skinOf(context)} render={(skin) => <AllSizes id="bat_swarm" skin={skin} />} />,
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelectorAll("img")).toHaveLength(0);
		await expect(canvasElement.querySelectorAll('[data-art="pattern"]').length).toBeGreaterThan(0);
	},
};

export const BrokenImage: Story = {
	render: (_args, context) => <Showcase skin={skinOf(context)} render={(skin) => <AllSizes id="slime" skin={skin} />} />,
	play: async ({ canvasElement }) => {
		// The missing file errors out and every art window falls back to the pattern.
		await waitFor(() => expect(canvasElement.querySelectorAll('[data-art="image"]')).toHaveLength(0));
	},
};

export const LongName: Story = {
	render: (_args, context) => <Showcase skin={skinOf(context)} render={(skin) => <AllSizes id="long_name_hero" skin={skin} />} />,
	play: async ({ canvasElement }) => {
		const name = CATALOG.long_name_hero.name;
		const labels = [...canvasElement.querySelectorAll<HTMLElement>(`[title="${name}"]`)];
		await expect(labels.length).toBeGreaterThan(0);
		// One line, cut with an ellipsis: never wraps, never grows the card.
		for (const label of labels) {
			await expect(label.scrollWidth).toBeGreaterThan(label.clientWidth);
			await expect(getComputedStyle(label).whiteSpace).toBe("nowrap");
		}
	},
};

const EFFECT = "Khi triệu hồi: gây 1 sát thương lên mọi quái thú đối phương.";

export const WithEffect: Story = {
	render: (_args, context) => (
		<Showcase
			skin={skinOf(context)}
			render={(skin) => (
				<AllSizes id="dragon_whelp" skin={skin} effectText={EFFECT} />
			)}
		/>
	),
	play: async ({ canvasElement }) => {
		// Only the detail cards (one per rendered skin row) print the effect; it is unreadable on the table.
		const details = canvasElement.querySelectorAll('[data-size="detail"]');
		await expect(within(canvasElement).getAllByText(EFFECT)).toHaveLength(details.length);
	},
};

function DefenseRow({ skin }: { skin: Skin }) {
	const golem = CATALOG.stone_golem.image;
	const wolf = CATALOG.wolf_pup.image;
	return (
		<Stack gap="4">
			<Flex gap="2" align="center" p="2" borderWidth="1px" borderStyle="dashed" borderColor="table.zoneLine" w="fit-content">
				<CardFace card={card("wolf_pup")} image={wolf} skin={skin} size="board" />
				<CardFace card={card("stone_golem")} image={golem} skin={skin} size="board" stance="defense" />
				<CardFace card={card("knight")} image={CATALOG.knight.image} skin={skin} size="board" />
				<CardFace card={card("shield_bearer")} skin={skin} size="board" stance="defense" state="cursor" />
			</Flex>
			<Flex gap="2" align="center" p="2" borderWidth="1px" borderStyle="dashed" borderColor="table.zoneLine" w="fit-content">
				<CardFace card={card("wolf_pup")} image={wolf} skin={skin} size="hand" />
				<CardFace card={card("stone_golem")} image={golem} skin={skin} size="hand" stance="defense" />
			</Flex>
			<Box w="280px">
				<CardFace card={card("stone_golem")} image={golem} skin={skin} size="detail" stance="defense" />
			</Box>
		</Stack>
	);
}

export const Defense: Story = {
	render: (_args, context) => <Showcase skin={skinOf(context)} render={(skin) => <DefenseRow skin={skin} />} />,
	play: async ({ canvasElement }) => {
		// Every defense slot is wider than tall, so it reserves the sideways card's real footprint.
		const slots = [...canvasElement.querySelectorAll<HTMLElement>('[data-stance="defense"]')];
		await expect(slots.length).toBeGreaterThan(0);
		for (const slot of slots) {
			const rect = slot.getBoundingClientRect();
			await expect(rect.width).toBeGreaterThan(rect.height);
		}
	},
};

const STATES: { state: CardState; caption: string }[] = [
	{ state: "idle", caption: "idle" },
	{ state: "cursor", caption: "cursor" },
	{ state: "selected", caption: "selected" },
	{ state: "dimmed", caption: "dimmed" },
	{ state: "used", caption: "used" },
];

export const States: Story = {
	render: (_args, context) => (
		<Showcase
			skin={skinOf(context)}
			render={(skin) => (
				<Flex gap="5" pt="3" align="flex-end" wrap="wrap">
					{STATES.map(({ state, caption }) => (
						<Labeled key={state} caption={caption}>
							<CardFace card={card("dragon_whelp")} image={CATALOG.dragon_whelp.image} skin={skin} size="board" state={state} />
						</Labeled>
					))}
				</Flex>
			)}
		/>
	),
};

export const Sizes: Story = {
	render: (_args, context) => <Showcase skin={skinOf(context)} render={(skin) => <AllSizes id="goblin_scout" skin={skin} />} />,
	play: async ({ canvasElement }) => {
		const heightOf = (size: string) =>
			canvasElement.querySelector<HTMLElement>(`[data-size="${size}"]`)!.getBoundingClientRect().height;
		await expect(heightOf("board")).toBe(112);
		await expect(heightOf("hand")).toBe(128);
		const detail = canvasElement.querySelector<HTMLElement>('[data-size="detail"]')!.getBoundingClientRect();
		await expect(detail.width).toBe(240);
		await expect(detail.height / detail.width).toBeCloseTo(88 / 63, 2);
	},
};

export const Back: Story = {
	render: (_args, context) => (
		<Showcase
			skin={skinOf(context)}
			render={(skin) => (
				<Flex gap="5" align="flex-end" wrap="wrap">
					<Labeled caption="board">
						<CardBack size="board" />
					</Labeled>
					<Labeled caption="board, 24">
						<CardBack size="board" count={24} />
					</Labeled>
					<Labeled caption="hand">
						<CardBack size="hand" />
					</Labeled>
					<Labeled caption="hand, 5">
						<CardBack size="hand" count={5} />
					</Labeled>
					<Labeled caption="mặt lá">
						<CardFace card={card("goblin_scout")} image={CATALOG.goblin_scout.image} skin={skin} size="hand" />
					</Labeled>
				</Flex>
			)}
		/>
	),
};
