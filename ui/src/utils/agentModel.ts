import type { AgentItem } from "@/types";

/** The model the agent runs: the text of the latest `init` item, if any. */
export function agentModel(items: AgentItem[]): string | undefined {
	for (let index = items.length - 1; index >= 0; index--) {
		const item = items[index];
		if (item.kind === "init" && item.text) return item.text;
	}
	return undefined;
}
