"use client";

import { useCallback, useSyncExternalStore } from "react";
import type { AgentView } from "@/utils";
import { readAgentView, writeAgentView } from "@/utils";

// One shared value for the page, persisted in localStorage (a shared external store).
let current: AgentView | undefined;
const listeners = new Set<() => void>();

function getView(): AgentView {
	if (current === undefined) current = readAgentView();
	return current;
}

function subscribe(listener: () => void): () => void {
	listeners.add(listener);
	return () => listeners.delete(listener);
}

function applyView(view: AgentView): void {
	if (view === getView()) return;
	current = view;
	writeAgentView(view);
	listeners.forEach((listener) => listener());
}

/** The agent panel's view mode (basic / advanced), persisted in localStorage. */
export function useAgentView(): { view: AgentView; setView(v: AgentView): void; toggle(): void } {
	const view = useSyncExternalStore(subscribe, getView, getView);
	const setView = useCallback((next: AgentView) => applyView(next), []);
	const toggle = useCallback(() => applyView(getView() === "basic" ? "advanced" : "basic"), []);
	return { view, setView, toggle };
}
