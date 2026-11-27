import type { ReactNode } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box, Flex, Heading, Stack, Text } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import type { Card, PrintingStyle, Rarity } from "@/types";
import { card, CATALOG, KEYWORDS, STYLES } from "@/fixtures";
import { PRINTING_LABEL, SPELL_KIND_LABEL, type FrameType, type SpellKind } from "@/utils";
import { CardFace } from "./CardFace";
import { RulesText } from "./RulesText";
import { CARD_BOX, type CardSize } from "./faceProps";

/*
 * One frame per card type, Quái / Phép / Bẫy, on the real faces (owner-approved 2026-11-26, RUL-011).
 *
 * The type reads by colour, never by a word: Phép azure, Bẫy magenta-rose, on the border, rim, bands,
 * art window edge and footer strip. Shape cues keep it readable where colour cannot (colorless, manga,
 * colour-blind players):
 *   1. Footer: a monster keeps its ATK/DEF; a spell or trap has a thin, empty strip of its tone.
 *   2. Type emblem leading the name row: Phép = circle with its kind's icon (sparkle Dùng ngay, sword
 *      Trang bị, mountain Môi trường); Bẫy = square with a warning triangle.
 *   3. Art window: Quái a rectangle, Phép an arched top, Bẫy cut corners; on full art the whole art layer.
 */

// ---------------------------------------------------------------------------------------------
// Fixtures: the spec's 1b examples (Gust, Iron Sword, Ancient Forest), Lucky Rummage, and traps. No real
// card is equip, environment or a trap yet, so these live here rather than in the shared fixtures.
// ---------------------------------------------------------------------------------------------

interface Entry {
	card: Card;
	type: FrameType;
	/** A spell's kind; null for a trap (no trap kinds yet). */
	kind: SpellKind | null;
	rarity: Rarity;
	image?: string;
}

function entry(id: string, name: string, type: FrameType, kind: SpellKind | null, text: string, rarity: Rarity, image?: string): Entry {
	const base: Card = {
		id,
		name,
		atk: 0,
		def: 0,
		effects: [{ trigger: type === "spell" ? "cast" : "trap", text }],
		type,
		...(kind && { spell: kind }),
	};
	return { card: base, type, kind, rarity, image };
}

const ENTRIES = {
	instant: entry("gust", "Gust", "spell", "instant", "Phá 1 lá Phép/Bẫy trên sân.", "common", "/fixtures/wolf.svg"),
	equip: entry("iron_sword", "Iron Sword", "spell", "equip", "Quái được trang bị +2 ATK.", "rare", "/fixtures/knight.svg"),
	environment: entry("ancient_forest", "Ancient Forest", "spell", "environment", "Mọi quái Phe Rừng trên sân +1 ATK.", "epic", "/fixtures/golem.svg"),
	continuous: entry("forest_labyrinth", "Forest Labyrinth", "spell", "continuous", "Tồn tại tối đa 3 lượt. Khi lá này còn trên sân, quái của đối thủ không được tấn công.", "epic", "/fixtures/golem.svg"),
	trap: entry("thorn_net", "Lưới gai", "trap", null, "khi quái đối phương tấn công: quái đó −3 ATK trong trận này.", "rare", "/fixtures/goblin.svg"),
	rummage: entry("lucky_rummage", "Lucky Rummage", "spell", "instant", "Bỏ 1 lá trên tay, rồi rút 2 lá.", "common"),
	longSpell: entry(
		"long_curse",
		"Lời Nguyền Cổ Xưa Của Vùng Đất Bị Lãng Quên",
		"spell",
		"environment",
		"Mọi quái trên sân −1 ATK. Khi lá này rời sân: mỗi người chơi rút 1 lá, rồi bỏ 1 lá trên tay. Chỉ một lá Môi trường trên sân của mỗi người.",
		"legendary",
		"/fixtures/dragon.svg",
	),
	longTrap: entry(
		"long_trap",
		"Hố Sâu Không Đáy Của Kẻ Phản Bội",
		"trap",
		null,
		"khi đối phương Triệu hồi ĐB 1 quái: phá quái đó, rồi người điều khiển nó mất 2 HP. Chỉ một lần mỗi lượt.",
		"epic",
	),
} satisfies Record<string, Entry>;

const ROW_ENTRIES: Entry[] = [ENTRIES.instant, ENTRIES.equip, ENTRIES.environment, ENTRIES.continuous, ENTRIES.trap];

/** What each emblem must be called and draw (`data-icon`), per spell kind or trap. */
const EXPECTED_EMBLEM: Record<SpellKind | "trap", { label: string; icon: string }> = {
	instant: { label: "Lá Phép", icon: "sparkles" },
	equip: { label: "Lá Phép Trang bị", icon: "sword" },
	environment: { label: "Lá Phép Môi trường", icon: "mountain" },
	continuous: { label: "Lá Phép Liên tục", icon: "hourglass" },
	trap: { label: "Lá Bẫy", icon: "triangle-alert" },
};

// ---------------------------------------------------------------------------------------------
// Layout helpers.
// ---------------------------------------------------------------------------------------------

function Labeled({ caption, children }: { caption: string; children: ReactNode }) {
	return (
		<Flex direction="column" align="center" gap="1">
			{children}
			<Text fontSize="xs" color="panel.fg" textAlign="center">
				{caption}
			</Text>
		</Flex>
	);
}

const DETAIL_W = "180px";

function sized(size: CardSize, node: ReactNode) {
	return size === "detail" ? <Box w={DETAIL_W}>{node}</Box> : node;
}

/** A monster beside the spell kinds and the trap, at one size. */
function TypeRow({ style, size, withArt = true, entries = ROW_ENTRIES }: { style: PrintingStyle; size: CardSize; withArt?: boolean; entries?: Entry[] }) {
	const monsterArt = withArt ? CATALOG.knight.printings.find((printing) => printing.style === style)?.image : undefined;
	return (
		<Flex gap="4" align="flex-end" wrap="wrap" data-type-row={size}>
			<Labeled caption="Quái">{sized(size, <CardFace card={card("knight", style)} image={monsterArt} style={style} rarity="epic" size={size} keywords={KEYWORDS} />)}</Labeled>
			{entries.map((e) => (
				<Labeled key={e.card.id} caption={e.kind ? `Phép · ${SPELL_KIND_LABEL[e.kind]}` : "Bẫy"}>
					{sized(size, <CardFace card={e.card} image={withArt ? e.image : undefined} style={style} rarity={e.rarity} size={size} keywords={KEYWORDS} />)}
				</Labeled>
			))}
		</Flex>
	);
}

const SIZES: CardSize[] = ["board", "hand", "detail"];

function StyleBlock({ style }: { style: PrintingStyle }) {
	return (
		<Stack gap="4" data-printing-block={style}>
			<Heading as="h2" size="sm">
				{PRINTING_LABEL[style]}
			</Heading>
			{SIZES.map((size) => (
				<Stack key={size} gap="1">
					<Text fontSize="xs" color="panel.muted">
						{size === "detail" ? `detail (${DETAIL_W})` : `${size} (${CARD_BOX[size].w}×${CARD_BOX[size].h})`}
					</Text>
					<TypeRow style={style} size={size} />
				</Stack>
			))}
		</Stack>
	);
}

// The stat row a strip replaces is `stat * 1.35` tall: board 11px, hand 12px, detail clamp(11px, 6.5cqw, 19px).
const OLD_ROW_H: Record<Exclude<CardSize, "detail">, number> = { board: 11 * 1.35, hand: 12 * 1.35 };

/**
 * No type or kind words on any face at any size; the footer is a thin, empty strip well under the
 * stat row it replaces; the kind lives in the emblem's icon and its accessible name; every spell
 * and trap face has exactly one emblem and one strip.
 */
async function expectTypeFrames(canvasElement: HTMLElement) {
	const faces = [...canvasElement.querySelectorAll<HTMLElement>("[data-card]")].filter((face) => face.querySelector("[data-type-emblem]"));
	await expect(faces.length).toBeGreaterThan(0);
	for (const face of faces) {
		await expect(face.textContent).not.toMatch(/PHÉP|BẪY/);
		// The kind words may sit in a detail face's rules text, never anywhere on a table face.
		if (face.dataset.size !== "detail") await expect(face.textContent).not.toMatch(/Dùng ngay|Trang bị|Môi trường/);
		await expect(face.querySelectorAll("[data-type-emblem]").length).toBe(1);
		await expect(face.querySelectorAll("[data-type-line]").length).toBe(1);
		await expect(face.querySelector("[data-atk-value]")).toBeNull();
	}
	const lines = [...canvasElement.querySelectorAll<HTMLElement>("[data-type-line]")];
	await expect(lines.length).toBe(faces.length);
	for (const line of lines) {
		await expect(line.getAttribute("aria-hidden")).toBe("true");
		await expect(line.childElementCount).toBe(0);
		await expect((line.textContent ?? "").trim()).toBe("");
		const face = line.closest<HTMLElement>("[data-size]")!;
		const size = face.dataset.size as CardSize;
		const old = size === "detail" ? Math.min(Math.max(11, 0.065 * face.getBoundingClientRect().width), 19) * 1.35 : OLD_ROW_H[size];
		await expect(line.getBoundingClientRect().height).toBeLessThan(old * 0.65);
		await expect(line.getBoundingClientRect().height).toBeGreaterThan(0);
	}
	for (const emblem of canvasElement.querySelectorAll<HTMLElement>("[data-type-emblem]")) {
		const type = emblem.dataset.typeEmblem as FrameType;
		const expected = EXPECTED_EMBLEM[type === "trap" ? "trap" : ((emblem.dataset.kind as SpellKind | undefined) ?? "instant")];
		await expect(emblem.getAttribute("role")).toBe("img");
		await expect(emblem.getAttribute("aria-label")).toBe(expected.label);
		await expect(emblem.dataset.icon).toBe(expected.icon);
		const svg = emblem.querySelector("svg")!;
		await expect(svg.getAttribute("aria-hidden")).toBe("true");
		// Legible at board size: the icon keeps its 9px box.
		await expect(svg.getBoundingClientRect().height).toBeGreaterThanOrEqual(8.5);
	}
	// Each art window takes the shape of its type.
	for (const face of faces) {
		const type = face.querySelector<HTMLElement>("[data-type-emblem]")!.dataset.typeEmblem;
		await expect(face.querySelector(`[data-window="${type}"]`)).not.toBeNull();
	}
}

/** Monsters keep their stats and never get an emblem, a strip or a shaped window. */
async function expectPlainMonsters(canvasElement: HTMLElement, count: number) {
	const monsters = [...canvasElement.querySelectorAll<HTMLElement>('[data-card="knight"]')];
	await expect(monsters.length).toBe(count);
	for (const monster of monsters) {
		await expect(monster.querySelector("[data-type-emblem], [data-type-line], [data-window]")).toBeNull();
		await expect(monster).toHaveTextContent(/ATK/);
	}
}

// ---------------------------------------------------------------------------------------------

const meta = {
	title: "Card/CardTypeFrames",
	component: CardFace,
	args: { card: card("knight"), style: "normal", size: "hand" },
	parameters: {
		docs: {
			description: {
				component: [
					"A frame per card type (Quái / Phép / Bẫy) on the real faces. The type reads by colour, never a word: Phép azure (`card.spell*`),",
					"Bẫy magenta-rose (`card.trap*`), on the border, rim, bands, art window edge and footer. A spell or trap's footer is a thin, empty",
					"`TypeFooter` strip in place of ATK/DEF. `TypeEmblem` leads the name row: Phép = circle with its kind's icon (sparkle Dùng ngay,",
					"sword Trang bị, mountain Môi trường), Bẫy = square with a warning triangle; its label (\"Lá Phép\", \"Lá Phép Trang bị\", …) is",
					"the accessible type name. The art window is arched (Phép) or has cut corners (Bẫy); on full art the whole art layer.",
				].join("\n"),
			},
		},
	},
} satisfies Meta<typeof CardFace>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Every printing, every size: Quái beside Phép (each kind) and Bẫy. */
export const AllPrintings: Story = {
	render: () => (
		<Stack p="6" gap="10">
			{STYLES.map((style) => (
				<StyleBlock key={style} style={style} />
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		await expectTypeFrames(canvasElement);
		await expectPlainMonsters(canvasElement, STYLES.length * SIZES.length);
	},
};

export const Normal: Story = { render: () => <Box p="6"><StyleBlock style="normal" /></Box> };
export const Foil: Story = { render: () => <Box p="6"><StyleBlock style="foil" /></Box> };
export const FullArt: Story = { render: () => <Box p="6"><StyleBlock style="fullart" /></Box> };
export const Manga: Story = {
	render: () => <Box p="6"><StyleBlock style="manga" /></Box>,
	parameters: { docs: { description: { story: "Black and white: the emblem goes ink, the window keeps its shape; the footer strip is the one spot of colour." } } },
	play: async ({ canvasElement }) => {
		for (const emblem of canvasElement.querySelectorAll<HTMLElement>("[data-type-emblem]")) {
			await expect(getComputedStyle(emblem).backgroundColor).toBe("rgb(17, 17, 17)");
		}
	},
};
export const Colorless: Story = {
	render: () => <Box p="6"><StyleBlock style="colorless" /></Box>,
	parameters: { docs: { description: { story: "The colour-blind check: with every hue gone, the type still reads from the emblem shape, the window shape and the footer (one strip vs two stat pills)." } } },
};

/** The smallest size only, every printing: what a crowded table shows. */
export const SmallestSize: Story = {
	render: () => (
		<Stack p="6" gap="5">
			{STYLES.map((style) => (
				<Stack key={style} gap="1" data-printing-block={style}>
					<Heading as="h2" size="xs">
						{PRINTING_LABEL[style]}
					</Heading>
					<TypeRow style={style} size="board" />
				</Stack>
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		await expectTypeFrames(canvasElement);
		const canvas = within(canvasElement);
		// Each emblem names its type, and the kind for a non-default spell, for screen readers.
		await expect(canvas.getAllByRole("img", { name: "Lá Phép" }).length).toBe(STYLES.length);
		await expect(canvas.getAllByRole("img", { name: "Lá Phép Trang bị" }).length).toBe(STYLES.length);
		await expect(canvas.getAllByRole("img", { name: "Lá Phép Môi trường" }).length).toBe(STYLES.length);
		await expect(canvas.getAllByRole("img", { name: "Lá Bẫy" }).length).toBe(STYLES.length);
		// The type colours themselves, read off the normal printing's frames.
		const normal = canvasElement.querySelector<HTMLElement>('[data-printing-block="normal"]')!;
		// CardFace's box > its size box > the face's own root, which draws the border.
		const borderOf = (id: string) => getComputedStyle(normal.querySelector<HTMLElement>(`[data-card="${id}"] > div > div`)!).borderTopColor;
		await expect(borderOf("gust")).toBe("rgb(10, 92, 140)");
		await expect(borderOf("thorn_net")).toBe("rgb(154, 22, 96)");
	},
};

/** Long names and long rules: the name truncates on the table, the footer never grows, the detail rules shrink. */
export const LongName: Story = {
	render: () => (
		<Stack p="6" gap="6">
			{(["normal", "fullart", "manga"] as PrintingStyle[]).map((style) => (
				<Stack key={style} gap="2" data-printing-block={style}>
					<Heading as="h2" size="sm">
						{PRINTING_LABEL[style]}
					</Heading>
					{SIZES.map((size) => (
						<TypeRow key={size} style={style} size={size} entries={[ENTRIES.longSpell, ENTRIES.longTrap]} />
					))}
				</Stack>
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => expectTypeFrames(canvasElement),
};

/**
 * The shipped spells' names at detail size, in the catalog's 208px column and the narrower 180px one: the
 * name shrinks to fit beside the type emblem instead of ending in "…" ("Lucky Rummage" used to).
 */
export const SpellNamesFitDetail: Story = {
	render: () => (
		<Stack p="6" gap="4">
			{(["208px", DETAIL_W] as const).map((w) => (
				<Flex key={w} gap="4" wrap="wrap">
					{(["normal", "fullart", "manga"] as PrintingStyle[]).flatMap((style) =>
						[ENTRIES.rummage, ENTRIES.environment, ENTRIES.equip, ENTRIES.instant].map((e) => (
							<Box key={`${style}-${e.card.id}`} w={w}>
								<CardFace card={e.card} style={style} rarity={e.rarity} size="detail" keywords={KEYWORDS} />
							</Box>
						)),
					)}
				</Flex>
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		await document.fonts.ready;
		const names = [...canvasElement.querySelectorAll<HTMLElement>("[data-size='detail'] [title]")].filter((el) =>
			["Lucky Rummage", "Ancient Forest", "Iron Sword", "Gust"].includes(el.title),
		);
		await expect(names.length).toBe(2 * 3 * 4);
		for (const name of names) await expect(name.scrollWidth, `${name.title} is cut`).toBeLessThanOrEqual(name.clientWidth);
	},
};

/** No art: the window shapes still read on the pattern (spells have no art in the real data yet). */
export const NoArt: Story = {
	render: () => (
		<Stack p="6" gap="6">
			{STYLES.map((style) => (
				<Stack key={style} gap="2" data-printing-block={style}>
					<Heading as="h2" size="sm">
						{PRINTING_LABEL[style]}
					</Heading>
					<TypeRow style={style} size="hand" withArt={false} entries={[ENTRIES.rummage, ENTRIES.equip, ENTRIES.environment, ENTRIES.trap]} />
				</Stack>
			))}
		</Stack>
	),
	play: async ({ canvasElement }) => {
		await expect(canvasElement.querySelectorAll('[data-art="image"]').length).toBe(0);
		await expectTypeFrames(canvasElement);
	},
};

function KeywordSample({ cardValue, light }: { cardValue: Card; light: boolean }) {
	return (
		<Box px="3" py="2" rounded="4px" bg={light ? "parchment.band" : "panel.bg"} color={light ? "parchment.ink" : "panel.fg"} fontSize="sm" maxW="320px">
			<RulesText card={cardValue} keywords={KEYWORDS} tone={light ? "light" : "dark"} />
		</Box>
	);
}

/** "Kích hoạt" (cast) takes the spell's azure, well apart from the violet "Xuống mộ" (graveyard), on light faces and the dark panel. */
export const KeywordColours: Story = {
	render: () => (
		<Flex p="6" gap="3" wrap="wrap">
			{[true, false].map((light) => (
				<Stack key={String(light)} gap="2">
					<KeywordSample cardValue={card("goblin_scout")} light={light} />
					<KeywordSample cardValue={card("lucky_rummage")} light={light} />
				</Stack>
			))}
		</Flex>
	),
};
