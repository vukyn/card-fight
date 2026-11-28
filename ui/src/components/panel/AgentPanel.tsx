import { useEffect, useRef } from "react";
import { Box, Button, Flex, HStack, Stack, Text } from "@chakra-ui/react";
import type { AgentItem, AgentStatus } from "@/types";
import { useAgentView } from "@/hooks";
import { agentModel } from "@/utils";

export interface AgentPanelProps {
	status: AgentStatus;
	items: AgentItem[];
	/** Tail of the agent process's stderr; shown in a collapsed block when non-empty. */
	stderr?: string;
	/** Exit code of a stopped or finished agent. */
	exitCode?: number;
	/** Offered only for a stopped agent; after game over a stopped agent is a review that saved no lessons, and Restart re-runs it (AGT-005). */
	onRestart?: () => void;
	onNewGame?: () => void;
	/** Opens the rules guide; the button is hidden when absent. */
	onHelp?: () => void;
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

function isPlayCall(item: AgentItem): boolean {
	if (item.kind !== "tool_use") return false;
	const tool = item.tool ?? "";
	return tool === "play" || tool.endsWith("__play");
}

function hasPlayDetail(item: AgentItem): boolean {
	const input = item.input ?? {};
	const reason = typeof input.reason === "string" ? input.reason : "";
	return reason !== "" || String(input.action_id ?? "") !== "";
}

/** Basic view: only the agent's text and each move's reason (bold) with its raw action id. */
function BasicLine({ item }: { item: AgentItem }) {
	if (item.kind === "text") return <Text fontSize="sm">{item.text ?? ""}</Text>;
	const input = item.input ?? {};
	const reason = typeof input.reason === "string" ? input.reason : "";
	const actionId = String(input.action_id ?? "");
	return (
		<Box data-testid="play-line">
			{reason && (
				<Text fontSize="sm" fontWeight="700">
					{reason}
				</Text>
			)}
			{actionId && (
				<Text fontSize="xs" fontFamily="mono" color="panel.muted" wordBreak="break-word">
					{actionId}
				</Text>
			)}
		</Box>
	);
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
			// The server never forwards a result's payload (WEB-004: it can hold the agent's hand);
			// only an error's message arrives, already stripped of card ids.
			const text = item.text ?? "";
			return text ? (
				<Text fontSize="xs" color="stat.atk" wordBreak="break-word">
					{text}
				</Text>
			) : (
				<Text fontSize="xs" color="panel.muted" fontStyle="italic">
					kết quả (ẩn: có thể chứa bài trên tay)
				</Text>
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
export function AgentPanel({ status, items, stderr, exitCode, onRestart, onNewGame, onHelp }: AgentPanelProps) {
	const streamRef = useRef<HTMLDivElement>(null);
	useEffect(() => {
		const node = streamRef.current;
		if (node) node.scrollTop = node.scrollHeight;
	}, [items.length]);

	const { view, toggle } = useAgentView();
	const model = agentModel(items);
	const visible = view === "basic" ? items.filter((item) => item.kind === "text" || (isPlayCall(item) && hasPlayDetail(item))) : items;

	let statusText = `Agent: ${STATE_LABEL[status]}`;
	if (typeof exitCode === "number" && status !== "running") statusText += ` (exit ${exitCode})`;

	return (
		<Stack gap="2" bg="panel.bg" color="panel.fg" rounded="md" p="3">
			<Flex justify="space-between" align="center" gap="2">
				<Text role="status" aria-live="polite" fontSize="sm" fontWeight="600">
					{statusText}
				</Text>
				<HStack gap="1">
					{onHelp && (
						<Button size="xs" variant="outline" colorPalette="gray" onClick={onHelp}>
							Cách chơi
						</Button>
					)}
					{onNewGame && (
						<Button size="xs" variant="outline" colorPalette="gray" onClick={onNewGame}>
							Ván mới
						</Button>
					)}
				</HStack>
			</Flex>
			<Flex justify="space-between" align="center" gap="2">
				{model ? (
					<Text fontSize="xs" fontFamily="mono" color="panel.muted" aria-label="Model của agent" wordBreak="break-all">
						{model}
					</Text>
				) : (
					<span />
				)}
				<Button
					size="xs"
					variant="outline"
					colorPalette="gray"
					role="switch"
					aria-label="Chế độ nâng cao"
					aria-checked={view === "advanced"}
					// A pointer click must not move focus into the side panel (it would hand Enter/Space to
					// this button); Tab still focuses it for keyboard users.
					onMouseDown={(event) => event.preventDefault()}
					onClick={toggle}
				>
					{view === "basic" ? "Cơ bản" : "Nâng cao"}
				</Button>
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
				{visible.map((item, index) =>
					view === "basic" ? <BasicLine key={index} item={item} /> : <AgentLine key={index} item={item} />,
				)}
			</Stack>
		</Stack>
	);
}
