import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { CATALOG, KEYWORDS, card, slimeDecision, uiLangStory } from "@/fixtures";
import { DecisionDialog, type DecisionDialogProps } from "@/components/duel";
import { updateSettings } from "@/hooks";
import { battleDestroyLine } from "@/utils";
import type { Card, CardInfo, ChainLink, Decision, GameEvent, SpellSlot } from "@/types";

const meta = {
	title: "Duel/DecisionDialog",
	component: DecisionDialog,
	args: {
		// Slots 1 and 3 are free: two slots × two stances, plus skip.
		decision: slimeDecision(0, [0, 2]),
		catalog: CATALOG,
		keywords: KEYWORDS,
		onChoose: fn(),
	},
} satisfies Meta<typeof DecisionDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

const options = (dialog: HTMLElement) => within(dialog).getAllByRole("button");

/** Slime's five options next to the card at detail size, its effect text readable; focus on the first. */
export const SlimeOptions: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual([
			"Tấn công, ô 1",
			"Phòng thủ, ô 1",
			"Tấn công, ô 3",
			"Phòng thủ, ô 3",
			"Bỏ qua",
		]);
		await expect(dialog.querySelector('[data-card="slime"]')).toHaveAttribute("data-size", "detail");
		await expect(dialog).toHaveTextContent("Bị phá: có thể Triệu hồi ĐB 1 Baby Slime");
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		// Arrows walk the buttons and wrap at both ends.
		await userEvent.keyboard("{ArrowDown}");
		await expect(options(dialog)[1]).toHaveFocus();
		await userEvent.keyboard("{ArrowRight}");
		await expect(options(dialog)[2]).toHaveFocus();
		await userEvent.keyboard("{ArrowUp}{ArrowUp}{ArrowUp}");
		await expect(options(dialog)[4]).toHaveFocus();
		await userEvent.keyboard("{ArrowLeft}");
		await expect(options(dialog)[3]).toHaveFocus();
		await expect(args.onChoose).not.toHaveBeenCalled();
	},
};

/** A decision that names its trigger puts that effect's keyword label in the title. */
export const TitleShowsTheKeyword: Story = {
	args: { decision: { ...slimeDecision(0, [0]), trigger: "destroyed" } },
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime · Bị phá" });
		await waitFor(() => expect(dialog).toBeVisible());
	},
};

/** Enter picks the highlighted option, once, even when held. */
export const EnterPicks: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}{ArrowDown}{ArrowDown}");
		await expect(options(dialog)[3]).toHaveFocus();
		await userEvent.keyboard("{Enter}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledOnce();
		await expect(args.onChoose).toHaveBeenCalledWith("defense:2");
	},
};

/** Esc and a click outside do nothing: declining is the explicit "Bỏ qua". */
export const DecisionEscDoesNothing: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await expect(dialog).toHaveAttribute("data-state", "open");
		await expect(options(dialog)[0]).toHaveFocus();
		// The positioner fills the screen around the dialog: a click on it lands outside the dialog.
		await userEvent.click(document.querySelector<HTMLElement>('[data-scope="dialog"][data-part="positioner"]')!);
		await expect(within(document.body).getByRole("dialog", { name: "Hiệu ứng Slime" })).toHaveAttribute("data-state", "open");
		// The click kept the focus on the option.
		await expect(options(dialog)[0]).toHaveFocus();
		await expect(args.onChoose).not.toHaveBeenCalled();
	},
};

/** Goblin Queen's first step: pick the Goblin to summon from the hand, or skip. Enter picks the focused one. */
export const GoblinQueenCardStep: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("goblin_queen"),
			trigger: "per_turn",
			private: true,
			options: [
				{ id: "card:goblin_scout", label: "Goblin Scout" },
				{ id: "card:goblin_warrior", label: "Goblin Warrior" },
				{ id: "skip", label: "Bỏ qua" },
			],
		},
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Goblin Queen/ });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Goblin Scout", "Goblin Warrior", "Bỏ qua"]);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}");
		await expect(options(dialog)[1]).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("card:goblin_warrior");
	},
};

/** A trap window as the server sends it to the defender: a blank trap card, one option per firable trap, then skip. */
const trapWindow: Decision = {
	decider: 0,
	card: { type: "trap" } as Card,
	trigger: "attacked",
	private: true,
	window: "trap",
	options: [
		{ id: "trap:1", label: "Ancient Oath" },
		{ id: "skip", label: "Bỏ qua" },
	],
};
const declared: GameEvent = { seq: 40, turn: 4, player: 1, type: "declare", card: card("berserker"), slot: 0, target: card("dragon_whelp"), target_slot: 1 };
const ownSpells: (SpellSlot | null)[] = [null, { card: card("ancient_oath"), equip_to: -1, face_down: true }, null];

/** Takes its deadline when it mounts, so the countdown starts fresh however late the story runs. */
function TrapWindowNow(props: DecisionDialogProps & { inMs: number }) {
	const { inMs, ...rest } = props;
	const [deadline] = useState(() => Date.now() + inMs);
	return <DecisionDialog {...rest} deadline={deadline} />;
}

/**
 * Claude declared an attack and you hold a trap that can answer it: titled "Phản hồi đòn tấn công", one line naming
 * attacker → target, the trap's card beside the options, and a countdown to the automatic skip that stops at 0.
 */
export const TrapWindow: Story = {
	args: { decision: trapWindow, declare: declared, spells: ownSpells },
	render: (args) => <TrapWindowNow {...args} inMs={1600} />,
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi đòn tấn công" });
		await expect(dialog.querySelector("[data-declare]")).toHaveTextContent("Berserker → Dragon Whelp");
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Ancient Oath", "Bỏ qua"]);
		await expect(dialog.querySelector('[data-card="ancient_oath"]')).toHaveAttribute("data-size", "detail");
		await expect(dialog).toHaveTextContent(/Tự bỏ qua sau [12]s/);
		await waitFor(() => expect(dialog).toHaveTextContent("Tự bỏ qua sau 0s"), { timeout: 3000 });
		// Never below zero.
		await new Promise((resolve) => setTimeout(resolve, 600));
		await expect(dialog).toHaveTextContent("Tự bỏ qua sau 0s");
		// The keyboard is the effect dialog's: arrows walk, Esc does nothing, Enter picks once.
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Escape}{ArrowDown}");
		await expect(options(dialog)[1]).toHaveFocus();
		await userEvent.keyboard("{Enter}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledOnce();
		await expect(args.onChoose).toHaveBeenCalledWith("skip");
	},
};

const goblinTrap: Card = {
	id: "goblin_trap",
	name: "Goblin Trap",
	atk: 0,
	def: 0,
	type: "trap",
	faction: "goblin",
	effects: [{ trigger: "opp_summon", text: "quái đó trở về tay. Nếu bạn có quái Phe Goblin trên sân, phá huỷ nó thay vì trả về tay." }],
};

/**
 * Claude normally summoned a monster and you hold a summon trap (EFX-033): titled "Phản hồi Triệu hồi thường", one
 * line naming the summoned monster, the trap's card beside the options.
 */
export const SummonTrapWindow: Story = {
	args: {
		decision: { ...trapWindow, trigger: "opp_summon", options: [{ id: "trap:0", label: "Goblin Trap" }, { id: "skip", label: "Bỏ qua" }] },
		declare: { seq: 41, turn: 4, player: 1, type: "summon", card: card("berserker"), slot: 2, normal: true },
		spells: [{ card: goblinTrap, equip_to: -1, face_down: true }, null, null],
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi Triệu hồi thường" });
		await expect(dialog.querySelector("[data-declare]")).toHaveTextContent("Berserker được Triệu hồi thường");
		await expect(dialog.querySelector('[data-card="goblin_trap"]')).toHaveAttribute("data-size", "detail");
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("trap:0");
	},
};

const promiseTrap: Card = {
	id: "promise_trap",
	name: "Lời Hẹn Ước",
	atk: 0,
	def: 0,
	type: "trap",
	effects: [{ trigger: "ally_battle_destroyed", text: "phá huỷ quái đã phá quái của bạn." }],
};
// The events as the engine emits them for an equipped victim: the attack, the monster's destroy, then its equip's destroy (a zone).
const battleLog: GameEvent[] = [
	{ seq: 50, turn: 4, player: 1, type: "attack", card: card("berserker"), slot: 0, target: card("dragon_whelp"), target_slot: 1 },
	{ seq: 51, turn: 4, player: 0, type: "destroy", card: card("dragon_whelp"), slot: 1 },
	{ seq: 52, turn: 4, player: 0, type: "destroy", card: card("iron_sword"), zone: "0" },
];

/** Your monster died in battle and a set trap answers (EFX-064): titled "Phản hồi quái bị phá", the line names victim and killer. */
export const BattleDestroyWindow: Story = {
	args: {
		decision: { ...trapWindow, trigger: "ally_battle_destroyed", options: [{ id: "trap:0", label: "Lời Hẹn Ước" }, { id: "skip", label: "Bỏ qua" }] },
		spells: [{ card: promiseTrap, equip_to: -1, face_down: true }, null, null],
	},
	// Built per render: the line is translated, so import time would read whatever language the last story left behind.
	render: (args) => <TrapWindowNow {...args} battleLine={battleDestroyLine(battleLog, 0)} inMs={20000} />,
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi quái bị phá" });
		await expect(dialog.querySelector("[data-declare]")).toHaveTextContent("Dragon Whelp bị Berserker phá");
		await expect(dialog).toHaveTextContent(/Tự bỏ qua sau (19|20)s/);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("trap:0");
	},
};

/** An effect's decision is timed too (EFX-040): Slime has Bỏ qua, so the countdown reads "Tự bỏ qua". */
export const PlainDecisionCountdown: Story = {
	render: (args) => <TrapWindowNow {...args} inMs={20000} />,
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await expect(dialog).toHaveTextContent(/Tự bỏ qua sau (19|20)s/);
	},
};

/** A decision with no Bỏ qua: the timeout picks the first option, and the countdown says so. */
export const NoSkipCountdown: Story = {
	args: {
		decision: {
			...slimeDecision(0, [0]),
			options: [
				{ id: "attack:0", label: "Tấn công, ô 1" },
				{ id: "defense:0", label: "Phòng thủ, ô 1" },
			],
		},
	},
	render: (args) => <TrapWindowNow {...args} inMs={20000} />,
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await expect(dialog).toHaveTextContent(/Tự chọn "Tấn công, ô 1" sau (19|20)s/);
	},
};

/** No deadline (Claude's own window is never timed for you; an old server): no countdown at all; a direct attack names you. */
export const TrapWindowNoDeadline: Story = {
	args: { decision: trapWindow, declare: { ...declared, target: undefined, target_slot: undefined, detail: "direct" }, spells: ownSpells },
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi đòn tấn công" });
		await expect(dialog.querySelector("[data-declare]")).toHaveTextContent("Berserker → bạn (tấn công trực tiếp)");
		await expect(dialog.querySelector("[data-countdown]")).toBeNull();
	},
};

/** WEB-023: the engine's placement steps (`window: "place"`) are titled with the card being placed; no Bỏ qua. */
export const PlaceWindow: Story = {
	args: {
		decision: {
			decider: 0,
			card: { id: "slime_token", name: "Baby Slime", atk: 1, def: 1, token: true },
			window: "place",
			options: [
				{ id: "slot:0", label: "Ô 1" },
				{ id: "slot:2", label: "Ô 3" },
			],
		},
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Đặt Baby Slime" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Ô 1", "Ô 3"]);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("slot:2");
	},
};

/** EFX-085: a faction-limit purge step (`window: "purge"`), titled with the spell; one row per monster over the limit, no Bỏ qua. */
export const PurgeWindow: Story = {
	args: {
		decision: {
			decider: 0,
			card: { id: "law_of_one", name: "Law of One", atk: 0, def: 0, type: "spell", spell: "continuous" },
			window: "purge",
			options: [
				{ id: "slot:0", label: "Ô 1: Goblin", card: "goblin" },
				{ id: "slot:1", label: "Ô 2: Goblin", card: "goblin" },
			],
		},
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Đưa quái vào mộ (Law of One)" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Ô 1: Goblin", "Ô 2: Goblin"]);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("slot:1");
	},
};

/** EFX-067: Chú Cuội's deflect step: titled with the deflecting card, one row per other own monster plus Bỏ qua. */
export const DeflectWindow: Story = {
	args: {
		decision: {
			decider: 0,
			card: { id: "cuoi", name: "Cuoi", atk: 4, def: 2 },
			window: "deflect",
			options: [
				{ id: "slot:1", label: "Wall (ô 2)" },
				{ id: "skip", label: "Bỏ qua" },
			],
		},
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Chuyển đòn tấn công (Cuoi)" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Wall (ô 2)", "Bỏ qua"]);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("slot:1");
	},
};

/** EFX-070: a summon trap's private source step; titled with the trap, options hand / deck. */
export const SummonSourceWindow: Story = {
	args: {
		decision: {
			decider: 0,
			card: { id: "brick_wall", name: "Brick Wall", atk: 0, def: 0, type: "trap" },
			window: "summon_source",
			private: true,
			options: [
				{ id: "hand", label: "Từ tay" },
				{ id: "deck", label: "Từ deck" },
			],
		},
	},
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Triệu hồi từ Brick Wall" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Từ tay", "Từ deck"]);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("deck");
	},
};

const sealingRune: Card = {
	id: "sealing_rune",
	name: "Sealing Rune",
	atk: 0,
	def: 0,
	type: "trap",
	effects: [{ trigger: "opp_effect", text: "vô hiệu hoá hiệu ứng đó." }],
};
// Claude's Battle Mage activated; its link is the newest and a set trap of yours may answer it (RUL-018).
const chainWindow: Decision = {
	decider: 0,
	card: card("battle_mage"),
	trigger: "opp_effect",
	private: true,
	window: "chain",
	options: [
		{ id: "trap:0", label: "Sealing Rune" },
		{ id: "skip", label: "Bỏ qua" },
	],
};
const openChain: ChainLink[] = [{ player: 1, card: card("battle_mage"), kind: "activate", trigger: "per_turn" }];
const runeSpells: (SpellSlot | null)[] = [{ card: sealingRune, equip_to: -1, face_down: true }, null, null];

/**
 * Claude activated an effect and you hold a trap that answers it (RUL-018): titled "Phản hồi hiệu ứng", a subtitle
 * naming the newest link, its trigger and who controls it, your trap's card beside the options, the same countdown.
 */
export const ChainWindow: Story = {
	args: { decision: chainWindow, chain: openChain, spells: runeSpells },
	render: (args) => <TrapWindowNow {...args} inMs={20000} />,
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi hiệu ứng" });
		await expect(dialog.querySelector("[data-chain-subtitle]")).toHaveTextContent("Battle Mage · Mỗi lượt (Claude)");
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Sealing Rune", "Bỏ qua"]);
		await expect(dialog.querySelector('[data-card="sealing_rune"]')).toHaveAttribute("data-size", "detail");
		await expect(dialog).toHaveTextContent(/Tự bỏ qua sau (19|20)s/);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{Enter}{Enter}");
		await expect(args.onChoose).toHaveBeenCalledOnce();
		await expect(args.onChoose).toHaveBeenCalledWith("trap:0");
	},
};

// Two Từ tay monsters in your hand (RUL-030), with the owner's art as the catalogue serves it.
const handTrapInfo = (id: string, name: string, atk: number, def: number, text: string): CardInfo => ({
	...CATALOG.wolf_pup,
	id,
	name,
	atk,
	def,
	effects: [{ trigger: "from_hand", text }],
	printings: [
		{ style: "normal", image: `/cards/img/${id}.webp` },
		{ style: "foil", image: `/cards/img/${id}.webp` },
	],
});
const handTrapCatalog: Record<string, CardInfo> = {
	...CATALOG,
	moth_spirit: handTrapInfo("moth_spirit", "Moth Spirit", 0, 2, "Từ tay, khi đối thủ dùng 1 lá Phép: bỏ lá này vào mộ, vô hiệu lá Phép đó."),
	hush_crow: handTrapInfo("hush_crow", "Hush Crow", 1, 1, "Từ tay, khi đối thủ kích hoạt hiệu ứng: bỏ lá này vào mộ; đến hết lượt, đối thủ không thêm được lá nào từ deck lên tay bằng hiệu ứng."),
};
const handTrapWindow: Decision = {
	decider: 0,
	card: card("battle_mage"),
	trigger: "opp_effect",
	private: true,
	window: "chain",
	options: [
		{ id: "trap:0", label: "Sealing Rune" },
		{ id: "hand:3", label: "Moth Spirit", label_en: "Moth Spirit", card: "moth_spirit" },
		{ id: "hand:5", label: "Hush Crow", label_en: "Hush Crow", card: "hush_crow" },
		{ id: "skip", label: "Bỏ qua" },
	],
};

/**
 * RUL-030: the chain window also lists the hand cards that can answer, each with its face, beside the trap and Bỏ qua.
 * A one-line hint says the card goes to the graveyard (one per turn); the detail follows the focused option.
 */
export const HandTrapWindow: Story = {
	args: { decision: handTrapWindow, chain: openChain, spells: runeSpells, catalog: handTrapCatalog },
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi hiệu ứng" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Sealing Rune", "Moth Spirit", "Hush Crow", "Bỏ qua"]);
		await expect(dialog.querySelector("[data-hand-hint]")).toHaveTextContent("Từ tay: bỏ 1 lá từ tay vào mộ để phản hồi (mỗi lượt 1 lá).");
		await expect(dialog.querySelectorAll('button[data-option^="hand:"] img').length).toBe(2);
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await expect(dialog.querySelector('[data-card="sealing_rune"]')).toHaveAttribute("data-size", "detail");
		await userEvent.keyboard("{ArrowDown}");
		await waitFor(() => expect(detailText()).toContain("Moth Spirit"));
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("hand:3");
	},
};

// EFX-078: Claude's third summon of the turn opens a window for you; Omen Comet in hand and a set Falling Stars answer it.
const fallingStars: Card = {
	...sealingRune,
	id: "falling_stars",
	name: "Falling Stars",
	effects: [{ trigger: "opp_third_summon", text: "phá mọi quái đối thủ đã Triệu hồi trong lượt này." }],
};
const thirdSummonCatalog: Record<string, CardInfo> = {
	...handTrapCatalog,
	omen_comet: handTrapInfo("omen_comet", "Omen Comet", 6, 2, "Từ tay, khi đối thủ Triệu hồi lá thứ 3 trong lượt: hiến tế mọi quái trên sân cả hai bên, rồi Triệu hồi ĐB lá này lên sân bạn."),
};
const thirdSummonWindow: Decision = {
	decider: 0,
	card: sealingRune,
	trigger: "opp_third_summon",
	private: true,
	window: "third_summon",
	options: [
		{ id: "trap:0", label: "Falling Stars" },
		{ id: "hand:2", label: "Omen Comet", label_en: "Omen Comet", card: "omen_comet" },
		{ id: "skip", label: "Bỏ qua" },
	],
};

/** EFX-078: the third-summon window is titled "Phản hồi Triệu hồi lá thứ 3" and lists the trap, the hand card and Bỏ qua. */
export const ThirdSummonWindow: Story = {
	args: { decision: thirdSummonWindow, spells: [{ card: fallingStars, equip_to: -1, face_down: true }, null, null], catalog: thirdSummonCatalog },
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi Triệu hồi lá thứ 3" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Falling Stars", "Omen Comet", "Bỏ qua"]);
		await expect(dialog.querySelector("[data-hand-hint]")).toHaveTextContent("Từ tay: bỏ 1 lá từ tay vào mộ để phản hồi (mỗi lượt 1 lá).");
		await expect(dialog.querySelector("[data-chain-subtitle]")).toBeNull();
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await userEvent.keyboard("{ArrowDown}");
		await waitFor(() => expect(detailText()).toContain("Omen Comet"));
		await userEvent.keyboard("{Enter}");
		await expect(args.onChoose).toHaveBeenCalledWith("hand:2");
	},
};

/** No deadline (an old server): no countdown at all. */
export const ChainWindowNoDeadline: Story = {
	args: { decision: chainWindow, chain: openChain, spells: runeSpells },
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Phản hồi hiệu ứng" });
		await expect(dialog.querySelector("[data-chain-subtitle]")).toHaveTextContent("Battle Mage · Mỗi lượt (Claude)");
		await expect(dialog.querySelector("[data-countdown]")).toBeNull();
	},
};

const detailText = () => document.querySelector("[data-card-detail]")?.textContent ?? "";

/** WEB-024: a hand pick shows a thumbnail per card, and the detail follows the focused option; Bỏ qua goes back to the source card. */
export const OptionCardsFollowFocus: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("goblin_queen"),
			trigger: "per_turn",
			private: true,
			options: [
				{ id: "card:goblin_scout", label: "Goblin Scout", card: "goblin_scout" },
				{ id: "card:wolf_pup", label: "Wolf Pup", card: "wolf_pup" },
				{ id: "skip", label: "Bỏ qua" },
			],
		},
	},
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Goblin Queen/ });
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await waitFor(() => expect(detailText()).toContain("Goblin Scout"));
		await expect(dialog.querySelectorAll("button[data-option] img").length).toBe(2);
		await userEvent.keyboard("{ArrowDown}");
		await waitFor(() => expect(detailText()).toContain("Wolf Pup"));
		await userEvent.keyboard("{ArrowDown}");
		await waitFor(() => expect(detailText()).toContain("Goblin Queen"));
		await expect(dialog.querySelector('button[data-option="skip"] img')).toBeNull();
	},
};

/** A board-unit pick (`slot:N`): each option names the unit's card and shows its thumbnail. */
export const BoardUnitPick: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("goblin_queen"),
			trigger: "per_turn",
			options: [
				{ id: "slot:0", label: "Knight (ô 1)", card: "knight" },
				{ id: "slot:1", label: "Baby Slime (ô 2)", card: "slime_token" },
			],
		},
	},
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Goblin Queen/ });
		await waitFor(() => expect(dialog.querySelectorAll("button[data-option] img").length).toBe(2));
		await waitFor(() => expect(options(dialog)[0]).toHaveFocus());
		await waitFor(() => expect(detailText()).toContain("Knight"));
		await userEvent.keyboard("{ArrowDown}");
		await waitFor(() => expect(detailText()).toContain("Baby Slime"));
	},
};

/** EFX-081: Claude's card asks you (`by_opponent`): the header says so; you pick your own monster. */
export const OpponentCardStep: Story = {
	args: {
		decision: {
			decider: 0,
			by_opponent: true,
			card: card("goblin_queen"),
			trigger: "cast",
			options: [
				{ id: "pick:0", label: "Knight (ô 1)", card: "knight" },
				{ id: "pick:1", label: "Baby Slime (ô 2)", card: "slime_token" },
			],
		},
	},
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Goblin Queen/ });
		await expect(dialog.querySelector("[data-by-opponent]")).toHaveTextContent("Lá của Claude: bạn chọn.");
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Knight (ô 1)", "Baby Slime (ô 2)"]);
	},
};

/** A face-down spell has no card: its row has no thumbnail and no empty box. */
export const FaceDownOptionNoThumb: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("gust"),
			options: [
				{ id: "p0:0", label: "Iron Sword (ô 1)", card: "knight" },
				{ id: "p1:1", label: "Lá úp (ô 2)" },
			],
		},
	},
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog");
		await waitFor(() => expect(dialog.querySelector('button[data-option="p0:0"] img')).not.toBeNull());
		await expect(dialog.querySelector('button[data-option="p1:1"] img')).toBeNull();
	},
};

/** AGT-016: with the text language English the options read `label_en` (an option without one keeps `label`), and the countdown names the first option in English. */
export const EnglishMode: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("slime"),
			options: [
				{ id: "attack:0", label: "Tấn công, ô 1", label_en: "Attack, slot 1" },
				{ id: "defense:0", label: "Phòng thủ, ô 1", label_en: "Defense, slot 1" },
				{ id: "legacy", label: "Không có bản dịch" },
			],
		},
	},
	beforeEach: () => {
		updateSettings({ cardTextLang: "en" });
		return () => updateSettings({ cardTextLang: "vi" });
	},
	render: (args) => <TrapWindowNow {...args} inMs={30000} />,
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Attack, slot 1", "Defense, slot 1", "Không có bản dịch"]);
		// Q2: the countdown is chrome, so it follows the interface language (Vietnamese here); the quoted pick follows the card text language.
		await expect(dialog).toHaveTextContent(/Tự chọn "Attack, slot 1" sau \d+s/);
	},
};

/** The window title, the hand hint and the countdown follow the interface language; a live switch to Vietnamese re-renders them. */
export const English: Story = {
	args: { decision: chainWindow, chain: openChain, spells: runeSpells },
	beforeEach: uiLangStory("en"),
	render: (args) => <TrapWindowNow {...args} inMs={20000} />,
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Respond to an effect" });
		await expect(dialog.querySelector("[data-chain-subtitle]")).toHaveTextContent("Battle Mage · Mỗi lượt (Claude)");
		await expect(dialog).toHaveTextContent(/Auto-skip in (19|20)s/);
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(within(document.body).getByRole("dialog", { name: "Phản hồi hiệu ứng" })).toBeInTheDocument());
		await expect(within(document.body).getByRole("dialog")).toHaveTextContent(/Tự bỏ qua sau (19|20)s/);
	},
};

/** The interface in English over Vietnamese card text: the countdown is English, the quoted option stays Vietnamese. */
export const EnglishUi: Story = {
	args: {
		decision: {
			decider: 0,
			card: card("slime"),
			by_opponent: true,
			options: [
				{ id: "attack:0", label: "Tấn công, ô 1", label_en: "Attack, slot 1" },
				{ id: "defense:0", label: "Phòng thủ, ô 1", label_en: "Defense, slot 1" },
			],
		},
	},
	beforeEach: uiLangStory("en"),
	render: (args) => <TrapWindowNow {...args} inMs={30000} />,
	play: async () => {
		const dialog = await within(document.body).findByRole("dialog", { name: "Slime effect" });
		await expect(options(dialog).map((button) => button.textContent)).toEqual(["Tấn công, ô 1", "Phòng thủ, ô 1"]);
		await expect(dialog).toHaveTextContent(/Auto-picks "Tấn công, ô 1" in \d+s/);
		await expect(dialog).toHaveTextContent("Claude's card: you choose.");
	},
};
