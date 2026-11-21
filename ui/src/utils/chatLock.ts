import type { ChatLock, ChatStatus } from "@/types";

/**
 * Why the player may not send a chat line now, from the server's `chat_status`; `undefined` when
 * the input is open. Off wins over busy, and busy over capped: while the turn's last reply is
 * still being written, the player sees that Claude is typing.
 */
export function chatInputLock(status: ChatStatus): ChatLock | undefined {
	if (!status.on) return "off";
	if (status.busy) return "busy";
	if (status.left <= 0) return "capped";
	return undefined;
}
