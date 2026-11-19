import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { ConfirmDialog } from "@/components/duel";

const meta = {
	title: "Duel/ConfirmDialog",
	component: ConfirmDialog,
	args: {
		open: true,
		title: "Ván này chưa xong",
		body: "Bỏ ván (dừng agent) và tạo ván mới?",
		confirmLabel: "Bỏ ván",
		onConfirm: fn(),
		onCancel: fn(),
	},
} satisfies Meta<typeof ConfirmDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Focus starts on the confirm button: Enter confirms. */
export const EnterConfirms: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("alertdialog", { name: "Ván này chưa xong" });
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Bỏ ván" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(args.onConfirm).toHaveBeenCalledOnce();
		await expect(args.onCancel).not.toHaveBeenCalled();
	},
};

/** Esc cancels. */
export const EscCancels: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("alertdialog");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Bỏ ván" })).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await expect(args.onCancel).toHaveBeenCalledOnce();
		await expect(args.onConfirm).not.toHaveBeenCalled();
	},
};
