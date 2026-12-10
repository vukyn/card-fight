import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect } from "react";
import { Box } from "@chakra-ui/react";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { SCENARIOS } from "@/fixtures";
import { AgentPanel } from "@/components/panel";
import { useAgentView } from "@/hooks";
import { uiLangStory } from "@/fixtures/uiLang";
import { updateSettings } from "@/hooks/useSettings";
import { SETTINGS_STORAGE_KEY, type AgentView } from "@/utils";
import type { AgentItem } from "@/types";

/** Pins the persisted view for a story so stories do not leak into each other. */
function ForceView({ view, children }: { view: AgentView; children: React.ReactNode }) {
	const { setView } = useAgentView();
	useEffect(() => setView(view), [setView, view]);
	return <>{children}</>;
}

const STREAM = [
	...SCENARIOS.myMain1.agentItems,
	{ kind: "tool_result" as const }, // the server never forwards a result's payload (WEB-004)
];

const meta = {
	title: "Panel/AgentPanel",
	component: AgentPanel,
	args: { status: "running", items: STREAM, onRestart: fn() },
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
		items: [...SCENARIOS.myMain1.agentItems, { kind: "tool_result" }, { kind: "result" }],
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

const MIXED: AgentItem[] = [
	{ kind: "init", text: "claude-sonnet-5-5" },
	{ kind: "thinking" },
	{ kind: "tool_use", tool: "mcp__cardfight__get_state", input: {} },
	{ kind: "tool_result" },
	{ kind: "tool_result", text: '[lỗi] illegal action "choose:…".' },
	{ kind: "text", text: "Mình giữ thế phòng thủ." },
	{ kind: "tool_use", tool: "mcp__cardfight__play", input: { action_id: "end_turn", reason: "Chưa có đòn lợi." } },
	{ kind: "tool_use", tool: "mcp__cardfight__replay", input: { action_id: "x", reason: "không phải play" } },
	{ kind: "tool_use", tool: "mcp__cardfight__play", input: {} },
	{ kind: "tool_use", tool: "mcp__cardfight__play", input: { action_id: "" } },
];

export const Basic: Story = {
	parameters: { agentView: "basic" },
	args: { items: MIXED },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("Mình giữ thế phòng thủ.")).toBeInTheDocument();
		const reason = canvas.getByText("Chưa có đòn lợi.");
		await expect(reason).toHaveStyle({ fontWeight: "700" });
		const line = reason.closest("[data-testid='play-line']") as HTMLElement;
		await expect(within(line).getByText("end_turn")).toBeInTheDocument();
		await expect(canvas.getAllByTestId("play-line")).toHaveLength(1);
		await expect(canvas.queryByText(/đang suy nghĩ/)).toBeNull();
		await expect(canvas.queryByText(/get_state/)).toBeNull();
		await expect(canvas.queryByText(/\[lỗi\]/)).toBeNull();
		await expect(canvas.queryByText(/kết quả/)).toBeNull();
		await expect(canvas.queryByText(/Agent khởi động/)).toBeNull();
		await expect(canvas.queryByText(/không phải play/)).toBeNull();
		await expect(canvas.getByLabelText("Model của agent")).toHaveTextContent("claude-sonnet-5-5");
		await expect(canvas.getByRole("status")).toHaveTextContent("Agent: đang chạy");
	},
};

export const Advanced: Story = {
	parameters: { agentView: "advanced" },
	args: { items: MIXED },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(await canvas.findByText("kết quả (ẩn: có thể chứa bài trên tay)")).toBeInTheDocument();
		await expect(canvas.getByText('[lỗi] illegal action "choose:…".')).toBeInTheDocument();
		await expect(canvas.getByText(/đang suy nghĩ/)).toBeInTheDocument();
		await expect(canvas.getByText(/get_state/)).toBeInTheDocument();
		await expect(canvas.getByText(/Agent khởi động/)).toBeInTheDocument();
		await expect(canvas.getByText(/play\(end_turn\)/)).toBeInTheDocument();
		await expect(canvas.getByText("Mình giữ thế phòng thủ.")).toBeInTheDocument();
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
		await expect(canvas.queryByText(/kết quả/)).toBeNull();
		await userEvent.click(toggle);
		await expect(await canvas.findByText(/kết quả/)).toBeInTheDocument();
		await expect(toggle).toHaveAttribute("aria-checked", "true");
		try {
			// The view persists inside the shared settings object.
			await expect(JSON.parse(window.localStorage.getItem(SETTINGS_STORAGE_KEY) ?? "{}").agentView).toBe("advanced");
		} catch (error) {
			if (error instanceof DOMException) return; // storage blocked: persistence is optional
			throw error;
		}
		await userEvent.click(toggle);
		await expect(canvas.queryByText(/kết quả/)).toBeNull();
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

const MARKED_ITEMS: AgentItem[] = [
	{ kind: "text", text: "Gọi [lá ẩn]" },
	{ kind: "text", text: "[Claude đang chọn ở bước mở màn]" },
	{ kind: "thinking" },
];

/** English: the chrome and the server's two marks read English; a live switch to vi shows the wire text, byte for byte. */
export const English: Story = {
	args: { status: "stopped", items: MARKED_ITEMS },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("status")).toHaveTextContent("Agent: stopped");
		await expect(canvas.getByText("thinking…")).toBeInTheDocument();
		await expect(canvas.getByRole("button", { name: "Restart agent" })).toBeInTheDocument();
		await expect(canvas.getByText("Gọi [hidden card]")).toBeInTheDocument();
		await expect(canvas.getByText("[Claude is choosing in the opening step]")).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvas.getByText("Gọi [lá ẩn]")).toBeInTheDocument());
		await expect(canvas.getByText("[Claude đang chọn ở bước mở màn]")).toBeInTheDocument();
		await expect(canvas.getByRole("status")).toHaveTextContent("Agent: đã dừng");
	},
};

/** Running, in English. */
export const EnglishRunning: Story = {
	args: { status: "running", items: MARKED_ITEMS },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole("status")).toHaveTextContent("Agent: running");
	},
};
