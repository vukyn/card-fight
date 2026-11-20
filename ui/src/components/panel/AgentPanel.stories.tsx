import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";
import { Box } from "@chakra-ui/react";
import { expect, fn, userEvent, within } from "storybook/test";
import { SCENARIOS } from "@/fixtures";
import { AgentPanel } from "@/components/panel";
import { useAgentView } from "@/hooks";
import type { AgentView } from "@/utils";

/** Pins the persisted view for a story so stories do not leak into each other. */
function ForceView({ view, children }: { view: AgentView; children: React.ReactNode }) {
	const { setView } = useAgentView();
	useEffect(() => setView(view), [setView, view]);
	return <>{children}</>;
}

const STREAM = [
	...SCENARIOS.myMain1.agentItems,
	{ kind: "tool_result" as const, text: '{"status":"ok","phase":"draw"}' },
];

const meta = {
	title: "Panel/AgentPanel",
	component: AgentPanel,
	args: { status: "running", items: STREAM, onNewGame: fn(), onRestart: fn() },
	render: (args, context) => (
		<ForceView view={(context.parameters.agentView as AgentView | undefined) ?? "advanced"}>
			<Box w="72" p="3" bg="blackAlpha.500">
				<AgentPanel {...args} />
			</Box>
		</ForceView>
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

export const Basic: Story = {
	parameters: { agentView: "basic" },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Chưa có đòn lợi.")).toBeInTheDocument();
		await expect(canvas.getByText("end_turn")).toBeInTheDocument();
		await expect(canvas.getByText(/Shield Bearer/)).toBeInTheDocument();
		await expect(canvas.queryByText(/"status"/)).toBeNull();
		await expect(canvas.queryByText(/đang suy nghĩ/)).toBeNull();
		await expect(canvas.queryByText(/kết quả/)).toBeNull();
		await expect(canvas.getByText("claude")).toBeInTheDocument();
		await expect(canvas.getByRole("status")).toHaveTextContent("Agent: đang chạy");
	},
};

export const Advanced: Story = {
	parameters: { agentView: "advanced" },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText(/kết quả:/)).toBeInTheDocument();
		await expect(canvas.getByText(/play\(end_turn\)/)).toBeInTheDocument();
		await expect(canvas.getByText(/đang suy nghĩ/)).toBeInTheDocument();
	},
};

export const Toggle: Story = {
	parameters: { agentView: "basic" },
	args: { items: [...STREAM, { kind: "init", text: "claude-sonnet-5-5" }] },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		const toggle = await canvas.findByRole("switch");
		await expect(toggle).toHaveAttribute("aria-checked", "false");
		await expect(canvas.getByText("claude-sonnet-5-5")).toBeInTheDocument();
		await expect(canvas.queryByText(/kết quả:/)).toBeNull();
		await userEvent.click(toggle);
		await expect(await canvas.findByText(/kết quả:/)).toBeInTheDocument();
		await expect(toggle).toHaveAttribute("aria-checked", "true");
		try {
			await expect(window.localStorage.getItem("cardfight.agentView")).toBe("advanced");
		} catch (error) {
			if (error instanceof DOMException) return; // storage blocked: persistence is optional
			throw error;
		}
		await userEvent.click(toggle);
		await expect(canvas.queryByText(/kết quả:/)).toBeNull();
	},
};

export const NoInitYet: Story = {
	parameters: { agentView: "basic" },
	args: { items: [] },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByRole("switch")).toBeInTheDocument();
		await expect(canvas.queryByLabelText("Model của agent")).toBeNull();
	},
};
