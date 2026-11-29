"use client";

import { useCallback, useSyncExternalStore } from "react";
import type { PanelId, Settings } from "@/utils";
import { mergeSettings, readSettings, writeSettings } from "@/utils";

// One shared value for the page, persisted in localStorage (a shared external store).
let current: Settings | undefined;
const listeners = new Set<() => void>();

function getSettings(): Settings {
	if (current === undefined) current = readSettings();
	return current;
}

function subscribe(listener: () => void): () => void {
	listeners.add(listener);
	return () => listeners.delete(listener);
}

function applySettings(next: Settings): void {
	current = next;
	writeSettings(next);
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

/** The player's settings (card languages, panel visibility, agent view), persisted in localStorage. */
export function useSettings(): {
	settings: Settings;
	update(patch: Partial<Omit<Settings, "version">>): void;
	setPanel(id: PanelId, shown: boolean): void;
} {
	const settings = useSyncExternalStore(subscribe, getSettings, getSettings);
	const update = useCallback((patch: Partial<Omit<Settings, "version">>) => updateSettings(patch), []);
	const setPanel = useCallback((id: PanelId, shown: boolean) => setPanelShown(id, shown), []);
	return { settings, update, setPanel };
}
