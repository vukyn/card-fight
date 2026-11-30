"use client";

import { useCallback } from "react";
import type { AgentView } from "@/utils";
import { useSettings } from "./useSettings";

/** The agent panel's view mode (basic / advanced), stored in the shared settings. */
export function useAgentView(): { view: AgentView; setView(v: AgentView): void; toggle(): void } {
	const { settings, update } = useSettings();
	const view = settings.agentView;
	const setView = useCallback((next: AgentView) => update({ agentView: next }), [update]);
	const toggle = useCallback(() => update({ agentView: view === "basic" ? "advanced" : "basic" }), [update, view]);
	return { view, setView, toggle };
}
