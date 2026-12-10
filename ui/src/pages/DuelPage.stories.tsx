import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, screen, userEvent, waitFor, within } from "storybook/test";
import type { Action, Card, ClientMsg, Connection, GameEvent, PlayerView, ServerMsg, Unit } from "@/types";
import { CATALOG, CATALOG_VI, card, COUNTERS, KEYWORDS, legalFor, orderStep, SCENARIOS, setupMatch, SLIME_TOKEN, slimeDecision, slots, withSlot } from "@/fixtures";
import { DEFAULT_SETTINGS, type createMatchSocket } from "@/utils";
import { updateSettings } from "@/hooks";
import { uiLangStory } from "@/fixtures/uiLang";
import { DuelPage } from "@/pages";

/**
 * A fake match socket: the story plays the server. `sent` records every command the page sends,
 * `emit` delivers a server message and `link` a connection event, exactly as the real socket would.
 */
function fakeTransport() {
	const sent: ClientMsg[] = [];
	let onMessage: ((message: ServerMsg) => void) | undefined;
	let onConnection: ((connection: Connection) => void) | undefined;
	const factory: typeof createMatchSocket = (_id, message, connection) => {
		onMessage = message;
		onConnection = connection;
		connection("connecting");
		return { send: (command) => void sent.push(command), close: () => undefined };
	};
	return {
		factory,
		sent,
		ready: () => onMessage !== undefined,
		emit: (message: ServerMsg) => onMessage?.(message),
		link: (connection: Connection) => onConnection?.(connection),
	};
}

let transport = fakeTransport();
const onLeave = fn();
const checkSession = fn(() => Promise.resolve(true as boolean | null));
const getCards = () => Promise.resolve(CATALOG);
const getKeywords = () => Promise.resolve(KEYWORDS);
const getCounters = () => Promise.resolve(COUNTERS);

const plays = () => transport.sent.flatMap((command) => (command.type === "play" ? [command.action_id] : []));
const chats = () => transport.sent.flatMap((command) => (command.type === "chat" ? [command.text] : []));

const main1 = SCENARIOS.myMain1;
const agentRunning = { state: "running" as const, exit_code: 0 };
const chatIdle = { on: true, busy: false, left: 3 };

function snapshot(view: PlayerView, legal = legalFor(view)): ServerMsg {
	return { type: "snapshot", view, legal, entries: main1.log, agent: main1.agentItems, agent_status: agentRunning, chat: [], chat_status: chatIdle };
}

const unit = (id: string, summonedTurn: number): Unit => ({ card: card(id), stance: "attack", summoned_turn: summonedTurn, attacked: false, stance_changed: false });
const ev = (seq: number, over: Partial<GameEvent>): GameEvent => ({ seq, turn: 3, player: 0, type: "turn_start", ...over });

/** One server step: the entries of a move, then the state after it. */
function step(entries: GameEvent[], view: PlayerView, legal = legalFor(view, true)) {
	transport.emit({ type: "entries", entries });
	transport.emit({ type: "state", view, legal });
}

// The match as the fake server plays it.
const afterSummon: PlayerView = {
	...main1.view,
	me: { ...main1.view.me, hand: [card("goblin_scout"), card("long_name_hero")], hand_count: 2, field: withSlot(main1.view.me.field, 2, unit("knight", 3)) },
};
// Your Wolf Pup hit the defending Shield Bearer and bounced off it.
const afterAttack: PlayerView = {
	...afterSummon,
	phase: "battle",
	me: { ...afterSummon.me, hp: 27, field: afterSummon.me.field.map((entry, index) => (index === 0 && entry ? { ...entry, attacked: true } : entry)) },
};
const claudeTurn: PlayerView = { ...afterSummon, turn: 4, current: 1, actor: 1 };
const claudeSummoned: PlayerView = {
	...claudeTurn,
	opponent: { ...claudeTurn.opponent, field: withSlot(claudeTurn.opponent.field, 1, unit("archer", 2)) },
};
const claudeAttacked: PlayerView = {
	...claudeSummoned,
	phase: "battle",
	// The Wolf Pup's slot is left empty; nothing shifts.
	me: { ...claudeSummoned.me, field: withSlot(claudeSummoned.me.field, 0, null), discard: [card("wolf_pup")] },
};

const table = () => document.querySelector<HTMLElement>('main[aria-label="Bàn đấu"]');

const meta = {
	title: "Pages/DuelPage",
	component: DuelPage,
	args: { matchId: "m1", onLeave },
	beforeEach: () => {
		transport = fakeTransport();
		onLeave.mockClear();
		checkSession.mockClear();
		// The settings store is shared by every story: each one starts, and leaves, at the defaults.
		updateSettings({ cardNameLang: "en", cardTextLang: "vi", panels: DEFAULT_SETTINGS.panels });
		return () => updateSettings({ cardNameLang: "en", cardTextLang: "vi", panels: DEFAULT_SETTINGS.panels });
	},
	render: (args) => <DuelPage {...args} deps={{ socket: transport.factory, getCards, getKeywords, getCounters, stepMs: 700, checkSession }} />,
} satisfies Meta<typeof DuelPage>;

export default meta;
type Story = StoryObj<typeof meta>;

async function connect(message: ServerMsg) {
	await waitFor(() => expect(transport.ready()).toBe(true));
	transport.link("open");
	transport.emit(message);
	await waitFor(() => expect(table()).not.toBeNull());
}

/**
 * A whole exchange driven by the keyboard against a fake server: summon (menu, then confirm),
 * a held Enter, `T` only while `end_turn` is legal, Claude's replayed turn with `Space`, the
 * the log, a click, and an end-phase discard.
 */
export const Interactive: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);

		// The detail panel follows the most recent input: the hovered card, until a table key
		// hands it back to the keyboard cursor; hovering again shows the hovered card again.
		const detailPanel = () => document.querySelector('aside[aria-label="Bảng bên phải"] [data-card-detail]')!;
		const foe = canvasElement.querySelector<HTMLElement>('[data-region="oppField"] [data-zone="0"]')!;
		await userEvent.hover(foe);
		await waitFor(() => expect(detailPanel()).toHaveTextContent("Shield Bearer"));
		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(detailPanel()).toHaveTextContent("Knight"));
		await expect(detailPanel()).not.toHaveTextContent("Shield Bearer");
		await userEvent.hover(canvasElement.querySelector<HTMLElement>('[data-who="opponent"]')!);
		await userEvent.hover(foe);
		await waitFor(() => expect(detailPanel()).toHaveTextContent("Shield Bearer"));
		await userEvent.unhover(foe);

		// Enter opens the menu of the card under the cursor (Knight, from the arrow above); a
		// second Enter opens its summon's stance pick (one empty slot, WEB-023); a third plays its
		// first row once.
		await userEvent.keyboard("{Enter}");
		await expect(await canvas.findByRole("listbox", { name: /Hành động: Knight/ })).toBeInTheDocument();
		await userEvent.keyboard("{Enter}{Enter}");
		await expect(plays()).toEqual(["summon:1:2:attack"]);
		await waitFor(() => expect(canvas.queryByRole("listbox")).toBeNull());

		// A held Enter: the first press plays, the repeats do nothing. The test driver never sets
		// `repeat`, so the repeats a held key fires are dispatched by hand.
		await userEvent.keyboard("{Enter}");
		await canvas.findByRole("listbox");
		await userEvent.keyboard("{Enter}{Enter}"); // the summon entry, then its stance pick (WEB-023)
		for (let i = 0; i < 3; i++) {
			document.body.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", repeat: true, bubbles: true, cancelable: true }));
		}
		await expect(plays()).toEqual(["summon:1:2:attack", "summon:1:2:attack"]);

		// The server answers the summon: the knight is on your field and the log has it.
		step([ev(5, { type: "summon", card: card("knight"), detail: "attack", slot: 2 })], afterSummon);
		await waitFor(() => expect(canvasElement.querySelector('[data-region="myField"] [data-zone="2"]')).toHaveTextContent("Knight"));
		await expect(canvas.getByRole("log", { name: "Log ván" })).toHaveTextContent("Bạn summon Knight vào ô 3");

		// Your attack comes back from the server: your arrow points from the attacker to its
		// target. The keyboard never waits for the effects: T ends the turn while `end_turn` is
		// legal, at once, with the arrow still on the table...
		step(
			[
				ev(6, { type: "to_battle" }),
				ev(7, { type: "attack", card: card("wolf_pup"), target: card("shield_bearer") }),
				ev(8, { type: "damage", amount: 3 }),
			],
			afterAttack,
		);
		const myArrow = () => document.querySelector('[data-effects-layer] [data-testid="replay-arrow"]');
		await waitFor(() => expect(myArrow()).not.toBeNull());
		await userEvent.keyboard("t");
		await expect(plays().at(-1)).toBe("end_turn");
		await expect(myArrow()).not.toBeNull();
		step(
			[ev(9, { type: "end_turn" }), ev(10, { turn: 4, player: 1, type: "turn_start" }), ev(11, { turn: 4, player: 1, type: "draw" })],
			claudeTurn,
			[],
		);
		// ...and does nothing once it is not (the server's legal is empty on Claude's turn).
		await waitFor(() => expect(canvasElement.querySelector('[data-who="me"] button[data-key="T"]')).toBeDisabled());
		const count = transport.sent.length;
		await userEvent.keyboard("t");
		await expect(transport.sent).toHaveLength(count);

		// Claude plays two moves; they are replayed one per 700 ms, with their reason.
		step([ev(12, { turn: 4, player: 1, type: "summon", card: card("archer"), slot: 1, reason: "Đặt cung thủ phía sau." })], claudeSummoned, []);
		step(
			[
				ev(13, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("wolf_pup"), reason: "Hạ sói con." }),
				ev(14, { turn: 4, player: 0, type: "destroy", card: card("wolf_pup") }),
			],
			claudeAttacked,
			[],
		);
		await waitFor(() => expect(canvasElement).toHaveTextContent("Đặt cung thủ phía sau."), { timeout: 4000 });
		await expect(canvas.getByRole("log", { name: "Log ván" })).not.toHaveTextContent("tấn công Wolf Pup");
		await expect(canvasElement.querySelector('[data-owner="me"]')).toHaveTextContent("Wolf Pup");
		await expect(canvasElement).toHaveTextContent("Đang phát lại nước của Claude");

		// Space skips the rest: the attack lands at once and its arrow shows.
		await userEvent.keyboard(" ");
		await waitFor(() => expect(canvasElement).toHaveTextContent("Hạ sói con."));
		await expect(canvasElement.querySelector('[data-owner="me"]')).not.toHaveTextContent("Wolf Pup");
		await expect(canvasElement).not.toHaveTextContent("Đang phát lại nước của Claude");
		await waitFor(() => expect(document.querySelector('[data-testid="replay-arrow"]')).not.toBeNull());

		// L puts the keyboard in the log; Esc gives it back to the table.
		await userEvent.keyboard("l");
		await waitFor(() => expect(document.activeElement).toBe(canvas.getByRole("log", { name: "Log ván" })));
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(document.activeElement).not.toBe(canvas.getByRole("log", { name: "Log ván" })));

		// Back to you, end phase with six cards: the cursor lands in the hand and a discard
		// still goes through a one-row menu.
		step([ev(15, { turn: 4, player: 1, type: "end_turn" })], SCENARIOS.myEndDiscard.view, SCENARIOS.myEndDiscard.legal);
		await waitFor(() => expect(canvasElement.querySelector('[data-hint="discard"]')).not.toBeNull());
		// Walk to the left end first: the cursor kept its old hand slot, wherever that was.
		await userEvent.keyboard("{ArrowLeft}{ArrowLeft}{ArrowLeft}{ArrowLeft}{ArrowLeft}{ArrowLeft}{ArrowRight}{ArrowRight}{Enter}");
		await canvas.findByRole("listbox");
		await userEvent.keyboard("{Enter}");
		await expect(plays().at(-1)).toBe("discard:2");

		// A click is "move there + Enter": it opens the card's menu; Esc closes it.
		await userEvent.click(canvasElement.querySelector<HTMLElement>('[data-region="hand"] [data-hand-idx="4"]')!);
		await expect(await canvas.findByRole("listbox", { name: /Hành động/ })).toBeInTheDocument();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(canvas.queryByRole("listbox")).toBeNull());
	},
};

/**
 * `S` (or `Cài đặt` in the side panel's action row) opens the settings. While the dialog is open the
 * duel keys are off, so `T` ends no turn; Esc closes it and the table has the keyboard again. A
 * panel hidden from the dialog leaves the table at once.
 */
export const SettingsShortcut: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		await userEvent.keyboard("s");
		const dialog = await screen.findByRole("dialog", { name: "Cài đặt" });
		await waitFor(() => expect(dialog).toBeVisible());
		await userEvent.keyboard("t");
		await expect(plays()).toEqual([]);
		await userEvent.click(within(dialog).getByRole("checkbox", { name: /^Agent/ }));
		await waitFor(() => expect(canvas.queryByRole("group", { name: "Luồng của agent" })).toBeNull());
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(screen.queryByRole("dialog", { name: "Cài đặt" })).toBeNull());
		await waitFor(() => expect(document.activeElement).toBe(canvasElement.querySelector("[data-duel-root]")));

		// The button in the action row opens it too, and closing still hands the keyboard to the table.
		await userEvent.click(canvas.getByRole("button", { name: "Cài đặt" }));
		await screen.findByRole("dialog", { name: "Cài đặt" });
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(document.activeElement).toBe(canvasElement.querySelector("[data-duel-root]")));
		await userEvent.keyboard("t");
		await expect(plays().at(-1)).toBe("end_turn");
	},
};

/**
 * RUL-023: `Q` (or `Đầu hàng` in the action row) opens the concede confirm. Focus starts on Huỷ, so a
 * stray Enter cancels; Esc cancels too; the confirm button sends `concede`. Without `can_concede`
 * there is no button and `Q` does nothing.
 */
export const ConcedeConfirm: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot({ ...main1.view, can_concede: true }));
		const canvas = within(canvasElement);
		await userEvent.keyboard("q");
		let dialog = await screen.findByRole("alertdialog", { name: "Đầu hàng?" });
		await waitFor(() => expect(dialog).toBeVisible());
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(screen.queryByRole("alertdialog", { name: "Đầu hàng?" })).toBeNull());
		await expect(plays()).toEqual([]);
		await userEvent.click(canvas.getByRole("button", { name: "Đầu hàng" }));
		dialog = await screen.findByRole("alertdialog", { name: "Đầu hàng?" });
		await userEvent.click(within(dialog).getByRole("button", { name: "Đầu hàng" }));
		await waitFor(() => expect(plays()).toEqual(["concede"]));
	},
};

export const ConcedeUnavailable: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		await expect(canvas.queryByRole("button", { name: "Đầu hàng" })).toBeNull();
		await userEvent.keyboard("q");
		await expect(screen.queryByRole("alertdialog")).toBeNull();
		await userEvent.keyboard("t");
		await expect(plays().at(-1)).toBe("end_turn");
	},
};

/**
 * With the log and the chat hidden, `L` and `C` do nothing: neither takes the keyboard, so `T`
 * right after still ends the turn (log mode would have turned the duel keys off; the chat input
 * would have typed the "t").
 */
export const HiddenPanelKeysInert: Story = {
	play: async ({ canvasElement }) => {
		updateSettings({ panels: { ...DEFAULT_SETTINGS.panels, log: false, chat: false } });
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		await expect(canvas.queryByRole("log", { name: "Log ván" })).toBeNull();
		await expect(canvas.queryByRole("textbox", { name: "Tin nhắn chat" })).toBeNull();
		await userEvent.keyboard("l");
		await userEvent.keyboard("c");
		await expect(document.activeElement).not.toBeInstanceOf(HTMLInputElement);
		await userEvent.keyboard("t");
		await expect(plays().at(-1)).toBe("end_turn");
	},
};

/**
 * `H` (or `Cách chơi` in the side panel's action row) opens the rules guide. While it is open the duel keys
 * are off, so `T` ends no turn; Esc closes it and the table has the keyboard again.
 */
export const HowToPlay: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		await userEvent.keyboard("h");
		const dialog = await screen.findByRole("dialog", { name: "Cách chơi" });
		await userEvent.keyboard("t");
		await expect(plays()).toEqual([]);
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(screen.queryByRole("dialog", { name: "Cách chơi" })).toBeNull());
		await waitFor(() => expect(document.activeElement).toBe(canvasElement.querySelector("[data-duel-root]")));
		await expect(dialog).not.toBeInTheDocument();

		await userEvent.click(canvas.getByRole("button", { name: "Cách chơi" }));
		await screen.findByRole("dialog", { name: "Cách chơi" });
	},
};

const handItems = () => Array.from(document.querySelectorAll<HTMLElement>('[aria-label="Tay bài"] [role="listitem"]'));

/**
 * The card-name language switched to Vietnamese in the middle of a match: the hand, the field and the detail panel
 * read each card's `name_vi` at once, with no new message from the server; switching back restores the English names.
 */
export const LanguageSwitchMidMatch: Story = {
	render: (args) => <DuelPage {...args} deps={{ socket: transport.factory, getCards: () => Promise.resolve(CATALOG_VI), getKeywords, getCounters, stepMs: 700, checkSession }} />,
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		await waitFor(() => expect(handItems()[0]).toHaveTextContent("Goblin Scout"));
		const myField = () => canvasElement.querySelector<HTMLElement>('[data-region="myField"] [data-zone="0"]')!;
		await expect(myField()).toHaveTextContent("Wolf Pup");

		updateSettings({ cardNameLang: "vi" });
		await waitFor(() => expect(handItems()[0]).toHaveTextContent("Goblin Trinh Sát"));
		await expect(handItems()[1]).toHaveTextContent("Hiệp Sĩ");
		await expect(handItems()[0]).not.toHaveTextContent("Goblin Scout");
		await waitFor(() => expect(myField()).toHaveTextContent("Sói Con"));
		// A card with no `name_vi` keeps its English name.
		await expect(canvasElement.querySelector<HTMLElement>('[data-region="myField"] [data-zone="1"]')!).toHaveTextContent("Stone Golem");
		await expect(plays()).toEqual([]);

		updateSettings({ cardNameLang: "en" });
		await waitFor(() => expect(handItems()[0]).toHaveTextContent("Goblin Scout"));
	},
};

/**
 * A language switch after a step has applied re-renders the board in the new names but never plays that step's
 * effects again (one effects array per applied step).
 */
export const LanguageSwitchNeverReplaysEffects: Story = {
	render: (args) => <DuelPage {...args} deps={{ socket: transport.factory, getCards: () => Promise.resolve(CATALOG_VI), getKeywords, getCounters, stepMs: 700, checkSession }} />,
	play: async ({ canvasElement }) => {
		await connect(snapshot(claudeSummoned, []));
		const effectNodes = () => document.querySelectorAll("[data-effects-layer] [data-effect]");
		step(
			[
				ev(22, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("wolf_pup") }),
				ev(23, { turn: 4, player: 0, type: "destroy", card: card("wolf_pup") }),
			],
			claudeAttacked,
			[],
		);
		await userEvent.keyboard(" ");
		await waitFor(() => expect(effectNodes().length).toBeGreaterThan(0));
		await waitFor(() => expect(effectNodes()).toHaveLength(0), { timeout: 2000 });

		let replayed = 0;
		const observer = new MutationObserver(() => {
			replayed += effectNodes().length;
		});
		observer.observe(document.body, { childList: true, subtree: true });
		try {
			updateSettings({ cardNameLang: "vi" });
			await waitFor(() => expect(canvasElement.querySelector('[data-region="oppField"] [data-zone="1"]')).toHaveTextContent("Cung Thủ"));
			// Long enough for a replayed flight to have mounted.
			await new Promise((resolve) => setTimeout(resolve, 400));
			await expect(replayed).toBe(0);
			await expect(effectNodes()).toHaveLength(0);
		} finally {
			observer.disconnect();
		}
	},
};

const gap = SCENARIOS.fieldGap;

/**
 * Summon with two empty slots (`RUL-003`): Enter on a hand card, Enter on "Tấn công", and the
 * cursor jumps to the first empty slot; `→` skips the Wolf Pup to the other empty slot, Enter
 * summons there. Esc in the slot step goes back to the stance menu, focused on that stance.
 */
export const SummonPicksSlot: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(gap.view, gap.legal));
		const canvas = within(canvasElement);
		const cursorZone = () => canvasElement.querySelector('[data-region="myField"] [aria-current="true"]')?.getAttribute("data-zone");

		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		// WEB-023: one summon entry; the slot comes first, the stance last.
		await expect(within(menu).getAllByRole("option").filter((option) => option.textContent?.includes("Summon"))).toHaveLength(1);
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(cursorZone()).toBe("0"));
		await expect(canvas.queryByRole("listbox")).toBeNull();
		await expect(plays()).toEqual([]);
		// The cursor is on an empty slot; the detail panel shows the card being summoned.
		const note = canvas.getByText("Chọn ô để summon");
		await expect(within(note.parentElement as HTMLElement).getByText("Goblin Scout")).toBeInTheDocument();
		await expect([...canvasElement.querySelectorAll('[data-region="myField"] [data-pickable]')].map((zone) => zone.getAttribute("data-zone"))).toEqual(["0", "2"]);

		// Esc steps back to the card's menu; Enter opens the slot step again.
		await userEvent.keyboard("{Escape}");
		await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(cursorZone()).toBe("0"));

		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(cursorZone()).toBe("2"));
		await userEvent.keyboard("{Enter}");
		// The stance pick: Tấn công / Phòng thủ.
		const pick = await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		await expect(within(pick).getAllByRole("option").map((option) => option.textContent?.replace("▸", ""))).toEqual(["Tấn công", "Phòng thủ"]);
		await expect(plays()).toEqual([]);
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["summon:0:2:attack"]);
		await waitFor(() => expect(canvasElement.querySelector('[data-region="myField"] [data-pickable]')).toBeNull());
	},
};

/** One empty slot: the summon entry goes straight to the stance pick, with no slot step (WEB-023). */
export const SummonSingleSlot: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		await expect(main1.view.me.field.filter((entry) => entry === null)).toHaveLength(1);
		await userEvent.keyboard("{Enter}");
		await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		await userEvent.keyboard("{Enter}");
		await expect(canvasElement.querySelector("[data-pickable]")).toBeNull();
		await userEvent.keyboard("{ArrowDown}{Enter}");
		await expect(plays()).toEqual(["summon:0:2:defense"]);
		await waitFor(() => expect(canvas.queryByRole("listbox")).toBeNull());
		await expect(canvasElement.querySelector("[data-pickable]")).toBeNull();
	},
};

// A full field and a summon that costs two of its three monsters (`RUL-005`): sacrificing {0,1}
// or {0,2} may land in either freed slot, {1,2} only in slot 1.
const costly: PlayerView = { ...main1.view, me: { ...main1.view.me, field: [unit("wolf_pup", 1), unit("knight", 1), unit("archer", 1)] } };
const costlySummon = (slot: number, sacrifice: number[]): Action => ({
	id: `summon:0:${slot}:attack:${sacrifice.join(",")}`,
	type: "summon",
	hand_idx: 0,
	field_idx: slot,
	attacker_idx: -1,
	target_idx: -1,
	grave_idx: -1,
	direct: false,
	stance: "attack",
	sacrifice,
});
const costlyLegal = [costlySummon(0, [0, 1]), costlySummon(1, [0, 1]), costlySummon(0, [0, 2]), costlySummon(2, [0, 2]), costlySummon(1, [1, 2])];
const chosenZones = (canvasElement: HTMLElement) =>
	[...canvasElement.querySelectorAll('[data-region="myField"] [data-sacrifice="chosen"]')].map((zone) => zone.getAttribute("data-zone"));

/**
 * A summon that costs monsters: stance menu (the entry names the cost), the sacrifice step
 * (`←`/`→` walk the monsters, Enter toggles), then the slot step; exactly one summon is sent, and a
 * held Enter (repeats) neither toggles nor sends again.
 */
export const SacrificeSummon: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(costly, costlyLegal));
		const canvas = within(canvasElement);
		const cursorZone = () => canvasElement.querySelector('[data-region="myField"] [aria-current="true"]')?.getAttribute("data-zone");

		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		await expect(within(menu).getByText(/Hiến tế 2/)).toBeInTheDocument();
		await userEvent.keyboard("{Enter}");
		await canvas.findByText(/Chọn 2 quái để hiến tế/);
		await waitFor(() => expect(cursorZone()).toBe("0"));
		await expect(plays()).toEqual([]);

		// The first toggle, then a held Enter: its repeats do not untoggle it.
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(chosenZones(canvasElement)).toEqual(["0"]));
		repeatKey(document.body, "Enter");
		repeatKey(document.body, "Enter");
		await expect(chosenZones(canvasElement)).toEqual(["0"]);

		await userEvent.keyboard("{ArrowRight}{ArrowRight}{Enter}");
		await waitFor(() => expect(canvas.getByText(/Chọn ô trống/)).toBeInTheDocument());
		await expect(chosenZones(canvasElement)).toEqual(["0", "2"]);
		await expect([...canvasElement.querySelectorAll('[data-region="myField"] [data-pickable]')]).toHaveLength(0);
		await expect(plays()).toEqual([]);

		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(cursorZone()).toBe("2"));
		await userEvent.keyboard("{Enter}");
		repeatKey(document.body, "Enter");
		repeatKey(document.body, "Enter");
		await expect(plays()).toEqual(["summon:0:2:attack:0,2"]);
	},
};

/**
 * A unit that counts as 2 sacrifices (`RUL-014`, a Dragon Egg under Dragon Sanctuary): slot 1 pays
 * Hiến tế 2 alone, so the hint names the cost instead of a count, and one Enter on it sends.
 */
export const SacrificeWeighted: Story = {
	play: async ({ canvasElement }) => {
		const hand = costly.me.hand?.map((card, i) => (i === 0 ? { ...card, cost: { sacrifice: 2 } } : card));
		await connect(snapshot({ ...costly, me: { ...costly.me, hand } }, [costlySummon(1, [1]), costlySummon(0, [0, 2]), costlySummon(2, [0, 2])]));
		const canvas = within(canvasElement);

		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		await expect(within(menu).getAllByText(/Hiến tế 2/).length).toBeGreaterThan(0);
		await userEvent.keyboard("{Enter}");
		await canvas.findByText(/Chọn quái để hiến tế \(cần 2 vật hiến tế\)/);
		await userEvent.keyboard("{ArrowRight}{Enter}");
		await waitFor(() => expect(plays()).toEqual(["summon:0:1:attack:1"]));
	},
};

/**
 * A named Hiến tế (`RUL-016`, Knight Commander): the hint spells out each requirement; the engine
 * lists only the pair that fills both, so toggling it sends the summon.
 */
export const SacrificeNamed: Story = {
	play: async ({ canvasElement }) => {
		const named = { sacrifice: 2, sacrifice_all: [{ name: "Elite Swordsman" }, { name: "Dark Knight" }] };
		const hand = costly.me.hand?.map((card, i) => (i === 0 ? { ...card, cost: named, no_special_summon: true } : card));
		await connect(snapshot({ ...costly, me: { ...costly.me, hand } }, [costlySummon(0, [0, 2]), costlySummon(2, [0, 2])]));
		const canvas = within(canvasElement);

		await userEvent.keyboard("{Enter}{Enter}");
		await canvas.findByText(/Chọn quái để hiến tế \(1 "Elite Swordsman" \+ 1 "Dark Knight"\)/);
		await userEvent.keyboard("{Enter}{ArrowRight}{Enter}");
		await canvas.findByText(/Chọn ô trống/);
		await expect(plays()).toEqual([]);
	},
};

/** Esc in the sacrifice step sends nothing and shows the stance menu again. */
export const SacrificeEscape: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(costly, costlyLegal));
		const canvas = within(canvasElement);

		await userEvent.keyboard("{Enter}{Enter}");
		await canvas.findByText(/Chọn 2 quái để hiến tế/);
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(chosenZones(canvasElement)).toEqual(["0"]));
		await userEvent.keyboard("{Escape}");
		await canvas.findByRole("listbox", { name: /Hành động: Goblin Scout/ });
		await expect(plays()).toEqual([]);
		await expect(canvas.queryByText(/Chọn 2 quái để hiến tế/)).toBeNull();
		await expect(chosenZones(canvasElement)).toEqual([]);
	},
};

/**
 * `V` puts the cursor in view mode: on your turn, with `legal` full, the arrows still reach
 * Claude's field and the detail panel names the card there. `Enter` plays nothing; `Esc` goes back
 * to the play position and `Enter` opens the menu as before.
 */
export const ViewModeInspectsOpponent: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		const detailPanel = () => document.querySelector('aside[aria-label="Bảng bên phải"] [data-card-detail]')!;
		await expect(canvasElement).not.toHaveTextContent("Đang xem bài");

		await userEvent.keyboard("v");
		await waitFor(() => expect(canvasElement).toHaveTextContent("Đang xem bài"));
		await userEvent.keyboard("{ArrowUp}{ArrowUp}");
		await waitFor(() => expect(detailPanel()).toHaveTextContent("Shield Bearer"));

		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual([]);
		await expect(canvas.queryByRole("listbox")).toBeNull();
		await expect(canvasElement).toHaveTextContent("Đang xem bài");

		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(canvasElement).not.toHaveTextContent("Đang xem bài"));
		await userEvent.keyboard("{Enter}");
		await expect(await canvas.findByRole("listbox", { name: /Hành động/ })).toBeInTheDocument();
	},
};

/**
 * Clicking the Cơ bản/Nâng cao switch with the mouse leaves focus on the table: the next Enter
 * plays the highlighted action instead of toggling the view again.
 */
export const AgentSwitchClickKeepsTableKeys: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		const agentSwitch = canvas.getByRole("switch", { name: "Chế độ nâng cao" });
		await expect(agentSwitch).toHaveAttribute("aria-checked", "false");
		await userEvent.click(agentSwitch);
		await expect(agentSwitch).toHaveAttribute("aria-checked", "true");
		await expect(agentSwitch).not.toHaveFocus();

		await userEvent.keyboard("{ArrowRight}{Enter}");
		await expect(await canvas.findByRole("listbox", { name: /Hành động: Knight/ })).toBeInTheDocument();
		await userEvent.keyboard("{Enter}{Enter}"); // the summon entry, then its stance pick (WEB-023)
		await expect(plays()).toEqual(["summon:1:2:attack"]);
		await expect(agentSwitch).toHaveAttribute("aria-checked", "true");
	},
};

/**
 * A card's face follows its own printing; nothing on the page picks a skin any more. No button
 * is named after one, and `K` (the old toggle) leaves the whole table exactly as it was.
 */
export const NoSkinToggle: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const named = /skin|Giấy cổ|Ảnh tràn viền/i;
		await expect(within(document.body).queryAllByRole("button", { name: named })).toHaveLength(0);
		const before = table()!.innerHTML;
		const printings = () => [...canvasElement.querySelectorAll("[data-printing]")].map((face) => face.getAttribute("data-printing"));
		const faces = printings();
		await expect(faces.length).toBeGreaterThan(0);
		await userEvent.keyboard("k");
		await userEvent.keyboard("K");
		// Give a (wrongly) wired handler a moment to re-render before comparing.
		await new Promise((resolve) => setTimeout(resolve, 100));
		await expect(table()!.innerHTML).toBe(before);
		await expect(printings()).toEqual(faces);
		// Positive control: the table does receive keys here, so the check above is not vacuous.
		await userEvent.keyboard("v");
		await waitFor(() => expect(table()!.innerHTML).not.toBe(before));
		await userEvent.keyboard("{Escape}");
	},
};

const chatInput = () => within(document.body).getByRole("textbox", { name: "Tin nhắn chat" });

/**
 * While the player types in the chat, the table keys do nothing: `C` moves focus into the chat
 * without typing a "c", and letters, Space and arrows go to the text. Esc hands the keyboard back
 * to the table, where Enter opens a card's menu as before.
 */
export const ChatTypingKeepsTableKeysOff: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		// Typing is not a table key, so it never takes the detail panel off the hovered card.
		const detailPanel = () => document.querySelector('aside[aria-label="Bảng bên phải"] [data-card-detail]')!;
		const foe = canvasElement.querySelector<HTMLElement>('[data-region="oppField"] [data-zone="0"]')!;
		await userEvent.hover(foe);
		await waitFor(() => expect(detailPanel()).toHaveTextContent("Shield Bearer"));

		await userEvent.keyboard("c");
		await waitFor(() => expect(chatInput()).toHaveFocus());
		await expect(chatInput()).toHaveValue("");

		await userEvent.keyboard("b e t v k l{ArrowRight}{ArrowDown}");
		await expect(chatInput()).toHaveValue("b e t v k l");
		await expect(plays()).toEqual([]);
		await expect(transport.sent).toEqual([]);
		await expect(canvas.queryByRole("listbox")).toBeNull();
		await expect(canvas.getByRole("log", { name: "Log ván" })).not.toHaveFocus();
		await expect(canvasElement).not.toHaveTextContent("Đang xem bài");
		await expect(detailPanel()).toHaveTextContent("Shield Bearer");
		await userEvent.unhover(foe);

		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(chatInput()).not.toHaveFocus());
		await expect(document.activeElement).toBe(canvasElement.querySelector("[data-duel-root]"));
		await userEvent.keyboard("{ArrowRight}{Enter}");
		await expect(await canvas.findByRole("listbox", { name: /Hành động: Knight/ })).toBeInTheDocument();
		await expect(chats()).toEqual([]);
	},
};

/**
 * Enter in the chat sends `{type:"chat"}` once. While the chat Claude replies the input is locked
 * and says so; focus stays in it until Esc, then `C` cannot reach it, so the table keeps the
 * keyboard. The reply unlocks it.
 */
export const ChatSend: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const canvas = within(canvasElement);
		await userEvent.keyboard("c");
		await waitFor(() => expect(chatInput()).toHaveFocus());
		await userEvent.keyboard("gg wp{Enter}");
		await expect(transport.sent).toEqual([{ type: "chat", text: "gg wp" }]);
		await expect(chatInput()).toHaveValue("");

		transport.emit({ type: "chat", line: { from: "me", text: "gg wp", turn: 3, seq: 1 } });
		transport.emit({ type: "chat_status", on: true, busy: true, left: 2 });
		await waitFor(() => expect(chatInput()).toHaveAttribute("aria-disabled", "true"));
		await expect(canvas.getByText("Claude đang gõ…")).toBeInTheDocument();
		// The lock keeps focus in the input; Esc hands the keyboard back, and `C` cannot return it.
		await expect(chatInput()).toHaveFocus();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(chatInput()).not.toHaveFocus());
		await userEvent.keyboard("c");
		await expect(chatInput()).not.toHaveFocus();
		await userEvent.keyboard("{ArrowRight}{Enter}");
		await expect(await canvas.findByRole("listbox", { name: /Hành động: Knight/ })).toBeInTheDocument();
		await userEvent.keyboard("{Escape}");

		transport.emit({ type: "chat", line: { from: "claude", text: "Ván này còn dài!", turn: 3, seq: 2 } });
		transport.emit({ type: "chat_status", on: true, busy: false, left: 2 });
		await waitFor(() => expect(chatInput()).not.toHaveAttribute("aria-disabled"));
		await expect(canvas.getByRole("log", { name: "Tin chat" })).toHaveTextContent("Claude: Ván này còn dài!");
		await expect(chats()).toEqual(["gg wp"]);
	},
};

/**
 * The chat locks while the player is typing in it (Claude starts a comment on a game event).
 * Focus stays in the input, so the next letters and Enter are ignored typing, never table keys:
 * nothing is played and nothing is sent.
 */
export const ChatLockWhileTypingPlaysNothing: Story = {
	play: async () => {
		await connect(snapshot(main1.view));
		await userEvent.keyboard("c");
		await waitFor(() => expect(chatInput()).toHaveFocus());
		await userEvent.keyboard("hay");
		await expect(chatInput()).toHaveValue("hay");

		transport.emit({ type: "chat_status", on: true, busy: true, left: 3 });
		await waitFor(() => expect(chatInput()).toHaveAttribute("aria-disabled", "true"));
		await userEvent.keyboard("tb{Enter}");
		await expect(plays()).toEqual([]);
		await expect(transport.sent).toEqual([]);
		await expect(chatInput()).toHaveFocus();
		await expect(chatInput()).toHaveValue("hay");
	},
};

/** An auto-repeat keydown, as a held key sends it (user-event never sets `repeat`). */
const repeatKey = (target: HTMLElement, key: string) =>
	target.dispatchEvent(new KeyboardEvent("keydown", { key, code: `Key${key.toUpperCase()}`, repeat: true, bubbles: true, cancelable: true }));

/**
 * Holding `C` focuses the chat once; its repeats are cancelled, so they do not type "ccc". Once
 * the player presses a key in the input, a held key repeats as usual.
 */
export const ChatHeldKeyTypesNothing: Story = {
	play: async () => {
		await connect(snapshot(main1.view));
		await userEvent.keyboard("c");
		await waitFor(() => expect(chatInput()).toHaveFocus());
		// dispatchEvent returns false when the default (typing the letter) was prevented.
		await expect(repeatKey(chatInput(), "c")).toBe(false);
		await expect(repeatKey(chatInput(), "c")).toBe(false);
		await expect(chatInput()).toHaveValue("");
		await userEvent.keyboard("o");
		await expect(repeatKey(chatInput(), "o")).toBe(true);
		await expect(chatInput()).toHaveValue("o");
		await expect(plays()).toEqual([]);
	},
};

// A field monster with a "Mỗi lượt" effect (`EFX-005`): its only legal action is the activation.
const activateView: PlayerView = { ...main1.view, me: { ...main1.view.me, field: withSlot(main1.view.me.field, 1, unit("wolf_pup", 1)) } };
const activateFieldOne: Action = {
	id: "activate:field:1",
	type: "activate",
	hand_idx: -1,
	field_idx: 1,
	attacker_idx: -1,
	target_idx: -1,
	grave_idx: -1,
	direct: false,
	stance: "",
};

/**
 * A field unit with a legal `activate:field:<slot>` is a cursor stop even with no other action; its
 * menu reads "Kích hoạt", Enter sends it once, and a held Enter sends nothing extra.
 */
export const ActivateFromField: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(activateView, [activateFieldOne]));
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Hành động: Wolf Pup/ });
		await expect(within(menu).getByText("Kích hoạt")).toBeInTheDocument();
		await userEvent.keyboard("{Enter}");
		repeatKey(document.body, "Enter");
		repeatKey(document.body, "Enter");
		await expect(plays()).toEqual(["activate:field:1"]);
	},
};

// An environment with a "Mỗi lượt" effect (`EFX-044`): its only legal action is the activation.
const envCard = { ...card("ancient_forest"), effects: [{ trigger: "per_turn", text: "chọn một trong ba." }] };
const envView: PlayerView = { ...main1.view, me: { ...main1.view.me, env: envCard } };
const activateEnv: Action = { ...activateFieldOne, id: "activate:env", field_idx: -1 };

/** Your environment with a legal `activate:env` is a cursor stop; its menu reads "Kích hoạt" and Enter sends it once. */
export const EnvironmentActivate: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(envView, [activateEnv]));
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Hành động: Ancient Forest/ });
		await expect(within(menu).getByText("Kích hoạt")).toBeInTheDocument();
		await userEvent.keyboard("{Enter}");
		repeatKey(document.body, "Enter");
		await expect(plays()).toEqual(["activate:env"]);
	},
};

const crossbow = { id: "magic_crossbow", name: "Nỏ Thần", atk: 0, def: 0, type: "spell", spell: "continuous", text: "Lẫy.", continuous: { upkeep_hp: 0 } } as unknown as Card;
const crossbowView: PlayerView = {
	...main1.view,
	me: { ...main1.view.me, spells: [{ card: crossbow, equip_to: -1, counters: [{ kind: "bolt", label: "Bolt", count: 3 }] }, null, null] },
};
const activateZoneZero: Action = { ...activateFieldOne, id: "activate:zone:0", field_idx: -1 };

/** A continuous spell with a legal `activate:zone:0` shows its Lẫy pill and is a cursor stop; its menu reads "Kích hoạt" and Enter sends it once. */
export const CrossbowFires: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(crossbowView, [activateZoneZero]));
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelector("[data-zone-counters]")).toHaveTextContent("Lẫy 3");
		// The cursor rests on the zone, so the detail panel lists its counters too (a second pill row).
		await waitFor(() => expect(canvasElement.querySelectorAll("[data-counters]").length).toBeGreaterThanOrEqual(2));
		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Hành động: Nỏ Thần/ });
		await expect(within(menu).getByText("Kích hoạt")).toBeInTheDocument();
		await userEvent.keyboard("{Enter}");
		repeatKey(document.body, "Enter");
		await expect(plays()).toEqual(["activate:zone:0"]);
	},
};

/** Once used this turn the environment is dimmed and offers nothing. */
export const EnvironmentActivated: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot({ ...envView, me: { ...envView.me, env_activated: true } }, main1.legal));
		const zone = await within(canvasElement).findByRole("group", { name: "Môi trường của bạn" });
		await expect(zone.querySelector("[data-activated]")).not.toBeNull();
	},
};

// A graveyard with a "Dưới mộ" card at index 1 (`EFX-005`); the opponent's holds one too.
const graveCard = { ...card("goblin_scout"), effects: [{ trigger: "from_graveyard", text: "rút 1 lá." }] };
const graveView: PlayerView = {
	...main1.view,
	me: { ...main1.view.me, discard: [card("wolf_pup"), graveCard] },
	opponent: { ...main1.view.opponent, discard: [card("knight")] },
};
const activateGraveOne: Action = { ...activateFieldOne, id: "activate:grave:1", field_idx: -1, grave_idx: 1 };

/** `G` opens your graveyard, Enter activates the lit card once (even held), Esc gives the keyboard back to the table. */
export const ActivateFromGraveyard: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(graveView, [activateGraveOne]));
		await userEvent.keyboard("g");
		const dialog = await within(document.body).findByRole("dialog", { name: /Mộ của bạn/ });
		await expect(within(dialog).getByRole("button", { name: "Kích hoạt" })).toBeInTheDocument();
		await waitFor(() => expect(dialog.querySelector("li[data-grave='1']")).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		repeatKey((document.activeElement as HTMLElement | null) ?? document.body, "Enter");
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["activate:grave:1"]);
		// The duel keys are off while it is open: T plays nothing.
		await userEvent.keyboard("t");
		await expect(plays()).toEqual(["activate:grave:1"]);
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(within(document.body).queryByRole("dialog", { name: /Mộ của bạn/ })).toBeNull());
		await waitFor(() => expect(canvasElement.querySelector("[data-duel-root]")).toHaveFocus());
		// The keyboard is back on the table: the cursor keys act again.
		await userEvent.keyboard("g");
		await within(document.body).findByRole("dialog", { name: /Mộ của bạn/ });
	},
};

/** A click on Claude's graveyard opens it read-only: no button, Enter plays nothing. */
export const GraveyardClickOpponent: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(graveView, [activateGraveOne]));
		await userEvent.click(within(canvasElement).getAllByRole("button", { name: "Mở mộ" })[0]!);
		const dialog = await within(document.body).findByRole("dialog", { name: /Mộ của Claude/ });
		await expect(within(dialog).queryByRole("button", { name: "Kích hoạt" })).toBeNull();
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual([]);
	},
};

/** A dropped socket shows the reconnect banner until the next snapshot. */
export const Reconnecting: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		transport.link("lost");
		transport.link("connecting");
		await expect(await within(canvasElement).findByText("Mất kết nối, đang nối lại…")).toBeInTheDocument();
		transport.link("open");
		transport.emit(snapshot(main1.view));
		await waitFor(() => expect(within(canvasElement).queryByText("Mất kết nối, đang nối lại…")).toBeNull());
	},
};

/**
 * WEB-013: a WebSocket refused with 401 (logged out in another tab, the session expired) only
 * looks like a dropped socket, so every drop asks the server whether the session still holds;
 * reconnecting never checks. The drop to the login screen itself is `checkSession`'s job
 * (`apis/auth.test.ts`).
 */
export const DropChecksSession: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		await expect(checkSession).not.toHaveBeenCalled();
		transport.link("lost");
		await waitFor(() => expect(checkSession).toHaveBeenCalledTimes(1));
		transport.link("connecting");
		transport.link("open");
		transport.emit(snapshot(main1.view));
		await waitFor(() => expect(within(canvasElement).queryByText("Mất kết nối, đang nối lại…")).toBeNull());
		await expect(checkSession).toHaveBeenCalledTimes(1);
	},
};

/** Three connects in a row that never open (unknown id, server restarted): give up and go back. */
export const Gone: Story = {
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(transport.ready()).toBe(true));
		for (let attempt = 0; attempt < 3; attempt++) {
			transport.link("lost");
			if (attempt < 2) transport.link("connecting");
		}
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Ván không còn trên server")).toBeInTheDocument();
		// The way back has focus, so Enter alone returns to the start screen.
		await waitFor(() => expect(canvas.getByRole("button", { name: "Về màn hình bắt đầu" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(onLeave).toHaveBeenCalledWith({ force: false });
	},
};

/**
 * The side panel's buttons are reachable without a mouse: Tab focuses one, and Enter presses it
 * natively instead of driving the table cursor; the table keys still work from there. Cancelling
 * the "Ván mới" dialog returns focus to the table, never to that button: otherwise every later
 * Enter would natively reopen the dialog and two Enters would drop the match.
 */
export const SidePanelKeyboard: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const body = within(document.body);
		const newGame = within(canvasElement).getByRole("button", { name: "Ván mới" });
		newGame.focus();
		await userEvent.keyboard("{Enter}");
		const dialog = await body.findByRole("alertdialog");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await expect(within(canvasElement).queryByRole("listbox", { name: /Hành động/ })).toBeNull();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(body.queryByRole("alertdialog")).toBeNull());
		await waitFor(() => expect(newGame).not.toHaveFocus());

		// Enter now belongs to the table again: it drives the cursor and never reopens the dialog.
		await userEvent.keyboard("{Enter}");
		await expect(body.queryByRole("alertdialog")).toBeNull();
		await userEvent.keyboard("{Enter}");
		await expect(body.queryByRole("alertdialog")).toBeNull();
		await expect(onLeave).not.toHaveBeenCalled();

		// Focus left on a panel button must not swallow the table's own shortcuts.
		await userEvent.keyboard("{Escape}");
		newGame.focus();
		await userEvent.keyboard("t");
		await expect(plays().at(-1)).toBe("end_turn");
	},
};

/**
 * "Ván mới" on an unfinished match asks first. Focus starts on Cancel, so a stray Enter keeps the
 * match; Esc cancels; Tab + Enter confirms; the table keys stay off meanwhile.
 */
export const NewGameConfirm: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		const body = within(document.body);
		await userEvent.click(within(canvasElement).getByRole("button", { name: "Ván mới" }));
		const dialog = await body.findByRole("alertdialog");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(body.queryByRole("alertdialog")).toBeNull());
		await expect(onLeave).not.toHaveBeenCalled();

		await userEvent.click(within(canvasElement).getByRole("button", { name: "Ván mới" }));
		const again = await body.findByRole("alertdialog");
		await waitFor(() => expect(within(again).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(body.queryByRole("alertdialog")).toBeNull());
		await expect(onLeave).not.toHaveBeenCalled();

		await userEvent.click(within(canvasElement).getByRole("button", { name: "Ván mới" }));
		const third = await body.findByRole("alertdialog");
		await waitFor(() => expect(within(third).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await userEvent.tab();
		await expect(within(third).getByRole("button", { name: "Bỏ ván" })).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await expect(onLeave).toHaveBeenCalledWith({ force: true });
		// Every Enter belonged to the dialog: the table neither opened a menu nor played.
		await expect(transport.sent).toEqual([]);
	},
};

/**
 * Only the last applied step animates: two of Claude's steps are queued (a draw, then an attack
 * that destroys your Wolf Pup) and Space skips them; the draw never plays, the destroy does.
 */
export const OnlyLastAppliedStepAnimates: Story = {
	play: async () => {
		await connect(snapshot(claudeSummoned, []));
		const seen = new Set<string>();
		const observer = new MutationObserver(() => {
			document.querySelectorAll("[data-effects-layer] [data-effect]").forEach((element) => seen.add(element.getAttribute("data-effect")!));
		});
		observer.observe(document.body, { childList: true, subtree: true });
		try {
			step([ev(20, { turn: 4, player: 1, type: "turn_start" }), ev(21, { turn: 4, player: 1, type: "draw" })], claudeSummoned, []);
			step(
				[
					ev(22, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("wolf_pup") }),
					ev(23, { turn: 4, player: 0, type: "destroy", card: card("wolf_pup") }),
				],
				claudeAttacked,
				[],
			);
			await userEvent.keyboard(" ");
			await waitFor(() => expect(seen.has("destroy")).toBe(true));
			// Let every effect of the step end before judging what played.
			await waitFor(() => expect(document.querySelectorAll("[data-effects-layer] [data-effect]")).toHaveLength(0), { timeout: 1000 });
			await expect([...seen].sort()).toEqual(["destroy", "hit"]);
		} finally {
			observer.disconnect();
		}
	},
};

/** Claude's heal arrives through the real replay: "+3" over its HP box and a log line (EFX-024). */
export const OpponentHealReplay: Story = {
	play: async ({ canvasElement }) => {
		const hurt: PlayerView = { ...claudeSummoned, opponent: { ...claudeSummoned.opponent, hp: 25 } };
		const healed: PlayerView = { ...hurt, opponent: { ...hurt.opponent, hp: 28 } };
		await connect(snapshot(hurt, []));
		step([ev(40, { turn: 4, player: 1, type: "heal", card: card("archer"), amount: 3 })], healed, []);
		await userEvent.keyboard(" ");
		await waitFor(() => expect(canvasElement.querySelector('[data-effect="heal-amount"][data-at="hp-opp"]')).toHaveTextContent("+3"));
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("hồi 3 HP"));
	},
};

/**
 * Claude's Battle Mage damages you through an effect (EFX-028): activate -> effect -> damage with
 * the source card. The HP box still takes the hit, and the log names the effect's owner.
 */
export const BattleMageDamage: Story = {
	play: async ({ canvasElement }) => {
		const hurt: PlayerView = { ...claudeSummoned, me: { ...claudeSummoned.me, hp: 28 } };
		await connect(snapshot(claudeSummoned, []));
		step(
			[
				ev(50, { turn: 4, player: 1, type: "activate", card: card("battle_mage"), slot: 0 }),
				ev(51, { turn: 4, player: 1, type: "effect", detail: "per_turn", card: card("battle_mage") }),
				ev(52, { turn: 4, player: 0, type: "damage", card: card("battle_mage"), amount: 2 }),
			],
			hurt,
			[],
		);
		await userEvent.keyboard(" ");
		await waitFor(() => expect(canvasElement.querySelector('[data-effect="hit"][data-at="hp-me"]')).not.toBeNull());
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Claude gây 2 sát thương (Battle Mage)"));
	},
};

/**
 * Claude casts Binding Roots on your Knight (EFX-038, EFX-046): cast -> effect (cast) -> lock. The log
 * names the lock and your Knight's slot shows the "Bị trói" pill.
 */
export const BindingRootsLock: Story = {
	play: async ({ canvasElement }) => {
		const roots: Card = { id: "binding_roots", name: "Binding Roots", atk: 0, def: 0, type: "spell", spell: "instant", faction: "forest", effects: [{ trigger: "cast", text: "Chọn 1 quái của đối thủ: nó không tấn công được trong lượt tới của đối thủ." }] };
		const knight = claudeSummoned.me.field[2]!;
		const locked: PlayerView = { ...claudeSummoned, me: { ...claudeSummoned.me, field: withSlot(claudeSummoned.me.field, 2, { ...knight, attack_locked: true }) } };
		await connect(snapshot(claudeSummoned, []));
		step(
			[
				ev(70, { turn: 4, player: 1, type: "cast", card: roots, detail: "instant" }),
				ev(71, { turn: 4, player: 1, type: "effect", detail: "cast", card: roots }),
				ev(72, { turn: 4, player: 0, type: "lock", card: knight.card, slot: 2, detail: "attack" }),
			],
			locked,
			[],
		);
		await userEvent.keyboard(" ");
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Knight bị trói: không tấn công được lượt tới"));
		const slot = canvasElement.querySelector<HTMLElement>('[data-region="myField"] [data-zone="2"]')!;
		await waitFor(() => expect(slot.querySelector("[data-attack-locked]")).not.toBeNull());
		await expect(slot).toHaveTextContent("Không tấn công được cho đến khi lượt của chủ nó kết thúc");
	},
};

/**
 * You cast Fifty Up, Fifty Down on your Knight (EFX-059): the mountain pick switches it to Defense with +3 DEF until
 * the end of the opponent's turn. The log names the DEF buff with its duration and the effect's stance change; the
 * slot shows the DEF pill, the Defense stance and the detail note "+3 DEF (đến hết lượt đối thủ)".
 */
export const FiftyMountainsFiftySea: Story = {
	play: async ({ canvasElement }) => {
		const spell: Card = { id: "fifty_mountains_fifty_sea", name: "Fifty Up, Fifty Down", atk: 0, def: 0, type: "spell", spell: "instant", faction: "lac_hong", effects: [{ trigger: "cast", text: "Chia quái của bạn làm 2 nhóm: nhóm lên non chuyển thế Phòng thủ, +3 DEF đến hết lượt đối thủ; nhóm xuống biển +2 ATK lượt này." }] };
		const knight = afterSummon.me.field[2]!;
		const buffed: PlayerView = {
			...afterSummon,
			me: { ...afterSummon.me, field: withSlot(afterSummon.me.field, 2, { ...knight, stance: "defense", def_aura: 3, mods: [{ def: 3, until_turn: afterSummon.turn + 1 }] }) },
		};
		await connect(snapshot(afterSummon, []));
		step(
			[
				ev(90, { type: "cast", card: spell, detail: "instant" }),
				ev(91, { type: "effect", detail: "cast", card: spell }),
				ev(92, { type: "change_stance", card: knight.card, slot: 2, detail: "effect" }),
				ev(93, { type: "buff", card: knight.card, slot: 2, amount: 3, detail: "def", until_turn: afterSummon.turn + 1 }),
			],
			buffed,
			[],
		);
		await userEvent.keyboard(" ");
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Knight chuyển sang thế Phòng thủ (hiệu ứng)"));
		await waitFor(() => expect(log).toHaveTextContent("Knight được +3 DEF (đến hết lượt đối thủ)"));
		const slot = canvasElement.querySelector<HTMLElement>('[data-region="myField"] [data-zone="2"]')!;
		await waitFor(() => expect(slot.querySelector("[data-def-bonus]")?.textContent).toBe("+3"));
		// Pointing at the slot puts its timed changes in the detail panel's note.
		await userEvent.hover(slot);
		await waitFor(() => expect(canvasElement.querySelector("[data-card-detail]")).toHaveTextContent("+3 DEF (đến hết lượt đối thủ)"));
	},
};

/**
 * Claude's Forest Labyrinth (RUL-015, EFX-046): the cast puts it in Claude's zone 0 with a "3 lượt" pill
 * and locks your side (every unit of yours shows "Bị trói"); its upkeep then shows as a cost line
 * naming the card, and its expiry as "hết hạn", after which your side is free again.
 */
export const ForestLabyrinthLifecycle: Story = {
	play: async ({ canvasElement }) => {
		const maze: Card = { id: "forest_labyrinth", name: "Forest Labyrinth", atk: 0, def: 0, type: "spell", spell: "continuous", faction: "forest", text: "Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công. Mỗi End phase của bạn: mất 3 HP.", continuous: { turns: 3, upkeep_hp: 3, lock_opponent_attacks: true } };
		const spells = (slot: { card: Card; equip_to: number; turns_left: number } | null) => [slot, ...claudeSummoned.opponent.spells.slice(1)];
		const cast: PlayerView = { ...claudeSummoned, me: { ...claudeSummoned.me, attacks_locked: true }, opponent: { ...claudeSummoned.opponent, spells: spells({ card: maze, equip_to: -1, turns_left: 3 }) } };
		const gone: PlayerView = { ...claudeSummoned, opponent: { ...claudeSummoned.opponent, hp: claudeSummoned.opponent.hp - 3, spells: spells(null), discard: [...claudeSummoned.opponent.discard, maze] } };
		await connect(snapshot(claudeSummoned, []));
		step([ev(80, { turn: 4, player: 1, type: "cast", card: maze, detail: "continuous", zone: "0" })], cast, []);
		await userEvent.keyboard(" ");
		const zone = canvasElement.querySelector<HTMLElement>('[data-region="oppSpells"] [data-spell-zone="0"]')!;
		await waitFor(() => expect(zone.querySelector('[data-turns-left="3"]')).not.toBeNull());
		const knight = canvasElement.querySelector<HTMLElement>('[data-region="myField"] [data-zone="2"]')!;
		await waitFor(() => expect(knight.querySelector("[data-attack-locked]")).not.toBeNull());
		await expect(knight).toHaveTextContent("khi Forest Labyrinth còn trên sân");

		step(
			[
				ev(81, { turn: 4, player: 1, type: "cost", card: maze, amount: 3, zone: "0" }),
				ev(82, { turn: 4, player: 1, type: "destroy", card: maze, zone: "0", detail: "expired" }),
			],
			gone,
			[],
		);
		await userEvent.keyboard(" ");
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Claude trả 3 máu (Forest Labyrinth)"));
		await waitFor(() => expect(log).toHaveTextContent("Forest Labyrinth hết hạn"));
		await waitFor(() => expect(knight.querySelector("[data-attack-locked]")).toBeNull());
	},
};

/**
 * Claude heals and its Sylvan Sovereign answers (EFX-045): heal -> effect (heal) -> damage with the
 * Sovereign as source. The HP box takes the hit and the log names the keyword and the amount.
 */
export const SovereignHealDamage: Story = {
	play: async ({ canvasElement }) => {
		const hurt: PlayerView = { ...claudeSummoned, opponent: { ...claudeSummoned.opponent, hp: 25 }, me: { ...claudeSummoned.me, hp: 30 } };
		const after: PlayerView = { ...hurt, opponent: { ...hurt.opponent, hp: 28 }, me: { ...hurt.me, hp: 27 } };
		await connect(snapshot(hurt, []));
		step(
			[
				ev(60, { turn: 4, player: 1, type: "heal", card: card("treant"), amount: 3 }),
				ev(61, { turn: 4, player: 1, type: "effect", detail: "heal", card: card("sylvan_sovereign") }),
				ev(62, { turn: 4, player: 0, type: "damage", card: card("sylvan_sovereign"), amount: 3 }),
			],
			after,
			[],
		);
		await userEvent.keyboard(" ");
		await waitFor(() => expect(canvasElement.querySelector('[data-effect="hit"][data-at="hp-me"]')).not.toBeNull());
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("hồi 3 HP"));
		await waitFor(() => expect(log).toHaveTextContent("Khi hồi máu"));
		await waitFor(() => expect(log).toHaveTextContent("Claude gây 3 sát thương (Sylvan Sovereign)"));
	},
};

// Slime decisions (EFX-002). Your Slime alone on your field, Claude to move.
const slimeHome: PlayerView = { ...claudeTurn, me: { ...claudeTurn.me, field: slots(unit("slime", 1)), discard: [] } };
const slimeFoeSummoned: PlayerView = { ...slimeHome, opponent: { ...slimeHome.opponent, field: withSlot(slimeHome.opponent.field, 1, unit("archer", 2)) } };
// Claude's Archer destroyed your Slime: its decision is yours, during Claude's turn.
const slimeDeciding: PlayerView = {
	...slimeFoeSummoned,
	phase: "battle",
	actor: 0,
	decision: slimeDecision(0, [0, 1, 2]),
	me: { ...slimeFoeSummoned.me, field: slots(), discard: [card("slime")] },
};
const slimeAnswered: PlayerView = {
	...slimeDeciding,
	actor: 1,
	decision: undefined,
	me: { ...slimeDeciding.me, field: slots({ card: SLIME_TOKEN, stance: "defense", summoned_turn: 4, attacked: false, stance_changed: true }) },
};

const dialog = () => within(document.body).queryByRole("dialog", { name: "Hiệu ứng Slime" });
const hint = (canvasElement: HTMLElement) => canvasElement.querySelector('[role="status"][data-hint]');

/**
 * Claude's attack destroys your Slime. The dialog waits until the replay has shown the attack and
 * the destroy, then arrows + Enter answer it; the log names the label you picked.
 */
export const DecisionWaitsForReplay: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(slimeHome, []));
		step([ev(30, { turn: 4, player: 1, type: "summon", card: card("archer"), slot: 1, reason: "Cung thủ vào sân." })], slimeFoeSummoned, []);
		step(
			[
				ev(31, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("slime"), reason: "Diệt Slime." }),
				ev(32, { turn: 4, player: 0, type: "destroy", card: card("slime") }),
				ev(33, { turn: 4, player: 0, type: "decision", card: card("slime"), detail: "open" }),
			],
			slimeDeciding,
		);
		// The steps are queued: the dialog stays shut while the replay runs.
		await waitFor(() => expect(canvasElement).toHaveTextContent("Đang phát lại nước của Claude"));
		await expect(dialog()).toBeNull();
		await waitFor(() => expect(canvasElement).toHaveTextContent("Cung thủ vào sân."), { timeout: 4000 });
		await expect(dialog()).toBeNull();

		const open = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" }, { timeout: 4000 });
		// The modal hides the table from the accessibility tree, so the log is found by its role attribute.
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await expect(log).toHaveTextContent("Slime bị tiêu diệt");
		await expect(log).toHaveTextContent("Hiệu ứng Slime: chờ Bạn quyết định");
		await expect(within(open).getAllByRole("button")).toHaveLength(7);

		// The table keys are off: T plays nothing; arrows and Enter belong to the dialog.
		await waitFor(() => expect(within(open).getByRole("button", { name: "Tấn công, ô 1" })).toHaveFocus());
		await userEvent.keyboard("t{ArrowDown}{Enter}");
		await expect(plays()).toEqual(["choose:defense:0"]);

		step(
			[
				ev(34, { turn: 4, player: 0, type: "decision", card: card("slime"), detail: "defense:0" }),
				ev(35, { turn: 4, player: 0, type: "summon", card: SLIME_TOKEN, slot: 0, detail: "defense" }),
			],
			slimeAnswered,
			[],
		);
		await waitFor(() => expect(dialog()).toBeNull());
		await waitFor(() => expect(log).toHaveTextContent("Bạn chọn: Phòng thủ, ô 1"));
		await expect(canvasElement.querySelector('[data-region="myField"] [data-zone="0"] [data-card]')).toHaveAttribute("data-card", "slime_token");
	},
};

// Your Wolf Pup destroyed Claude's Slime on your turn: Claude decides, you wait.
const foeSlime: PlayerView = {
	...main1.view,
	phase: "battle",
	me: { ...main1.view.me, field: slots(unit("wolf_pup", 1)) },
	opponent: { ...main1.view.opponent, field: slots(unit("slime", 2)) },
};
const foeDeciding: PlayerView = {
	...foeSlime,
	actor: 1,
	decision: slimeDecision(1, [0, 1, 2]),
	me: { ...foeSlime.me, field: slots({ ...unit("wolf_pup", 1), attacked: true }) },
	opponent: { ...foeSlime.opponent, field: slots(), discard: [card("slime")] },
};
const foeAnswered: PlayerView = {
	...foeDeciding,
	actor: 0,
	decision: undefined,
	opponent: { ...foeDeciding.opponent, field: slots({ card: SLIME_TOKEN, stance: "attack", summoned_turn: 3, attacked: false, stance_changed: true }) },
};

/** Claude decides on its Slime during your turn: a status line, no dialog, no table actions. */
export const OpponentDeciding: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(foeSlime));
		step(
			[
				ev(30, { type: "attack", card: card("wolf_pup"), target: card("slime") }),
				ev(31, { player: 1, type: "destroy", card: card("slime") }),
				ev(32, { player: 1, type: "decision", card: card("slime"), detail: "open" }),
			],
			foeDeciding,
			[],
		);
		await waitFor(() => expect(hint(canvasElement)).toHaveTextContent("Claude đang quyết định hiệu ứng Slime…"));
		await expect(hint(canvasElement)).toHaveAttribute("data-hint", "deciding");
		await expect(dialog()).toBeNull();
		await expect(within(canvasElement).getByRole("log", { name: "Log ván" })).toHaveTextContent("Hiệu ứng Slime: chờ Claude quyết định");
		// Still your turn, but nothing is yours to do: T and E send nothing.
		const count = transport.sent.length;
		await userEvent.keyboard("te");
		await expect(transport.sent).toHaveLength(count);

		// Claude answers; its step replays, then the log names its label.
		step(
			[
				ev(33, { player: 1, type: "decision", card: card("slime"), detail: "attack:0", reason: "Giữ sân." }),
				ev(34, { player: 1, type: "summon", card: SLIME_TOKEN, slot: 0, detail: "attack" }),
			],
			foeAnswered,
			legalFor(foeAnswered),
		);
		await waitFor(() => expect(within(canvasElement).getByRole("log", { name: "Log ván" })).toHaveTextContent("Claude chọn: Tấn công, ô 1"));
		await expect(dialog()).toBeNull();
		await expect(canvasElement.querySelector('[data-hint="deciding"]')).toBeNull();
	},
};

// Trap cards (RUL-012). Your Dragon Whelp with Ancient Oath set face down; Claude's Berserker, Claude to move.
const oath = card("ancient_oath");
const blankTrap = { type: "trap" } as Card;
const trapHome: PlayerView = {
	...claudeTurn,
	phase: "main1",
	me: { ...claudeTurn.me, field: slots(unit("dragon_whelp", 1)), spells: [{ card: oath, equip_to: -1, face_down: true }, null, null], discard: [] },
	opponent: { ...claudeTurn.opponent, field: slots(null, unit("berserker", 2)), spells: [null, null, null] },
};
const trapFoeSet: PlayerView = { ...trapHome, opponent: { ...trapHome.opponent, spells: [null, null, { card: blankTrap, equip_to: -1, face_down: true }] } };
const trapWindowOpen: PlayerView = {
	...trapFoeSet,
	phase: "battle",
	actor: 0,
	decision: {
		decider: 0,
		card: blankTrap,
		trigger: "attacked",
		private: true,
		window: "trap",
		options: [
			{ id: "trap:0", label: "Ancient Oath" },
			{ id: "skip", label: "Bỏ qua" },
		],
	},
};
// The Oath fired: the Berserker fought at 6 − 3 = 3 ATK into the Whelp's 7 and was destroyed.
const trapFired: PlayerView = {
	...trapWindowOpen,
	actor: 1,
	decision: undefined,
	me: { ...trapWindowOpen.me, spells: [null, null, null], discard: [oath] },
	opponent: { ...trapWindowOpen.opponent, field: slots(), discard: [card("berserker")] },
};
const trapDialog = () => within(document.body).queryByRole("dialog", { name: "Phản hồi đòn tấn công" });

/**
 * Claude sets a card (face down, never named), then attacks your Dragon Whelp. The replay shows the declared attack
 * before the trap window opens; the dialog names attacker → target and counts down; Enter fires Ancient Oath and the
 * log reads the trap and the attacker's ATK cut.
 */
export const TrapSetAndFire: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(trapHome, []));
		step([ev(40, { turn: 4, player: 1, type: "set", card: blankTrap, zone: "2", reason: "Úp một lá." })], trapFoeSet, []);
		transport.emit({
			type: "entries",
			entries: [
				ev(41, { turn: 4, player: 1, type: "declare", card: card("berserker"), slot: 1, target: card("dragon_whelp"), target_slot: 0, reason: "Đánh rồng." }),
				ev(42, { turn: 4, player: 0, type: "decision", card: blankTrap, detail: "open", trigger: "attacked" }),
			],
		});
		transport.emit({ type: "state", view: trapWindowOpen, legal: legalFor(trapWindowOpen), decision_deadline: Date.now() + 45_000 });

		// The steps are queued: the dialog stays shut while the replay shows the set, then the declared attack.
		await waitFor(() => expect(canvasElement).toHaveTextContent("Đang phát lại nước của Claude"));
		await expect(trapDialog()).toBeNull();
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Claude úp một lá"), { timeout: 4000 });
		await expect(canvasElement.querySelector('[data-region="oppSpells"] [data-spell-zone="2"]')).toHaveTextContent("Phép 3, Lá úp");
		await waitFor(() => expect(log).toHaveTextContent("Claude: Berserker tuyên bố tấn công Dragon Whelp"), { timeout: 4000 });

		const open = await within(document.body).findByRole("dialog", { name: "Phản hồi đòn tấn công" }, { timeout: 4000 });
		await expect(log).toHaveTextContent("Chờ Bạn phản hồi đòn tấn công");
		await expect(open.querySelector("[data-declare]")).toHaveTextContent("Berserker → Dragon Whelp");
		await expect(open).toHaveTextContent(/Tự bỏ qua sau 4[45]s/);
		await expect(hint(canvasElement)).toHaveTextContent("Phản hồi đòn tấn công: chọn trong hộp thoại");
		await waitFor(() => expect(within(open).getByRole("button", { name: "Ancient Oath" })).toHaveFocus());
		await userEvent.keyboard("t{Enter}");
		await expect(plays()).toEqual(["choose:trap:0"]);

		step(
			[
				ev(43, { turn: 4, player: 0, type: "decision", card: blankTrap, detail: "trap:0", trigger: "attacked", label: "Ancient Oath" }),
				ev(44, { turn: 4, player: 0, type: "trap", card: oath, zone: "0" }),
				ev(45, { turn: 4, player: 0, type: "effect", card: oath, detail: "attacked" }),
				ev(46, { turn: 4, player: 1, type: "attack", card: card("berserker"), target: card("dragon_whelp"), attacker_mod: -3 }),
				ev(47, { turn: 4, player: 1, type: "destroy", card: card("berserker") }),
			],
			trapFired,
			[],
		);
		await waitFor(() => expect(trapDialog()).toBeNull());
		await waitFor(() => expect(log).toHaveTextContent("Bạn kích hoạt bẫy Ancient Oath"), { timeout: 4000 });
		await expect(log).toHaveTextContent("Claude: Berserker tấn công Dragon Whelp (ATK −3 do bẫy)");
		await expect(log).toHaveTextContent("Bạn chọn: Ancient Oath");
	},
};

// Vine Trap (EFX-034): the same table with Vine Trap set instead of Ancient Oath.
const vine: Card = { id: "vine_trap", name: "Vine Trap", atk: 0, def: 0, type: "trap", faction: "forest", effects: [{ trigger: "attacked", text: "huỷ đòn tấn công đó, quái tấn công chuyển sang thế Phòng thủ." }] };
const vineHome: PlayerView = { ...trapHome, me: { ...trapHome.me, spells: [{ card: vine, equip_to: -1, face_down: true }, null, null] } };
const vineWindowOpen: PlayerView = {
	...vineHome,
	phase: "battle",
	actor: 0,
	decision: { ...trapWindowOpen.decision!, options: [{ id: "trap:0", label: "Vine Trap" }, { id: "skip", label: "Bỏ qua" }] },
};
// The attack was cancelled: no battle, the Whelp and both HP untouched, the Berserker now in defense.
const vineFired: PlayerView = {
	...vineWindowOpen,
	actor: 1,
	decision: undefined,
	me: { ...vineWindowOpen.me, spells: [null, null, null], discard: [vine] },
	opponent: { ...vineWindowOpen.opponent, field: slots(null, { ...unit("berserker", 2), stance: "defense", attacked: true }) },
};

/**
 * Claude's Berserker attacks your Dragon Whelp and you fire Vine Trap: the step shows the trap, then the cancel
 * (`attack_cancel`, no `attack` line), and Claude's Berserker lies in defense.
 */
export const VineTrapCancel: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(vineHome, []));
		transport.emit({
			type: "entries",
			entries: [
				ev(41, { turn: 4, player: 1, type: "declare", card: card("berserker"), slot: 1, target: card("dragon_whelp"), target_slot: 0 }),
				ev(42, { turn: 4, player: 0, type: "decision", card: blankTrap, detail: "open", trigger: "attacked" }),
			],
		});
		transport.emit({ type: "state", view: vineWindowOpen, legal: legalFor(vineWindowOpen), decision_deadline: Date.now() + 45_000 });
		const open = await within(document.body).findByRole("dialog", { name: "Phản hồi đòn tấn công" }, { timeout: 4000 });
		await waitFor(() => expect(within(open).getByRole("button", { name: "Vine Trap" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["choose:trap:0"]);

		const foe = canvasElement.querySelector<HTMLElement>('[data-region="oppField"] [data-zone="1"]')!;
		await expect(foe).toHaveTextContent("tấn công");
		step(
			[
				ev(43, { turn: 4, player: 0, type: "decision", card: blankTrap, detail: "trap:0", trigger: "attacked", label: "Vine Trap" }),
				ev(44, { turn: 4, player: 0, type: "trap", card: vine, zone: "0" }),
				ev(45, { turn: 4, player: 0, type: "effect", card: vine, detail: "attacked" }),
				ev(46, { turn: 4, player: 1, type: "attack_cancel", card: card("berserker"), slot: 1, detail: "defense" }),
			],
			vineFired,
			[],
		);
		await waitFor(() => expect(trapDialog()).toBeNull());
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Bạn kích hoạt bẫy Vine Trap"), { timeout: 4000 });
		await waitFor(() => expect(log).toHaveTextContent("Đòn tấn công của Berserker bị huỷ; Berserker chuyển sang thế Phòng thủ"), { timeout: 4000 });
		await expect(log).not.toHaveTextContent("Berserker tấn công Dragon Whelp");
		await waitFor(() => expect(foe).toHaveTextContent("phòng thủ"));
	},
};

// Your Wolf Pup attacks; Claude holds a face-down card and its trap window is open.
const foeTrapWindow: PlayerView = {
	...main1.view,
	phase: "battle",
	actor: 1,
	me: { ...main1.view.me, field: slots(unit("wolf_pup", 1)) },
	opponent: { ...main1.view.opponent, field: slots(unit("slime", 2)), spells: [{ card: blankTrap, equip_to: -1, face_down: true }, null, null] },
	decision: { decider: 1, card: blankTrap, trigger: "attacked", private: true, window: "trap", options: [] },
};

/** Claude weighs its trap window on your attack: the status line names no card, and no dialog opens for you. */
export const OpponentTrapWindow: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot({ ...foeTrapWindow, actor: 0, decision: undefined }));
		step(
			[
				ev(50, { type: "declare", card: card("wolf_pup"), slot: 0, target: card("slime"), target_slot: 0 }),
				ev(51, { player: 1, type: "decision", card: blankTrap, detail: "open", trigger: "attacked" }),
			],
			foeTrapWindow,
			[],
		);
		await waitFor(() => expect(hint(canvasElement)).toHaveTextContent("Claude đang cân nhắc phản hồi…"));
		await expect(hint(canvasElement)).not.toHaveTextContent("undefined");
		await expect(trapDialog()).toBeNull();
		await expect(within(canvasElement).getByRole("log", { name: "Log ván" })).toHaveTextContent("Chờ Claude phản hồi đòn tấn công");
	},
};

/** The log is open when your decision arrives: the dialog takes the keyboard and, once answered, the duel keys work again. */
export const DecisionClosesLog: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(slimeHome, []));
		await userEvent.keyboard("l");
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveFocus());
		step(
			[
				ev(31, { turn: 4, player: 1, type: "attack", card: card("archer"), target: card("slime") }),
				ev(32, { turn: 4, player: 0, type: "destroy", card: card("slime") }),
				ev(33, { turn: 4, player: 0, type: "decision", card: card("slime"), detail: "open" }),
			],
			slimeDeciding,
		);
		const open = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" }, { timeout: 4000 });
		await waitFor(() => expect(within(open).getByRole("button", { name: "Tấn công, ô 1" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["choose:attack:0"]);
		step([ev(34, { turn: 4, player: 0, type: "decision", card: card("slime"), detail: "attack:0" })], main1.view);
		await waitFor(() => expect(dialog()).toBeNull());
		// Not stuck in log mode: the table's own key (T) plays.
		await waitFor(() => expect(table()).not.toBeNull());
		await userEvent.keyboard("t");
		await waitFor(() => expect(plays()).toEqual(["choose:attack:0", "end_turn"]));
	},
};

/** A reload while your decision is open: the snapshot's view alone reopens the dialog (no log needed). */
export const DecisionRestoredFromView: Story = {
	play: async () => {
		await connect(snapshot(slimeDeciding));
		const open = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		await waitFor(() => expect(within(open).getByRole("button", { name: "Tấn công, ô 1" })).toHaveFocus());
		await userEvent.keyboard("{ArrowUp}{Enter}");
		await expect(plays()).toEqual(["choose:skip"]);
	},
};

/**
 * The detail panel names an effect's trigger with a chip; hovering it explains the keyword. A
 * duel key pressed while the tooltip is open still acts: `T` sends `end_turn` and closes it.
 */
export const KeywordTooltip: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		await userEvent.hover(canvasElement.querySelector<HTMLElement>('[data-region="hand"] [data-card="goblin_scout"]')!);
		const chip = await waitFor(() => {
			const found = document.querySelector<HTMLElement>('aside [data-keyword="graveyard"]');
			expect(found).not.toBeNull();
			return found!;
		});
		await expect(chip).toHaveTextContent("Xuống mộ");
		await userEvent.hover(chip);
		const tip = await within(document.body).findByText("Kích hoạt khi lá này vào mộ: bị phá, hoặc bị bỏ từ tay ở phase End.");
		await waitFor(() => expect(tip).toBeVisible());
		await expect(legalFor(main1.view).some((action) => action.type === "end_turn")).toBe(true);
		await userEvent.keyboard("t");
		await waitFor(() => expect(plays()).toEqual(["end_turn"]));
		await waitFor(() => expect(within(document.body).queryByText("Kích hoạt khi lá này vào mộ: bị phá, hoặc bị bỏ từ tay ở phase End.")).toBeNull());
	},
};

// The End phase pauses on an open decision: the turn has not passed yet when the entries arrive,
// so the opponent's `turn_start` comes only after the answer.
const endDeciding: PlayerView = { ...main1.view, phase: "end", actor: 0, decision: slimeDecision(0, [0, 1, 2]) };
const endAnswered: PlayerView = { ...main1.view, phase: "draw", turn: 4, current: 1, actor: 1 };

/**
 * `end_turn` whose End phase is stopped by an open decision. The table shows the decision (phase
 * End, your turn still) and the log the graveyard effect with its keyword; answering lets the
 * turn pass, and the opponent's `turn_start` arrives in a later step.
 */
export const EndPhaseDecision: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(main1.view));
		step(
			[
				ev(40, { type: "end_turn" }),
				ev(41, { type: "phase_start", detail: "end" }),
				ev(42, { type: "discard", card: card("goblin_scout") }),
				ev(43, { type: "effect", card: card("goblin_scout"), detail: "graveyard" }),
				ev(44, { type: "decision", card: card("slime"), detail: "open" }),
			],
			endDeciding,
		);
		const open = await within(document.body).findByRole("dialog", { name: "Hiệu ứng Slime" });
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await expect(log).toHaveTextContent("Hiệu ứng Goblin Scout: Xuống mộ: rút 1 lá.");
		await expect(log).not.toHaveTextContent("Lượt 4");
		await waitFor(() => expect(within(open).getByRole("button", { name: "Tấn công, ô 1" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["choose:attack:0"]);

		step(
			[
				ev(45, { type: "decision", card: card("slime"), detail: "attack:0" }),
				ev(46, { turn: 4, player: 1, type: "turn_start" }),
			],
			endAnswered,
			[],
		);
		await waitFor(() => expect(within(document.body).queryByRole("dialog", { name: "Hiệu ứng Slime" })).toBeNull());
		await waitFor(() => expect(log).toHaveTextContent("Lượt 4 - Claude"));
	},
};

// Lucky Rummage (`RUL-011`) in hand beside three monsters; casting it opens its private discard choice.
const rummage = card("lucky_rummage");
const castView: PlayerView = { ...main1.view, me: { ...main1.view.me, hand: [rummage, ...(main1.view.me.hand ?? [])], hand_count: 4 } };
const castLegal = legalFor(castView);
const castDeciding: PlayerView = {
	...main1.view,
	actor: 0,
	decision: {
		decider: 0,
		card: rummage,
		trigger: "cast",
		private: true,
		options: (main1.view.me.hand ?? []).map((handCard) => ({ id: handCard.id, label: handCard.name })),
	},
};
const castResolved: PlayerView = {
	...main1.view,
	me: { ...main1.view.me, hand: [card("knight"), card("long_name_hero"), card("wolf_pup"), card("slime")], hand_count: 4, discard: [rummage, card("goblin_scout")] },
};

/**
 * Casting an instant spell from the hand: its menu has one entry, "Dùng", and Enter sends the
 * cast once. The log reads the cast and its effect, then the private decision opens (the
 * existing decision dialog); picking a card sends `choose:<card id>`, and the discard and the
 * draws follow.
 */
export const CastSpell: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(castView, castLegal));
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Lucky Rummage/ });
		await expect(within(menu).getAllByRole("option").map((option) => option.textContent?.replace("▸", ""))).toEqual(["Dùng"]);
		await userEvent.keyboard("{Enter}");
		repeatKey(document.body, "Enter");
		repeatKey(document.body, "Enter");
		await expect(plays()).toEqual(["cast:0"]);

		step(
			[
				ev(50, { type: "cast", card: rummage, detail: "instant" }),
				ev(51, { type: "effect", card: rummage, detail: "cast" }),
				ev(52, { type: "decision", card: rummage, detail: "open" }),
			],
			castDeciding,
		);
		const open = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Lucky Rummage/ });
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await expect(log).toHaveTextContent("Bạn dùng Lucky Rummage");
		await expect(log).toHaveTextContent("Hiệu ứng Lucky Rummage: Kích hoạt: Bỏ 1 lá trên tay, rồi rút 2 lá.");
		await waitFor(() => expect(within(open).getByRole("button", { name: "Goblin Scout" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["cast:0", "choose:goblin_scout"]);

		step(
			[
				ev(53, { type: "decision", card: rummage, detail: "goblin_scout", label: "Goblin Scout" }),
				ev(54, { type: "discard", card: card("goblin_scout") }),
				ev(55, { type: "draw", card: card("wolf_pup") }),
				ev(56, { type: "draw", card: card("slime") }),
			],
			castResolved,
		);
		await waitFor(() => expect(within(document.body).queryByRole("dialog", { name: /Hiệu ứng Lucky Rummage/ })).toBeNull());
		await waitFor(() => expect(log).toHaveTextContent("Bạn bỏ Goblin Scout"));
	},
};

function setupSnapshot(view: PlayerView, entries: GameEvent[], legal = legalFor(view)): ServerMsg {
	return { type: "snapshot", view, legal, entries, agent: [], agent_status: agentRunning, chat: [], chat_status: chatIdle };
}

const coinToss = () => within(document.body).queryByRole("dialog", { name: "Tung đồng xu" });

/**
 * You win the toss: the coin flips, then `Đi trước` / `Đi sau` take the keyboard (the table keys
 * stay off: `T` sends nothing). Enter sends `order:first` once; the deal arrives and the overlay
 * is gone, the table playable.
 */
export const OpeningHumanWins: Story = {
	play: async ({ canvasElement }) => {
		const setup = setupMatch(0);
		await connect(setupSnapshot(setup.view, setup.log));
		const dialog = await waitFor(() => {
			const found = coinToss();
			expect(found).not.toBeNull();
			return found!;
		});
		const first = await within(dialog).findByRole("button", { name: "Đi trước" }, { timeout: 4000 });
		await waitFor(() => expect(first).toHaveFocus());
		await userEvent.keyboard("t");
		await expect(plays()).toEqual([]);
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["order:first"]);
		await waitFor(() => expect(coinToss()).toBeNull());

		const dealt = orderStep(0, "first");
		step(dealt.entries, dealt.view, legalFor(dealt.view));
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Bạn chọn đi trước"));
		await waitFor(() => expect(canvasElement.querySelectorAll('[data-region="hand"] [data-card]')).toHaveLength(3));
	},
};

/**
 * Your choice was lost (the socket dropped it while reconnecting): the fresh snapshot is still in
 * setup with your `order:*` legal, so the choice opens again, without a second flip.
 */
export const OpeningReopensAfterLostChoice: Story = {
	play: async () => {
		const setup = setupMatch(0);
		await connect(setupSnapshot(setup.view, setup.log));
		const first = await within(document.body).findByRole("button", { name: "Đi trước" }, { timeout: 4000 });
		await waitFor(() => expect(first).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(coinToss()).toBeNull());
		transport.emit(setupSnapshot(setup.view, setup.log));
		await expect(await within(document.body).findByRole("button", { name: "Đi sau" })).toBeInTheDocument();
		await expect(document.querySelector("[data-coin]")!.getAnimations()).toHaveLength(0);
	},
};

/** Claude wins: it is choosing (no buttons); its `order` replays, shows for a beat, then the overlay closes. */
export const OpeningClaudeWins: Story = {
	play: async () => {
		const setup = setupMatch(1);
		await connect(setupSnapshot(setup.view, setup.log));
		await expect(await within(document.body).findByText("Claude đang chọn…", undefined, { timeout: 4000 })).toBeInTheDocument();
		await expect(within(coinToss()!).queryByRole("button")).toBeNull();
		const dealt = orderStep(1, "first");
		step(dealt.entries, dealt.view, []);
		await expect(await within(document.body).findByText("Claude chọn đi trước", undefined, { timeout: 3000 })).toBeInTheDocument();
		await waitFor(() => expect(coinToss()).toBeNull(), { timeout: 4000 });
	},
};

/** Claude chose before the page loaded: the snapshot already holds the order, so no overlay opens. */
export const OpeningOrderInSnapshot: Story = {
	play: async () => {
		const setup = setupMatch(1);
		const dealt = orderStep(1, "second");
		await connect(setupSnapshot(dealt.view, [...setup.log, ...dealt.entries]));
		await new Promise((resolve) => setTimeout(resolve, 500));
		await expect(coinToss()).toBeNull();
	},
};

const openingAction = (id: "keep" | "redraw"): Action => ({ id, type: "opening", hand_idx: -1, field_idx: -1, attacker_idx: -1, target_idx: -1, grave_idx: -1, direct: false, stance: "" });
const openingLegal = [openingAction("redraw"), openingAction("keep")];

/** The opening redraw (RUL-027): dealt, the order already chosen, `opening` carried by the view. */
function openingStep(opening: PlayerView["opening"]) {
	const setup = setupMatch(0);
	const dealt = orderStep(0, "first");
	return { log: [...setup.log, ...dealt.entries.slice(0, 8)], view: { ...dealt.view, turn: 0, phase: "setup" as const, opening } };
}

/**
 * The redraw step: after the toss the dialog asks "Đổi bài đầu trận?" with your hand, and the table keys stay off. A
 * reconnect snapshot mid-opening (still undecided, RF5) shows it again. "Đổi bài" sends `redraw` once; having answered
 * while Claude has not, the dialog closes and the table says Claude is deliberating (no card named); Claude's answer
 * clears the hint and the log tells both choices.
 */
export const OpeningRedraw: Story = {
	play: async () => {
		const asking = openingStep({ decided: false, opponent_decided: false });
		await connect(setupSnapshot(asking.view, asking.log, openingLegal));
		const dialog = () => within(document.body).queryByRole("dialog", { name: "Đổi bài đầu trận?" });
		await waitFor(() => expect(dialog()).not.toBeNull());
		await userEvent.keyboard("t");
		await expect(plays()).toEqual([]);

		// The socket dropped and came back mid-opening: the fresh snapshot is undecided, so the dialog is still (again) there.
		transport.link("lost");
		transport.link("open");
		transport.emit(setupSnapshot(asking.view, asking.log, openingLegal));
		await waitFor(() => expect(dialog()).not.toBeNull());
		await waitFor(() => expect(within(dialog()!).getByRole("button", { name: "Giữ bài" })).toHaveFocus());

		await userEvent.keyboard("{ArrowDown}{Enter}{Enter}");
		await expect(plays()).toEqual(["redraw"]);

		transport.emit({ type: "state", view: openingStep({ decided: true, opponent_decided: false }).view, legal: [] });
		await waitFor(() => expect(dialog()).toBeNull());
		await waitFor(() => expect(hint(document.body)).toHaveTextContent("Claude đang cân nhắc đổi bài…"));

		const done = orderStep(0, "first");
		step(
			[ev(30, { turn: 0, player: 0, type: "opening_choice" }), ev(31, { turn: 0, player: 1, type: "opening_choice" }), ev(32, { turn: 0, player: 0, type: "redraw" })],
			{ ...done.view, turn: 1 },
			legalFor(done.view),
		);
		const log = document.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Bạn đổi bài đầu trận"));
		await waitFor(() => expect(within(document.body).queryByText("Claude đang cân nhắc đổi bài…")).toBeNull());
	},
};

/** Claude's Dragon Egg hatches a Whelp from its deck: the summon flies, then Claude's deck shuffles. */
export const DragonEggFromDeck: Story = {
	play: async () => {
		await connect(snapshot(claudeTurn, []));
		step(
			[
				ev(50, { turn: 4, player: 1, type: "summon", card: card("dragon_whelp"), slot: 1, detail: "attack" }),
				ev(51, { turn: 4, player: 1, type: "shuffle" }),
			],
			{ ...claudeTurn, opponent: { ...claudeTurn.opponent, deck_count: claudeTurn.opponent.deck_count - 1, field: withSlot(claudeTurn.opponent.field, 1, unit("dragon_whelp", 4)) } },
			[],
		);
		await waitFor(() => expect(document.querySelector('[data-effect="shuffle"][data-owner="opponent"]')).not.toBeNull(), { timeout: 3000 });
	},
};

/** Claude's Dark Elf revives itself from its graveyard (`activate:grave`): the summon flies from the graveyard pile, and no deck shuffle follows. */
export const DarkElfFromGraveyard: Story = {
	play: async ({ canvasElement }) => {
		const before: PlayerView = { ...claudeTurn, opponent: { ...claudeTurn.opponent, discard: [card("dark_elf")] } };
		await connect(snapshot(before, []));
		// The engine's order: activate, effect (Dưới mộ), cost (3 HP, paid by the script), then the summon.
		step(
			[
				ev(50, { turn: 4, player: 1, type: "activate", card: card("dark_elf"), detail: "grave:0" }),
				ev(51, { turn: 4, player: 1, type: "effect", card: card("dark_elf"), detail: "from_graveyard" }),
				ev(52, { turn: 4, player: 1, type: "cost", amount: 3, detail: "hp" }),
				ev(53, { turn: 4, player: 1, type: "summon", card: card("dark_elf"), slot: 1, detail: "defense", from: "grave" }),
			],
			{
				...before,
				opponent: { ...before.opponent, hp: before.opponent.hp - 3, discard: [], field: withSlot(before.opponent.field, 1, unit("dark_elf", 4)) },
			},
			[],
		);
		await waitFor(() => expect(document.querySelector('[data-effect="summon"][data-owner="opponent"]')).not.toBeNull(), { timeout: 3000 });
		await expect(document.querySelector('[data-effect="shuffle"]')).toBeNull();
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Claude trả 3 máu"), { timeout: 3000 });
		await waitFor(() => expect(canvasElement.querySelector('[data-effects-layer] [data-effect="summon"]')).toBeNull(), { timeout: 4000 });
		await expect(canvasElement).toHaveTextContent(String(before.opponent.hp - 3));
	},
};

// Field spells (RUL-011). Iron Sword in your hand beside your Wolf Pup and Stone Golem.
const sword = card("iron_sword");
const forest = card("ancient_forest");
const gust = card("gust");
const equipView: PlayerView = { ...main1.view, me: { ...main1.view.me, hand: [sword, ...(main1.view.me.hand ?? [])], hand_count: 4 } };
const equipped: PlayerView = {
	...main1.view,
	me: {
		...main1.view.me,
		field: withSlot(main1.view.me.field, 1, { ...(main1.view.me.field[1] as Unit), atk_aura: 2 }),
		spells: [{ card: sword, equip_to: 1 }, null, null],
	},
};

/** Collects every effect kind that shows in the effects layer while `run` plays. */
async function effectsSeen(run: (seen: ReadonlySet<string>) => Promise<void>): Promise<Set<string>> {
	const seen = new Set<string>();
	const observer = new MutationObserver(() => {
		document.querySelectorAll("[data-effects-layer] [data-effect]").forEach((element) => seen.add(element.getAttribute("data-effect")!));
	});
	observer.observe(document.body, { childList: true, subtree: true });
	try {
		await run(seen);
	} finally {
		observer.disconnect();
	}
	return seen;
}

/**
 * Casting an equip: its menu has one "Dùng" entry, which opens the target step over your monsters (the
 * `field_idx` of its casts): `→` walks them, Esc goes back to the menu, Enter casts on the lit monster, once. The
 * card flies to your first Phép/Bẫy zone, the log reads the equip, and the spell and the monster carry the same badge.
 */
export const EquipSpell: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(equipView));
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		const menu = await canvas.findByRole("listbox", { name: /Iron Sword/ });
		await expect(within(menu).getAllByRole("option").map((option) => option.textContent?.replace("▸", ""))).toEqual(["Dùng"]);
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(canvasElement.querySelectorAll('[data-region="myField"] [data-equip-target]')).toHaveLength(2));
		await expect(canvasElement).toHaveTextContent("Chọn quái để trang bị");
		await expect(plays()).toEqual([]);
		// Esc goes back to the menu; Enter opens the step again.
		await userEvent.keyboard("{Escape}");
		await canvas.findByRole("listbox", { name: /Iron Sword/ });
		await expect(canvasElement.querySelector("[data-equip-target]")).toBeNull();
		await userEvent.keyboard("{Enter}");
		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(canvasElement.querySelector('[data-region="myField"] [data-zone="1"]')).toHaveAttribute("aria-current", "true"));
		await userEvent.keyboard("{Enter}");
		repeatKey(document.body, "Enter");
		await expect(plays()).toEqual(["cast:0:1"]);

		await effectsSeen(async (seen) => {
			step([ev(60, { type: "cast", card: sword, target: card("stone_golem"), detail: "equip", zone: "0", slot: 1 })], equipped);
			await waitFor(() => expect(seen.has("cast")).toBe(true));
		});
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Bạn trang bị Iron Sword cho Stone Golem"));
		await expect(canvasElement.querySelector('[data-region="mySpells"] [data-spell-zone="0"] [data-equip-mark="0"]')).not.toBeNull();
		await expect(canvasElement.querySelector('[data-region="myField"] [data-zone="1"] [data-equip-mark="0"]')).not.toBeNull();
		await expect(canvasElement.querySelector('[data-region="myField"] [data-zone="1"]')).toHaveTextContent("Trang bị: Iron Sword");
	},
};

/**
 * Claude casts Ancient Forest: it flies to Claude's environment zone, the log reads it, and your Phe Rừng monsters
 * show the +1 the server already counts in their `atk_aura`.
 */
export const EnvironmentSpell: Story = {
	play: async ({ canvasElement }) => {
		const before: PlayerView = { ...claudeTurn };
		const after: PlayerView = {
			...before,
			opponent: { ...before.opponent, hand_count: before.opponent.hand_count - 1, env: forest },
			me: { ...before.me, field: before.me.field.map((entry) => (entry && entry.card.faction === "forest" ? { ...entry, atk_aura: 1 } : entry)) },
		};
		await connect(snapshot(before, []));
		await effectsSeen(async (seen) => {
			step([ev(70, { turn: 4, player: 1, type: "cast", card: forest, detail: "environment", zone: "env", reason: "Phe Rừng mạnh lên." })], after, []);
			await userEvent.keyboard(" ");
			await waitFor(() => expect(seen.has("cast")).toBe(true));
		});
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Claude đặt môi trường Ancient Forest"));
		const zone = within(canvasElement).getByRole("group", { name: "Môi trường đối thủ" });
		await expect(zone).toHaveTextContent("Ancient Forest, Lá Phép Môi trường");
		await expect(canvasElement.querySelector('[data-region="myField"] [data-zone="0"]')).toHaveTextContent("Wolf Pup, ATK 3, cộng 1 ATK");
	},
};

// Claude's Archer carries a Iron Sword (its zone 1); Gust in your hand.
const archerArmed: PlayerView = {
	...main1.view,
	me: { ...main1.view.me, hand: [gust, ...(main1.view.me.hand ?? [])], hand_count: 4 },
	opponent: {
		...main1.view.opponent,
		field: withSlot(main1.view.opponent.field, 1, { ...unit("archer", 2), atk_aura: 2 }),
		spells: [null, { card: sword, equip_to: 1 }, null],
	},
};
const gustDeciding: PlayerView = {
	...archerArmed,
	me: { ...archerArmed.me, hand: main1.view.me.hand, hand_count: 3 },
	actor: 0,
	decision: { decider: 0, card: gust, trigger: "cast", options: [{ id: "p1:1", label: "Iron Sword (đối thủ)" }] },
};
const gustDone: PlayerView = {
	...gustDeciding,
	decision: undefined,
	me: { ...gustDeciding.me, discard: [gust] },
	opponent: { ...archerArmed.opponent, field: withSlot(archerArmed.opponent.field, 1, unit("archer", 2)), spells: [null, null, null], discard: [sword] },
};

/**
 * Gust destroys Claude's equip: "Dùng" casts it, the public decision lists the spells on the field (the existing
 * decision dialog), and the chosen Iron Sword flies from its zone to Claude's graveyard; the Archer loses its badge.
 */
export const GustDestroysEquip: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(archerArmed));
		await expect(canvasElement.querySelector('[data-region="oppField"] [data-zone="1"] [data-equip-mark="1"]')).not.toBeNull();
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		await canvas.findByRole("listbox", { name: /Gust/ });
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["cast:0"]);
		step(
			[
				ev(80, { type: "cast", card: gust, detail: "instant" }),
				ev(81, { type: "effect", card: gust, detail: "cast" }),
				ev(82, { type: "decision", card: gust, detail: "open", trigger: "cast" }),
			],
			gustDeciding,
		);
		const dialog = await within(document.body).findByRole("dialog", { name: /Hiệu ứng Gust/ });
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Iron Sword (đối thủ)" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["cast:0", "choose:p1:1"]);

		await effectsSeen(async (seen) => {
			step(
				[
					ev(83, { type: "decision", card: gust, detail: "p1:1", label: "Iron Sword (đối thủ)", trigger: "cast" }),
					ev(84, { type: "destroy", player: 1, card: sword, zone: "1" }),
				],
				gustDone,
			);
			await waitFor(() => expect(seen.has("destroy")).toBe(true));
		});
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Iron Sword của Claude bị phá"));
		await expect(canvasElement.querySelector('[data-region="oppSpells"] [data-spell-zone="1"]')).not.toHaveAttribute("data-filled");
		await expect(canvasElement.querySelector("[data-equip-mark]")).toBeNull();
	},
};

/**
 * A full Phép/Bẫy row on both sides, at 1280×720: the board still fits, the Wolf Pup carries two badges, and a
 * fourth Iron Sword in hand has no cast (no free zone), so it is dimmed and Enter on it opens nothing.
 */
export const FullSpellRow: Story = {
	globals: { viewport: { value: "laptop", isRotated: false } },
	play: async ({ canvasElement }) => {
		const swords = [0, 0, 1].map((equipTo) => ({ card: sword, equip_to: equipTo }));
		const full: PlayerView = {
			...main1.view,
			me: { ...main1.view.me, hand: [sword, ...(main1.view.me.hand ?? [])], hand_count: 4, spells: swords, env: forest },
			opponent: { ...main1.view.opponent, spells: [{ card: sword, equip_to: 0 }, { card: sword, equip_to: 0 }, { card: sword, equip_to: 0 }], env: forest },
		};
		const legal = legalFor(full);
		await expect(legal.some((action) => action.type === "cast")).toBe(false);
		await connect(snapshot(full, legal));
		await expect([window.innerWidth, window.innerHeight]).toEqual([1280, 720]);
		await waitFor(() => {
			const main = table()!;
			expect(main.scrollHeight).toBeLessThanOrEqual(main.clientHeight);
			expect(main.scrollWidth).toBeLessThanOrEqual(main.clientWidth);
			expect(document.querySelector('[data-who="me"]')!.getBoundingClientRect().bottom).toBeLessThanOrEqual(window.innerHeight);
		});
		await expect(canvasElement.querySelectorAll('[data-region="mySpells"] [data-spell-zone][data-filled]')).toHaveLength(3);
		await expect(canvasElement.querySelectorAll('[data-region="myField"] [data-zone="0"] [data-equip-mark]')).toHaveLength(2);
		await expect(canvasElement.querySelectorAll('[data-region="oppField"] [data-zone="0"] [data-equip-mark]')).toHaveLength(3);
		await expect(canvasElement.querySelector('[data-region="hand"] [data-hand-idx="0"]')).toHaveAttribute("aria-disabled", "true");
	},
};

/**
 * Claude casts Fortune Reading (EFX-055): the top three cards of its deck are shown to both seats while
 * its choice is open (`revealed`, the `reveal` log lines), then the answer takes one and the overlay is gone.
 */
export const FortuneReadingReveal: Story = {
	play: async ({ canvasElement }) => {
		const reading: Card = { id: "fortune_reading", name: "Fortune Reading", atk: 0, def: 0, type: "spell", spell: "instant", effects: [{ trigger: "cast", text: "Lật 3 lá đầu deck của bạn, lấy 1 lá Môi trường trong đó lên tay." }] };
		const top = [card("slime"), card("wolf_pup"), card("slime")];
		const revealing: PlayerView = {
			...claudeSummoned,
			actor: 1,
			decision: { decider: 1, card: reading, trigger: "cast", options: [{ id: "top:1", label: "Wolf Pup" }, { id: "skip", label: "Bỏ qua" }] },
			opponent: { ...claudeSummoned.opponent, revealed: top.map((revealed, pos) => ({ pos, card: revealed })) },
		};
		const answered: PlayerView = { ...claudeSummoned, opponent: { ...claudeSummoned.opponent, revealed: undefined } };
		await connect(snapshot(claudeSummoned, []));
		step(
			[
				ev(90, { turn: 4, player: 1, type: "cast", card: reading, detail: "instant" }),
				ev(91, { turn: 4, player: 1, type: "effect", detail: "cast", card: reading }),
				...top.map((revealed, pos) => ev(92 + pos, { turn: 4, player: 1, type: "reveal", card: revealed, detail: String(pos) })),
			],
			revealing,
			[],
		);
		await userEvent.keyboard(" ");
		const overlay = () => canvasElement.ownerDocument.querySelector<HTMLElement>("[data-reveal-overlay]");
		await waitFor(() => expect(overlay()).not.toBeNull());
		await expect(overlay()).toHaveAttribute("data-reveal-who", "opponent");
		await expect(overlay()).toHaveAttribute("data-reveal-count", "3");
		await expect(overlay()).toHaveTextContent("Claude lật lá đầu deck");
		await expect([...overlay()!.querySelectorAll("[data-reveal-pos]")].map((element) => element.getAttribute("data-reveal-pos"))).toEqual(["0", "1", "2"]);
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Claude lật lá đầu deck: Wolf Pup"));

		step([ev(95, { turn: 4, player: 1, type: "search", card: top[1] })], answered, []);
		await userEvent.keyboard(" ");
		await waitFor(() => expect(overlay()).toBeNull());
	},
};

// Sealing Rune (RUL-018): your face-down Sealing Rune against Claude's Battle Mage activation.
const sealingRune: Card = { id: "sealing_rune", name: "Sealing Rune", atk: 0, def: 0, type: "trap", effects: [{ trigger: "opp_effect", text: "vô hiệu hoá hiệu ứng đó." }] };
const mageLink = { player: 1 as const, card: card("battle_mage"), kind: "activate", trigger: "per_turn" };
const chainHome: PlayerView = {
	...claudeTurn,
	phase: "main1",
	me: { ...claudeTurn.me, spells: [{ card: sealingRune, equip_to: -1, face_down: true }, null, null], discard: [] },
	opponent: { ...claudeTurn.opponent, field: slots(unit("battle_mage", 2)), spells: [null, null, null] },
};
const chainWindowOpen: PlayerView = {
	...chainHome,
	actor: 0,
	chain: [mageLink],
	decision: {
		decider: 0,
		card: card("battle_mage"),
		trigger: "opp_effect",
		private: true,
		window: "chain",
		options: [
			{ id: "trap:0", label: "Sealing Rune" },
			{ id: "skip", label: "Bỏ qua" },
		],
	},
};
// The rune fired: Battle Mage's effect resolved as nothing, so you took no damage.
const chainNegated: PlayerView = {
	...chainHome,
	me: { ...chainHome.me, spells: [null, null, null], discard: [sealingRune] },
	opponent: { ...chainHome.opponent, field: slots({ ...unit("battle_mage", 2), activated: true }) },
};
const chainDialog = () => within(document.body).queryByRole("dialog", { name: "Phản hồi hiệu ứng" });

/**
 * Claude activates Battle Mage and you fire Sealing Rune (RUL-018): the chain strip shows Claude's link, the dialog
 * answers it, then the rune's link negates it and the log reads "Mắt 1 (Battle Mage) bị vô hiệu".
 */
export const SealingRuneNegates: Story = {
	play: async ({ canvasElement }) => {
		await connect(snapshot(chainHome, []));
		transport.emit({
			type: "entries",
			entries: [
				ev(80, { turn: 4, player: 1, type: "activate", card: card("battle_mage"), slot: 0 }),
				ev(81, { turn: 4, player: 1, type: "chain", card: card("battle_mage"), detail: "activate", trigger: "per_turn", link: 1 }),
				ev(82, { turn: 4, player: 0, type: "decision", card: card("battle_mage"), detail: "open", trigger: "opp_effect" }),
			],
		});
		transport.emit({ type: "state", view: chainWindowOpen, legal: legalFor(chainWindowOpen), decision_deadline: Date.now() + 45_000 });
		const open = await within(document.body).findByRole("dialog", { name: "Phản hồi hiệu ứng" }, { timeout: 4000 });
		await expect(open.querySelector("[data-chain-subtitle]")).toHaveTextContent("Battle Mage · Mỗi lượt (Claude)");
		await expect(canvasElement.querySelectorAll("[data-chain-link]")).toHaveLength(1);
		await expect(hint(canvasElement)).toHaveTextContent("Phản hồi hiệu ứng: chọn trong hộp thoại");
		await waitFor(() => expect(within(open).getByRole("button", { name: "Sealing Rune" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(plays()).toEqual(["choose:trap:0"]);

		step(
			[
				ev(83, { turn: 4, player: 0, type: "decision", card: card("battle_mage"), detail: "trap:0", trigger: "opp_effect", label: "Sealing Rune" }),
				ev(84, { turn: 4, player: 0, type: "trap", card: sealingRune, zone: "0" }),
				ev(85, { turn: 4, player: 0, type: "chain", card: sealingRune, detail: "trap", trigger: "opp_effect", link: 2 }),
				ev(86, { turn: 4, player: 1, type: "negate", card: card("battle_mage"), link: 1 }),
			],
			chainNegated,
			[],
		);
		await waitFor(() => expect(chainDialog()).toBeNull());
		const log = canvasElement.querySelector<HTMLElement>('[role="log"][aria-label="Log ván"]')!;
		await waitFor(() => expect(log).toHaveTextContent("Mắt 1 (Battle Mage) bị vô hiệu"), { timeout: 4000 });
		await expect(log).toHaveTextContent("Sealing Rune vào chuỗi (mắt 2)");
		await expect(canvasElement.querySelector("[data-chain-strip]")).toBeNull();
	},
};

// A chain window with only Bỏ qua (RUL-030: it opens whenever the opponent's hand is not empty).
const skipOnlyWindowOpen: PlayerView = {
	...chainWindowOpen,
	me: { ...chainWindowOpen.me, spells: [null, null, null] },
	decision: { ...chainWindowOpen.decision!, options: [{ id: "skip", label: "Bỏ qua" }] },
};

/**
 * Claude activates Battle Mage while you have nothing to answer with (RUL-030): the window offers only Bỏ qua. The server
 * answers it inside Claude's play, so a real state never holds it; this pins the UI fallback, which sends `choose:skip`
 * once and never shows the dialog. The window with a real option stays (`SealingRuneNegates`).
 */
export const SkipOnlyChainWindowAutoSkips: Story = {
	play: async () => {
		await connect(snapshot(chainHome, []));
		transport.emit({
			type: "entries",
			entries: [
				ev(80, { turn: 4, player: 1, type: "activate", card: card("battle_mage"), slot: 0 }),
				ev(81, { turn: 4, player: 1, type: "chain", card: card("battle_mage"), detail: "activate", trigger: "per_turn", link: 1 }),
				ev(82, { turn: 4, player: 0, type: "decision", card: card("battle_mage"), detail: "open", trigger: "opp_effect" }),
			],
		});
		transport.emit({ type: "state", view: skipOnlyWindowOpen, legal: legalFor(skipOnlyWindowOpen), decision_deadline: Date.now() + 45_000 });
		await waitFor(() => expect(plays()).toEqual(["choose:skip"]), { timeout: 4000 });
		await expect(chainDialog()).toBeNull();
	},
};

const englishTable = () => document.querySelector<HTMLElement>('main[aria-label="Duel table"]');

/** English: the lost-match notice. */
export const EnglishGone: Story = {
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(transport.ready()).toBe(true));
		for (let attempt = 0; attempt < 3; attempt++) {
			transport.link("lost");
			if (attempt < 2) transport.link("connecting");
		}
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Match no longer on the server")).toBeInTheDocument();
		await expect(canvas.getByText(/Could not connect to match m1/)).toBeInTheDocument();
		await expect(canvas.getByRole("button", { name: "Back to the start screen" })).toBeInTheDocument();
	},
};

/** English: the reconnecting banner and both confirms; a switch to vi rewrites the banner and the panel buttons. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(transport.ready()).toBe(true));
		transport.link("open");
		transport.emit(snapshot({ ...main1.view, can_concede: true }));
		await waitFor(() => expect(englishTable()).not.toBeNull());
		const canvas = within(canvasElement);
		transport.link("lost");
		transport.link("connecting");
		await expect(await canvas.findByText("Connection lost, reconnecting…")).toBeInTheDocument();
		transport.link("open");
		await waitFor(() => expect(canvas.queryByText("Connection lost, reconnecting…")).toBeNull());
		await userEvent.click(canvas.getByRole("button", { name: "New Match" }));
		const newMatch = await screen.findByRole("alertdialog", { name: "This match is not finished" });
		await expect(within(newMatch).getByRole("button", { name: "Abandon match" })).toBeInTheDocument();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
		await userEvent.click(canvas.getByRole("button", { name: "Concede" }));
		const concede = await screen.findByRole("alertdialog", { name: "Concede?" });
		await expect(within(concede).getByText("Claude will win this match. This cannot be undone.")).toBeInTheDocument();
		await expect(within(concede).getByRole("button", { name: "Concede" })).toBeInTheDocument();
		await userEvent.keyboard("{Escape}");
		await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvas.getByRole("button", { name: "Ván mới" })).toBeInTheDocument());
	},
};
