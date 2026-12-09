export type AgentView = "basic" | "advanced";
export type Lang = "en" | "vi";
export type PanelId = "bubble" | "agent" | "chat" | "log";

export interface Settings {
	version: 2;
	cardNameLang: Lang;
	cardTextLang: Lang;
	uiLang: Lang;
	panels: Record<PanelId, boolean>;
	agentView: AgentView;
}

export const SETTINGS_STORAGE_KEY = "cardfight.settings";
// The pre-settings key of the agent panel's view; read once as a migration fallback.
const LEGACY_AGENT_VIEW_KEY = "cardfight.agentView";

export const DEFAULT_SETTINGS: Settings = {
	version: 2,
	cardNameLang: "en",
	cardTextLang: "vi",
	uiLang: "vi",
	panels: { bubble: true, agent: true, chat: true, log: true },
	agentView: "basic",
};

const PANEL_IDS: PanelId[] = ["bubble", "agent", "chat", "log"];

function isLang(value: unknown): value is Lang {
	return value === "en" || value === "vi";
}

function isAgentView(value: unknown): value is AgentView {
	return value === "basic" || value === "advanced";
}

// Reaching window.localStorage can itself throw (blocked site data, sandboxed
// frames), so the lookup lives inside the same try as the read or write.
function resolveStorage(storage?: Storage): Storage | undefined {
	if (storage) return storage;
	return typeof window === "undefined" ? undefined : window.localStorage;
}

function defaults(): Settings {
	return { ...DEFAULT_SETTINGS, panels: { ...DEFAULT_SETTINGS.panels } };
}

function parseStored(raw: string): Settings {
	const parsed: unknown = JSON.parse(raw);
	const source = typeof parsed === "object" && parsed !== null ? (parsed as Record<string, unknown>) : {};
	const storedPanels =
		typeof source.panels === "object" && source.panels !== null ? (source.panels as Record<string, unknown>) : {};
	const panels = { ...DEFAULT_SETTINGS.panels };
	for (const id of PANEL_IDS) {
		if (typeof storedPanels[id] === "boolean") panels[id] = storedPanels[id];
	}
	return {
		version: 2,
		cardNameLang: isLang(source.cardNameLang) ? source.cardNameLang : DEFAULT_SETTINGS.cardNameLang,
		cardTextLang: isLang(source.cardTextLang) ? source.cardTextLang : DEFAULT_SETTINGS.cardTextLang,
		uiLang: isLang(source.uiLang) ? source.uiLang : DEFAULT_SETTINGS.uiLang,
		panels,
		agentView: isAgentView(source.agentView) ? source.agentView : DEFAULT_SETTINGS.agentView,
	};
}

/** The saved settings; any missing or invalid field, or a storage failure, falls back to its default. */
export function readSettings(storage?: Storage): Settings {
	try {
		const resolved = resolveStorage(storage);
		const raw = resolved?.getItem(SETTINGS_STORAGE_KEY);
		if (raw) return parseStored(raw);
		const legacy = resolved?.getItem(LEGACY_AGENT_VIEW_KEY);
		return isAgentView(legacy) ? { ...defaults(), agentView: legacy } : defaults();
	} catch {
		return defaults();
	}
}

/**
 * Saves the settings. Returns false when they could not be stored (no storage, or it refused the write): the
 * choices then last one session. A storage failure never throws.
 */
export function writeSettings(settings: Settings, storage?: Storage): boolean {
	try {
		const resolved = resolveStorage(storage);
		if (!resolved) return false;
		resolved.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(settings));
		return true;
	} catch {
		// Persistence is a convenience; never break the game over it.
		return false;
	}
}

/**
 * Applies a patch, ignoring keys whose value is undefined. Returns the same object
 * when nothing actually changes, so callers can skip writing and notifying.
 */
export function mergeSettings(settings: Settings, patch: Partial<Omit<Settings, "version">>): Settings {
	const next: Settings = { ...settings, panels: { ...settings.panels } };
	let changed = false;
	if (patch.cardNameLang !== undefined && patch.cardNameLang !== settings.cardNameLang) {
		next.cardNameLang = patch.cardNameLang;
		changed = true;
	}
	if (patch.cardTextLang !== undefined && patch.cardTextLang !== settings.cardTextLang) {
		next.cardTextLang = patch.cardTextLang;
		changed = true;
	}
	if (patch.uiLang !== undefined && patch.uiLang !== settings.uiLang) {
		next.uiLang = patch.uiLang;
		changed = true;
	}
	if (patch.agentView !== undefined && patch.agentView !== settings.agentView) {
		next.agentView = patch.agentView;
		changed = true;
	}
	if (patch.panels !== undefined) {
		for (const id of PANEL_IDS) {
			const shown = patch.panels[id];
			if (typeof shown === "boolean" && shown !== settings.panels[id]) {
				next.panels[id] = shown;
				changed = true;
			}
		}
	}
	return changed ? next : settings;
}
