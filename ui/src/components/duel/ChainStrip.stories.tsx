import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect } from "storybook/test";
import { KEYWORDS, card } from "@/fixtures";
import { ChainStrip } from "@/components/duel";
import type { ChainLink } from "@/types";

const meta = {
	title: "Duel/ChainStrip",
	component: ChainStrip,
	args: { me: 0, keywords: KEYWORDS, chain: [] },
} satisfies Meta<typeof ChainStrip>;

export default meta;
type Story = StoryObj<typeof meta>;

const mage: ChainLink = { player: 1, card: card("battle_mage"), kind: "activate", trigger: "per_turn" };
const rune: ChainLink = { player: 0, card: { id: "sealing_rune", name: "Sealing Rune", atk: 0, def: 0, type: "trap" }, kind: "trap", trigger: "opp_effect" };
const scout: ChainLink = { player: 1, card: card("goblin_scout"), kind: "activate", trigger: "per_turn" };

/** Claude's effect, answered by your trap: bottom first, the trap (the newest) marked. */
export const TwoLinks: Story = {
	args: { chain: [mage, rune] },
	play: async ({ canvasElement }) => {
		const links = canvasElement.querySelectorAll("[data-chain-link]");
		await expect(links).toHaveLength(2);
		await expect(links[0]).toHaveTextContent("1 · Claude");
		await expect(links[0]).toHaveTextContent("Battle Mage");
		await expect(links[1]).toHaveTextContent("2 · Bạn");
		await expect(links[0]).not.toHaveAttribute("data-newest");
		await expect(links[1]).toHaveAttribute("data-newest");
		// WEB-027: only the newest link is a live region; the strip is a plain group.
		await expect(canvasElement.querySelector("[data-chain-strip]")).toHaveAttribute("role", "group");
		const live = canvasElement.querySelectorAll("[role='status']");
		await expect(live).toHaveLength(1);
		await expect(live[0]).toHaveTextContent("Mắt 2: Bạn, Sealing Rune");
	},
};

/** Three links: only the last is marked newest. */
export const ThreeLinksNewestMarked: Story = {
	args: { chain: [mage, rune, scout] },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelectorAll("[data-chain-link]")).toHaveLength(3);
		await expect(canvasElement.querySelectorAll("[data-newest]")).toHaveLength(1);
		await expect(canvasElement.querySelector("[data-chain-link='3']")).toHaveAttribute("data-newest");
	},
};
