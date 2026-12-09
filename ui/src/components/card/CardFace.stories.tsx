import { useState, type ReactNode } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box, Button, Flex, Heading, Stack, Text } from "@chakra-ui/react";
import { expect, userEvent, waitFor, within } from "storybook/test";
import type { Card, PrintingStyle, Rarity } from "@/types";
import { card, CATALOG, KEYWORDS, STYLES, TOKEN_STYLES } from "@/fixtures";
import { PRINTING_LABEL, RARITY_LABEL } from "@/utils";
import { CardBack, CardFace, type CardState } from "@/components/card";

// Every story renders all five printings side by side, so a change to one face is always
// seen next to the others. A face follows the card's own printing; there is no global skin.

function Caption({ children }: { children: ReactNode }) {
	return (
		<Text fontSize="xs" color="panel.fg" textAlign="center" mt="1">
			{children}
		</Text>
	);
}

function Labeled({ caption, children }: { caption: string; children: ReactNode }) {
	return (
		<Flex direction="column" align="center">
			{children}
			<Caption>{caption}</Caption>
		</Flex>
	);
}

/** One block per printing, so the five faces can be compared. */
function Showcase({ render }: { render: (style: PrintingStyle) => ReactNode }) {
	return (
		<Stack p="6" gap="8">
			<Flex gap="10" wrap="wrap" align="flex-start">
				{STYLES.map((style) => (
					<Stack key={style} gap="2" data-printing-block={style}>
						<Heading as="h2" size="sm">
							{PRINTING_LABEL[style]}
						</Heading>
						{render(style)}
					</Stack>
				))}
			</Flex>
		</Stack>
	);
}

/** The fixture art of one printing of a card, if it has any. */
function artOf(id: string, style: PrintingStyle): string | undefined {
	return CATALOG[id].printings.find((printing) => printing.style === style)?.image;
}

/** One card at every size, in a row. */
function AllSizes({ id, style, withArt = true, rules }: { id: string; style: PrintingStyle; withArt?: boolean; rules?: Partial<Card> }) {
	const image = withArt ? artOf(id, style) : undefined;
	const rarity = CATALOG[id].rarity;
	const face = { ...card(id, style), ...rules };
	return (
		<Flex gap="5" align="flex-end" wrap="wrap">
			<Labeled caption="board">
				<CardFace card={face} image={image} style={style} rarity={rarity} size="board" keywords={KEYWORDS} />
			</Labeled>
			<Labeled caption="hand">
				<CardFace card={face} image={image} style={style} rarity={rarity} size="hand" keywords={KEYWORDS} />
			</Labeled>
			<Labeled caption="detail (240px)">
				<Box w="240px">
					<CardFace card={face} image={image} style={style} rarity={rarity} size="detail" keywords={KEYWORDS} />
				</Box>
			</Labeled>
		</Flex>
	);
}

const meta = {
	title: "Card/CardFace",
	component: CardFace,
	args: { card: card("knight"), style: "normal", size: "hand" },
} satisfies Meta<typeof CardFace>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithImage: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="knight" style={style} />} />,
	play: async ({ canvasElement }) => {
		// The fixture art must actually load: a broken static path would silently show the pattern.
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images.length).toBeGreaterThan(0);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
		// Art loads lazily unless a caller asks for it at once (CardArt `eager`).
		for (const image of canvasElement.querySelectorAll("img")) await expect(image.loading).toBe("lazy");
	},
};

export const NoImage: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="bat_swarm" style={style} />} />,
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelectorAll("img")).toHaveLength(0);
		await expect(canvasElement.querySelectorAll('[data-art="pattern"]').length).toBeGreaterThan(0);
	},
};

export const BrokenImage: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="slime" style={style} />} />,
	play: async ({ canvasElement }) => {
		// The missing file errors out and every art window falls back to the pattern.
		await waitFor(() => expect(canvasElement.querySelectorAll('[data-art="image"]')).toHaveLength(0));
	},
};

/**
 * Served art (`/cards/img/`) at the table sizes loads its small thumbnail (`make thumbs`,
 * 256 px wide); the detail face, and a table-size face with `fullArt` (a reveal), load the full file.
 */
export const ThumbnailAtTableSizes: Story = {
	render: () => (
		<Flex p="6" gap="5" align="flex-end" wrap="wrap">
			<AllSizes id="slime_token" style="normal" />
			<Labeled caption="hand, fullArt">
				<Box data-full-art-face>
					<CardFace card={card("slime_token", "normal")} image={artOf("slime_token", "normal")} fullArt style="normal" size="hand" />
				</Box>
			</Labeled>
		</Flex>
	),
	play: async ({ canvasElement }) => {
		const imageOf = (selector: string) => canvasElement.querySelector<HTMLImageElement>(`${selector} img`)!;
		const board = imageOf('[data-size="board"]');
		const hand = imageOf('[data-size="hand"]'); // the first hand face is AllSizes' own
		const detail = imageOf('[data-size="detail"]');
		const full = imageOf("[data-full-art-face]");
		for (const image of [board, hand]) await expect(image.getAttribute("src")).toBe("/cards/img/thumbs/slime_token.webp");
		for (const image of [detail, full]) await expect(image.getAttribute("src")).toBe("/cards/img/slime_token.webp");
		await waitFor(() => {
			for (const image of [board, hand, detail, full]) expect(image.naturalWidth).toBeGreaterThan(0);
		});
		await expect(board.naturalWidth).toBe(256);
		await expect(detail.naturalWidth).toBeGreaterThan(256);
	},
};

export const LongName: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="long_name_hero" style={style} />} />,
	play: async ({ canvasElement }) => {
		const name = CATALOG.long_name_hero.name;
		const labels = [...canvasElement.querySelectorAll<HTMLElement>(`[title="${name}"]`)];
		await expect(labels.length).toBeGreaterThan(0);
		// One line, cut with an ellipsis: never wraps, never grows the card.
		for (const label of labels) {
			await expect(label.scrollWidth).toBeGreaterThan(label.clientWidth);
			await expect(getComputedStyle(label).whiteSpace).toBe("nowrap");
		}
	},
};

const EFFECT = "gây 1 sát thương lên mọi quái thú đối phương.";
const RULES: Partial<Card> = {
	cost: { sacrifice: 2, hp: 3 },
	self_destruct: ["after_attack", "targeted"],
	effects: [{ trigger: "destroyed", text: EFFECT }],
};

export const WithEffect: Story = {
	render: () => (
		<Showcase
			render={(style) => (
				<AllSizes id="dragon_whelp" style={style} rules={RULES} />
			)}
		/>
	),
	play: async ({ canvasElement }) => {
		// Only the detail cards (one per rendered printing) print the effect; it is unreadable on the table.
		const details = canvasElement.querySelectorAll('[data-size="detail"]');
		const canvas = within(canvasElement);
		await expect(canvas.getAllByText(EFFECT)).toHaveLength(details.length);
		await expect(canvas.getAllByText("Hiến tế (2)")).toHaveLength(details.length);
		await expect(canvas.getAllByText("Tự huỷ:")).toHaveLength(details.length);
	},
};

const LONG_RULES: Partial<Card> = {
	taunt: true,
	cost: { sacrifice: 2, hp: 3, presence: { contains: "Goblin" } },
	self_destruct: ["after_attack", "own_turn_end", "targeted"],
	effects: [
		{ trigger: "destroyed", text: "triệu hồi 1 Squire từ tay hoặc deck vào ô trống bất kỳ trên field của bạn, rồi xáo deck." },
		{ trigger: "on_field", text: '+1 ATK cho mỗi quái khác trên field của bạn có tên chứa "Goblin" hoặc "Knight" (ngoại trừ bản thân).' },
		{ trigger: "graveyard", text: "rút 2 lá, rồi bỏ 1 lá trên tay xuống mộ." },
		{ trigger: "kill", text: "+1 ATK và +1 counter Trưởng thành (tối đa 2); ở 2 counter, rút 1 lá rồi hồi 2 HP." },
	],
};

/** Rules far longer than any shipped card: the text box keeps its cap and shrinks its font, so the art keeps its share. */
export const LongRules: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="dragon_whelp" style={style} rules={LONG_RULES} />} />,
	play: async ({ canvasElement }) => {
		const boxes = [...canvasElement.querySelectorAll<HTMLElement>("[data-fit-text]")];
		await expect(boxes.length).toBeGreaterThan(0);
		await waitFor(() => {
			for (const box of boxes) {
				const face = box.closest<HTMLElement>('[data-size="detail"]');
				expect(face).not.toBeNull();
				const scale = Number(box.dataset.fit);
				expect(scale).toBeLessThan(1);
				expect(scale).toBeGreaterThanOrEqual(0.7);
				// The text is never cut: everything it holds is shown.
				expect(box.scrollHeight).toBeLessThanOrEqual(box.clientHeight + 1);
				// The box keeps its cap, about a third of the card (45cqw of a 63:88 card), unless the
				// text still overflowed at the floor and lifted it.
				if (box.style.maxHeight === "none") expect(scale).toBe(0.7);
				else expect(box.offsetHeight).toBeLessThanOrEqual(face!.offsetHeight * 0.34);
			}
		});
	},
};

/** A short effect keeps its full font size. */
export const ShortRulesFullSize: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="dragon_whelp" style={style} rules={RULES} />} />,
	play: async ({ canvasElement }) => {
		const boxes = [...canvasElement.querySelectorAll<HTMLElement>("[data-fit-text]")];
		await expect(boxes.length).toBeGreaterThan(0);
		for (const box of boxes) await expect(box.dataset.fit).toBe("1");
	},
};

/** A parent re-render that changes neither the text nor the sizes keeps the fit; a new text refits. */
function RefitProbe() {
	const [renders, setRenders] = useState(0);
	const [long, setLong] = useState(false);
	return (
		<Stack p="6" gap="3" align="flex-start">
			<Flex gap="2">
				<Button size="sm" onClick={() => setRenders((count) => count + 1)}>
					Re-render ({renders})
				</Button>
				<Button size="sm" onClick={() => setLong((value) => !value)}>
					Đổi luật
				</Button>
			</Flex>
			<Box w="240px">
				<CardFace card={{ ...card("dragon_whelp"), ...(long ? LONG_RULES : RULES) }} style="normal" size="detail" keywords={KEYWORDS} />
			</Box>
		</Stack>
	);
}

export const FitTextKeepsFitOnRerender: Story = {
	render: () => <RefitProbe />,
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const box = canvasElement.querySelector<HTMLElement>("[data-fit-text]")!;
		await expect(box).not.toBeNull();
		await document.fonts.ready;
		await waitFor(() => expect(box.dataset.fitRuns).toBeDefined());
		const runs = Number(box.dataset.fitRuns);
		for (let step = 0; step < 3; step++) await userEvent.click(canvas.getByRole("button", { name: /Re-render/ }));
		await expect(canvas.getByRole("button", { name: "Re-render (3)" })).toBeInTheDocument();
		await expect(Number(box.dataset.fitRuns)).toBe(runs);
		await userEvent.click(canvas.getByRole("button", { name: "Đổi luật" }));
		await waitFor(() => expect(Number(box.dataset.fitRuns)).toBeGreaterThan(runs));
		await waitFor(() => expect(Number(box.dataset.fit)).toBeLessThan(1));
	},
};

function DefenseRow({ style }: { style: PrintingStyle }) {
	const golem = artOf("stone_golem", style);
	const wolf = artOf("wolf_pup", style);
	return (
		<Stack gap="4">
			<Flex gap="2" align="center" p="2" borderWidth="1px" borderStyle="dashed" borderColor="table.zoneLine" w="fit-content">
				<CardFace card={card("wolf_pup")} image={wolf} style={style} size="board" />
				<CardFace card={card("stone_golem")} image={golem} style={style} size="board" stance="defense" />
				<CardFace card={card("knight")} image={artOf("knight", style)} style={style} size="board" />
				<CardFace card={card("shield_bearer")} style={style} size="board" stance="defense" state="cursor" />
			</Flex>
			<Flex gap="2" align="center" p="2" borderWidth="1px" borderStyle="dashed" borderColor="table.zoneLine" w="fit-content">
				<CardFace card={card("wolf_pup")} image={wolf} style={style} size="hand" />
				<CardFace card={card("stone_golem")} image={golem} style={style} size="hand" stance="defense" />
			</Flex>
			<Box w="280px">
				<CardFace card={card("stone_golem")} image={golem} style={style} size="detail" stance="defense" />
			</Box>
		</Stack>
	);
}

export const Defense: Story = {
	render: () => <Showcase render={(style) => <DefenseRow style={style} />} />,
	play: async ({ canvasElement }) => {
		// Every defense slot is wider than tall, so it reserves the sideways card's real footprint.
		const slots = [...canvasElement.querySelectorAll<HTMLElement>('[data-stance="defense"]')];
		await expect(slots.length).toBeGreaterThan(0);
		for (const slot of slots) {
			const rect = slot.getBoundingClientRect();
			await expect(rect.width).toBeGreaterThan(rect.height);
		}
	},
};

const STATES: { state: CardState; caption: string }[] = [
	{ state: "idle", caption: "idle" },
	{ state: "cursor", caption: "cursor" },
	{ state: "selected", caption: "selected" },
	{ state: "dimmed", caption: "dimmed" },
	{ state: "used", caption: "used" },
];

export const States: Story = {
	render: () => (
		<Showcase
			render={(style) => (
				<Flex gap="5" pt="3" align="flex-end" wrap="wrap">
					{STATES.map(({ state, caption }) => (
						<Labeled key={state} caption={caption}>
							<CardFace card={card("dragon_whelp")} image={artOf("dragon_whelp", style)} style={style} size="board" state={state} />
						</Labeled>
					))}
				</Flex>
			)}
		/>
	),
};

export const Sizes: Story = {
	render: () => <Showcase render={(style) => <AllSizes id="goblin_scout" style={style} />} />,
	play: async ({ canvasElement }) => {
		const heightOf = (size: string) =>
			canvasElement.querySelector<HTMLElement>(`[data-size="${size}"]`)!.getBoundingClientRect().height;
		await expect(heightOf("board")).toBe(112);
		await expect(heightOf("hand")).toBe(128);
		const detail = canvasElement.querySelector<HTMLElement>('[data-size="detail"]')!.getBoundingClientRect();
		await expect(detail.width).toBe(240);
		await expect(detail.height / detail.width).toBeCloseTo(88 / 63, 2);
	},
};

export const Back: Story = {
	render: () => (
		<Showcase
			render={(style) => (
				<Flex gap="5" align="flex-end" wrap="wrap">
					<Labeled caption="board">
						<CardBack size="board" />
					</Labeled>
					<Labeled caption="board, 24">
						<CardBack size="board" count={24} />
					</Labeled>
					<Labeled caption="hand">
						<CardBack size="hand" />
					</Labeled>
					<Labeled caption="hand, 5">
						<CardBack size="hand" count={5} />
					</Labeled>
					<Labeled caption="mặt lá">
						<CardFace card={card("goblin_scout")} image={artOf("goblin_scout", style)} style={style} size="hand" />
					</Labeled>
				</Flex>
			)}
		/>
	),
};

/** One printing, with its art and without, at every size. */
function PrintingSheet({ style }: { style: PrintingStyle }) {
	return (
		<Stack p="6" gap="8">
			<Stack gap="3">
				<Heading as="h2" size="md">
					{PRINTING_LABEL[style]} · có art
				</Heading>
				<AllSizes id="knight" style={style} />
			</Stack>
			<Stack gap="3">
				<Heading as="h2" size="md">
					{PRINTING_LABEL[style]} · không art
				</Heading>
				<AllSizes id="berserker" style={style} withArt={false} />
			</Stack>
		</Stack>
	);
}

/** Every face of one printing carries it on `data-printing`, and the art window matches the art given. */
async function expectPrinting(canvasElement: HTMLElement, style: PrintingStyle) {
	const faces = [...canvasElement.querySelectorAll<HTMLElement>("[data-card]")];
	await expect(faces).toHaveLength(6);
	for (const face of faces) await expect(face).toHaveAttribute("data-printing", style);
	await waitFor(() => expect(canvasElement.querySelectorAll('[data-art="image"]')).toHaveLength(3));
	await expect(canvasElement.querySelectorAll('[data-art="pattern"]')).toHaveLength(3);
}

export const Normal: Story = {
	render: () => <PrintingSheet style="normal" />,
	play: async ({ canvasElement }) => expectPrinting(canvasElement, "normal"),
};

export const FullArt: Story = {
	render: () => <PrintingSheet style="fullart" />,
	play: async ({ canvasElement }) => expectPrinting(canvasElement, "fullart"),
};

export const Foil: Story = {
	render: () => <PrintingSheet style="foil" />,
	play: async ({ canvasElement }) => {
		await expectPrinting(canvasElement, "foil");
		// One sheen per card, inside the art frame only: it shares a parent with the art.
		const sheens = [...canvasElement.querySelectorAll<HTMLElement>("[data-sheen]")];
		await expect(sheens).toHaveLength(6);
		for (const sheen of sheens) await expect(sheen.parentElement?.querySelector(":scope > [data-art]")).not.toBeNull();
	},
};

export const Colorless: Story = {
	render: () => <PrintingSheet style="colorless" />,
	play: async ({ canvasElement }) => {
		await expectPrinting(canvasElement, "colorless");
		const grey = [...canvasElement.querySelectorAll<HTMLElement>('[data-printing="colorless"] > div > div')][0];
		await expect(getComputedStyle(grey).filter).toContain("grayscale");
	},
};

export const Manga: Story = {
	render: () => <PrintingSheet style="manga" />,
	play: async ({ canvasElement }) => expectPrinting(canvasElement, "manga"),
};

const RARITIES: Rarity[] = ["common", "rare", "epic", "legendary"];
const RARITY_CARD: Record<Rarity, string> = { common: "slime", rare: "archer", epic: "knight", legendary: "legendary_dragon" };

/** The four gems, in every printing and size; each is labelled with its Vietnamese rarity name. */
export const RarityMarks: Story = {
	render: () => (
		<Showcase
			render={(style) => (
				<Stack gap="4">
					{RARITIES.map((rarity) => (
						<Flex key={rarity} gap="4" align="flex-end">
							<CardFace card={card(RARITY_CARD[rarity])} style={style} rarity={rarity} size="board" />
							<CardFace card={card(RARITY_CARD[rarity])} style={style} rarity={rarity} size="hand" />
							<Box w="140px">
								<CardFace card={card(RARITY_CARD[rarity])} style={style} rarity={rarity} size="detail" />
							</Box>
						</Flex>
					))}
				</Stack>
			)}
		/>
	),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		for (const rarity of RARITIES) {
			// 5 printings x 3 sizes per rarity.
			await expect(canvas.getAllByRole("img", { name: `Độ hiếm: ${RARITY_LABEL[rarity]}` })).toHaveLength(15);
		}
	},
};

/** The mark is absent when the catalogue has no entry for the card (no rarity given). */
export const NoRarity: Story = {
	render: () => <Showcase render={(style) => <CardFace card={card("slime")} style={style} size="hand" />} />,
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelectorAll("[data-rarity]")).toHaveLength(0);
	},
};

/**
 * Foil under `prefers-reduced-motion: reduce`: the sheen stays but must not move. The headless
 * browser does not reduce motion, so this checks both halves: the sheen runs its keyframes now,
 * and the stylesheet holds a reduced-motion rule that switches the animation off for that element.
 */
export const ReducedMotionFoil: Story = {
	render: () => (
		<Flex p="6" gap="6" align="flex-end">
			<CardFace card={card("knight")} image={artOf("knight", "foil")} style="foil" rarity="epic" size="hand" />
			<Box w="240px">
				<CardFace card={card("knight")} image={artOf("knight", "foil")} style="foil" rarity="epic" size="detail" />
			</Box>
		</Flex>
	),
	play: async ({ canvasElement }) => {
		const sheens = [...canvasElement.querySelectorAll<HTMLElement>("[data-sheen]")];
		await expect(sheens).toHaveLength(2);
		if (!window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
			await waitFor(() =>
				expect(sheens[0].getAnimations().some((animation) => animation instanceof CSSAnimation && animation.animationName === "foilSheen")).toBe(true),
			);
		}
		// Walk every stylesheet for a reduced-motion rule that stops this very element's animation.
		const stops = (rules: CSSRuleList): boolean =>
			[...rules].some((rule) => {
				if (rule instanceof CSSMediaRule && rule.conditionText.includes("prefers-reduced-motion: reduce")) {
					return [...rule.cssRules].some(
						(inner) => inner instanceof CSSStyleRule && sheens[0].matches(inner.selectorText) && inner.style.animationName === "none",
					);
				}
				return "cssRules" in rule && stops((rule as CSSGroupingRule).cssRules);
			});
		const found = [...document.styleSheets].some((sheet) => {
			try {
				return stops(sheet.cssRules);
			} catch {
				return false;
			}
		});
		await expect(found).toBe(true);
	},
};

const OWNER_STYLES: PrintingStyle[] = ["normal", "foil", "fullart", "colorless", "manga"];

/** The owner's real art for Goblin Scout (`data/cards/images`), in each printing it has. */
export const GoblinScoutArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{OWNER_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					{/* `detail` fills its container's width, as in the side panel. */}
					<Box w="280px">
						<CardFace card={card("goblin_scout")} image={style === "manga" ? "/cards/img/goblin_scout_manga.webp" : "/cards/img/goblin_scout.webp"} style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(OWNER_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/**
 * The owner's Legendary Dragon art on its normal printing at every size, plus its manga printing,
 * to check how each art window crops it and that the long name fits at detail size.
 */
const DRAGON_SIZES = [
	{ size: "detail" as const, style: "normal" as const, label: "Chi tiết", width: "280px" },
	{ size: "hand" as const, style: "normal" as const, label: "Trên tay" },
	{ size: "board" as const, style: "normal" as const, label: "Trên bàn" },
	{ size: "detail" as const, style: "manga" as const, label: "Manga, chi tiết", width: "280px" },
];

export const LegendaryDragonArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{DRAGON_SIZES.map(({ size, style, label, width }) => (
				<Labeled key={label} caption={label}>
					<Box w={width}>
						<CardFace card={card("legendary_dragon")} image={style === "manga" ? "/cards/img/legendary_dragon_manga.webp" : "/cards/img/legendary_dragon.webp"} style={style} rarity="legendary" size={size} />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(DRAGON_SIZES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
		// At detail size the long name shrinks to fit its band instead of ending in "…".
		const names = [...canvasElement.querySelectorAll<HTMLElement>('[title="Legendary Dragon"]')];
		await expect(names).toHaveLength(DRAGON_SIZES.length);
		for (const [index, { size }] of DRAGON_SIZES.entries()) {
			if (size === "detail") await expect(names[index].scrollWidth).toBeLessThanOrEqual(names[index].clientWidth);
		}
	},
};

/** The owner's Slime art: normal and manga printings at detail size. */
const SLIME_ART = [
	{ style: "normal" as const, image: "/cards/img/slime.webp", label: "Thường" },
	{ style: "manga" as const, image: "/cards/img/slime_manga.webp", label: "Manga" },
];

export const SlimeArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{SLIME_ART.map(({ style, image, label }) => (
				<Labeled key={style} caption={label}>
					<Box w="280px">
						<CardFace card={card("slime")} image={image} style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(SLIME_ART.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

const TOKEN_SIZES = ["board", "hand", "detail"] as const;

/**
 * Baby Slime, the token Slime summons, in every printing a token has, at every size, with the
 * owner's art. A token wears a silver dashed border (ink on manga, which stays black and white)
 * and a circled "T" in the name row, where a real card has its rarity gem. The real Slime sits
 * beside it at the end, for comparison.
 */
export const TokenFrames: Story = {
	render: () => (
		<Stack p="6" gap="8">
			<Flex gap="10" wrap="wrap" align="flex-start">
				{TOKEN_STYLES.map((style) => (
					<Stack key={style} gap="2" data-printing-block={style}>
						<Heading as="h2" size="sm">
							{PRINTING_LABEL[style]}
						</Heading>
						<Flex gap="5" align="flex-end" wrap="wrap">
							{TOKEN_SIZES.map((size) => {
								// A rarity is passed on purpose: the token frame must drop the gem by itself.
								const face = (
									<CardFace card={card("slime_token", style)} image={artOf("slime_token", style)} style={style} rarity="common" size={size} />
								);
								return (
									<Labeled key={size} caption={size === "detail" ? "detail (240px)" : size}>
										{size === "detail" ? <Box w="240px">{face}</Box> : face}
									</Labeled>
								);
							})}
						</Flex>
					</Stack>
				))}
			</Flex>
			<Stack gap="2" data-compare>
				<Heading as="h2" size="sm">
					Slime và Baby Slime trên bàn
				</Heading>
				<Flex gap="5" align="flex-end">
					<Labeled caption="Slime">
						<CardFace card={card("slime", "normal")} image="/cards/img/slime.webp" style="normal" rarity="common" size="board" />
					</Labeled>
					<Labeled caption="Baby Slime">
						<CardFace card={card("slime_token", "normal")} image={artOf("slime_token", "normal")} style="normal" size="board" />
					</Labeled>
					<Labeled caption="Baby Slime, phòng thủ">
						<CardFace card={card("slime_token", "normal")} image={artOf("slime_token", "normal")} style="normal" size="board" stance="defense" />
					</Labeled>
				</Flex>
			</Stack>
		</Stack>
	),
	play: async ({ canvasElement }) => {
		for (const style of TOKEN_STYLES) {
			const block = canvasElement.querySelector<HTMLElement>(`[data-printing-block="${style}"]`)!;
			for (const size of TOKEN_SIZES) {
				const face = block.querySelector<HTMLElement>(`[data-card="slime_token"][data-size="${size}"]`);
				await expect(face, `${style} ${size}`).not.toBeNull();
				const frame = face!.querySelector<HTMLElement>("[data-token-frame]");
				await expect(frame, `${style} ${size} frame`).not.toBeNull();
				await expect(getComputedStyle(frame!).borderTopStyle).toBe("dashed");
				const mark = within(face!).getByRole("img", { name: "Token" });
				await expect(mark).toHaveAttribute("data-token-mark");
				await expect(mark).toHaveTextContent(/^T$/);
				await expect(getComputedStyle(mark).borderTopLeftRadius).not.toBe("0px");
				// In the name row, after the name: the place a real card keeps for its rarity gem.
				const name = within(face!).getByTitle("Baby Slime");
				await expect(mark.parentElement, `${style} ${size} row`).toBe(name.parentElement);
				await expect(name.compareDocumentPosition(mark) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
				const box = mark.getBoundingClientRect();
				await expect(box.width).toBeGreaterThan(0);
				await expect(Math.abs(box.width - box.height)).toBeLessThan(1);
				// Nothing is laid over the art any more, and no rarity gem shows.
				await expect(face!.querySelector("[data-token-band]")).toBeNull();
				await expect(face!).not.toHaveTextContent("TOKEN");
				await expect(within(face!).queryByRole("img", { name: /Độ hiếm/ })).toBeNull();
				// At detail size the name still shrinks to fit beside the mark.
				if (size === "detail") await expect(name.scrollWidth, `${style} name`).toBeLessThanOrEqual(name.clientWidth);
			}
		}
		// The real Slime beside it keeps its gem and its solid frame.
		const slime = canvasElement.querySelector<HTMLElement>('[data-compare] [data-card="slime"]')!;
		await expect(slime.querySelector("[data-token-frame]")).toBeNull();
		await expect(within(slime).getByRole("img", { name: "Độ hiếm: Thường" })).toBeInTheDocument();
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(TOKEN_STYLES.length * TOKEN_SIZES.length + 3);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The printings a spell story compares: the real data's two (normal, foil), plus full art and manga for when they ship. */
const SPELL_STYLES: PrintingStyle[] = ["normal", "foil", "fullart", "manga"];

/**
 * Lucky Rummage, an instant spell, at every size: the azure spell frame, the sparkle emblem before its
 * name, the arched art window and a thin, empty strip in place of ATK/DEF; no type word anywhere.
 * No art yet, as in the real data. Every spell kind and the trap: `Card/CardTypeFrames`.
 */
export const SpellInstant: Story = {
	render: () => (
		<Stack p="6" gap="8">
			<Flex gap="10" wrap="wrap" align="flex-start">
				{SPELL_STYLES.map((style) => (
					<Stack key={style} gap="2" data-printing-block={style}>
						<Heading as="h2" size="sm">
							{PRINTING_LABEL[style]}
						</Heading>
						<AllSizes id="lucky_rummage" style={style} withArt={false} />
					</Stack>
				))}
			</Flex>
		</Stack>
	),
	play: async ({ canvasElement }) => {
		for (const style of SPELL_STYLES) {
			const block = canvasElement.querySelector<HTMLElement>(`[data-printing-block="${style}"]`)!;
			const faces = [...block.querySelectorAll<HTMLElement>('[data-card="lucky_rummage"]')];
			await expect(faces, style).toHaveLength(3);
			for (const face of faces) {
				// The emblem names the type for screen readers; the face itself says no type word.
				await expect(within(face).getByRole("img", { name: "Lá Phép" })).toHaveAttribute("data-icon", "sparkles");
				await expect(face).not.toHaveTextContent(/PHÉP|Dùng ngay/);
				const line = face.querySelector<HTMLElement>("[data-type-line]");
				await expect(line, `${style} type strip`).not.toBeNull();
				await expect(line!.textContent).toBe("");
				// The spell tone, not a missing token (transparent).
				await expect(getComputedStyle(line!).backgroundColor).toBe("rgb(10, 92, 140)");
				await expect(line!.getBoundingClientRect().bottom, `${style} type strip inside`).toBeLessThanOrEqual(face.getBoundingClientRect().bottom + 0.5);
				await expect(face.querySelector('[data-window="spell"]'), `${style} arched window`).not.toBeNull();
				// No stats at all: neither the numbers nor their spoken labels.
				await expect(face.querySelector("[data-atk-value]")).toBeNull();
				await expect(face).not.toHaveTextContent(/ATK|DEF/);
			}
			// The detail face shows what it does, under its Kích hoạt keyword.
			const detail = block.querySelector<HTMLElement>('[data-card="lucky_rummage"][data-size="detail"]')!;
			await expect(detail).toHaveTextContent("Kích hoạt");
			await expect(detail).toHaveTextContent("Bỏ 1 lá trên tay, rồi rút 2 lá.");
		}
	},
};

/** The owner's Goblin Warrior art in its three printings (normal, foil, fullart) at detail size. */
const GOBLIN_WARRIOR_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const GoblinWarriorArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{GOBLIN_WARRIOR_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("goblin_warrior")} image="/cards/img/goblin_warrior.webp" style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(GOBLIN_WARRIOR_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Phoenix Warrior art in its four printings, like Legendary Dragon, at detail size. */
const PHOENIX_ART = [
	{ style: "normal" as const, image: "/cards/img/phoenix_warrior.webp" },
	{ style: "foil" as const, image: "/cards/img/phoenix_warrior.webp" },
	{ style: "fullart" as const, image: "/cards/img/phoenix_warrior.webp" },
	{ style: "manga" as const, image: "/cards/img/phoenix_warrior_manga.webp" },
];

export const PhoenixWarriorArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{PHOENIX_ART.map(({ style, image }) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("phoenix_warrior")} image={image} style={style} rarity="legendary" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(PHOENIX_ART.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Forest Guardian art in its three printings (normal, foil, fullart) at detail size. */
const FOREST_GUARDIAN_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const ForestGuardianArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{FOREST_GUARDIAN_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("forest_guardian")} image="/cards/img/forest_guardian.webp" style={style} rarity="rare" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(FOREST_GUARDIAN_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Ancient Guardian art in its three printings (normal, foil, fullart) at detail size. */
const ANCIENT_GUARDIAN_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const AncientGuardianArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{ANCIENT_GUARDIAN_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("ancient_guardian")} image="/cards/img/ancient_guardian.webp" style={style} rarity="epic" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(ANCIENT_GUARDIAN_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Elite Swordsman art in its three printings (normal, foil, fullart) at detail size. */
const ELITE_SWORDSMAN_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const EliteSwordsmanArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{ELITE_SWORDSMAN_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("elite_swordsman")} image="/cards/img/elite_swordsman.webp" style={style} rarity="epic" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(ELITE_SWORDSMAN_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Wolf Pup art in its three printings (normal, foil, fullart) at detail size. */
const WOLF_PUP_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const WolfPupArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{WOLF_PUP_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("wolf_pup")} image="/cards/img/wolf_pup.webp" style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(WOLF_PUP_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Dragon Whelp art in four printings (normal, foil, fullart, manga) at detail size. */
const DRAGON_WHELP_ART = [
	{ style: "normal" as const, image: "/cards/img/dragon_whelp.webp" },
	{ style: "foil" as const, image: "/cards/img/dragon_whelp.webp" },
	{ style: "fullart" as const, image: "/cards/img/dragon_whelp.webp" },
	{ style: "manga" as const, image: "/cards/img/dragon_whelp_manga.webp" },
];

export const DragonWhelpArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{DRAGON_WHELP_ART.map(({ style, image }) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("dragon_whelp")} image={image} style={style} rarity="epic" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(DRAGON_WHELP_ART.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Squire art in its three printings (normal, foil, fullart) at detail size. */
const SQUIRE_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const SquireArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{SQUIRE_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("squire")} image="/cards/img/squire.webp" style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(SQUIRE_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Dragon Egg art in four printings (normal, foil, fullart, manga) at detail size. */
const DRAGON_EGG_ART = [
	{ style: "normal" as const, image: "/cards/img/dragon_egg.webp" },
	{ style: "foil" as const, image: "/cards/img/dragon_egg.webp" },
	{ style: "fullart" as const, image: "/cards/img/dragon_egg.webp" },
	{ style: "manga" as const, image: "/cards/img/dragon_egg_manga.webp" },
];

export const DragonEggArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{DRAGON_EGG_ART.map(({ style, image }) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("dragon_egg")} image={image} style={style} rarity="rare" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(DRAGON_EGG_ART.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Goblin Queen art in four printings (normal, foil, fullart, manga) at detail size. */
const GOBLIN_QUEEN_ART = [
	{ style: "normal" as const, image: "/cards/img/goblin_queen.webp" },
	{ style: "foil" as const, image: "/cards/img/goblin_queen.webp" },
	{ style: "fullart" as const, image: "/cards/img/goblin_queen.webp" },
	{ style: "manga" as const, image: "/cards/img/goblin_queen_manga.webp" },
];

export const GoblinQueenArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{GOBLIN_QUEEN_ART.map(({ style, image }) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("goblin_queen")} image={image} style={style} rarity="epic" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(GOBLIN_QUEEN_ART.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Shadow Assassin art in its three printings (normal, foil, fullart) at detail size. */
const SHADOW_ASSASSIN_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const ShadowAssassinArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{SHADOW_ASSASSIN_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("shadow_assassin")} image="/cards/img/shadow_assassin.webp" style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(SHADOW_ASSASSIN_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Elf Archer art in its three printings (normal, foil, fullart) at detail size. */
const ELF_ARCHER_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const ElfArcherArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{ELF_ARCHER_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("elf_archer")} image="/cards/img/elf_archer.webp" style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(ELF_ARCHER_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Dark Elf art in its three printings (normal, foil, fullart) at detail size. */
const DARK_ELF_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const DarkElfArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{DARK_ELF_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("dark_elf")} image="/cards/img/dark_elf.webp" style={style} rarity="common" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(DARK_ELF_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Treant art in its three printings (normal, foil, fullart) at detail size. */
const TREANT_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const TreantArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{TREANT_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("treant")} image="/cards/img/treant.webp" style={style} rarity="rare" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(TREANT_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Goblin King art in four printings (normal, foil, fullart, manga) at detail size. */
const GOBLIN_KING_ART = [
	{ style: "normal" as const, image: "/cards/img/goblin_king.webp" },
	{ style: "foil" as const, image: "/cards/img/goblin_king.webp" },
	{ style: "fullart" as const, image: "/cards/img/goblin_king.webp" },
	{ style: "manga" as const, image: "/cards/img/goblin_king_manga.webp" },
];

export const GoblinKingArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{GOBLIN_KING_ART.map(({ style, image }) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("goblin_king")} image={image} style={style} rarity="legendary" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(GOBLIN_KING_ART.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Dark Knight art in its three printings (normal, foil, fullart) at detail size. */
const DARK_KNIGHT_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const DarkKnightArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{DARK_KNIGHT_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("dark_knight")} image="/cards/img/dark_knight.webp" style={style} rarity="epic" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(DARK_KNIGHT_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Battle Mage art in its three printings (normal, foil, fullart) at detail size. */
const BATTLE_MAGE_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const BattleMageArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{BATTLE_MAGE_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("battle_mage")} image="/cards/img/battle_mage.webp" style={style} rarity="rare" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(BATTLE_MAGE_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/** The owner's Stone Golem art in its three printings (normal, foil, fullart) at detail size. */
const STONE_GOLEM_STYLES: PrintingStyle[] = ["normal", "foil", "fullart"];

export const StoneGolemArt: Story = {
	render: () => (
		<Flex p="6" gap="8" wrap="wrap" align="flex-start">
			{STONE_GOLEM_STYLES.map((style) => (
				<Labeled key={style} caption={PRINTING_LABEL[style]}>
					<Box w="280px">
						<CardFace card={card("stone_golem")} image="/cards/img/stone_golem.webp" style={style} rarity="rare" size="detail" />
					</Box>
				</Labeled>
			))}
		</Flex>
	),
	play: async ({ canvasElement }) => {
		await waitFor(() => {
			const images = [...canvasElement.querySelectorAll("img")];
			expect(images).toHaveLength(STONE_GOLEM_STYLES.length);
			for (const image of images) expect(image.naturalWidth).toBeGreaterThan(0);
		});
	},
};

/**
 * Art focus (`focus_y`): the framed windows (normal, foil, manga) crop a portrait art top and bottom, so they
 * default to 20% from the top to keep a figure's head; full art stays centred (50%). A printing's `focus_y`
 * overrides both: the owner's Squire uses 10 on normal and foil.
 */
const FOCUS_STYLES: PrintingStyle[] = ["normal", "manga", "fullart"];

export const ArtFocus: Story = {
	render: () => (
		<Stack p="6" gap="4">
			{[undefined, 10].map((focusY) => (
				<Flex key={String(focusY)} gap="6" wrap="wrap" align="flex-start" data-focus-row={focusY ?? "default"}>
					{FOCUS_STYLES.map((style) => (
						<Labeled key={style} caption={`${PRINTING_LABEL[style]}, focus_y ${focusY ?? "mặc định"}`}>
							<Box w="208px">
								<CardFace card={card("squire")} image="/cards/img/squire.webp" focusY={focusY} style={style} rarity="common" size="detail" />
							</Box>
						</Labeled>
					))}
				</Flex>
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		const focus = (row: string) =>
			[...canvasElement.querySelectorAll<HTMLImageElement>(`[data-focus-row="${row}"] img`)].map((img) => [img.dataset.focusY, getComputedStyle(img).objectPosition]);
		await waitFor(() => expect(focus("default")).toHaveLength(FOCUS_STYLES.length));
		await expect(focus("default")).toEqual([
			["20", "50% 20%"],
			["20", "50% 20%"],
			["50", "50% 50%"],
		]);
		await expect(focus("10")).toEqual([
			["10", "50% 10%"],
			["10", "50% 10%"],
			["10", "50% 10%"],
		]);
	},
};
