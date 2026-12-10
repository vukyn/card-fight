import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import type { Action, Card, GameEvent, Scenario, Stance, Unit } from "@/types";
import { card, KEYWORDS, restyleView, SCENARIOS, SLIME_TOKEN, withSlot } from "@/fixtures";
import { DuelTable, type DuelTableProps } from "@/components/duel";
import { ChatPanel } from "@/components/panel";
import { actionsAt, localizeKeywords } from "@/utils";
import { uiLangStory } from "@/fixtures/uiLang";
import { updateSettings } from "@/hooks/useSettings";

/** A scenario's data as DuelTable props. */
function fromScenario(scenario: Scenario): DuelTableProps {
	return {
		view: scenario.view,
		legal: scenario.legal,
		catalog: scenario.catalog,
		fieldSlots: 3,
		log: scenario.log,
		agent: scenario.agent,
		agentItems: scenario.agentItems,
		onRestart: fn(),
		onNewGame: fn(),
	};
}

/** The menu of one hand card — what a real cursor opens: one entry per stance (or a discard). */
function handActions(legal: Action[], handIdx: number): Action[] {
	return actionsAt({ row: "hand", idx: handIdx }, legal);
}

/** The first logged event of a type by Claude: the event a replay step starts from. */
function firstOf(scenario: Scenario, type: string): GameEvent {
	const found = scenario.log.find((event) => event.type === type && event.player !== scenario.view.you);
	if (!found) throw new Error(`${scenario.name}: no ${type} event in the log`);
	return found;
}

const DESKTOP = { viewport: { value: "desktop", isRotated: false } };
const LAPTOP = { viewport: { value: "laptop", isRotated: false } };
const TABLET = { viewport: { value: "tablet_landscape", isRotated: false } };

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

function overlaps(a: DOMRect, b: DOMRect): boolean {
	return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
}

/** Your field slot `idx`: its zone wrapper and the card drawn in it. */
function myZone(root: HTMLElement, idx: number) {
	const zone = root.querySelector<HTMLElement>(`[data-region="myField"] [data-zone="${idx}"]`);
	if (!zone) throw new Error(`no zone ${idx} on your field`);
	return { zone, face: zone.querySelector<HTMLElement>("[data-card]") };
}

/** A unit with no legal action is dimmed and disabled; one with an action is not. */
async function expectFieldDimming(root: HTMLElement, actionable: number, inactive: number) {
	const off = myZone(root, inactive);
	await expect(off.zone).toHaveAttribute("aria-disabled", "true");
	await expect(off.face).toHaveAttribute("data-state", "dimmed");
	const on = myZone(root, actionable);
	await expect(on.zone).not.toHaveAttribute("aria-disabled");
	await expect(on.face).not.toHaveAttribute("data-state", "dimmed");
}

/** Asserts the story really runs at the size it claims. */
async function expectViewport(width: number, height: number) {
	await expect([window.innerWidth, window.innerHeight]).toEqual([width, height]);
}

const meta = {
	title: "Duel/DuelTable",
	component: DuelTable,
	args: fromScenario(SCENARIOS.myMain1),
	play: async () => {
		await expectNoPageScroll();
	},
} satisfies Meta<typeof DuelTable>;

export default meta;
type Story = StoryObj<typeof meta>;

const main1 = SCENARIOS.myMain1;

/**
 * Your turn, Main 1: the cursor on your first hand card with its summon menu open above it.
 * Stone Golem already changed stance this turn, so it has no action and is dimmed.
 */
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
		await expectFieldDimming(canvasElement, 0, 1);
		// The menu opens above the selected card and leaves its neighbours uncovered.
		await waitFor(() => {
			const menu = canvasElement.ownerDocument.querySelector<HTMLElement>("[data-menu-anchor]")!.getBoundingClientRect();
			const cards = [...canvasElement.querySelectorAll<HTMLElement>('[data-region="hand"] [data-hand-idx]')].map((item) => item.getBoundingClientRect());
			expect(menu.bottom).toBeLessThanOrEqual(cards[0].top);
			for (const neighbour of cards.slice(1)) expect(overlaps(menu, neighbour)).toBe(false);
			expect(menu.top).toBeGreaterThanOrEqual(0);
			expect(menu.left).toBeGreaterThanOrEqual(0);
			expect(menu.right).toBeLessThanOrEqual(window.innerWidth);
		});
	},
};

/** The Mực nước (RUL-020) is a public marker above the hint row, at level 3 here; the table still fits the viewport. */
export const WaterRising: Story = {
	args: { ...fromScenario(main1), view: { ...main1.view, water_level: 3 } },
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(within(canvasElement).getByRole("img", { name: "Mực nước 3/5" })).toBeInTheDocument();
	},
};

/** View mode: the cursor rests on Claude's field on your turn and the table says it only inspects. */
export const Viewing: Story = {
	args: {
		...fromScenario(main1),
		cursor: { row: "oppField", idx: 0 },
		viewing: true,
	},
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(canvasElement).toHaveTextContent("Đang xem bài");
		await expect(canvasElement.querySelector('[data-hint="view-key"]')).toBeNull();
		await expect(within(canvasElement).queryByRole("listbox")).toBeNull();
	},
};

/** main1 with Claude's first unit given Bất tử 1 and `used` saves spent this turn. */
function undyingView(used: number) {
	const first = main1.view.opponent.field[0] as Unit;
	const phoenix: Unit = { ...first, card: { ...first.card, undying: 1 }, ...(used > 0 && { undying_used: used }) };
	return { ...main1.view, opponent: { ...main1.view.opponent, field: withSlot(main1.view.opponent.field, 0, phoenix) } };
}

/** Claude's first unit holds Bất tử 1, used this turn: the detail note says it has no save left. */
export const UndyingSpent: Story = {
	args: { ...fromScenario(main1), view: undyingView(1), cursor: { row: "oppField", idx: 0 }, viewing: true },
	play: async ({ canvasElement }) => {
		await expect(canvasElement).toHaveTextContent("hết Bất tử lượt này");
		await expect(canvasElement.querySelector('[data-region="oppField"] [data-zone="0"] [data-shield]')).toBeNull();
	},
};

/** The same unit with its save unused: no note, the field shows the shield instead. */
export const UndyingFresh: Story = {
	args: { ...fromScenario(main1), view: undyingView(0), cursor: { row: "oppField", idx: 0 }, viewing: true },
	play: async ({ canvasElement }) => {
		await expect(canvasElement).not.toHaveTextContent("hết Bất tử lượt này");
		await expect(canvasElement.querySelector('[data-region="oppField"] [data-zone="0"] [data-shield]')).not.toBeNull();
	},
};

/** Claude's first unit has no printed Bất tử; an attached equip grants 1: the shield shows and the detail names it. */
export const EquipGrantsUndying: Story = {
	args: {
		...fromScenario(main1),
		view: {
			...main1.view,
			opponent: {
				...main1.view.opponent,
				field: withSlot(main1.view.opponent.field, 0, { ...(main1.view.opponent.field[0] as Unit), undying_bonus: 1 }),
				spells: [{ card: { ...card("iron_sword"), text: "Quái được trang bị có Bất tử.", equip: { undying: 1 } }, equip_to: 0 }, null, null],
			},
		},
		cursor: { row: "oppField", idx: 0 },
		viewing: true,
	},
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector('[data-region="oppField"] [data-zone="0"] [data-shield]')).not.toBeNull();
		await expect(canvasElement).toHaveTextContent("Bất tử (1)");
	},
};

/** The Khiêu khích keyword chip in the unit detail panel's rules line (the side panel, not the table). */
function tauntChip(canvasElement: HTMLElement): HTMLElement | null {
	const panel = within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" });
	return panel.querySelector<HTMLElement>('[data-size="detail"] [data-keyword="taunt"]');
}

/** Claude's first unit has no printed Khiêu khích; an attached equip grants it: the field detail shows the chip. */
export const EquipGrantsTaunt: Story = {
	args: {
		...fromScenario(main1),
		keywords: KEYWORDS,
		view: {
			...main1.view,
			opponent: {
				...main1.view.opponent,
				field: withSlot(main1.view.opponent.field, 0, { ...(main1.view.opponent.field[0] as Unit), taunt_granted: true }),
				spells: [{ card: { ...card("iron_sword"), name: "Knight's Shield", text: "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích.", equip: { taunt: true, faction: "knight" } }, equip_to: 0 }, null, null],
			},
		},
		cursor: { row: "oppField", idx: 0 },
		viewing: true,
	},
	play: async ({ canvasElement }) => {
		await expect(tauntChip(canvasElement)).not.toBeNull();
	},
};

function flyingChip(canvasElement: HTMLElement): HTMLElement | null {
	const panel = within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" });
	return panel.querySelector<HTMLElement>('[data-size="detail"] [data-keyword="flying"]');
}

/** Claude's first unit has no printed Bay; an attached equip grants it (EFX-061): the field detail shows the Bay chip. */
export const EquipGrantsFlying: Story = {
	args: {
		...fromScenario(main1),
		keywords: KEYWORDS,
		view: {
			...main1.view,
			opponent: {
				...main1.view.opponent,
				field: withSlot(main1.view.opponent.field, 0, { ...(main1.view.opponent.field[0] as Unit), flying_granted: true }),
				spells: [{ card: { ...card("iron_sword"), name: "Wings", text: "Quái được gắn có Bay.", equip: { flying: true } }, equip_to: 0 }, null, null],
			},
		},
		cursor: { row: "oppField", idx: 0 },
		viewing: true,
	},
	play: async ({ canvasElement }) => {
		await expect(flyingChip(canvasElement)).not.toBeNull();
	},
};

/** The same equip in your hand grants nothing yet: no Khiêu khích chip. */
export const EquipTauntInHand: Story = {
	args: {
		...fromScenario(main1),
		keywords: KEYWORDS,
		view: {
			...main1.view,
			me: { ...main1.view.me, hand: [{ ...card("iron_sword"), name: "Knight's Shield", text: "Chỉ gắn cho quái Phe Hiệp sĩ. Quái được gắn có Khiêu khích.", equip: { taunt: true, faction: "knight" } }, ...(main1.view.me.hand ?? []).slice(1)] },
		},
		cursor: { row: "hand", idx: 0 },
	},
	play: async ({ canvasElement }) => {
		// The shield's own text names Khiêu khích; only the keyword chip of the detail's rules line is the grant.
		await expect(within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" })).toHaveTextContent("Chỉ gắn cho quái Phe Hiệp sĩ");
		await expect(tauntChip(canvasElement)).toBeNull();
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

/**
 * MyMain1 at 1024×768. Below 1280 px the key hint gives way to the phase buttons: squeezed
 * beside them it wrapped a word per line, tripled your strip and pushed Claude's HP box off the top.
 */
export const MyMain1Tablet: Story = {
	...MyMain1,
	globals: TABLET,
	play: async (context) => {
		await expectViewport(1024, 768);
		await MyMain1.play?.(context);
		const strip = context.canvasElement.querySelector<HTMLElement>('[data-who="me"]')!.getBoundingClientRect();
		await expect(strip.height).toBeLessThan(80);
	},
};

/** Your turn, the cursor on the "Kết thúc lượt" phase button. */
export const MyMain1ButtonFocus: Story = {
	args: { ...fromScenario(main1), cursor: { row: "buttons", idx: 2 } },
};

/**
 * Battle: your Wolf Pup attacks, the cursor on a highlighted legal target. Your Stone Golem
 * stands in defense and cannot attack, so it is dimmed; Claude's field is never dimmed.
 */
export const MyBattleTargeting: Story = {
	args: {
		...fromScenario(SCENARIOS.myBattle),
		cursor: { row: "oppField", idx: 0 },
		targeting: {
			attackerIdx: 0,
			targetIdxs: SCENARIOS.myBattle.legal.flatMap((action) => (action.attacker_idx === 0 && !action.direct ? [action.target_idx] : [])),
		},
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expectFieldDimming(canvasElement, 0, 1);
		await expect(canvasElement.querySelectorAll('[data-region="oppField"] [data-state="dimmed"]')).toHaveLength(0);
	},
};

/** MyBattleTargeting with every card printed full-art. */
export const MyBattleTargetingFullArt: Story = {
	...MyBattleTargeting,
	args: { ...MyBattleTargeting.args, view: restyleView(MyBattleTargeting.args!.view!, "fullart") },
};

const direct = SCENARIOS.myBattleDirect;

/**
 * Battle against an empty field: the only target is Claude's HP box, highlighted like a
 * field target, with the cursor on it.
 */
export const MyBattleDirect: Story = {
	args: {
		...fromScenario(direct),
		cursor: { row: "oppHp", idx: 0 },
		targeting: { attackerIdx: 0, targetIdxs: [], direct: direct.legal.some((action) => action.attacker_idx === 0 && action.direct) },
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		const hp = within(canvasElement).getByRole("group", { name: /Đánh trực tiếp vào HP Claude/ });
		await expect(hp).toHaveAttribute("aria-current", "true");
		await expect(canvasElement.querySelectorAll('[data-region="oppField"] [data-target]')).toHaveLength(0);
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
			event: firstOf(claudeAttack, "attack"),
			usedCard: card("archer"),
			from: { row: "oppField", idx: 1 },
			to: { row: "myField", idx: 0 },
		},
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await waitFor(() => expect(canvasElement.ownerDocument.querySelector('[data-testid="replay-arrow"] path[d^="M"]')).not.toBeNull());
		const canvas = within(canvasElement);
		await expect(canvas.getAllByText("Claude: Archer tấn công Wolf Pup").length).toBeGreaterThan(0);
		await expect(canvas.getByText("“Archer mạnh hơn Wolf Pup.”")).toBeInTheDocument();
		await expect(canvas.getByRole("log")).toHaveTextContent("Claude rút 1 lá");
	},
};

const claudeDirect = SCENARIOS.claudeTurnDirect;

/** A replayed direct attack: the arrow points at your HP. */
export const ClaudeTurnReplayDirect: Story = {
	args: {
		...fromScenario(claudeDirect),
		replay: { event: firstOf(claudeDirect, "attack"), usedCard: card("archer"), from: { row: "oppField", idx: 1 }, to: "hp" },
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await waitFor(() => expect(canvasElement.ownerDocument.querySelector('[data-testid="replay-arrow"] path[d^="M"]')).not.toBeNull());
		const canvas = within(canvasElement);
		await expect(canvas.getAllByText("Claude: Archer tấn công trực tiếp").length).toBeGreaterThan(0);
		await expect(canvas.getByText("“Sân bạn trống, đánh thẳng.”")).toBeInTheDocument();
		// Your field really is empty: three slots, none holding a unit.
		await expect(canvasElement.querySelectorAll('[data-region="myField"] [data-zone]')).toHaveLength(3);
		await expect(canvasElement.querySelectorAll('[data-region="myField"] [data-zone] [aria-hidden] > *')).toHaveLength(0);
	},
};

/** ClaudeTurnReplayDirect with every card printed full-art. */
export const ClaudeTurnReplayDirectFullArt: Story = {
	...ClaudeTurnReplayDirect,
	args: { ...ClaudeTurnReplayDirect.args, view: restyleView(ClaudeTurnReplayDirect.args!.view!, "fullart") },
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
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("button", { name: /Khởi động lại/i })).toBeInTheDocument();
		await expect(canvas.getByText(/exit 1/)).toBeInTheDocument();
		await expect(canvas.getByText(/MCP server cardfight disconnected/)).toBeInTheDocument();
	},
};

/** A finished match never offers a restart, even though the caller passes the handler. */
export const GameOverNoRestart: Story = {
	args: { ...fromScenario(SCENARIOS.gameOverLose), agent: { state: "stopped", exit_code: 1 } },
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(within(canvasElement).queryByRole("button", { name: /Khởi động lại/i })).toBeNull();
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

/** FieldFull with every card printed full-art. */
export const FieldFullFullArt: Story = {
	...FieldFull,
	args: { ...FieldFull.args, view: restyleView(FieldFull.args!.view!, "fullart") },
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

const gap = SCENARIOS.fieldGap;

/**
 * Picking the slot of a summon: your empty slots 1 and 3 (from the legal summons) are lit, the
 * cursor on slot 1; the Wolf Pup in slot 2 is not a choice. Claude's middle slot stays an empty
 * gap: slots keep their place.
 */
export const SlotPicking: Story = {
	args: {
		...fromScenario(gap),
		cursor: { row: "myField", idx: 0 },
		slotPicking: { handIdx: 0, stance: "attack", slots: gap.legal.filter((action) => action.type === "summon" && action.hand_idx === 0 && action.stance === "attack").map((action) => action.field_idx) },
	},
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		const pickable = [...canvasElement.querySelectorAll<HTMLElement>('[data-region="myField"] [data-pickable]')].map((zone) => zone.getAttribute("data-zone"));
		await expect(pickable).toEqual(["0", "2"]);
		await expect(canvasElement.querySelectorAll('[data-region="oppField"] [data-pickable]')).toHaveLength(0);
		await expect(within(canvasElement).getByText("Ô 1, trống, chọn được để summon")).toBeInTheDocument();
		await expect(myZone(canvasElement, 0).zone).toHaveAttribute("aria-current", "true");
		await expect(canvasElement).toHaveTextContent("Chọn ô trống");
		await expect(within(canvasElement).queryByRole("listbox")).toBeNull();
		await expect(within(canvasElement).getByText("Ô 2, trống")).toBeInTheDocument();
	},
};

/** Turn 1: both fields empty, dashed slots only. */
export const FieldEmpty: Story = {
	args: { ...fromScenario(SCENARIOS.fieldEmpty), cursor: { row: "hand", idx: 0 } },
};

function unit(id: string, stance: Stance, attacked = false): Unit {
	return { card: card(id), stance, summoned_turn: 1, attacked, stance_changed: false };
}

/** Three Iron Sword on a side's monsters 0, 0 and 1: a full Phép/Bẫy row. */
const fullSpells = () => [0, 0, 1].map((equipTo) => ({ card: card("iron_sword"), equip_to: equipTo }));

/**
 * Worst case for fit: a 5-slot ruleset, both fields full with defense cards lying
 * sideways, both Phép/Bẫy rows and environment zones full, a 6-card hand and both
 * discard piles in use.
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
				spells: fullSpells(),
				env: card("ancient_forest"),
			},
			opponent: {
				...full.view.opponent,
				spells: fullSpells(),
				env: card("ancient_forest"),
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

const tokenScene = SCENARIOS.myMain1;
const tokenLog: GameEvent[] = [
	...tokenScene.log,
	{ seq: 10, turn: 3, player: 0, type: "destroy", card: card("slime") },
	{ seq: 11, turn: 3, player: 0, type: "decision", card: card("slime"), detail: "open" },
	{ seq: 12, turn: 3, player: 0, type: "decision", card: card("slime"), detail: "attack:2" },
	{ seq: 13, turn: 3, player: 0, type: "summon", card: SLIME_TOKEN, slot: 2, detail: "attack" },
];

/**
 * Slime's token on your field, at board size: the normal face with the owner's Baby Slime art, the
 * silver dashed token frame and a circled "T" in place of the rarity gem. It appeared this turn, so it has
 * already "attacked" and offers no action.
 */
export const TokenOnBoard: Story = {
	args: {
		...fromScenario(tokenScene),
		view: {
			...tokenScene.view,
			me: {
				...tokenScene.view.me,
				field: withSlot(tokenScene.view.me.field, 2, { card: SLIME_TOKEN, stance: "attack", summoned_turn: 3, attacked: false, stance_changed: true }),
				discard: [card("slime")],
			},
		},
		log: tokenLog,
		cursor: { row: "myField", idx: 2 },
	},
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		const { face } = myZone(canvasElement, 2);
		await expect(face).toHaveAttribute("data-card", "slime_token");
		await expect(face).toHaveAttribute("data-printing", "normal");
		await expect(face!.querySelector("[data-token-frame]")).not.toBeNull();
		// The table face is aria-hidden (the zone's label speaks for it), so look past that.
		await expect(within(face!).getByRole("img", { name: "Token", hidden: true })).toHaveAttribute("data-token-mark");
		await expect(within(face!).queryByRole("img", { name: /Độ hiếm/, hidden: true })).toBeNull();
		// What a screen reader hears for the slot says it is a token too.
		await expect(myZone(canvasElement, 2).zone).toHaveTextContent("Ô 3, Baby Slime (token), ATK 1 DEF 1, tấn công");
		// The real art must load, not fall back to the pattern.
		await waitFor(() => {
			const image = face!.querySelector<HTMLImageElement>('[data-art="image"] img');
			expect(image).not.toBeNull();
			expect(image!.naturalWidth).toBeGreaterThan(0);
		});
		await expect(face).toHaveTextContent("Baby Slime");
		const log = within(canvasElement).getByRole("log", { name: "Log ván", hidden: true });
		await expect(log).toHaveTextContent("Hiệu ứng Slime: chờ Bạn quyết định");
		// The decision closed before this view, so its label is unknown here: the raw id stands in.
		await expect(log).toHaveTextContent("Bạn chọn: attack:2");
	},
};

/**
 * A Dark Knight that attacked but still has an extra attack: it is not spent, so its zone must not
 * read "đã dùng" and the face is not drawn used (greyscale).
 */
export const AttackedWithExtraAttack: Story = {
	args: {
		...fromScenario(tokenScene),
		view: {
			...tokenScene.view,
			me: {
				...tokenScene.view.me,
				field: withSlot(tokenScene.view.me.field, 2, { ...unit("knight", "attack", true), extra_attacks: 1 }),
			},
		},
		cursor: { row: "myField", idx: 2 },
	},
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		const { zone, face } = myZone(canvasElement, 2);
		await expect(zone).toHaveTextContent("+1 lượt đánh");
		await expect(zone).not.toHaveTextContent("đã dùng");
		await expect(face).not.toHaveAttribute("data-state", "used");
	},
};

// Field spells (RUL-011) on main1: your Iron Sword on your Wolf Pup (zone 0) and your Ancient Forest; Claude's Archer
// in its slot 2 with a Iron Sword (zone 1), and its own Ancient Forest. ATK bonuses are the server's `atk_aura`: Wolf Pup and Stone Golem
// (Phe Rừng) get +1 from each forest, the Wolf Pup +2 more from its sword, the Archer +2 from its sword.
const sword = card("iron_sword");
const forest = card("ancient_forest");
const withAura = (entry: Unit | null, aura: number): Unit | null => (entry && aura > 0 ? { ...entry, atk_aura: aura } : entry);
const spellsView = {
	...main1.view,
	me: {
		...main1.view.me,
		field: main1.view.me.field.map((entry, index) => withAura(entry, index === 0 ? 4 : index === 1 ? 2 : 0)),
		spells: [{ card: sword, equip_to: 0 }, null, null],
		env: forest,
	},
	opponent: {
		...main1.view.opponent,
		field: withSlot(main1.view.opponent.field, 1, { ...unit("archer", "attack"), atk_aura: 2 }),
		spells: [null, { card: sword, equip_to: 1 }, null],
		env: forest,
	},
};

const rect = (root: HTMLElement, selector: string) => {
	const found = root.querySelector<HTMLElement>(selector);
	if (!found) throw new Error(`missing ${selector}`);
	return found.getBoundingClientRect();
};

/**
 * The board layout with spells: each side's Phép/Bẫy row sits away from the centre (under your monsters, above
 * Claude's), lined up with the monster row; the environment zone sits beside the monsters, next to the pile column;
 * an equip carries the same badge as its monster.
 */
async function expectSpellLayout(root: HTMLElement) {
	await expectNoPageScroll();
	const myRow = rect(root, '[data-region="myField"] [role="list"][aria-label="Field của bạn"]');
	const mySpells = rect(root, '[data-region="mySpells"]');
	const oppRow = rect(root, '[data-region="oppField"] [role="list"][aria-label="Field đối thủ"]');
	const oppSpells = rect(root, '[data-region="oppSpells"]');
	await expect(mySpells.top).toBeGreaterThanOrEqual(myRow.bottom);
	await expect(oppSpells.bottom).toBeLessThanOrEqual(oppRow.top);
	await expect(rect(root, '[data-region="hand"]').top).toBeGreaterThanOrEqual(mySpells.bottom);
	// Zone n lines up with monster slot n.
	for (const [spells, field] of [
		["mySpells", "myField"],
		["oppSpells", "oppField"],
	]) {
		const zone = rect(root, `[data-region="${spells}"] [data-spell-zone="1"]`);
		const slot = rect(root, `[data-region="${field}"] [data-zone="1"]`);
		await expect(Math.abs(zone.left + zone.width / 2 - (slot.left + slot.width / 2))).toBeLessThan(1);
	}
	// The environment zone: between the left pile and the monsters, on the monster row.
	for (const [env, field, pile] of [
		["myEnv", "myField", "deck"],
		["oppEnv", "oppField", "discard"],
	]) {
		const zone = rect(root, `[data-region="${env}"] [data-spell-zone="0"]`);
		const slot = rect(root, `[data-region="${field}"] [data-zone="0"]`);
		await expect(zone.right).toBeLessThanOrEqual(slot.left);
		await expect(zone.left).toBeGreaterThanOrEqual(rect(root, `[data-region="${field}"] [data-pile="${pile}"]`).right);
		await expect(Math.abs(zone.top + zone.height / 2 - (slot.top + slot.height / 2))).toBeLessThan(1);
	}
}

/** Spells on both sides of the table, the cursor on your hand. */
export const SpellsBothSides: Story = {
	args: { ...fromScenario(main1), view: spellsView, cursor: { row: "hand", idx: 0 } },
	globals: DESKTOP,
	play: async ({ canvasElement }) => {
		await expectSpellLayout(canvasElement);
		const canvas = within(canvasElement);
		// The equip link: the same badge on the spell's zone and on its monster, both named in words.
		await expect(canvasElement.querySelector('[data-region="mySpells"] [data-spell-zone="0"] [data-equip-mark="0"]')).not.toBeNull();
		await expect(canvasElement.querySelector('[data-region="myField"] [data-zone="0"] [data-equip-mark="0"]')).not.toBeNull();
		await expect(canvasElement.querySelector('[data-region="oppField"] [data-zone="1"] [data-equip-mark="1"]')).not.toBeNull();
		await expect(within(canvas.getByRole("list", { name: "Phép/Bẫy của bạn" })).getAllByRole("listitem")[0]).toHaveTextContent("Phép 1, Iron Sword, Lá Phép Trang bị, trang bị cho Ô 1 (Wolf Pup)");
		await expect(within(canvas.getByRole("list", { name: "Field của bạn" })).getAllByRole("listitem")[0]).toHaveTextContent("Trang bị: Iron Sword");
		await expect(canvas.getByRole("group", { name: "Môi trường đối thủ" })).toHaveTextContent("Ancient Forest");
		// Empty zones are only a faint outline.
		await expect(canvasElement.querySelectorAll('[data-region="mySpells"] [data-spell-zone]:not([data-filled])')).toHaveLength(2);
	},
};

/** SpellsBothSides at 1280×720: the two spell rows still fit the smallest desktop. */
export const SpellsBothSidesLaptop: Story = {
	...SpellsBothSides,
	globals: LAPTOP,
	play: async (context) => {
		await expectViewport(1280, 720);
		await SpellsBothSides.play?.(context);
	},
};

/** SpellsBothSides at 1024×768: the environment zone and both piles fit beside the monster row. */
export const SpellsBothSidesTablet: Story = {
	...SpellsBothSides,
	globals: TABLET,
	play: async (context) => {
		await expectViewport(1024, 768);
		await SpellsBothSides.play?.(context);
	},
};

/** View mode on Claude's equip: the detail shows the spell and the monster it is on. */
export const SpellZoneDetail: Story = {
	args: { ...fromScenario(main1), view: spellsView, cursor: { row: "oppSpells", idx: 1 }, viewing: true },
	play: async ({ canvasElement }) => {
		const detail = within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" });
		await expect(detail).toHaveTextContent("Quái được trang bị +2 ATK.");
		await expect(detail).toHaveTextContent("Trang bị cho Ô 2 (Archer)");
		await expect(canvasElement.querySelector('[data-region="oppSpells"] [data-spell-zone="1"]')).toHaveAttribute("aria-current", "true");
	},
};

// Your Forest Labyrinth in zone 2 with 2 turns left (RUL-015).
const labyrinthCard: Card = {
	id: "forest_labyrinth",
	name: "Forest Labyrinth",
	atk: 0,
	def: 0,
	type: "spell",
	spell: "continuous",
	text: "Tồn tại tối đa 3 lượt.",
	continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true },
};
const continuousView = { ...spellsView, me: { ...spellsView.me, spells: [spellsView.me.spells[0], { card: labyrinthCard, equip_to: -1, turns_left: 2 }, null] } };

/** View mode on your continuous spell: the detail shows the same countdown as the strip's pill (WEB-020). */
export const ContinuousZoneDetail: Story = {
	args: { ...fromScenario(main1), view: continuousView, cursor: { row: "mySpells", idx: 1 }, viewing: true },
	play: async ({ canvasElement }) => {
		const detail = within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" });
		await expect(detail).toHaveTextContent("Liên tục · còn 2 lượt");
		await expect(canvasElement.querySelector('[data-region="mySpells"] [data-spell-zone="1"] [data-turns-left="2"]')).not.toBeNull();
	},
};

/** View mode on your equipped Wolf Pup: the detail lists its equip, and its ATK counts the bonuses. */
export const EquippedUnitDetail: Story = {
	args: { ...fromScenario(main1), view: spellsView, cursor: { row: "myField", idx: 0 }, viewing: true },
	play: async ({ canvasElement }) => {
		const detail = within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" });
		await expect(detail).toHaveTextContent("Trang bị: Iron Sword");
		await expect(detail).toHaveTextContent("ATK 6(2+4)");
	},
};

// Your Iron Sword in hand, two monsters it may go on.
const equipView = { ...spellsView, me: { ...spellsView.me, hand: [sword, ...(spellsView.me.hand ?? [])], hand_count: 4 } };
const equipCast = (slot: number): Action => ({ id: `cast:0:${slot}`, type: "cast", hand_idx: 0, field_idx: slot, attacker_idx: -1, target_idx: -1, grave_idx: -1, direct: false, stance: "" });

/** The equip target step: your monsters its casts name are lit, the cursor on the first; the hint says what to do. */
export const EquipTargetStep: Story = {
	args: {
		...fromScenario(main1),
		view: equipView,
		legal: [equipCast(0), equipCast(1), ...main1.legal.filter((action) => action.type === "end_turn")],
		cursor: { row: "myField", idx: 0 },
		equipping: { handIdx: 0, slots: [0, 1] },
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		await expect(canvasElement.querySelectorAll('[data-region="myField"] [data-equip-target]')).toHaveLength(2);
		await expect(canvasElement).toHaveTextContent("Chọn quái để trang bị");
		const detail = within(canvasElement).getByRole("complementary", { name: "Bảng bên phải" });
		await expect(detail).toHaveTextContent("Iron Sword");
	},
};


/*
 * Settings: hidden side-panel blocks (spec 2026-11-29-settings-design.md). A hidden block is not
 * rendered at all, the blocks left take its room, and the card detail always stays. The action row
 * at the top (`Cách chơi`, `Ván mới`, `Cài đặt`) sits outside every hideable block.
 */
const ALL_SHOWN = { bubble: true, agent: true, chat: true, log: true };

/** A live chat panel, so hiding the chat removes a real block. */
const CHAT = <ChatPanel lines={[]} status={{ on: true, busy: false, left: 3 }} onSend={fn()} onToggle={fn()} />;

/**
 * Log hidden: the bubble, the agent and the chat stay, and the panel ends after the chat with no
 * empty box. `L` does nothing in this state and its key hint goes (picked over "show it
 * temporarily": a key that summons a block the player chose to hide surprises more than it helps;
 * the setting is one `S` away).
 */
export const PanelsLogHidden: Story = {
	args: { ...fromScenario(main1), chat: CHAT, onHelp: fn(), onSettings: fn(), panels: { ...ALL_SHOWN, log: false } },
	parameters: {
		docs: {
			description: {
				story: "Log hidden via settings. `L` is inert while hidden and its key hint disappears.",
			},
		},
	},
	play: async ({ args, canvasElement }) => {
		await expectNoPageScroll();
		const canvas = within(canvasElement);
		await expect(canvas.queryByRole("log", { name: "Log ván", hidden: true })).toBeNull();
		await expect(canvas.getByRole("group", { name: "Luồng của agent" })).toBeVisible();
		await expect(canvas.getByRole("log", { name: "Tin chat" })).toBeVisible();
		// The key hints no longer offer `L`.
		const me = canvas.getByRole("region", { name: "Bạn" });
		await expect(within(me).getByText("Esc", { selector: "kbd" })).toBeInTheDocument();
		await expect(within(me).queryByText("L", { selector: "kbd" })).toBeNull();
		await userEvent.click(canvas.getByRole("button", { name: "Cài đặt" }));
		await expect(args.onSettings).toHaveBeenCalledTimes(1);
	},
};

/**
 * Every optional block hidden: only the card detail is left under the action row, which keeps
 * `Cách chơi`, `Ván mới` and `Cài đặt` reachable. The calmest table the owner can get.
 */
export const PanelsAllHidden: Story = {
	args: { ...fromScenario(main1), chat: CHAT, onHelp: fn(), onSettings: fn(), panels: { bubble: false, agent: false, chat: false, log: false } },
	parameters: {
		docs: {
			description: {
				story: "Bubble, agent, chat and log hidden; card detail always stays.",
			},
		},
	},
	play: async ({ canvasElement }) => {
		await expectNoPageScroll();
		const canvas = within(canvasElement);
		await expect(canvas.queryByRole("log", { name: "Log ván", hidden: true })).toBeNull();
		await expect(canvas.queryByRole("group", { name: "Luồng của agent", hidden: true })).toBeNull();
		await expect(canvas.queryByRole("log", { name: "Tin chat", hidden: true })).toBeNull();
		const aside = canvas.getByRole("complementary", { name: "Bảng bên phải" });
		// The action row and the card detail are all that is left.
		await expect(aside.children).toHaveLength(2);
		await expect(aside.querySelector("[data-card-detail]")).not.toBeNull();
		for (const name of ["Cách chơi", "Ván mới", "Cài đặt"]) await expect(within(aside).getByRole("button", { name })).toBeVisible();
		// The side column still scrolls on its own.
		await expect(getComputedStyle(aside.parentElement as HTMLElement).overflowY).toBe("auto");
	},
};

/** The table's chrome in English: the turn line, whose turn it is, the key hint bars, the hand-limit and sacrifice prompts and the result banner; a live switch to vi rewrites them. */
const englishTable = () => document.querySelector<HTMLElement>('main[aria-label="Duel table"]');

export const English: Story = {
	args: { ...fromScenario(main1), cursor: { row: "hand", idx: 0 } },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(englishTable()).not.toBeNull());
		const canvas = within(canvasElement);
		await expect(canvasElement).toHaveTextContent("Turn 3");
		await expect(canvasElement).toHaveTextContent("Your turn");
		await expect(canvasElement).toHaveTextContent("enter Battle");
		await expect(canvasElement).toHaveTextContent("end turn");
		await expect(canvasElement.querySelector('[data-hint="view-key"]')).toHaveTextContent("view cards");
		await expect(canvas.getByRole("button", { name: /Enter Battle/ })).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvasElement).toHaveTextContent("Lượt của bạn"));
		await expect(canvasElement).toHaveTextContent("Lượt 3");
	},
};

export const EnglishClaudeTurn: Story = {
	args: fromScenario(SCENARIOS.claudeTurnAttack),
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(englishTable()).not.toBeNull());
		await expect(canvasElement).toHaveTextContent("Claude's turn");
		await expect(canvasElement).toHaveTextContent("Claude is thinking…");
	},
};

export const EnglishHandLimit: Story = {
	args: { ...fromScenario(SCENARIOS.myEndDiscard), cursor: { row: "hand", idx: 4 } },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(canvasElement.querySelector('[data-hint="discard"]')).not.toBeNull());
		await expect(canvasElement.querySelector('[data-hint="discard"]')).toHaveTextContent("Hand over the limit: pick 1 card in your hand to discard");
	},
};

/** The sacrifice prompt names the keyword by its served label (English here), not a literal. */
export const EnglishSacrifice: Story = {
	args: {
		...fromScenario(main1),
		keywords: localizeKeywords(KEYWORDS, "en"),
		cursor: { row: "myField", idx: 0 },
		sacrificing: { need: 1, candidates: [0], chosen: [], handIdx: 0, stance: "attack" },
	},
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(englishTable()).not.toBeNull());
		await expect(canvasElement).toHaveTextContent("Pick 1 monster to sacrifice");
	},
};

export const EnglishViewing: Story = {
	args: { ...fromScenario(main1), cursor: { row: "oppField", idx: 0 }, viewing: true },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(englishTable()).not.toBeNull());
		await expect(canvasElement).toHaveTextContent("Viewing cards");
	},
};

export const EnglishGameOver: Story = {
	args: fromScenario(SCENARIOS.gameOverWin),
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(canvasElement.querySelector('[data-result="win"]')).not.toBeNull());
		await expect(canvasElement.querySelector('[data-result="win"]')).toHaveTextContent("You won!");
		await expect(canvasElement).toHaveTextContent("Match over");
	},
};
