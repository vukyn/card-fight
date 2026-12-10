import type { Segment } from "./describeEvent";

const MARK = "\u0001";

/** The marker a log key's `{{name}}` slot is given; `fill` swaps it for the slot's styled segment. */
export const slot = (name: string): string => `${MARK}${name}${MARK}`;

/**
 * Splits a translated sentence on its slot markers: each marker becomes its slot's segment, every run between
 * markers a `plain` one. Empty runs are dropped, so `segments.map(s => s.text).join("")` is the sentence.
 */
export function fill(text: string, slots: Record<string, Segment>): Segment[] {
	return text.split(MARK).flatMap((part, index): Segment[] => {
		// Odd pieces sit between two markers: they are slot names.
		if (index % 2 === 1) return slots[part] ? [slots[part]] : [{ text: part, kind: "plain" }];
		return part ? [{ text: part, kind: "plain" }] : [];
	});
}
