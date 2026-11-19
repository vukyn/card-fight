import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { expect, fn, waitFor, within } from "storybook/test";
import type { Action, Scenario, Skin, Stance, Unit } from "@/types";
import { card, SCENARIOS } from "@/fixtures";
import { DuelTable, type DuelTableProps } from "@/components/duel";

function skinOf(context: Pick<StoryContext, "globals">): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

/** A scenario's data as DuelTable props; the skin comes from the toolbar at render time. */
function fromScenario(scenario: Scenario): DuelTableProps {
	return {
		view: scenario.view,
		legal: scenario.legal,
		catalog: scenario.catalog,
		skin: "parchment",
		fieldSlots: 3,
		log: scenario.log,
		agentStatus: scenario.agentStatus,
		agentItems: scenario.agentItems,
		onRestart: fn(),
		onNewGame: fn(),
	};
}

/** The legal actions of one hand card — what a real cursor would open a menu with. */
function handActions(legal: Action[], handIdx: number): Action[] {
	return legal.filter((action) => action.hand_idx === handIdx);
}

const DESKTOP = { viewport: { value: "desktop", isRotated: false } };
const LAPTOP = { viewport: { value: "laptop", isRotated: false } };

/**
 * The table must fit the viewport. The root clips (`overflow: hidden`), so the page
 * can never scroll and checking the document alone proves nothing: the table area
 * itself must hold its content, and both player strips must sit inside the viewport.
 */
async function expectNoPageScroll() {
	await waitFor(() => {
		const table = document.querySelector<HTMLElement>('main[aria-label="Bàn đấu"]');
		expect(table).not.toBeNull();
		expect(table!.scrollHeight).toBeLessThanOrEqual(table!.clientHeight);
		expect(table!.scrollWidth).toBeLessThanOrEqual(table!.clientWidth);
		const top = document.querySelector('[data-who="opponent"]')!.getBoundingClientRect();
		const bottom = document.querySelector('[data-who="me"]')!.getBoundingClientRect();
		expect(top.top).toBeGreaterThanOrEqual(0);
		expect(bottom.bottom).toBeLessThanOrEqual(window.innerHeight);
		expect(document.documentElement.scrollHeight).toBeLessThanOrEqual(window.innerHeight);
		expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
	});
}

/** Asserts the story really runs at the size it claims. */
async function expectViewport(width: number, height: number) {
	await expect([window.innerWidth, window.innerHeight]).toEqual([width, height]);
}

const meta = {
	title: "Duel/DuelTable",
	component: DuelTable,
	args: fromScenario(SCENARIOS.myMain1),
	render: (args, context) => <DuelTable {...args} skin={skinOf(context)} />,
	play: async () => {
		await expectNoPageScroll();
	},
} satisfies Meta<typeof DuelTable>;

export default meta;
type Story = StoryObj<typeof meta>;

const main1 = SCENARIOS.myMain1;

/** Your turn, Main 1: the cursor on your first hand card with its summon menu open. */
export const MyMain1: Story = {
	args: {
		...fromScenario(main1),
		cursor: { row: "hand", idx: 0 },
		menu: { actions: handActions(main1.legal, 0), focusedIdx: 0 },
	},
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		if (window.innerWidth === 1440) await expectViewport(1440, 900);
		await expectNoPageScroll();
		const canvas = within(canvasElement);
		await expect(within(canvas.getByRole("list", { name: "Tay bài" })).getAllByRole("listitem")).toHaveLength(3);
		await expect(canvasElement.querySelector('[data-hint="discard"]')).toBeNull();
		await expect(await canvas.findByRole("listbox", { name: /Hành động/ })).toBeInTheDocument();
	},
};

/** Same as MyMain1 at 1280×720: the smallest desktop the table must fit without scrolling. */
export const MyMain1Laptop: Story = {
	...MyMain1,
	globals: LAPTOP,
	play: async (context) => {
		await expectViewport(1280, 720);
		await MyMain1.play?.(context);
	},
};

/** Your turn, the cursor on the "Kết thúc lượt" phase button. */
export const MyMain1ButtonFocus: Story = {
	args: { ...fromScenario(main1), cursor: { row: "buttons", idx: 2 } },
};

/** Battle: your Wolf Pup attacks, the cursor on a highlighted legal target. */
export const MyBattleTargeting: Story = {
	args: {
		...fromScenario(SCENARIOS.myBattle),
		cursor: { row: "oppField", idx: 0 },
		targeting: { attackerIdx: 0, targetIdxs: [0, 1] },
	},
};

/** End phase over the hand limit: every legal action is a discard, so the hint shows. */
export const MyEndDiscard: Story = {
	args: { ...fromScenario(SCENARIOS.myEndDiscard), cursor: { row: "hand", idx: 4 } },
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(canvasElement.querySelector('[data-hint="discard"]')).not.toBeNull();
	},
};

const claudeAttack = SCENARIOS.claudeTurnAttack;

/** Claude's turn replayed: its Archer attacks your Wolf Pup, with its reason in the bubble. */
export const ClaudeTurnReplayAttack: Story = {
	args: {
		...fromScenario(claudeAttack),
		replay: {
			usedCard: card("archer"),
			from: { row: "oppField", idx: 1 },
			to: { row: "myField", idx: 0 },
			reason: "Archer mạnh hơn Wolf Pup.",
		},
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await waitFor(() => expect(canvasElement.ownerDocument.querySelector('[data-testid="replay-arrow"] path[d^="M"]')).not.toBeNull());
	},
};

/** A replayed direct attack: the arrow points at your HP. */
export const ClaudeTurnReplayDirect: Story = {
	args: {
		...fromScenario(claudeAttack),
		replay: { usedCard: card("archer"), from: { row: "oppField", idx: 1 }, to: "hp", reason: "Sân bạn trống, đánh thẳng." },
	},
	play: ClaudeTurnReplayAttack.play,
};

export const GameOverWin: Story = {
	args: fromScenario(SCENARIOS.gameOverWin),
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(canvasElement.querySelector('[data-result="win"]')).not.toBeNull();
	},
};

export const GameOverLose: Story = {
	args: fromScenario(SCENARIOS.gameOverLose),
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(canvasElement.querySelector('[data-result="lose"]')).not.toBeNull();
	},
};

/** The agent process died mid-match: restart button in the panel, hint on the table. */
export const AgentStopped: Story = {
	args: fromScenario(SCENARIOS.agentStopped),
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(within(canvasElement).getByRole("button", { name: /Khởi động lại/i })).toBeInTheDocument();
	},
};

const full = SCENARIOS.fieldFull;

/** Both fields full (3/3), one defense card per side lying sideways, discard piles in use. */
export const FieldFull: Story = {
	args: {
		...fromScenario(full),
		view: {
			...full.view,
			me: { ...full.view.me, discard: [card("slime"), card("goblin_scout")] },
			opponent: { ...full.view.opponent, discard: [card("bat_swarm")] },
		},
		cursor: { row: "myField", idx: 0 },
	},
	globals: DESKTOP,
	play: async () => {
		await expectViewport(1440, 900);
		await expectNoPageScroll();
	},
};

/** FieldFull at 1280×720. */
export const FieldFullLaptop: Story = {
	...FieldFull,
	globals: LAPTOP,
	play: async () => {
		await expectViewport(1280, 720);
		await expectNoPageScroll();
	},
};

/** Turn 1: both fields empty, dashed slots only. */
export const FieldEmpty: Story = {
	args: { ...fromScenario(SCENARIOS.fieldEmpty), cursor: { row: "hand", idx: 0 } },
};

function unit(id: string, stance: Stance, attacked = false): Unit {
	return { card: card(id), stance, summoned_turn: 1, attacked, stance_changed: false };
}

/**
 * Worst case for fit: a 5-slot ruleset, both fields full with defense cards lying
 * sideways, a 6-card hand and both discard piles in use.
 */
export const FiveSlots: Story = {
	args: {
		...fromScenario(full),
		fieldSlots: 5,
		view: {
			...full.view,
			me: {
				...full.view.me,
				hand: SCENARIOS.myEndDiscard.view.me.hand,
				hand_count: 6,
				field: [
					unit("wolf_pup", "attack"),
					unit("stone_golem", "defense"),
					unit("knight", "attack", true),
					unit("shield_bearer", "defense"),
					unit("long_name_hero", "attack"),
				],
				discard: [card("slime")],
			},
			opponent: {
				...full.view.opponent,
				hand_count: 7,
				field: [
					unit("shield_bearer", "defense"),
					unit("archer", "attack"),
					unit("dragon_whelp", "attack"),
					unit("stone_golem", "defense"),
					unit("legendary_dragon", "defense"),
				],
				discard: [card("bat_swarm")],
			},
		},
		cursor: { row: "myField", idx: 1 },
	},
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		await expectViewport(1440, 900);
		await expectNoPageScroll();
		await expect(canvasElement.querySelectorAll('[data-region="myField"] [data-zone]')).toHaveLength(5);
	},
};

/** FiveSlots at 1280×720. */
export const FiveSlotsLaptop: Story = {
	...FiveSlots,
	globals: LAPTOP,
	play: async ({ canvasElement }) => {
		await expectViewport(1280, 720);
		await expectNoPageScroll();
		await expect(canvasElement.querySelectorAll('[data-region="oppField"] [data-zone]')).toHaveLength(5);
	},
};
