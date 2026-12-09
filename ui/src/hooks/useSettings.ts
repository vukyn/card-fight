"use client";

import { useCallback, useSyncExternalStore } from "react";
import type { PanelId, Settings } from "@/utils";
import { setUiLanguage } from "@/i18n";
import { mergeSettings, readSettings, writeSettings } from "@/utils";

// One shared value for the page, persisted in localStorage (a shared external store).
let current: Settings | undefined;
// Whether the last write reached localStorage; true until a write fails.
let persisted = true;
const listeners = new Set<() => void>();

function getSettings(): Settings {
	if (current === undefined) current = readSettings();
	return current;
}

function getPersisted(): boolean {
	return persisted;
}

function subscribe(listener: () => void): () => void {
	listeners.add(listener);
	return () => listeners.delete(listener);
}

function applySettings(next: Settings): void {
	const previous = current;
	current = next;
	if (previous !== undefined && previous.uiLang !== next.uiLang) setUiLanguage(next.uiLang);
	persisted = writeSettings(next);
	listeners.forEach((listener) => listener());
}

/** Applies a settings patch outside React (stories, tests); `useSettings().update` is the same call. */
export function updateSettings(patch: Partial<Omit<Settings, "version">>): void {
	const settings = getSettings();
	const next = mergeSettings(settings, patch);
	if (next === settings) return;
	applySettings(next);
}

function setPanelShown(id: PanelId, shown: boolean): void {
	const settings = getSettings();
	if (settings.panels[id] === shown) return;
	applySettings({ ...settings, panels: { ...settings.panels, [id]: shown } });
}

/**
 * The player's settings (card languages, panel visibility, agent view), persisted in localStorage. `persisted` is
 * false when the last write was refused: the choices then last this session only.
 */
export function useSettings(): {
	settings: Settings;
	persisted: boolean;
	update(patch: Partial<Omit<Settings, "version">>): void;
	setPanel(id: PanelId, shown: boolean): void;
} {
	const settings = useSyncExternalStore(subscribe, getSettings, getSettings);
	const stored = useSyncExternalStore(subscribe, getPersisted, getPersisted);
	const update = useCallback((patch: Partial<Omit<Settings, "version">>) => updateSettings(patch), []);
	const setPanel = useCallback((id: PanelId, shown: boolean) => setPanelShown(id, shown), []);
	return { settings, persisted: stored, update, setPanel };
}
