import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box, Flex, Heading, Text } from "@chakra-ui/react";
import { expect, within } from "storybook/test";

const SWATCHES = [
	{ token: "table.felt", hex: "#14301f" },
	{ token: "table.feltEdge", hex: "#0b1d13" },
	{ token: "table.zoneLine", hex: "#4f7a5f" },
	{ token: "cursor.ring", hex: "#ffd23f" },
	{ token: "cursor.ink", hex: "#1f1a0a" },
	{ token: "token.paper", hex: "#dce3ea" },
	{ token: "token.band", hex: "#c6cfd9" },
	{ token: "replay.arrow", hex: "#ff6b4a" },
	{ token: "agent.running", hex: "#4ade80" },
	{ token: "stat.atk", hex: "#ff7a7a" },
	{ token: "stat.def", hex: "#7ab8ff" },
	{ token: "parchment.bg", hex: "#f1e4c3" },
	{ token: "parchment.edge", hex: "#8a6d3b" },
	{ token: "parchment.ink", hex: "#2b2012" },
	{ token: "parchment.band", hex: "#e6d5ab" },
	{ token: "parchment.rim", hex: "#e2cf9f" },
	{ token: "parchment.pattern", hex: "#cfc4ab" },
	{ token: "parchment.patternAlt", hex: "#ddd3bb" },
	{ token: "fullart.frame", hex: "#2d3340" },
	{ token: "fullart.atk", hex: "#c43d1a" },
	{ token: "fullart.def", hex: "#1f6fbf" },
	{ token: "fullart.pattern", hex: "#3b4a5e" },
	{ token: "fullart.patternAlt", hex: "#334155" },
	{ token: "manga.paper", hex: "#fbfbf8" },
	{ token: "manga.ink", hex: "#111111" },
	{ token: "manga.tone", hex: "#9a9a9a" },
	{ token: "rarity.common", hex: "#7b8494" },
	{ token: "rarity.rare", hex: "#2f7fd6" },
	{ token: "rarity.epic", hex: "#9b5de5" },
	{ token: "rarity.legendary", hex: "#f2b705" },
	{ token: "cardBack.bg", hex: "#241a33" },
	{ token: "cardBack.pattern", hex: "#33264a" },
	{ token: "cardBack.edge", hex: "#c9a24a" },
	{ token: "cardBack.fg", hex: "#f3e6c4" },
	{ token: "panel.bg", hex: "#1b1f2a" },
	{ token: "panel.fg", hex: "#e8eaf0" },
	{ token: "panel.muted", hex: "#a9bdb3" },
	{ token: "log.card", hex: "#ffd23f" },
	{ token: "log.me", hex: "#6ee7b7" },
	{ token: "log.opponent", hex: "#c4b5fd" },
	{ token: "log.damage", hex: "#ff8a8a" },
	{ token: "log.heal", hex: "#4ade80" },
] as const;

function Swatch({ token, hex }: { token: string; hex: string }) {
	return (
		<Flex direction="column" gap="1" w="150px">
			{/* Label sits outside the swatch so contrast is always light-on-felt. */}
			<Box data-testid={`swatch-${token}`} h="14" rounded="md" borderWidth="1px" borderColor="panel.fg" bg={token} />
			<Text fontSize="sm" fontWeight="600">
				{token}
			</Text>
			<Text fontSize="xs" color="panel.fg">
				{hex}
			</Text>
		</Flex>
	);
}

function Theme() {
	return (
		<Box p="8" display="flex" flexDirection="column" gap="6">
			<Heading as="h1" size="2xl">
				Bàn đấu — bảng màu
			</Heading>
			<Flex wrap="wrap" gap="6">
				{SWATCHES.map((swatch) => (
					<Swatch key={swatch.token} {...swatch} />
				))}
			</Flex>
			<Box p="6" rounded="lg" bg="parchment.bg" color="parchment.ink" borderWidth="3px" borderColor="parchment.edge" maxW="md">
				<Text fontFamily="parchment" fontSize="xl" fontWeight="700">
					Rồng Lửa Cổ Đại
				</Text>
				<Text fontFamily="parchment">Triệu hồi: gây 2 sát thương lên mọi quái thú đối phương. Ưu tiên ẩn mình, bất khuất.</Text>
			</Box>
			<Flex gap="6" fontSize="2xl" fontWeight="700">
				<Text color="stat.atk">ATK 1800</Text>
				<Text color="stat.def">DEF 1200</Text>
			</Flex>
			<Text>Be Vietnam Pro: ệ ẩ ỗ ữ ơ ư đ — Quá trình ra quân thật nhanh.</Text>
		</Box>
	);
}

const meta = {
	title: "Theme/Tokens",
	component: Theme,
} satisfies Meta<typeof Theme>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Palette: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		// A mistyped token resolves to no colour: assert every swatch computed one.
		for (const { token } of SWATCHES) {
			const swatch = canvas.getByTestId(`swatch-${token}`);
			await expect(getComputedStyle(swatch).backgroundColor).not.toBe("rgba(0, 0, 0, 0)");
		}
	},
};
