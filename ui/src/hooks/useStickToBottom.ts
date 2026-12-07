import { useEffect, useRef, type RefObject } from "react";

/** How close to the bottom (px) still counts as "at the bottom". */
export const STICK_SLACK = 40;

/** True when a scroll box shows its last line, within `STICK_SLACK`. */
export function atBottom(node: { scrollTop: number; clientHeight: number; scrollHeight: number }): boolean {
	return node.scrollHeight - node.scrollTop - node.clientHeight <= STICK_SLACK;
}

/**
 * A scroll box that follows new content only while the reader is at its bottom: scrolling up to
 * read stops the follow, scrolling back down resumes it. `trigger` changes when content is added.
 */
export function useStickToBottom<T extends HTMLElement>(trigger: unknown): RefObject<T | null> {
	const ref = useRef<T>(null);
	const stick = useRef(true);
	useEffect(() => {
		const node = ref.current;
		if (!node) return;
		const onScroll = () => {
			stick.current = atBottom(node);
		};
		node.addEventListener("scroll", onScroll, { passive: true });
		return () => node.removeEventListener("scroll", onScroll);
	}, []);
	useEffect(() => {
		const node = ref.current;
		if (node && stick.current) node.scrollTop = node.scrollHeight;
	}, [trigger]);
	return ref;
}
