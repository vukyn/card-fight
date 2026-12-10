import type { Meta, StoryObj } from "@storybook/react-vite";
import { Box } from "@chakra-ui/react";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { ChatPanel } from "@/components/panel";
import type { ChatLine, ChatStatus } from "@/types";
import { uiLangStory } from "@/fixtures/uiLang";
import { updateSettings } from "@/hooks/useSettings";

const IDLE: ChatStatus = { on: true, busy: false, left: 3 };

const line = (seq: number, from: ChatLine["from"], text: string): ChatLine => ({ seq, from, text, turn: 3 });

const CONVERSATION: ChatLine[] = [
	line(1, "me", "Sói con của tôi sẽ cắn nát hàng thủ của bạn"),
	line(2, "claude", "Cứ thử đi, Shield Bearer đang chờ sẵn đấy!"),
	line(3, "me", "gg"),
	line(4, "claude", "Còn sớm lắm, ván này còn dài."),
];

const meta = {
	title: "Panel/ChatPanel",
	component: ChatPanel,
	args: { lines: CONVERSATION, status: IDLE, onSend: fn(), onToggle: fn() },
	render: (args) => (
		<Box w="72" p="3" bg="blackAlpha.500">
			<ChatPanel {...args} />
		</Box>
	),
} satisfies Meta<typeof ChatPanel>;

export default meta;
type Story = StoryObj<typeof meta>;

const input = (canvasElement: HTMLElement) => within(canvasElement).getByRole("textbox", { name: "Tin nhắn chat" });
const sendButton = (canvasElement: HTMLElement) => within(canvasElement).getByRole("button", { name: "Gửi" });
const reason = (canvasElement: HTMLElement) => within(canvasElement).getByRole("status");

/** Locked, the input stays focusable (read-only, `aria-disabled`); only the send button is disabled. */
async function expectLocked(canvasElement: HTMLElement) {
	await expect(input(canvasElement)).toHaveAttribute("aria-disabled", "true");
	await expect(input(canvasElement)).toHaveAttribute("readonly");
	await expect(sendButton(canvasElement)).toBeDisabled();
}

/** No line yet: a hint names the key, the input is open and no lock reason shows. */
export const Empty: Story = {
	args: { lines: [] },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("Chưa có tin nào. Nhấn C để chat.")).toBeInTheDocument();
		await expect(input(canvasElement)).toBeEnabled();
		await expect(input(canvasElement)).not.toHaveAttribute("aria-disabled");
		await expect(input(canvasElement)).not.toHaveAttribute("readonly");
		await expect(reason(canvasElement)).toHaveTextContent("");
	},
};

/**
 * Your lines and Claude's are told apart. Enter sends the trimmed text once and clears the
 * input; a blank line is never sent. A mouse click on the switch asks to turn the chat off and
 * leaves focus where it was.
 */
export const Conversation: Story = {
	play: async ({ canvasElement, args }) => {
		const canvas = within(canvasElement);
		const log = canvas.getByRole("log", { name: "Tin chat" });
		await expect(log.querySelectorAll('[data-from="me"]')).toHaveLength(2);
		await expect(log.querySelectorAll('[data-from="claude"]')).toHaveLength(2);
		await expect(log).toHaveTextContent("Claude: Cứ thử đi");

		await userEvent.type(input(canvasElement), "  đánh hay đấy  {Enter}");
		await expect(args.onSend).toHaveBeenCalledTimes(1);
		await expect(args.onSend).toHaveBeenCalledWith("đánh hay đấy");
		await expect(input(canvasElement)).toHaveValue("");
		await userEvent.type(input(canvasElement), "   {Enter}");
		await expect(args.onSend).toHaveBeenCalledTimes(1);
		await expect(sendButton(canvasElement)).toBeDisabled();

		const chatSwitch = canvas.getByRole("switch", { name: "Bật chat" });
		await expect(chatSwitch).toHaveAttribute("aria-checked", "true");
		await userEvent.click(chatSwitch);
		await expect(args.onToggle).toHaveBeenCalledWith(false);
		await expect(chatSwitch).not.toHaveFocus();
	},
};

/** Chat switched off: input and send are locked with the reason; the switch turns it back on. */
export const Disabled: Story = {
	args: { status: { on: false, busy: false, left: 3 } },
	play: async ({ canvasElement, args }) => {
		await expectLocked(canvasElement);
		await expect(reason(canvasElement)).toHaveTextContent("Chat đang tắt");
		const chatSwitch = within(canvasElement).getByRole("switch", { name: "Bật chat" });
		await expect(chatSwitch).toHaveAttribute("aria-checked", "false");
		await userEvent.click(chatSwitch);
		await expect(args.onToggle).toHaveBeenCalledWith(true);
	},
};

/** Claude is replying: nothing can be typed or sent until it is done, Enter included. */
export const Busy: Story = {
	args: { status: { on: true, busy: true, left: 2 } },
	play: async ({ canvasElement, args }) => {
		await expectLocked(canvasElement);
		await expect(reason(canvasElement)).toHaveTextContent("Claude đang gõ…");
		await userEvent.type(input(canvasElement), "nhanh lên{Enter}");
		await expect(input(canvasElement)).toHaveValue("");
		await expect(args.onSend).not.toHaveBeenCalled();
	},
};

/** The turn's replies are used up: locked until the next turn. */
export const Capped: Story = {
	args: { status: { on: true, busy: false, left: 0 } },
	play: async ({ canvasElement, args }) => {
		await expectLocked(canvasElement);
		await expect(reason(canvasElement)).toHaveTextContent("Hết lượt chat, chờ lượt sau");
		await userEvent.type(input(canvasElement), "còn không?{Enter}");
		await expect(args.onSend).not.toHaveBeenCalled();
	},
};

const LONG = "Áááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááááá".repeat(2) + " <b>đậm</b> <img src=x onerror=alert(1)>";

/**
 * A 200-character line with no break point wraps inside the panel, and markup in a line is shown
 * as text, never rendered. The input stops at 200 characters.
 */
export const LongMessage: Story = {
	args: { lines: [line(1, "me", LONG), line(2, "claude", "Gõ gì mà dài thế!")] },
	play: async ({ canvasElement }) => {
		const log = within(canvasElement).getByRole("log", { name: "Tin chat" });
		await expect(log).toHaveTextContent("<b>đậm</b>");
		await expect(log.querySelector("b, img")).toBeNull();
		await expect(log.scrollWidth).toBeLessThanOrEqual(log.clientWidth);

		await userEvent.type(input(canvasElement), "x".repeat(205));
		await expect(input(canvasElement)).toHaveValue("x".repeat(200));
	},
};

/** English: the chrome and the lock reasons read English; the messages stay exactly as sent (the chat is Vietnamese by design). */
export const English: Story = {
	args: { lines: [...CONVERSATION, line(5, "claude", "Mình giữ [lá ẩn] cho lượt sau.")], status: { on: true, busy: true, left: 2 } },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("heading", { name: "Chat with Claude" })).toBeInTheDocument();
		await expect(canvas.getByRole("textbox", { name: "Chat message" })).toHaveAttribute("placeholder", "Message Claude\u2026 (C)");
		await expect(canvas.getByRole("button", { name: "Send" })).toBeDisabled();
		await expect(canvas.getByRole("status")).toHaveTextContent("Claude is typing…");
		await expect(canvas.getByRole("switch", { name: "Enable chat" })).toHaveTextContent("On");
		await expect(canvas.getByText(/Còn sớm lắm, ván này còn dài\./)).toBeInTheDocument();
		// The chat is not agent text: the hidden mark stays as sent.
		await expect(canvas.getByText("Mình giữ [lá ẩn] cho lượt sau.")).toBeInTheDocument();
		await expect(canvasElement.querySelector('[data-from="claude"]')).toHaveTextContent("Claude:");
		await expect(canvasElement.querySelector('[data-from="me"]')).toHaveTextContent("You:");
		updateSettings({ uiLang: "vi" });
		await waitFor(() => expect(canvas.getByRole("heading", { name: "Chat với Claude" })).toBeInTheDocument());
	},
};

export const EnglishEmpty: Story = {
	args: { lines: [], status: { on: false, busy: false, left: 3 } },
	beforeEach: uiLangStory("en"),
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByText("No messages yet. Press C to chat.")).toBeInTheDocument();
		await expect(canvas.getByRole("status")).toHaveTextContent("Chat is off");
	},
};
