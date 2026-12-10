import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, screen, userEvent, waitFor, within } from "storybook/test";
import type { Card } from "@/types";
import { FACTIONS, KEYWORDS, uiLangStory } from "@/fixtures";
import { useLocale } from "@/hooks";
import { updateSettings } from "@/hooks/useSettings";
import { RulesText, type RulesTextProps } from "./RulesText";

const base: Card = { id: "wolf_pup", name: "Wolf Pup", atk: 2, def: 2 };
const explain = (id: string) => KEYWORDS.find((keyword) => keyword.id === id)!.explain;

const meta = {
	title: "Card/RulesText",
	component: RulesText,
	args: { card: base, keywords: KEYWORDS },
	render: (args) => (
		<Box p="10" bg="parchment.bg" color="parchment.ink" w="64" fontFamily="parchment">
			<RulesText tone="light" {...args} />
		</Box>
	),
} satisfies Meta<typeof RulesText>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CostOnly: Story = {
	args: { card: { ...base, cost: { sacrifice: 2, hp: 3 } } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.hover(canvas.getByText("Hiến tế (2)"));
		await waitFor(() => expect(screen.getByText(explain("sacrifice"))).toBeVisible());
		await userEvent.unhover(canvas.getByText("Hiến tế (2)"));
		await userEvent.hover(canvas.getByText("Trả máu (3)"));
		await waitFor(() => expect(screen.getByText(explain("blood"))).toBeVisible());
	},
};

/** An equip with Khi quái được gắn bị phá (EFX-048): the keyword and its body show, its plain `text` does not; the keyword explains itself on hover. */
export const EquipTrigger: Story = {
	args: {
		factions: FACTIONS,
		card: {
			id: "seed_of_life",
			name: "Seed of Life",
			atk: 0,
			def: 0,
			type: "spell",
			spell: "equip",
			equip: { faction: "forest" },
			text: "Chỉ gắn cho quái Phe Rừng. Khi quái được gắn bị phá: hồi 4 HP.",
			effects: [{ trigger: "equip_destroyed", text: "hồi 4 HP." }],
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		// The faction limit comes from equip.faction (the effect replaces `text`), then the effect.
		await expect(canvasElement).toHaveTextContent("Chỉ gắn cho quái Phe Rừng. · Khi quái được gắn bị phá: hồi 4 HP.");
		await userEvent.hover(canvas.getByText("Khi quái được gắn bị phá:"));
		await waitFor(() => expect(screen.getByText(explain("equip_destroyed"))).toBeVisible());
	},
};

export const EnvironmentBonusWithEffect: Story = {
	args: {
		factions: FACTIONS,
		card: {
			id: "heavenly_palace",
			name: "Heavenly Palace",
			atk: 0,
			def: 0,
			type: "spell",
			spell: "environment",
			environment: { atk: 1, faction: "tay_du" },
			text: "+1 ATK cho quái Phe Tây Du. Mỗi lượt: rút 1 lá.",
			effects: [{ trigger: "per_turn", text: "rút 1 lá." }],
		},
	},
	play: async ({ canvasElement }) => {
		// The bonus comes from environment data (the effect replaces `text`), then the effect.
		await expect(canvasElement).toHaveTextContent("+1 ATK cho quái Phe Tây Du. · Mỗi lượt: rút 1 lá.");
	},
};

export const SelfDestructOnly: Story = {
	args: { card: { ...base, self_destruct: ["after_attack", "targeted"] } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText(/sau khi đánh, khi bị nhắm đến/)).toBeInTheDocument();
		await userEvent.hover(canvas.getByText("Tự huỷ:"));
		await waitFor(() => expect(screen.getByText(explain("self_destruct"))).toBeVisible());
	},
};

export const Taunt: Story = {
	args: { card: { ...base, taunt: true, cost: { sacrifice: 1 } } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.hover(canvas.getByText("Khiêu khích"));
		await waitFor(() => expect(screen.getByText(explain("taunt"))).toBeVisible());
	},
};

/** Bất tử (1) and Thu hồi follow Khiêu khích, each explaining itself on hover. */
export const UndyingRecall: Story = {
	args: { card: { ...base, taunt: true, undying: 1, recall: true } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.textContent).toMatch(/Khiêu khích · Bất tử \(1\) · Sau khi tấn công: Thu hồi/);
		await userEvent.hover(canvas.getByText("Bất tử (1)"));
		await waitFor(() => expect(screen.getByText(explain("undying"))).toBeVisible());
		await userEvent.unhover(canvas.getByText("Bất tử (1)"));
		await userEvent.hover(canvas.getByText("Sau khi tấn công: Thu hồi"));
		await waitFor(() => expect(screen.getByText(explain("recall"))).toBeVisible());
	},
};

/** A named Hiến tế (RUL-016) and the "Chỉ Triệu hồi thường" chip, explained by the Triệu hồi thường term. */
export const NamedSacrificeNoSpecial: Story = {
	args: {
		card: { ...base, cost: { sacrifice: 2, sacrifice_all: [{ name: "Elite Swordsman" }, { name: "Dark Knight" }] }, no_special_summon: true },
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.textContent).toMatch(/Hiến tế \(1 "Elite Swordsman" \+ 1 "Dark Knight"\) · Chỉ Triệu hồi thường/);
		await expect(canvas.getByText("Hiến tế")).toBeInTheDocument();
		await userEvent.hover(canvas.getByText("Chỉ Triệu hồi thường"));
		await waitFor(() => expect(screen.getByText(explain("normal_summon"))).toBeVisible());
	},
};

/** A card-level sacrifice weight (RUL-019): only "Hiến tế" sits in the chip, the weight wraps after it. */
export const WeightedSacrifice: Story = {
	args: {
		factions: FACTIONS,
		card: { ...base, cost: { sacrifice: 2, sacrifice_weight: { match: { faction: "lac_hong" }, weight: 2 } } },
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement).toHaveTextContent("Hiến tế (2; quái Phe Lạc Hồng tính 2)");
		await userEvent.hover(canvas.getByText("Hiến tế"));
		await waitFor(() => expect(screen.getByText(explain("sacrifice"))).toBeVisible());
	},
};

export const TauntOnDarkPanel: Story = {
	...Taunt,
	render: (args) => (
		<Box p="10" bg="panel.bg" color="panel.fg" w="64">
			<RulesText {...args} />
		</Box>
	),
	play: undefined,
};

/** Legendary Dragon: cost and effect flow as one paragraph, "Hiến tế (2) · Tiêu diệt: +1 ATK." */
export const InlineCostAndEffect: Story = {
	args: { card: { ...base, cost: { sacrifice: 2 }, effects: [{ trigger: "kill", text: "+1 ATK." }] } },
	play: async ({ canvasElement }) => {
		const rules = canvasElement.querySelector("[data-rules]");
		await expect(rules?.textContent).toBe("Hiến tế (2) · Tiêu diệt: +1 ATK.");
		await expect(canvasElement.querySelectorAll("[data-rules-line]").length).toBe(0);
	},
};

export const InlineCostAndEffectOnDarkPanel: Story = {
	...InlineCostAndEffect,
	render: (args) => (
		<Box p="10" bg="panel.bg" color="panel.fg" w="64">
			<RulesText {...args} />
		</Box>
	),
	play: undefined,
};

export const AllThree: Story = {
	args: {
		card: {
			...base,
			cost: { sacrifice: 2, hp: 3 },
			self_destruct: ["after_attack", "targeted"],
			effects: [{ trigger: "graveyard", text: "rút 1 lá." }],
		},
	},
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("rút 1 lá.")).toBeInTheDocument();
		await userEvent.hover(canvas.getByText("Xuống mộ:"));
		await waitFor(() => expect(screen.getByText(explain("graveyard"))).toBeVisible());
	},
};

export const OnDarkPanel: Story = {
	...AllThree,
	render: (args) => (
		<Box p="10" bg="panel.bg" color="panel.fg" w="64">
			<RulesText {...args} />
		</Box>
	),
	play: undefined,
};

export const PerTurn: Story = {
	args: { card: { ...base, effects: [{ trigger: "per_turn", text: "+1 ATK." }] } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.hover(canvas.getByText("Mỗi lượt:"));
		await waitFor(() => expect(screen.getByText(explain("per_turn"))).toBeVisible());
	},
};

export const FromGraveyard: Story = {
	args: { card: { ...base, effects: [{ trigger: "from_graveyard", text: "rút 1 lá." }] } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.hover(canvas.getByText("Dưới mộ:"));
		await waitFor(() => expect(screen.getByText(explain("from_graveyard"))).toBeVisible());
	},
};

const onDarkPanel: Story["render"] = (args) => (
	<Box p="10" bg="panel.bg" color="panel.fg" w="64">
		<RulesText {...args} />
	</Box>
);

export const PerTurnOnDarkPanel: Story = { ...PerTurn, render: onDarkPanel, play: undefined };

export const FromGraveyardOnDarkPanel: Story = { ...FromGraveyard, render: onDarkPanel, play: undefined };

export const NoKeywords: Story = {
	args: { ...AllThree.args, keywords: undefined },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText(/Hiến tế \(2\)/)).toBeInTheDocument();
		await expect(canvas.getByText(/Tự huỷ:/)).toBeInTheDocument();
		await expect(canvas.getByText("rút 1 lá.")).toBeInTheDocument();
	},
};

export const Vanilla: Story = {
	args: { card: base },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-rules]")?.textContent).toBe("");
	},
};

const goblinQueenCost = { presence: { name: "Goblin Queen" } };

export const PresenceOnly: Story = {
	args: { card: { ...base, cost: goblinQueenCost } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvasElement.querySelector("[data-rules]")?.textContent).toBe('Hiện diện ("Goblin Queen")');
		await userEvent.hover(canvas.getByText("Hiện diện"));
		await waitFor(() => expect(screen.getByText(explain("presence"))).toBeVisible());
	},
};

export const PresenceWithSacrifice: Story = {
	args: { card: { ...base, cost: { ...goblinQueenCost, sacrifice: 1 } } },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-rules]")?.textContent).toBe('Hiện diện ("Goblin Queen") · Hiến tế (1)');
	},
};

export const PresenceContains: Story = {
	args: { card: { ...base, cost: { presence: { contains: "Goblin" } } } },
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelector("[data-rules]")?.textContent).toBe('Hiện diện (tên có "Goblin")');
	},
};

export const PresenceOnDarkPanel: Story = { ...PresenceWithSacrifice, render: onDarkPanel, play: undefined };

/** A card with three effects: each is its own " · " part with its own keyword, in list order. */
export const ThreeEffects: Story = {
	args: {
		card: {
			...base,
			effects: [
				{ trigger: "destroyed", text: "rút 1 lá." },
				{ trigger: "graveyard", text: "x." },
				{ trigger: "kill", text: "+1 ATK." },
			],
		},
	},
	play: async ({ canvasElement }) => {
		const rules = canvasElement.querySelector("[data-rules]");
		await expect(rules?.textContent).toBe("Bị phá: rút 1 lá. · Xuống mộ: x. · Tiêu diệt: +1 ATK.");
		await expect(canvasElement.querySelectorAll("[data-keyword]").length).toBe(3);
	},
};

/** A long summon line (RUL-031, EFX-076): only "Triệu hồi ĐB" is the chip, the sentence wraps inside the face's width. */
export const LongSummonLines: Story = {
	args: { card: { ...base, special_only: true, summon_opp: { sacrifice: 1 }, summon_free: { opp_tag: "kaiju" } } },
	play: async ({ canvasElement }) => {
		const rules = canvasElement.querySelector<HTMLElement>("[data-rules]")!;
		await expect(rules.textContent).toMatch(/Triệu hồi ĐB từ tay lên sân đối thủ \(đối thủ điều khiển\) bằng cách hiến tế 1 quái của đối thủ/);
		const chips = [...rules.querySelectorAll<HTMLElement>("[data-keyword]")];
		await expect(chips.map((chip) => chip.textContent)).toEqual(["Chỉ Triệu hồi ĐB", "Triệu hồi ĐB", "Triệu hồi ĐB"]);
		for (const chip of chips) await expect(chip.getBoundingClientRect().right).toBeLessThanOrEqual(rules.getBoundingClientRect().right + 1);
		await expect(rules.scrollWidth).toBeLessThanOrEqual(rules.clientWidth);
	},
};

/** The page-level wiring: the catalogues localized by the text language, then the rules. */
function LocalizedRules(props: RulesTextProps) {
	const locale = useLocale({}, props.keywords, props.factions);
	return (
		<Box p="10" bg="parchment.bg" color="parchment.ink" w="64" fontFamily="parchment">
			<RulesText tone="light" {...props} keywords={locale.keywords} factions={locale.factions} />
		</Box>
	);
}

const goblinSacrifice: Card = { ...base, cost: { sacrifice: 1, sacrifice_match: { faction: "goblin" } } };

/** The text language (not the interface language) words the cost line; switching it live re-words it. */
export const EnglishCostLine: Story = {
	args: { card: goblinSacrifice, factions: FACTIONS },
	render: (args) => <LocalizedRules {...args} />,
	beforeEach: () => {
		updateSettings({ cardTextLang: "en" });
		return () => updateSettings({ cardTextLang: "vi" });
	},
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(canvasElement).toHaveTextContent("Sacrifice (1 Goblin)"));
		updateSettings({ cardTextLang: "vi" });
		await waitFor(() => expect(canvasElement).toHaveTextContent("Hiến tế (1 Phe Goblin)"));
	},
};

/** An English interface with Vietnamese card text: the rules stay Vietnamese. */
export const EnglishUiVietnameseText: Story = {
	args: { card: goblinSacrifice, factions: FACTIONS },
	render: (args) => <LocalizedRules {...args} />,
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await expect(canvasElement).toHaveTextContent("Hiến tế (1 Phe Goblin)");
	},
};
