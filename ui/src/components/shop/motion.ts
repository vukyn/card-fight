import type { BoxProps } from "@chakra-ui/react";
import type { PackPull } from "@/types";

/** Timings of the pack opening, in milliseconds. */
export const MOTION_MS = {
	zoom: 450,
	flyIn: 600,
	/** The tear plays at least this long, even when the server answers sooner. */
	tear: 700,
	deal: 450,
	dealStagger: 110,
	flip: 450,
	/** The legendary beat: shake, then the flash, then the flip. */
	shake: 1200,
	flash: 500,
	printingFlash: 650,
	/** Between two cards flipped by `Lật hết`. */
	flipAllStagger: 90,
	settle: 420,
	settleStagger: 45,
	/** Every animation's length under reduced motion. */
	fade: 200,
} as const;

/** A face-up card's legendary beat before it turns: the shake, then the flash. */
export const beatMs = (legendary: boolean) => (legendary ? MOTION_MS.shake : 0);

/**
 * How long one card's reveal plays once it is flipped, before any `Lật hết` stagger: the legendary
 * beat, the turn, then a special printing's flash. Under reduced motion it is one fade.
 */
export function revealMs(pull: PackPull, reducedMotion: boolean): number {
	if (reducedMotion) return MOTION_MS.fade;
	return beatMs(pull.rarity === "legendary") + MOTION_MS.flip + (pull.printing !== "normal" ? MOTION_MS.printingFlash : 0);
}

/** A pointer drag across the pack of at least this many pixels tears it. */
export const TEAR_DRAG_PX = 40;

/** How long a step takes under reduced motion, where every animation is one short fade. */
export const REDUCED_TEAR_MS = 250;

/** The animation style props `motion` sets; safe to spread on any Chakra element. */
export type MotionProps = Pick<
	BoxProps,
	"animationName" | "animationDuration" | "animationTimingFunction" | "animationDelay" | "animationFillMode" | "animationIterationCount"
>;

interface MotionOptions {
	delay?: number;
	easing?: string;
	infinite?: boolean;
}

/**
 * Style props running one theme keyframe (inline keyframes are dropped silently). Under reduced
 * motion every animation becomes the same short `fadeIn`, without delay, so steps keep their order
 * but nothing moves.
 */
export function motion(reducedMotion: boolean, name: string, ms: number, { delay = 0, easing = "ease-out", infinite = false }: MotionOptions = {}): MotionProps {
	if (reducedMotion) {
		return { animationName: "fadeIn", animationDuration: `${MOTION_MS.fade}ms`, animationTimingFunction: "ease-out", animationFillMode: "both" };
	}
	return {
		animationName: name,
		animationDuration: `${ms}ms`,
		animationTimingFunction: easing,
		animationDelay: `${delay}ms`,
		animationFillMode: "both",
		animationIterationCount: infinite ? "infinite" : "1",
	};
}

/** The CSS variable Chakra emits for a rarity's gem colour (`rarity.*`). */
export const rarityColorVar = (rarity: string) => `var(--chakra-colors-rarity-${rarity})`;
