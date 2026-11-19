import type { Meta, StoryContext, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import type { Skin } from "@/types";
import { card, CATALOG, SCENARIOS } from "@/fixtures";
import { AgentPanel, CardDetail, GameLog, ReasonBubble, SidePanel } from "@/components/panel";

function skinOf(context: Pick<StoryContext, "globals">): Skin {
	return context.globals.skin === "fullart" ? "fullart" : "parchment";
}

const scenario = SCENARIOS.claudeTurnAttack;

const meta = {
	title: "Panel/SidePanel",
	component: SidePanel,
	parameters: { layout: "fullscreen" },
	args: { detail: null, bubble: null, agent: null, log: null },
	render: (args, context) => (
		<Flex justify="flex-end" minH="100vh" bg="table.felt">
			<SidePanel
				{...args}
				detail={<CardDetail card={card("knight")} image={CATALOG.knight.image} skin={skinOf(context)} note="Thế tấn công" />}
				bubble={<ReasonBubble actionText="Claude summon Shield Bearer (defense)" reason="Phòng thủ chắc trước đã." />}
				agent={<AgentPanel status={scenario.agentStatus} items={scenario.agentItems} onNewGame={() => {}} />}
				log={<GameLog events={scenario.log} you={0} focused={false} />}
			/>
		</Flex>
	),
} satisfies Meta<typeof SidePanel>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Assembled: Story = {};

export const NothingUnderCursor: Story = {
	render: () => (
		<Flex justify="flex-end" minH="100vh" bg="table.felt">
			<SidePanel
				detail={<CardDetail skin="parchment" />}
				bubble={null}
				agent={<AgentPanel status="done" exitCode={0} items={[]} />}
				log={<GameLog events={[]} you={0} focused />}
			/>
		</Flex>
	),
};
