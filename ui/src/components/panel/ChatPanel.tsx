"use client";

import { useRef, useState, type FormEvent, type KeyboardEvent, type Ref } from "react";
import { useTranslation } from "react-i18next";
import { Button, Flex, Input, Stack, Text } from "@chakra-ui/react";
import type { ChatLine, ChatStatus } from "@/types";
import { useStickToBottom } from "@/hooks";
import { chatInputLock } from "@/utils";

export interface ChatPanelProps {
	lines: ChatLine[];
	/** The server's `chat_status`; the input and the send button follow it. */
	status: ChatStatus;
	/** A trimmed, non-empty line; never called while the input is locked. */
	onSend: (text: string) => void;
	/** The switch was pressed: `on` is the state the player asks for. */
	onToggle: (on: boolean) => void;
	/** The text input, so the `C` key can focus it. */
	inputRef?: Ref<HTMLInputElement>;
	/** Esc in the input: hand the keyboard back to the duel table. Defaults to a blur. */
	onEscape?: () => void;
}

/** The server caps a player line at 200 characters; the input stops there too. */
export const CHAT_MAX_LENGTH = 200;

const SPEAKER: Record<ChatLine["from"], { label: "duel.seat.you" | "duel.seat.claude"; color: string }> = {
	me: { label: "duel.seat.you", color: "log.me" },
	claude: { label: "duel.seat.claude", color: "log.opponent" },
};

/**
 * Banter with the separate chat Claude (never the agent that plays). Lines are plain text. The
 * input and the send button lock while Claude is replying, once the turn's replies are used up,
 * or while the chat is off, with a one-line reason.
 */
export function ChatPanel({ lines, status, onSend, onToggle, inputRef, onEscape }: ChatPanelProps) {
	const { t } = useTranslation();
	const [text, setText] = useState("");
	const listRef = useStickToBottom<HTMLDivElement>(lines.length);

	const lock = chatInputLock(status);
	const trimmed = text.trim();

	const submit = (event: FormEvent) => {
		event.preventDefault();
		if (lock !== undefined || trimmed === "") return;
		onSend(trimmed);
		setText("");
	};

	// A key already held when focus arrived (the `C` that focused the input) repeats into it;
	// those repeats are not typing until the player presses a key here.
	const heldFromOutside = useRef(false);

	const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
		if (event.repeat && heldFromOutside.current) {
			event.preventDefault();
			return;
		}
		heldFromOutside.current = false;
		if (event.key !== "Escape") return;
		event.preventDefault();
		if (onEscape) onEscape();
		else event.currentTarget.blur();
	};

	return (
		<Stack gap="2" bg="panel.bg" color="panel.fg" rounded="md" p="3">
			<Flex justify="space-between" align="center" gap="2">
				<Text as="h2" fontSize="sm" fontWeight="600">
					{t("duel.chat.title")}
				</Text>
				<Button
					size="xs"
					variant="outline"
					colorPalette="gray"
					role="switch"
					aria-label={t("duel.chat.toggle")}
					aria-checked={status.on}
					// A pointer click must not move focus into the side panel (it would hand Enter/Space to
					// this button); Tab still focuses it for keyboard users.
					onMouseDown={(event) => event.preventDefault()}
					onClick={() => onToggle(!status.on)}
				>
					{status.on ? t("duel.chat.on") : t("duel.chat.off")}
				</Button>
			</Flex>
			<Stack ref={listRef} role="log" aria-label={t("duel.chat.log")} tabIndex={0} gap="1" maxH="40" overflowY="auto">
				{lines.length === 0 ? (
					<Text fontSize="sm" color="panel.muted">
						{t("duel.chat.empty")}
					</Text>
				) : (
					lines.map((line) => (
						<Text key={line.seq} data-from={line.from} fontSize="sm" whiteSpace="pre-wrap" wordBreak="break-word">
							<Text as="span" fontWeight="700" color={SPEAKER[line.from].color}>
								{t(SPEAKER[line.from].label)}:
							</Text>{" "}
							{line.text}
						</Text>
					))
				)}
			</Stack>
			<Flex as="form" gap="2" onSubmit={submit}>
				<Input
					ref={inputRef}
					size="sm"
					aria-label={t("duel.chat.input")}
					placeholder={t("duel.chat.placeholder")}
					maxLength={CHAT_MAX_LENGTH}
					autoComplete="off"
					bg="blackAlpha.400"
					borderColor="table.zoneLine"
					color="panel.fg"
					_placeholder={{ color: "panel.muted" }}
					value={text}
					// Locked, the input stays focusable: a disabled field that has focus drops it to the
					// page, and the table would then play the next letters typed for the chat.
					readOnly={lock !== undefined}
					aria-disabled={lock !== undefined ? "true" : undefined}
					onChange={(event) => setText(event.target.value)}
					onFocus={() => {
						heldFromOutside.current = true;
					}}
					onKeyDown={onKeyDown}
				/>
				<Button type="submit" size="sm" bg="cursor.ring" color="cursor.ink" _hover={{ bg: "cursor.ring" }} disabled={lock !== undefined || trimmed === ""}>
					{t("duel.chat.send")}
				</Button>
			</Flex>
			{/* Always mounted, so a screen reader hears the reason when it appears. */}
			<Text role="status" aria-live="polite" data-chat-lock={lock} fontSize="xs" color="panel.muted">
				{lock !== undefined ? t(`duel.chat.lock.${lock}`) : ""}
			</Text>
		</Stack>
	);
}
