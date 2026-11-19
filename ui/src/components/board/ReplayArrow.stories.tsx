import { useLayoutEffect, useRef, useState } from "react";
import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { Box, Flex, Stack } from "@chakra-ui/react";
import { expect, waitFor } from "storybook/test";
import type { Skin, Stance, Unit } from "@/types";
import { card, CATALOG } from "@/fixtures";
import { FieldRow, ReplayArrow } from "@/components/board";

function skinOf(context: Pick<StoryContext, "globals">): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

function unit(id: string, stance: Stance): Unit {
	return { card: card(id), stance, summoned_turn: 1, attacked: false, stance_changed: false };
}

/** Claude's Archer (top row, slot 2) attacks your Wolf Pup (bottom row, slot 1). */
function Demo({ skin }: { skin: Skin }) {
	const root = useRef<HTMLDivElement>(null);
	const [rects, setRects] = useState<{ from: DOMRect; to: DOMRect }>();

	useLayoutEffect(() => {
		const from = root.current?.querySelector('[data-owner="opponent"] [data-zone="1"]');
		const to = root.current?.querySelector('[data-owner="me"] [data-zone="0"]');
		if (from && to) setRects({ from: from.getBoundingClientRect(), to: to.getBoundingClientRect() });
	}, []);

	return (
		<Stack ref={root} p="8" gap="16" align="center">
			<FieldRow owner="opponent" slots={3} skin={skin} catalog={CATALOG} units={[unit("shield_bearer", "defense"), unit("archer", "attack")]} usedIdxs={[1]} />
			<FieldRow owner="me" slots={3} skin={skin} catalog={CATALOG} units={[unit("wolf_pup", "attack"), unit("stone_golem", "defense")]} />
			{rects && <ReplayArrow from={rects.from} to={rects.to} />}
		</Stack>
	);
}

const box = (x: number, y: number) => new DOMRect(x, y, 80, 112);

const meta = {
	title: "Board/ReplayArrow",
	component: ReplayArrow,
	args: { from: box(200, 80), to: box(520, 360) },
} satisfies Meta<typeof ReplayArrow>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OnTable: Story = {
	render: (_args, context) => <Demo skin={skinOf(context)} />,
	play: async ({ canvasElement }) => {
		await waitFor(() => expect(canvasElement.querySelector('[data-testid="replay-arrow"] path[d^="M"]')).not.toBeNull());
	},
};

/** Direct attack: from a monster up to the opponent's HP box. */
export const Direct: Story = {
	render: (args) => (
		<Box position="relative" h="100dvh">
			<Flex position="absolute" left="520px" top="40px" px="3" py="1" rounded="md" bg="blackAlpha.600">
				Claude HP 30
			</Flex>
			<ReplayArrow {...args} from={box(240, 420)} to={new DOMRect(520, 40, 120, 32)} />
		</Box>
	),
};
