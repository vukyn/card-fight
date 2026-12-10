import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, waitFor, within } from "storybook/test";
import { ReasonBubble } from "@/components/panel";
import { uiLangStory } from "@/fixtures/uiLang";
import { updateSettings } from "@/hooks/useSettings";

const meta = {
	title: "Panel/ReasonBubble",
	component: ReasonBubble,
	render: (args) => (
		<Box w="72" p="3" bg="blackAlpha.500">
			<ReasonBubble {...args} />
		</Box>
	),
} satisfies Meta<typeof ReasonBubble>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithReason: Story = {
	args: { actionText: "Claude summon Shield Bearer (defense)", reason: "Phòng thủ chắc trước đã." },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByText(/Phòng thủ chắc trước đã/)).toBeInTheDocument();
	},
};

export const ReasonOnly: Story = { args: { reason: "Chưa có đòn lợi." } };

export const LongReason: Story = {
	args: {
		actionText: "Claude: Archer tấn công trực tiếp",
		reason:
			"Đối thủ chỉ còn một con thế phòng thủ và HP thấp, đánh trực tiếp để ép họ phải bỏ bài trong lượt tới thay vì giữ thế.",
	},
};

/** English: the server's mask inside a reason reads `[hidden card]`; the reason itself is the agent's, untouched. A switch to vi shows the wire mark. */
export const English: Story = {
	args: { actionText: "Claude played a card", reason: "Mình sẽ gọi [lá ẩn] rồi đánh." },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText(/Mình sẽ gọi \[hidden card\] rồi đánh\./)).toBeInTheDocument();
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvas.getByText(/Mình sẽ gọi \[lá ẩn\] rồi đánh\./)).toBeInTheDocument());
	},
};
