import type { Meta, StoryObj } from "@storybook/react-vite";
import { Flex } from "@chakra-ui/react";
import { card, CATALOG, SCENARIOS } from "@/fixtures";
import { cardArt } from "@/utils";
import { AgentPanel, CardDetail, GameLog, ReasonBubble, SidePanel } from "@/components/panel";

const scenario = SCENARIOS.claudeTurnAttack;

const meta = {
	title: "Panel/SidePanel",
	component: SidePanel,
	parameters: { layout: "fullscreen" },
	args: { detail: null, bubble: null, agent: null, log: null },
	render: (args) => (
		<Flex justify="flex-end" minH="100vh" bg="table.felt">
			<SidePanel
				{...args}
				detail={<CardDetail card={card("knight")} art={cardArt(CATALOG, card("knight"))} note="Thế tấn công" />}
				bubble={<ReasonBubble actionText="Claude summon Shield Bearer (defense)" reason="Phòng thủ chắc trước đã." />}
				agent={<AgentPanel status={scenario.agent.state} items={scenario.agentItems} onNewGame={() => {}} />}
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
				detail={<CardDetail />}
				bubble={null}
				agent={<AgentPanel status="done" exitCode={0} items={[]} />}
				log={<GameLog events={[]} you={0} focused />}
			/>
		</Flex>
	),
};
