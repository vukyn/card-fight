import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, within } from "storybook/test";
import { ReasonBubble } from "@/components/panel";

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
