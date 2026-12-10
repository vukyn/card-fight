import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { SpellZone } from "@/components/board";
import { card, uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";
import type { Card } from "@/types";

const meta = {
	title: "Board/SpellZone",
	component: SpellZone,
	// The zones sit on the dark duel table.
	decorators: [
		(Story) => (
			<Flex role="list" p="6" bg="table.felt" justify="center" w="64">
				<Story />
			</Flex>
		),
	],
} satisfies Meta<typeof SpellZone>;

export default meta;
type Story = StoryObj<typeof meta>;

/** A continuous spell (RUL-015): its hourglass emblem, its name and a "N lượt" countdown pill. */
export const Continuous: Story = {
	args: {
		index: 0,
		slot: {
			card: { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous", text: "Tồn tại tối đa 3 lượt.", continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true } },
			equip_to: -1,
			turns_left: 2,
		},
	},
	play: async ({ canvasElement }) => {
		const zone = within(canvasElement).getByRole("listitem");
		await expect(zone.querySelector('[data-turns-left="2"]')).toHaveTextContent("2 lượt");
		await expect(zone).toHaveTextContent("còn 2 lượt");
		await expect(zone.querySelector('[data-icon="hourglass"]')).not.toBeNull();
	},
};

const CROSSBOW = { id: "magic_crossbow", name: "Nỏ Thần", atk: 0, def: 0, type: "spell", spell: "continuous", text: "Lẫy.", continuous: { upkeep_hp: 0 } } as unknown as Card;

/** A continuous spell holding counters (EFX-062): the "Lẫy 3" pill under the strip, and the strip dimmed once its activation is used. */
export const ZoneCounters: Story = {
	args: {
		index: 1,
		slot: { card: CROSSBOW, equip_to: -1, counters: [{ kind: "bolt", label: "Lẫy", count: 3 }], activated: true },
	},
	play: async ({ canvasElement }) => {
		const zone = within(canvasElement).getByRole("listitem");
		await expect(zone.querySelector("[data-zone-counters]")).toHaveTextContent("Lẫy 3");
		await expect(zone).toHaveAttribute("data-activated", "true");
		await expect(zone).toHaveTextContent("đã kích hoạt lượt này");
	},
};

/** Your own set trap: its name, a small "úp" marker, and a name that says it is face down. */
export const FaceDownOwn: Story = {
	args: { index: 0, slot: { card: card("ancient_oath"), equip_to: -1, face_down: true } },
	play: async ({ canvasElement }) => {
		const zone = within(canvasElement).getByRole("listitem");
		await expect(zone).toHaveAttribute("data-face-down", "own");
		await expect(zone).toHaveTextContent("Phép 1, Ancient Oath, đang úp");
		await expect(within(zone).getByText("Ancient Oath")).toBeVisible();
		await expect(within(zone).getByText("úp")).toBeVisible();
	},
};

/** Claude's set card: the server sends a blank `{type: "trap"}`, so only a card back and "Lá úp" show, never a name. */
export const FaceDownOpponent: Story = {
	args: { index: 2, slot: { card: { type: "trap" } as Card, equip_to: -1, face_down: true } },
	play: async ({ canvasElement }) => {
		const zone = within(canvasElement).getByRole("listitem");
		await expect(zone).toHaveAttribute("data-face-down", "hidden");
		await expect(zone).toHaveTextContent("Phép 3, Lá úp");
		await expect(within(zone).getByText("Lá úp")).toBeVisible();
		await expect(zone).not.toHaveTextContent("undefined");
	},
};

/** EFX-063: an exposed face-down card (Mị Châu, Hoả Nhãn Kim Tinh) is named to both seats and carries a "Lộ" pill. */
export const FaceDownExposed: Story = {
	args: { index: 0, slot: { card: card("ancient_oath"), equip_to: -1, face_down: true, exposed: true } },
	play: async ({ canvasElement }) => {
		const zone = within(canvasElement).getByRole("listitem");
		await expect(zone).toHaveAttribute("data-face-down", "exposed");
		await expect(zone).toHaveTextContent(/Phép 1, .+, đang úp, đã bị lộ/);
		await expect(within(zone).getByText("Lộ")).toBeVisible();
	},
};

const TRAP = { id: "thorn_net", name: "Thorn Net", atk: 0, def: 0, type: "trap", text: "Lẫy." } as unknown as Card;

/** Face down, Exposed and a countdown pill in English, then a live switch to Vietnamese. */
export const English: Story = {
	args: { index: 0 },
	render: () => (
		<>
			<SpellZone index={0} slot={{ card: TRAP, equip_to: -1, face_down: true }} />
			<SpellZone index={1} slot={{ card: TRAP, equip_to: -1, face_down: true, exposed: true }} />
			<SpellZone index={2} slot={{ card: CROSSBOW, equip_to: -1, turns_left: 1 }} />
		</>
	),
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const zones = within(canvasElement).getAllByRole("listitem");
		await expect(within(zones[0]).getByText("Face down")).toBeInTheDocument();
		await expect(within(zones[1]).getByText("Exposed")).toBeInTheDocument();
		await expect(zones[2].querySelector("[data-turns-left]")).toHaveTextContent("1 turn");
		updateSettings({ uiLang: "vi" });
		await within(zones[0]).findByText("úp");
		await expect(within(zones[1]).getByText("Lộ")).toBeInTheDocument();
		await expect(zones[2].querySelector("[data-turns-left]")).toHaveTextContent("1 lượt");
	},
};
