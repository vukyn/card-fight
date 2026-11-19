import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, fn, userEvent, within } from "storybook/test";
import { SCENARIOS } from "@/fixtures";
import { AgentPanel } from "@/components/panel";

const meta = {
	title: "Panel/AgentPanel",
	component: AgentPanel,
	args: { status: "running", items: SCENARIOS.myMain1.agentItems, onNewGame: fn(), onRestart: fn() },
	render: (args) => (
		<Box w="72" p="3" bg="blackAlpha.500">
			<AgentPanel {...args} />
		</Box>
	),
} satisfies Meta<typeof AgentPanel>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Running: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("status")).toHaveTextContent("Agent: đang chạy");
		await expect(canvas.getByText(/play\(end_turn\)/)).toBeInTheDocument();
		await expect(canvas.queryByText("Khởi động lại agent")).toBeNull();
	},
};

export const Stopped: Story = {
	args: {
		status: "stopped",
		exitCode: 1,
		items: SCENARIOS.agentStopped.agentItems,
		stderr: "claude: error: session expired\n  at run (cli.js:12)",
	},
	play: async ({ args, canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("status")).toHaveTextContent("Agent: đã dừng (exit 1)");
		await userEvent.click(canvas.getByRole("button", { name: "Khởi động lại agent" }));
		await expect(args.onRestart).toHaveBeenCalledOnce();
	},
};

export const Done: Story = {
	args: {
		status: "done",
		exitCode: 0,
		items: [...SCENARIOS.myMain1.agentItems, { kind: "tool_result", text: "ok: turn ended\nphase=draw" }, { kind: "result" }],
	},
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("status")).toHaveTextContent("Agent: xong (exit 0)");
	},
};

export const Empty: Story = { args: { items: [] } };

export const LongStream: Story = {
	args: {
		items: Array.from({ length: 12 }, (_, index) => ({
			kind: "text" as const,
			text: `Bước ${index + 1}: cân nhắc nước đi tiếp theo của lượt này.`,
		})),
	},
};
