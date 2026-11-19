import { useEffect, useRef } from "react";
import { Box, Button, Flex, Stack, Text } from "@chakra-ui/react";
import type { AgentItem, AgentStatus } from "@/types";

export interface AgentPanelProps {
	status: AgentStatus;
	items: AgentItem[];
	/** Tail of the agent process's stderr; shown in a collapsed block when non-empty. */
	stderr?: string;
	/** Exit code of a stopped or finished agent. */
	exitCode?: number;
	/** Offered only for a stopped agent; the caller omits it once the match is over. */
	onRestart?: () => void;
	onNewGame?: () => void;
}

const STATE_LABEL: Record<AgentStatus, string> = {
	running: "đang chạy",
	stopped: "đã dừng",
	done: "xong",
};

function safeJSON(value: unknown): string {
	try {
		return value === undefined ? "" : JSON.stringify(value);
	} catch {
		return String(value);
	}
}

/** One-line text of a tool call; `play` is shown as `play(id) — "reason"`. */
function toolText(item: AgentItem): string {
	const input = item.input ?? {};
	if (item.tool === "mcp__cardfight__play" || item.tool === "play") {
		let text = `play(${input.action_id !== undefined ? String(input.action_id) : "?"})`;
		if (typeof input.reason === "string" && input.reason) text += ` — "${input.reason}"`;
		return text;
	}
	return `${item.tool ?? "tool"} ${safeJSON(item.input)}`;
}

function AgentLine({ item }: { item: AgentItem }) {
	switch (item.kind) {
		case "thinking":
			return (
				<Text fontSize="sm" color="panel.muted">
					đang suy nghĩ…
				</Text>
			);
		case "text":
			return <Text fontSize="sm">{item.text ?? ""}</Text>;
		case "tool_use":
			return (
				<Text fontSize="sm" fontFamily="mono" color="cursor.ring" wordBreak="break-word">
					{toolText(item)}
				</Text>
			);
		case "tool_result": {
			const text = item.text ?? "";
			return (
				<Box as="details" fontSize="xs" color="panel.muted">
					<summary>kết quả: {text.slice(0, 60).replace(/\s+/g, " ")}</summary>
					<Text mt="1" whiteSpace="pre-wrap" wordBreak="break-word">
						{text}
					</Text>
				</Box>
			);
		}
		case "result":
			return (
				<Text fontSize="sm" fontWeight="600">
					{item.text || "(xong)"}
				</Text>
			);
		case "init":
			return (
				<Text fontSize="sm" color="panel.muted">
					Agent khởi động{item.text ? ` (model ${item.text})` : ""}
				</Text>
			);
		default:
			return (
				<Text fontSize="xs" color="panel.muted">
					{safeJSON(item)}
				</Text>
			);
	}
}

/** The Claude agent's live stream, its process status and the restart / new-game controls. */
export function AgentPanel({ status, items, stderr, exitCode, onRestart, onNewGame }: AgentPanelProps) {
	const streamRef = useRef<HTMLDivElement>(null);
	useEffect(() => {
		const node = streamRef.current;
		if (node) node.scrollTop = node.scrollHeight;
	}, [items.length]);

	let statusText = `Agent: ${STATE_LABEL[status]}`;
	if (typeof exitCode === "number" && status !== "running") statusText += ` (exit ${exitCode})`;

	return (
		<Stack gap="2" bg="panel.bg" color="panel.fg" rounded="md" p="3">
			<Flex justify="space-between" align="center" gap="2">
				<Text role="status" aria-live="polite" fontSize="sm" fontWeight="600">
					{statusText}
				</Text>
				{onNewGame && (
					<Button size="xs" variant="outline" colorPalette="gray" onClick={onNewGame}>
						Ván mới
					</Button>
				)}
			</Flex>
			{stderr && (
				<Box as="details" fontSize="xs" color="panel.muted">
					<summary>stderr</summary>
					<Box as="pre" mt="1" whiteSpace="pre-wrap" wordBreak="break-word" maxH="24" overflowY="auto" tabIndex={0}>
						{stderr}
					</Box>
				</Box>
			)}
			{status === "stopped" && onRestart && (
				<Button size="sm" onClick={onRestart}>
					Khởi động lại agent
				</Button>
			)}
			<Stack
				ref={streamRef}
				aria-label="Luồng của agent"
				role="group"
				tabIndex={0}
				gap="1.5"
				maxH="56"
				overflowY="auto"
			>
				{items.map((item, index) => (
					<AgentLine key={index} item={item} />
				))}
			</Stack>
		</Stack>
	);
}
