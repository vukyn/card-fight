export type AgentView = "basic" | "advanced";

export const AGENT_VIEW_STORAGE_KEY = "cardfight.agentView";
export const DEFAULT_AGENT_VIEW: AgentView = "basic";

function isAgentView(value: unknown): value is AgentView {
	return value === "basic" || value === "advanced";
}

// Reaching window.localStorage can itself throw (blocked site data, sandboxed
// frames), so the lookup lives inside the same try as the read or write.
function resolveStorage(storage?: Storage): Storage | undefined {
	if (storage) return storage;
	return typeof window === "undefined" ? undefined : window.localStorage;
}

/** The saved agent-panel view, or basic when nothing valid is stored or storage fails. */
export function readAgentView(storage?: Storage): AgentView {
	try {
		const value = resolveStorage(storage)?.getItem(AGENT_VIEW_STORAGE_KEY);
		return isAgentView(value) ? value : DEFAULT_AGENT_VIEW;
	} catch {
		return DEFAULT_AGENT_VIEW;
	}
}

/** Saves the view; a storage failure is ignored (the choice then lasts one session). */
export function writeAgentView(view: AgentView, storage?: Storage): void {
	try {
		resolveStorage(storage)?.setItem(AGENT_VIEW_STORAGE_KEY, view);
	} catch {
		// Persistence is a convenience; never break the game over it.
	}
}
