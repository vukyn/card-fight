import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import type { Action, Card } from "@/types";
import { card, FACTIONS, KEYWORDS, uiLangStory } from "@/fixtures";
import { GraveyardDialog } from "@/components/duel";
import { updateSettings } from "@/hooks";

const grave = (id: string): Action => ({
	id,
	type: "activate",
	hand_idx: -1,
	field_idx: -1,
	attacker_idx: -1,
	target_idx: -1,
	grave_idx: Number(id.split(":")[2]),
	direct: false,
	stance: "",
});

// Oldest first: only index 1 has a Dưới mộ effect.
const CARDS: Card[] = [card("wolf_pup"), { ...card("goblin_scout"), effects: [{ trigger: "from_graveyard", text: "rút 1 lá." }] }, card("knight")];

const meta = {
	title: "Duel/GraveyardDialog",
	component: GraveyardDialog,
	args: { open: true, owner: "me", cards: CARDS, legal: [grave("activate:grave:1")], keywords: KEYWORDS, factions: FACTIONS, onActivate: fn(), onClose: fn() },
} satisfies Meta<typeof GraveyardDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

const dialog = () => within(document.body).findByRole("dialog", { name: /Mộ của/ });

/** One lit card with a "Kích hoạt" button; the arrows move, Enter activates it once, even held. */
export const Mine: Story = {
	play: async ({ args }) => {
		const root = await dialog();
		await expect(within(root).getAllByRole("button", { name: "Kích hoạt" })).toHaveLength(1);
		await expect(within(root).getByText("Dưới mộ:")).toBeInTheDocument();
		const rows = [...root.querySelectorAll<HTMLElement>("li[data-grave]")];
		await expect(rows.map((row) => row.dataset.lit)).toEqual([undefined, "true", undefined]);
		// Focus starts on the lit card; arrows walk the list and clamp at both ends.
		await waitFor(() => expect(rows[1]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}");
		await expect(rows[2]).toHaveFocus();
		await userEvent.keyboard("{ArrowDown}");
		await expect(rows[2]).toHaveFocus();
		await userEvent.keyboard("{ArrowUp}{ArrowUp}{ArrowUp}");
		await expect(rows[0]).toHaveFocus();
		// Enter on a card that is not lit does nothing.
		await userEvent.keyboard("{Enter}");
		await expect(args.onActivate).not.toHaveBeenCalled();
		await userEvent.keyboard("{ArrowDown}{Enter}{Enter}");
		await expect(args.onActivate).toHaveBeenCalledOnce();
		await expect(args.onActivate).toHaveBeenCalledWith("activate:grave:1");
	},
};

/** The opponent's graveyard is read-only: no button, Enter sends nothing. */
export const Opponent: Story = {
	args: { owner: "opponent" },
	play: async ({ args }) => {
		const root = await dialog();
		await expect(root).toHaveTextContent("Mộ của Claude");
		await expect(within(root).queryByRole("button", { name: "Kích hoạt" })).toBeNull();
		await expect(root.querySelector("[data-lit]")).toBeNull();
		await userEvent.keyboard("{Enter}");
		await expect(args.onActivate).not.toHaveBeenCalled();
	},
};

export const Empty: Story = {
	args: { cards: [], legal: [] },
	play: async () => {
		const root = await dialog();
		await expect(within(root).getByText("Mộ trống")).toBeInTheDocument();
	},
};

/** Esc closes it. */
export const EscCloses: Story = {
	play: async ({ args }) => {
		await dialog();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(args.onClose).toHaveBeenCalled());
	},
};

/** A faction cost reads by its label in the graveyard too, never by its id. */
export const FactionCost: Story = {
	args: { cards: [card("goblin_queen")], legal: [] },
	play: async () => {
		const root = await dialog();
		await expect(root).toHaveTextContent("Phe Goblin");
		await expect(root).not.toHaveTextContent("Phe goblin");
	},
};

/** Title, activate button and close button in English; a live switch re-renders them. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	play: async () => {
		const root = await within(document.body).findByRole("dialog", { name: "Your graveyard (3)" });
		await expect(within(root).getByRole("button", { name: "Activate" })).toBeInTheDocument();
		await expect(within(root).getByRole("button", { name: "Close" })).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(within(document.body).getByRole("dialog", { name: "Mộ của bạn (3)" })).toBeInTheDocument());
	},
};

/** The empty graveyard in English. */
export const EnglishEmpty: Story = {
	args: { cards: [], legal: [] },
	beforeEach: uiLangStory("en"),
	play: async () => {
		const root = await within(document.body).findByRole("dialog", { name: "Your graveyard (0)" });
		await expect(within(root).getByText("Graveyard is empty")).toBeInTheDocument();
	},
};
