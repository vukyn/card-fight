import type { CardSize } from "./faceProps";

/** Corners cut off a box by `c` on every side: the trap shape. */
export function chamfer(c: string): string {
	return `polygon(${c} 0, calc(100% - ${c}) 0, 100% ${c}, 100% calc(100% - ${c}), calc(100% - ${c}) 100%, ${c} 100%, 0 calc(100% - ${c}), 0 ${c})`;
}

// Arched top of a spell's art window: elliptical, so it scales with the window at every size.
export const ARCH = "50% 50% 3px 3px / 30% 30% 3px 3px";
export const ARCH_SQUARE = "50% 50% 0 0 / 30% 30% 0 0";

/** How far a trap's corners are cut; full art cuts its whole art layer 1.4 times as deep. */
export const CHAMFER: Record<CardSize, string> = { board: "7px", hand: "8px", detail: "7cqw" };
