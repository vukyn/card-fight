import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, waitFor } from "storybook/test";
import type { Card, PlayerView, Scenario } from "@/types";
import { EFFECT_MS } from "@/consts";
import { card, SCENARIOS, withSlot } from "@/fixtures";
import type { BoardEffect } from "@/utils";
import { DuelTable, type DuelTableProps } from "@/components/duel";

function fromScenario(scenario: Scenario, view: PlayerView = scenario.view): DuelTableProps {
	return {
		view,
		legal: [],
		catalog: scenario.catalog,
		fieldSlots: 3,
		log: scenario.log,
		agent: scenario.agent,
		agentItems: scenario.agentItems,
		onRestart: fn(),
		onNewGame: fn(),
	};
}

const query = (selector: string) => document.querySelector<HTMLElement>(selector);

/** True while the element runs the named theme keyframes: an inline keyframe would be dropped silently. */
function runs(element: Element | null, keyframes: string): boolean {
	return !!element?.getAnimations().some((animation) => animation instanceof CSSAnimation && animation.animationName === keyframes);
}

/** The effect shows with its keyframes running, then goes away on its own (~350 ms). */
async function expectPlaysOnce(selector: string, keyframes: string) {
	await waitFor(() => expect(runs(query(selector), keyframes)).toBe(true));
	await waitFor(() => expect(query(selector)).toBeNull(), { timeout: 1000 });
}

/** Asserts no shaking or flying element appears while the arrow (static) is on screen. */
async function expectNoMotion() {
	await waitFor(() => expect(query('[data-effects-layer] [data-testid="replay-arrow"]')).not.toBeNull());
	await expect(document.querySelectorAll("[data-effects-layer] [data-effect]")).toHaveLength(0);
}

const battle = SCENARIOS.myBattle;

const meta = {
	title: "Duel/EffectsLayer",
	component: DuelTable,
	args: fromScenario(battle),
} satisfies Meta<typeof DuelTable>;

export default meta;
type Story = StoryObj<typeof meta>;

const HIT: BoardEffect[] = [
	{ kind: "hit", at: { row: "oppField", idx: 1 }, amount: 0 },
	{ kind: "hit", at: "hp-opp", amount: 3 },
];

/** A hit: the slot and the opponent's HP box shake; the HP box shows "-3" rising and fading. */
export const Hit: Story = {
	args: { effects: HIT },
	play: async () => {
		await waitFor(() => expect(query('[data-effect="hit"][data-at="oppField-1"]')).not.toBeNull());
		await expect(query('[data-effect="hit-amount"]')).toHaveTextContent("-3");
		await expect(runs(query('[data-effect="hit-amount"]'), "boardRise")).toBe(true);
		await expectPlaysOnce('[data-effect="hit"][data-at="hp-opp"]', "boardShake");
		await expect(query('[data-effect="hit-amount"]')).toBeNull();
	},
};

// After the destroy: the archer's slot is empty (nothing shifts) and it tops its graveyard.
const archerGone: PlayerView = {
	...battle.view,
	opponent: { ...battle.view.opponent, field: withSlot(battle.view.opponent.field, 1, null), discard: [card("archer")] },
};

/** A destroyed card: a copy flies from its slot to its owner's graveyard and fades. */
export const Destroy: Story = {
	args: { ...fromScenario(battle, archerGone), effects: [{ kind: "destroy", from: { row: "oppField", idx: 1 }, owner: "opponent", card: card("archer") }] },
	play: async () => {
		const flight = '[data-effect="destroy"][data-owner="opponent"]';
		await waitFor(() => expect(query(flight)).not.toBeNull());
		await expect(query(`${flight} [data-card="archer"]`)).not.toBeNull();
		// It heads for the opponent's graveyard, left of its field.
		await expect(parseFloat(query(flight)!.style.getPropertyValue("--fly-x"))).toBeLessThan(0);
		await expectPlaysOnce(flight, "boardFly");
	},
};

const drew: PlayerView = {
	...battle.view,
	me: { ...battle.view.me, hand: [...(battle.view.me.hand ?? []), card("archer")], hand_count: 4, deck_count: 23 },
	opponent: { ...battle.view.opponent, hand_count: 4, deck_count: 23 },
};

/** Draws: your card flies face up from your deck to your hand, Claude's face down to its hand. */
export const Draw: Story = {
	args: {
		...fromScenario(battle, drew),
		effects: [
			{ kind: "draw", owner: "me", card: card("archer") },
			{ kind: "draw", owner: "opponent" },
		],
	},
	play: async () => {
		// The drawn card sits hidden in your hand until its copy lands; the cards already there show.
		const hand = document.querySelectorAll<HTMLElement>('[data-region="hand"] [data-hand-idx]');
		const drawn = hand[hand.length - 1];
		await expect(drawn).toHaveAttribute("data-arriving", "true");
		await expect(getComputedStyle(drawn).opacity).toBe("0");
		await expect(runs(drawn, "boardLand")).toBe(true);
		await expect(hand[0]).not.toHaveAttribute("data-arriving");
		// Claude's counter counts its card only once that card has landed.
		const counter = () => query('[data-who="opponent"] [data-hand-count]')?.textContent;
		await expect(counter()).toContain("Tay: 3 lá");
		await waitFor(() => expect(counter()).toContain("Tay: 4 lá"), { timeout: 1500 });
		await waitFor(() => expect(query('[data-effect="draw"][data-owner="me"] [data-card="archer"]')).not.toBeNull());
		await expect(query('[data-effect="draw"][data-owner="opponent"] [data-testid="card-back"]')).not.toBeNull();
		await expect(query('[data-effect="draw"][data-owner="opponent"] [data-card]')).toBeNull();
		await expectPlaysOnce('[data-effect="draw"][data-owner="me"]', "boardFly");
		await expect(query('[data-effect="draw"]')).toBeNull();
	},
};

/** A heal: the opponent's HP box shows "+4" rising in green. */
export const HealRise: Story = {
	args: { effects: [{ kind: "heal", at: "hp-opp", amount: 4 }] },
	play: async () => {
		await waitFor(() => expect(query('[data-effect="heal-amount"][data-at="hp-opp"]')).toHaveTextContent("+4"));
		await expect(runs(query('[data-effect="heal-amount"]'), "boardRise")).toBe(true);
		await waitFor(() => expect(query('[data-effect="heal-amount"]')).toBeNull(), { timeout: 1000 });
	},
};

/** Reduced motion: the heal number still shows, fading in without rising. */
export const ReducedMotionHeal: Story = {
	args: { reducedMotion: true, effects: [{ kind: "heal", at: "hp-me", amount: 3 }] },
	play: async () => {
		await waitFor(() => expect(query('[data-effect="heal-amount"][data-at="hp-me"]')).toHaveTextContent("+3"));
		await expect(runs(query('[data-effect="heal-amount"]'), "fadeIn")).toBe(true);
		await expect(runs(query('[data-effect="heal-amount"]'), "boardRise")).toBe(false);
	},
};

/** Opening deal: six draws, alternating seats, leave the decks one after another, not together. */
export const OpeningDeal: Story = {
	args: {
		...fromScenario(battle, drew),
		effects: [
			{ kind: "draw", owner: "me", card: card("archer") },
			{ kind: "draw", owner: "opponent" },
			{ kind: "draw", owner: "me", card: card("archer") },
			{ kind: "draw", owner: "opponent" },
			{ kind: "draw", owner: "me", card: card("archer") },
			{ kind: "draw", owner: "opponent" },
		],
	},
	play: async () => {
		await waitFor(() => expect(document.querySelectorAll('[data-effect="draw"]')).toHaveLength(6));
		const delays = [...document.querySelectorAll<HTMLElement>('[data-effect="draw"]')].map((element) => parseFloat(getComputedStyle(element).animationDelay));
		await expect(delays).toEqual([...delays].sort((a, b) => a - b));
		await expect(new Set(delays).size).toBe(6);
		await waitFor(() => expect(runs(query('[data-effect="draw"]'), "boardFly")).toBe(true));
		await waitFor(() => expect(query('[data-effect="draw"]')).toBeNull(), { timeout: 3000 });
	},
};

/** Thu hồi: your card flies face up from its slot back to your hand. */
export const Return: Story = {
	args: { effects: [{ kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("knight") }] },
	play: async () => {
		await waitFor(() => expect(query('[data-effect="return"][data-owner="me"] [data-card="knight"]')).not.toBeNull());
		await expectPlaysOnce('[data-effect="return"]', "boardFly");
	},
};

const killDrawAndReturn: PlayerView = {
	...battle.view,
	// Hand after the step: [slime, Shadow Assassin (returned at 1), wolf pup, archer (kill draw)].
	me: { ...battle.view.me, hand: [card("slime"), card("shadow_assassin"), card("wolf_pup"), card("archer")], hand_count: 4 },
};

/**
 * One attack step: a kill draw (archer), then your Shadow Assassin returns at hand index 1, before the
 * drawn card. The draw shifts to index 3; each flight lands on its own card, both hidden until then.
 */
export const KillDrawThenReturn: Story = {
	args: {
		...fromScenario(battle, killDrawAndReturn),
		effects: [
			{ kind: "draw", owner: "me", card: card("archer") },
			{ kind: "return", owner: "me", from: { row: "myField", idx: 0 }, card: card("shadow_assassin"), handIdx: 1 },
		],
	},
	play: async () => {
		const at = (idx: number) => query(`[data-region="hand"] [data-hand-idx="${idx}"]`);
		await expect(at(3)).toHaveAttribute("data-arriving", "true");
		await expect(at(1)).toHaveAttribute("data-arriving", "true");
		await expect(at(0)).not.toHaveAttribute("data-arriving");
		await expect(at(2)).not.toHaveAttribute("data-arriving");
		await expect(getComputedStyle(at(1)!).opacity).toBe("0");
		await expect(getComputedStyle(at(3)!).opacity).toBe("0");
		// Each flight, frozen at the end of its run, sits over the hand card it arrives at.
		const centre = (element: Element) => {
			const box = element.getBoundingClientRect();
			return { x: box.left + box.width / 2, y: box.top + box.height / 2 };
		};
		const flightEnd = async (kind: "return" | "draw") => {
			await waitFor(() => expect(query(`[data-effect="${kind}"]`)).not.toBeNull());
			const flight = query(`[data-effect="${kind}"]`)!;
			const animation = flight.getAnimations({ subtree: true }).find((candidate) => candidate instanceof CSSAnimation && candidate.animationName === "boardFly")!;
			animation.pause();
			animation.currentTime = Number(animation.effect!.getComputedTiming().endTime) - 1;
			return centre(flight);
		};
		const near = (flight: { x: number; y: number }, idx: number) => {
			const target = centre(at(idx)!);
			expect(Math.abs(flight.x - target.x)).toBeLessThan(20);
			expect(Math.abs(flight.y - target.y)).toBeLessThan(20);
		};
		near(await flightEnd("return"), 1);
		near(await flightEnd("draw"), 3);
	},
};

/** Bất tử: Claude's unit used its last save in this step, so its slot's shield breaks and fades. */
export const Protect: Story = {
	args: {
		...fromScenario(battle, {
			...battle.view,
			opponent: {
				...battle.view.opponent,
				field: battle.view.opponent.field.map((unit, index) => (index === 0 && unit ? { ...unit, card: { ...unit.card, undying: 1 }, undying_used: 1 } : unit)),
			},
		}),
		effects: [{ kind: "protect", at: { row: "oppField", idx: 0 } }],
	},
	play: async () => {
		await waitFor(() => expect(runs(query('[data-region="oppField"] [data-zone="0"] [data-shield-breaking]'), "shieldBreak")).toBe(true));
		await expect(query('[data-region="oppField"] [data-zone="0"] [data-shield]')).toBeNull();
	},
};

/** A deck summon then its shuffle: the card flies to its slot, then the deck shuffles. */
export const DeckShuffle: Story = {
	args: {
		...fromScenario(battle),
		effects: [
			{ kind: "summon", owner: "opponent", to: { row: "oppField", idx: 2 }, card: card("knight") },
			{ kind: "shuffle", owner: "opponent" },
		],
	},
	play: async () => {
		await waitFor(() => expect(runs(query('[data-effect="shuffle"][data-owner="opponent"] [data-shuffle-half]'), "deckShuffle")).toBe(true));
		const delay = parseFloat(getComputedStyle(query("[data-shuffle-half]")!).animationDelay);
		await expect(delay).toBeGreaterThan(0);
		await waitFor(() => expect(query('[data-effect="shuffle"]')).toBeNull(), { timeout: 3000 });
	},
};

/** Reduced motion: the shuffle only fades a highlight in over the deck; nothing moves. */
export const ReducedMotionShuffle: Story = {
	args: { ...fromScenario(battle), reducedMotion: true, effects: [{ kind: "shuffle", owner: "me" }] },
	play: async () => {
		await waitFor(() => expect(runs(query('[data-effect="shuffle"][data-owner="me"]'), "fadeIn")).toBe(true));
		await expect(runs(query('[data-effect="shuffle"]'), "deckShuffle")).toBe(false);
		await waitFor(() => expect(query('[data-effect="shuffle"]')).toBeNull(), { timeout: 3000 });
	},
};

// After your summon: the knight left the middle of your hand for your free third slot.
const summoned: PlayerView = {
	...battle.view,
	me: {
		...battle.view.me,
		hand: [card("goblin_scout"), card("long_name_hero")],
		hand_count: 2,
		field: withSlot(battle.view.me.field, 2, { card: card("knight"), stance: "attack", summoned_turn: battle.view.turn, attacked: false, stance_changed: false }),
	},
};
const SUMMON: BoardEffect = { kind: "summon", owner: "me", to: { row: "myField", idx: 2 }, card: card("knight"), handIdx: 1, handCount: 3 };

/** Your summon: the card flies face up from its place in your hand to its slot, which fades in under it. */
export const Summon: Story = {
	args: { ...fromScenario(battle, summoned), effects: [SUMMON] },
	play: async () => {
		const flight = '[data-effect="summon"][data-owner="me"]';
		await waitFor(() => expect(query(`${flight} [data-card="knight"]`)).not.toBeNull());
		// It rises from the hand row (below the field) to the slot.
		await expect(parseFloat(query(flight)!.style.getPropertyValue("--fly-y"))).toBeLessThan(0);
		await expect(runs(query('[data-region="myField"] [data-zone="2"] [data-arriving]'), "boardLand")).toBe(true);
		// The slot stays hidden until the copy lands (80 % of the flight), so no card shows under a copy in flight.
		const landing = query('[data-region="myField"] [data-zone="2"] [data-arriving]')!
			.getAnimations()
			.find((animation) => animation instanceof CSSAnimation && animation.animationName === "boardLand");
		const hiddenUntil = Math.max(...(landing!.effect as KeyframeEffect).getKeyframes().filter((frame) => frame.opacity === "0").map((frame) => Number(frame.offset)));
		await expect(hiddenUntil).toBeGreaterThanOrEqual(0.8);
		await expectPlaysOnce(flight, "boardSummon");
	},
};

// After Claude's summon: an archer in its free third slot, one card fewer in its hand.
const opponentSummoned: PlayerView = {
	...battle.view,
	opponent: {
		...battle.view.opponent,
		hand_count: battle.view.opponent.hand_count - 1,
		field: withSlot(battle.view.opponent.field, 2, { card: card("archer"), stance: "attack", summoned_turn: battle.view.turn, attacked: false, stance_changed: false }),
	},
};

/** Claude's summon: face down while it flies from Claude's hand, face up only once it lands. */
export const OpponentSummon: Story = {
	args: { ...fromScenario(battle, opponentSummoned), effects: [{ kind: "summon", owner: "opponent", to: { row: "oppField", idx: 2 }, card: card("archer") }] },
	play: async () => {
		const flight = '[data-effect="summon"][data-owner="opponent"]';
		await waitFor(() => expect(query(`${flight} [data-testid="card-back"]`)).not.toBeNull());
		await expect(query(`${flight} [data-card]`)).toBeNull();
		await waitFor(() => expect(query(`${flight} [data-card="archer"]`)).not.toBeNull(), { timeout: 400 });
		await expect(query(`${flight} [data-testid="card-back"]`)).toBeNull();
		await waitFor(() => expect(query(flight)).toBeNull(), { timeout: 400 });
	},
};

/** Reduced motion: a summon flies nothing and its slot does not fade; the card is just there. */
export const ReducedMotionSummon: Story = {
	args: { ...fromScenario(battle, summoned), reducedMotion: true, effects: [SUMMON, { kind: "arrow", from: { row: "myField", idx: 0 }, to: "hp-opp" }] },
	play: async () => {
		await expectNoMotion();
		await expect(query("[data-arriving]")).toBeNull();
		await expect(query('[data-region="myField"] [data-zone="2"] [data-card="knight"]')).not.toBeNull();
	},
};

const ATTACK: BoardEffect[] = [
	{ kind: "arrow", from: { row: "myField", idx: 0 }, to: { row: "oppField", idx: 1 } },
	{ kind: "hit", at: { row: "oppField", idx: 1 }, amount: 0 },
];

/** Your own attack draws the same arrow as Claude's; it goes away after 1.5 s, like Claude's. */
export const PlayerAttackArrow: Story = {
	args: { effects: ATTACK },
	play: async () => {
		await waitFor(() => expect(query('[data-effects-layer] [data-testid="replay-arrow"] path[d^="M"]')).not.toBeNull());
		await expectPlaysOnce('[data-effect="hit"]', "boardShake");
		// The arrow outlives the shake, then leaves too.
		await expect(query('[data-effects-layer] [data-testid="replay-arrow"]')).not.toBeNull();
		await waitFor(() => expect(query('[data-effects-layer] [data-testid="replay-arrow"]')).toBeNull(), { timeout: 3000 });
	},
};

/** Reduced motion: the arrow still points, but nothing shakes or flies; the board just changes. */
export const ReducedMotion: Story = {
	args: {
		...fromScenario(battle, drew),
		reducedMotion: true,
		effects: [...ATTACK, ...HIT, { kind: "destroy", from: { row: "oppField", idx: 0 }, owner: "opponent", card: card("shield_bearer") }, { kind: "draw", owner: "me", card: card("archer") }],
	},
	play: expectNoMotion,
};

// Field spells (RUL-011): after your Iron Sword went on your first monster, from the middle of your hand, and Claude's
// Ancient Forest sits in its environment zone.
const sword = card("iron_sword");
const forest = card("ancient_forest");
const castDone: PlayerView = {
	...battle.view,
	me: { ...battle.view.me, hand: [card("goblin_scout"), card("long_name_hero")], hand_count: 2, spells: [null, { card: sword, equip_to: 0 }, null] },
	opponent: { ...battle.view.opponent, env: forest },
};
const SPELL_CASTS: BoardEffect[] = [
	{ kind: "cast", owner: "me", to: { row: "mySpells", idx: 1 }, card: sword, handIdx: 1, handCount: 3 },
	{ kind: "cast", owner: "opponent", to: { row: "oppEnv", idx: 0 }, card: forest },
];

/**
 * Field spells cast: your equip flies face up from its place in your hand down to its Phép/Bẫy zone, which fades in
 * under it; Claude's environment leaves its hand face down and turns face up as it lands in its environment zone.
 */
export const SpellCast: Story = {
	args: { ...fromScenario(battle, castDone), effects: SPELL_CASTS },
	play: async () => {
		const mine = '[data-effect="cast"][data-owner="me"]';
		await waitFor(() => expect(query(`${mine} [data-card="iron_sword"]`)).not.toBeNull());
		// The spell row sits under your monsters, nearer the hand than the field: still a flight up.
		await expect(parseFloat(query(mine)!.style.getPropertyValue("--fly-y"))).toBeLessThan(0);
		await expect(runs(query('[data-region="mySpells"] [data-spell-zone="1"]'), "boardLand")).toBe(true);
		const theirs = '[data-effect="cast"][data-owner="opponent"]';
		await expect(query(`${theirs} [data-card="ancient_forest"]`)).toBeNull();
		await waitFor(() => expect(query(`${theirs} [data-card="ancient_forest"]`)).not.toBeNull());
		await expectPlaysOnce(mine, "boardSummon");
	},
};

// After both sets: your Ancient Oath face down in zone 0, Claude's blank card in zone 2.
const oath = card("ancient_oath");
const setDone: PlayerView = {
	...battle.view,
	me: { ...battle.view.me, hand: [card("goblin_scout"), card("long_name_hero")], hand_count: 2, spells: [{ card: oath, equip_to: -1, face_down: true }, null, null] },
	opponent: { ...battle.view.opponent, spells: [null, null, { card: { type: "trap" } as Card, equip_to: -1, face_down: true }] },
};
const TRAP_SETS: BoardEffect[] = [
	{ kind: "set", owner: "me", to: { row: "mySpells", idx: 0 }, card: oath, faceDown: false, handIdx: 1, handCount: 3 },
	{ kind: "set", owner: "opponent", to: { row: "oppSpells", idx: 2 }, faceDown: true },
];

/**
 * Traps set: yours flies face up from your hand to its Phép/Bẫy zone (you know what you set); Claude's flies as a card
 * back the whole way and lands as the "Lá úp" strip, never showing a face.
 */
export const TrapSet: Story = {
	args: { ...fromScenario(battle, setDone), effects: TRAP_SETS },
	play: async () => {
		const mine = '[data-effect="set"][data-owner="me"]';
		await waitFor(() => expect(query(`${mine} [data-card="ancient_oath"]`)).not.toBeNull());
		await expect(runs(query('[data-region="mySpells"] [data-spell-zone="0"]'), "boardLand")).toBe(true);
		const theirs = '[data-effect="set"][data-owner="opponent"]';
		await waitFor(() => expect(query(theirs)).not.toBeNull());
		// Hold the element and read the flight's own clock: a wall-clock wait counted from when the query first
		// saw it overshoots the 350 ms flight whenever the play function starts late, and the flight is gone.
		const flight = query(theirs)!;
		const clock = flight.getAnimations()[0];
		await expect(flight).toHaveAttribute("data-face-down", "true");
		// Past the point where a cast turns face up (EFFECT_MS / 2), the set is still a back.
		await waitFor(() => expect(Number(clock.currentTime)).toBeGreaterThanOrEqual(EFFECT_MS * 0.75));
		await expect(flight.querySelector("[data-card]")).toBeNull();
		await expect(flight.querySelector('[data-testid="card-back"]')).not.toBeNull();
		await expect(query('[data-region="oppSpells"] [data-spell-zone="2"]')).toHaveTextContent("Phép 3, Lá úp");
	},
};

// After Gust: Claude's equip is gone from its zone 0 and tops its graveyard.
const swordGone: PlayerView = { ...battle.view, opponent: { ...battle.view.opponent, discard: [sword] } };
const SPELL_DESTROY: BoardEffect = { kind: "destroy", from: { row: "oppSpells", idx: 0 }, owner: "opponent", card: sword };

/** A spell destroyed: a copy flies from its Phép/Bẫy zone to its owner's graveyard, as a destroyed monster does. */
export const SpellDestroy: Story = {
	args: { ...fromScenario(battle, swordGone), effects: [SPELL_DESTROY] },
	play: async () => {
		const flight = '[data-effect="destroy"][data-owner="opponent"]';
		await waitFor(() => expect(query(`${flight} [data-card="iron_sword"]`)).not.toBeNull());
		// Claude's graveyard is left of its row.
		await expect(parseFloat(query(flight)!.style.getPropertyValue("--fly-x"))).toBeLessThan(0);
		await expectPlaysOnce(flight, "boardFly");
	},
};

/** Reduced motion: no spell flies; the zone a spell lands in fades a highlight in, the zone it leaves fades one out. */
export const ReducedMotionSpellZones: Story = {
	args: { ...fromScenario(battle, { ...castDone, opponent: { ...castDone.opponent, discard: [sword] } }), reducedMotion: true, effects: [SPELL_CASTS[0], SPELL_DESTROY] },
	play: async () => {
		await waitFor(() => expect(runs(query('[data-effect="zone-fade"][data-fade="in"][data-owner="me"]'), "fadeIn")).toBe(true));
		await expect(runs(query('[data-effect="zone-fade"][data-fade="out"][data-owner="opponent"]'), "fadeOut")).toBe(true);
		await expect(query('[data-effect="cast"]')).toBeNull();
		await expect(query('[data-effect="destroy"]')).toBeNull();
		await waitFor(() => expect(query('[data-effect="zone-fade"]')).toBeNull(), { timeout: 1000 });
	},
};
