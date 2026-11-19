import type { Skin } from "@/types";
import { DEFAULT_SKIN, SKINS } from "@/consts";

export const SKIN_STORAGE_KEY = "cardfight.skin";

function isSkin(value: unknown): value is Skin {
	return SKINS.some((skin) => skin.id === value);
}

// Reaching window.localStorage can itself throw (blocked site data, sandboxed
// frames), so the lookup lives inside the same try as the read or write.
function resolveStorage(storage?: Storage): Storage | undefined {
	if (storage) return storage;
	return typeof window === "undefined" ? undefined : window.localStorage;
}

/** The saved skin, or the default when nothing valid is stored or storage fails. */
export function readSkin(storage?: Storage): Skin {
	try {
		const value = resolveStorage(storage)?.getItem(SKIN_STORAGE_KEY);
		return isSkin(value) ? value : DEFAULT_SKIN;
	} catch {
		return DEFAULT_SKIN;
	}
}

/** Saves the skin; a storage failure is ignored (the choice then lasts one session). */
export function writeSkin(skin: Skin, storage?: Storage): void {
	try {
		resolveStorage(storage)?.setItem(SKIN_STORAGE_KEY, skin);
	} catch {
		// Persistence is a convenience; never break the game over it.
	}
}
