import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fireEvent, fn, userEvent, waitFor, within } from "storybook/test";
import { CATALOG } from "@/fixtures/cards";
import { KEYWORDS } from "@/fixtures/keywords";
import { TAGS } from "@/fixtures/tags";
import { uiLangStory } from "@/fixtures";
import { PACK_BASE } from "@/fixtures/packs";
import type { PackPull } from "@/types";
import type { OpeningState } from "@/utils";
import { PackOpening } from "./PackOpening";

/** Reveal order as the server sends it: rarity low to high. Card 3 is a manga printing, card 4 legendary. */
const PULLS: PackPull[] = [
	{ id: "goblin_scout", printing: "normal", rarity: "common" },
	{ id: "wolf_pup", printing: "normal", rarity: "common" },
	{ id: "archer", printing: "normal", rarity: "rare" },
	{ id: "knight", printing: "manga", rarity: "epic" },
	{ id: "legendary_dragon", printing: "normal", rarity: "legendary" },
];

const state = (step: OpeningState["step"], flipped = PULLS.map(() => false), cursor = 0): OpeningState => ({
	step,
	pulls: step === "ready" || step === "tearing" ? [] : PULLS,
	flipped: step === "ready" || step === "tearing" ? [] : flipped,
	cursor,
});

/** A pulled Lễ vật card names its tag in the detail, by label and never by id. */
export const OverviewTag: Story = {
	args: {
		initialState: state("overview", PULLS.map(() => true)),
		tags: TAGS,
		catalog: { ...CATALOG, goblin_scout: { ...CATALOG.goblin_scout, tags: ["offering"] } },
	},
	play: async ({ canvasElement }) => {
		const line = await waitFor(() => {
			const found = canvasElement.querySelector('[data-part="detail"] [data-tags]');
			expect(found).not.toBeNull();
			return found as HTMLElement;
		});
		await expect(line).toHaveTextContent("Nhóm: Lễ vật");
	},
};

/** Without the tag catalogue the detail skips the line instead of printing the id. */
export const OverviewTagWithoutCatalogue: Story = {
	args: {
		initialState: state("overview", PULLS.map(() => true)),
		catalog: { ...CATALOG, goblin_scout: { ...CATALOG.goblin_scout, tags: ["offering"] } },
	},
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(canvasElement.querySelector('[data-part="detail"]')).toBeVisible(), { timeout: 4000 });
		await expect(canvasElement.querySelector("[data-tags]")).toBeNull();
	},
};

const onBack = fn();
const open = fn(async (id: string) => {
	void id;
	return PULLS;
});

/** A fake open that never answers: the story stays in the tear. */
const pending = () =>
	fn((id: string) => {
		void id;
		return new Promise<PackPull[]>(() => undefined);
	});

const meta = {
	title: "Shop/PackOpening",
	component: PackOpening,
	args: { pack: PACK_BASE, catalog: CATALOG, keywords: KEYWORDS, onBack, open },
	beforeEach: () => {
		onBack.mockClear();
		open.mockClear();
	},
} satisfies Meta<typeof PackOpening>;

export default meta;
type Story = StoryObj<typeof meta>;

/** True while the element (or, with `subtree`, anything inside it) runs the named theme keyframes. */
function runs(element: Element | null, keyframes: string, subtree = false): boolean {
	return !!element?.getAnimations({ subtree }).some((animation) => animation instanceof CSSAnimation && animation.animationName === keyframes);
}

const cardAt = (root: HTMLElement, index: number) => root.querySelector<HTMLElement>(`[data-card-index="${index}"]`);
const part = (root: Element | null, name: string) => root?.querySelector<HTMLElement>(`[data-part="${name}"]`) ?? null;
const step = (root: HTMLElement) => root.querySelector("main")?.getAttribute("data-step");

/** Step 1: the pack zooms to the centre. Esc goes back to the shop. */
export const Ready: Story = {
	args: { initialState: state("ready") },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const pack = canvas.getByRole("button", { name: /^Xé gói: .*Gói Khởi Đầu$/ });
		await waitFor(() => expect(runs(pack, "packZoom")).toBe(true));
		await expect(canvas.getByRole("button", { name: "Về shop" })).toBeVisible();
		await expect(open).not.toHaveBeenCalled();
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** A pointer dragged 40px or more across the pack tears it; a shorter wiggle does not. */
export const DragToTear: Story = {
	args: { initialState: state("ready"), open: pending() },
	play: async ({ canvasElement, args }) => {
		const pack = within(canvasElement).getByRole("button", { name: /^Xé gói: .*Gói Khởi Đầu$/ });
		fireEvent.pointerDown(pack, { clientX: 100, clientY: 100 });
		fireEvent.pointerMove(pack, { clientX: 120, clientY: 100 });
		await expect(step(canvasElement)).toBe("ready");
		fireEvent.pointerMove(pack, { clientX: 145, clientY: 100 });
		await waitFor(() => expect(step(canvasElement)).toBe("tearing"));
		await expect(args.open).toHaveBeenCalledTimes(1);
	},
};

/** Step 2: the two halves split while the server answers; the open fires once. */
export const Tearing: Story = {
	args: { initialState: state("tearing"), open: pending() },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("status")).toHaveTextContent("Đang xé gói");
		await waitFor(() => expect(runs(part(canvasElement, "tear-left"), "packTear")).toBe(true));
		await expect(runs(part(canvasElement, "tear-right"), "packTear")).toBe(true);
		await expect(args.open).toHaveBeenCalledTimes(1);
		await expect(args.open).toHaveBeenCalledWith("base");
	},
};

/** Step 3: the cards fly out face down, one after another, then the reveal starts on its own. */
export const Dealing: Story = {
	args: { initialState: state("dealing") },
	play: async ({ canvasElement }) => {
		await expect(step(canvasElement)).toBe("dealing");
		await waitFor(() => expect(runs(cardAt(canvasElement, 4), "cardDeal")).toBe(true));
		await expect(canvasElement.querySelectorAll('[data-flipped="false"]')).toHaveLength(5);
		await waitFor(() => expect(step(canvasElement)).toBe("revealing"), { timeout: 3000 });
	},
};

/** Steps 4–5: backs glow in their rarity's colour; Space or Enter flips the next card, arrows + Enter the highlighted one. */
export const Revealing: Story = {
	args: { initialState: state("revealing") },
	play: async ({ canvasElement }) => {
		const legendaryBack = part(cardAt(canvasElement, 4), "back");
		await waitFor(() => expect(runs(legendaryBack, "rarityGlow")).toBe(true));
		// The glow is the legendary gem's colour (the RarityMark token).
		const gem = getComputedStyle(document.documentElement).getPropertyValue("--chakra-colors-rarity-legendary").trim();
		await expect(getComputedStyle(legendaryBack!).getPropertyValue("--glow").trim()).toBe(gem);

		await userEvent.keyboard(" ");
		await expect(cardAt(canvasElement, 0)).toHaveAttribute("data-flipped", "true");
		await waitFor(() => expect(runs(part(cardAt(canvasElement, 0), "flip"), "cardFlip")).toBe(true));
		await expect(cardAt(canvasElement, 0)).toHaveAccessibleName(/Goblin Scout/);

		// Enter again flips the next card: the cursor card (card 0) is already face up.
		await userEvent.keyboard("{Enter}");
		await expect(cardAt(canvasElement, 1)).toHaveAttribute("data-flipped", "true");
		await expect(cardAt(canvasElement, 2)).toHaveAttribute("data-flipped", "false");

		await userEvent.keyboard("{ArrowRight}");
		await expect(cardAt(canvasElement, 2)).toHaveAttribute("data-cursor", "true");
		await userEvent.keyboard("{Enter}");
		await expect(cardAt(canvasElement, 2)).toHaveAttribute("data-flipped", "true");
		await expect(cardAt(canvasElement, 3)).toHaveAttribute("data-flipped", "false");

		// A click flips that card too; clicking a face-up card again changes nothing.
		await userEvent.click(cardAt(canvasElement, 3)!);
		await expect(cardAt(canvasElement, 3)).toHaveAttribute("data-flipped", "true");
		await userEvent.click(cardAt(canvasElement, 3)!);
		await expect(cardAt(canvasElement, 4)).toHaveAttribute("data-flipped", "false");
		await expect(step(canvasElement)).toBe("revealing");
		// Esc does not leave mid-reveal.
		await userEvent.keyboard("{Escape}");
		await expect(onBack).not.toHaveBeenCalled();
	},
};

/**
 * A legendary gets its own beat: it shakes, then flashes, then turns. The overview's detail stays
 * hidden until that beat has played, so it never shows the card before the reveal does.
 */
export const LegendaryFlip: Story = {
	args: { initialState: state("revealing", [true, true, true, true, false], 4) },
	play: async ({ canvasElement }) => {
		await userEvent.keyboard("{Enter}");
		const beat = part(cardAt(canvasElement, 4), "beat");
		await waitFor(() => expect(runs(beat, "legendaryShake")).toBe(true));
		await expect(runs(part(cardAt(canvasElement, 4), "burst"), "flashBurst")).toBe(true);
		await expect(runs(part(cardAt(canvasElement, 4), "flip"), "cardFlip")).toBe(true);
		await waitFor(() => expect(step(canvasElement)).toBe("overview"));
		const detail = canvasElement.querySelector<HTMLElement>('[data-part="detail"]')!;
		await expect(detail).not.toBeVisible();
		await expect(runs(beat, "legendaryShake")).toBe(true);
		await waitFor(() => expect(detail).toBeVisible(), { timeout: 4000 });
		// By the time the detail shows, the card has finished turning.
		const flip = part(cardAt(canvasElement, 4), "flip")!
			.getAnimations()
			.find((animation) => animation instanceof CSSAnimation && animation.animationName === "cardFlip");
		await expect(flip?.playState).toBe("finished");
		await expect(detail.querySelector("[data-collector]")).toHaveTextContent("Huyền thoại");
	},
};

/** A special printing (here manga) flashes once as it turns face up; a normal one does not. */
export const SpecialPrintingFlip: Story = {
	args: { initialState: state("revealing", [true, true, true, false, false], 3) },
	play: async ({ canvasElement }) => {
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(runs(part(cardAt(canvasElement, 3), "printing-flash"), "printingFlash")).toBe(true));
		await expect(cardAt(canvasElement, 3)).toHaveAccessibleName(/Manga/);
		await expect(part(cardAt(canvasElement, 0), "printing-flash")).toBeNull();
	},
};

/** `Lật hết` turns every remaining card, in order, and moves on to the overview. */
export const FlipAllButton: Story = {
	args: { initialState: state("revealing", [true, false, false, false, false]) },
	play: async ({ canvasElement }) => {
		await userEvent.click(within(canvasElement).getByRole("button", { name: "Lật hết" }));
		await expect(canvasElement.querySelectorAll('[data-flipped="true"]')).toHaveLength(5);
		await expect(step(canvasElement)).toBe("overview");
		// The cards it turned flip one after another, in order: each waits a little longer than the one before.
		const delay = (index: number) =>
			part(cardAt(canvasElement, index), "flip")
				?.getAnimations()
				.find((animation) => animation instanceof CSSAnimation && animation.animationName === "cardFlip")
				?.effect?.getTiming().delay;
		await waitFor(() => expect(delay(1)).toBe(0));
		await expect(Number(delay(2))).toBeGreaterThan(0);
		await expect(Number(delay(3))).toBeGreaterThan(Number(delay(2)));
	},
};

/**
 * Step 7: the cards settle into a grid of 3 per row and the detail always shows the highlighted
 * card, with no key to press. ←/→ step through the cards, ↑/↓ change row, a click moves the
 * cursor too; Esc leaves.
 */
export const Overview: Story = {
	args: { initialState: state("overview", PULLS.map(() => true)) },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("group", { name: "Các lá trong gói" })).toHaveAttribute("data-layout", "grid");
		await waitFor(() => expect(runs(cardAt(canvasElement, 0), "overviewSettle")).toBe(true));
		await expect(canvasElement.querySelector("[data-collector]")).toHaveTextContent("BAS-001 · Thường · Thường");
		// The pulled Goblin Scout carries its effect text into the detail.
		await expect(canvas.getAllByText("rút 1 lá.").length).toBeGreaterThan(0);
		await userEvent.keyboard("{ArrowRight}");
		await expect(canvasElement.querySelector("[data-collector]")).toHaveTextContent("BAS-003");
		await userEvent.click(cardAt(canvasElement, 3)!);
		await expect(canvasElement.querySelector("[data-collector]")).toHaveTextContent("Sử thi · Manga");
		await expect(cardAt(canvasElement, 3)).toHaveAttribute("data-cursor", "true");

		// ↑ from the second row's first card goes to the card above it; ↓ comes back.
		await userEvent.keyboard("{ArrowUp}");
		await expect(cardAt(canvasElement, 0)).toHaveAttribute("data-cursor", "true");
		await expect(canvasElement.querySelector("[data-collector]")).toHaveTextContent("BAS-001");
		await userEvent.keyboard("{ArrowUp}");
		await expect(cardAt(canvasElement, 0)).toHaveAttribute("data-cursor", "true");
		await userEvent.keyboard("{ArrowRight}{ArrowRight}{ArrowDown}");
		// Below the third column there is no card: the cursor lands on the last one.
		await expect(cardAt(canvasElement, 4)).toHaveAttribute("data-cursor", "true");
		await expect(canvasElement.querySelector("[data-collector]")).toHaveTextContent("Huyền thoại");

		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** The overview detail of a pulled Goblin Scout names its trigger: a Xuống mộ keyword before the body. */
export const OverviewKeyword: Story = {
	args: { initialState: state("overview", PULLS.map(() => true)) },
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(runs(cardAt(canvasElement, 0), "overviewSettle")).toBe(true));
		const chip = await waitFor(() => {
			const found = canvasElement.querySelector('[data-keyword="graveyard"]');
			expect(found).not.toBeNull();
			return found as HTMLElement;
		});
		await expect(chip).toHaveTextContent("Xuống mộ:");
	},
};

/** A pulled card that taunts and costs something carries both from the catalogue into the detail. */
export const OverviewTaunt: Story = {
	args: {
		catalog: { ...CATALOG, goblin_scout: { ...CATALOG.goblin_scout, taunt: true, cost: { sacrifice: 1 }, self_destruct: ["after_attack"] } },
		initialState: state("overview", PULLS.map(() => true)),
	},
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(runs(cardAt(canvasElement, 0), "overviewSettle")).toBe(true));
		const rules = await waitFor(() => {
			const found = canvasElement.querySelector("[data-rules]");
			expect(found).not.toBeNull();
			return found as HTMLElement;
		});
		await expect(rules).toHaveTextContent(/^Hiến tế \(1\) · Khiêu khích · Tự huỷ: sau khi đánh/);
	},
};

/** A pulled equip or environment spell shows its rules text (`text`, it has no effects) on the face and in the detail. */
export const OverviewFieldSpellText: Story = {
	args: {
		initialState: {
			step: "overview",
			pulls: [
				{ id: "iron_sword", printing: "normal", rarity: "common" },
				{ id: "ancient_forest", printing: "normal", rarity: "rare" },
			],
			flipped: [true, true],
			cursor: 0,
		},
	},
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(runs(cardAt(canvasElement, 0), "overviewSettle")).toBe(true));
		const rulesText = () => Array.from(canvasElement.querySelectorAll("[data-rules]"), (node) => node.textContent ?? "").join("\n");
		// The detail follows the cursor: Iron Sword first, then Ancient Forest after one step.
		await waitFor(() => expect(rulesText()).toContain("Quái được trang bị +2 ATK."));
		await userEvent.keyboard("{ArrowRight}");
		await waitFor(() => expect(rulesText()).toContain("Mọi quái Phe Rừng trên sân +1 ATK."));
	},
};

/** Step 8: `Mở tiếp` brings a new pack flying in, ready to tear. */
export const NextPack: Story = {
	args: { initialState: state("overview", PULLS.map(() => true)) },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(canvas.getByRole("button", { name: "Mở tiếp" }));
		const pack = canvas.getByRole("button", { name: /^Xé gói: .*Gói Khởi Đầu$/ });
		await waitFor(() => expect(runs(pack, "packFlyIn")).toBe(true));
		await expect(step(canvasElement)).toBe("ready");
	},
};

/** Enter is `Mở tiếp` in the overview, but not while the grid is still settling. */
export const NextPackByEnter: Story = {
	args: { initialState: state("revealing", [true, true, true, true, false], 4) },
	play: async ({ canvasElement }) => {
		// Enter flips the last card (the legendary beat), then a second Enter right as the overview
		// arrives must not skip it.
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(step(canvasElement)).toBe("overview"), { timeout: 4000 });
		await userEvent.keyboard("{Enter}");
		await expect(step(canvasElement)).toBe("overview");
		// Once the reveal has played and the grid has settled (the detail shows), Enter opens the next pack.
		await waitFor(() => expect(canvasElement.querySelector('[data-part="detail"]')).toBeVisible(), { timeout: 4000 });
		await userEvent.keyboard("{Enter}");
		await waitFor(() => expect(step(canvasElement)).toBe("ready"));
	},
};

/**
 * COL-007: with packs priced, a wallet that cannot pay another pack disables "Mở tiếp" and says
 * why; Enter in the overview does nothing (it would only buy a 402). Back to the shop still works.
 */
export const NextPackUnaffordable: Story = {
	args: { initialState: state("overview", PULLS.map(() => true)), canOpenAgain: false },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const next = await canvas.findByRole("button", { name: "Mở tiếp" });
		await expect(next).toBeDisabled();
		await expect(canvas.getByText("Không đủ vàng để mở tiếp")).toBeVisible();
		await waitFor(() => expect(canvasElement.querySelector('[data-part="detail"]')).toBeVisible(), { timeout: 4000 });
		await userEvent.keyboard("{Enter}");
		await new Promise((resolve) => setTimeout(resolve, 150));
		await expect(step(canvasElement)).toBe("overview");
		await expect(args.open).not.toHaveBeenCalled();
		await userEvent.keyboard("{Escape}");
		await expect(args.onBack).toHaveBeenCalled();
	},
};

/** Review Focus 2: a double Enter (even two presses before React re-renders) opens the pack once. */
export const TearOnce: Story = {
	args: { initialState: state("ready") },
	play: async ({ canvasElement, args }) => {
		window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter" }));
		window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter" }));
		await userEvent.keyboard("{Enter}");
		// The tear plays 700 ms before the deal: wait well past it.
		await waitFor(() => expect(step(canvasElement)).toBe("dealing"), { timeout: 3000 });
		await expect(args.open).toHaveBeenCalledTimes(1);
	},
};

/** Review Focus 5: a failed open is never stuck mid-tear; `Thử lại` tries again, `Về shop` and Esc leave. */
export const OpenFails: Story = {
	args: { initialState: state("ready"), open: fn((id: string) => {
		void id;
		return Promise.reject<PackPull[]>(new Error("Máy chủ bận"));
	}) },
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		await expect(await canvas.findByRole("alert", undefined, { timeout: 3000 })).toHaveTextContent("Máy chủ bận");
		await waitFor(() => expect(canvas.getByRole("button", { name: "Thử lại" })).toHaveFocus());
		await expect(canvas.getByRole("button", { name: "Về shop" })).toBeVisible();
		await userEvent.click(canvas.getByRole("button", { name: "Thử lại" }));
		await expect(step(canvasElement)).toBe("tearing");
		await canvas.findByRole("alert", undefined, { timeout: 3000 });
		await expect(args.open).toHaveBeenCalledTimes(2);
		await userEvent.keyboard("{Escape}");
		await expect(onBack).toHaveBeenCalledTimes(1);
	},
};

/** True when nothing on the page runs a keyframe other than `fadeIn`. */
const onlyFades = () =>
	document
		.getAnimations()
		.filter((animation) => animation instanceof CSSAnimation)
		.every((animation) => (animation as CSSAnimation).animationName === "fadeIn");

/**
 * Under reduced motion every keyframe above becomes `fadeIn`, and the steps keep their order. The
 * pulls hold no foil: the foil sheen is parked by its own CSS media rule (CardFace's
 * ReducedMotionFoil checks it), which the headless browser does not trigger.
 */
export const ReducedMotion: Story = {
	beforeEach: () => {
		const original = window.matchMedia;
		window.matchMedia = ((query: string) => ({
			matches: query.includes("reduce"),
			media: query,
			addEventListener: () => undefined,
			removeEventListener: () => undefined,
			addListener: () => undefined,
			removeListener: () => undefined,
		})) as unknown as typeof window.matchMedia;
		return () => {
			window.matchMedia = original;
		};
	},
	args: { initialState: state("ready") },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const pack = canvas.getByRole("button", { name: /^Xé gói: .*Gói Khởi Đầu$/ });
		await waitFor(() => expect(runs(pack, "fadeIn")).toBe(true));
		await expect(onlyFades()).toBe(true);

		await userEvent.keyboard("{Enter}");
		await expect(step(canvasElement)).toBe("tearing");
		await expect(onlyFades()).toBe(true);

		await waitFor(() => expect(step(canvasElement)).toBe("dealing"));
		await expect(onlyFades()).toBe(true);
		await waitFor(() => expect(step(canvasElement)).toBe("revealing"));
		await expect(onlyFades()).toBe(true);

		// The legendary and the manga card flip without a shake or a flash.
		await userEvent.keyboard("a");
		await expect(step(canvasElement)).toBe("overview");
		await expect(part(canvasElement, "burst")).toBeNull();
		await expect(part(canvasElement, "printing-flash")).toBeNull();
		await expect(onlyFades()).toBe(true);
		await userEvent.click(canvas.getByRole("button", { name: "Mở tiếp" }));
		await expect(onlyFades()).toBe(true);
	},
};

/** Review Focus 5: an answer without cards (a malformed body) is an error with `Thử lại`, never a stuck tear. */
export const MalformedOpen: Story = {
	args: {
		initialState: state("ready"),
		open: fn((id: string) => {
			void id;
			return Promise.resolve(undefined as unknown as PackPull[]);
		}),
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.keyboard("{Enter}");
		await expect(await canvas.findByRole("alert", undefined, { timeout: 3000 })).toHaveTextContent("dữ liệu không hợp lệ");
		await expect(canvas.getByRole("button", { name: "Thử lại" })).toBeVisible();
	},
};

/** The reveal step in English: the button, the key hints and the card labels. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	args: { initialState: state("revealing", [true, false, false, false, false]) },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("button", { name: "Flip all" })).toBeVisible();
		await expect(canvas.getByText(/flip the selected card/)).toBeVisible();
		await expect(canvas.getByRole("group", { name: "Cards in the pack" })).toBeVisible();
		await expect(canvas.queryByText(/Lật/)).toBeNull();
	},
};
