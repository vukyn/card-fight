import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { ConfirmDialog } from "@/components/duel";
import { uiLangStory } from "@/fixtures";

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

/** Focus starts on Cancel: a stray Enter cancels, never confirms. */
export const EnterCancels: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("alertdialog", { name: "Ván này chưa xong" });
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await userEvent.keyboard("{Enter}");
		await expect(args.onCancel).toHaveBeenCalled();
		await expect(args.onConfirm).not.toHaveBeenCalled();
	},
};

/** Confirming takes a deliberate Tab to the destructive button, then Enter. */
export const TabEnterConfirms: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("alertdialog");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await userEvent.tab();
		await expect(within(dialog).getByRole("button", { name: "Bỏ ván" })).toHaveFocus();
		await userEvent.keyboard("{Enter}");
		await expect(args.onConfirm).toHaveBeenCalledOnce();
		await expect(args.onCancel).not.toHaveBeenCalled();
	},
};

/** Esc cancels. */
export const EscCancels: Story = {
	play: async ({ args }) => {
		const dialog = await within(document.body).findByRole("alertdialog");
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Huỷ" })).toHaveFocus());
		await userEvent.keyboard("{Escape}");
		await expect(args.onCancel).toHaveBeenCalledOnce();
		await expect(args.onConfirm).not.toHaveBeenCalled();
	},
};

/** Without explicit labels the buttons are the English defaults. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	args: { title: "Unfinished match", body: "Drop it and start a new match?", confirmLabel: undefined },
	play: async () => {
		const dialog = await within(document.body).findByRole("alertdialog", { name: "Unfinished match" });
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "Cancel" })).toBeVisible());
		await waitFor(() => expect(within(dialog).getByRole("button", { name: "OK" })).toBeVisible());
	},
};
