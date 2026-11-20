import { useSyncExternalStore } from "react";

const QUERY = "(prefers-reduced-motion: reduce)";

function subscribe(onChange: () => void): () => void {
	const media = window.matchMedia?.(QUERY);
	media?.addEventListener("change", onChange);
	return () => media?.removeEventListener("change", onChange);
}

const read = () => window.matchMedia?.(QUERY).matches ?? false;

/** Whether the OS asks for less motion; follows the setting live. */
export function useReducedMotion() {
	const reducedMotion = useSyncExternalStore(subscribe, read, () => false);
	return { reducedMotion };
}
