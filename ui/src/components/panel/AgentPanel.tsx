import { useTranslation } from "react-i18next";
import { Box, Button, Flex, Stack, Text } from "@chakra-ui/react";
import type { AgentItem, AgentStatus } from "@/types";
import { useAgentView, useStickToBottom } from "@/hooks";
import { agentModel, agentText } from "@/utils";

export interface AgentPanelProps {
	status: AgentStatus;
	items: AgentItem[];
	/** Tail of the agent process's stderr; shown in a collapsed block when non-empty. */
	stderr?: string;
	/** Exit code of a stopped or finished agent. */
	exitCode?: number;
	/** Offered only for a stopped agent; after game over a stopped agent is a review that saved no lessons, and Restart re-runs it (AGT-005). */
	onRestart?: () => void;
}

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
	const { t } = useTranslation();
	if (item.kind === "text") return <Text fontSize="sm">{agentText(item.text ?? "", t)}</Text>;
	const input = item.input ?? {};
	const reason = typeof input.reason === "string" ? input.reason : "";
	const actionId = String(input.action_id ?? "");
	return (
		<Box data-testid="play-line">
			{reason && (
				<Text fontSize="sm" fontWeight="700">
					{agentText(reason, t)}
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
	const { t } = useTranslation();
	switch (item.kind) {
		case "thinking":
			return (
				<Text fontSize="sm" color="panel.muted">
					{t("duel.agent.thinking")}
				</Text>
			);
		case "text":
			return <Text fontSize="sm">{agentText(item.text ?? "", t)}</Text>;
		case "tool_use":
			return (
				<Text fontSize="sm" fontFamily="mono" color="cursor.ring" wordBreak="break-word">
					{agentText(toolText(item), t)}
				</Text>
			);
		case "tool_result": {
			// The server never forwards a result's payload (WEB-004: it can hold the agent's hand);
			// only an error's message arrives, already stripped of card ids.
			const text = item.text ?? "";
			return text ? (
				<Text fontSize="xs" color="stat.atk" wordBreak="break-word">
					{agentText(text, t)}
				</Text>
			) : (
				<Text fontSize="xs" color="panel.muted" fontStyle="italic">
					{t("duel.agent.resultHidden")}
				</Text>
			);
		}
		case "result":
			return (
				<Text fontSize="sm" fontWeight="600">
					{item.text ? agentText(item.text, t) : t("duel.agent.resultDone")}
				</Text>
			);
		case "init":
			return (
				<Text fontSize="sm" color="panel.muted">
					{item.text ? t("duel.agent.initModel", { model: item.text }) : t("duel.agent.init")}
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

/**
 * The Claude agent's live stream, its process status and the restart control. `Cách chơi` and
 * `Ván mới` live in the side panel's action row, so hiding this panel never takes them away.
 */
export function AgentPanel({ status, items, stderr, exitCode, onRestart }: AgentPanelProps) {
	const { t } = useTranslation();
	const streamRef = useStickToBottom<HTMLDivElement>(items.length);

	const { view, toggle } = useAgentView();
	const model = agentModel(items);
	const visible = view === "basic" ? items.filter((item) => item.kind === "text" || (isPlayCall(item) && hasPlayDetail(item))) : items;

	const statusLabel = t(`duel.agent.status.${status}`);
	const statusText = typeof exitCode === "number" && status !== "running" ? t("duel.agent.stateExit", { status: statusLabel, code: exitCode }) : t("duel.agent.state", { status: statusLabel });

	return (
		<Stack gap="2" bg="panel.bg" color="panel.fg" rounded="md" p="3">
			<Text role="status" aria-live="polite" fontSize="sm" fontWeight="600">
				{statusText}
			</Text>
			<Flex justify="space-between" align="center" gap="2">
				{model ? (
					<Text fontSize="xs" fontFamily="mono" color="panel.muted" aria-label={t("duel.agent.model")} wordBreak="break-all">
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
					aria-label={t("duel.agent.advanced")}
					aria-checked={view === "advanced"}
					// A pointer click must not move focus into the side panel (it would hand Enter/Space to
					// this button); Tab still focuses it for keyboard users.
					onMouseDown={(event) => event.preventDefault()}
					onClick={toggle}
				>
					{view === "basic" ? t("duel.agent.viewBasic") : t("duel.agent.viewAdvanced")}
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
					{t("duel.agent.restart")}
				</Button>
			)}
			<Stack
				ref={streamRef}
				aria-label={t("duel.agent.stream")}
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
