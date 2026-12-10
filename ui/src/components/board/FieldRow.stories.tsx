import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex, Stack, Text } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import type { Stance, Unit } from "@/types";
import { card, CATALOG, uiLangStory } from "@/fixtures";
import { updateSettings } from "@/hooks/useSettings";
import { FieldRow, PileZone } from "@/components/board";
import { cardArt } from "@/utils";

function unit(id: string, stance: Stance): Unit {
	return { card: card(id), stance, summoned_turn: 1, attacked: false, stance_changed: false };
}

function overlaps(a: DOMRect, b: DOMRect): boolean {
	return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
}

/** Every card stays inside its own slot and no two slots touch. */
async function expectNoOverlap(root: HTMLElement) {
	const zones = [...root.querySelectorAll<HTMLElement>("[data-zone]")];
	const boxes = zones.map((zone) => zone.getBoundingClientRect());
	for (let i = 0; i < boxes.length; i++) {
		for (let j = i + 1; j < boxes.length; j++) await expect(overlaps(boxes[i], boxes[j])).toBe(false);
	}
	zones.forEach((zone, i) => {
		const face = zone.querySelector<HTMLElement>("[data-card]");
		if (!face) return;
		const box = face.getBoundingClientRect();
		expect(box.left).toBeGreaterThanOrEqual(boxes[i].left);
		expect(box.right).toBeLessThanOrEqual(boxes[i].right);
		expect(box.top).toBeGreaterThanOrEqual(boxes[i].top);
		expect(box.bottom).toBeLessThanOrEqual(boxes[i].bottom);
	});
}

const meta = {
	title: "Board/FieldRow",
	component: FieldRow,
	args: { units: [], slots: 3, owner: "me", catalog: CATALOG },
	render: (args) => (
		<Flex p="8" justify="center">
			<FieldRow {...args} />
		</Flex>
	),
} satisfies Meta<typeof FieldRow>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getAllByRole("listitem")).toHaveLength(3);
		await expect(canvas.getByText("Ô 1, trống")).toBeInTheDocument();
	},
};

export const Mixed: Story = {
	args: { units: [unit("wolf_pup", "attack"), unit("stone_golem", "defense")] },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Ô 2, Stone Golem, ATK 2 DEF 6, phòng thủ")).toBeInTheDocument();
		await expect(canvas.getByText("Ô 3, trống")).toBeInTheDocument();
		await expectNoOverlap(canvasElement);
	},
};

/** Counters draw as small pills clear of the ATK/DEF stats, on one row, and the slot's name lists them. */
export const Counters: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), counters: [{ kind: "good", label: "Thiện", count: 1 }, { kind: "evil", label: "Ác", count: 2 }] },
			{ ...unit("wolf_pup", "defense"), counters: [{ kind: "growth", label: "Trưởng thành", count: 2 }] },
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const first = canvasElement.querySelector<HTMLElement>('[data-zone="0"]')!;
		await expect(within(first).getByText("Thiện 1")).toBeInTheDocument();
		await expect(within(first).getByText("Ác 2")).toBeInTheDocument();
		await expect(canvas.getByText(/Ô 1, Knight.*Thiện 1, Ác 2/)).toBeInTheDocument();
		const pills = [...first.querySelectorAll<HTMLElement>("[data-counter]")].map((pill) => Math.round(pill.getBoundingClientRect().top));
		await expect(new Set(pills).size).toBe(1);
		await expect(canvasElement.querySelector('[data-zone="2"] [data-counters]')).toBeNull();
		await expectNoOverlap(canvasElement);
		// The pills never cover the ATK/DEF stats, in either stance.
		for (const index of [0, 1]) {
			const zone = canvasElement.querySelector<HTMLElement>(`[data-zone="${index}"]`)!;
			const pillBox = zone.querySelector<HTMLElement>("[data-counters]")!.getBoundingClientRect();
			const stats = zone.querySelector<HTMLElement>("[data-atk-value]")!.parentElement!.parentElement!.getBoundingClientRect();
			await expect(overlaps(pillBox, stats)).toBe(false);
		}
	},
};

/** Extra attacks draw as a "+N lượt đánh" pill in the counter row, clear of ATK/DEF, in either stance; with counters it stays one row. */
export const ExtraAttacks: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), extra_attacks: 1 },
			{ ...unit("wolf_pup", "defense"), extra_attacks: 2, counters: [{ kind: "evil", label: "Ác", count: 1 }] },
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("+1 lượt đánh")).toBeInTheDocument();
		await expect(canvas.getByText("+2 lượt đánh")).toBeInTheDocument();
		await expect(canvas.getByText(/Ô 1, Knight.*\+1 lượt đánh/)).toBeInTheDocument();
		await expectNoOverlap(canvasElement);
		for (const index of [0, 1]) {
			const zone = canvasElement.querySelector<HTMLElement>(`[data-zone="${index}"]`)!;
			const pillBox = zone.querySelector<HTMLElement>("[data-counters]")!.getBoundingClientRect();
			const stats = zone.querySelector<HTMLElement>("[data-atk-value]")!.parentElement!.parentElement!.getBoundingClientRect();
			await expect(overlaps(pillBox, stats)).toBe(false);
		}
		// Counters and the extra-attack pill share one row.
		const tops = [...canvasElement.querySelectorAll<HTMLElement>('[data-zone="1"] [data-counter], [data-zone="1"] [data-extra-attacks]')].map((pill) => Math.round(pill.getBoundingClientRect().top));
		await expect(tops).toHaveLength(2);
		await expect(new Set(tops).size).toBe(1);
	},
};

/** A whole side under a continuous spell's lock (RUL-015, EFX-046): every unit shows "Bị trói", and its name says why. */
export const SideLocked: Story = {
	args: {
		units: [unit("knight", "attack"), null, { ...unit("wolf_pup", "defense"), counters: [{ kind: "evil", label: "Ác", count: 1 }] }],
		sideLock: "Bị trói: không tấn công được khi Forest Labyrinth còn trên sân",
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-attack-locked]")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 1, Knight.*Bị trói: không tấn công được khi Forest Labyrinth còn trên sân/)).toBeInTheDocument();
		await expect(canvas.getByText(/Ô 3, Wolf Pup.*khi Forest Labyrinth còn trên sân/)).toBeInTheDocument();
		await expectNoOverlap(canvasElement);
	},
};

/** A unit under Binding Roots' attack lock (EFX-046) shows a "Bị trói" pill in the counter row; its name says it too. */
export const AttackLocked: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), attack_locked: true },
			{ ...unit("wolf_pup", "defense"), attack_locked: true, counters: [{ kind: "evil", label: "Ác", count: 1 }] },
			unit("archer", "attack"),
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-attack-locked]")).toHaveLength(2);
		await expect(canvas.getAllByText("Bị trói")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 1, Knight.*Không tấn công được cho đến khi lượt của chủ nó kết thúc/)).toBeInTheDocument();
		await expect(canvas.queryByText(/Ô 3, Archer.*Không tấn công được/)).toBeNull();
		await expectNoOverlap(canvasElement);
	},
};

/**
 * EFX-068: the other side's Golden Headband on slot 1 (its zone 1 badge, from `otherSpells`): a red "−2" pill,
 * ATK floored at 0 on a 1-ATK unit in slot 2, and the equip lock with its condition in the accessible name.
 */
export const OpponentEquip: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), atk_aura: -2, attack_locked: true, attack_lock_while: { name: "Tang Sanzang" } },
			{ ...unit("wolf_pup", "attack"), atk_aura: -card("wolf_pup").atk },
			unit("archer", "attack"),
		],
		otherSpells: [
			{ card: { id: "golden_headband", name: "Golden Headband", atk: 0, def: 0, type: "spell", spell: "equip", equip: { atk: -2, opponent: true } }, equip_to: 0, equip_opp: true },
			{ card: { id: "golden_headband", name: "Golden Headband", atk: 0, def: 0, type: "spell", spell: "equip", equip: { atk: -2, opponent: true } }, equip_to: 1, equip_opp: true },
			null,
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-malus]")).toHaveLength(2);
		await expect(canvas.getAllByText("−2")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 2, Wolf Pup, ATK 0, trừ 2 ATK/)).toBeInTheDocument();
		await expect(canvas.getByText(/Ô 1, Knight.*trừ 2 ATK.*khi chủ lá trang bị còn Tang Sanzang trên sân.*Golden Headband \(của bên kia\)/)).toBeInTheDocument();
		await expect(canvasElement.querySelectorAll("[data-equip-mark]")).toHaveLength(2);
		await expect(canvas.queryByText(/Ô 3, Archer.*Trang bị/)).toBeNull();
		await expectNoOverlap(canvasElement);
	},
};

/** RUL-022: a merged slot shows the second card's edge behind the top, a "Khắc nhập" pill and says it to a screen reader. */
export const MergedSlot: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), material: card("archer"), atk_aura: card("archer").atk, def_aura: card("archer").def },
			{ ...unit("wolf_pup", "defense"), material: card("archer"), counters: [{ kind: "good", label: "Thiện", count: 1 }] },
			unit("archer", "attack"),
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-merged]")).toHaveLength(2);
		await expect(canvasElement.querySelectorAll("[data-material]")).toHaveLength(2);
		await expect(canvas.getAllByText("Khắc nhập")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 1, Knight.*Khắc nhập: nguyên liệu Archer/)).toBeInTheDocument();
		await expect(canvas.queryByText(/Ô 3, Archer.*Khắc nhập/)).toBeNull();
		await expect(canvasElement.querySelector('[data-zone="2"] [data-material]')).toBeNull();
	},
};

/** RUL-021: a unit the other player owns (Trọng Thủy) says so with a pill and to a screen reader, on either side. */
export const ForeignUnit: Story = {
	args: {
		units: [{ ...unit("knight", "attack"), foreign: true }, unit("archer", "attack")],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-foreign]")).toHaveLength(1);
		await expect(canvas.getByText("Của đối thủ")).toBeInTheDocument();
		await expect(canvas.getByText(/Ô 1, Knight.*Của đối thủ: lá bài thuộc về đối thủ, bạn điều khiển/)).toBeInTheDocument();
		await expect(canvasElement.querySelector('[data-zone="1"] [data-foreign]')).toBeNull();
	},
};

/** RUL-021: on the opponent's row the same unit reads "Của bạn" (you own it, they control it). */
export const ForeignUnitOnOpponentRow: Story = {
	args: { owner: "opponent", units: [{ ...unit("knight", "attack"), foreign: true }] },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText("Của bạn")).toBeInTheDocument();
	},
};

/** EFX-072: a unit whose attack condition is unmet shows a "Đang ngủ" pill and says so to a screen reader. */
export const AttackAsleep: Story = {
	args: {
		units: [{ ...unit("knight", "attack"), attack_asleep: true }, unit("archer", "attack")],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-attack-asleep]")).toHaveLength(1);
		await expect(canvas.getByText("Đang ngủ")).toBeInTheDocument();
		await expect(canvas.getByText(/Ô 1, Knight.*Đang ngủ: chưa tấn công được/)).toBeInTheDocument();
		await expectNoOverlap(canvasElement);
	},
};

/**
 * EFX-080: negated units (Silencing Seal, Royal Edict) show a "Bị vô hiệu" pill and say so to a screen reader. A printed
 * Bất tử is off, so its shield goes; one an equip grants (`undying_bonus`) stays.
 */
export const NegatedUnit: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), card: { ...unit("knight", "attack").card, undying: 1 }, negated: true },
			{ ...unit("wolf_pup", "defense"), negated: true, undying_bonus: 1 },
			unit("archer", "attack"),
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-negated]")).toHaveLength(2);
		await expect(canvas.getAllByText("Bị vô hiệu")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 1, Knight.*Bị vô hiệu: hiệu ứng và từ khoá không có tác dụng/)).toBeInTheDocument();
		await expect(canvas.queryByText(/Ô 1, Knight.*còn Bất tử/)).toBeNull();
		await expect(canvas.getByText(/Ô 2, Wolf Pup.*còn Bất tử/)).toBeInTheDocument();
		await expect(canvas.queryByText(/Ô 3, Archer.*Bị vô hiệu/)).toBeNull();
		await expectNoOverlap(canvasElement);
	},
};

/** EFX-055: a unit wearing Arcane Ward shows a "Miễn phá" pill; one also locked shows both. */
export const EffectImmune: Story = {
	args: {
		units: [
			{ ...unit("knight", "attack"), effect_immune: true },
			{ ...unit("wolf_pup", "defense"), effect_immune: true, attack_locked: true },
			unit("archer", "attack"),
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelectorAll("[data-effect-immune]")).toHaveLength(2);
		// The ward shield sits beside the Bất tử one: one per warded slot, none on the third.
		await expect(canvasElement.querySelectorAll("[data-ward-shield]")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 1, Knight.*Miễn phá: không bị phá huỷ bởi hiệu ứng/)).toBeInTheDocument();
		await expect(canvas.queryByText(/Ô 3, Archer.*Miễn phá/)).toBeNull();
		await expectNoOverlap(canvasElement);
	},
};

/** EFX-055: a warded unit that also has a Bất tử save shows both shields; a ward save in this step flashes the ward one. */
export const WardAndUndying: Story = {
	args: {
		units: [{ ...unit("knight", "attack"), card: { ...unit("knight", "attack").card, undying: 1 }, effect_immune: true }, unit("archer", "attack"), null],
		wardingIdxs: [0],
	},
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelectorAll("[data-shield]")).toHaveLength(1);
		await expect(canvasElement.querySelectorAll("[data-ward-shield]")).toHaveLength(1);
		await expect(canvasElement.querySelectorAll("[data-ward-flash]")).toHaveLength(1);
	},
};

/**
 * The widest realistic pill rows: a locked Dark Knight that paid for its extra attack, and a locked
 * Squire with a Thiện and an Ác counter. The pills stay inside their zone, in either stance.
 */
export const AttackLockedCrowded: Story = {
	args: {
		units: [
			{ ...unit("dark_knight", "attack"), extra_attacks: 1, attack_locked: true },
			{ ...unit("squire", "attack"), attack_locked: true, counters: [{ kind: "good", label: "Thiện", count: 1 }, { kind: "evil", label: "Ác", count: 1 }] },
			{ ...unit("squire", "defense"), attack_locked: true, counters: [{ kind: "good", label: "Thiện", count: 1 }, { kind: "evil", label: "Ác", count: 1 }] },
		],
	},
	play: async ({ canvasElement }) => {
		for (const index of [0, 1, 2]) {
			const zone = canvasElement.querySelector<HTMLElement>(`[data-zone="${index}"]`)!;
			const box = zone.getBoundingClientRect();
			const pills = zone.querySelector<HTMLElement>("[data-counters]")!.getBoundingClientRect();
			await expect(pills.left).toBeGreaterThanOrEqual(box.left - 0.5);
			await expect(pills.right).toBeLessThanOrEqual(box.right + 0.5);
			for (const pill of zone.querySelectorAll<HTMLElement>("[data-counter], [data-extra-attacks], [data-attack-locked]")) {
				const r = pill.getBoundingClientRect();
				await expect(r.left).toBeGreaterThanOrEqual(box.left - 0.5);
				await expect(r.right).toBeLessThanOrEqual(box.right + 0.5);
			}
		}
		await expectNoOverlap(canvasElement);
	},
};

/** A unit with an ATK bonus draws the effective ATK and a separate "+N" pill; its name says both. */
export const AtkBonus: Story = {
	args: {
		units: [{ ...unit("knight", "attack"), card: { ...card("knight"), atk: 9 }, atk_bonus: 2 }, unit("wolf_pup", "attack")],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const bonused = canvasElement.querySelector<HTMLElement>('[data-zone="0"]')!;
		await expect(bonused.querySelector("[data-atk-value]")?.textContent).toContain("11");
		await expect(within(bonused).getByText("+2")).toBeInTheDocument();
		await expect(bonused.querySelector("[data-atk-bonus]")?.textContent).toBe("+2");
		await expect(bonused.querySelector("[data-atk-value]")?.textContent).toContain("cộng 2 ATK");
		await expect(canvas.getByText(/Ô 1, Knight, ATK 11, cộng 2 ATK/)).toBeInTheDocument();
		// A unit without a bonus carries no mark.
		await expect(canvasElement.querySelector('[data-zone="1"] [data-atk-bonus]')).toBeNull();
	},
};

/**
 * DEF mirrors ATK (EFX-059): a permanent DEF bonus plus an active timed DEF share one "+N" pill (2+3 = +5), the
 * effective DEF is drawn, and a timed ATK shows on the ATK pill; the name says both. A plain unit carries no mark.
 */
export const DefBuffs: Story = {
	args: {
		units: [
			{
				...unit("knight", "defense"),
				card: { id: "saint_giong", name: "Saint Giong", atk: 1, def: 1, faction: "lac_hong" },
				def_bonus: 2,
				def_aura: 3,
				atk_aura: 2,
				mods: [
					{ atk: 2, until_turn: 5 },
					{ def: 3, until_turn: 6 },
				],
			},
			unit("wolf_pup", "attack"),
		],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const buffed = canvasElement.querySelector<HTMLElement>('[data-zone="0"]')!;
		await expect(buffed.querySelector("[data-def-value]")?.textContent).toContain("6");
		await expect(buffed.querySelector("[data-def-bonus]")?.textContent).toBe("+5");
		await expect(buffed.querySelector("[data-def-value]")?.textContent).toContain("cộng 5 DEF");
		await expect(buffed.querySelector("[data-atk-bonus]")?.textContent).toBe("+2");
		await expect(canvas.getByText(/Ô 1, Saint Giong, ATK 3, cộng 2 ATK DEF 6, cộng 5 DEF/)).toBeInTheDocument();
		await expect(canvasElement.querySelector('[data-zone="1"] [data-def-bonus]')).toBeNull();
		await expectNoOverlap(canvasElement);
	},
};

export const Full: Story = {
	args: {
		units: [unit("knight", "attack"), unit("shield_bearer", "defense"), unit("long_name_hero", "attack")],
		cursorIdx: 0,
		usedIdxs: [2],
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const items = canvas.getAllByRole("listitem");
		await expect(items[0]).toHaveAttribute("aria-current", "true");
		await expect(canvas.getByText(/Ô 3, .*, đã dùng/)).toBeInTheDocument();
		await expectNoOverlap(canvasElement);
	},
};

/**
 * Fixed slots (`RUL-003`): the middle slot is empty (`null`) and the units keep their own slots,
 * so slot 3 is still slot 3. With `pickableIdxs` the empty slots a summon may take are lit.
 */
export const FieldWithGap: Story = {
	args: { units: [unit("knight", "attack"), null, unit("stone_golem", "defense")], pickableIdxs: [1], cursorIdx: 1 },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getAllByRole("listitem")).toHaveLength(3);
		await expect(canvas.getByText("Ô 1, Knight, ATK 5 DEF 4, tấn công")).toBeInTheDocument();
		await expect(canvas.getByText("Ô 2, trống, chọn được để summon")).toBeInTheDocument();
		await expect(canvas.getByText("Ô 3, Stone Golem, ATK 2 DEF 6, phòng thủ")).toBeInTheDocument();
		const zones = [...canvasElement.querySelectorAll<HTMLElement>("[data-zone]")];
		await expect(zones.map((zone) => zone.getAttribute("data-pickable"))).toEqual([null, "true", null]);
		await expect(zones[1].querySelector("[data-card]")).toBeNull();
		await expectNoOverlap(canvasElement);
	},
};

/** Your row with a legal list: units without an action are dimmed, as in the hand. */
export const Actionable: Story = {
	args: {
		units: [unit("knight", "attack"), unit("stone_golem", "defense"), unit("archer", "attack")],
		actionableIdxs: [0],
		usedIdxs: [2],
	},
	play: async ({ canvasElement }) => {
		const zones = [...canvasElement.querySelectorAll<HTMLElement>("[data-zone]")];
		const states = zones.map((zone) => zone.querySelector("[data-card]")?.getAttribute("data-state"));
		// Knight has an action; Golem has none; Archer already attacked, so it reads as used, not dimmed.
		await expect(states).toEqual(["idle", "dimmed", "used"]);
		await expect(zones.map((zone) => zone.getAttribute("aria-disabled"))).toEqual([null, "true", null]);
		await expectNoOverlap(canvasElement);
	},
};

const defenders = ["shield_bearer", "stone_golem", "knight", "dragon_whelp", "slime"];

/** Review focus: a row full of sideways defense cards, at 1, 3 and 5 slots, must never overlap. */
export const FieldSlots: Story = {
	render: (args) => (
		<Stack p="8" gap="8" align="center">
			{[1, 3, 5].map((slots) => (
				<Stack key={slots} gap="2" align="center">
					<Text fontSize="sm" color="panel.muted">
						{slots} ô
					</Text>
					<FieldRow
						{...args}
						slots={slots}
						units={defenders.slice(0, slots).map((id) => unit(id, "defense"))}
						cursorIdx={slots - 1}
					/>
				</Stack>
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		const rows = [...canvasElement.querySelectorAll<HTMLElement>('[role="list"]')];
		await expect(rows.map((row) => row.querySelectorAll("[data-zone]").length)).toEqual([1, 3, 5]);
		for (const row of rows) await expectNoOverlap(row);
	},
};

export const Targeting: Story = {
	args: {
		owner: "opponent",
		units: [unit("shield_bearer", "defense"), unit("archer", "attack"), unit("bat_swarm", "attack")],
		targetIdxs: [0, 1],
		cursorIdx: 1,
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("list", { name: "Field đối thủ" })).toBeInTheDocument();
		await expect(canvasElement.querySelectorAll("[data-target]")).toHaveLength(2);
		await expect(canvas.getByText(/Ô 2, Archer.*mục tiêu hợp lệ/)).toBeInTheDocument();
	},
};

/** Opponent row as the table lays it out: Mộ · slots · Deck. */
export const WithPiles: Story = {
	args: { owner: "opponent", units: [unit("slime", "attack"), unit("stone_golem", "defense")] },
	render: (args) => (
		<Flex p="8" gap="5" justify="center" align="center">
			<PileZone kind="discard" count={3} top={card("goblin_scout")} art={cardArt(CATALOG, card("goblin_scout"))} />
			<FieldRow {...args} />
			<PileZone kind="deck" count={22} />
		</Flex>
	),
};

const phoenix = (used?: number): Unit => ({ ...unit("knight", "attack"), card: { ...card("knight"), undying: 1 }, ...(used !== undefined && { undying_used: used }) });

/** A Bất tử unit with a save left wears its shield: it cannot be destroyed in battle yet. */
export const Shielded: Story = {
	args: { units: [phoenix(), unit("slime", "attack")] },
	play: async ({ canvasElement }) => {
		const zones = canvasElement.querySelectorAll("[data-zone]");
		await expect(zones[0].querySelector("[data-shield]")).not.toBeNull();
		await expect(zones[1].querySelector("[data-shield]")).toBeNull();
		await expect(within(canvasElement).getByText(/Ô 1, Knight.*còn Bất tử/)).toBeInTheDocument();
	},
};

/** True while the element runs the named theme keyframes. */
const runs = (element: Element | null, keyframes: string) =>
	!!element?.getAnimations().some((animation) => animation instanceof CSSAnimation && animation.animationName === keyframes);

/** Saved with a save still left (Bất tử 2, one used): the shield flashes and stays. */
export const ShieldHit: Story = {
	args: { units: [{ ...phoenix(1), card: { ...card("knight"), undying: 2 } }], protectingIdxs: [0] },
	play: async ({ canvasElement }) => {
		const shield = canvasElement.querySelector("[data-shield]");
		await expect(shield).not.toBeNull();
		await expect(runs(shield, "shieldFlash")).toBe(true);
	},
};

/** The last save just spent: the shield breaks and fades out instead of vanishing at once. */
export const ShieldBreaks: Story = {
	args: { units: [phoenix(1)], protectingIdxs: [0] },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-shield]")).toBeNull();
		const breaking = canvasElement.querySelector("[data-shield-breaking]");
		await expect(breaking).not.toBeNull();
		await expect(runs(breaking, "shieldBreak")).toBe(true);
	},
};

/** The save used this turn: the shield is gone, so the unit can be destroyed now. */
export const ShieldSpent: Story = {
	args: { units: [phoenix(1), unit("slime", "defense")] },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-shield]")).toBeNull();
		await expect(within(canvasElement).queryByText(/còn Bất tử/)).toBeNull();
	},
};

/** The table in English: the row and its empty slot are named in English, then a live switch to Vietnamese. */
export const English: Story = {
	args: { units: [null, unit("knight", "attack")] },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const row = canvas.getByRole("list", { name: "Your field" });
		await expect(within(row).getAllByRole("listitem")[0]).toHaveTextContent("Slot 1, empty");
		updateSettings({ uiLang: "vi" });
		await expect(await canvas.findByRole("list", { name: "Field của bạn" })).toBeInTheDocument();
		await expect(canvas.getAllByRole("listitem")[0]).toHaveTextContent("Ô 1, trống");
	},
};
