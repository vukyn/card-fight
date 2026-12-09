import { useLayoutEffect, useRef, type ReactNode } from "react";
import { Text, type TextProps } from "@chakra-ui/react";

/** Smallest scale the text may shrink to; text still too tall there lifts the cap instead of being cut. */
export const FIT_MIN_SCALE = 0.7;
const FIT_STEP = 0.05;

export interface FitTextProps extends Omit<TextProps, "fontSize" | "maxH"> {
	/** Font size at full scale (any CSS length, container units included). */
	fontSize: string;
	/** Tallest the box may grow; a longer text shrinks its font to fit, down to `FIT_MIN_SCALE`. */
	maxH: string;
	children: ReactNode;
}

/**
 * A text box with a height cap that shrinks its font, step by step, until the text fits. The
 * scale lives in the `--fit` custom property (also mirrored to `data-fit`), recomputed when the
 * text, `fontSize` or `maxH` changes and whenever the box resizes; a re-render that changes none
 * of them keeps the last fit (the fit loop forces a layout per step). Text still too tall at the
 * floor lifts the cap (inline `max-height: none`), so nothing is ever cut. Overflow stays
 * visible: a clipped box would be a scroll region (axe `scrollable-region-focusable`), and once
 * fitted nothing overflows.
 */
export function FitText({ fontSize, maxH, children, ...rest }: FitTextProps) {
	const ref = useRef<HTMLParagraphElement>(null);
	// What the last fit was computed for; equal on the next render = nothing to refit.
	const fittedFor = useRef<string>(undefined);

	// After every render: refit only when the text or the sizing props changed. Reading
	// `textContent` does not force a layout, unlike the fit loop.
	useLayoutEffect(() => {
		const element = ref.current;
		if (!element) return;
		const key = `${fontSize}\u0000${maxH}\u0000${element.textContent ?? ""}`;
		if (key === fittedFor.current) return;
		fittedFor.current = key;
		fitText(element);
	});

	// Once per mount: refit when the space changes.
	useLayoutEffect(() => {
		const element = ref.current;
		if (!element || typeof ResizeObserver === "undefined") return;
		let width = element.clientWidth;
		let height = element.parentElement?.clientHeight ?? 0;
		const observer = new ResizeObserver(() => {
			// Refit only when the space changed, not when the fit itself changed the box height.
			const nextWidth = element.clientWidth;
			const nextHeight = element.parentElement?.clientHeight ?? 0;
			if (nextWidth === width && nextHeight === height) return;
			width = nextWidth;
			height = nextHeight;
			fitText(element);
		});
		observer.observe(element);
		if (element.parentElement) observer.observe(element.parentElement);
		return () => observer.disconnect();
	}, []);

	return (
		<Text
			ref={ref}
			data-fit-text
			flexShrink={0}
			maxH={maxH}
			fontSize={`calc(${fontSize} * var(--fit, 1))`}
			{...rest}
		>
			{children}
		</Text>
	);
}

/** Shrinks the box's `--fit` scale until its text fits its cap, down to `FIT_MIN_SCALE`. */
function fitText(element: HTMLElement) {
	let scale = 1;
	element.style.maxHeight = "";
	element.style.setProperty("--fit", "1");
	while (element.scrollHeight > element.clientHeight + 1 && scale - FIT_STEP >= FIT_MIN_SCALE - 1e-9) {
		scale = Math.round((scale - FIT_STEP) * 100) / 100;
		element.style.setProperty("--fit", String(scale));
	}
	// At the floor the cap gives way: the art shrinks rather than the rules being cut.
	if (element.scrollHeight > element.clientHeight + 1) element.style.maxHeight = "none";
	element.dataset.fit = String(scale);
	// Counted for tests and profiling: how many fits this box has run.
	element.dataset.fitRuns = String(Number(element.dataset.fitRuns ?? 0) + 1);
}
