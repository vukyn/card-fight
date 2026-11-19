"use client";

import { useCallback, useSyncExternalStore } from "react";
import type { Skin } from "@/types";
import { SKINS } from "@/consts";
import { readSkin, writeSkin } from "@/utils";

// One shared value for the whole page: every useSkin() caller re-renders when
// any of them changes the skin, so the board, hand and detail panel never disagree.
let current: Skin | undefined;
const listeners = new Set<() => void>();

function getSkin(): Skin {
	if (current === undefined) current = readSkin();
	return current;
}

function subscribe(listener: () => void): () => void {
	listeners.add(listener);
	return () => listeners.delete(listener);
}

function applySkin(skin: Skin): void {
	if (skin === getSkin()) return;
	current = skin;
	writeSkin(skin);
	listeners.forEach((listener) => listener());
}

/** The current card skin, persisted in localStorage. */
export function useSkin(): { skin: Skin; setSkin(s: Skin): void; cycleSkin(): void } {
	const skin = useSyncExternalStore(subscribe, getSkin, getSkin);
	const setSkin = useCallback((next: Skin) => applySkin(next), []);
	const cycleSkin = useCallback(() => {
		const index = SKINS.findIndex((entry) => entry.id === getSkin());
		applySkin(SKINS[(index + 1) % SKINS.length].id);
	}, []);
	return { skin, setSkin, cycleSkin };
}
